package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"slices"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/pvp"
	"lunar-tear/server/internal/store"

	emptypb "google.golang.org/protobuf/types/known/emptypb"
)

type matchingEntry struct {
	slot     store.PvpMatchingSlot
	opponent *pb.MatchingOpponent
}

func (s *PvpServiceServer) GetMatchingList(ctx context.Context, _ *emptypb.Empty) (*pb.GetMatchingListResponse, error) {
	log.Printf("[PvpService] GetMatchingList")

	state, err := s.clock.openArena()
	if err != nil {
		return nil, err
	}
	if !state.active {
		return nil, arenaClosed(ctx)
	}

	userId := CurrentUserId(ctx, s.users, s.sessions)
	entry, err := s.ensureEntry(state, userId)
	if err != nil {
		return nil, err
	}

	entries, err := s.storedMatching(userId, state)
	if err != nil {
		return nil, err
	}

	if len(entries) < pvp.MatchingSlots {
		entries, err = s.fillMatching(userId, entry, state, entries, nil)
		if err != nil {
			return nil, err
		}
	}

	return &pb.GetMatchingListResponse{Matching: opponentsOf(entries)}, nil
}

func (s *PvpServiceServer) UpdateMatchingList(ctx context.Context, _ *emptypb.Empty) (*pb.UpdateMatchingListResponse, error) {
	log.Printf("[PvpService] UpdateMatchingList")

	state, err := s.clock.openArena()
	if err != nil {
		return nil, err
	}
	if !state.active {
		return nil, arenaClosed(ctx)
	}

	userId := CurrentUserId(ctx, s.users, s.sessions)
	entry, err := s.ensureEntry(state, userId)
	if err != nil {
		return nil, err
	}

	shown, err := s.storedMatching(userId, state)
	if err != nil {
		return nil, err
	}

	paid, err := s.spendBattlePoint(userId, state.cat.GameConfig.PvpUpdateMatchingConsumeBattlePoint, state)
	if err != nil {
		return nil, err
	}
	if !paid {
		return nil, notEnoughBattlePoint(ctx, model.ScreenTransitionTypeStay)
	}

	entries, err := s.fillMatching(userId, entry, state, nil, shownUserIds(shown))
	if err != nil {
		return nil, err
	}

	return &pb.UpdateMatchingListResponse{Matching: opponentsOf(entries)}, nil
}

func (s *PvpServiceServer) storedMatching(userId int64, state arenaState) ([]matchingEntry, error) {
	slots, err := s.arena.PvpMatching(userId)
	if err != nil {
		return nil, fmt.Errorf("load pvp matching: %w", err)
	}

	entries := []matchingEntry{}
	for _, slot := range slots {
		opponent, ok, err := s.describeSlot(slot, state)
		if err != nil {
			return nil, err
		}
		if ok {
			entries = append(entries, matchingEntry{slot, opponent})
		}
	}

	return entries, nil
}

func (s *PvpServiceServer) fillMatching(userId int64, own store.PvpSeasonEntry, state arenaState, kept []matchingEntry, shown []int64) ([]matchingEntry, error) {
	user, err := s.users.LoadUser(userId)
	if err != nil {
		return nil, fmt.Errorf("load user: %w", err)
	}

	rng := newArenaRng()
	empty := emptySlots(kept)

	players, err := s.pickRealOpponents(userId, own, state, kept, shown, len(empty), rng)
	if err != nil {
		return nil, err
	}

	entries := slices.Clone(kept)
	for _, opponent := range players {
		opponent.slot.Slot, empty = empty[0], empty[1:]
		entries = append(entries, opponent)
	}

	bots, err := s.createBots(userId, user, own, state, entries, len(empty), rng)
	if err != nil {
		return nil, err
	}
	for _, bot := range bots {
		bot.slot.Slot, empty = empty[0], empty[1:]
		entries = append(entries, bot)
	}

	slices.SortFunc(entries, func(a, b matchingEntry) int { return int(a.slot.Slot - b.slot.Slot) })

	slots := make([]store.PvpMatchingSlot, len(entries))
	for i, entry := range entries {
		slots[i] = entry.slot
	}

	if err := s.arena.ReplacePvpMatching(userId, slots); err != nil {
		return nil, fmt.Errorf("store pvp matching: %w", err)
	}
	if err := s.arena.DeletePvpBotsOf(userId); err != nil {
		return nil, fmt.Errorf("prune pvp bots: %w", err)
	}

	return entries, nil
}

func emptySlots(kept []matchingEntry) []int32 {
	var empty []int32
	for slot := int32(0); slot < pvp.MatchingSlots; slot++ {
		if !slices.ContainsFunc(kept, func(entry matchingEntry) bool { return entry.slot.Slot == slot }) {
			empty = append(empty, slot)
		}
	}

	return empty
}

func (s *PvpServiceServer) pickRealOpponents(userId int64, own store.PvpSeasonEntry, state arenaState, kept []matchingEntry, shown []int64, count int, rng *rand.Rand) ([]matchingEntry, error) {
	if count == 0 {
		return nil, nil
	}

	pool, err := s.candidatePool(userId, state, kept)
	if err != nil {
		return nil, err
	}

	ownGrade, _ := pvp.GradeFor(state.cat.Pvp, state.season.PvpGradeGroupId, own.PvpPoint)

	var picked []matchingEntry
	for len(picked) < count && len(pool) > 0 {
		chosen := pvp.SelectOpponents(ownGrade.PvpGradeId, own.Rank, pool, shown, count-len(picked), rng)
		if len(chosen) == 0 {
			break
		}

		pool = slices.DeleteFunc(pool, func(candidate pvp.Candidate) bool { return slices.Contains(chosen, candidate.UserId) })

		for _, chosenUserId := range chosen {
			if _, err := s.ensureEntry(state, chosenUserId); err != nil {
				return nil, err
			}
		}

		for _, chosenUserId := range chosen {
			slot := store.PvpMatchingSlot{OpponentUserId: chosenUserId}
			opponent, ok, err := s.describeSlot(slot, state)
			if err != nil {
				return nil, err
			}
			if ok {
				picked = append(picked, matchingEntry{slot, opponent})
			}
		}
	}

	return picked, nil
}

func (s *PvpServiceServer) candidatePool(userId int64, state arenaState, kept []matchingEntry) ([]pvp.Candidate, error) {
	candidates, err := s.arena.PvpMatchCandidates(state.season.PvpSeasonId, userId)
	if err != nil {
		return nil, fmt.Errorf("load pvp match candidates: %w", err)
	}

	initialRank, err := s.arena.PvpRankForPoint(state.season.PvpSeasonId, pvp.InitialPoints)
	if err != nil {
		return nil, fmt.Errorf("load initial pvp rank: %w", err)
	}

	pool := make([]pvp.Candidate, 0, len(candidates))
	for _, candidate := range candidates {
		if slices.ContainsFunc(kept, func(entry matchingEntry) bool { return entry.slot.OpponentUserId == candidate.UserId }) {
			continue
		}

		points, rank := candidate.PvpPoint, candidate.Rank
		if !candidate.HasEntry {
			points, rank = pvp.InitialPoints, initialRank
		}

		grade, _ := pvp.GradeFor(state.cat.Pvp, state.season.PvpGradeGroupId, points)
		pool = append(pool, pvp.Candidate{UserId: candidate.UserId, Grade: grade.PvpGradeId, Rank: rank})
	}

	return pool, nil
}

func (s *PvpServiceServer) createBots(userId int64, user store.UserState, own store.PvpSeasonEntry, state arenaState, present []matchingEntry, count int, rng *rand.Rand) ([]matchingEntry, error) {
	if count == 0 {
		return nil, nil
	}

	key, ok := pvp.ReferenceDeck(user)
	if !ok {
		return nil, nil
	}

	catalogs := opponentCatalogs(state.cat)
	takenNames := make([]string, len(present))
	for i, entry := range present {
		takenNames[i] = entry.opponent.Name
	}

	bots := pvp.GenerateBots(pvp.BotRequest{
		Reference:  pvp.OpponentDeck(user, key, catalogs),
		Level:      user.Status.Level,
		Points:     own.PvpPoint,
		Count:      count,
		TakenNames: takenNames,
	}, catalogs, masterdata.CostumeWeaponPairings(), rng)

	entries := make([]matchingEntry, 0, len(bots))
	for _, bot := range bots {
		deck, err := pvp.EncodeDeck(bot.Deck)
		if err != nil {
			return nil, fmt.Errorf("encode bot deck: %w", err)
		}

		botId, err := s.arena.CreatePvpBot(store.PvpBot{
			OwnerUserId:              userId,
			Name:                     bot.Name,
			Level:                    bot.Level,
			PvpPoint:                 bot.Points,
			DeckPower:                bot.Card.DeckPower,
			MostPowerfulCostumeId:    bot.Card.MostPowerfulCostumeId,
			CostumeIds:               bot.Card.CostumeIds,
			MainWeaponAttributeTypes: bot.Card.MainWeaponAttributeTypes,
			Deck:                     deck,
			CreatedAt:                state.nowMillis,
		})
		if err != nil {
			return nil, fmt.Errorf("create pvp bot: %w", err)
		}

		slot := store.PvpMatchingSlot{BotId: botId}
		opponent, _, err := s.describeSlot(slot, state)
		if err != nil {
			return nil, err
		}
		entries = append(entries, matchingEntry{slot, opponent})
	}

	return entries, nil
}

func (s *PvpServiceServer) describeSlot(slot store.PvpMatchingSlot, state arenaState) (*pb.MatchingOpponent, bool, error) {
	if slot.BotId != 0 {
		return s.describeBot(slot.BotId, state)
	}

	return s.describeUser(slot.OpponentUserId, state)
}

func (s *PvpServiceServer) describeUser(userId int64, state arenaState) (*pb.MatchingOpponent, bool, error) {
	user, err := s.users.LoadUser(userId)
	if errors.Is(err, store.ErrNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("load opponent: %w", err)
	}

	key, ok := pvp.DefenseDeck(user)
	if !ok {
		return nil, false, nil
	}

	card, ok := pvp.OpponentCardOf(user, key, opponentCatalogs(state.cat))
	if !ok {
		return nil, false, nil
	}

	entry, err := s.ensureEntry(state, userId)
	if err != nil {
		return nil, false, err
	}

	return &pb.MatchingOpponent{
		PlayerId:                    user.PlayerId,
		Name:                        user.Profile.Name,
		PvpPoint:                    entry.PvpPoint,
		Rank:                        entry.Rank,
		DeckPower:                   card.DeckPower,
		DeckMainWeaponAttributeType: card.MainWeaponAttributeTypes,
		MostPowerfulCostumeId:       card.MostPowerfulCostumeId,
	}, true, nil
}

func (s *PvpServiceServer) describeBot(botId int64, state arenaState) (*pb.MatchingOpponent, bool, error) {
	bot, ok, err := s.arena.PvpBot(botId)
	if err != nil {
		return nil, false, fmt.Errorf("load pvp bot: %w", err)
	}
	if !ok {
		return nil, false, nil
	}

	rank, err := s.arena.PvpRankForPoint(state.season.PvpSeasonId, bot.PvpPoint)
	if err != nil {
		return nil, false, fmt.Errorf("load bot rank: %w", err)
	}

	return &pb.MatchingOpponent{
		PlayerId:                    bot.BotId,
		Name:                        bot.Name,
		PvpPoint:                    bot.PvpPoint,
		Rank:                        rank,
		DeckPower:                   bot.DeckPower,
		DeckMainWeaponAttributeType: bot.MainWeaponAttributeTypes,
		MostPowerfulCostumeId:       bot.MostPowerfulCostumeId,
	}, true, nil
}

func opponentsOf(entries []matchingEntry) []*pb.MatchingOpponent {
	opponents := make([]*pb.MatchingOpponent, len(entries))
	for i, entry := range entries {
		opponents[i] = entry.opponent
	}

	return opponents
}

func shownUserIds(entries []matchingEntry) []int64 {
	var userIds []int64
	for _, entry := range entries {
		if entry.slot.OpponentUserId != 0 {
			userIds = append(userIds, entry.slot.OpponentUserId)
		}
	}

	return userIds
}
