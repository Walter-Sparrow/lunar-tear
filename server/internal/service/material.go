package service

import (
	"context"
	"fmt"
	"log"
	"math"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/gameutil"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/runtime"
	"lunar-tear/server/internal/store"
)

type MaterialServiceServer struct {
	pb.UnimplementedMaterialServiceServer
	users    store.UserRepository
	sessions store.SessionRepository
	holder   *runtime.Holder
}

func NewMaterialServiceServer(users store.UserRepository, sessions store.SessionRepository, holder *runtime.Holder) *MaterialServiceServer {
	return &MaterialServiceServer{users: users, sessions: sessions, holder: holder}
}

func (s *MaterialServiceServer) Sell(ctx context.Context, req *pb.MaterialSellRequest) (*pb.MaterialSellResponse, error) {
	log.Printf("[MaterialService] Sell: %d item(s)", len(req.MaterialPossession))

	cat := s.holder.Get()
	catalog := cat.Material
	config := cat.GameConfig
	userId := CurrentUserId(ctx, s.users, s.sessions)

	rejected := false
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		totals := map[int32]int32{}
		totalGold := int64(0)
		for _, item := range req.MaterialPossession {
			mat, ok := catalog.All[item.MaterialId]
			if !ok || !addSellCount(totals, item.MaterialId, item.Count) {
				rejected = true
				return
			}

			gold, fits := gameutil.MulInt32(mat.SellPrice, item.Count)
			if !fits {
				rejected = true
				return
			}
			totalGold += int64(gold)

			if mat.MaterialSaleObtainPossessionId == 0 {
				continue
			}
			for _, row := range catalog.SaleObtain[mat.MaterialSaleObtainPossessionId] {
				if _, fits := gameutil.MulInt32(row.Count, item.Count); !fits {
					rejected = true
					return
				}
			}
		}

		for materialId, count := range totals {
			if !store.HasPossession(user, model.PossessionTypeMaterial, materialId, count) {
				rejected = true
				return
			}
		}
		if int64(user.ConsumableItems[config.ConsumableItemIdForGold])+totalGold > math.MaxInt32 {
			rejected = true
			return
		}

		for _, item := range req.MaterialPossession {
			mat := catalog.All[item.MaterialId]

			user.Materials[item.MaterialId] -= item.Count
			if user.Materials[item.MaterialId] <= 0 {
				delete(user.Materials, item.MaterialId)
			}
			log.Printf("[MaterialService] Sell: materialId=%d x%d -> %d gold", item.MaterialId, item.Count, mat.SellPrice*item.Count)

			if mat.MaterialSaleObtainPossessionId != 0 {
				for _, row := range catalog.SaleObtain[mat.MaterialSaleObtainPossessionId] {
					grantCount := row.Count * item.Count
					store.GrantPossession(user, model.PossessionType(row.PossessionType), row.PossessionId, grantCount)
					log.Printf("[MaterialService] Sell: materialId=%d x%d -> SaleObtain type=%d id=%d +%d", item.MaterialId, item.Count, row.PossessionType, row.PossessionId, grantCount)
				}
			}
		}

		if totalGold > 0 {
			user.ConsumableItems[config.ConsumableItemIdForGold] += int32(totalGold)
			log.Printf("[MaterialService] Sell: total gold +%d", totalGold)
		}
	})
	if err != nil {
		return nil, fmt.Errorf("material sell: %w", err)
	}
	if rejected {
		return nil, APBError(ctx, model.ScreenTransitionTypeStay, model.NetworkMessageCodeProcessFailed)
	}

	return &pb.MaterialSellResponse{}, nil
}

func addSellCount(totals map[int32]int32, id, count int32) bool {
	if count < 1 || totals[id] > math.MaxInt32-count {
		return false
	}
	totals[id] += count

	return true
}
