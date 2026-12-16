package costumebonus

import (
	"sort"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

type levelBonusEffect struct {
	calc model.StatusCalculationType
	kind model.StatusKindType
}

var levelBonusEffects = map[model.CostumeLevelBonusType]levelBonusEffect{
	model.CostumeLevelBonusTypeAgilityAdd:        {model.StatusCalculationTypeAdd, model.StatusKindTypeAgility},
	model.CostumeLevelBonusTypeAgilityMultiply:   {model.StatusCalculationTypeMultiply, model.StatusKindTypeAgility},
	model.CostumeLevelBonusTypeAttackAdd:         {model.StatusCalculationTypeAdd, model.StatusKindTypeAttack},
	model.CostumeLevelBonusTypeAttackMultiply:    {model.StatusCalculationTypeMultiply, model.StatusKindTypeAttack},
	model.CostumeLevelBonusTypeCriticalAttackAdd: {model.StatusCalculationTypeAdd, model.StatusKindTypeCriticalAttack},
	model.CostumeLevelBonusTypeCriticalRatioAdd:  {model.StatusCalculationTypeAdd, model.StatusKindTypeCriticalRatio},
	model.CostumeLevelBonusTypeHpAdd:             {model.StatusCalculationTypeAdd, model.StatusKindTypeHp},
	model.CostumeLevelBonusTypeHpMultiply:        {model.StatusCalculationTypeMultiply, model.StatusKindTypeHp},
	model.CostumeLevelBonusTypeVitalityAdd:       {model.StatusCalculationTypeAdd, model.StatusKindTypeVitality},
	model.CostumeLevelBonusTypeVitalityMultiply:  {model.StatusCalculationTypeMultiply, model.StatusKindTypeVitality},
}

type Stats struct {
	Hp             int32
	Attack         int32
	Vitality       int32
	Agility        int32
	CriticalRatio  int32
	CriticalAttack int32
}

type Bonus struct {
	Add           Stats
	Multiply      Stats
	LatestVersion int64
}

func (b Bonus) For(calc model.StatusCalculationType) Stats {
	if calc == model.StatusCalculationTypeMultiply {
		return b.Multiply
	}
	return b.Add
}

func (b *Bonus) Accumulate(calc model.StatusCalculationType, kind model.StatusKindType, value int32) {
	var stats *Stats
	switch calc {
	case model.StatusCalculationTypeAdd:
		stats = &b.Add
	case model.StatusCalculationTypeMultiply:
		stats = &b.Multiply
	default:
		return
	}
	switch kind {
	case model.StatusKindTypeAgility:
		stats.Agility += value
	case model.StatusKindTypeAttack:
		stats.Attack += value
	case model.StatusKindTypeCriticalAttack:
		stats.CriticalAttack += value
	case model.StatusKindTypeCriticalRatio:
		stats.CriticalRatio += value
	case model.StatusKindTypeHp:
		stats.Hp += value
	case model.StatusKindTypeVitality:
		stats.Vitality += value
	}
}

type ReleasedLevel struct {
	Level         int32
	LatestVersion int64
}

type LotteryAbility struct {
	UserCostumeUuid string
	SlotNumber      int32
	AbilityId       int32
	AbilityLevel    int32
	LatestVersion   int64
}

func LevelBonusesByCharacter(c *masterdata.CostumeBonusCatalog, costumes map[string]store.CostumeState) map[int32]Bonus {
	bonuses := make(map[int32]Bonus)
	for _, costume := range costumes {
		master, ok := c.Costumes[costume.CostumeId]
		if !ok {
			continue
		}
		bonus := bonuses[master.CharacterId]
		for _, row := range c.LevelBonuses[master.CostumeLevelBonusId] {
			if row.Level > costume.Level {
				continue
			}
			if effect, ok := levelBonusEffects[model.CostumeLevelBonusType(row.CostumeLevelBonusType)]; ok {
				bonus.Accumulate(effect.calc, effect.kind, row.EffectValue)
			}
		}
		bonus.LatestVersion = max(bonus.LatestVersion, costume.LatestVersion)
		bonuses[master.CharacterId] = bonus
	}
	return bonuses
}

func ReleasedLevelsByCostumeId(c *masterdata.CostumeBonusCatalog, costumes map[string]store.CostumeState) map[int32]ReleasedLevel {
	highest := make(map[int32]store.CostumeState)
	for _, costume := range costumes {
		if cur, ok := highest[costume.CostumeId]; ok &&
			(cur.Level > costume.Level || cur.Level == costume.Level && cur.LatestVersion >= costume.LatestVersion) {
			continue
		}
		highest[costume.CostumeId] = costume
	}

	released := make(map[int32]ReleasedLevel, len(highest))
	for costumeId, costume := range highest {
		var level int32
		for _, row := range c.LevelBonuses[c.Costumes[costumeId].CostumeLevelBonusId] {
			if row.Level <= costume.Level && row.Level > level {
				level = row.Level
			}
		}
		released[costumeId] = ReleasedLevel{Level: level, LatestVersion: costume.LatestVersion}
	}
	return released
}

func ConfirmedLevel(c *masterdata.CostumeBonusCatalog, costumeId, seenLevel int32) int32 {
	var level int32
	for _, row := range c.LevelBonuses[c.Costumes[costumeId].CostumeLevelBonusId] {
		if row.Level <= seenLevel && row.Level > level {
			level = row.Level
		}
	}

	return level
}

func RaiseConfirmedLevel(confirmed, requested, released int32) (int32, bool) {
	if requested <= confirmed || requested > released {
		return confirmed, false
	}

	return requested, true
}

func LotteryStatusUpsByCostume(c *masterdata.CostumeBonusCatalog, costumes map[string]store.CostumeState, effects map[store.CostumeLotteryEffectKey]store.CostumeLotteryEffectState) map[string]Bonus {
	bonuses := make(map[string]Bonus)
	for key, effect := range effects {
		odds, ok := drawnOdds(c, costumes, key, effect)
		if !ok || model.CostumeLotteryEffectType(odds.CostumeLotteryEffectType) != model.CostumeLotteryEffectTypeStatusUp {
			continue
		}
		targets := c.StatusUpTargets[odds.CostumeLotteryEffectTargetId]
		if len(targets) == 0 {
			continue
		}
		bonus := bonuses[key.UserCostumeUuid]
		for _, target := range targets {
			bonus.Accumulate(model.StatusCalculationType(target.StatusCalculationType), model.StatusKindType(target.StatusKindType), target.EffectValue)
		}
		bonus.LatestVersion = max(bonus.LatestVersion, effect.LatestVersion)
		bonuses[key.UserCostumeUuid] = bonus
	}
	return bonuses
}

func LotteryAbilities(c *masterdata.CostumeBonusCatalog, costumes map[string]store.CostumeState, effects map[store.CostumeLotteryEffectKey]store.CostumeLotteryEffectState) []LotteryAbility {
	abilities := make([]LotteryAbility, 0)
	for key, effect := range effects {
		odds, ok := drawnOdds(c, costumes, key, effect)
		if !ok || model.CostumeLotteryEffectType(odds.CostumeLotteryEffectType) != model.CostumeLotteryEffectTypeAbility {
			continue
		}
		target, ok := c.AbilityTargets[odds.CostumeLotteryEffectTargetId]
		if !ok {
			continue
		}
		abilities = append(abilities, LotteryAbility{
			UserCostumeUuid: key.UserCostumeUuid,
			SlotNumber:      key.SlotNumber,
			AbilityId:       target.AbilityId,
			AbilityLevel:    target.AbilityLevel,
			LatestVersion:   effect.LatestVersion,
		})
	}
	sort.Slice(abilities, func(i, j int) bool {
		if abilities[i].UserCostumeUuid != abilities[j].UserCostumeUuid {
			return abilities[i].UserCostumeUuid < abilities[j].UserCostumeUuid
		}
		return abilities[i].SlotNumber < abilities[j].SlotNumber
	})
	return abilities
}

func drawnOdds(c *masterdata.CostumeBonusCatalog, costumes map[string]store.CostumeState, key store.CostumeLotteryEffectKey, effect store.CostumeLotteryEffectState) (masterdata.EntityMCostumeLotteryEffectOddsGroup, bool) {
	if effect.OddsNumber == 0 {
		return masterdata.EntityMCostumeLotteryEffectOddsGroup{}, false
	}
	costume, ok := costumes[key.UserCostumeUuid]
	if !ok {
		return masterdata.EntityMCostumeLotteryEffectOddsGroup{}, false
	}
	slot, ok := c.LotteryEffects[masterdata.CostumeLotterySlotKey{CostumeId: costume.CostumeId, SlotNumber: key.SlotNumber}]
	if !ok {
		return masterdata.EntityMCostumeLotteryEffectOddsGroup{}, false
	}
	odds, ok := c.LotteryOdds[masterdata.CostumeLotteryOddsKey{OddsGroupId: slot.CostumeLotteryEffectOddsGroupId, OddsNumber: effect.OddsNumber}]
	return odds, ok
}
