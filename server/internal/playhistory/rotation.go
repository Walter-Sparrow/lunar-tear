package playhistory

import (
	"time"

	"lunar-tear/server/internal/model"
)

const weekMillis = int64(7 * 24 * time.Hour / time.Millisecond)

type slotGroup struct {
	category model.PlayHistoryCategory
	slots    int
	members  []model.PlayHistoryType
}

var layout = []slotGroup{
	{model.PlayHistoryCategoryGreed, 1, []model.PlayHistoryType{
		model.PlayHistoryTypeExchangeTrades,
		model.PlayHistoryTypeItemShopPurchases,
		model.PlayHistoryTypeChapterSummons,
		model.PlayHistoryTypeEventSummons,
	}},
	{model.PlayHistoryCategoryVice, 1, []model.PlayHistoryType{
		model.PlayHistoryTypeShootingGames,
		model.PlayHistoryTypeBestArenaWinStreak,
	}},
	{model.PlayHistoryCategoryMania, 2, []model.PlayHistoryType{
		model.PlayHistoryTypeCharacterTypes,
		model.PlayHistoryTypeWeaponTypes,
		model.PlayHistoryTypeCompanionTypes,
		model.PlayHistoryTypeMemoirTypes,
	}},
	{model.PlayHistoryCategoryZeal, 2, []model.PlayHistoryType{
		model.PlayHistoryTypeArenaMatches,
		model.PlayHistoryTypeCharactersEnhanced,
		model.PlayHistoryTypeCharacterSkills,
		model.PlayHistoryTypeCharactersAscended,
		model.PlayHistoryTypeWeaponsEnhanced,
		model.PlayHistoryTypeWeaponSkills,
		model.PlayHistoryTypeWeaponsEvolved,
		model.PlayHistoryTypeWeaponsAscended,
		model.PlayHistoryTypeCompanionsEnhanced,
		model.PlayHistoryTypeMemoirsEnhanced,
	}},
	{model.PlayHistoryCategoryWill, 1, []model.PlayHistoryType{
		model.PlayHistoryTypeDistanceWalked,
		model.PlayHistoryTypePartyEliminated,
		model.PlayHistoryTypeExplorationTwoGames,
	}},
	{model.PlayHistoryCategoryWisdom, 1, []model.PlayHistoryType{
		model.PlayHistoryTypeDaysLoggedIn,
	}},
}

func Select(weeklyVersion int64) []model.PlayHistoryType {
	week := weeklyVersion / weekMillis

	var picked []model.PlayHistoryType
	for _, group := range layout {
		n := int64(len(group.members))
		for i := range int64(group.slots) {
			picked = append(picked, group.members[(week*int64(group.slots)+i)%n])
		}
	}

	return picked
}
