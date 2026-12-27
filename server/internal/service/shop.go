package service

import (
	"context"
	"fmt"
	"log"
	"math"
	"time"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/gameutil"
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/runtime"
	"lunar-tear/server/internal/store"

	"google.golang.org/protobuf/types/known/emptypb"
)

type ShopServiceServer struct {
	pb.UnimplementedShopServiceServer
	users    store.UserRepository
	sessions store.SessionRepository
	holder   *runtime.Holder
}

func NewShopServiceServer(users store.UserRepository, sessions store.SessionRepository, holder *runtime.Holder) *ShopServiceServer {
	return &ShopServiceServer{users: users, sessions: sessions, holder: holder}
}

func (s *ShopServiceServer) Buy(ctx context.Context, req *pb.BuyRequest) (*pb.BuyResponse, error) {
	log.Printf("[ShopService] Buy: shopId=%d items=%v", req.ShopId, req.ShopItems)

	cat := s.holder.Get()
	catalog := cat.Shop
	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()

	soldOut := false
	rejection := model.NetworkMessageCode(0)
	overflow := []*pb.Possession{}
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		restockShopItems(catalog, user, nowMillis)

		prices := map[[2]int32]int64{}
		for shopItemId, qty := range req.ShopItems {
			item, ok := catalog.Items[shopItemId]
			if !ok || !isValidShopQuantity(cat, user, shopItemId, qty) {
				rejection = model.NetworkMessageCodeProcessFailed
				return
			}
			if exceedsShopStock(catalog, user, shopItemId, qty) {
				soldOut = true
				return
			}

			totalPrice, _ := gameutil.MulInt32(item.Price, qty)
			prices[[2]int32{item.PriceType, item.PriceId}] += int64(totalPrice)
		}
		for key, amount := range prices {
			if amount > math.MaxInt32 || !store.HasPrice(user, key[0], key[1], int32(amount)) {
				rejection = shopPriceRejection(key[0])
				return
			}
		}

		for shopItemId, qty := range req.ShopItems {
			item := catalog.Items[shopItemId]

			totalPrice := item.Price * qty
			if err := store.DeductPrice(user, item.PriceType, item.PriceId, totalPrice); err != nil {
				log.Printf("[ShopService] Buy: deduct failed shopItemId=%d: %v", shopItemId, err)
				continue
			}

			overflow = append(overflow, grantShopContents(cat, user, shopItemId, qty, nowMillis)...)

			applyShopContentEffects(cat, user, shopItemId, qty, nowMillis)
			grantShopMissions(cat, user, shopItemId, nowMillis)

			si := user.ShopItems[shopItemId]
			si.ShopItemId = shopItemId
			si.BoughtCount += qty
			si.LatestBoughtCountChangedDatetime = nowMillis
			si.LatestVersion = nowMillis
			user.ShopItems[shopItemId] = si

			countShopPurchase(catalog, user, shopItemId, nowMillis)
		}
	})
	if err != nil {
		return nil, fmt.Errorf("shop buy: %w", err)
	}
	if soldOut {
		return nil, APBError(ctx, model.ScreenTransitionTypeStay, model.NetworkMessageCodeProcessFailed)
	}
	if rejection != 0 {
		return nil, APBError(ctx, model.ScreenTransitionTypeStay, rejection)
	}

	return &pb.BuyResponse{
		OverflowPossession: overflow,
	}, nil
}

func (s *ShopServiceServer) RefreshUserData(ctx context.Context, req *pb.RefreshRequest) (*pb.RefreshResponse, error) {
	log.Printf("[ShopService] RefreshUserData: isGemUsed=%v", req.IsGemUsed)

	catalog := s.holder.Get().Shop
	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()

	lackGem := false
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		if req.IsGemUsed {
			price := catalog.RefreshGemPrice(user.ShopReplaceable.LineupUpdateCount)
			if err := store.DeductPrice(user, model.PriceTypeGem, 0, price); err != nil {
				log.Printf("[ShopService] RefreshUserData: %v", err)
				lackGem = true
				return
			}
		}

		if len(user.ShopReplaceableLineup) == 0 && len(catalog.ItemShopPool) > 0 {
			for i, itemId := range catalog.ItemShopPool {
				slot := int32(i + 1)
				user.ShopReplaceableLineup[slot] = store.UserShopReplaceableLineupState{
					SlotNumber:    slot,
					ShopItemId:    itemId,
					LatestVersion: nowMillis,
				}
			}
		}
		if req.IsGemUsed {
			user.ShopReplaceable.LineupUpdateCount++
			user.ShopReplaceable.LatestLineupUpdateDatetime = nowMillis
			for _, itemId := range catalog.ItemShopPool {
				if si, ok := user.ShopItems[itemId]; ok {
					si.BoughtCount = 0
					si.LatestVersion = nowMillis
					user.ShopItems[itemId] = si
				}
			}
		}
	})
	if err != nil {
		return nil, fmt.Errorf("shop refresh: %w", err)
	}
	if lackGem {
		return nil, APBError(ctx, model.ScreenTransitionTypeStay, model.NetworkMessageCodeNotEnoughGem)
	}

	return &pb.RefreshResponse{}, nil
}

func (s *ShopServiceServer) GetCesaLimit(_ context.Context, _ *emptypb.Empty) (*pb.GetCesaLimitResponse, error) {
	log.Printf("[ShopService] GetCesaLimit")
	return &pb.GetCesaLimitResponse{
		CesaLimit: []*pb.CesaLimit{},
	}, nil
}

func (s *ShopServiceServer) CreatePurchaseTransaction(ctx context.Context, req *pb.CreatePurchaseTransactionRequest) (*pb.CreatePurchaseTransactionResponse, error) {
	log.Printf("[ShopService] CreatePurchaseTransaction: shopId=%d shopItemId=%d productId=%s",
		req.ShopId, req.ShopItemId, req.ProductId)

	cat := s.holder.Get()
	catalog := cat.Shop
	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()

	soldOut := false
	rejection := model.NetworkMessageCode(0)
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		item, ok := catalog.Items[req.ShopItemId]
		if !ok {
			log.Printf("[ShopService] CreatePurchaseTransaction: unknown shopItemId=%d", req.ShopItemId)
			return
		}

		restockShopItems(catalog, user, nowMillis)
		if exceedsShopStock(catalog, user, req.ShopItemId, 1) {
			soldOut = true
			return
		}

		if err := store.DeductPrice(user, item.PriceType, item.PriceId, item.Price); err != nil {
			log.Printf("[ShopService] CreatePurchaseTransaction: deduct failed: %v", err)
			rejection = shopPriceRejection(item.PriceType)
			return
		}

		grantShopContents(cat, user, req.ShopItemId, 1, nowMillis)

		applyShopContentEffects(cat, user, req.ShopItemId, 1, nowMillis)
		grantShopMissions(cat, user, req.ShopItemId, nowMillis)

		si := user.ShopItems[req.ShopItemId]
		si.ShopItemId = req.ShopItemId
		si.BoughtCount++
		si.LatestBoughtCountChangedDatetime = nowMillis
		si.LatestVersion = nowMillis
		user.ShopItems[req.ShopItemId] = si

		countShopPurchase(catalog, user, req.ShopItemId, nowMillis)
	})
	if err != nil {
		return nil, fmt.Errorf("create purchase transaction: %w", err)
	}
	if soldOut {
		return nil, APBError(ctx, model.ScreenTransitionTypeStay, model.NetworkMessageCodeProcessFailed)
	}
	if rejection != 0 {
		return nil, APBError(ctx, model.ScreenTransitionTypeStay, rejection)
	}

	txId := fmt.Sprintf("tx_%d_%d_%d", userId, req.ShopItemId, nowMillis)

	return &pb.CreatePurchaseTransactionResponse{
		PurchaseTransactionId: txId,
	}, nil
}

func (s *ShopServiceServer) PurchaseGooglePlayStoreProduct(ctx context.Context, req *pb.PurchaseGooglePlayStoreProductRequest) (*pb.PurchaseGooglePlayStoreProductResponse, error) {
	log.Printf("[ShopService] PurchaseGooglePlayStoreProduct: txId=%s", req.PurchaseTransactionId)

	userId := CurrentUserId(ctx, s.users, s.sessions)
	_, err := s.users.LoadUser(userId)
	if err != nil {
		return nil, fmt.Errorf("purchase google play: %w", err)
	}

	return &pb.PurchaseGooglePlayStoreProductResponse{
		OverflowPossession: []*pb.Possession{},
	}, nil
}

func countShopPurchase(catalog *masterdata.ShopCatalog, user *store.UserState, shopItemId int32, nowMillis int64) {
	switch catalog.GroupTypeByItem[shopItemId] {
	case model.ShopGroupTypeItemShop:
		store.AddPlayHistory(user, model.PlayHistoryTypeItemShopPurchases, 1, nowMillis)
	case model.ShopGroupTypeExchangeShop:
		store.AddPlayHistory(user, model.PlayHistoryTypeExchangeTrades, 1, nowMillis)
	}
}

func applyShopContentEffects(cat *runtime.Catalogs, user *store.UserState, shopItemId, qty int32, nowMillis int64) {
	for _, effect := range cat.Shop.Effects[shopItemId] {
		if !applyRecoveryEffect(cat, user, effect.EffectTargetType, effect.EffectValueType, effect.EffectValue, qty, nowMillis) {
			log.Printf("[ShopService] unhandled effect: shopItemId=%d targetType=%d", shopItemId, effect.EffectTargetType)
		}
	}
}

func grantShopMissions(cat *runtime.Catalogs, user *store.UserState, shopItemId int32, nowMillis int64) {
	for _, pack := range cat.Shop.MissionPacks[shopItemId] {
		cat.Mission.Grant(user, pack.MissionGroupId, time.UnixMilli(nowMillis))
	}
}

// The client reads BoughtCount as stored, so the reset has to be written here.
func restockShopItems(catalog *masterdata.ShopCatalog, user *store.UserState, nowMillis int64) {
	for shopItemId, si := range user.ShopItems {
		stock, ok := catalog.LimitedStock[catalog.Items[shopItemId].ShopItemLimitedStockId]
		if !ok || !stock.Expired(si.BoughtCount, si.LatestBoughtCountChangedDatetime, nowMillis) {
			continue
		}

		si.BoughtCount = 0
		si.LatestBoughtCountChangedDatetime = nowMillis
		si.LatestVersion = nowMillis
		user.ShopItems[shopItemId] = si
	}
}

func exceedsShopStock(catalog *masterdata.ShopCatalog, user *store.UserState, shopItemId, qty int32) bool {
	stock, ok := catalog.LimitedStock[catalog.Items[shopItemId].ShopItemLimitedStockId]
	if !ok || !stock.IsEnforced() {
		return false
	}

	return int64(user.ShopItems[shopItemId].BoughtCount)+int64(qty) > int64(stock.MaxCount)
}

func isValidShopQuantity(cat *runtime.Catalogs, user *store.UserState, shopItemId, qty int32) bool {
	if qty < 1 || int64(user.ShopItems[shopItemId].BoughtCount)+int64(qty) > math.MaxInt32 {
		return false
	}

	if _, fits := gameutil.MulInt32(cat.Shop.Items[shopItemId].Price, qty); !fits {
		return false
	}

	for _, content := range cat.Shop.Contents[shopItemId] {
		if _, fits := gameutil.MulInt32(content.Count, qty); !fits {
			return false
		}
	}

	return true
}

func shopPriceRejection(priceType int32) model.NetworkMessageCode {
	if priceType == model.PriceTypeGem || priceType == model.PriceTypePaidGem {
		return model.NetworkMessageCodeNotEnoughGem
	}

	return model.NetworkMessageCodeProcessFailed
}

// Weapons and parts beyond the possession cap go to the gift box with the text
// naming the shop; shops without such a text keep the plain grant.
func grantShopContents(cat *runtime.Catalogs, user *store.UserState, shopItemId, qty int32, nowMillis int64) []*pb.Possession {
	granter := cat.QuestHandler.Granter
	textId, hasText := shopOverflowGiftText(cat.Shop.GroupTypeByItem[shopItemId])

	var overflowed []*pb.Possession
	for _, content := range cat.Shop.Contents[shopItemId] {
		possessionType := model.PossessionType(content.PossessionType)
		total := content.Count * qty
		switch possessionType {
		case model.PossessionTypeCostume, model.PossessionTypeCompanion, model.PossessionTypeCompanionEnhanced:
			grantShopContentWithDuplicateExchange(cat, user, possessionType, content.PossessionId, total, nowMillis)
			continue
		}
		if !hasText || !isCountedEquipment(possessionType) {
			granter.GrantFull(user, possessionType, content.PossessionId, total, nowMillis)
			continue
		}

		var overflow int32
		for i := int32(0); i < total; i++ {
			if isPossessionAtLimit(user, cat.GameConfig, possessionType) {
				overflow++
				continue
			}

			granter.GrantFull(user, possessionType, content.PossessionId, 1, nowMillis)
		}
		// A claimed weapon or parts gift grants a single unit whatever its count.
		for range overflow {
			addGift(user, content.PossessionType, content.PossessionId, 1, textId, nowMillis)
		}
		if overflow > 0 {
			overflowed = append(overflowed, &pb.Possession{
				PossessionType: content.PossessionType,
				PossessionId:   content.PossessionId,
				Count:          overflow,
			})
		}
	}

	return overflowed
}

func grantShopContentWithDuplicateExchange(cat *runtime.Catalogs, user *store.UserState, possessionType model.PossessionType, possessionId, count int32, nowMillis int64) {
	if count <= 0 {
		return
	}

	granter := cat.QuestHandler.Granter
	if granter.GrantFull(user, possessionType, possessionId, count, nowMillis) {
		count--
	}
	if count == 0 {
		return
	}

	var rewards []model.DupExchangeEntry
	switch possessionType {
	case model.PossessionTypeCostume:
		rewards = cat.DupExchange[possessionId]
	case model.PossessionTypeCompanion:
		rewards = cat.CompanionDupExchange[possessionId]
	case model.PossessionTypeCompanionEnhanced:
		companionId := possessionId
		if template, ok := granter.CompanionEnhancedById[possessionId]; ok {
			companionId = template.CompanionId
		}
		rewards = cat.CompanionDupExchange[companionId]
	}

	for _, reward := range rewards {
		possessionType := model.PossessionType(reward.PossessionType)
		var balance int32
		switch possessionType {
		case model.PossessionTypeMaterial:
			balance = user.Materials[reward.PossessionId]
		case model.PossessionTypeConsumableItem:
			balance = user.ConsumableItems[reward.PossessionId]
		case model.PossessionTypeImportantItem:
			balance = user.ImportantItems[reward.PossessionId]
		case model.PossessionTypePaidGem:
			balance = user.Gem.PaidGem
		case model.PossessionTypeFreeGem:
			balance = user.Gem.FreeGem
		}

		amount := min(int64(reward.Count)*int64(count), math.MaxInt32-int64(balance), math.MaxInt32)
		if amount > 0 {
			store.GrantPossession(user, possessionType, reward.PossessionId, int32(amount))
		}
	}
}

func shopOverflowGiftText(groupType int32) (model.GiftTextId, bool) {
	switch groupType {
	case model.ShopGroupTypePremiumShop:
		return model.GiftTextIdPremiumShopOverflow, true
	case model.ShopGroupTypeExchangeShop:
		return model.GiftTextIdExchangeShopOverflow, true
	}

	return 0, false
}

func isCountedEquipment(possessionType model.PossessionType) bool {
	switch possessionType {
	case model.PossessionTypeWeapon, model.PossessionTypeWeaponEnhanced, model.PossessionTypeParts, model.PossessionTypePartsEnhanced:
		return true
	}

	return false
}
