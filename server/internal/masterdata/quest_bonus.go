package masterdata

import (
	"fmt"
	"sort"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/utils"
)

type QuestBonusCatalog struct {
	bonusById      map[int32]EntityMQuestBonus
	characterRows  map[int32][]EntityMQuestBonusCharacterGroup
	costumeRows    map[int32][]EntityMQuestBonusCostumeSettingGroup
	weaponRows     map[int32][]EntityMQuestBonusWeaponGroup
	effectsByGroup map[int32][]EntityMQuestBonusEffectGroup
	dropRewardById map[int32]EntityMQuestBonusDropReward
	expPermilById  map[int32]int32
	termsByGroupId map[int32][]EntityMQuestBonusTermGroup
}

type QuestBonusWeapon struct {
	WeaponId        int32
	LimitBreakCount int32
}

type QuestBonusDeckMember struct {
	CharacterId            int32
	CostumeId              int32
	CostumeLimitBreakCount int32
	Weapons                []QuestBonusWeapon
}

func loadQuestBonusCatalog() (*QuestBonusCatalog, error) {
	bonuses, err := utils.ReadTable[EntityMQuestBonus]("m_quest_bonus")
	if err != nil {
		return nil, fmt.Errorf("load quest bonus table: %w", err)
	}
	characterRows, err := utils.ReadTable[EntityMQuestBonusCharacterGroup]("m_quest_bonus_character_group")
	if err != nil {
		return nil, fmt.Errorf("load quest bonus character group table: %w", err)
	}
	costumeRows, err := utils.ReadTable[EntityMQuestBonusCostumeSettingGroup]("m_quest_bonus_costume_setting_group")
	if err != nil {
		return nil, fmt.Errorf("load quest bonus costume setting group table: %w", err)
	}
	weaponRows, err := utils.ReadTable[EntityMQuestBonusWeaponGroup]("m_quest_bonus_weapon_group")
	if err != nil {
		return nil, fmt.Errorf("load quest bonus weapon group table: %w", err)
	}
	effects, err := utils.ReadTable[EntityMQuestBonusEffectGroup]("m_quest_bonus_effect_group")
	if err != nil {
		return nil, fmt.Errorf("load quest bonus effect group table: %w", err)
	}
	dropRewards, err := utils.ReadTable[EntityMQuestBonusDropReward]("m_quest_bonus_drop_reward")
	if err != nil {
		return nil, fmt.Errorf("load quest bonus drop reward table: %w", err)
	}
	expBonuses, err := utils.ReadTable[EntityMQuestBonusExp]("m_quest_bonus_exp")
	if err != nil {
		return nil, fmt.Errorf("load quest bonus exp table: %w", err)
	}
	terms, err := utils.ReadTable[EntityMQuestBonusTermGroup]("m_quest_bonus_term_group")
	if err != nil {
		return nil, fmt.Errorf("load quest bonus term group table: %w", err)
	}

	catalog := &QuestBonusCatalog{
		bonusById:      make(map[int32]EntityMQuestBonus, len(bonuses)),
		characterRows:  make(map[int32][]EntityMQuestBonusCharacterGroup),
		costumeRows:    make(map[int32][]EntityMQuestBonusCostumeSettingGroup),
		weaponRows:     make(map[int32][]EntityMQuestBonusWeaponGroup),
		effectsByGroup: make(map[int32][]EntityMQuestBonusEffectGroup),
		dropRewardById: make(map[int32]EntityMQuestBonusDropReward, len(dropRewards)),
		expPermilById:  make(map[int32]int32, len(expBonuses)),
		termsByGroupId: make(map[int32][]EntityMQuestBonusTermGroup),
	}
	for _, b := range bonuses {
		catalog.bonusById[b.QuestBonusId] = b
	}
	for _, r := range characterRows {
		catalog.characterRows[r.QuestBonusCharacterGroupId] = append(catalog.characterRows[r.QuestBonusCharacterGroupId], r)
	}
	for _, r := range costumeRows {
		catalog.costumeRows[r.QuestBonusCostumeSettingGroupId] = append(catalog.costumeRows[r.QuestBonusCostumeSettingGroupId], r)
	}
	for _, r := range weaponRows {
		catalog.weaponRows[r.QuestBonusWeaponGroupId] = append(catalog.weaponRows[r.QuestBonusWeaponGroupId], r)
	}
	for _, e := range effects {
		catalog.effectsByGroup[e.QuestBonusEffectGroupId] = append(catalog.effectsByGroup[e.QuestBonusEffectGroupId], e)
	}
	for _, rows := range catalog.effectsByGroup {
		sort.Slice(rows, func(i, j int) bool { return rows[i].SortOrder < rows[j].SortOrder })
	}
	for _, d := range dropRewards {
		catalog.dropRewardById[d.QuestBonusEffectId] = d
	}
	for _, e := range expBonuses {
		catalog.expPermilById[e.QuestBonusEffectId] = e.BonusValuePermil
	}
	for _, t := range terms {
		catalog.termsByGroupId[t.QuestBonusTermGroupId] = append(catalog.termsByGroupId[t.QuestBonusTermGroupId], t)
	}

	return catalog, nil
}

// DropRewards returns the extra per-run drops that a deck earns on a quest, in the
// order the client builds them: weapons, then costume, then character, per member.
func (c *QuestBonusCatalog) DropRewards(questBonusId int32, deck []QuestBonusDeckMember, nowMillis int64) []EntityMQuestBonusDropReward {
	bonus, ok := c.bonusById[questBonusId]
	if !ok {
		return nil
	}

	var rewards []EntityMQuestBonusDropReward
	for _, member := range deck {
		for _, weapon := range member.Weapons {
			for _, row := range c.weaponRows[bonus.QuestBonusWeaponGroupId] {
				// The client matches the exact limit break count, not "at least".
				if row.WeaponId == weapon.WeaponId && row.LimitBreakCountLowerLimit == weapon.LimitBreakCount && c.isInTerm(row.QuestBonusTermGroupId, nowMillis) {
					rewards = c.appendDropRewards(rewards, row.QuestBonusEffectGroupId)
				}
			}
		}

		for _, row := range c.costumeRows[bonus.QuestBonusCostumeSettingGroupId] {
			if row.CostumeId == member.CostumeId && row.LimitBreakCountLowerLimit == member.CostumeLimitBreakCount && c.isInTerm(row.QuestBonusTermGroupId, nowMillis) {
				rewards = c.appendDropRewards(rewards, row.QuestBonusEffectGroupId)
			}
		}

		for _, row := range c.characterRows[bonus.QuestBonusCharacterGroupId] {
			if row.CharacterId == member.CharacterId && c.isInTerm(row.QuestBonusTermGroupId, nowMillis) {
				rewards = c.appendDropRewards(rewards, row.QuestBonusEffectGroupId)
			}
		}
	}

	return rewards
}

// The client labels every exp bonus "Character EXP +N%" and the rows hang on character groups only.
func (c *QuestBonusCatalog) CharacterExpPermil(questBonusId, characterId int32, nowMillis int64) int32 {
	bonus, ok := c.bonusById[questBonusId]
	if !ok {
		return 0
	}

	var permil int32
	for _, row := range c.characterRows[bonus.QuestBonusCharacterGroupId] {
		if row.CharacterId != characterId || !c.isInTerm(row.QuestBonusTermGroupId, nowMillis) {
			continue
		}
		for _, effect := range c.effectsByGroup[row.QuestBonusEffectGroupId] {
			if model.QuestBonusType(effect.QuestBonusType) == model.QuestBonusTypeExp {
				permil += c.expPermilById[effect.QuestBonusEffectId]
			}
		}
	}

	return permil
}

func (c *QuestBonusCatalog) appendDropRewards(rewards []EntityMQuestBonusDropReward, effectGroupId int32) []EntityMQuestBonusDropReward {
	for _, effect := range c.effectsByGroup[effectGroupId] {
		if model.QuestBonusType(effect.QuestBonusType) != model.QuestBonusTypeDropReward {
			continue
		}
		if reward, ok := c.dropRewardById[effect.QuestBonusEffectId]; ok {
			rewards = append(rewards, reward)
		}
	}

	return rewards
}

func (c *QuestBonusCatalog) isInTerm(termGroupId int32, nowMillis int64) bool {
	if termGroupId == 0 {
		return true
	}
	for _, term := range c.termsByGroupId[termGroupId] {
		if term.StartDatetime <= nowMillis && nowMillis < term.EndDatetime {
			return true
		}
	}

	return false
}
