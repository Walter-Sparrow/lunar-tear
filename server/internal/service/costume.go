package service

import (
	"context"
	"fmt"
	"log"
	"math/rand"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/campaign"
	"lunar-tear/server/internal/costumebonus"
	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/gameutil"
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/runtime"
	"lunar-tear/server/internal/store"
)

type CostumeServiceServer struct {
	pb.UnimplementedCostumeServiceServer
	users    store.UserRepository
	sessions store.SessionRepository
	holder   *runtime.Holder
}

func NewCostumeServiceServer(users store.UserRepository, sessions store.SessionRepository, holder *runtime.Holder) *CostumeServiceServer {
	return &CostumeServiceServer{users: users, sessions: sessions, holder: holder}
}

func (s *CostumeServiceServer) Enhance(ctx context.Context, req *pb.EnhanceRequest) (*pb.EnhanceResponse, error) {
	log.Printf("[CostumeService] Enhance: uuid=%s materials=%v", req.UserCostumeUuid, req.Materials)

	cat := s.holder.Get()
	catalog := cat.Costume
	config := cat.GameConfig
	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()

	isGreatSuccess := false
	surplus := map[int32]int32{}
	rejected := false

	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		costume, ok := user.Costumes[req.UserCostumeUuid]
		if !ok {
			log.Printf("[CostumeService] Enhance: costume uuid=%s not found", req.UserCostumeUuid)
			return
		}

		cm, ok := catalog.Costumes[costume.CostumeId]
		if !ok {
			log.Printf("[CostumeService] Enhance: costume master id=%d not found", costume.CostumeId)
			return
		}

		rateBonus := cat.Campaign.CostumeRateBonus(campaign.CostumeTarget{
			CostumeId:          costume.CostumeId,
			CharacterId:        cm.CharacterId,
			SkillfulWeaponType: cm.SkillfulWeaponType,
		}, cat.Campaign.FilterFor(user, nowMillis))

		thresholds, ok := catalog.ExpByRarity[cm.RarityType]
		if !ok {
			log.Printf("[CostumeService] Enhance: exp thresholds for rarity=%d not found", cm.RarityType)
			return
		}

		var maxLevel int32
		if maxLevelFunc, hasMax := catalog.MaxLevelByRarity[cm.RarityType]; hasMax {
			maxLevel = maxLevelFunc.Evaluate(costume.LimitBreakCount) +
				cat.CharacterRebirth.CostumeLevelLimitUp(cm.CharacterId, user.CharacterRebirths[cm.CharacterId].RebirthCount)
		}

		isGreatSuccess = rollGreatSuccess(rateBonus)
		expMultiplier := int32(1)
		if isGreatSuccess {
			expMultiplier = greatSuccessExpMultiplier
		}

		spend, valid := planEnhanceMaterials(user, req.Materials, catalog.Materials, cm.SkillfulWeaponType,
			config.MaterialSameWeaponExpCoefficientPermil, expMultiplier, gameutil.MaxLevelExp(thresholds, maxLevel)-costume.Exp)
		cost := newUpgradeCost()
		if costFunc, ok := catalog.EnhanceCostByRarity[cm.RarityType]; ok && spend.count > 0 {
			cost.gold = costFunc.Evaluate(spend.count)
		}
		if !valid || !cost.affordable(user, config.ConsumableItemIdForGold) {
			rejected = true
			return
		}

		spend.apply(user)
		surplus = spend.surplus
		user.ConsumableItems[config.ConsumableItemIdForGold] -= cost.gold
		log.Printf("[CostumeService] Enhance: gold cost=%d (materials=%d)", cost.gold, spend.count)

		costume.Exp += spend.exp
		costume.Level, costume.Exp = gameutil.ApplyExpWithMaxLevel(costume.Exp, thresholds, maxLevel)

		costume.LatestVersion = nowMillis
		user.Costumes[req.UserCostumeUuid] = costume
		if spend.count > 0 {
			store.AddPlayHistory(user, model.PlayHistoryTypeCharactersEnhanced, int64(spend.count), nowMillis)
		}
		log.Printf("[CostumeService] Enhance: costumeId=%d +%d exp (great success=%v) -> total=%d level=%d surplus=%v", costume.CostumeId, spend.exp, isGreatSuccess, costume.Exp, costume.Level, surplus)
	})
	if err != nil {
		return nil, fmt.Errorf("costume enhance: %w", err)
	}
	if rejected {
		return nil, APBError(ctx, model.ScreenTransitionTypeStay, model.NetworkMessageCodeProcessFailed)
	}

	return &pb.EnhanceResponse{
		IsGreatSuccess:         isGreatSuccess,
		SurplusEnhanceMaterial: surplus,
	}, nil
}

func (s *CostumeServiceServer) Awaken(ctx context.Context, req *pb.AwakenRequest) (*pb.AwakenResponse, error) {
	log.Printf("[CostumeService] Awaken: uuid=%s materials=%v", req.UserCostumeUuid, req.Materials)

	cat := s.holder.Get()
	catalog := cat.Costume
	config := cat.GameConfig
	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()

	rejected := false
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		costume, ok := user.Costumes[req.UserCostumeUuid]
		if !ok {
			log.Printf("[CostumeService] Awaken: costume uuid=%s not found", req.UserCostumeUuid)
			return
		}

		if _, ok := catalog.AwakenByCostumeId[costume.CostumeId]; !ok {
			log.Printf("[CostumeService] Awaken: no awaken data for costumeId=%d", costume.CostumeId)
			return
		}

		nextStep := costume.AwakenCount + 1
		if nextStep > catalog.AwakenStepCount(costume.CostumeId) {
			rejected = true
			return
		}

		gold := catalog.AwakenGold(costume.CostumeId)
		if !payCostumeAwakenCost(user, req.Materials, catalog.AwakenStepMaterials(costume.CostumeId, nextStep), config.ConsumableItemIdForGold, gold) {
			rejected = true
			return
		}
		log.Printf("[CostumeService] Awaken: gold cost=%d", gold)

		costume.AwakenCount = nextStep
		costume.LatestVersion = nowMillis
		user.Costumes[req.UserCostumeUuid] = costume
		log.Printf("[CostumeService] Awaken: costumeId=%d awakenCount=%d", costume.CostumeId, nextStep)

		catalog.ApplyAwakenEffect(user, req.UserCostumeUuid, costume.CostumeId, nextStep, nowMillis)
	})
	if err != nil {
		return nil, fmt.Errorf("costume awaken: %w", err)
	}
	if rejected {
		return nil, APBError(ctx, model.ScreenTransitionTypeStay, model.NetworkMessageCodeProcessFailed)
	}

	return &pb.AwakenResponse{}, nil
}

func (s *CostumeServiceServer) EnhanceActiveSkill(ctx context.Context, req *pb.EnhanceActiveSkillRequest) (*pb.EnhanceActiveSkillResponse, error) {
	log.Printf("[CostumeService] EnhanceActiveSkill: uuid=%s addLevel=%d", req.UserCostumeUuid, req.AddLevelCount)

	cat := s.holder.Get()
	catalog := cat.Costume
	config := cat.GameConfig
	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()

	rejected := false
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		costume, ok := user.Costumes[req.UserCostumeUuid]
		if !ok {
			log.Printf("[CostumeService] EnhanceActiveSkill: costume uuid=%s not found", req.UserCostumeUuid)
			return
		}

		cm, ok := catalog.Costumes[costume.CostumeId]
		if !ok {
			log.Printf("[CostumeService] EnhanceActiveSkill: costume master id=%d not found", costume.CostumeId)
			return
		}

		groupRows := catalog.ActiveSkillGroupsByGroupId[cm.CostumeActiveSkillGroupId]
		enhanceMatId := int32(-1)
		for _, g := range groupRows {
			if g.CostumeLimitBreakCountLowerLimit <= costume.LimitBreakCount {
				enhanceMatId = g.CostumeActiveSkillEnhancementMaterialId
				break
			}
		}
		if enhanceMatId < 0 {
			log.Printf("[CostumeService] EnhanceActiveSkill: no skill group for costumeId=%d groupId=%d lb=%d",
				costume.CostumeId, cm.CostumeActiveSkillGroupId, costume.LimitBreakCount)
			return
		}

		skill := user.CostumeActiveSkills[req.UserCostumeUuid]
		currentLevel := skill.Level

		maxLevelFunc, ok := catalog.ActiveSkillMaxLevelByRarity[cm.RarityType]
		if !ok {
			log.Printf("[CostumeService] EnhanceActiveSkill: no max level func for rarity=%d", cm.RarityType)
			return
		}
		maxLevel := maxLevelFunc.Evaluate(1)

		if req.AddLevelCount < 1 {
			rejected = true
			return
		}
		addCount := min(req.AddLevelCount, maxLevel-currentLevel)
		if addCount <= 0 {
			log.Printf("[CostumeService] EnhanceActiveSkill: already at max level %d", currentLevel)
			return
		}

		cost := newUpgradeCost()
		for lvl := currentLevel; lvl < currentLevel+addCount; lvl++ {
			for _, mat := range catalog.ActiveSkillEnhanceMats[[2]int32{enhanceMatId, lvl}] {
				cost.addMaterial(mat.MaterialId, mat.Count)
			}

			if costFunc, ok := catalog.ActiveSkillCostByRarity[cm.RarityType]; ok {
				cost.gold += costFunc.Evaluate(lvl + 1)
			}
		}
		if !cost.affordable(user, config.ConsumableItemIdForGold) {
			rejected = true
			return
		}

		cost.pay(user, config.ConsumableItemIdForGold)

		skill.UserCostumeUuid = req.UserCostumeUuid
		skill.Level = currentLevel + addCount
		skill.LatestVersion = nowMillis
		user.CostumeActiveSkills[req.UserCostumeUuid] = skill
		store.AddPlayHistory(user, model.PlayHistoryTypeCharacterSkills, 1, nowMillis)
		log.Printf("[CostumeService] EnhanceActiveSkill: costumeId=%d level %d -> %d", costume.CostumeId, currentLevel, skill.Level)
	})
	if err != nil {
		return nil, fmt.Errorf("costume enhance active skill: %w", err)
	}
	if rejected {
		return nil, APBError(ctx, model.ScreenTransitionTypeStay, model.NetworkMessageCodeProcessFailed)
	}

	return &pb.EnhanceActiveSkillResponse{}, nil
}

func (s *CostumeServiceServer) LimitBreak(ctx context.Context, req *pb.LimitBreakRequest) (*pb.LimitBreakResponse, error) {
	log.Printf("[CostumeService] LimitBreak: uuid=%s materials=%v", req.UserCostumeUuid, req.Materials)

	cat := s.holder.Get()
	catalog := cat.Costume
	config := cat.GameConfig
	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()

	rejected := false
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		costume, ok := user.Costumes[req.UserCostumeUuid]
		if !ok {
			log.Printf("[CostumeService] LimitBreak: costume uuid=%s not found", req.UserCostumeUuid)
			return
		}

		if costume.LimitBreakCount >= config.CostumeLimitBreakAvailableCount {
			log.Printf("[CostumeService] LimitBreak: already at max limit break %d", costume.LimitBreakCount)
			return
		}

		cm, ok := catalog.Costumes[costume.CostumeId]
		if !ok {
			log.Printf("[CostumeService] LimitBreak: costume master id=%d not found", costume.CostumeId)
			return
		}

		cost := newUpgradeCost()
		accepted, requiredCount := catalog.LimitBreakMaterials(cm)
		totalMaterialCount := int32(0)
		for materialId, count := range req.Materials {
			if count < 1 || !accepted[materialId] {
				rejected = true
				return
			}
			cost.addMaterial(materialId, count)
			totalMaterialCount += count
		}
		if costFunc, ok := catalog.LimitBreakCostByRarity[cm.RarityType]; ok && totalMaterialCount > 0 {
			cost.gold = costFunc.Evaluate(totalMaterialCount)
		}
		if totalMaterialCount != requiredCount || !cost.affordable(user, config.ConsumableItemIdForGold) {
			rejected = true
			return
		}

		cost.pay(user, config.ConsumableItemIdForGold)
		log.Printf("[CostumeService] LimitBreak: gold cost=%d", cost.gold)

		costume.LimitBreakCount++
		costume.LatestVersion = nowMillis
		user.Costumes[req.UserCostumeUuid] = costume
		store.AddPlayHistory(user, model.PlayHistoryTypeCharactersAscended, 1, nowMillis)
		log.Printf("[CostumeService] LimitBreak: costumeId=%d limitBreak -> %d", costume.CostumeId, costume.LimitBreakCount)
	})
	if err != nil {
		return nil, fmt.Errorf("costume limit break: %w", err)
	}
	if rejected {
		return nil, APBError(ctx, model.ScreenTransitionTypeStay, model.NetworkMessageCodeProcessFailed)
	}

	return &pb.LimitBreakResponse{}, nil
}

func (s *CostumeServiceServer) UnlockLotteryEffectSlot(ctx context.Context, req *pb.UnlockLotteryEffectSlotRequest) (*pb.UnlockLotteryEffectSlotResponse, error) {
	log.Printf("[CostumeService] UnlockLotteryEffectSlot: uuid=%s slot=%d", req.UserCostumeUuid, req.SlotNumber)

	cat := s.holder.Get()
	catalog := cat.Costume
	config := cat.GameConfig
	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()

	rejected := false
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		costume, ok := user.Costumes[req.UserCostumeUuid]
		if !ok {
			log.Printf("[CostumeService] UnlockLotteryEffectSlot: costume uuid=%s not found", req.UserCostumeUuid)
			return
		}

		effectRow, ok := catalog.LotteryEffects[[2]int32{costume.CostumeId, req.SlotNumber}]
		if !ok {
			log.Printf("[CostumeService] UnlockLotteryEffectSlot: no lottery effect for costumeId=%d slot=%d", costume.CostumeId, req.SlotNumber)
			return
		}

		key := store.CostumeLotteryEffectKey{
			UserCostumeUuid: req.UserCostumeUuid,
			SlotNumber:      req.SlotNumber,
		}
		if _, unlocked := user.CostumeLotteryEffects[key]; unlocked {
			rejected = true
			return
		}

		cost := newUpgradeCost()
		cost.gold = config.CostumeLotteryEffectUnlockSlotConsumeGold
		for _, mat := range catalog.LotteryEffectMats[effectRow.CostumeLotteryEffectUnlockMaterialGroupId] {
			cost.addMaterial(mat.MaterialId, mat.Count)
		}
		if !cost.affordable(user, config.ConsumableItemIdForGold) {
			rejected = true
			return
		}

		cost.pay(user, config.ConsumableItemIdForGold)
		user.CostumeLotteryEffects[key] = store.CostumeLotteryEffectState{
			UserCostumeUuid: req.UserCostumeUuid,
			SlotNumber:      req.SlotNumber,
			OddsNumber:      0,
			LatestVersion:   nowMillis,
		}

		costume.CostumeLotteryEffectUnlockedSlotCount++
		costume.LatestVersion = nowMillis
		user.Costumes[req.UserCostumeUuid] = costume
		log.Printf("[CostumeService] UnlockLotteryEffectSlot: costumeId=%d slot=%d unlocked slotCount=%d", costume.CostumeId, req.SlotNumber, costume.CostumeLotteryEffectUnlockedSlotCount)
	})
	if err != nil {
		return nil, fmt.Errorf("costume unlock lottery effect slot: %w", err)
	}
	if rejected {
		return nil, APBError(ctx, model.ScreenTransitionTypeStay, model.NetworkMessageCodeProcessFailed)
	}

	return &pb.UnlockLotteryEffectSlotResponse{}, nil
}

func (s *CostumeServiceServer) DrawLotteryEffect(ctx context.Context, req *pb.DrawLotteryEffectRequest) (*pb.DrawLotteryEffectResponse, error) {
	log.Printf("[CostumeService] DrawLotteryEffect: uuid=%s slot=%d", req.UserCostumeUuid, req.SlotNumber)

	cat := s.holder.Get()
	catalog := cat.Costume
	config := cat.GameConfig
	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()

	rejected := false
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		costume, ok := user.Costumes[req.UserCostumeUuid]
		if !ok {
			log.Printf("[CostumeService] DrawLotteryEffect: costume uuid=%s not found", req.UserCostumeUuid)
			return
		}

		effectRow, ok := catalog.LotteryEffects[[2]int32{costume.CostumeId, req.SlotNumber}]
		if !ok {
			log.Printf("[CostumeService] DrawLotteryEffect: no lottery effect for costumeId=%d slot=%d", costume.CostumeId, req.SlotNumber)
			return
		}

		oddsPool := catalog.LotteryEffectOdds[effectRow.CostumeLotteryEffectOddsGroupId]
		if len(oddsPool) == 0 {
			log.Printf("[CostumeService] DrawLotteryEffect: empty odds pool for groupId=%d", effectRow.CostumeLotteryEffectOddsGroupId)
			return
		}

		key := store.CostumeLotteryEffectKey{
			UserCostumeUuid: req.UserCostumeUuid,
			SlotNumber:      req.SlotNumber,
		}
		if _, unlocked := user.CostumeLotteryEffects[key]; !unlocked {
			rejected = true
			return
		}

		cost := newUpgradeCost()
		cost.gold = config.CostumeLotteryEffectDrawSlotConsumeGold
		for _, mat := range catalog.LotteryEffectMats[effectRow.CostumeLotteryEffectDrawMaterialGroupId] {
			cost.addMaterial(mat.MaterialId, mat.Count)
		}
		if !cost.affordable(user, config.ConsumableItemIdForGold) {
			rejected = true
			return
		}

		cost.pay(user, config.ConsumableItemIdForGold)

		totalWeight := int32(0)
		for _, row := range oddsPool {
			totalWeight += row.Weight
		}
		roll := rand.Int31n(totalWeight)
		var picked masterdata.EntityMCostumeLotteryEffectOddsGroup
		for _, row := range oddsPool {
			roll -= row.Weight
			if roll < 0 {
				picked = row
				break
			}
		}

		existing := user.CostumeLotteryEffects[key]
		if existing.OddsNumber == 0 {
			existing.UserCostumeUuid = req.UserCostumeUuid
			existing.SlotNumber = req.SlotNumber
			existing.OddsNumber = picked.OddsNumber
			existing.LatestVersion = nowMillis
			user.CostumeLotteryEffects[key] = existing
		} else {
			user.CostumeLotteryEffectPending[req.UserCostumeUuid] = store.CostumeLotteryEffectPendingState{
				UserCostumeUuid: req.UserCostumeUuid,
				SlotNumber:      req.SlotNumber,
				OddsNumber:      picked.OddsNumber,
				LatestVersion:   nowMillis,
			}
		}

		log.Printf("[CostumeService] DrawLotteryEffect: costumeId=%d slot=%d drew oddsNumber=%d type=%d targetId=%d firstDraw=%v",
			costume.CostumeId, req.SlotNumber, picked.OddsNumber, picked.CostumeLotteryEffectType, picked.CostumeLotteryEffectTargetId, existing.OddsNumber == 0)
	})
	if err != nil {
		return nil, fmt.Errorf("costume draw lottery effect: %w", err)
	}
	if rejected {
		return nil, APBError(ctx, model.ScreenTransitionTypeStay, model.NetworkMessageCodeProcessFailed)
	}

	return &pb.DrawLotteryEffectResponse{}, nil
}

func (s *CostumeServiceServer) ConfirmLotteryEffect(ctx context.Context, req *pb.ConfirmLotteryEffectRequest) (*pb.ConfirmLotteryEffectResponse, error) {
	log.Printf("[CostumeService] ConfirmLotteryEffect: uuid=%s accept=%v", req.UserCostumeUuid, req.IsAccept)

	userId := CurrentUserId(ctx, s.users, s.sessions)
	nowMillis := gametime.NowMillis()

	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		pending, ok := user.CostumeLotteryEffectPending[req.UserCostumeUuid]
		if !ok {
			log.Printf("[CostumeService] ConfirmLotteryEffect: no pending for uuid=%s", req.UserCostumeUuid)
			return
		}

		if req.IsAccept {
			key := store.CostumeLotteryEffectKey{
				UserCostumeUuid: pending.UserCostumeUuid,
				SlotNumber:      pending.SlotNumber,
			}
			effect := user.CostumeLotteryEffects[key]
			effect.UserCostumeUuid = pending.UserCostumeUuid
			effect.SlotNumber = pending.SlotNumber
			effect.OddsNumber = pending.OddsNumber
			effect.LatestVersion = nowMillis
			user.CostumeLotteryEffects[key] = effect
			log.Printf("[CostumeService] ConfirmLotteryEffect: accepted oddsNumber=%d for slot=%d", pending.OddsNumber, pending.SlotNumber)
		} else {
			log.Printf("[CostumeService] ConfirmLotteryEffect: rejected oddsNumber=%d for slot=%d", pending.OddsNumber, pending.SlotNumber)
		}

		delete(user.CostumeLotteryEffectPending, req.UserCostumeUuid)
	})
	if err != nil {
		return nil, fmt.Errorf("costume confirm lottery effect: %w", err)
	}

	return &pb.ConfirmLotteryEffectResponse{}, nil
}

func (s *CostumeServiceServer) RegisterLevelBonusConfirmed(ctx context.Context, req *pb.RegisterLevelBonusConfirmedRequest) (*pb.RegisterLevelBonusConfirmedResponse, error) {
	log.Printf("[CostumeService] RegisterLevelBonusConfirmed: costumeId=%d level=%d", req.CostumeId, req.Level)

	catalog := s.holder.Get().CostumeBonus
	userId := CurrentUserId(ctx, s.users, s.sessions)

	rejected := false
	_, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		released, owned := costumebonus.ReleasedLevelsByCostumeId(catalog, user.Costumes)[req.CostumeId]
		if !owned {
			log.Printf("[CostumeService] RegisterLevelBonusConfirmed: costumeId=%d not owned", req.CostumeId)
			rejected = true
			return
		}

		confirmed := costumebonus.ConfirmedLevel(catalog, req.CostumeId, user.CostumeLevelBonusSeenLevels[req.CostumeId])
		level, raised := costumebonus.RaiseConfirmedLevel(confirmed, req.Level, released.Level)
		if !raised {
			log.Printf("[CostumeService] RegisterLevelBonusConfirmed: costumeId=%d level=%d outside (%d, %d], unchanged", req.CostumeId, req.Level, confirmed, released.Level)
			return
		}

		user.CostumeLevelBonusSeenLevels[req.CostumeId] = level
	})
	if err != nil {
		return nil, fmt.Errorf("costume register level bonus confirmed: %w", err)
	}
	if rejected {
		return nil, APBError(ctx, model.ScreenTransitionTypeStay, model.NetworkMessageCodeProcessFailed)
	}

	return &pb.RegisterLevelBonusConfirmedResponse{}, nil
}

func payCostumeAwakenCost(user *store.UserState, requested map[int32]int32, allowed []masterdata.EntityMCostumeAwakenMaterialGroup, goldId, gold int32) bool {
	if len(requested) != 1 {
		return false
	}

	// Each master material row is an alternative for the current awakening step.
	for _, mat := range allowed {
		if count := requested[mat.MaterialId]; count > 0 && count == mat.Count {
			cost := newUpgradeCost()
			cost.addMaterial(mat.MaterialId, mat.Count)
			cost.gold = gold
			if !cost.affordable(user, goldId) {
				return false
			}
			cost.pay(user, goldId)
			return true
		}
	}

	return false
}
