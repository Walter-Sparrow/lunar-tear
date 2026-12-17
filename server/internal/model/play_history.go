package model

type PlayHistoryType int32

const (
	PlayHistoryTypeChapterSummons      PlayHistoryType = 1
	PlayHistoryTypeEventSummons        PlayHistoryType = 2
	PlayHistoryTypeItemShopPurchases   PlayHistoryType = 3
	PlayHistoryTypeExchangeTrades      PlayHistoryType = 4
	PlayHistoryTypePartyEliminated     PlayHistoryType = 5
	PlayHistoryTypeShootingGames       PlayHistoryType = 6
	PlayHistoryTypeExplorationTwoGames PlayHistoryType = 7
	PlayHistoryTypeBestArenaWinStreak  PlayHistoryType = 11
	PlayHistoryTypeDistanceWalked      PlayHistoryType = 13
	PlayHistoryTypeCharacterTypes      PlayHistoryType = 14
	PlayHistoryTypeWeaponTypes         PlayHistoryType = 15
	PlayHistoryTypeCompanionTypes      PlayHistoryType = 16
	PlayHistoryTypeMemoirTypes         PlayHistoryType = 17
	PlayHistoryTypeDaysLoggedIn        PlayHistoryType = 18
	PlayHistoryTypeArenaMatches        PlayHistoryType = 19
	PlayHistoryTypeCharactersEnhanced  PlayHistoryType = 20
	PlayHistoryTypeCharacterSkills     PlayHistoryType = 21
	PlayHistoryTypeCharactersAscended  PlayHistoryType = 22
	PlayHistoryTypeWeaponsEnhanced     PlayHistoryType = 23
	PlayHistoryTypeWeaponSkills        PlayHistoryType = 24
	PlayHistoryTypeWeaponsEvolved      PlayHistoryType = 25
	PlayHistoryTypeWeaponsAscended     PlayHistoryType = 26
	PlayHistoryTypeCompanionsEnhanced  PlayHistoryType = 27
	PlayHistoryTypeMemoirsEnhanced     PlayHistoryType = 28
	PlayHistoryTypeCheersSent          PlayHistoryType = 100
	PlayHistoryTypeQuestBattlesRetired PlayHistoryType = 101
	PlayHistoryTypeMamaTaps            PlayHistoryType = 102
	PlayHistoryTypeWizardsDefeated     PlayHistoryType = 103
	PlayHistoryTypeQuestSkipClears     PlayHistoryType = 104
)

type PlayHistoryCategory int32

const (
	PlayHistoryCategoryGreed  PlayHistoryCategory = 1
	PlayHistoryCategoryVice   PlayHistoryCategory = 2
	PlayHistoryCategoryMania  PlayHistoryCategory = 3
	PlayHistoryCategoryZeal   PlayHistoryCategory = 4
	PlayHistoryCategoryWill   PlayHistoryCategory = 5
	PlayHistoryCategoryWisdom PlayHistoryCategory = 6
)

type ExploreGroup int32

const (
	ExploreGroupShooting       ExploreGroup = 1
	ExploreGroupExplorationTwo ExploreGroup = 2
)
