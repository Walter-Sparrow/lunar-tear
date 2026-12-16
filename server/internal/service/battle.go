package service

import (
	"context"
	"fmt"
	"log"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/store"
)

type BattleServiceServer struct {
	pb.UnimplementedBattleServiceServer
	users    store.UserRepository
	sessions store.SessionRepository
}

func NewBattleServiceServer(users store.UserRepository, sessions store.SessionRepository) *BattleServiceServer {
	return &BattleServiceServer{users: users, sessions: sessions}
}

func (s *BattleServiceServer) StartWave(ctx context.Context, req *pb.StartWaveRequest) (*pb.StartWaveResponse, error) {
	log.Printf("[BattleService] StartWave: userParty=%d npcParty=%d", len(req.UserPartyInitialInfoList), len(req.NpcPartyInitialInfoList))
	userId := CurrentUserId(ctx, s.users, s.sessions)
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		user.Battle.IsActive = true
		user.Battle.StartCount++
		user.Battle.LastStartedAt = gametime.NowMillis()
		user.Battle.LastUserPartyCount = int32(len(req.UserPartyInitialInfoList))
		user.Battle.LastNpcPartyCount = int32(len(req.NpcPartyInitialInfoList))
	})
	if err != nil {
		return nil, fmt.Errorf("battle start wave: %w", err)
	}
	return &pb.StartWaveResponse{}, nil
}

func (s *BattleServiceServer) FinishWave(ctx context.Context, req *pb.FinishWaveRequest) (*pb.FinishWaveResponse, error) {
	log.Printf("[BattleService] FinishWave: battleBinary=%d userParty=%d npcParty=%d elapsedFrames=%d",
		len(req.BattleBinary), len(req.UserPartyResultInfoList), len(req.NpcPartyResultInfoList), req.ElapsedFrameCount)
	userId := CurrentUserId(ctx, s.users, s.sessions)
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		user.Battle.IsActive = false
		user.Battle.FinishCount++
		user.Battle.LastFinishedAt = gametime.NowMillis()
		user.Battle.LastUserPartyCount = int32(len(req.UserPartyResultInfoList))
		user.Battle.LastNpcPartyCount = int32(len(req.NpcPartyResultInfoList))
		user.Battle.LastBattleBinarySize = int32(len(req.BattleBinary))
		user.Battle.LastElapsedFrameCount = req.ElapsedFrameCount

		if req.BattleDetail != nil {
			store.AddQuestBattleWave(user, questBattleWave(req.BattleDetail))
		}
	})
	if err != nil {
		return nil, fmt.Errorf("battle finish wave: %w", err)
	}
	return &pb.FinishWaveResponse{}, nil
}

const fullHpPercent = 100

func questBattleWave(detail *pb.BattleDetail) store.QuestBattleWave {
	minHpPercent := int32(fullHpPercent)
	for _, costume := range detail.CostumeBattleInfo {
		if costume.MaxHp <= 0 {
			continue
		}

		minHpPercent = min(minHpPercent, hpPercent(costume.MaxHp, costume.RemainingHp, costume.IsAlive))
	}

	return store.QuestBattleWave{
		CharacterDeathCount:    detail.CharacterDeathCount,
		MaxDamage:              detail.MaxDamage,
		CostumeSkillUseCount:   detail.PlayerCostumeActiveSkillUsedCount,
		WeaponSkillUseCount:    detail.PlayerWeaponActiveSkillUsedCount,
		CompanionSkillUseCount: detail.PlayerCompanionSkillUsedCount,
		CriticalCount:          detail.CriticalCount,
		MaxComboCount:          detail.ComboCount,
		TotalRecoverPoint:      detail.TotalRecoverPoint,
		MinHpPercent:           minHpPercent,
	}
}

func hpPercent(maxHp, remainingHp int64, isAlive bool) int32 {
	if !isAlive || remainingHp <= 0 {
		return 0
	}

	return int32(min(remainingHp, maxHp) * fullHpPercent / maxHp)
}
