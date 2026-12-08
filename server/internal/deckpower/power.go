package deckpower

import (
	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
)

type coefficients struct {
	attack   model.PowerCalculationConstantValueType
	hp       model.PowerCalculationConstantValueType
	vitality model.PowerCalculationConstantValueType
}

var (
	costumeCoefficients = coefficients{
		model.PowerCalculationConstantValueTypeCostumeAttackCoefficient,
		model.PowerCalculationConstantValueTypeCostumeHpCoefficient,
		model.PowerCalculationConstantValueTypeCostumeVitalityCoefficient,
	}
	weaponCoefficients = coefficients{
		model.PowerCalculationConstantValueTypeWeaponAttackCoefficient,
		model.PowerCalculationConstantValueTypeWeaponHpCoefficient,
		model.PowerCalculationConstantValueTypeWeaponVitalityCoefficient,
	}
	companionCoefficients = coefficients{
		model.PowerCalculationConstantValueTypeCompanionAttackCoefficient,
		model.PowerCalculationConstantValueTypeCompanionHpCoefficient,
		model.PowerCalculationConstantValueTypeCompanionVitalityCoefficient,
	}
)

func statusPower(cat *masterdata.DeckPowerCatalog, status stats, c coefficients) stats {
	return stats{
		hp:       mulPermil(status.hp, cat.Constants[c.hp]),
		attack:   mulPermil(status.attack, cat.Constants[c.attack]),
		vitality: mulPermil(status.vitality, cat.Constants[c.vitality]),
	}
}

func (a *actor) basePower(cat *masterdata.DeckPowerCatalog) stats {
	power := statusPower(cat, a.costumeStatus(cat), costumeCoefficients)

	for _, weapon := range a.weapons {
		power = power.plus(statusPower(cat, a.weaponStatus(cat, weapon), weaponCoefficients))
	}

	if companion := a.character.GetCompanion(); companion != nil {
		if _, ok := cat.Companion.CompanionById[companion.GetCompanionId()]; ok {
			power = power.plus(statusPower(cat, a.companionStatus(cat, companion), companionCoefficients))
		}
	}

	return power.plus(partsPower(cat, a.character.GetParts()))
}

func partsPower(cat *masterdata.DeckPowerCatalog, parts []*pb.PartsInfo) stats {
	var total stats
	add := func(kind model.StatusKindType, calc model.StatusCalculationType, value int32) {
		power := partsStatusPower(cat, kind, calc, value)
		switch kind {
		case model.StatusKindTypeHp:
			total.hp += power
		case model.StatusKindTypeVitality:
			total.vitality += power
		default:
			total.attack += power
		}
	}

	for _, info := range parts {
		main, ok := cat.PartsMainStatus[info.GetPartsMainStatusId()]
		if !ok {
			continue
		}
		add(main.Kind, main.Calculation, formulaValue(main.Formula, info.GetLevel()))

		for _, sub := range info.GetSubPartsStatus() {
			add(model.StatusKindType(sub.GetStatusKindType()), model.StatusCalculationType(sub.GetStatusCalculationType()), sub.GetStatusChangeValue())
		}
	}

	return total
}

func partsStatusPower(cat *masterdata.DeckPowerCatalog, kind model.StatusKindType, calc model.StatusCalculationType, value int32) int32 {
	var constant model.PowerCalculationConstantValueType
	switch calc {
	case model.StatusCalculationTypeAdd:
		constant = model.PowerCalculationConstantValueTypePartsAddPowerAgilityCoefficient + model.PowerCalculationConstantValueType(kind-model.StatusKindTypeAgility)
	case model.StatusCalculationTypeMultiply:
		constant = model.PowerCalculationConstantValueTypePartsMulPowerAgilityBaseValue + model.PowerCalculationConstantValueType(kind-model.StatusKindTypeAgility)
	default:
		return 0
	}

	return mulPermil(value, cat.Constants[constant])
}

func (a *actor) skillsPower(actors []*actor, cat *masterdata.DeckPowerCatalog) int32 {
	var total int32

	for _, detailId := range a.passives {
		total += a.skillDetailPower(actors, cat, cat.SkillDetails[detailId])
	}

	if skillId, level, ok := a.costumeActiveSkill(cat); ok {
		total += a.skillPower(actors, cat, skillId, level)
	}

	if len(a.weapons) > 0 {
		for _, skill := range a.weapons[0].info.GetWeaponSkill() {
			total += a.skillPower(actors, cat, skill.GetSkillId(), skill.GetLevel())
		}
	}

	if companion := a.character.GetCompanion(); companion != nil {
		if master, ok := cat.Companion.CompanionById[companion.GetCompanionId()]; ok {
			total += a.skillPower(actors, cat, master.SkillId, cat.CompanionSkillLevelOf(companion.GetLevel()))
		}
	}

	return total
}

func (a *actor) costumeActiveSkill(cat *masterdata.DeckPowerCatalog) (skillId, level int32, ok bool) {
	info := a.character.GetCostume()
	for _, row := range cat.Costume.ActiveSkillGroupsByGroupId[a.costume.CostumeActiveSkillGroupId] {
		if row.CostumeLimitBreakCountLowerLimit <= info.GetLimitBreakCount() {
			return row.CostumeActiveSkillId, info.GetActiveSkillLevel(), true
		}
	}

	return 0, 0, false
}

func (a *actor) skillPower(actors []*actor, cat *masterdata.DeckPowerCatalog, skillId, level int32) int32 {
	detail, ok := cat.SkillDetailOf(skillId, level)
	if !ok {
		return 0
	}

	return a.skillDetailPower(actors, cat, detail)
}

func (a *actor) skillDetailPower(actors []*actor, cat *masterdata.DeckPowerCatalog, detail masterdata.EntityMSkillDetail) int32 {
	referenceType := model.PowerCalculationReferenceStatusType(detail.PowerCalculationReferenceStatusType)
	if referenceType == model.PowerCalculationReferenceStatusTypeUnknown || referenceType == model.PowerCalculationReferenceStatusTypeNone {
		return detail.SkillPowerBaseValue
	}

	var reference int32
	for _, setting := range cat.ReferenceStatuses[detail.PowerReferenceStatusGroupId] {
		for _, other := range actors {
			if other == nil || (referenceType == model.PowerCalculationReferenceStatusTypeSelf && other != a) {
				continue
			}
			if !attributeMatches(other.attribute(), model.AttributeConditionType(setting.AttributeConditionType)) {
				continue
			}
			reference += mulPermil(other.referencePower(model.StatusKindType(setting.ReferenceStatusType)), setting.CoefficientValuePermil)
		}
	}

	return detail.SkillPowerBaseValue + reference
}

func (a *actor) attribute() model.AttributeType {
	if len(a.weapons) == 0 {
		return model.AttributeTypeUnknown
	}

	return model.AttributeType(a.weapons[0].master.AttributeType)
}

func (a *actor) referencePower(kind model.StatusKindType) int32 {
	switch kind {
	case model.StatusKindTypeHp:
		return a.power.hp
	case model.StatusKindTypeVitality:
		return a.power.vitality
	case model.StatusKindTypeAgility, model.StatusKindTypeAttack, model.StatusKindTypeCriticalAttack, model.StatusKindTypeCriticalRatio, model.StatusKindTypeEvasionRatio:
		return a.power.attack
	default:
		return 0
	}
}
