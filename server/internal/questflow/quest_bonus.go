package questflow

import (
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

func (h *QuestHandler) appendDeckBonusDrops(drops []RewardGrant, user *store.UserState, questDef masterdata.EntityMQuest, userDeckNumber int32, nowMillis int64) []RewardGrant {
	if questDef.QuestBonusId == 0 || h.RentalQuestIds[questDef.QuestId] {
		return drops
	}

	deck := h.questBonusDeck(user, userDeckNumber)
	for _, reward := range h.QuestBonus.DropRewards(questDef.QuestBonusId, deck, nowMillis) {
		drops = addToDrop(drops, model.PossessionType(reward.PossessionType), reward.PossessionId, reward.AdditionalCount)
	}

	return drops
}

// The result screen subtracts the deck bonus from the first cell of that item and
// does not merge entries, so the bonus has to arrive inside the base drop's entry.
func addToDrop(drops []RewardGrant, possessionType model.PossessionType, possessionId, count int32) []RewardGrant {
	for i := range drops {
		if drops[i].PossessionType == possessionType && drops[i].PossessionId == possessionId {
			drops[i].Count += count

			return drops
		}
	}

	return append(drops, RewardGrant{PossessionType: possessionType, PossessionId: possessionId, Count: count})
}

func (h *QuestHandler) questBonusDeck(user *store.UserState, userDeckNumber int32) []masterdata.QuestBonusDeckMember {
	var deck []masterdata.QuestBonusDeckMember
	for _, slot := range store.ReadDeckSlots(user, model.DeckTypeQuest, userDeckNumber) {
		costume, ok := user.Costumes[slot.UserCostumeUuid]
		if !ok {
			continue
		}

		member := masterdata.QuestBonusDeckMember{
			CharacterId:            h.CostumeById[costume.CostumeId].CharacterId,
			CostumeId:              costume.CostumeId,
			CostumeLimitBreakCount: costume.LimitBreakCount,
		}
		for _, weaponUuid := range append([]string{slot.MainUserWeaponUuid}, slot.SubWeaponUuids...) {
			if weapon, ok := user.Weapons[weaponUuid]; ok {
				member.Weapons = append(member.Weapons, masterdata.QuestBonusWeapon{WeaponId: weapon.WeaponId, LimitBreakCount: weapon.LimitBreakCount})
			}
		}
		deck = append(deck, member)
	}

	return deck
}
