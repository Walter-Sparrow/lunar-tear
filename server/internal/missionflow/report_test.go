package missionflow

import (
	"testing"
	"time"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

const (
	reportMissionId int32 = 5
	reportGimmickId int32 = 900
	reportNow       int64 = 7000
)

func reportCatalog() *Catalog {
	return &Catalog{
		reportNeeds: map[int32][]int32{reportGimmickId: {reportMissionId}},
		missions: []servedMission{{
			id:               reportMissionId,
			conditionType:    model.MissionClearConditionTypeMamaTapByCount,
			required:         3,
			endMillis:        1 << 60,
			unlock:           unlock{conditionType: model.MissionUnlockConditionTypeEvaluate},
			source:           conditionSources[model.MissionClearConditionTypeMamaTapByCount],
			countsAfterClear: true,
		}},
	}
}

func reportUser(taps int64, unlocked, collected bool, row *store.UserMissionState) *store.UserState {
	user := &store.UserState{
		PlayHistory: map[model.PlayHistoryType]int64{model.PlayHistoryTypeMamaTaps: taps},
		Missions:    map[int32]store.UserMissionState{},
		Gimmick: store.GimmickState{
			Progress: map[store.GimmickKey]store.GimmickProgressState{},
			Unlocks:  map[store.GimmickKey]store.GimmickUnlockState{},
		},
	}

	key := store.GimmickKey{GimmickSequenceScheduleId: 1, GimmickSequenceId: 2, GimmickId: reportGimmickId}
	if unlocked {
		user.Gimmick.Unlocks[key] = store.GimmickUnlockState{Key: key, IsUnlocked: true}
	}
	if collected {
		user.Gimmick.Progress[key] = store.GimmickProgressState{Key: key, IsGimmickCleared: true}
	}
	if row != nil {
		user.Missions[reportMissionId] = *row
	}

	return user
}

func TestEvaluateCreatesReportMissionRows(t *testing.T) {
	tests := []struct {
		name     string
		unlocked bool
		collect  bool
		wantRow  bool
	}{
		{"an unlocked marker creates the row", true, false, true},
		{"a marker that was never unlocked creates nothing", false, false, false},
		{"a collected marker creates nothing", true, true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := reportUser(10, tt.unlocked, tt.collect, nil)
			after := reportUser(10, tt.unlocked, tt.collect, nil)

			reportCatalog().Evaluate(before, after, time.UnixMilli(reportNow))

			row, exists := after.Missions[reportMissionId]
			if exists != tt.wantRow {
				t.Fatalf("row exists = %v, want %v", exists, tt.wantRow)
			}
			if !exists {
				return
			}

			want := store.UserMissionState{MissionId: reportMissionId, StartDatetime: reportNow, MissionProgressStatusType: int32(model.MissionProgressStatusTypeInProgress), LatestVersion: reportNow}
			if row != want {
				t.Fatalf("row = %+v, want %+v", row, want)
			}
		})
	}
}

func TestEvaluateReportMissionCountsFromCreation(t *testing.T) {
	before := reportUser(10, true, false, nil)
	after := reportUser(12, true, false, nil)

	reportCatalog().Evaluate(before, after, time.UnixMilli(reportNow))

	if got := after.Missions[reportMissionId].ProgressValue; got != 2 {
		t.Fatalf("progress = %d, want only the taps of this update", got)
	}
}

func TestEvaluateReportMissionKeepsCountingAfterClear(t *testing.T) {
	inProgress := int32(model.MissionProgressStatusTypeInProgress)
	clear := int32(model.MissionProgressStatusTypeClear)

	tests := []struct {
		name string
		row  store.UserMissionState
		want store.UserMissionState
	}{
		{
			name: "reaching the requirement clears without a cap or a clear time",
			row:  store.UserMissionState{MissionId: reportMissionId, MissionProgressStatusType: inProgress, ProgressValue: 2, LatestVersion: 1},
			want: store.UserMissionState{MissionId: reportMissionId, MissionProgressStatusType: clear, ProgressValue: 7, LatestVersion: reportNow},
		},
		{
			name: "a cleared row keeps counting and stays clear",
			row:  store.UserMissionState{MissionId: reportMissionId, MissionProgressStatusType: clear, ProgressValue: 4, LatestVersion: 1},
			want: store.UserMissionState{MissionId: reportMissionId, MissionProgressStatusType: clear, ProgressValue: 9, LatestVersion: reportNow},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := reportUser(10, true, true, &tt.row)
			after := reportUser(15, true, true, &tt.row)

			reportCatalog().Evaluate(before, after, time.UnixMilli(reportNow))

			if got := after.Missions[reportMissionId]; got != tt.want {
				t.Fatalf("row = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestAdvanceUncapped(t *testing.T) {
	inProgress := int32(model.MissionProgressStatusTypeInProgress)
	clear := int32(model.MissionProgressStatusTypeClear)

	tests := []struct {
		name        string
		row         store.UserMissionState
		mode        applyMode
		value       int32
		wantRow     store.UserMissionState
		wantChanged bool
	}{
		{
			name:        "a value below the requirement stays in progress",
			row:         store.UserMissionState{MissionProgressStatusType: inProgress, ProgressValue: 1},
			value:       2,
			wantRow:     store.UserMissionState{MissionProgressStatusType: inProgress, ProgressValue: 2, LatestVersion: 100},
			wantChanged: true,
		},
		{
			name:        "a value above the requirement clears and is kept",
			row:         store.UserMissionState{MissionProgressStatusType: inProgress, ProgressValue: 1},
			value:       50,
			wantRow:     store.UserMissionState{MissionProgressStatusType: clear, ProgressValue: 50, LatestVersion: 100},
			wantChanged: true,
		},
		{
			name:        "a cleared row at the same value changes nothing",
			row:         store.UserMissionState{MissionProgressStatusType: clear, ProgressValue: 50, LatestVersion: 1},
			value:       50,
			wantRow:     store.UserMissionState{MissionProgressStatusType: clear, ProgressValue: 50, LatestVersion: 1},
			wantChanged: false,
		},
		{
			name:        "a lower value never lowers a set progress",
			row:         store.UserMissionState{MissionProgressStatusType: clear, ProgressValue: 50, LatestVersion: 1},
			mode:        applySet,
			value:       20,
			wantRow:     store.UserMissionState{MissionProgressStatusType: clear, ProgressValue: 50, LatestVersion: 1},
			wantChanged: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotRow, gotChanged := advanceUncapped(tt.row, tt.mode, tt.value, 3, 100)
			if gotRow != tt.wantRow || gotChanged != tt.wantChanged {
				t.Fatalf("advanceUncapped = %+v, %v; want %+v, %v", gotRow, gotChanged, tt.wantRow, tt.wantChanged)
			}
		})
	}
}

func skipUser(user *store.UserState, skips int64) *store.UserState {
	user.PlayHistory = map[model.PlayHistoryType]int64{model.PlayHistoryTypeQuestSkipClears: skips}

	return user
}

func TestCountQuestClearsWithoutSkip(t *testing.T) {
	catalog := &Catalog{costumeChars: map[int32]int32{11: 1, 12: 1, 21: 2, 31: 3}}
	quests := &target{Domain: model.MissionTargetDomainQuest, Ids: []int32{1}}
	only := &target{
		Domain: model.MissionTargetDomainQuest,
		Ids:    []int32{1},
		Rule:   model.MissionTargetRuleQuestWithOnlyLoadout,
		Only:   &target{Domain: model.MissionTargetDomainLoadoutCharacter, Ids: []int32{1}},
	}

	tests := []struct {
		name   string
		target *target
		decks  map[int32][3]string
		skips  int64
		want   int32
	}{
		{"a plain clear counts", quests, map[int32][3]string{1: {"uuid-b1", "", ""}}, 0, 2},
		{"a skip clear counts nothing", quests, map[int32][3]string{1: {"uuid-b1", "", ""}}, 2, 0},
		{"a solo deck of the character counts", only, map[int32][3]string{1: {"uuid-a1", "", ""}}, 0, 2},
		{"two costumes of the character count", only, map[int32][3]string{1: {"uuid-a1", "uuid-a2", ""}}, 0, 2},
		{"a second character spoils only", only, map[int32][3]string{1: {"uuid-a1", "uuid-b1", ""}}, 0, 0},
		{"another character alone counts nothing", only, map[int32][3]string{1: {"uuid-b1", "", ""}}, 0, 0},
		{"an empty deck counts nothing", only, map[int32][3]string{1: {"", "", ""}}, 0, 0},
		{"a skip clear counts nothing under only", only, map[int32][3]string{1: {"uuid-a1", "", ""}}, 2, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := skipUser(loadoutUser(map[int32]int32{1: 0, 2: 0}, tt.decks), 0)
			after := skipUser(loadoutUser(map[int32]int32{1: 2, 2: 0}, tt.decks), tt.skips)

			view := newUpdateView(before, after, catalog, 0)
			if got := countQuestClearsWithoutSkip(view, tt.target); got != tt.want {
				t.Fatalf("count = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCountQuestClearsOfDungeonFloorWithLoadout(t *testing.T) {
	catalog := &Catalog{costumeChars: map[int32]int32{11: 1, 12: 1, 21: 2, 31: 3}}
	floor := &target{
		Domain:  model.MissionTargetDomainQuest,
		Ids:     []int32{1},
		Rule:    model.MissionTargetRuleDungeonFloorWithLoadout,
		Loadout: &target{Domain: model.MissionTargetDomainLoadoutCharacter, Ids: []int32{1}},
	}

	tests := []struct {
		name  string
		decks map[int32][3]string
		skips int64
		want  int32
	}{
		{"the character among others counts", map[int32][3]string{1: {"uuid-b1", "uuid-a1", ""}}, 0, 2},
		{"a deck without the character counts nothing", map[int32][3]string{1: {"uuid-b1", "uuid-c1", ""}}, 0, 0},
		{"a skip clear counts nothing", map[int32][3]string{1: {"uuid-a1", "", ""}}, 2, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := skipUser(loadoutUser(map[int32]int32{1: 0}, tt.decks), 0)
			after := skipUser(loadoutUser(map[int32]int32{1: 2}, tt.decks), tt.skips)

			view := newUpdateView(before, after, catalog, 0)
			if got := countQuestClears(view, floor); got != tt.want {
				t.Fatalf("count = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestObserveBigHuntScoreWithLoadout(t *testing.T) {
	catalog := &Catalog{costumeChars: map[int32]int32{11: 1, 21: 2, 31: 3}}
	boss := &target{
		Domain:  model.MissionTargetDomainBigHuntBoss,
		Ids:     []int32{4},
		Rule:    model.MissionTargetRuleBossScoreWithLoadout,
		Loadout: &target{Domain: model.MissionTargetDomainLoadoutCharacter, Ids: []int32{1, 2}},
	}

	tests := []struct {
		name      string
		costumes  []int32
		wantScore int32
		wantSeen  bool
	}{
		{"every listed character took part", []int32{31, 21, 11}, 900, true},
		{"a listed character is missing", []int32{11, 31}, 0, false},
		{"nobody is recorded", nil, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var infos []store.BigHuntCostumeBattleInfo
			for _, costumeId := range tt.costumes {
				infos = append(infos, store.BigHuntCostumeBattleInfo{CostumeId: costumeId})
			}

			before := &store.UserState{BigHuntBattleDetail: store.BigHuntBattleDetail{CostumeBattleInfo: infos}}
			after := &store.UserState{LatestBigHuntRun: store.BigHuntRun{BigHuntBossId: 4, Score: 900, FinishDatetime: 10}}

			score, seen := observeBigHuntRunScore(newUpdateView(before, after, catalog, 0), boss)
			if score != tt.wantScore || seen != tt.wantSeen {
				t.Fatalf("observeBigHuntRunScore = %d, %v; want %d, %v", score, seen, tt.wantScore, tt.wantSeen)
			}
		})
	}
}

func TestCountExploreRunsOfTarget(t *testing.T) {
	flying := &target{Domain: model.MissionTargetDomainExplore, Ids: []int32{2}}

	tests := []struct {
		name   string
		before store.ExploreRun
		after  store.ExploreRun
		want   int32
	}{
		{"a finished run of the explore counts", store.ExploreRun{}, store.ExploreRun{ExploreId: 2, FinishDatetime: 10}, 1},
		{"a run of another explore counts nothing", store.ExploreRun{}, store.ExploreRun{ExploreId: 1, FinishDatetime: 10}, 0},
		{"no new run counts nothing", store.ExploreRun{ExploreId: 2, FinishDatetime: 10}, store.ExploreRun{ExploreId: 2, FinishDatetime: 10}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			view := newUpdateView(&store.UserState{LatestExploreRun: tt.before}, &store.UserState{LatestExploreRun: tt.after}, &Catalog{}, 0)

			if got := countExploreGames(view, flying); got != tt.want {
				t.Fatalf("count = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestResolveTargetReadsDetailGroup(t *testing.T) {
	resolved := &targets{
		OptionGroups: map[string]target{"62:7": {Domain: model.MissionTargetDomainQuest, Ids: []int32{1}}},
		Details: map[int32]target{
			500056: {Domain: model.MissionTargetDomainQuest, Ids: []int32{20034}},
			500045: {Domain: model.MissionTargetDomainBigHuntBoss, Ids: []int32{3}},
		},
	}
	source := conditionSources[model.MissionClearConditionTypeQuestClearByCountWithoutSkip]

	tests := []struct {
		name    string
		row     masterdata.EntityMMission
		wantIds []int32
		wantOk  bool
	}{
		{"a detail group resolves its own target", masterdata.EntityMMission{MissionClearConditionOptionDetailGroupId: 500056}, []int32{20034}, true},
		{"a detail group of another domain is refused", masterdata.EntityMMission{MissionClearConditionOptionDetailGroupId: 500045}, nil, false},
		{"an unknown detail group is refused", masterdata.EntityMMission{MissionClearConditionOptionDetailGroupId: 1}, nil, false},
		{"an option group still resolves", masterdata.EntityMMission{MissionClearConditionOptionGroupId: 7}, []int32{1}, true},
		{"neither group needs a target and is refused", masterdata.EntityMMission{}, nil, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := resolveTarget(tt.row, model.MissionClearConditionTypeQuestClearByCountWithoutSkip, source, resolved)
			if ok != tt.wantOk {
				t.Fatalf("resolveTarget ok = %v, want %v", ok, tt.wantOk)
			}
			if ok && len(got.Ids) != len(tt.wantIds) {
				t.Fatalf("ids = %v, want %v", got.Ids, tt.wantIds)
			}
		})
	}
}

func TestEmbeddedDetailsCarryLoadoutRules(t *testing.T) {
	resolved, err := loadTargets()
	if err != nil {
		t.Fatal(err)
	}

	only, ok := resolved.lookupDetail(500056)
	if !ok || !only.hasRule(model.MissionTargetRuleQuestWithOnlyLoadout) || only.Only == nil || len(only.Only.Ids) == 0 {
		t.Fatalf("detail 500056 = %+v, %v", only, ok)
	}

	boss, ok := resolved.lookupDetail(500045)
	if !ok || !boss.hasRule(model.MissionTargetRuleBossScoreWithLoadout) || boss.Loadout == nil || len(boss.Loadout.Ids) != 2 {
		t.Fatalf("detail 500045 = %+v, %v", boss, ok)
	}

	floor, ok := resolved.lookup(model.MissionClearConditionTypeQuestClearByCount, 500004)
	if !ok || !floor.hasRule(model.MissionTargetRuleDungeonFloorWithLoadout) || floor.Loadout == nil {
		t.Fatalf("option group 1:500004 = %+v, %v", floor, ok)
	}
}
