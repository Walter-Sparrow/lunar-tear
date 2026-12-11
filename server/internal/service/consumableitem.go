package service

import (
	"context"
	"fmt"
	"log"
	"math"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/gameutil"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/runtime"
	"lunar-tear/server/internal/store"
)

type ConsumableItemServiceServer struct {
	pb.UnimplementedConsumableItemServiceServer
	users    store.UserRepository
	sessions store.SessionRepository
	holder   *runtime.Holder
}

func NewConsumableItemServiceServer(users store.UserRepository, sessions store.SessionRepository, holder *runtime.Holder) *ConsumableItemServiceServer {
	return &ConsumableItemServiceServer{users: users, sessions: sessions, holder: holder}
}

func (s *ConsumableItemServiceServer) UseEffectItem(ctx context.Context, req *pb.ConsumableItemUseEffectItemRequest) (*pb.ConsumableItemUseEffectItemResponse, error) {
	log.Printf("[ConsumableItemService] UseEffectItem: consumableItemId=%d count=%d", req.ConsumableItemId, req.Count)

	cat := s.holder.Get()
	catalog := cat.ConsumableItem
	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()

	rejected := false
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		if _, ok := catalog.All[req.ConsumableItemId]; !ok {
			log.Printf("[ConsumableItemService] UseEffectItem: unknown consumableItemId=%d", req.ConsumableItemId)
			return
		}
		if req.Count < 1 || !store.HasPossession(user, model.PossessionTypeConsumableItem, req.ConsumableItemId, req.Count) {
			log.Printf("[ConsumableItemService] UseEffectItem: invalid or insufficient consumableItemId=%d need=%d", req.ConsumableItemId, req.Count)
			rejected = true
			return
		}

		user.ConsumableItems[req.ConsumableItemId] -= req.Count
		if user.ConsumableItems[req.ConsumableItemId] <= 0 {
			delete(user.ConsumableItems, req.ConsumableItemId)
		}

		for _, effect := range catalog.Effects[req.ConsumableItemId] {
			if !applyRecoveryEffect(cat, user, effect.EffectTargetType, effect.EffectValueType, effect.EffectValue, req.Count, nowMillis) {
				log.Printf("[ConsumableItemService] UseEffectItem: unhandled effect targetType=%d valueType=%d value=%d itemId=%d",
					effect.EffectTargetType, effect.EffectValueType, effect.EffectValue, req.ConsumableItemId)
			}
		}
	})
	if err != nil {
		return nil, fmt.Errorf("consumable item use effect item: %w", err)
	}
	if rejected {
		return nil, APBError(ctx, model.ScreenTransitionTypeStay, model.NetworkMessageCodeProcessFailed)
	}

	return &pb.ConsumableItemUseEffectItemResponse{}, nil
}

func (s *ConsumableItemServiceServer) Sell(ctx context.Context, req *pb.ConsumableItemSellRequest) (*pb.ConsumableItemSellResponse, error) {
	log.Printf("[ConsumableItemService] Sell: %d item(s)", len(req.ConsumableItemPossession))

	cat := s.holder.Get()
	catalog := cat.ConsumableItem
	config := cat.GameConfig
	userId := CurrentUserId(ctx, s.users, s.sessions)

	rejected := false
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		totals := map[int32]int32{}
		totalGold := int64(0)
		for _, item := range req.ConsumableItemPossession {
			row, ok := catalog.All[item.ConsumableItemId]
			if !ok || !addSellCount(totals, item.ConsumableItemId, item.Count) {
				rejected = true
				return
			}

			gold, fits := gameutil.MulInt32(row.SellPrice, item.Count)
			if !fits {
				rejected = true
				return
			}
			totalGold += int64(gold)
		}

		for itemId, count := range totals {
			if !store.HasPossession(user, model.PossessionTypeConsumableItem, itemId, count) {
				rejected = true
				return
			}
		}
		if int64(user.ConsumableItems[config.ConsumableItemIdForGold])+totalGold > math.MaxInt32 {
			rejected = true
			return
		}

		for _, item := range req.ConsumableItemPossession {
			user.ConsumableItems[item.ConsumableItemId] -= item.Count
			if user.ConsumableItems[item.ConsumableItemId] <= 0 {
				delete(user.ConsumableItems, item.ConsumableItemId)
			}
			log.Printf("[ConsumableItemService] Sell: consumableItemId=%d x%d", item.ConsumableItemId, item.Count)
		}

		if totalGold > 0 {
			user.ConsumableItems[config.ConsumableItemIdForGold] += int32(totalGold)
			log.Printf("[ConsumableItemService] Sell: total gold +%d", totalGold)
		}
	})
	if err != nil {
		return nil, fmt.Errorf("consumable item sell: %w", err)
	}
	if rejected {
		return nil, APBError(ctx, model.ScreenTransitionTypeStay, model.NetworkMessageCodeProcessFailed)
	}

	return &pb.ConsumableItemSellResponse{}, nil
}
