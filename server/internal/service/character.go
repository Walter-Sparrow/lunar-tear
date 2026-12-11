package service

import (
	"context"
	"log"
	"math"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/runtime"
	"lunar-tear/server/internal/store"
)

type CharacterServiceServer struct {
	pb.UnimplementedCharacterServiceServer
	users    store.UserRepository
	sessions store.SessionRepository
	holder   *runtime.Holder
}

func NewCharacterServiceServer(users store.UserRepository, sessions store.SessionRepository, holder *runtime.Holder) *CharacterServiceServer {
	return &CharacterServiceServer{users: users, sessions: sessions, holder: holder}
}

func (s *CharacterServiceServer) Rebirth(ctx context.Context, req *pb.RebirthRequest) (*pb.RebirthResponse, error) {
	log.Printf("[CharacterService] Rebirth: characterId=%d rebirthCount=%d", req.CharacterId, req.RebirthCount)

	cat := s.holder.Get()
	catalog := cat.CharacterRebirth
	config := cat.GameConfig
	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()

	stepGroupId, ok := catalog.StepGroupByCharacterId[req.CharacterId]
	if !ok {
		log.Printf("[CharacterService] Rebirth: no step group for characterId=%d", req.CharacterId)
		return &pb.RebirthResponse{}, nil
	}

	rejected := false
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		current := user.CharacterRebirths[req.CharacterId]
		currentCount := current.RebirthCount

		if req.RebirthCount < 1 || req.RebirthCount > math.MaxInt32-currentCount {
			rejected = true
			return
		}
		targetCount := currentCount + req.RebirthCount

		cost := newUpgradeCost()
		for count := currentCount; count < targetCount; count++ {
			step, ok := catalog.StepByGroupAndCount[masterdata.StepKey{GroupId: stepGroupId, BeforeRebirthCount: count}]
			if !ok {
				log.Printf("[CharacterService] Rebirth: no step row for groupId=%d beforeCount=%d", stepGroupId, count)
				rejected = true
				return
			}

			cost.gold += config.CharacterRebirthConsumeGold
			for _, mat := range catalog.MaterialsByGroupId[step.CharacterRebirthMaterialGroupId] {
				cost.addMaterial(mat.MaterialId, mat.Count)
			}
		}
		if !cost.affordable(user, config.ConsumableItemIdForGold) {
			rejected = true
			return
		}

		cost.pay(user, config.ConsumableItemIdForGold)
		log.Printf("[CharacterService] Rebirth: consumed gold=%d materials=%v", cost.gold, cost.materials)

		log.Printf("[CharacterService] Rebirth: characterId=%d count %d -> %d", req.CharacterId, currentCount, targetCount)
		user.CharacterRebirths[req.CharacterId] = store.CharacterRebirthState{
			CharacterId:   req.CharacterId,
			RebirthCount:  targetCount,
			LatestVersion: nowMillis,
		}
	})
	if err != nil {
		log.Printf("[CharacterService] Rebirth error: %v", err)
		return nil, err
	}
	if rejected {
		return nil, APBError(ctx, model.ScreenTransitionTypeStay, model.NetworkMessageCodeProcessFailed)
	}

	return &pb.RebirthResponse{}, nil
}
