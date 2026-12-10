package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"slices"

	pb "lunar-tear/server/gen/proto"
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

	entries, err := s.fillMatching(userId, entry, state, nil, shownIds(shown))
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
	rng := newArenaRng()
	empty := emptySlots(kept)

	picked, err := s.pickOpponents(userId, own, state, kept, shown, len(empty), rng)
	if err != nil {
		return nil, err
	}

	entries := slices.Clone(kept)
	for _, opponent := range picked {
		opponent.slot.Slot, empty = empty[0], empty[1:]
		entries = append(entries, opponent)
	}

	slices.SortFunc(entries, func(a, b matchingEntry) int { return int(a.slot.Slot - b.slot.Slot) })

	slots := make([]store.PvpMatchingSlot, len(entries))
	for i, entry := range entries {
		slots[i] = entry.slot
	}

	if err := s.arena.ReplacePvpMatching(userId, slots); err != nil {
		return nil, fmt.Errorf("store pvp matching: %w", err)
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

func (s *PvpServiceServer) pickOpponents(userId int64, own store.PvpSeasonEntry, state arenaState, kept []matchingEntry, shown []int64, count int, rng *rand.Rand) ([]matchingEntry, error) {
	if count == 0 {
		return nil, nil
	}

	pool, err := s.candidatePool(userId, state, own, kept, shown)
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

		pool = slices.DeleteFunc(pool, func(candidate pvp.Candidate) bool { return slices.Contains(chosen, candidate.Id) })

		for _, chosenId := range chosen {
			if !store.IsPvpBotId(chosenId) {
				if _, err := s.ensureEntry(state, chosenId); err != nil {
					return nil, err
				}
			}
		}

		for _, chosenId := range chosen {
			slot := slotOf(chosenId)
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

func slotOf(id int64) store.PvpMatchingSlot {
	if store.IsPvpBotId(id) {
		return store.PvpMatchingSlot{BotId: id}
	}

	return store.PvpMatchingSlot{OpponentUserId: id}
}

func (s *PvpServiceServer) candidatePool(userId int64, state arenaState, own store.PvpSeasonEntry, kept []matchingEntry, shown []int64) ([]pvp.Candidate, error) {
	candidates, err := s.arena.PvpMatchCandidates(state.season.PvpSeasonId, userId)
	if err != nil {
		return nil, fmt.Errorf("load pvp match candidates: %w", err)
	}

	keptIds := make([]int64, len(kept))
	for i, entry := range kept {
		keptIds[i] = slotId(entry.slot)
	}

	sameGrade := pvp.GradePointRange(state.cat.Pvp, state.season.PvpGradeGroupId, own.PvpPoint)
	bots, err := s.arena.PvpBotCandidates(state.season.PvpSeasonId, sameGrade, keptIds, pvp.MatchingSlots+len(shown)+len(keptIds))
	if err != nil {
		return nil, fmt.Errorf("load pvp bot candidates: %w", err)
	}

	startRanks := map[int32]int32{}

	pool := make([]pvp.Candidate, 0, len(candidates)+len(bots))
	for _, candidate := range candidates {
		if slices.Contains(keptIds, candidate.UserId) {
			continue
		}

		points, rank := candidate.PvpPoint, candidate.Rank
		if !candidate.HasEntry {
			var err error
			if points, err = s.initialPoints(state, candidate.UserId); err != nil {
				return nil, err
			}

			if rank, err = s.startRank(state, points, startRanks); err != nil {
				return nil, err
			}
		}

		grade, _ := pvp.GradeFor(state.cat.Pvp, state.season.PvpGradeGroupId, points)
		pool = append(pool, pvp.Candidate{Id: candidate.UserId, Grade: grade.PvpGradeId, Rank: rank})
	}

	for _, bot := range bots {
		if slices.Contains(keptIds, bot.BotId) {
			continue
		}

		grade, _ := pvp.GradeFor(state.cat.Pvp, state.season.PvpGradeGroupId, bot.PvpPoint)
		pool = append(pool, pvp.Candidate{Id: bot.BotId, Grade: grade.PvpGradeId, Rank: bot.Rank})
	}

	return pool, nil
}

func (s *PvpServiceServer) startRank(state arenaState, points int32, known map[int32]int32) (int32, error) {
	if rank, ok := known[points]; ok {
		return rank, nil
	}

	rank, err := s.arena.PvpRankForPoint(state.season.PvpSeasonId, points)
	if err != nil {
		return 0, fmt.Errorf("load starting pvp rank: %w", err)
	}
	known[points] = rank

	return rank, nil
}

func slotId(slot store.PvpMatchingSlot) int64 {
	if slot.BotId != 0 {
		return slot.BotId
	}

	return slot.OpponentUserId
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
	if !ok || bot.SeasonId != state.season.PvpSeasonId {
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

func shownIds(entries []matchingEntry) []int64 {
	ids := make([]int64, len(entries))
	for i, entry := range entries {
		ids[i] = slotId(entry.slot)
	}

	return ids
}
