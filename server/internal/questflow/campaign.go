package questflow

import (
	"lunar-tear/server/internal/campaign"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

func (h *QuestHandler) targetForMain(questId int32) campaign.QuestTarget {
	return campaign.QuestTarget{
		QuestId:        questId,
		QuestType:      campaign.QuestTypeMainQuest,
		ChapterId:      h.MainQuestChapterIdByQuestId[questId],
		DifficultyType: h.MainQuestDifficultyByQuestId[questId],
	}
}

func (h *QuestHandler) targetForEvent(eventChapterId, questId int32) campaign.QuestTarget {
	return campaign.QuestTarget{
		QuestId:        questId,
		QuestType:      campaign.QuestTypeEventQuest,
		EventQuestType: h.EventQuestTypeByChapterId[eventChapterId],
		ChapterId:      eventChapterId,
	}
}

func (h *QuestHandler) targetForExtra(questId int32) campaign.QuestTarget {
	return campaign.QuestTarget{QuestId: questId, QuestType: campaign.QuestTypeExtraQuest}
}

func (h *QuestHandler) targetForBigHunt(questId int32) campaign.QuestTarget {
	return campaign.QuestTarget{QuestId: questId, QuestType: campaign.QuestTypeBigHunt}
}

func (h *QuestHandler) targetForQuestType(questType model.QuestType, chapterId, questId int32) campaign.QuestTarget {
	switch questType {
	case model.QuestTypeEvent:
		return h.targetForEvent(chapterId, questId)
	case model.QuestTypeExtra:
		return h.targetForExtra(questId)
	case model.QuestTypeBigHunt:
		return h.targetForBigHunt(questId)
	default:
		return h.targetForMain(questId)
	}
}

func (h *QuestHandler) campaignFilter(user *store.UserState, nowMillis int64) campaign.Filter {
	return h.Campaigns.FilterFor(user, nowMillis)
}

func (h *QuestHandler) staminaWithCampaign(user *store.UserState, baseStamina int32, t campaign.QuestTarget, nowMillis int64) int32 {
	if h.Campaigns == nil {
		return baseStamina
	}
	return h.Campaigns.QuestStamina(t, h.campaignFilter(user, nowMillis)).Apply(baseStamina)
}

func (h *QuestHandler) clearGoldWithCampaign(user *store.UserState, baseGold int32, t campaign.QuestTarget, nowMillis int64) int32 {
	if h.Campaigns == nil {
		return baseGold
	}
	return h.Campaigns.QuestClearGold(t, h.campaignFilter(user, nowMillis)).Apply(baseGold)
}

func (h *QuestHandler) appendBonusDrops(user *store.UserState, drops []RewardGrant, t campaign.QuestTarget, nowMillis int64) []RewardGrant {
	if h.Campaigns == nil {
		return drops
	}
	for _, bd := range h.Campaigns.QuestBonusDrops(t, h.campaignFilter(user, nowMillis)) {
		drops = append(drops, RewardGrant{
			PossessionType: model.PossessionType(bd.PossessionType),
			PossessionId:   bd.PossessionId,
			Count:          bd.Count,
		})
	}
	return drops
}

// The owned item that targets Subjugation scales its daily reward only, so the battle's own drops take the campaigns alone.
func (h *QuestHandler) questDropBonus(user *store.UserState, t campaign.QuestTarget, nowMillis int64) campaign.DropBonus {
	if h.Campaigns == nil {
		return campaign.DropBonus{}
	}

	filter := h.campaignFilter(user, nowMillis)
	if t.QuestType == campaign.QuestTypeBigHunt {
		return h.Campaigns.CampaignDropBonus(t, filter)
	}

	return h.Campaigns.QuestDropBonus(t, filter, user.ImportantItems)
}

// The daily Subjugation reward is scaled by the owned important item effects only; the campaigns never applied to it.
func (h *QuestHandler) ScaleBigHuntReward(user *store.UserState, possessionType model.PossessionType, possessionId, count int32, nowMillis int64) int32 {
	if h.Campaigns == nil {
		return count
	}

	target := campaign.QuestTarget{QuestType: campaign.QuestTypeBigHunt}
	bonus := h.Campaigns.OwnedDropBonus(target, h.campaignFilter(user, nowMillis), user.ImportantItems)

	return bonus.ForDrop(possessionType, possessionId).Apply(count)
}

func (h *QuestHandler) registerBeginnerCampaign(user *store.UserState, clearedQuestId int32, nowMillis int64) {
	if h.Campaigns == nil {
		return
	}
	h.Campaigns.RegisterBeginner(user, clearedQuestId, nowMillis)
}
