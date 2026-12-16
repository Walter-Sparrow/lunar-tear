package userdata

import (
	"sort"

	"lunar-tear/server/internal/costumebonus"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
	"lunar-tear/server/internal/utils"
)

var statusCalculationTypes = []model.StatusCalculationType{
	model.StatusCalculationTypeAdd,
	model.StatusCalculationTypeMultiply,
}

func init() {
	register("IUserCharacterCostumeLevelBonus", func(user store.UserState) string {
		if masterRefs().costumeBonus == nil {
			return "[]"
		}
		s, _ := utils.EncodeJSONMaps(characterCostumeLevelBonusRecords(user)...)
		return s
	})
	register("IUserCostumeLevelBonusReleaseStatus", func(user store.UserState) string {
		if masterRefs().costumeBonus == nil {
			return "[]"
		}
		s, _ := utils.EncodeJSONMaps(costumeLevelBonusReleaseStatusRecords(user)...)
		return s
	})
	register("IUserCostumeLotteryEffectStatusUp", func(user store.UserState) string {
		if masterRefs().costumeBonus == nil {
			return "[]"
		}
		s, _ := utils.EncodeJSONMaps(costumeLotteryEffectStatusUpRecords(user)...)
		return s
	})
	register("IUserCostumeLotteryEffectAbility", func(user store.UserState) string {
		if masterRefs().costumeBonus == nil {
			return "[]"
		}
		s, _ := utils.EncodeJSONMaps(costumeLotteryEffectAbilityRecords(user)...)
		return s
	})
}

func statBonusRecord(userId int64, calc model.StatusCalculationType, stats costumebonus.Stats, latestVersion int64) map[string]any {
	return map[string]any{
		"userId":                userId,
		"statusCalculationType": int32(calc),
		"hp":                    stats.Hp,
		"attack":                stats.Attack,
		"vitality":              stats.Vitality,
		"agility":               stats.Agility,
		"criticalRatio":         stats.CriticalRatio,
		"criticalAttack":        stats.CriticalAttack,
		"latestVersion":         latestVersion,
	}
}

func characterCostumeLevelBonusRecords(user store.UserState) []map[string]any {
	bonuses := costumebonus.LevelBonusesByCharacter(masterRefs().costumeBonus, user.Costumes)
	characterIds := make([]int, 0, len(bonuses))
	for characterId := range bonuses {
		characterIds = append(characterIds, int(characterId))
	}
	sort.Ints(characterIds)

	records := make([]map[string]any, 0, len(characterIds)*len(statusCalculationTypes))
	for _, characterId := range characterIds {
		bonus := bonuses[int32(characterId)]
		for _, calc := range statusCalculationTypes {
			record := statBonusRecord(user.UserId, calc, bonus.For(calc), bonus.LatestVersion)
			record["characterId"] = int32(characterId)
			records = append(records, record)
		}
	}
	return records
}

func costumeLevelBonusReleaseStatusRecords(user store.UserState) []map[string]any {
	released := costumebonus.ReleasedLevelsByCostumeId(masterRefs().costumeBonus, user.Costumes)
	costumeIds := make([]int, 0, len(released))
	for costumeId := range released {
		costumeIds = append(costumeIds, int(costumeId))
	}
	sort.Ints(costumeIds)

	records := make([]map[string]any, 0, len(costumeIds))
	for _, costumeId := range costumeIds {
		row := released[int32(costumeId)]
		confirmed := min(costumebonus.ConfirmedLevel(masterRefs().costumeBonus, int32(costumeId), user.CostumeLevelBonusSeenLevels[int32(costumeId)]), row.Level)
		records = append(records, map[string]any{
			"userId":                 user.UserId,
			"costumeId":              int32(costumeId),
			"lastReleasedBonusLevel": row.Level,
			"confirmedBonusLevel":    confirmed,
			"latestVersion":          row.LatestVersion,
		})
	}
	return records
}

func costumeLotteryEffectStatusUpRecords(user store.UserState) []map[string]any {
	bonuses := costumebonus.LotteryStatusUpsByCostume(masterRefs().costumeBonus, user.Costumes, user.CostumeLotteryEffects)
	uuids := make([]string, 0, len(bonuses))
	for uuid := range bonuses {
		uuids = append(uuids, uuid)
	}
	sort.Strings(uuids)

	records := make([]map[string]any, 0, len(uuids)*len(statusCalculationTypes))
	for _, uuid := range uuids {
		bonus := bonuses[uuid]
		for _, calc := range statusCalculationTypes {
			record := statBonusRecord(user.UserId, calc, bonus.For(calc), bonus.LatestVersion)
			record["userCostumeUuid"] = uuid
			records = append(records, record)
		}
	}
	return records
}

func costumeLotteryEffectAbilityRecords(user store.UserState) []map[string]any {
	abilities := costumebonus.LotteryAbilities(masterRefs().costumeBonus, user.Costumes, user.CostumeLotteryEffects)
	records := make([]map[string]any, 0, len(abilities))
	for _, ability := range abilities {
		records = append(records, map[string]any{
			"userId":          user.UserId,
			"userCostumeUuid": ability.UserCostumeUuid,
			"slotNumber":      ability.SlotNumber,
			"abilityId":       ability.AbilityId,
			"abilityLevel":    ability.AbilityLevel,
			"latestVersion":   ability.LatestVersion,
		})
	}
	return records
}
