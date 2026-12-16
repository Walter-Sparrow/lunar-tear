package missionflow

import (
	"fmt"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/store"
)

type entityLevel struct {
	id    int32
	level int32
}

type levelKind func(*store.UserState, *Catalog) map[string]entityLevel

func costumeLevels(user *store.UserState, _ *Catalog) map[string]entityLevel {
	levels := make(map[string]entityLevel, len(user.Costumes))
	for uuid, costume := range user.Costumes {
		levels[uuid] = entityLevel{costume.CostumeId, costume.Level}
	}

	return levels
}

func weaponLevels(user *store.UserState, _ *Catalog) map[string]entityLevel {
	levels := make(map[string]entityLevel, len(user.Weapons))
	for uuid, weapon := range user.Weapons {
		levels[uuid] = entityLevel{weapon.WeaponId, weapon.Level}
	}

	return levels
}

func costumeSkillLevels(user *store.UserState, _ *Catalog) map[string]entityLevel {
	levels := make(map[string]entityLevel, len(user.CostumeActiveSkills))
	for uuid, skill := range user.CostumeActiveSkills {
		if costume, owned := user.Costumes[uuid]; owned {
			levels[uuid] = entityLevel{costume.CostumeId, skill.Level}
		}
	}

	return levels
}

func costumeAbilityLevels(user *store.UserState, c *Catalog) map[string]entityLevel {
	levels := make(map[string]entityLevel, len(user.Costumes))
	for uuid, costume := range user.Costumes {
		levels[uuid] = entityLevel{costume.CostumeId, c.costumeAbilityLevel(costume.CostumeId, costume.LimitBreakCount)}
	}

	return levels
}

func weaponSkillLevels(user *store.UserState, _ *Catalog) map[string]entityLevel {
	levels := make(map[string]entityLevel, len(user.WeaponSkills))
	for uuid, skills := range user.WeaponSkills {
		weapon, owned := user.Weapons[uuid]
		if !owned {
			continue
		}

		for _, skill := range skills {
			levels[fmt.Sprintf("%s/%d", uuid, skill.SlotNumber)] = entityLevel{weapon.WeaponId, skill.Level}
		}
	}

	return levels
}

func weaponAbilityLevels(user *store.UserState, _ *Catalog) map[string]entityLevel {
	levels := make(map[string]entityLevel, len(user.WeaponAbilities))
	for uuid, abilities := range user.WeaponAbilities {
		weapon, owned := user.Weapons[uuid]
		if !owned {
			continue
		}

		for _, ability := range abilities {
			levels[fmt.Sprintf("%s/%d", uuid, ability.SlotNumber)] = entityLevel{weapon.WeaponId, ability.Level}
		}
	}

	return levels
}

func observeRaised(kind levelKind) func(*updateView, *target) (int32, bool) {
	return func(v *updateView, t *target) (int32, bool) {
		before := kind(v.before, v.cat)

		raised := make(map[int32]int32)
		for key, now := range kind(v.user, v.cat) {
			if previous, existed := before[key]; existed && now.level > previous.level {
				raised[now.id] = max(raised[now.id], now.level)
			}
		}

		return highestObserved(raised, t)
	}
}

func highestLevel(kind levelKind) func(*updateView, *target) (int32, bool) {
	return func(v *updateView, t *target) (int32, bool) {
		highest := make(map[int32]int32)
		for _, entity := range kind(v.user, v.cat) {
			highest[entity.id] = max(highest[entity.id], entity.level)
		}

		return highestObserved(highest, t)
	}
}

func (c *Catalog) costumeAbilityLevel(costumeId, limitBreakCount int32) int32 {
	var best int32
	for _, levelGroupId := range c.costumeAbilitySlots[costumeId] {
		best = max(best, abilityLevelAt(c.abilityLevelRows[levelGroupId], limitBreakCount))
	}

	return best
}

func abilityLevelAt(rows []masterdata.EntityMCostumeAbilityLevelGroup, limitBreakCount int32) int32 {
	closest := int32(-1)

	var level int32
	for _, row := range rows {
		if row.CostumeLimitBreakCountLowerLimit <= limitBreakCount && row.CostumeLimitBreakCountLowerLimit > closest {
			closest, level = row.CostumeLimitBreakCountLowerLimit, row.AbilityLevel
		}
	}

	return level
}
