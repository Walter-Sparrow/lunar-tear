package masterdata

import (
	"fmt"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/utils"
)

type PvpOpponentCatalog struct {
	AbilityLevelGroupIds   map[int32]int32
	AbilityLevels          map[int32][]EntityMAbilityLevelGroup
	AbilityDetailIds       map[int32]bool
	PartsGroupIds          map[int32]bool
	Thoughts               map[int32]EntityMThought
	CostumeAwakenAbilities map[int32]EntityMCostumeAwakenAbility
	WeaponAwakenEffects    map[int32][]EntityMWeaponAwakenEffectGroup
	WeaponAwakenAbilities  map[int32]EntityMWeaponAwakenAbility
	WeaponAwakenStatusUps  map[int32][]EntityMWeaponAwakenStatusUpGroup
	StainedGlasses         map[int32]EntityMStainedGlass
	StainedGlassTargets    map[int32][]EntityMStainedGlassStatusUpTargetGroup
	StainedGlassStatusUps  map[int32][]EntityMStainedGlassStatusUpGroup
	StainedGlassByItemId   map[int32]int32
}

func (c *PvpOpponentCatalog) AbilityResolves(abilityId, level int32) bool {
	groupId, ok := c.AbilityLevelGroupIds[abilityId]
	if !ok {
		return false
	}

	closest := int32(-1)
	var detailId int32
	for _, row := range c.AbilityLevels[groupId] {
		if row.LevelLowerLimit <= level && row.LevelLowerLimit > closest {
			closest, detailId = row.LevelLowerLimit, row.AbilityDetailId
		}
	}

	return closest >= 0 && c.AbilityDetailIds[detailId]
}

func LoadPvpOpponentCatalog() (*PvpOpponentCatalog, error) {
	// The original data file misspells this table's key.
	abilities, err := utils.ReadTable[EntityMAbility]("m_abiliwy")
	if err != nil {
		return nil, fmt.Errorf("load ability table: %w", err)
	}
	levelGroups, err := utils.ReadTable[EntityMAbilityLevelGroup]("m_ability_level_group")
	if err != nil {
		return nil, fmt.Errorf("load ability level group table: %w", err)
	}
	details, err := utils.ReadTable[EntityMAbilityDetail]("m_ability_detail")
	if err != nil {
		return nil, fmt.Errorf("load ability detail table: %w", err)
	}
	partsGroups, err := utils.ReadTable[EntityMPartsGroup]("m_parts_group")
	if err != nil {
		return nil, fmt.Errorf("load parts group table: %w", err)
	}
	thoughts, err := utils.ReadTable[EntityMThought]("m_thought")
	if err != nil {
		return nil, fmt.Errorf("load thought table: %w", err)
	}
	costumeAwakenAbilities, err := utils.ReadTable[EntityMCostumeAwakenAbility]("m_costume_awaken_ability")
	if err != nil {
		return nil, fmt.Errorf("load costume awaken ability table: %w", err)
	}
	weaponEffects, err := utils.ReadTable[EntityMWeaponAwakenEffectGroup]("m_weapon_awaken_effect_group")
	if err != nil {
		return nil, fmt.Errorf("load weapon awaken effect group table: %w", err)
	}
	weaponAbilities, err := utils.ReadTable[EntityMWeaponAwakenAbility]("m_weapon_awaken_ability")
	if err != nil {
		return nil, fmt.Errorf("load weapon awaken ability table: %w", err)
	}
	weaponStatusUps, err := utils.ReadTable[EntityMWeaponAwakenStatusUpGroup]("m_weapon_awaken_status_up_group")
	if err != nil {
		return nil, fmt.Errorf("load weapon awaken status up group table: %w", err)
	}
	stainedGlasses, err := utils.ReadTable[EntityMStainedGlass]("m_stained_glass")
	if err != nil {
		return nil, fmt.Errorf("load stained glass table: %w", err)
	}
	glassTargets, err := utils.ReadTable[EntityMStainedGlassStatusUpTargetGroup]("m_stained_glass_status_up_target_group")
	if err != nil {
		return nil, fmt.Errorf("load stained glass target group table: %w", err)
	}
	glassStatusUps, err := utils.ReadTable[EntityMStainedGlassStatusUpGroup]("m_stained_glass_status_up_group")
	if err != nil {
		return nil, fmt.Errorf("load stained glass status up group table: %w", err)
	}
	importantItems, err := utils.ReadTable[EntityMImportantItem]("m_important_item")
	if err != nil {
		return nil, fmt.Errorf("load important item table: %w", err)
	}

	catalog := &PvpOpponentCatalog{
		AbilityLevelGroupIds:   make(map[int32]int32, len(abilities)),
		AbilityLevels:          make(map[int32][]EntityMAbilityLevelGroup),
		AbilityDetailIds:       make(map[int32]bool, len(details)),
		PartsGroupIds:          make(map[int32]bool, len(partsGroups)),
		Thoughts:               make(map[int32]EntityMThought, len(thoughts)),
		CostumeAwakenAbilities: make(map[int32]EntityMCostumeAwakenAbility, len(costumeAwakenAbilities)),
		WeaponAwakenEffects:    make(map[int32][]EntityMWeaponAwakenEffectGroup),
		WeaponAwakenAbilities:  make(map[int32]EntityMWeaponAwakenAbility, len(weaponAbilities)),
		WeaponAwakenStatusUps:  make(map[int32][]EntityMWeaponAwakenStatusUpGroup),
		StainedGlasses:         make(map[int32]EntityMStainedGlass, len(stainedGlasses)),
		StainedGlassTargets:    make(map[int32][]EntityMStainedGlassStatusUpTargetGroup),
		StainedGlassStatusUps:  make(map[int32][]EntityMStainedGlassStatusUpGroup),
		StainedGlassByItemId:   make(map[int32]int32),
	}

	for _, row := range abilities {
		catalog.AbilityLevelGroupIds[row.AbilityId] = row.AbilityLevelGroupId
	}
	for _, row := range levelGroups {
		catalog.AbilityLevels[row.AbilityLevelGroupId] = append(catalog.AbilityLevels[row.AbilityLevelGroupId], row)
	}
	for _, row := range details {
		catalog.AbilityDetailIds[row.AbilityDetailId] = true
	}

	for _, row := range partsGroups {
		catalog.PartsGroupIds[row.PartsGroupId] = true
	}
	for _, row := range thoughts {
		catalog.Thoughts[row.ThoughtId] = row
	}

	for _, row := range costumeAwakenAbilities {
		catalog.CostumeAwakenAbilities[row.CostumeAwakenAbilityId] = row
	}
	for _, row := range weaponEffects {
		catalog.WeaponAwakenEffects[row.WeaponAwakenEffectGroupId] = append(catalog.WeaponAwakenEffects[row.WeaponAwakenEffectGroupId], row)
	}
	for _, row := range weaponAbilities {
		catalog.WeaponAwakenAbilities[row.WeaponAwakenAbilityId] = row
	}
	for _, row := range weaponStatusUps {
		catalog.WeaponAwakenStatusUps[row.WeaponAwakenStatusUpGroupId] = append(catalog.WeaponAwakenStatusUps[row.WeaponAwakenStatusUpGroupId], row)
	}

	for _, row := range stainedGlasses {
		catalog.StainedGlasses[row.StainedGlassId] = row
	}
	for _, row := range glassTargets {
		catalog.StainedGlassTargets[row.StainedGlassStatusUpTargetGroupId] = append(catalog.StainedGlassTargets[row.StainedGlassStatusUpTargetGroupId], row)
	}
	for _, row := range glassStatusUps {
		catalog.StainedGlassStatusUps[row.StainedGlassStatusUpGroupId] = append(catalog.StainedGlassStatusUps[row.StainedGlassStatusUpGroupId], row)
	}
	for _, row := range importantItems {
		if model.ImportantItemType(row.ImportantItemType) == model.ImportantItemTypeStainedGlass {
			catalog.StainedGlassByItemId[row.ImportantItemId] = row.ExternalReferenceId
		}
	}

	return catalog, nil
}
