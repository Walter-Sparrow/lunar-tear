package questflow

import (
	"lunar-tear/server/internal/campaign"
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

type RewardGrant struct {
	PossessionType model.PossessionType
	PossessionId   int32
	Count          int32
	IsAutoSale     bool
}

type FinishOutcome struct {
	DropRewards                  []RewardGrant
	FirstClearRewards            []RewardGrant
	ReplayFlowFirstClearRewards  []RewardGrant
	MissionClearRewards          []RewardGrant
	MissionClearCompleteRewards  []RewardGrant
	BigWinClearedQuestMissionIds []int32
	IsBigWin                     bool
	ChangedWeaponStoryIds        []int32
}

type QuestHandler struct {
	*masterdata.QuestCatalog
	Config                         *masterdata.GameConfig
	Granter                        *store.PossessionGranter
	SideStoryChapterByEventQuestId map[int32]int32
	Campaigns                      *campaign.Catalog
	CharacterRebirth               *masterdata.CharacterRebirthCatalog
}

func NewQuestHandler(catalog *masterdata.QuestCatalog, config *masterdata.GameConfig, sideStory *masterdata.SideStoryCatalog, campaigns *campaign.Catalog, characterRebirth *masterdata.CharacterRebirthCatalog) *QuestHandler {
	granter := BuildGranter(catalog, config)
	var sideStoryChapters map[int32]int32
	if sideStory != nil {
		sideStoryChapters = sideStory.ChapterByEventQuestId
	}
	return &QuestHandler{
		QuestCatalog:                   catalog,
		Config:                         config,
		Granter:                        granter,
		SideStoryChapterByEventQuestId: sideStoryChapters,
		Campaigns:                      campaigns,
		CharacterRebirth:               characterRebirth,
	}
}

func BuildGranter(catalog *masterdata.QuestCatalog, config *masterdata.GameConfig) *store.PossessionGranter {
	costumeById := make(map[int32]store.CostumeRef, len(catalog.CostumeById))
	for id, cm := range catalog.CostumeById {
		costumeById[id] = store.CostumeRef{CharacterId: cm.CharacterId, RarityType: cm.RarityType}
	}
	weaponById := make(map[int32]store.WeaponRef, len(catalog.WeaponById))
	for id, wm := range catalog.WeaponById {
		weaponById[id] = store.WeaponRef{
			WeaponSkillGroupId:                 wm.WeaponSkillGroupId,
			WeaponAbilityGroupId:               wm.WeaponAbilityGroupId,
			WeaponStoryReleaseConditionGroupId: wm.WeaponStoryReleaseConditionGroupId,
		}
	}
	releaseConditions := make(map[int32][]store.WeaponStoryReleaseCond, len(catalog.ReleaseConditionsByGroupId))
	for groupId, rows := range catalog.ReleaseConditionsByGroupId {
		conds := make([]store.WeaponStoryReleaseCond, len(rows))
		for i, r := range rows {
			conds[i] = store.WeaponStoryReleaseCond{
				StoryIndex:                      r.StoryIndex,
				WeaponStoryReleaseConditionType: model.WeaponStoryReleaseConditionType(r.WeaponStoryReleaseConditionType),
				ConditionValue:                  r.ConditionValue,
			}
		}
		releaseConditions[groupId] = conds
	}
	partsById := make(map[int32]store.PartsRef, len(catalog.PartsById))
	for id, p := range catalog.PartsById {
		partsById[id] = store.PartsRef{
			PartsGroupId:                  p.PartsGroupId,
			RarityType:                    p.RarityType,
			PartsInitialLotteryId:         p.PartsInitialLotteryId,
			PartsStatusMainLotteryGroupId: p.PartsStatusMainLotteryGroupId,
			PartsStatusSubLotteryGroupId:  p.PartsStatusSubLotteryGroupId,
		}
	}

	partsSellPriceL1 := make(map[int32]int32, len(catalog.SellPriceByRarity))
	for rarity, fn := range catalog.SellPriceByRarity {
		partsSellPriceL1[int32(rarity)] = fn.Evaluate(1)
	}
	var goldItemId int32
	if config != nil {
		goldItemId = config.ConsumableItemIdForGold
	}

	costumeEnhancedById := make(map[int32]store.CostumeEnhancedRef, len(catalog.CostumeEnhancedById))
	for id, r := range catalog.CostumeEnhancedById {
		costumeEnhancedById[id] = store.CostumeEnhancedRef{
			CostumeId:        r.CostumeId,
			LimitBreakCount:  r.LimitBreakCount,
			Level:            r.Level,
			ActiveSkillLevel: r.ActiveSkillLevel,
			AwakenCount:      r.AwakenCount,
		}
	}
	companionEnhancedById := make(map[int32]store.CompanionEnhancedRef, len(catalog.CompanionEnhancedById))
	for id, r := range catalog.CompanionEnhancedById {
		companionEnhancedById[id] = store.CompanionEnhancedRef{CompanionId: r.CompanionId, Level: r.Level}
	}

	return &store.PossessionGranter{
		CostumeById:              costumeById,
		CostumeEnhancedById:      costumeEnhancedById,
		CompanionEnhancedById:    companionEnhancedById,
		CostumeExpByRarity:       catalog.CostumeExpByRarity,
		WeaponById:               weaponById,
		WeaponSkillSlots:         catalog.WeaponSkillSlots,
		WeaponAbilitySlots:       catalog.WeaponAbilitySlots,
		ReleaseConditions:        releaseConditions,
		PartsById:                partsById,
		PartsSellPriceL1ByRarity: partsSellPriceL1,
		GoldConsumableItemId:     goldItemId,
	}
}
