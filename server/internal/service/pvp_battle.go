package service

import (
	"context"
	"errors"
	"fmt"
	"log"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/pvp"
	"lunar-tear/server/internal/store"
)

type battleOpponent struct {
	userId     int64
	botId      int64
	deck       []*pb.PvpDeckCharacter
	deckPower  int32
	costumeIds []int32
}

func notEnoughBattlePoint(ctx context.Context, transition model.ScreenTransitionType) error {
	return APBError(ctx, transition, model.NetworkMessageCodeNotEnoughBattlePoint)
}

func settleAttack(attackerPoint, opponentPoint int32, attackerWon bool) (int32, int32) {
	settlement := pvp.Settle(attackerPoint, opponentPoint, attackerWon)

	return settlement.AttackerPoints, settlement.OpponentPoints
}

func (s *PvpServiceServer) StartBattle(ctx context.Context, req *pb.StartBattleRequest) (*pb.StartBattleResponse, error) {
	log.Printf("[PvpService] StartBattle: opponentPlayerId=%d useDeckNumber=%d", req.OpponentPlayerId, req.UseDeckNumber)

	state, err := s.clock.openArena()
	if err != nil {
		return nil, err
	}
	if !state.active {
		return nil, arenaClosed(ctx)
	}

	userId := CurrentUserId(ctx, s.users, s.sessions)
	if err := s.resolveAbandonedBattle(userId, state); err != nil {
		return nil, err
	}

	slot, found, err := s.matchedSlot(userId, req.OpponentPlayerId)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, arenaClosed(ctx)
	}

	opponent, found, err := s.buildOpponent(slot, state)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, arenaClosed(ctx)
	}

	user, err := s.users.LoadUser(userId)
	if err != nil {
		return nil, fmt.Errorf("load user: %w", err)
	}

	ownDeck := store.DeckKey{DeckType: model.DeckTypePvp, UserDeckNumber: req.UseDeckNumber}
	ownCard, usable := pvp.OpponentCardOf(user, ownDeck, opponentCatalogs(state.cat))
	if !usable {
		return nil, APBError(ctx, model.ScreenTransitionTypeStay, model.NetworkMessageCodeCharacterNotInLoadout)
	}

	paid, err := s.spendBattlePoint(userId, state.cat.GameConfig.PvpBattleConsumeBattlePoint, state)
	if err != nil {
		return nil, err
	}
	if !paid {
		return nil, notEnoughBattlePoint(ctx, model.ScreenTransitionTypeFunctionTop)
	}

	if _, err := s.ensureEntry(state, userId); err != nil {
		return nil, err
	}
	if opponent.userId != 0 {
		if _, err := s.ensureEntry(state, opponent.userId); err != nil {
			return nil, err
		}
	}

	_, err = s.arena.StartPvpBattle(store.PvpBattleStart{
		SeasonId:           state.season.PvpSeasonId,
		AttackerUserId:     userId,
		DefenderUserId:     opponent.userId,
		DefenderBotId:      opponent.botId,
		StartedAt:          state.nowMillis,
		AttackerDeckPower:  ownCard.DeckPower,
		AttackerCostumeIds: ownCard.CostumeIds,
		DefenderDeckPower:  opponent.deckPower,
		DefenderCostumeIds: opponent.costumeIds,
	})
	if err != nil {
		return nil, fmt.Errorf("start pvp battle: %w", err)
	}

	return &pb.StartBattleResponse{OpponentDeckCharacter: opponent.deck}, nil
}

func (s *PvpServiceServer) FinishBattle(ctx context.Context, req *pb.FinishBattleRequest) (*pb.FinishBattleResponse, error) {
	log.Printf("[PvpService] FinishBattle: opponentPlayerId=%d isVictory=%v", req.OpponentPlayerId, req.IsVictory)

	state, err := s.clock.openArena()
	if err != nil {
		return nil, err
	}

	userId := CurrentUserId(ctx, s.users, s.sessions)
	battle, found, err := s.arena.PvpInProgressBattle(userId)
	if err != nil {
		return nil, fmt.Errorf("load in-progress pvp battle: %w", err)
	}
	if !found {
		return s.neutralFinish(userId, state)
	}

	result, rewardId, err := s.concludeBattle(userId, battle, req.IsVictory, state)
	if err != nil {
		return nil, err
	}
	if result.Void {
		return s.neutralFinish(userId, state)
	}

	return &pb.FinishBattleResponse{
		BeforePvpPoint:           result.AttackerBeforePoint,
		BeforeRank:               result.AttackerBeforeRank,
		AfterPvpPoint:            result.AttackerAfterPoint,
		AfterRank:                result.AttackerAfterRank,
		PvpGradeOneMatchRewardId: rewardId,
		PvpGradeGroupId:          state.gradeGroupId(),
	}, nil
}

func (s *PvpServiceServer) neutralFinish(userId int64, state arenaState) (*pb.FinishBattleResponse, error) {
	response := &pb.FinishBattleResponse{PvpGradeGroupId: state.gradeGroupId()}
	if !state.active {
		return response, nil
	}

	entry, err := s.ensureEntry(state, userId)
	if err != nil {
		return nil, err
	}

	response.BeforePvpPoint, response.AfterPvpPoint = entry.PvpPoint, entry.PvpPoint
	response.BeforeRank, response.AfterRank = entry.Rank, entry.Rank

	return response, nil
}

func (s *PvpServiceServer) resolveAbandonedBattle(userId int64, state arenaState) error {
	if !countAbandonedBattleAsLoss {
		return nil
	}

	battle, found, err := s.arena.PvpInProgressBattle(userId)
	if err != nil {
		return fmt.Errorf("load in-progress pvp battle: %w", err)
	}
	if !found {
		return nil
	}

	_, _, err = s.concludeBattle(userId, battle, false, state)

	return err
}

func (s *PvpServiceServer) concludeBattle(userId int64, battle store.PvpBattle, attackerWon bool, state arenaState) (store.PvpBattleResult, int32, error) {
	seasonId := state.seasonId()
	// A battle that crosses the weekly boundary awards no points, so it is voided like one that outlives its season.
	if gametime.WeeklyVersion(battle.StartedAt) != state.weeklyVersion {
		seasonId = 0
	}

	result, err := s.arena.FinishPvpBattle(battle.BattleId, attackerWon, seasonId, state.weeklyVersion, state.nowMillis, settleAttack)
	if err != nil {
		return result, 0, fmt.Errorf("finish pvp battle: %w", err)
	}
	if result.Void {
		return result, 0, nil
	}

	var rewardId int32
	_, err = s.users.UpdateUser(userId, func(user *store.UserState) {
		user.PvpStatus.WinStreakCount = pvp.NextWinStreak(user.PvpStatus.WinStreakCount, user.PvpStatus.WinStreakCountUpdateDatetime, state.season.SeasonStartDatetime, attackerWon)
		user.PvpStatus.BestWinStreakCount = max(user.PvpStatus.BestWinStreakCount, user.PvpStatus.WinStreakCount)
		user.PvpStatus.WinStreakCountUpdateDatetime = state.nowMillis
		user.PvpStatus.LatestMatchRank = result.AttackerAfterRank
		user.PvpStatus.LatestVersion = state.nowMillis
		store.RecordPlayActivity(user, model.PlayHistoryTypeArenaMatches, state.nowMillis)

		if attackerWon {
			rewardId = grantOneMatchReward(user, state, result.AttackerAfterPoint)
		}
	})
	if err != nil {
		return result, 0, fmt.Errorf("update pvp status: %w", err)
	}

	return result, rewardId, nil
}

func grantOneMatchReward(user *store.UserState, state arenaState, points int32) int32 {
	grade, ok := pvp.GradeFor(state.cat.Pvp, state.season.PvpGradeGroupId, points)
	if !ok {
		return 0
	}

	reward, ok := pvp.OneMatchRewardFor(state.cat.Pvp, grade)
	if !ok {
		return 0
	}

	granter := state.cat.QuestHandler.Granter
	for _, item := range reward.Rewards {
		granter.GrantFull(user, model.PossessionType(item.PossessionType), item.PossessionId, item.Count, state.nowMillis)
	}

	return reward.RewardId
}

func (s *PvpServiceServer) spendBattlePoint(userId int64, cost int32, state arenaState) (bool, error) {
	rule := state.cat.GameConfig.BattlePointRule()

	enough := false
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		store.SettleBattlePoint(user, rule, state.nowMillis)
		if enough = store.HasBattlePoint(user, cost); enough {
			store.ConsumeBattlePoint(user, cost, rule, state.nowMillis)
		}
	})
	if err != nil {
		return false, fmt.Errorf("spend battle point: %w", err)
	}

	return enough, nil
}

func (s *PvpServiceServer) matchedSlot(userId, playerId int64) (store.PvpMatchingSlot, bool, error) {
	slots, err := s.arena.PvpMatching(userId)
	if err != nil {
		return store.PvpMatchingSlot{}, false, fmt.Errorf("load pvp matching: %w", err)
	}

	var opponentUserIds []int64
	for _, slot := range slots {
		if slot.OpponentUserId != 0 {
			opponentUserIds = append(opponentUserIds, slot.OpponentUserId)
		}
	}

	playerIds, err := s.users.GetPlayerIds(opponentUserIds)
	if err != nil {
		return store.PvpMatchingSlot{}, false, fmt.Errorf("resolve player ids: %w", err)
	}

	for _, slot := range slots {
		if playerId != 0 && (slot.BotId == playerId || (slot.OpponentUserId != 0 && playerIds[slot.OpponentUserId] == playerId)) {
			return slot, true, nil
		}
	}

	return store.PvpMatchingSlot{}, false, nil
}

func (s *PvpServiceServer) buildOpponent(slot store.PvpMatchingSlot, state arenaState) (battleOpponent, bool, error) {
	if slot.BotId != 0 {
		return s.buildBotOpponent(slot.BotId)
	}

	user, err := s.users.LoadUser(slot.OpponentUserId)
	if errors.Is(err, store.ErrNotFound) {
		return battleOpponent{}, false, nil
	}
	if err != nil {
		return battleOpponent{}, false, fmt.Errorf("load opponent: %w", err)
	}

	key, ok := pvp.DefenseDeck(user)
	if !ok {
		return battleOpponent{}, false, nil
	}

	catalogs := opponentCatalogs(state.cat)
	card, ok := pvp.OpponentCardOf(user, key, catalogs)
	if !ok {
		return battleOpponent{}, false, nil
	}

	return battleOpponent{
		userId:     slot.OpponentUserId,
		deck:       pvp.OpponentDeck(user, key, catalogs),
		deckPower:  card.DeckPower,
		costumeIds: card.CostumeIds,
	}, true, nil
}

func (s *PvpServiceServer) buildBotOpponent(botId int64) (battleOpponent, bool, error) {
	bot, ok, err := s.arena.PvpBot(botId)
	if err != nil {
		return battleOpponent{}, false, fmt.Errorf("load pvp bot: %w", err)
	}
	if !ok {
		return battleOpponent{}, false, nil
	}

	encodedDeck, _, err := s.arena.PvpBotDeck(botId)
	if err != nil {
		return battleOpponent{}, false, fmt.Errorf("load pvp bot deck: %w", err)
	}

	deck, err := pvp.DecodeDeck(encodedDeck)
	if err != nil {
		return battleOpponent{}, false, err
	}

	return battleOpponent{botId: botId, deck: deck, deckPower: bot.DeckPower, costumeIds: bot.CostumeIds}, true, nil
}
