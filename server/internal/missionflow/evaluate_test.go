package missionflow

import (
	"testing"
	"time"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

func TestAdvance(t *testing.T) {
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
			name:        "same value changes nothing",
			row:         store.UserMissionState{MissionProgressStatusType: inProgress, ProgressValue: 4, LatestVersion: 1},
			value:       4,
			wantRow:     store.UserMissionState{MissionProgressStatusType: inProgress, ProgressValue: 4, LatestVersion: 1},
			wantChanged: false,
		},
		{
			name:        "lower value never lowers progress",
			row:         store.UserMissionState{MissionProgressStatusType: inProgress, ProgressValue: 4, LatestVersion: 1},
			value:       2,
			wantRow:     store.UserMissionState{MissionProgressStatusType: inProgress, ProgressValue: 4, LatestVersion: 1},
			wantChanged: false,
		},
		{
			name:        "higher value raises progress and version",
			row:         store.UserMissionState{MissionProgressStatusType: inProgress, ProgressValue: 4, LatestVersion: 1},
			value:       7,
			wantRow:     store.UserMissionState{MissionProgressStatusType: inProgress, ProgressValue: 7, LatestVersion: 100},
			wantChanged: true,
		},
		{
			name:        "reaching the required value clears",
			row:         store.UserMissionState{MissionProgressStatusType: inProgress, ProgressValue: 4, LatestVersion: 1},
			value:       10,
			wantRow:     store.UserMissionState{MissionProgressStatusType: clear, ProgressValue: 10, ClearDatetime: 100, LatestVersion: 100},
			wantChanged: true,
		},
		{
			name:        "streak mode lets progress drop",
			row:         store.UserMissionState{MissionProgressStatusType: inProgress, ProgressValue: 4, LatestVersion: 1},
			mode:        applyStreak,
			value:       0,
			wantRow:     store.UserMissionState{MissionProgressStatusType: inProgress, LatestVersion: 100},
			wantChanged: true,
		},
		{
			name:        "value above the required value is capped",
			row:         store.UserMissionState{MissionProgressStatusType: inProgress, LatestVersion: 1},
			value:       999,
			wantRow:     store.UserMissionState{MissionProgressStatusType: clear, ProgressValue: 10, ClearDatetime: 100, LatestVersion: 100},
			wantChanged: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotRow, gotChanged := advance(tt.row, tt.mode, tt.value, 10, 100)
			if gotRow != tt.wantRow || gotChanged != tt.wantChanged {
				t.Fatalf("advance = %+v, %v; want %+v, %v", gotRow, gotChanged, tt.wantRow, tt.wantChanged)
			}
		})
	}
}

func TestUnlockSatisfied(t *testing.T) {
	user := &store.UserState{
		Quests: map[int32]store.UserQuestState{
			1: {QuestStateType: model.UserQuestStateTypeCleared},
			2: {QuestStateType: model.UserQuestStateTypeActive},
		},
		Missions: map[int32]store.UserMissionState{
			10: {MissionProgressStatusType: int32(model.MissionProgressStatusTypeClear)},
			11: {MissionProgressStatusType: int32(model.MissionProgressStatusTypeRewardReceived)},
			12: {MissionProgressStatusType: int32(model.MissionProgressStatusTypeInProgress)},
		},
	}

	tests := []struct {
		name   string
		unlock unlock
		want   bool
	}{
		{"no condition", unlock{}, true},
		{"cleared quest", unlock{model.MissionUnlockConditionTypeQuestClear, 1}, true},
		{"active quest", unlock{model.MissionUnlockConditionTypeQuestClear, 2}, false},
		{"unknown quest", unlock{model.MissionUnlockConditionTypeQuestClear, 3}, false},
		{"cleared mission", unlock{model.MissionUnlockConditionTypeMissionClearById, 10}, true},
		{"reward received mission", unlock{model.MissionUnlockConditionTypeMissionClearById, 11}, true},
		{"mission in progress", unlock{model.MissionUnlockConditionTypeMissionClearById, 12}, false},
		{"mission without row", unlock{model.MissionUnlockConditionTypeMissionClearById, 13}, false},
		{"unsupported type", unlock{model.MissionUnlockConditionTypeEvaluate, 0}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.unlock.satisfied(user); got != tt.want {
				t.Fatalf("satisfied = %v, want %v", got, tt.want)
			}
		})
	}
}

func levelMission(target *target) *Catalog {
	return &Catalog{missions: []servedMission{{
		id:            1,
		conditionType: model.MissionClearConditionTypeWeaponMaxLevel,
		optionGroupId: 7,
		required:      50,
		startMillis:   0,
		endMillis:     1 << 60,
		target:        target,
		source:        conditionSources[model.MissionClearConditionTypeWeaponMaxLevel],
	}}}
}

func weaponsState(progress int32, weapons map[string]store.WeaponState) *store.UserState {
	return &store.UserState{
		Weapons: weapons,
		Missions: map[int32]store.UserMissionState{
			1: {MissionId: 1, MissionProgressStatusType: int32(model.MissionProgressStatusTypeInProgress), ProgressValue: progress, LatestVersion: 5},
		},
	}
}

func TestEvaluateObservesRaisedLevels(t *testing.T) {
	now := time.UnixMilli(1000)
	targetOnly := &target{Ids: []int32{100}}

	tests := []struct {
		name         string
		target       *target
		progress     int32
		before       map[string]store.WeaponState
		after        map[string]store.WeaponState
		wantProgress int32
		wantVersion  int64
	}{
		{
			name:         "raised target entity advances the mission",
			target:       targetOnly,
			before:       map[string]store.WeaponState{"a": {WeaponId: 100, Level: 10}},
			after:        map[string]store.WeaponState{"a": {WeaponId: 100, Level: 25}},
			wantProgress: 25,
			wantVersion:  1000,
		},
		{
			name:         "raised unrelated entity does not",
			target:       targetOnly,
			before:       map[string]store.WeaponState{"a": {WeaponId: 100, Level: 10}, "b": {WeaponId: 200, Level: 10}},
			after:        map[string]store.WeaponState{"a": {WeaponId: 100, Level: 10}, "b": {WeaponId: 200, Level: 40}},
			wantProgress: 0,
			wantVersion:  5,
		},
		{
			name:         "any raised entity counts without a target",
			target:       nil,
			before:       map[string]store.WeaponState{"b": {WeaponId: 200, Level: 10}},
			after:        map[string]store.WeaponState{"b": {WeaponId: 200, Level: 40}},
			wantProgress: 40,
			wantVersion:  1000,
		},
		{
			name:         "newly obtained entity does not",
			target:       targetOnly,
			before:       map[string]store.WeaponState{},
			after:        map[string]store.WeaponState{"a": {WeaponId: 100, Level: 40}},
			wantProgress: 0,
			wantVersion:  5,
		},
		{
			name:         "no rise leaves the row untouched",
			target:       targetOnly,
			before:       map[string]store.WeaponState{"a": {WeaponId: 100, Level: 40}},
			after:        map[string]store.WeaponState{"a": {WeaponId: 100, Level: 40}},
			wantProgress: 0,
			wantVersion:  5,
		},
		{
			name:         "a lower observed value never lowers progress",
			target:       targetOnly,
			progress:     30,
			before:       map[string]store.WeaponState{"a": {WeaponId: 100, Level: 10}},
			after:        map[string]store.WeaponState{"a": {WeaponId: 100, Level: 20}},
			wantProgress: 30,
			wantVersion:  5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := weaponsState(tt.progress, tt.before)
			after := weaponsState(tt.progress, tt.after)

			levelMission(tt.target).Evaluate(before, after, now)

			row := after.Missions[1]
			if row.ProgressValue != tt.wantProgress || row.LatestVersion != tt.wantVersion {
				t.Fatalf("row = %+v, want progress %d version %d", row, tt.wantProgress, tt.wantVersion)
			}
		})
	}
}

func TestEvaluateCreatesRowWithoutObservation(t *testing.T) {
	before := &store.UserState{Missions: map[int32]store.UserMissionState{}}
	after := &store.UserState{Missions: map[int32]store.UserMissionState{}}

	levelMission(&target{Ids: []int32{100}}).Evaluate(before, after, time.UnixMilli(1000))

	want := store.UserMissionState{MissionId: 1, StartDatetime: 1000, MissionProgressStatusType: int32(model.MissionProgressStatusTypeInProgress), LatestVersion: 1000}
	if got := after.Missions[1]; got != want {
		t.Fatalf("row = %+v, want %+v", got, want)
	}
}
