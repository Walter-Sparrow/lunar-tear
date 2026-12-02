package deckpower

import "lunar-tear/server/internal/masterdata"

func (a *actor) addAbility(cat *masterdata.DeckPowerCatalog, abilityId, level int32) {
	effect, ok := cat.AbilityEffectOf(abilityId, level)
	if !ok {
		return
	}

	a.own = append(a.own, effect.Statuses...)
	a.passives = append(a.passives, effect.PassiveSkills...)
}

func (a *actor) collectAbilities(cat *masterdata.DeckPowerCatalog) {
	info := a.character.GetCostume()

	for _, slot := range cat.CostumeAbilitySlots[a.costume.CostumeAbilityGroupId] {
		if level := costumeAbilityLevel(cat, slot.CostumeAbilityLevelGroupId, info.GetLimitBreakCount()); level > 0 {
			a.addAbility(cat, slot.AbilityId, level)
		}
	}
	for _, ability := range a.character.GetAwakenAbilities() {
		a.addAbility(cat, ability.GetAbilityId(), ability.GetLevel())
	}
	for _, ability := range a.character.GetCostumeLotteryEffectAbilities() {
		a.addAbility(cat, ability.GetAbilityId(), ability.GetLevel())
	}

	for _, row := range cat.CharacterLevelBonuses[cat.CharacterLevelBonusGroupIds[a.costume.CharacterId]] {
		if row.ActivationCharacterLevel <= info.GetCharacterLevel() {
			a.addAbility(cat, row.AbilityId, row.AbilityLevel)
		}
	}
	for _, ability := range a.character.GetCharacterBoardAbilities() {
		a.addAbility(cat, ability.GetAbilityId(), ability.GetLevel())
	}

	for _, weapon := range a.weapons {
		for _, ability := range weapon.info.GetWeaponAbility() {
			a.addAbility(cat, ability.GetAbilityId(), ability.GetLevel())
		}
		if awaken := weapon.info.GetWeaponAwakenAbility(); awaken.GetAbilityId() != 0 {
			a.addAbility(cat, awaken.GetAbilityId(), awaken.GetLevel())
		}
	}

	if companion := a.character.GetCompanion(); companion != nil {
		if master, ok := cat.Companion.CompanionById[companion.GetCompanionId()]; ok {
			level := cat.CompanionAbilityLevelOf(companion.GetLevel())
			for _, slot := range cat.CompanionAbilities[master.CompanionAbilityGroupId] {
				a.addAbility(cat, slot.AbilityId, level)
			}
		}
	}

	seriesCounts := make(map[int32]int32)
	for _, parts := range a.character.GetParts() {
		if master, ok := cat.Parts.PartsById[parts.GetPartsId()]; ok {
			seriesCounts[cat.PartsSeriesByGroupId[master.PartsGroupId]]++
		}
	}
	for series, count := range seriesCounts {
		var reached masterdata.EntityMPartsSeriesBonusAbilityGroup
		for _, bonus := range cat.PartsSeriesBonuses[series] {
			if count >= bonus.SetCount && bonus.SetCount > reached.SetCount {
				reached = bonus
			}
		}
		if reached.SetCount > 0 {
			a.addAbility(cat, reached.AbilityId, reached.AbilityLevel)
		}
	}

	if thought, ok := cat.Opponent.Thoughts[a.character.GetThought().GetThoughtId()]; ok {
		a.addAbility(cat, thought.AbilityId, thought.AbilityLevel)
	}
}

func costumeAbilityLevel(cat *masterdata.DeckPowerCatalog, levelGroupId, limitBreakCount int32) int32 {
	closest := int32(-1)
	var level int32
	for _, row := range cat.CostumeAbilityLevels[levelGroupId] {
		if row.CostumeLimitBreakCountLowerLimit <= limitBreakCount && row.CostumeLimitBreakCountLowerLimit > closest {
			closest, level = row.CostumeLimitBreakCountLowerLimit, row.AbilityLevel
		}
	}

	return level
}
