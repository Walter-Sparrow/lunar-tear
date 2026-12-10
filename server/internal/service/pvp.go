package service

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"time"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/pvp"
	"lunar-tear/server/internal/runtime"
	"lunar-tear/server/internal/store"

	emptypb "google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

const (
	countAbandonedBattleAsLoss = true
	rankingPageSize            = 100
	battleLogSize              = 20
)

type PvpServiceServer struct {
	pb.UnimplementedPvpServiceServer
	users    store.UserRepository
	sessions store.SessionRepository
	arena    store.PvpRepository
	clock    arenaClock
}

func NewPvpServiceServer(users store.UserRepository, sessions store.SessionRepository, holder *runtime.Holder, arena store.PvpRepository) *PvpServiceServer {
	return &PvpServiceServer{users: users, sessions: sessions, arena: arena, clock: newArenaClock(users, holder, arena)}
}

func arenaClosed(ctx context.Context) error {
	return APBError(ctx, model.ScreenTransitionTypeFunctionTop, model.NetworkMessageCodeTimeLimitExceeded)
}

func (s *PvpServiceServer) initialPoints(state arenaState, userId int64) (int32, error) {
	if state.season.PvpInitialPointAdditionGroupId == 0 {
		return pvp.InitialPoints, nil
	}

	user, err := s.users.LoadUser(userId)
	if err != nil {
		return 0, fmt.Errorf("load user for starting points: %w", err)
	}

	return pvp.SeasonStartPoints(pvp.BestDeckPower(user, opponentCatalogs(state.cat))), nil
}

func (s *PvpServiceServer) ensureEntry(state arenaState, userId int64) (store.PvpSeasonEntry, error) {
	entry, found, err := s.arena.PvpEntry(state.season.PvpSeasonId, userId)
	if err != nil {
		return entry, fmt.Errorf("load pvp entry: %w", err)
	}
	if found {
		return entry, nil
	}

	initialPoints, err := s.initialPoints(state, userId)
	if err != nil {
		return store.PvpSeasonEntry{}, err
	}

	entry, err = s.arena.EnsurePvpEntry(state.season.PvpSeasonId, userId, initialPoints, state.nowMillis)
	if err != nil {
		return entry, fmt.Errorf("ensure pvp entry: %w", err)
	}

	return entry, nil
}

func newArenaRng() *rand.Rand {
	return rand.New(rand.NewSource(time.Now().UnixNano()))
}

func opponentCatalogs(cat *runtime.Catalogs) pvp.OpponentCatalogs {
	return pvp.OpponentCatalogs{
		Opponent:       cat.PvpOpponent,
		Costume:        cat.Costume,
		CostumeBonus:   cat.CostumeBonus,
		CharacterBoard: cat.CharacterBoard,
		Weapon:         cat.Weapon,
		Parts:          cat.Parts,
		Companion:      cat.Companion,
		DeckPower:      cat.DeckPower,
	}
}

func (s *PvpServiceServer) GetTopData(ctx context.Context, _ *emptypb.Empty) (*pb.GetTopDataResponse, error) {
	log.Printf("[PvpService] GetTopData")

	state, err := s.clock.openArena()
	if err != nil {
		return nil, err
	}

	userId := CurrentUserId(ctx, s.users, s.sessions)
	if err := s.resolveAbandonedBattle(userId, state); err != nil {
		return nil, err
	}

	if err := s.clock.copyWeeklyResults(userId, state); err != nil {
		return nil, err
	}

	if !state.active {
		return &pb.GetTopDataResponse{}, nil
	}

	entry, err := s.ensureEntry(state, userId)
	if err != nil {
		return nil, err
	}

	return &pb.GetTopDataResponse{
		CurrentSeasonId: state.season.PvpSeasonId,
		PvpPoint:        entry.PvpPoint,
		Rank:            entry.Rank,
	}, nil
}

func (s *PvpServiceServer) GetRanking(ctx context.Context, req *pb.GetRankingRequest) (*pb.GetRankingResponse, error) {
	log.Printf("[PvpService] GetRanking: rankFrom=%d", req.RankFrom)

	state, err := s.clock.openArena()
	if err != nil {
		return nil, err
	}
	if !state.active {
		return &pb.GetRankingResponse{}, nil
	}

	userId := CurrentUserId(ctx, s.users, s.sessions)
	seasonId := state.season.PvpSeasonId

	ranking, err := s.arena.PvpRankingPage(seasonId, max(req.RankFrom, 1), rankingPageSize)
	if err != nil {
		return nil, fmt.Errorf("load pvp ranking page: %w", err)
	}

	userCount, err := s.arena.PvpEntryCount(seasonId)
	if err != nil {
		return nil, fmt.Errorf("count pvp entries: %w", err)
	}

	own, _, err := s.arena.PvpEntry(seasonId, userId)
	if err != nil {
		return nil, fmt.Errorf("load own pvp entry: %w", err)
	}

	var userIds []int64
	for _, row := range ranking {
		if row.UserId != 0 {
			userIds = append(userIds, row.UserId)
		}
	}

	cards, err := s.users.LoadUserCards(userIds)
	if err != nil {
		return nil, fmt.Errorf("load ranking cards: %w", err)
	}

	rows := []*pb.RankingUser{}
	for _, row := range ranking {
		if row.BotId != 0 {
			rows = append(rows, &pb.RankingUser{
				Rank:              row.Rank,
				PlayerId:          row.BotId,
				Name:              row.Name,
				PvpPoint:          row.PvpPoint,
				DeckPower:         row.DeckPower,
				FavoriteCostumeId: row.MostPowerfulCostumeId,
			})
			continue
		}

		card, ok := cards[row.UserId]
		if !ok {
			continue
		}
		rows = append(rows, &pb.RankingUser{
			Rank:              row.Rank,
			PlayerId:          card.PlayerId,
			Name:              card.Name,
			PvpPoint:          row.PvpPoint,
			DeckPower:         card.MaxDeckPower,
			FavoriteCostumeId: card.FavoriteCostumeId,
		})
	}

	return &pb.GetRankingResponse{RankingUser: rows, UserCount: int32(userCount), RankingPosition: own.Rank}, nil
}

func (s *PvpServiceServer) GetSeasonResult(ctx context.Context, _ *emptypb.Empty) (*pb.GetSeasonResultResponse, error) {
	log.Printf("[PvpService] GetSeasonResult")

	state, err := s.clock.openArena()
	if err != nil {
		return nil, err
	}
	if !state.active {
		return &pb.GetSeasonResultResponse{}, nil
	}

	userId := CurrentUserId(ctx, s.users, s.sessions)
	entry, _, err := s.arena.PvpEntry(state.season.PvpSeasonId, userId)
	if err != nil {
		return nil, fmt.Errorf("load pvp entry: %w", err)
	}

	return &pb.GetSeasonResultResponse{
		AttackWinCount:       entry.AttackWinCount,
		AttackLoseCount:      entry.AttackLoseCount,
		AttackPvpPoint:       pvp.AttackPoints(entry.PvpPoint, entry.DefensePvpPoint),
		DefenseWinRatePermil: pvp.DefenseWinRatePermil(entry.DefenseWinCount, entry.DefenseLoseCount),
		DefensePvpPoint:      entry.DefensePvpPoint,
	}, nil
}

func (s *PvpServiceServer) GetAttackLogList(ctx context.Context, _ *emptypb.Empty) (*pb.GetAttackLogListResponse, error) {
	log.Printf("[PvpService] GetAttackLogList")

	state, err := s.clock.openArena()
	if err != nil {
		return nil, err
	}
	if !state.active {
		return &pb.GetAttackLogListResponse{}, nil
	}

	userId := CurrentUserId(ctx, s.users, s.sessions)
	battles, err := s.arena.PvpAttackLog(userId, state.season.PvpSeasonId, battleLogSize)
	if err != nil {
		return nil, fmt.Errorf("load pvp attack log: %w", err)
	}

	logs, err := s.attackLogs(battles, state)
	if err != nil {
		return nil, err
	}

	return &pb.GetAttackLogListResponse{AttackLog: logs}, nil
}

func (s *PvpServiceServer) GetDefenseLogList(ctx context.Context, _ *emptypb.Empty) (*pb.GetDefenseLogListResponse, error) {
	log.Printf("[PvpService] GetDefenseLogList")

	state, err := s.clock.openArena()
	if err != nil {
		return nil, err
	}
	if !state.active {
		return &pb.GetDefenseLogListResponse{}, nil
	}

	userId := CurrentUserId(ctx, s.users, s.sessions)
	battles, err := s.arena.PvpDefenseLog(userId, state.season.PvpSeasonId, battleLogSize)
	if err != nil {
		return nil, fmt.Errorf("load pvp defense log: %w", err)
	}

	logs, err := s.defenseLogs(battles)
	if err != nil {
		return nil, err
	}

	return &pb.GetDefenseLogListResponse{DefenseLog: logs}, nil
}

func (s *PvpServiceServer) attackLogs(battles []store.PvpBattle, state arenaState) ([]*pb.BattleLog, error) {
	userIds := make([]int64, 0, len(battles))
	for _, battle := range battles {
		if battle.DefenderUserId != 0 {
			userIds = append(userIds, battle.DefenderUserId)
		}
	}

	cards, err := s.users.LoadUserCards(userIds)
	if err != nil {
		return nil, fmt.Errorf("load attack log cards: %w", err)
	}

	logs := []*pb.BattleLog{}
	for _, battle := range battles {
		entry := &pb.BattleLog{
			PvpPoint:           battle.DefenderAfterPoint,
			DeckPower:          battle.DefenderDeckPower,
			DeckCostumeId:      battle.DefenderCostumeIds,
			IsVictory:          battle.IsAttackerVictory,
			BattleDatetime:     timestamppb.New(time.UnixMilli(battle.FinishedAt)),
			FluctuatedPvpPoint: battle.AttackerAfterPoint - battle.AttackerBeforePoint,
			Rank:               battle.DefenderAfterRank,
		}

		if battle.DefenderUserId != 0 {
			card, ok := cards[battle.DefenderUserId]
			if !ok {
				continue
			}
			entry.PlayerId, entry.Name = card.PlayerId, card.Name
		} else {
			bot, ok, err := s.describeBot(battle.DefenderBotId, state)
			if err != nil {
				return nil, err
			}
			if !ok {
				continue
			}
			entry.PlayerId, entry.Name, entry.Rank = bot.PlayerId, bot.Name, bot.Rank
		}

		logs = append(logs, entry)
	}

	return logs, nil
}

func (s *PvpServiceServer) defenseLogs(battles []store.PvpBattle) ([]*pb.BattleLog, error) {
	userIds := make([]int64, len(battles))
	for i, battle := range battles {
		userIds[i] = battle.AttackerUserId
	}

	cards, err := s.users.LoadUserCards(userIds)
	if err != nil {
		return nil, fmt.Errorf("load defense log cards: %w", err)
	}

	logs := []*pb.BattleLog{}
	for _, battle := range battles {
		card, ok := cards[battle.AttackerUserId]
		if !ok {
			continue
		}

		logs = append(logs, &pb.BattleLog{
			PlayerId:           card.PlayerId,
			Name:               card.Name,
			PvpPoint:           battle.AttackerAfterPoint,
			DeckPower:          battle.AttackerDeckPower,
			DeckCostumeId:      battle.AttackerCostumeIds,
			IsVictory:          !battle.IsAttackerVictory,
			BattleDatetime:     timestamppb.New(time.UnixMilli(battle.FinishedAt)),
			FluctuatedPvpPoint: battle.DefenderAfterPoint - battle.DefenderBeforePoint,
			Rank:               battle.AttackerAfterRank,
		})
	}

	return logs, nil
}
