package masterdata

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/utils"
)

type StatusFormula struct {
	Base int32
	Func NumericalFunc
}

type PartsMainStatusFormula struct {
	Kind        model.StatusKindType
	Calculation model.StatusCalculationType
	Formula     StatusFormula
}

type StatusFormulas struct {
	Hp       StatusFormula
	Attack   StatusFormula
	Vitality StatusFormula
}

type AbilityStatusEffect struct {
	Change       model.StatusCalculationType
	Attribute    model.AttributeConditionType
	Organization model.AbilityBehaviourStatusOrganizationConditionType
	Scope        model.AbilityBehaviourStatusApplyScopeType
	Hp           int32
	Attack       int32
	Vitality     int32
}

type AbilityEffect struct {
	Statuses      []AbilityStatusEffect
	PassiveSkills []int32
}

type DeckPowerCatalog struct {
	Costume   *CostumeCatalog
	Weapon    *WeaponCatalog
	Companion *CompanionCatalog
	Parts     *PartsCatalog
	Opponent  *PvpOpponentCatalog

	Constants map[model.PowerCalculationConstantValueType]int32

	CostumeStatus   map[int32]StatusFormulas
	WeaponStatus    map[int32]StatusFormulas
	CompanionStatus map[int32]StatusFormulas
	PartsMainStatus map[int32]PartsMainStatusFormula

	CostumeThresholdLevel int32
	CostumeOverPermil     int32
	WeaponThresholdLevel  int32
	WeaponOverPermil      int32

	ProperAttributeHp map[int32]EntityMCostumeProperAttributeHpBonus

	AbilityEffects map[int32]AbilityEffect

	CostumeAbilitySlots  map[int32][]EntityMCostumeAbilityGroup
	CostumeAbilityLevels map[int32][]EntityMCostumeAbilityLevelGroup

	CompanionSkillLevels   []EntityMCompanionSkillLevel
	CompanionAbilityLevels []EntityMCompanionAbilityLevel
	CompanionAbilities     map[int32][]EntityMCompanionAbilityGroup

	CharacterLevelBonusGroupIds map[int32]int32
	CharacterLevelBonuses       map[int32][]EntityMCharacterLevelBonusAbilityGroup

	PartsSeriesByGroupId map[int32]int32
	PartsSeriesBonuses   map[int32][]EntityMPartsSeriesBonusAbilityGroup

	SkillLevelGroupIds map[int32]int32
	SkillLevels        map[int32][]EntityMSkillLevelGroup
	SkillDetails       map[int32]EntityMSkillDetail
	ReferenceStatuses  map[int32][]EntityMPowerReferenceStatusGroup
}

func (c *DeckPowerCatalog) AbilityEffectOf(abilityId, level int32) (AbilityEffect, bool) {
	groupId, ok := c.Opponent.AbilityLevelGroupIds[abilityId]
	if !ok {
		return AbilityEffect{}, false
	}

	closest := int32(-1)
	var detailId int32
	for _, row := range c.Opponent.AbilityLevels[groupId] {
		if row.LevelLowerLimit <= level && row.LevelLowerLimit > closest {
			closest, detailId = row.LevelLowerLimit, row.AbilityDetailId
		}
	}

	effect, ok := c.AbilityEffects[detailId]

	return effect, closest >= 0 && ok
}

func (c *DeckPowerCatalog) SkillDetailOf(skillId, level int32) (EntityMSkillDetail, bool) {
	groupId, ok := c.SkillLevelGroupIds[skillId]
	if !ok {
		return EntityMSkillDetail{}, false
	}

	closest := int32(-1)
	var detailId int32
	for _, row := range c.SkillLevels[groupId] {
		if row.LevelLowerLimit <= level && row.LevelLowerLimit > closest {
			closest, detailId = row.LevelLowerLimit, row.SkillDetailId
		}
	}

	detail, ok := c.SkillDetails[detailId]

	return detail, closest >= 0 && ok
}

func (c *DeckPowerCatalog) CompanionSkillLevelOf(companionLevel int32) int32 {
	var level int32
	for _, row := range c.CompanionSkillLevels {
		if row.CompanionLevelLowerLimit <= companionLevel {
			level = row.SkillLevel
		}
	}

	return level
}

func (c *DeckPowerCatalog) CompanionAbilityLevelOf(companionLevel int32) int32 {
	var level int32
	for _, row := range c.CompanionAbilityLevels {
		if row.CompanionLevelLowerLimit <= companionLevel {
			level = row.AbilityLevel
		}
	}

	return level
}

func LoadDeckPowerCatalog(costume *CostumeCatalog, weapon *WeaponCatalog, companion *CompanionCatalog, parts *PartsCatalog, opponent *PvpOpponentCatalog) (*DeckPowerCatalog, error) {
	resolver, err := LoadFunctionResolver()
	if err != nil {
		return nil, fmt.Errorf("load function resolver: %w", err)
	}

	constants, err := utils.ReadTable[EntityMPowerCalculationConstantValue]("m_power_calculation_constant_value")
	if err != nil {
		return nil, fmt.Errorf("load power calculation constant value table: %w", err)
	}
	configs, err := utils.ReadTable[EntityMConfig]("m_config")
	if err != nil {
		return nil, fmt.Errorf("load config table: %w", err)
	}
	costumeBases, err := utils.ReadTable[EntityMCostumeBaseStatus]("m_costume_base_status")
	if err != nil {
		return nil, fmt.Errorf("load costume base status table: %w", err)
	}
	costumeCalcs, err := utils.ReadTable[EntityMCostumeStatusCalculation]("m_costume_status_calculation")
	if err != nil {
		return nil, fmt.Errorf("load costume status calculation table: %w", err)
	}
	weaponBases, err := utils.ReadTable[EntityMWeaponBaseStatus]("m_weapon_base_status")
	if err != nil {
		return nil, fmt.Errorf("load weapon base status table: %w", err)
	}
	weaponCalcs, err := utils.ReadTable[EntityMWeaponStatusCalculation]("m_weapon_status_calculation")
	if err != nil {
		return nil, fmt.Errorf("load weapon status calculation table: %w", err)
	}
	companionBases, err := utils.ReadTable[EntityMCompanionBaseStatus]("m_companion_base_status")
	if err != nil {
		return nil, fmt.Errorf("load companion base status table: %w", err)
	}
	companionCalcs, err := utils.ReadTable[EntityMCompanionStatusCalculation]("m_companion_status_calculation")
	if err != nil {
		return nil, fmt.Errorf("load companion status calculation table: %w", err)
	}
	properHp, err := utils.ReadTable[EntityMCostumeProperAttributeHpBonus]("m_costume_proper_attribute_hp_bonus")
	if err != nil {
		return nil, fmt.Errorf("load costume proper attribute hp bonus table: %w", err)
	}
	behaviourGroups, err := utils.ReadTable[EntityMAbilityBehaviourGroup]("m_ability_behaviour_group")
	if err != nil {
		return nil, fmt.Errorf("load ability behaviour group table: %w", err)
	}
	behaviours, err := utils.ReadTable[EntityMAbilityBehaviour]("m_ability_behaviour")
	if err != nil {
		return nil, fmt.Errorf("load ability behaviour table: %w", err)
	}
	statusActions, err := utils.ReadTable[EntityMAbilityBehaviourActionStatus]("m_ability_behaviour_action_status")
	if err != nil {
		return nil, fmt.Errorf("load ability behaviour action status table: %w", err)
	}
	statusDownActions, err := utils.ReadTable[EntityMAbilityBehaviourActionStatusDown]("m_ability_behaviour_action_status_down")
	if err != nil {
		return nil, fmt.Errorf("load ability behaviour action status down table: %w", err)
	}
	passiveActions, err := utils.ReadTable[EntityMAbilityBehaviourActionPassiveSkill]("m_ability_behaviour_action_passive_skill")
	if err != nil {
		return nil, fmt.Errorf("load ability behaviour action passive skill table: %w", err)
	}
	abilityStatuses, err := utils.ReadTable[EntityMAbilityStatus]("m_ability_status")
	if err != nil {
		return nil, fmt.Errorf("load ability status table: %w", err)
	}
	details, err := utils.ReadTable[EntityMAbilityDetail]("m_ability_detail")
	if err != nil {
		return nil, fmt.Errorf("load ability detail table: %w", err)
	}
	costumeAbilitySlots, err := utils.ReadTable[EntityMCostumeAbilityGroup]("m_costume_ability_group")
	if err != nil {
		return nil, fmt.Errorf("load costume ability group table: %w", err)
	}
	costumeAbilityLevels, err := utils.ReadTable[EntityMCostumeAbilityLevelGroup]("m_costume_ability_level_group")
	if err != nil {
		return nil, fmt.Errorf("load costume ability level group table: %w", err)
	}
	companionSkillLevels, err := utils.ReadTable[EntityMCompanionSkillLevel]("m_companion_skill_level")
	if err != nil {
		return nil, fmt.Errorf("load companion skill level table: %w", err)
	}
	companionAbilityLevels, err := utils.ReadTable[EntityMCompanionAbilityLevel]("m_companion_ability_level")
	if err != nil {
		return nil, fmt.Errorf("load companion ability level table: %w", err)
	}
	companionAbilities, err := utils.ReadTable[EntityMCompanionAbilityGroup]("m_companion_ability_group")
	if err != nil {
		return nil, fmt.Errorf("load companion ability group table: %w", err)
	}
	characters, err := utils.ReadTable[EntityMCharacter]("m_character")
	if err != nil {
		return nil, fmt.Errorf("load character table: %w", err)
	}
	levelBonuses, err := utils.ReadTable[EntityMCharacterLevelBonusAbilityGroup]("m_character_level_bonus_ability_group")
	if err != nil {
		return nil, fmt.Errorf("load character level bonus ability group table: %w", err)
	}
	partsGroups, err := utils.ReadTable[EntityMPartsGroup]("m_parts_group")
	if err != nil {
		return nil, fmt.Errorf("load parts group table: %w", err)
	}
	partsSeries, err := utils.ReadTable[EntityMPartsSeries]("m_parts_series")
	if err != nil {
		return nil, fmt.Errorf("load parts series table: %w", err)
	}
	seriesBonuses, err := utils.ReadTable[EntityMPartsSeriesBonusAbilityGroup]("m_parts_series_bonus_ability_group")
	if err != nil {
		return nil, fmt.Errorf("load parts series bonus ability group table: %w", err)
	}
	skills, err := utils.ReadTable[EntityMSkill]("m_skill")
	if err != nil {
		return nil, fmt.Errorf("load skill table: %w", err)
	}
	skillLevels, err := utils.ReadTable[EntityMSkillLevelGroup]("m_skill_level_group")
	if err != nil {
		return nil, fmt.Errorf("load skill level group table: %w", err)
	}
	skillDetails, err := utils.ReadTable[EntityMSkillDetail]("m_skill_detail")
	if err != nil {
		return nil, fmt.Errorf("load skill detail table: %w", err)
	}
	referenceStatuses, err := utils.ReadTable[EntityMPowerReferenceStatusGroup]("m_power_reference_status_group")
	if err != nil {
		return nil, fmt.Errorf("load power reference status group table: %w", err)
	}

	catalog := &DeckPowerCatalog{
		Costume:   costume,
		Weapon:    weapon,
		Companion: companion,
		Parts:     parts,
		Opponent:  opponent,

		Constants:       make(map[model.PowerCalculationConstantValueType]int32, len(constants)),
		CostumeStatus:   make(map[int32]StatusFormulas, len(costume.Costumes)),
		WeaponStatus:    make(map[int32]StatusFormulas, len(weapon.Weapons)),
		CompanionStatus: make(map[int32]StatusFormulas, len(companion.CompanionById)),
		PartsMainStatus: make(map[int32]PartsMainStatusFormula, len(parts.PartsStatusMainById)),

		ProperAttributeHp: make(map[int32]EntityMCostumeProperAttributeHpBonus, len(properHp)),

		AbilityEffects: make(map[int32]AbilityEffect, len(details)),

		CostumeAbilitySlots:  make(map[int32][]EntityMCostumeAbilityGroup),
		CostumeAbilityLevels: make(map[int32][]EntityMCostumeAbilityLevelGroup),

		CompanionSkillLevels:   companionSkillLevels,
		CompanionAbilityLevels: companionAbilityLevels,
		CompanionAbilities:     make(map[int32][]EntityMCompanionAbilityGroup),

		CharacterLevelBonusGroupIds: make(map[int32]int32, len(characters)),
		CharacterLevelBonuses:       make(map[int32][]EntityMCharacterLevelBonusAbilityGroup),

		PartsSeriesByGroupId: make(map[int32]int32, len(partsGroups)),
		PartsSeriesBonuses:   make(map[int32][]EntityMPartsSeriesBonusAbilityGroup),

		SkillLevelGroupIds: make(map[int32]int32, len(skills)),
		SkillLevels:        make(map[int32][]EntityMSkillLevelGroup),
		SkillDetails:       make(map[int32]EntityMSkillDetail, len(skillDetails)),
		ReferenceStatuses:  make(map[int32][]EntityMPowerReferenceStatusGroup),
	}

	slices.SortFunc(catalog.CompanionSkillLevels, func(a, b EntityMCompanionSkillLevel) int {
		return cmp.Compare(a.CompanionLevelLowerLimit, b.CompanionLevelLowerLimit)
	})
	slices.SortFunc(catalog.CompanionAbilityLevels, func(a, b EntityMCompanionAbilityLevel) int {
		return cmp.Compare(a.CompanionLevelLowerLimit, b.CompanionLevelLowerLimit)
	})

	for _, row := range constants {
		catalog.Constants[model.PowerCalculationConstantValueType(row.PowerCalculationConstantValueType)] = row.ConstantValue
	}

	configValues := make(map[string]int32, len(configs))
	for _, row := range configs {
		if value, err := strconv.ParseInt(row.Value, 10, 32); err == nil {
			configValues[row.ConfigKey] = int32(value)
		}
	}
	catalog.CostumeThresholdLevel = configValues["COSTUME_STATUS_FUNCTION_THRESHOLD_LEVEL"]
	catalog.CostumeOverPermil = configValues["COSTUME_STATUS_FUNCTION_THRESHOLD_OVER_COEFFICIENT"]
	catalog.WeaponThresholdLevel = configValues["WEAPON_STATUS_FUNCTION_THRESHOLD_LEVEL"]
	catalog.WeaponOverPermil = configValues["WEAPON_STATUS_FUNCTION_THRESHOLD_OVER_COEFFICIENT"]

	formula := func(base, functionId int32) StatusFormula {
		fn, _ := resolver.Resolve(functionId)
		return StatusFormula{Base: base, Func: fn}
	}

	costumeBaseById := make(map[int32]EntityMCostumeBaseStatus, len(costumeBases))
	for _, row := range costumeBases {
		costumeBaseById[row.CostumeBaseStatusId] = row
	}
	costumeCalcById := make(map[int32]EntityMCostumeStatusCalculation, len(costumeCalcs))
	for _, row := range costumeCalcs {
		costumeCalcById[row.CostumeStatusCalculationId] = row
	}
	for id, row := range costume.Costumes {
		base, calc := costumeBaseById[row.CostumeBaseStatusId], costumeCalcById[row.CostumeStatusCalculationId]
		catalog.CostumeStatus[id] = StatusFormulas{
			Hp:       formula(base.Hp, calc.HpNumericalFunctionId),
			Attack:   formula(base.Attack, calc.AttackNumericalFunctionId),
			Vitality: formula(base.Vitality, calc.VitalityNumericalFunctionId),
		}
	}

	weaponBaseById := make(map[int32]EntityMWeaponBaseStatus, len(weaponBases))
	for _, row := range weaponBases {
		weaponBaseById[row.WeaponBaseStatusId] = row
	}
	weaponCalcById := make(map[int32]EntityMWeaponStatusCalculation, len(weaponCalcs))
	for _, row := range weaponCalcs {
		weaponCalcById[row.WeaponStatusCalculationId] = row
	}
	for id, row := range weapon.Weapons {
		base, calc := weaponBaseById[row.WeaponBaseStatusId], weaponCalcById[row.WeaponStatusCalculationId]
		catalog.WeaponStatus[id] = StatusFormulas{
			Hp:       formula(base.Hp, calc.HpNumericalFunctionId),
			Attack:   formula(base.Attack, calc.AttackNumericalFunctionId),
			Vitality: formula(base.Vitality, calc.VitalityNumericalFunctionId),
		}
	}

	companionBaseById := make(map[int32]EntityMCompanionBaseStatus, len(companionBases))
	for _, row := range companionBases {
		companionBaseById[row.CompanionBaseStatusId] = row
	}
	companionCalcById := make(map[int32]EntityMCompanionStatusCalculation, len(companionCalcs))
	for _, row := range companionCalcs {
		companionCalcById[row.CompanionStatusCalculationId] = row
	}
	for id, row := range companion.CompanionById {
		base, calc := companionBaseById[row.CompanionBaseStatusId], companionCalcById[row.CompanionStatusCalculationId]
		catalog.CompanionStatus[id] = StatusFormulas{
			Hp:       formula(base.Hp, calc.HpNumericalFunctionId),
			Attack:   formula(base.Attack, calc.AttackNumericalFunctionId),
			Vitality: formula(base.Vitality, calc.VitalityNumericalFunctionId),
		}
	}

	for id, row := range parts.PartsStatusMainById {
		catalog.PartsMainStatus[id] = PartsMainStatusFormula{
			Kind:        model.StatusKindType(row.StatusKindType),
			Calculation: model.StatusCalculationType(row.StatusCalculationType),
			Formula:     formula(row.StatusChangeInitialValue, row.StatusNumericalFunctionId),
		}
	}

	for _, row := range properHp {
		catalog.ProperAttributeHp[row.CostumeId] = row
	}

	statusById := make(map[int32]EntityMAbilityStatus, len(abilityStatuses))
	for _, row := range abilityStatuses {
		statusById[row.AbilityStatusId] = row
	}
	behaviourById := make(map[int32]EntityMAbilityBehaviour, len(behaviours))
	for _, row := range behaviours {
		behaviourById[row.AbilityBehaviourId] = row
	}
	statusActionById := make(map[int32]EntityMAbilityBehaviourActionStatus, len(statusActions))
	for _, row := range statusActions {
		statusActionById[row.AbilityBehaviourActionId] = row
	}
	statusDownActionById := make(map[int32]EntityMAbilityBehaviourActionStatusDown, len(statusDownActions))
	for _, row := range statusDownActions {
		statusDownActionById[row.AbilityBehaviourActionId] = row
	}
	passiveActionById := make(map[int32]EntityMAbilityBehaviourActionPassiveSkill, len(passiveActions))
	for _, row := range passiveActions {
		passiveActionById[row.AbilityBehaviourActionId] = row
	}
	groupBehaviours := make(map[int32][]EntityMAbilityBehaviourGroup)
	for _, row := range behaviourGroups {
		groupBehaviours[row.AbilityBehaviourGroupId] = append(groupBehaviours[row.AbilityBehaviourGroupId], row)
	}

	statusEffect := func(change, attribute, organization, scope, statusId, sign int32) AbilityStatusEffect {
		status := statusById[statusId]
		return AbilityStatusEffect{
			Change:       model.StatusCalculationType(change),
			Attribute:    model.AttributeConditionType(attribute),
			Organization: model.AbilityBehaviourStatusOrganizationConditionType(organization),
			Scope:        model.AbilityBehaviourStatusApplyScopeType(scope),
			Hp:           sign * status.Hp,
			Attack:       sign * status.Attack,
			Vitality:     sign * status.Vitality,
		}
	}

	for _, detail := range details {
		var effect AbilityEffect
		for _, link := range groupBehaviours[detail.AbilityBehaviourGroupId] {
			behaviour := behaviourById[link.AbilityBehaviourId]
			switch model.AbilityBehaviourType(behaviour.AbilityBehaviourType) {
			case model.AbilityBehaviourTypeStatus:
				action := statusActionById[behaviour.AbilityBehaviourActionId]
				effect.Statuses = append(effect.Statuses, statusEffect(action.AbilityBehaviourStatusChangeType, action.AttributeConditionType, action.AbilityOrganizationConditionType, action.ApplyScopeType, action.AbilityStatusId, 1))
			case model.AbilityBehaviourTypeStatusDown:
				action := statusDownActionById[behaviour.AbilityBehaviourActionId]
				effect.Statuses = append(effect.Statuses, statusEffect(action.AbilityBehaviourStatusChangeType, action.AttributeConditionType, action.AbilityOrganizationConditionType, action.ApplyScopeType, action.AbilityStatusId, -1))
			case model.AbilityBehaviourTypePassiveSkill:
				effect.PassiveSkills = append(effect.PassiveSkills, passiveActionById[behaviour.AbilityBehaviourActionId].SkillDetailId)
			}
		}
		catalog.AbilityEffects[detail.AbilityDetailId] = effect
	}

	for _, row := range costumeAbilitySlots {
		catalog.CostumeAbilitySlots[row.CostumeAbilityGroupId] = append(catalog.CostumeAbilitySlots[row.CostumeAbilityGroupId], row)
	}
	for _, row := range costumeAbilityLevels {
		catalog.CostumeAbilityLevels[row.CostumeAbilityLevelGroupId] = append(catalog.CostumeAbilityLevels[row.CostumeAbilityLevelGroupId], row)
	}
	for _, row := range companionAbilities {
		catalog.CompanionAbilities[row.CompanionAbilityGroupId] = append(catalog.CompanionAbilities[row.CompanionAbilityGroupId], row)
	}
	for _, row := range characters {
		catalog.CharacterLevelBonusGroupIds[row.CharacterId] = row.CharacterLevelBonusAbilityGroupId
	}
	for _, row := range levelBonuses {
		catalog.CharacterLevelBonuses[row.CharacterLevelBonusAbilityGroupId] = append(catalog.CharacterLevelBonuses[row.CharacterLevelBonusAbilityGroupId], row)
	}
	for _, row := range partsGroups {
		catalog.PartsSeriesByGroupId[row.PartsGroupId] = row.PartsSeriesId
	}
	bonusesByGroup := make(map[int32][]EntityMPartsSeriesBonusAbilityGroup)
	for _, row := range seriesBonuses {
		bonusesByGroup[row.PartsSeriesBonusAbilityGroupId] = append(bonusesByGroup[row.PartsSeriesBonusAbilityGroupId], row)
	}
	for _, row := range partsSeries {
		catalog.PartsSeriesBonuses[row.PartsSeriesId] = bonusesByGroup[row.PartsSeriesBonusAbilityGroupId]
	}

	for _, row := range skills {
		catalog.SkillLevelGroupIds[row.SkillId] = row.SkillLevelGroupId
	}
	for _, row := range skillLevels {
		catalog.SkillLevels[row.SkillLevelGroupId] = append(catalog.SkillLevels[row.SkillLevelGroupId], row)
	}
	for _, row := range skillDetails {
		catalog.SkillDetails[row.SkillDetailId] = row
	}
	for _, row := range referenceStatuses {
		catalog.ReferenceStatuses[row.PowerReferenceStatusGroupId] = append(catalog.ReferenceStatuses[row.PowerReferenceStatusGroupId], row)
	}

	return catalog, nil
}
