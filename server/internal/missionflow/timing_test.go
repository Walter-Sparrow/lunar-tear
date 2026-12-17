package missionflow

import (
	"testing"
	"time"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

const (
	day       int64 = 24 * hour
	dayChange int64 = 100*day + 8*hour
)

func TestTimingStale(t *testing.T) {
	tests := []struct {
		name   string
		timing timing
		start  int64
		now    int64
		want   bool
	}{
		{"daily started before the day change", timing{daily: true}, dayChange - 1, dayChange + hour, true},
		{"daily started at the day change", timing{daily: true}, dayChange, dayChange + hour, false},
		{"daily started earlier today", timing{daily: true}, dayChange + hour, dayChange + 5*hour, false},
		{"non-daily row survives the day change", timing{}, dayChange - day, dayChange + hour, false},
		{"row from before the term start", timing{termStartMillis: dayChange}, dayChange - 1, dayChange + hour, true},
		{"row from the term start", timing{termStartMillis: dayChange}, dayChange, dayChange + hour, false},
		{"daily row from before a re-dated term", timing{daily: true, termStartMillis: dayChange}, dayChange - hour, dayChange + hour, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			row := store.UserMissionState{StartDatetime: tt.start}
			if got := tt.timing.stale(row, tt.now); got != tt.want {
				t.Fatalf("stale = %v, want %v", got, tt.want)
			}
		})
	}
}

func dailyMission(id int32, conditionType model.MissionClearConditionType, required int32) servedMission {
	return servedMission{
		id:            id,
		groupId:       1,
		termId:        1,
		timing:        timing{daily: true},
		conditionType: conditionType,
		required:      required,
		endMillis:     1 << 60,
		source:        conditionSources[conditionType],
	}
}

func dailyCatalog(missions ...servedMission) *Catalog {
	catalog := &Catalog{missions: missions}
	catalog.sortByUnlockDepth()
	catalog.indexGroupMembers()

	return catalog
}

func dailyUser(logins int32, rows ...store.UserMissionState) *store.UserState {
	user := &store.UserState{
		Login:       store.UserLoginState{TotalLoginCount: logins},
		Missions:    map[int32]store.UserMissionState{},
		PlayHistory: map[model.PlayHistoryType]int64{},
	}
	for _, row := range rows {
		user.Missions[row.MissionId] = row
	}

	return user
}

func missionRow(id int32, status model.MissionProgressStatusType, progress int32, start int64) store.UserMissionState {
	return store.UserMissionState{MissionId: id, MissionProgressStatusType: int32(status), ProgressValue: progress, StartDatetime: start, LatestVersion: start}
}

func TestEvaluateDailyRestart(t *testing.T) {
	now := time.UnixMilli(dayChange + hour)
	nowMillis := now.UnixMilli()
	yesterday := dayChange - 5*hour
	received := model.MissionProgressStatusTypeRewardReceived
	inProgress := model.MissionProgressStatusTypeInProgress
	clear := model.MissionProgressStatusTypeClear

	login := dailyMission(1, model.MissionClearConditionTypeUserLoginByCount, 1)
	cheers := dailyMission(2, model.MissionClearConditionTypeCheerFriendByCount, 3)

	tests := []struct {
		name    string
		mission servedMission
		row     store.UserMissionState
		cheers  int64
		want    store.UserMissionState
	}{
		{
			name:    "state read daily restarts and completes on a new day",
			mission: login,
			row:     missionRow(1, received, 1, yesterday),
			want:    store.UserMissionState{MissionId: 1, StartDatetime: nowMillis, ProgressValue: 1, MissionProgressStatusType: int32(clear), ClearDatetime: nowMillis, LatestVersion: nowMillis},
		},
		{
			name:    "untouched stale counted daily is not rewritten",
			mission: cheers,
			row:     missionRow(2, received, 3, yesterday),
			want:    missionRow(2, received, 3, yesterday),
		},
		{
			name:    "counted daily restarts then counts",
			mission: cheers,
			row:     missionRow(2, received, 3, yesterday),
			cheers:  1,
			want:    store.UserMissionState{MissionId: 2, StartDatetime: nowMillis, ProgressValue: 1, MissionProgressStatusType: int32(inProgress), LatestVersion: nowMillis},
		},
		{
			name:    "counted daily from today keeps counting",
			mission: cheers,
			row:     missionRow(2, inProgress, 1, dayChange+hour/2),
			cheers:  1,
			want:    store.UserMissionState{MissionId: 2, StartDatetime: dayChange + hour/2, ProgressValue: 2, MissionProgressStatusType: int32(inProgress), LatestVersion: nowMillis},
		},
		{
			name:    "cleared stale counted daily restarts and counts a new cheer",
			mission: cheers,
			row:     missionRow(2, clear, 3, yesterday),
			cheers:  2,
			want:    store.UserMissionState{MissionId: 2, StartDatetime: nowMillis, ProgressValue: 2, MissionProgressStatusType: int32(inProgress), LatestVersion: nowMillis},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := dailyUser(7, tt.row)
			after := dailyUser(7, tt.row)
			after.PlayHistory[model.PlayHistoryTypeCheersSent] = tt.cheers

			dailyCatalog(tt.mission).Evaluate(before, after, now)

			if got := after.Missions[tt.mission.id]; got != tt.want {
				t.Fatalf("row = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestEvaluateRestartsRowFromEarlierTermRun(t *testing.T) {
	now := time.UnixMilli(dayChange + hour)
	mission := dailyMission(1, model.MissionClearConditionTypeUserLevel, 5)
	mission.timing = timing{termStartMillis: dayChange}

	row := missionRow(1, model.MissionProgressStatusTypeRewardReceived, 5, dayChange-30*day)
	before := dailyUser(1, row)
	after := dailyUser(1, row)
	after.Status.Level = 2

	dailyCatalog(mission).Evaluate(before, after, now)

	want := store.UserMissionState{MissionId: 1, StartDatetime: now.UnixMilli(), ProgressValue: 2, MissionProgressStatusType: int32(model.MissionProgressStatusTypeInProgress), LatestVersion: now.UnixMilli()}
	if got := after.Missions[1]; got != want {
		t.Fatalf("row = %+v, want %+v", got, want)
	}
}

func TestEvaluateClearsAllDailies(t *testing.T) {
	now := time.UnixMilli(dayChange + hour)
	today := dayChange + hour/2
	yesterday := dayChange - 5*hour
	received := model.MissionProgressStatusTypeRewardReceived
	clear := model.MissionProgressStatusTypeClear
	inProgress := model.MissionProgressStatusTypeInProgress

	login := dailyMission(1, model.MissionClearConditionTypeUserLoginByCount, 1)
	cheers := dailyMission(2, model.MissionClearConditionTypeCheerFriendByCount, 3)
	locked := dailyMission(4, model.MissionClearConditionTypeCheerFriendByCount, 3)
	locked.unlock = unlock{conditionType: model.MissionUnlockConditionTypeQuestClear, value: 99}
	other := dailyMission(5, model.MissionClearConditionTypeCheerFriendByCount, 3)
	other.groupId = 2
	all := dailyMission(3, model.MissionClearConditionTypeMissionClearForAllDailyBySubCategoryId, 1)

	tests := []struct {
		name      string
		catalog   *Catalog
		rows      []store.UserMissionState
		wantClear bool
	}{
		{
			name:      "every other daily cleared or claimed today",
			catalog:   dailyCatalog(all, login, cheers),
			rows:      []store.UserMissionState{missionRow(2, received, 3, today)},
			wantClear: true,
		},
		{
			name:    "a daily still in progress",
			catalog: dailyCatalog(all, login, cheers),
			rows:    []store.UserMissionState{missionRow(2, inProgress, 1, today)},
		},
		{
			name:    "a daily claimed yesterday is stale",
			catalog: dailyCatalog(all, login, cheers),
			rows:    []store.UserMissionState{missionRow(2, received, 3, yesterday)},
		},
		{
			name:      "a locked daily is ignored",
			catalog:   dailyCatalog(all, login, cheers, locked),
			rows:      []store.UserMissionState{missionRow(2, clear, 3, today)},
			wantClear: true,
		},
		{
			name:      "a daily of another group is ignored",
			catalog:   dailyCatalog(all, login, cheers, other),
			rows:      []store.UserMissionState{missionRow(2, clear, 3, today)},
			wantClear: true,
		},
		{
			name:    "a group without other dailies does not complete",
			catalog: dailyCatalog(all),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := dailyUser(7, tt.rows...)
			after := dailyUser(7, tt.rows...)

			tt.catalog.Evaluate(before, after, now)

			got := after.Missions[3].MissionProgressStatusType == int32(clear)
			if got != tt.wantClear {
				t.Fatalf("clear-all cleared = %v, want %v (row %+v)", got, tt.wantClear, after.Missions[3])
			}
		})
	}
}

func TestSortKeepsAggregatesLast(t *testing.T) {
	all := dailyMission(3, model.MissionClearConditionTypeMissionClearForAllDailyBySubCategoryId, 1)
	catalog := &Catalog{missions: []servedMission{all, dailyMission(1, model.MissionClearConditionTypeUserLoginByCount, 1), dailyMission(2, model.MissionClearConditionTypeCheerFriendByCount, 3)}}

	catalog.sortByUnlockDepth()

	if got := catalog.missions[2].id; got != 3 {
		t.Fatalf("last mission = %d, want 3", got)
	}
}

func TestPlanClaimsSkipsStaleRows(t *testing.T) {
	now := time.UnixMilli(dayChange + hour)
	clear := model.MissionProgressStatusTypeClear

	catalog := claimCatalog()
	catalog.timings = map[int32]timing{1: {daily: true}, 2: {termStartMillis: dayChange}, 3: {daily: true}}

	user := &store.UserState{Missions: map[int32]store.UserMissionState{
		1: missionRow(1, clear, 1, dayChange-hour),
		2: missionRow(2, clear, 1, dayChange-hour),
		3: missionRow(3, clear, 1, dayChange+1),
	}}

	claims := catalog.PlanClaims(user, []int32{1, 2, 3}, now)
	if len(claims) != 1 || claims[0].MissionId != 3 {
		t.Fatalf("claims = %+v, want only mission 3", claims)
	}
}

func TestNewTimingTracksTermStartForPassOnly(t *testing.T) {
	tests := []struct {
		category  model.MissionCategoryType
		wantStart int64
		wantDaily bool
	}{
		{model.MissionCategoryTypeSpecial, 0, false},
		{model.MissionCategoryTypeChallenge, 0, false},
		{model.MissionCategoryTypeDaily, 0, true},
		{model.MissionCategoryTypeMissionPassDaily, dayChange, true},
		{model.MissionCategoryTypeMissionPassSpecial, dayChange, false},
	}

	for _, tt := range tests {
		got := newTiming(tt.category, dayChange)
		if got.termStartMillis != tt.wantStart || got.daily != tt.wantDaily {
			t.Errorf("newTiming(%d) = %+v, want start %d daily %v", tt.category, got, tt.wantStart, tt.wantDaily)
		}
	}
}

func TestWebviewPageUnlock(t *testing.T) {
	gate := unlock{conditionType: model.MissionUnlockConditionTypeWebviewPanelMissionClearByPageNumber, value: 3}

	tests := []struct {
		name  string
		pages map[int32]store.UserWebviewPanelMissionState
		want  bool
	}{
		{"no page row", nil, false},
		{"row without a receive datetime", map[int32]store.UserWebviewPanelMissionState{3: {WebviewPanelMissionPageId: 3}}, false},
		{"another page received", map[int32]store.UserWebviewPanelMissionState{4: {RewardReceiveDatetime: 5}}, false},
		{"page received", map[int32]store.UserWebviewPanelMissionState{3: {RewardReceiveDatetime: 5}}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := &store.UserState{WebviewPanelMissions: tt.pages}
			if got := gate.satisfied(user); got != tt.want {
				t.Fatalf("satisfied = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestWebviewDetailGroupUnlock(t *testing.T) {
	mission := &servedMission{earlierPageIds: []int32{1, 2}}

	tests := []struct {
		name  string
		pages map[int32]store.UserWebviewPanelMissionState
		want  bool
	}{
		{"no page received", nil, false},
		{"only the first page received", map[int32]store.UserWebviewPanelMissionState{1: {RewardReceiveDatetime: 5}}, false},
		{"every earlier page received", map[int32]store.UserWebviewPanelMissionState{1: {RewardReceiveDatetime: 5}, 2: {RewardReceiveDatetime: 6}}, true},
		{"later page does not count", map[int32]store.UserWebviewPanelMissionState{3: {RewardReceiveDatetime: 5}}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := &store.UserState{WebviewPanelMissions: tt.pages}
			if got := mission.earlierPagesReceived(user); got != tt.want {
				t.Fatalf("satisfied = %v, want %v", got, tt.want)
			}
		})
	}

	if !(&servedMission{}).earlierPagesReceived(&store.UserState{}) {
		t.Fatal("first page missions without a detail group must be unlocked")
	}
}
