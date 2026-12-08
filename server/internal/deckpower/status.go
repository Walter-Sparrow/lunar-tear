package deckpower

import (
	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
)

const (
	minAttack   int32 = 1
	minHp       int32 = 1
	minVitality int32 = 1
)

type stats struct {
	hp       int32
	attack   int32
	vitality int32
}

type statusRow struct {
	calc  model.StatusCalculationType
	stats stats
}

type statusRowSource interface {
	GetStatusCalculationType() int32
	GetHp() int32
	GetAttack() int32
	GetVitality() int32
}

func rowsOf[T statusRowSource](sources []T) []statusRow {
	rows := make([]statusRow, 0, len(sources))
	for _, source := range sources {
		rows = append(rows, statusRow{model.StatusCalculationType(source.GetStatusCalculationType()), stats{source.GetHp(), source.GetAttack(), source.GetVitality()}})
	}

	return rows
}

func mulPermil(value, permil int32) int32 {
	return int32(int64(value) * int64(permil) / 1000)
}

func (s stats) plus(other stats) stats {
	return stats{s.hp + other.hp, s.attack + other.attack, s.vitality + other.vitality}
}

func (s stats) scaled(permil stats) stats {
	return stats{mulPermil(s.hp, permil.hp), mulPermil(s.attack, permil.attack), mulPermil(s.vitality, permil.vitality)}
}

func rowsDiff(base stats, rows []statusRow, addOnly bool) stats {
	var add, multiply stats
	for _, row := range rows {
		switch row.calc {
		case model.StatusCalculationTypeAdd:
			add = add.plus(row.stats)
		case model.StatusCalculationTypeMultiply:
			multiply = multiply.plus(row.stats)
		}
	}
	if addOnly {
		return add
	}

	return add.plus(base.scaled(multiply))
}

func abilityDiff(base stats, pool []masterdata.AbilityStatusEffect, organization model.AbilityBehaviourStatusOrganizationConditionType, attribute model.AttributeType) stats {
	var rows []statusRow
	for _, status := range pool {
		if !organizationMatches(status, organization) || !attributeMatches(attribute, status.Attribute) {
			continue
		}
		rows = append(rows, statusRow{status.Change, stats{status.Hp, status.Attack, status.Vitality}})
	}

	return rowsDiff(base, rows, false)
}

func organizationMatches(status masterdata.AbilityStatusEffect, target model.AbilityBehaviourStatusOrganizationConditionType) bool {
	if status.Organization != model.AbilityBehaviourStatusOrganizationConditionTypeAll {
		return status.Organization == target
	}

	return target == model.AbilityBehaviourStatusOrganizationConditionTypeCostume || status.Change != model.StatusCalculationTypeAdd
}

func attributeMatches(attribute model.AttributeType, condition model.AttributeConditionType) bool {
	switch condition {
	case model.AttributeConditionTypeAll:
		return true
	case model.AttributeConditionTypeDark:
		return attribute == model.AttributeTypeDark
	case model.AttributeConditionTypeFire:
		return attribute == model.AttributeTypeFire
	case model.AttributeConditionTypeLight:
		return attribute == model.AttributeTypeLight
	case model.AttributeConditionTypeWater:
		return attribute == model.AttributeTypeWater
	case model.AttributeConditionTypeWind:
		return attribute == model.AttributeTypeWind
	case model.AttributeConditionTypeNothing:
		return attribute == model.AttributeTypeNothing
	default:
		return false
	}
}

func formulaValue(formula masterdata.StatusFormula, level int32) int32 {
	return formula.Func.Evaluate(level) + formula.Base
}

func thresholdValue(formula masterdata.StatusFormula, level, thresholdLevel, overPermil int32) int32 {
	current := formulaValue(formula, level)
	if level <= thresholdLevel {
		return current
	}
	at := formulaValue(formula, thresholdLevel)

	return at + mulPermil(current-at, overPermil)
}

func floored(value stats) stats {
	return stats{max(value.hp, minHp), max(value.attack, minAttack), max(value.vitality, minVitality)}
}

func (a *actor) pool() []masterdata.AbilityStatusEffect {
	if a.pooled == nil {
		a.pooled = append(append(make([]masterdata.AbilityStatusEffect, 0, len(a.own)+len(a.other)), a.own...), a.other...)
	}

	return a.pooled
}

func (a *actor) costumeStatus(cat *masterdata.DeckPowerCatalog) stats {
	info := a.character.GetCostume()
	formulas := cat.CostumeStatus[a.costume.CostumeId]

	base := stats{
		hp:       thresholdValue(formulas.Hp, info.GetLevel(), cat.CostumeThresholdLevel, cat.CostumeOverPermil),
		attack:   thresholdValue(formulas.Attack, info.GetLevel(), cat.CostumeThresholdLevel, cat.CostumeOverPermil),
		vitality: thresholdValue(formulas.Vitality, info.GetLevel(), cat.CostumeThresholdLevel, cat.CostumeOverPermil),
	}

	total := base.plus(abilityDiff(base, a.pool(), model.AbilityBehaviourStatusOrganizationConditionTypeCostume, model.AttributeTypeUnknown))
	total = total.plus(rowsDiff(base, rowsOf(a.character.GetCharacterBoardStatusUps()), false))
	total = total.plus(rowsDiff(base, rowsOf(a.character.GetCostumeLevelBonusStatusUps()), false))
	total = total.plus(rowsDiff(base, rowsOf(a.character.GetAwakenStatusUps()), false))
	total = total.plus(rowsDiff(base, rowsOf(a.character.GetStainedGlassStatusUps()), true))
	total = total.plus(rowsDiff(base, rowsOf(a.character.GetCostumeLotteryEffectStatusUps()), false))
	total.hp += a.properAttributeHp(cat)

	return floored(total)
}

func (a *actor) properAttributeHp(cat *masterdata.DeckPowerCatalog) int32 {
	bonus, ok := cat.ProperAttributeHp[a.costume.CostumeId]
	if !ok {
		return 0
	}

	var hp int32
	for _, weapon := range a.weapons {
		if model.AttributeType(weapon.master.AttributeType) != model.AttributeType(bonus.CostumeProperAttributeType) {
			continue
		}
		if weapon.isMain {
			hp += bonus.MainWeaponHpAdditionalValue
		} else {
			hp += bonus.SubWeaponHpAdditionalValue
		}
	}

	return hp
}

func (a *actor) weaponStatus(cat *masterdata.DeckPowerCatalog, weapon weaponSlot) stats {
	formulas := cat.WeaponStatus[weapon.info.GetWeaponId()]

	base := stats{
		hp:       thresholdValue(formulas.Hp, weapon.info.GetLevel(), cat.WeaponThresholdLevel, cat.WeaponOverPermil),
		attack:   thresholdValue(formulas.Attack, weapon.info.GetLevel(), cat.WeaponThresholdLevel, cat.WeaponOverPermil),
		vitality: thresholdValue(formulas.Vitality, weapon.info.GetLevel(), cat.WeaponThresholdLevel, cat.WeaponOverPermil),
	}
	if !weapon.isMain {
		base = halved(base)
	}
	if weapon.master.WeaponType != a.costume.SkillfulWeaponType {
		base = halved(base)
	}

	total := base.plus(abilityDiff(base, a.pool(), model.AbilityBehaviourStatusOrganizationConditionTypeWeapon, model.AttributeType(weapon.master.AttributeType)))
	total = total.plus(rowsDiff(base, rowsOf(weapon.info.GetWeaponAwakenStatusUps()), false))

	return floored(total)
}

func halved(value stats) stats {
	return stats{value.hp / 2, value.attack / 2, value.vitality / 2}
}

func (a *actor) companionStatus(cat *masterdata.DeckPowerCatalog, companion *pb.CompanionInfo) stats {
	master := cat.Companion.CompanionById[companion.GetCompanionId()]
	formulas := cat.CompanionStatus[companion.GetCompanionId()]

	base := stats{
		hp:       formulaValue(formulas.Hp, companion.GetLevel()),
		attack:   formulaValue(formulas.Attack, companion.GetLevel()),
		vitality: formulaValue(formulas.Vitality, companion.GetLevel()),
	}
	total := base.plus(abilityDiff(base, a.pool(), model.AbilityBehaviourStatusOrganizationConditionTypeCompanion, model.AttributeType(master.AttributeType)))

	return floored(total)
}
