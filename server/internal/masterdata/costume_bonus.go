package masterdata

import (
	"fmt"

	"lunar-tear/server/internal/utils"
)

type CostumeLotterySlotKey struct {
	CostumeId  int32
	SlotNumber int32
}

type CostumeLotteryOddsKey struct {
	OddsGroupId int32
	OddsNumber  int32
}

type CostumeBonusCatalog struct {
	Costumes        map[int32]EntityMCostume
	LevelBonuses    map[int32][]EntityMCostumeLevelBonus
	LotteryEffects  map[CostumeLotterySlotKey]EntityMCostumeLotteryEffect
	LotteryOdds     map[CostumeLotteryOddsKey]EntityMCostumeLotteryEffectOddsGroup
	StatusUpTargets map[int32][]EntityMCostumeLotteryEffectTargetStatusUp
	AbilityTargets  map[int32]EntityMCostumeLotteryEffectTargetAbility
}

func LoadCostumeBonusCatalog() (*CostumeBonusCatalog, error) {
	costumes, err := utils.ReadTable[EntityMCostume]("m_costume")
	if err != nil {
		return nil, fmt.Errorf("load costume table: %w", err)
	}
	levelBonusRows, err := utils.ReadTable[EntityMCostumeLevelBonus]("m_costume_level_bonus")
	if err != nil {
		return nil, fmt.Errorf("load costume level bonus table: %w", err)
	}
	lotteryEffectRows, err := utils.ReadTable[EntityMCostumeLotteryEffect]("m_costume_lottery_effect")
	if err != nil {
		return nil, fmt.Errorf("load costume lottery effect table: %w", err)
	}
	oddsRows, err := utils.ReadTable[EntityMCostumeLotteryEffectOddsGroup]("m_costume_lottery_effect_odds_group")
	if err != nil {
		return nil, fmt.Errorf("load costume lottery effect odds group table: %w", err)
	}
	statusUpRows, err := utils.ReadTable[EntityMCostumeLotteryEffectTargetStatusUp]("m_costume_lottery_effect_target_status_up")
	if err != nil {
		return nil, fmt.Errorf("load costume lottery effect target status up table: %w", err)
	}
	abilityRows, err := utils.ReadTable[EntityMCostumeLotteryEffectTargetAbility]("m_costume_lottery_effect_target_ability")
	if err != nil {
		return nil, fmt.Errorf("load costume lottery effect target ability table: %w", err)
	}

	catalog := &CostumeBonusCatalog{
		Costumes:        make(map[int32]EntityMCostume, len(costumes)),
		LevelBonuses:    make(map[int32][]EntityMCostumeLevelBonus),
		LotteryEffects:  make(map[CostumeLotterySlotKey]EntityMCostumeLotteryEffect, len(lotteryEffectRows)),
		LotteryOdds:     make(map[CostumeLotteryOddsKey]EntityMCostumeLotteryEffectOddsGroup, len(oddsRows)),
		StatusUpTargets: make(map[int32][]EntityMCostumeLotteryEffectTargetStatusUp),
		AbilityTargets:  make(map[int32]EntityMCostumeLotteryEffectTargetAbility, len(abilityRows)),
	}
	for _, row := range costumes {
		catalog.Costumes[row.CostumeId] = row
	}
	for _, row := range levelBonusRows {
		catalog.LevelBonuses[row.CostumeLevelBonusId] = append(catalog.LevelBonuses[row.CostumeLevelBonusId], row)
	}
	for _, row := range lotteryEffectRows {
		catalog.LotteryEffects[CostumeLotterySlotKey{CostumeId: row.CostumeId, SlotNumber: row.SlotNumber}] = row
	}
	for _, row := range oddsRows {
		catalog.LotteryOdds[CostumeLotteryOddsKey{OddsGroupId: row.CostumeLotteryEffectOddsGroupId, OddsNumber: row.OddsNumber}] = row
	}
	for _, row := range statusUpRows {
		catalog.StatusUpTargets[row.CostumeLotteryEffectTargetStatusUpId] = append(catalog.StatusUpTargets[row.CostumeLotteryEffectTargetStatusUpId], row)
	}
	for _, row := range abilityRows {
		catalog.AbilityTargets[row.CostumeLotteryEffectTargetAbilityId] = row
	}
	return catalog, nil
}
