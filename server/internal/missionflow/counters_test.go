package missionflow

import (
	"testing"
	"time"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

func TestCountedSources(t *testing.T) {
	catalog := &Catalog{questStamina: map[int32]int32{1: 10, 2: 20}}

	tests := []struct {
		name   string
		count  func(*updateView, *target) int32
		target *target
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.count(newUpdateView(tt.before, tt.after, catalog), tt.target); got != tt.want {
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
		"1:6": {Domain: "loadoutCostume", Ids: []int32{9}},
	}}
	source := conditionSources[model.MissionClearConditionTypeQuestClearByCount]

	tests := []struct {
		name        string
		optionGroup int32
		wantOk      bool
	}{
		{"no option group takes every quest", 0, true},
		{"quest domain is served", 5, true},
		{"loadout domain is not served", 6, false},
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
