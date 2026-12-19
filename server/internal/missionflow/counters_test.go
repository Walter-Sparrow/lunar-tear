package missionflow

import (
	"testing"
	"time"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

const (
	hour       int64 = 3600 * 1000
	bigHuntNow int64 = 100*24*hour + 12*hour
)

func TestCountedSources(t *testing.T) {
	const goldItemId int32 = 7

	catalog := &Catalog{
		questStamina: map[int32]int32{1: 10, 2: 20},
		goldItemId:   goldItemId,
		shopStock:    map[int32]masterdata.ShopLimitedStock{1: {ResetType: model.AutoResetTypeDaily, ResetPeriod: 1}},
	}

	tests := []struct {
		name   string
		count  func(*updateView, *target) int32
		target *target
		now    int64
		before *store.UserState
		after  *store.UserState
		want   int32
	}{
		{
			name:   "quest clears sum the rise of every quest",
			count:  countQuestClears,
			before: &store.UserState{Quests: map[int32]store.UserQuestState{1: {ClearCount: 2}, 2: {ClearCount: 5}}},
			after:  &store.UserState{Quests: map[int32]store.UserQuestState{1: {ClearCount: 5}, 2: {ClearCount: 6}}},
			want:   4,
		},
		{
			name:   "quest clears are limited to the target",
			count:  countQuestClears,
			target: &target{Ids: []int32{2}},
			before: &store.UserState{Quests: map[int32]store.UserQuestState{1: {ClearCount: 2}, 2: {ClearCount: 5}}},
			after:  &store.UserState{Quests: map[int32]store.UserQuestState{1: {ClearCount: 5}, 2: {ClearCount: 6}}},
			want:   1,
		},
		{
			name:   "a quest first seen in this update counts from zero",
			count:  countQuestClears,
			before: &store.UserState{Quests: map[int32]store.UserQuestState{}},
			after:  &store.UserState{Quests: map[int32]store.UserQuestState{1: {ClearCount: 1}}},
			want:   1,
		},
		{
			name:   "a lowered clear count is not negative",
			count:  countQuestClears,
			before: &store.UserState{Quests: map[int32]store.UserQuestState{1: {ClearCount: 5}}},
			after:  &store.UserState{Quests: map[int32]store.UserQuestState{1: {ClearCount: 3}}},
			want:   0,
		},
		{
			name:   "stamina weighs each clear by the quest cost",
			count:  countQuestStamina,
			before: &store.UserState{Quests: map[int32]store.UserQuestState{1: {ClearCount: 2}, 2: {ClearCount: 5}}},
			after:  &store.UserState{Quests: map[int32]store.UserQuestState{1: {ClearCount: 5}, 2: {ClearCount: 6}}},
			want:   3*10 + 1*20,
		},
		{
			name:   "stamina ignores quests without a cost",
			count:  countQuestStamina,
			before: &store.UserState{Quests: map[int32]store.UserQuestState{}},
			after:  &store.UserState{Quests: map[int32]store.UserQuestState{9: {ClearCount: 4}}},
			want:   0,
		},
		{
			name:   "weapon limit breaks sum over the target weapons",
			count:  countWeaponLimitBreaks,
			target: &target{Ids: []int32{100}},
			before: &store.UserState{Weapons: map[string]store.WeaponState{"a": {WeaponId: 100, LimitBreakCount: 1}, "b": {WeaponId: 200, LimitBreakCount: 0}}},
			after:  &store.UserState{Weapons: map[string]store.WeaponState{"a": {WeaponId: 100, LimitBreakCount: 3}, "b": {WeaponId: 200, LimitBreakCount: 4}}},
			want:   2,
		},
		{
			name:   "a newly obtained weapon is not a limit break",
			count:  countWeaponLimitBreaks,
			before: &store.UserState{Weapons: map[string]store.WeaponState{}},
			after:  &store.UserState{Weapons: map[string]store.WeaponState{"a": {WeaponId: 100, LimitBreakCount: 3}}},
			want:   0,
		},
		{
			name:   "costume limit breaks sum without a target",
			count:  countCostumeLimitBreaks,
			before: &store.UserState{Costumes: map[string]store.CostumeState{"a": {CostumeId: 1, LimitBreakCount: 1}, "b": {CostumeId: 2}}},
			after:  &store.UserState{Costumes: map[string]store.CostumeState{"a": {CostumeId: 1, LimitBreakCount: 2}, "b": {CostumeId: 2, LimitBreakCount: 3}}},
			want:   4,
		},
		{
			name:   "weapon skill levels sum over the slots",
			count:  countWeaponSkillRises,
			target: &target{Ids: []int32{100}},
			before: &store.UserState{
				Weapons:      map[string]store.WeaponState{"a": {WeaponId: 100}},
				WeaponSkills: map[string][]store.WeaponSkillState{"a": {{SlotNumber: 1, Level: 1}, {SlotNumber: 2, Level: 4}}},
			},
			after: &store.UserState{
				Weapons:      map[string]store.WeaponState{"a": {WeaponId: 100}},
				WeaponSkills: map[string][]store.WeaponSkillState{"a": {{SlotNumber: 1, Level: 3}, {SlotNumber: 2, Level: 5}, {SlotNumber: 3, Level: 9}}},
			},
			want: 3,
		},
		{
			name:   "weapon skills of other weapons are not counted",
			count:  countWeaponSkillRises,
			target: &target{Ids: []int32{100}},
			before: &store.UserState{
				Weapons:      map[string]store.WeaponState{"a": {WeaponId: 200}},
				WeaponSkills: map[string][]store.WeaponSkillState{"a": {{SlotNumber: 1, Level: 1}}},
			},
			after: &store.UserState{
				Weapons:      map[string]store.WeaponState{"a": {WeaponId: 200}},
				WeaponSkills: map[string][]store.WeaponSkillState{"a": {{SlotNumber: 1, Level: 3}}},
			},
			want: 0,
		},
		{
			name:   "costume active skill levels rise per costume",
			count:  countCostumeActiveSkillRises,
			target: &target{Ids: []int32{1}},
			before: &store.UserState{
				Costumes:            map[string]store.CostumeState{"a": {CostumeId: 1}, "b": {CostumeId: 2}},
				CostumeActiveSkills: map[string]store.CostumeActiveSkillState{"a": {Level: 2}, "b": {Level: 2}},
			},
			after: &store.UserState{
				Costumes:            map[string]store.CostumeState{"a": {CostumeId: 1}, "b": {CostumeId: 2}},
				CostumeActiveSkills: map[string]store.CostumeActiveSkillState{"a": {Level: 5}, "b": {Level: 9}},
			},
			want: 3,
		},
		{
			name:   "costume awakens rise per target costume",
			count:  countCostumeAwakens,
			target: &target{Ids: []int32{1}},
			before: &store.UserState{Costumes: map[string]store.CostumeState{"a": {CostumeId: 1}, "b": {CostumeId: 2}}},
			after:  &store.UserState{Costumes: map[string]store.CostumeState{"a": {CostumeId: 1, AwakenCount: 1}, "b": {CostumeId: 2, AwakenCount: 1}}},
			want:   1,
		},
		{
			name:   "weapon awakens count uuids new to the awaken table",
			count:  countWeaponAwakens,
			before: &store.UserState{WeaponAwakens: map[string]store.WeaponAwakenState{"a": {}}},
			after:  &store.UserState{WeaponAwakens: map[string]store.WeaponAwakenState{"a": {}, "b": {}, "c": {}}},
			want:   2,
		},
		{
			name:   "an evolution is the same uuid under a new weapon id",
			count:  countWeaponEvolutions,
			before: &store.UserState{Weapons: map[string]store.WeaponState{"a": {WeaponId: 100}, "b": {WeaponId: 300}}},
			after:  &store.UserState{Weapons: map[string]store.WeaponState{"a": {WeaponId: 101}, "b": {WeaponId: 300}, "c": {WeaponId: 500}}},
			want:   1,
		},
		{
			name:   "an evolution counts when either id is in the target",
			count:  countWeaponEvolutions,
			target: &target{Ids: []int32{101}},
			before: &store.UserState{Weapons: map[string]store.WeaponState{"a": {WeaponId: 100}, "b": {WeaponId: 200}}},
			after:  &store.UserState{Weapons: map[string]store.WeaponState{"a": {WeaponId: 101}, "b": {WeaponId: 201}}},
			want:   1,
		},
		{
			name:   "an arena match is concluded when the update datetime rises",
			count:  countPvpMatches,
			before: &store.UserState{PvpStatus: store.PvpStatusState{WinStreakCountUpdateDatetime: 10}},
			after:  &store.UserState{PvpStatus: store.PvpStatusState{WinStreakCountUpdateDatetime: 20}},
			want:   1,
		},
		{
			name:   "an unchanged update datetime is no arena match",
			count:  countPvpMatches,
			before: &store.UserState{PvpStatus: store.PvpStatusState{WinStreakCountUpdateDatetime: 10}},
			after:  &store.UserState{PvpStatus: store.PvpStatusState{WinStreakCountUpdateDatetime: 10}},
			want:   0,
		},
		{
			name:   "a concluded match with a positive streak is a win",
			count:  countPvpWins,
			before: &store.UserState{PvpStatus: store.PvpStatusState{WinStreakCount: 4, WinStreakCountUpdateDatetime: 10}},
			after:  &store.UserState{PvpStatus: store.PvpStatusState{WinStreakCount: 5, WinStreakCountUpdateDatetime: 20}},
			want:   1,
		},
		{
			name:   "a win at the streak cap is still a win",
			count:  countPvpWins,
			before: &store.UserState{PvpStatus: store.PvpStatusState{WinStreakCount: 999, WinStreakCountUpdateDatetime: 10}},
			after:  &store.UserState{PvpStatus: store.PvpStatusState{WinStreakCount: 999, WinStreakCountUpdateDatetime: 20}},
			want:   1,
		},
		{
			name:   "a concluded match with a zero streak is a loss",
			count:  countPvpWins,
			before: &store.UserState{PvpStatus: store.PvpStatusState{WinStreakCount: 4, WinStreakCountUpdateDatetime: 10}},
			after:  &store.UserState{PvpStatus: store.PvpStatusState{WinStreakCount: 0, WinStreakCountUpdateDatetime: 20}},
			want:   0,
		},
		{
			name:   "a standing streak without a conclusion is not a win",
			count:  countPvpWins,
			before: &store.UserState{PvpStatus: store.PvpStatusState{WinStreakCount: 4, WinStreakCountUpdateDatetime: 10}},
			after:  &store.UserState{PvpStatus: store.PvpStatusState{WinStreakCount: 4, WinStreakCountUpdateDatetime: 10}},
			want:   0,
		},
		{
			name:   "explore games sum both play histories",
			count:  countExploreGames,
			before: &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{model.PlayHistoryTypeShootingGames: 2, model.PlayHistoryTypeExplorationTwoGames: 1, model.PlayHistoryTypePartyEliminated: 5}},
			after:  &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{model.PlayHistoryTypeShootingGames: 3, model.PlayHistoryTypeExplorationTwoGames: 2, model.PlayHistoryTypePartyEliminated: 9}},
			want:   2,
		},
		{
			name:   "login days count the rise of the total login count",
			count:  countLoginRises,
			before: &store.UserState{Login: store.UserLoginState{TotalLoginCount: 4}},
			after:  &store.UserState{Login: store.UserLoginState{TotalLoginCount: 5}},
			want:   1,
		},
		{
			name:   "an unchanged login count adds no login day",
			count:  countLoginRises,
			before: &store.UserState{Login: store.UserLoginState{TotalLoginCount: 4}},
			after:  &store.UserState{Login: store.UserLoginState{TotalLoginCount: 4}},
			want:   0,
		},
		{
			name:   "cheers count the rise of their history",
			count:  countCheersSent,
			before: &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{model.PlayHistoryTypeCheersSent: 2}},
			after:  &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{model.PlayHistoryTypeCheersSent: 5}},
			want:   3,
		},
		{
			name:   "no cheer sent counts nothing",
			count:  countCheersSent,
			before: &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{}},
			after:  &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{}},
			want:   0,
		},
		{
			name:   "party eliminations count the rise of their history",
			count:  countPartyEliminations,
			before: &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{model.PlayHistoryTypePartyEliminated: 5}},
			after:  &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{model.PlayHistoryTypePartyEliminated: 7}},
			want:   2,
		},
		{
			name:   "walked distance counts metres from a first entry",
			count:  countWalkedDistance,
			before: &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{}},
			after:  &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{model.PlayHistoryTypeDistanceWalked: 340}},
			want:   340,
		},
		{
			name:   "a lowered history is not negative",
			count:  countWalkedDistance,
			before: &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{model.PlayHistoryTypeDistanceWalked: 340}},
			after:  &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{model.PlayHistoryTypeDistanceWalked: 100}},
			want:   0,
		},
		{
			name:   "a big hunt play on the same day adds one to the daily count",
			count:  countBigHuntPlays,
			before: &store.UserState{BigHuntStatuses: map[int32]store.BigHuntStatus{1: {DailyChallengeCount: 2, LatestChallengeDatetime: bigHuntNow - hour}}},
			after:  &store.UserState{BigHuntStatuses: map[int32]store.BigHuntStatus{1: {DailyChallengeCount: 3, LatestChallengeDatetime: bigHuntNow}}},
			want:   1,
		},
		{
			name:   "a big hunt play after the daily reset counts from zero",
			count:  countBigHuntPlays,
			before: &store.UserState{BigHuntStatuses: map[int32]store.BigHuntStatus{1: {DailyChallengeCount: 5, LatestChallengeDatetime: bigHuntNow - 24*hour}}},
			after:  &store.UserState{BigHuntStatuses: map[int32]store.BigHuntStatus{1: {DailyChallengeCount: 1, LatestChallengeDatetime: bigHuntNow}}},
			want:   1,
		},
		{
			name:   "a skipped batch counts every skipped play",
			count:  countBigHuntPlays,
			before: &store.UserState{BigHuntStatuses: map[int32]store.BigHuntStatus{1: {DailyChallengeCount: 1, LatestChallengeDatetime: bigHuntNow - hour}}},
			after:  &store.UserState{BigHuntStatuses: map[int32]store.BigHuntStatus{1: {DailyChallengeCount: 4, LatestChallengeDatetime: bigHuntNow}}},
			want:   3,
		},
		{
			name:   "a first big hunt play creates the status",
			count:  countBigHuntPlays,
			before: &store.UserState{BigHuntStatuses: map[int32]store.BigHuntStatus{}},
			after:  &store.UserState{BigHuntStatuses: map[int32]store.BigHuntStatus{1: {DailyChallengeCount: 1, LatestChallengeDatetime: bigHuntNow}}},
			want:   1,
		},
		{
			name:   "an untouched big hunt status is not a play",
			count:  countBigHuntPlays,
			before: &store.UserState{BigHuntStatuses: map[int32]store.BigHuntStatus{1: {DailyChallengeCount: 1, LatestChallengeDatetime: bigHuntNow}}},
			after:  &store.UserState{BigHuntStatuses: map[int32]store.BigHuntStatus{1: {DailyChallengeCount: 1, LatestChallengeDatetime: bigHuntNow}}},
			want:   0,
		},
		{
			name:   "a weapon enhance with many materials is one request",
			count:  countEnhanceRequests(model.PlayHistoryTypeWeaponsEnhanced),
			before: &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{model.PlayHistoryTypeWeaponsEnhanced: 4}},
			after:  &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{model.PlayHistoryTypeWeaponsEnhanced: 9}},
			want:   1,
		},
		{
			name:   "an untouched enhance history is no request",
			count:  countEnhanceRequests(model.PlayHistoryTypeCharactersEnhanced),
			before: &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{model.PlayHistoryTypeCharactersEnhanced: 4}},
			after:  &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{model.PlayHistoryTypeCharactersEnhanced: 4}},
			want:   0,
		},
		{
			name:   "a companion enhance counts its rise",
			count:  countCompanionEnhances,
			before: &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{}},
			after:  &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{model.PlayHistoryTypeCompanionsEnhanced: 1}},
			want:   1,
		},
		{
			name:   "a part touched while gold is spent is an attempt",
			count:  countPartsEnhances,
			before: &store.UserState{ConsumableItems: map[int32]int32{goldItemId: 500}, Parts: map[string]store.PartsState{"a": {LatestVersion: 1}, "b": {LatestVersion: 1}}},
			after:  &store.UserState{ConsumableItems: map[int32]int32{goldItemId: 300}, Parts: map[string]store.PartsState{"a": {Level: 2, LatestVersion: 9}, "b": {LatestVersion: 1}}},
			want:   1,
		},
		{
			name:   "a failed attempt leaves the level and still counts",
			count:  countPartsEnhances,
			before: &store.UserState{ConsumableItems: map[int32]int32{goldItemId: 500}, Parts: map[string]store.PartsState{"a": {Level: 3, LatestVersion: 1}}},
			after:  &store.UserState{ConsumableItems: map[int32]int32{goldItemId: 300}, Parts: map[string]store.PartsState{"a": {Level: 3, LatestVersion: 9}}},
			want:   1,
		},
		{
			name:   "protecting a part without spending gold is no attempt",
			count:  countPartsEnhances,
			before: &store.UserState{ConsumableItems: map[int32]int32{goldItemId: 500}, Parts: map[string]store.PartsState{"a": {LatestVersion: 1}}},
			after:  &store.UserState{ConsumableItems: map[int32]int32{goldItemId: 500}, Parts: map[string]store.PartsState{"a": {IsProtected: true, LatestVersion: 9}}},
			want:   0,
		},
		{
			name:   "a part granted while gold is spent is no attempt",
			count:  countPartsEnhances,
			before: &store.UserState{ConsumableItems: map[int32]int32{goldItemId: 500}, Parts: map[string]store.PartsState{}},
			after:  &store.UserState{ConsumableItems: map[int32]int32{goldItemId: 300}, Parts: map[string]store.PartsState{"a": {LatestVersion: 9}}},
			want:   0,
		},
		{
			name:   "shop purchases sum the bought count rise",
			count:  countShopPurchases,
			before: &store.UserState{ShopItems: map[int32]store.UserShopItemState{1: {BoughtCount: 2}, 2: {BoughtCount: 1}}},
			after:  &store.UserState{ShopItems: map[int32]store.UserShopItemState{1: {BoughtCount: 5}, 2: {BoughtCount: 1}, 3: {BoughtCount: 4}}},
			want:   7,
		},
		{
			name:   "shop purchases are limited to the target items",
			count:  countShopPurchases,
			target: &target{Ids: []int32{3}},
			before: &store.UserState{ShopItems: map[int32]store.UserShopItemState{1: {BoughtCount: 2}}},
			after:  &store.UserState{ShopItems: map[int32]store.UserShopItemState{1: {BoughtCount: 5}, 3: {BoughtCount: 4}}},
			want:   4,
		},
		{
			name:   "a gem refresh reset counts nothing",
			count:  countShopPurchases,
			now:    bigHuntNow,
			before: &store.UserState{ShopItems: map[int32]store.UserShopItemState{2: {BoughtCount: 5, LatestBoughtCountChangedDatetime: bigHuntNow - hour}}},
			after:  &store.UserState{ShopItems: map[int32]store.UserShopItemState{2: {BoughtCount: 0, LatestBoughtCountChangedDatetime: bigHuntNow}}},
			want:   0,
		},
		{
			name:   "an expired stock counts a purchase smaller than the old count in full",
			count:  countShopPurchases,
			now:    bigHuntNow,
			before: &store.UserState{ShopItems: map[int32]store.UserShopItemState{1: {BoughtCount: 5, LatestBoughtCountChangedDatetime: bigHuntNow - 24*hour}}},
			after:  &store.UserState{ShopItems: map[int32]store.UserShopItemState{1: {BoughtCount: 1, LatestBoughtCountChangedDatetime: bigHuntNow}}},
			want:   1,
		},
		{
			name:   "an expired stock counts a purchase larger than the old count in full",
			count:  countShopPurchases,
			now:    bigHuntNow,
			before: &store.UserState{ShopItems: map[int32]store.UserShopItemState{1: {BoughtCount: 2, LatestBoughtCountChangedDatetime: bigHuntNow - 24*hour}}},
			after:  &store.UserState{ShopItems: map[int32]store.UserShopItemState{1: {BoughtCount: 5, LatestBoughtCountChangedDatetime: bigHuntNow}}},
			want:   5,
		},
		{
			name:   "a stock inside its window keeps the old count",
			count:  countShopPurchases,
			now:    bigHuntNow,
			before: &store.UserState{ShopItems: map[int32]store.UserShopItemState{1: {BoughtCount: 2, LatestBoughtCountChangedDatetime: bigHuntNow - hour}}},
			after:  &store.UserState{ShopItems: map[int32]store.UserShopItemState{1: {BoughtCount: 5, LatestBoughtCountChangedDatetime: bigHuntNow}}},
			want:   3,
		},
		{
			name:   "an expired stock with no purchase counts nothing",
			count:  countShopPurchases,
			now:    bigHuntNow,
			before: &store.UserState{ShopItems: map[int32]store.UserShopItemState{1: {BoughtCount: 5, LatestBoughtCountChangedDatetime: bigHuntNow - 24*hour}}},
			after:  &store.UserState{ShopItems: map[int32]store.UserShopItemState{1: {BoughtCount: 0, LatestBoughtCountChangedDatetime: bigHuntNow}}},
			want:   0,
		},
		{
			name:   "an expired stock left untouched counts nothing",
			count:  countShopPurchases,
			now:    bigHuntNow,
			before: &store.UserState{ShopItems: map[int32]store.UserShopItemState{1: {BoughtCount: 5, LatestBoughtCountChangedDatetime: bigHuntNow - 24*hour}}},
			after:  &store.UserState{ShopItems: map[int32]store.UserShopItemState{1: {BoughtCount: 5, LatestBoughtCountChangedDatetime: bigHuntNow - 24*hour}}},
			want:   0,
		},
		{
			name:   "gacha draws sum the pulls of every banner",
			count:  countGachaDraws,
			before: &store.UserState{Gacha: store.GachaState{BannerStates: map[int32]store.GachaBannerState{1: {DrawCount: 10}}}},
			after:  &store.UserState{Gacha: store.GachaState{BannerStates: map[int32]store.GachaBannerState{1: {DrawCount: 20}, 2: {DrawCount: 1}}}},
			want:   11,
		},
		{
			name:   "gacha draws are limited to the target banners",
			count:  countGachaDraws,
			target: &target{Ids: []int32{2}},
			before: &store.UserState{Gacha: store.GachaState{BannerStates: map[int32]store.GachaBannerState{1: {DrawCount: 10}}}},
			after:  &store.UserState{Gacha: store.GachaState{BannerStates: map[int32]store.GachaBannerState{1: {DrawCount: 20}, 2: {DrawCount: 1}}}},
			want:   1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.count(newUpdateView(tt.before, tt.after, catalog, tt.now), tt.target); got != tt.want {
				t.Fatalf("count = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestApplyModeNext(t *testing.T) {
	tests := []struct {
		name    string
		mode    applyMode
		current int32
		value   int32
		want    int32
	}{
		{"set replaces the progress", applySet, 4, 9, 9},
		{"add grows the progress", applyAdd, 4, 9, 13},
		{"add does not overflow", applyAdd, 1<<31 - 2, 10, 1<<31 - 1},
		{"streak adds a win", applyStreak, 4, 1, 5},
		{"streak resets on a loss", applyStreak, 4, 0, 0},
		{"streak does not overflow", applyStreak, 1<<31 - 1, 1, 1<<31 - 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.mode.next(tt.current, tt.value); got != tt.want {
				t.Fatalf("next = %d, want %d", got, tt.want)
			}
		})
	}
}

func clearMission(required int32) *Catalog {
	return &Catalog{missions: []servedMission{{
		id:            1,
		conditionType: model.MissionClearConditionTypeQuestClearByCount,
		required:      required,
		endMillis:     1 << 60,
		source:        conditionSources[model.MissionClearConditionTypeQuestClearByCount],
	}}}
}

func questsState(row *store.UserMissionState, clears int32) *store.UserState {
	user := &store.UserState{
		Quests:   map[int32]store.UserQuestState{1: {ClearCount: clears}},
		Missions: map[int32]store.UserMissionState{},
	}
	if row != nil {
		user.Missions[1] = *row
	}

	return user
}

func TestEvaluateAddsCountedDeltas(t *testing.T) {
	now := time.UnixMilli(1000)
	inProgress := int32(model.MissionProgressStatusTypeInProgress)
	clear := int32(model.MissionProgressStatusTypeClear)

	tests := []struct {
		name         string
		required     int32
		row          *store.UserMissionState
		beforeClears int32
		afterClears  int32
		want         store.UserMissionState
	}{
		{
			name:         "a delta in the row creation update counts",
			required:     10,
			beforeClears: 3,
			afterClears:  5,
			want:         store.UserMissionState{MissionId: 1, StartDatetime: 1000, MissionProgressStatusType: inProgress, ProgressValue: 2, LatestVersion: 1000},
		},
		{
			name:         "a delta adds to existing progress",
			required:     10,
			row:          &store.UserMissionState{MissionId: 1, MissionProgressStatusType: inProgress, ProgressValue: 4, LatestVersion: 5},
			beforeClears: 3,
			afterClears:  5,
			want:         store.UserMissionState{MissionId: 1, MissionProgressStatusType: inProgress, ProgressValue: 6, LatestVersion: 1000},
		},
		{
			name:         "reaching the required value clears and caps",
			required:     5,
			row:          &store.UserMissionState{MissionId: 1, MissionProgressStatusType: inProgress, ProgressValue: 4, LatestVersion: 5},
			beforeClears: 3,
			afterClears:  9,
			want:         store.UserMissionState{MissionId: 1, MissionProgressStatusType: clear, ProgressValue: 5, ClearDatetime: 1000, LatestVersion: 1000},
		},
		{
			name:         "no delta leaves the row untouched",
			required:     10,
			row:          &store.UserMissionState{MissionId: 1, MissionProgressStatusType: inProgress, ProgressValue: 4, LatestVersion: 5},
			beforeClears: 3,
			afterClears:  3,
			want:         store.UserMissionState{MissionId: 1, MissionProgressStatusType: inProgress, ProgressValue: 4, LatestVersion: 5},
		},
		{
			name:         "a lowered counter never lowers progress",
			required:     10,
			row:          &store.UserMissionState{MissionId: 1, MissionProgressStatusType: inProgress, ProgressValue: 4, LatestVersion: 5},
			beforeClears: 6,
			afterClears:  2,
			want:         store.UserMissionState{MissionId: 1, MissionProgressStatusType: inProgress, ProgressValue: 4, LatestVersion: 5},
		},
		{
			name:         "a cleared row is untouched",
			required:     5,
			row:          &store.UserMissionState{MissionId: 1, MissionProgressStatusType: clear, ProgressValue: 5, ClearDatetime: 7, LatestVersion: 7},
			beforeClears: 3,
			afterClears:  9,
			want:         store.UserMissionState{MissionId: 1, MissionProgressStatusType: clear, ProgressValue: 5, ClearDatetime: 7, LatestVersion: 7},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := questsState(tt.row, tt.beforeClears)
			after := questsState(tt.row, tt.afterClears)

			clearMission(tt.required).Evaluate(before, after, now)

			if got := after.Missions[1]; got != tt.want {
				t.Fatalf("row = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestResolveTargetChecksDomain(t *testing.T) {
	resolved := &targets{OptionGroups: map[string]target{
		"1:5": {Domain: model.MissionTargetDomainQuest, Ids: []int32{9}},
		"1:6": {Domain: model.MissionTargetDomainLoadoutCostume, Ids: []int32{9}},
		"1:8": {Domain: model.MissionTargetDomainLoadoutCharacter, Ids: []int32{9}},
		"1:9": {Domain: model.MissionTargetDomainWeapon, Ids: []int32{9}},
	}}
	source := conditionSources[model.MissionClearConditionTypeQuestClearByCount]

	tests := []struct {
		name        string
		optionGroup int32
		wantOk      bool
	}{
		{"no option group takes every quest", 0, true},
		{"quest domain is served", 5, true},
		{"loadout costume domain is served", 6, true},
		{"loadout character domain is served", 8, true},
		{"foreign domain is not served", 9, false},
		{"unknown group is not served", 7, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			row := masterdata.EntityMMission{MissionClearConditionOptionGroupId: tt.optionGroup}

			_, ok := resolveTarget(row, model.MissionClearConditionTypeQuestClearByCount, source, resolved)
			if ok != tt.wantOk {
				t.Fatalf("resolveTarget ok = %v, want %v", ok, tt.wantOk)
			}
		})
	}
}

func streakMission(required int32) *Catalog {
	return &Catalog{missions: []servedMission{{
		id:            1,
		conditionType: model.MissionClearConditionTypePvpFinishByWinStreakCount,
		required:      required,
		endMillis:     1 << 60,
		source:        conditionSources[model.MissionClearConditionTypePvpFinishByWinStreakCount],
	}}}
}

func pvpState(row *store.UserMissionState, streak int32, updatedAt int64) *store.UserState {
	user := &store.UserState{
		PvpStatus: store.PvpStatusState{WinStreakCount: streak, WinStreakCountUpdateDatetime: updatedAt},
		Missions:  map[int32]store.UserMissionState{},
	}
	if row != nil {
		user.Missions[1] = *row
	}

	return user
}

func TestEvaluateStreakMode(t *testing.T) {
	now := time.UnixMilli(1000)
	inProgress := int32(model.MissionProgressStatusTypeInProgress)
	clear := int32(model.MissionProgressStatusTypeClear)

	tests := []struct {
		name         string
		required     int32
		row          *store.UserMissionState
		afterStreak  int32
		afterUpdated int64
		want         store.UserMissionState
	}{
		{
			name:         "a win in the row creation update counts",
			required:     3,
			afterStreak:  7,
			afterUpdated: 20,
			want:         store.UserMissionState{MissionId: 1, StartDatetime: 1000, MissionProgressStatusType: inProgress, ProgressValue: 1, LatestVersion: 1000},
		},
		{
			name:         "a win adds one to the run",
			required:     5,
			row:          &store.UserMissionState{MissionId: 1, MissionProgressStatusType: inProgress, ProgressValue: 2, LatestVersion: 5},
			afterStreak:  9,
			afterUpdated: 20,
			want:         store.UserMissionState{MissionId: 1, MissionProgressStatusType: inProgress, ProgressValue: 3, LatestVersion: 1000},
		},
		{
			name:         "a loss sets the run back to zero",
			required:     5,
			row:          &store.UserMissionState{MissionId: 1, MissionProgressStatusType: inProgress, ProgressValue: 4, LatestVersion: 5},
			afterStreak:  0,
			afterUpdated: 20,
			want:         store.UserMissionState{MissionId: 1, MissionProgressStatusType: inProgress, LatestVersion: 1000},
		},
		{
			name:         "a loss in the row creation update leaves zero",
			required:     5,
			afterStreak:  0,
			afterUpdated: 20,
			want:         store.UserMissionState{MissionId: 1, StartDatetime: 1000, MissionProgressStatusType: inProgress, LatestVersion: 1000},
		},
		{
			name:         "the winning match that reaches the goal clears",
			required:     3,
			row:          &store.UserMissionState{MissionId: 1, MissionProgressStatusType: inProgress, ProgressValue: 2, LatestVersion: 5},
			afterStreak:  3,
			afterUpdated: 20,
			want:         store.UserMissionState{MissionId: 1, MissionProgressStatusType: clear, ProgressValue: 3, ClearDatetime: 1000, LatestVersion: 1000},
		},
		{
			name:         "a completed mission stays completed after a loss",
			required:     3,
			row:          &store.UserMissionState{MissionId: 1, MissionProgressStatusType: clear, ProgressValue: 3, ClearDatetime: 7, LatestVersion: 7},
			afterStreak:  0,
			afterUpdated: 20,
			want:         store.UserMissionState{MissionId: 1, MissionProgressStatusType: clear, ProgressValue: 3, ClearDatetime: 7, LatestVersion: 7},
		},
		{
			name:         "no concluded match leaves the run untouched",
			required:     5,
			row:          &store.UserMissionState{MissionId: 1, MissionProgressStatusType: inProgress, ProgressValue: 4, LatestVersion: 5},
			afterStreak:  0,
			afterUpdated: 10,
			want:         store.UserMissionState{MissionId: 1, MissionProgressStatusType: inProgress, ProgressValue: 4, LatestVersion: 5},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := pvpState(tt.row, 0, 10)
			after := pvpState(tt.row, tt.afterStreak, tt.afterUpdated)

			streakMission(tt.required).Evaluate(before, after, now)

			if got := after.Missions[1]; got != tt.want {
				t.Fatalf("row = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestReadFavoriteCostumeSet(t *testing.T) {
	tests := []struct {
		name      string
		costumeId int32
		want      int32
	}{
		{"no favourite reads zero", 0, 0},
		{"a favourite reads one", 5, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := &store.UserState{Profile: store.UserProfileState{FavoriteCostumeId: tt.costumeId}}

			if got := readFavoriteCostumeSet(newUpdateView(user, user, &Catalog{}, 0), nil); got != tt.want {
				t.Fatalf("read = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestResolveGachaIds(t *testing.T) {
	resolved := &targets{OptionGroups: map[string]target{
		"1:1": {Domain: model.MissionTargetDomainGacha, LabelType: model.GachaLabelChapter},
		"1:2": {Domain: model.MissionTargetDomainGacha, AutoResetType: model.AutoResetTypeDaily},
		"1:3": {Domain: model.MissionTargetDomainQuest, Ids: []int32{9}},
		"1:4": {Domain: model.MissionTargetDomainGacha, LabelType: model.GachaLabelRecycle},
	}}
	entries := []store.GachaCatalogEntry{
		{GachaId: 10, GachaLabelType: model.GachaLabelChapter},
		{GachaId: 11, GachaLabelType: model.GachaLabelPremium, GachaAutoResetType: int32(model.AutoResetTypeDaily)},
		{GachaId: 12, GachaLabelType: model.GachaLabelPremium},
	}

	resolved.resolveGachaIds(entries)

	if got := resolved.OptionGroups["1:1"].Ids; len(got) != 1 || got[0] != 10 {
		t.Fatalf("label group ids = %v, want [10]", got)
	}
	if got := resolved.OptionGroups["1:2"].Ids; len(got) != 1 || got[0] != 11 {
		t.Fatalf("reset group ids = %v, want [11]", got)
	}
	if got := resolved.OptionGroups["1:3"].Ids; len(got) != 1 || got[0] != 9 {
		t.Fatalf("other domain ids = %v, want [9]", got)
	}
	if _, kept := resolved.OptionGroups["1:4"]; kept {
		t.Fatal("a group without gacha ids must not stay resolvable")
	}
}

func TestResolveShopItemIds(t *testing.T) {
	resolved := &targets{OptionGroups: map[string]target{
		"1:1": {Domain: model.MissionTargetDomainShop, Ids: []int32{5, 6}},
		"1:2": {Domain: model.MissionTargetDomainShop, Ids: []int32{8}},
	}}

	resolved.resolveShopItemIds(map[int32][]int32{5: {100, 101}, 6: {200}, 7: {300}})

	got := resolved.OptionGroups["1:1"].Ids
	if len(got) != 3 || got[0] != 100 || got[1] != 101 || got[2] != 200 {
		t.Fatalf("shop item ids = %v, want [100 101 200]", got)
	}
	if _, kept := resolved.OptionGroups["1:2"]; kept {
		t.Fatal("a shop without items must not stay resolvable")
	}
}

func loadoutUser(clears map[int32]int32, decks map[int32][3]string) *store.UserState {
	user := &store.UserState{
		Quests:         map[int32]store.UserQuestState{},
		Decks:          map[store.DeckKey]store.DeckState{},
		DeckCharacters: map[string]store.DeckCharacterState{},
		Costumes: map[string]store.CostumeState{
			"uuid-a1": {CostumeId: 11},
			"uuid-a2": {CostumeId: 12},
			"uuid-b1": {CostumeId: 21},
			"uuid-c1": {CostumeId: 31},
		},
	}

	for questId, clearCount := range clears {
		user.Quests[questId] = store.UserQuestState{ClearCount: clearCount, UserDeckNumber: questId}
	}

	for number, costumeUuids := range decks {
		var slots [3]string
		for i, costumeUuid := range costumeUuids {
			if costumeUuid == "" {
				continue
			}

			slots[i] = costumeUuid + "-slot"
			user.DeckCharacters[slots[i]] = store.DeckCharacterState{UserCostumeUuid: costumeUuid}
		}

		user.Decks[store.DeckKey{DeckType: model.DeckTypeQuest, UserDeckNumber: number}] = store.DeckState{
			DeckType:                model.DeckTypeQuest,
			UserDeckNumber:          number,
			UserDeckCharacterUuid01: slots[0],
			UserDeckCharacterUuid02: slots[1],
			UserDeckCharacterUuid03: slots[2],
		}
	}

	return user
}

func TestCountLoadoutClears(t *testing.T) {
	catalog := &Catalog{costumeChars: map[int32]int32{11: 1, 12: 1, 21: 2, 31: 3}}

	costumeTarget := &target{Domain: model.MissionTargetDomainLoadoutCostume, Ids: []int32{11}}
	characterTarget := &target{Domain: model.MissionTargetDomainLoadoutCharacter, Ids: []int32{1}}

	tests := []struct {
		name   string
		target *target
		before *store.UserState
		after  *store.UserState
		want   int32
	}{
		{
			name:   "costume in the first slot counts",
			target: costumeTarget,
			before: loadoutUser(map[int32]int32{1: 0}, map[int32][3]string{1: {"uuid-a1", "uuid-b1", "uuid-c1"}}),
			after:  loadoutUser(map[int32]int32{1: 2}, map[int32][3]string{1: {"uuid-a1", "uuid-b1", "uuid-c1"}}),
			want:   2,
		},
		{
			name:   "costume in the second slot counts",
			target: costumeTarget,
			before: loadoutUser(map[int32]int32{1: 0}, map[int32][3]string{1: {"uuid-b1", "uuid-a1", ""}}),
			after:  loadoutUser(map[int32]int32{1: 1}, map[int32][3]string{1: {"uuid-b1", "uuid-a1", ""}}),
			want:   1,
		},
		{
			name:   "costume in the third slot counts",
			target: costumeTarget,
			before: loadoutUser(map[int32]int32{1: 0}, map[int32][3]string{1: {"uuid-b1", "uuid-c1", "uuid-a1"}}),
			after:  loadoutUser(map[int32]int32{1: 3}, map[int32][3]string{1: {"uuid-b1", "uuid-c1", "uuid-a1"}}),
			want:   3,
		},
		{
			name:   "another costume of the character does not count for a costume target",
			target: costumeTarget,
			before: loadoutUser(map[int32]int32{1: 0}, map[int32][3]string{1: {"uuid-a2", "uuid-b1", ""}}),
			after:  loadoutUser(map[int32]int32{1: 1}, map[int32][3]string{1: {"uuid-a2", "uuid-b1", ""}}),
			want:   0,
		},
		{
			name:   "another costume of the character counts for a character target",
			target: characterTarget,
			before: loadoutUser(map[int32]int32{1: 0}, map[int32][3]string{1: {"uuid-b1", "uuid-a2", ""}}),
			after:  loadoutUser(map[int32]int32{1: 1}, map[int32][3]string{1: {"uuid-b1", "uuid-a2", ""}}),
			want:   1,
		},
		{
			name:   "a deck without the costume counts nothing",
			target: costumeTarget,
			before: loadoutUser(map[int32]int32{1: 0}, map[int32][3]string{1: {"uuid-b1", "uuid-c1", ""}}),
			after:  loadoutUser(map[int32]int32{1: 4}, map[int32][3]string{1: {"uuid-b1", "uuid-c1", ""}}),
			want:   0,
		},
		{
			name:   "a deck without the character counts nothing",
			target: characterTarget,
			before: loadoutUser(map[int32]int32{1: 0}, map[int32][3]string{1: {"uuid-b1", "uuid-c1", ""}}),
			after:  loadoutUser(map[int32]int32{1: 4}, map[int32][3]string{1: {"uuid-b1", "uuid-c1", ""}}),
			want:   0,
		},
		{
			name:   "quests cleared with different decks count by their own deck",
			target: costumeTarget,
			before: loadoutUser(map[int32]int32{1: 0, 2: 0}, map[int32][3]string{1: {"uuid-a1", "", ""}, 2: {"uuid-b1", "", ""}}),
			after:  loadoutUser(map[int32]int32{1: 2, 2: 5}, map[int32][3]string{1: {"uuid-a1", "", ""}, 2: {"uuid-b1", "", ""}}),
			want:   2,
		},
		{
			name:   "an unknown deck number counts nothing",
			target: costumeTarget,
			before: loadoutUser(map[int32]int32{9: 0}, map[int32][3]string{1: {"uuid-a1", "", ""}}),
			after:  loadoutUser(map[int32]int32{9: 3}, map[int32][3]string{1: {"uuid-a1", "", ""}}),
			want:   0,
		},
		{
			name:   "quests that were not cleared in this update count nothing",
			target: costumeTarget,
			before: loadoutUser(map[int32]int32{1: 3}, map[int32][3]string{1: {"uuid-a1", "", ""}}),
			after:  loadoutUser(map[int32]int32{1: 3}, map[int32][3]string{1: {"uuid-a1", "", ""}}),
			want:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			view := newUpdateView(tt.before, tt.after, catalog, 0)
			if got := countQuestClears(view, tt.target); got != tt.want {
				t.Fatalf("count = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestQuestClearSourceAcceptedDomains(t *testing.T) {
	source := conditionSources[model.MissionClearConditionTypeQuestClearByCount]

	tests := []struct {
		domain model.MissionTargetDomain
		want   bool
	}{
		{model.MissionTargetDomainQuest, true},
		{model.MissionTargetDomainLoadoutCostume, true},
		{model.MissionTargetDomainLoadoutCharacter, true},
		{model.MissionTargetDomainWeapon, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.domain), func(t *testing.T) {
			if got := source.accepts(tt.domain); got != tt.want {
				t.Fatalf("accepts = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestQuestClearsKeepQuestDomainAndUntargeted(t *testing.T) {
	before := loadoutUser(map[int32]int32{1: 0, 2: 0}, map[int32][3]string{})
	after := loadoutUser(map[int32]int32{1: 2, 2: 3}, map[int32][3]string{})
	view := newUpdateView(before, after, &Catalog{}, 0)

	if got := countQuestClears(view, nil); got != 5 {
		t.Fatalf("untargeted = %d, want 5", got)
	}

	if got := countQuestClears(view, &target{Domain: model.MissionTargetDomainQuest, Ids: []int32{2}}); got != 3 {
		t.Fatalf("quest domain = %d, want 3", got)
	}
}

func TestCountQuestClearsWithAllCharacters(t *testing.T) {
	catalog := &Catalog{costumeChars: map[int32]int32{11: 1, 12: 1, 21: 2, 31: 3}}
	both := &target{
		Domain: model.MissionTargetDomainQuest,
		Ids:    []int32{1},
		Rule:   model.MissionTargetRuleQuestWithAllCharacters,
		All:    &target{Domain: model.MissionTargetDomainLoadoutCharacter, Ids: []int32{1, 2}},
	}

	tests := []struct {
		name  string
		deck  [3]string
		clear int32
		want  int32
	}{
		{"both characters in the deck", [3]string{"uuid-a1", "uuid-b1", ""}, 2, 2},
		{"any costume of each character counts", [3]string{"uuid-c1", "uuid-b1", "uuid-a2"}, 1, 1},
		{"only one of the characters", [3]string{"uuid-a1", "uuid-c1", ""}, 3, 0},
		{"two costumes of the same character", [3]string{"uuid-a1", "uuid-a2", ""}, 1, 0},
		{"an empty deck", [3]string{}, 1, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			decks := map[int32][3]string{1: tt.deck}
			view := newUpdateView(loadoutUser(map[int32]int32{1: 0}, decks), loadoutUser(map[int32]int32{1: tt.clear}, decks), catalog, 0)
			if got := countQuestClears(view, both); got != tt.want {
				t.Fatalf("count = %d, want %d", got, tt.want)
			}
		})
	}

	t.Run("another quest counts nothing", func(t *testing.T) {
		decks := map[int32][3]string{2: {"uuid-a1", "uuid-b1", ""}}
		view := newUpdateView(loadoutUser(map[int32]int32{2: 0}, decks), loadoutUser(map[int32]int32{2: 4}, decks), catalog, 0)
		if got := countQuestClears(view, both); got != 0 {
			t.Fatalf("count = %d, want 0", got)
		}
	})
}

func TestCountQuestClearsWithoutTutorials(t *testing.T) {
	neverLost := &target{
		Domain:        model.MissionTargetDomainQuest,
		Ids:           []int32{1},
		Rule:          model.MissionTargetRuleQuestWithoutTutorials,
		TutorialTypes: []model.TutorialType{model.TutorialTypeLoseFirst, model.TutorialTypeLoseFirstAfterChapter},
	}

	tests := []struct {
		name   string
		played []model.TutorialType
		want   int32
	}{
		{"no tutorial played", nil, 1},
		{"an unrelated tutorial played", []model.TutorialType{model.TutorialTypeGameStart}, 1},
		{"the first loss tutorial played", []model.TutorialType{model.TutorialTypeLoseFirst}, 0},
		{"the later first loss tutorial played", []model.TutorialType{model.TutorialTypeLoseFirstAfterChapter}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			after := loadoutUser(map[int32]int32{1: 1}, nil)
			after.Tutorials = map[int32]store.TutorialProgressState{}
			for _, tutorialType := range tt.played {
				after.Tutorials[int32(tutorialType)] = store.TutorialProgressState{TutorialType: int32(tutorialType)}
			}

			view := newUpdateView(loadoutUser(map[int32]int32{1: 0}, nil), after, &Catalog{}, 0)
			if got := countQuestClears(view, neverLost); got != tt.want {
				t.Fatalf("count = %d, want %d", got, tt.want)
			}
		})
	}
}
