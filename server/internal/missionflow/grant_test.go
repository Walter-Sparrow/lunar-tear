package missionflow

import (
	"testing"
	"time"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

const (
	grantGroupId int32 = 5
	grantNow     int64 = 5000
)

var grantTime = time.UnixMilli(grantNow)

func grantMission(id int32, conditionType model.MissionClearConditionType, required int32, target *target) servedMission {
	return servedMission{
		id:            id,
		groupId:       grantGroupId,
		conditionType: conditionType,
		required:      required,
		startMillis:   0,
		endMillis:     1 << 60,
		unlock:        unlock{conditionType: model.MissionUnlockConditionTypeGrant},
		target:        target,
		source:        conditionSources[conditionType],
	}
}

func grantCatalog(reevaluate bool, missions ...servedMission) *Catalog {
	return &Catalog{
		missions:          missions,
		reevaluateOnGrant: map[int32]bool{grantGroupId: reevaluate},
		costumeAbilitySlots: map[int32][]int32{
			100: {1, 2},
		},
		abilityLevelRows: map[int32][]masterdata.EntityMCostumeAbilityLevelGroup{
			1: {{CostumeAbilityLevelGroupId: 1, CostumeLimitBreakCountLowerLimit: 0, AbilityLevel: 1}, {CostumeAbilityLevelGroupId: 1, CostumeLimitBreakCountLowerLimit: 2, AbilityLevel: 2}, {CostumeAbilityLevelGroupId: 1, CostumeLimitBreakCountLowerLimit: 3, AbilityLevel: 3}},
			2: {{CostumeAbilityLevelGroupId: 2, CostumeLimitBreakCountLowerLimit: 0, AbilityLevel: 0}, {CostumeAbilityLevelGroupId: 2, CostumeLimitBreakCountLowerLimit: 1, AbilityLevel: 1}},
		},
	}
}

func grantUser() *store.UserState {
	return &store.UserState{Missions: map[int32]store.UserMissionState{}}
}

func TestGrantCreatesRowsOnlyForLiveMissionsOfTheGroupOnce(t *testing.T) {
	live := grantMission(1, model.MissionClearConditionTypeUserLevel, 10, nil)
	otherLive := grantMission(2, model.MissionClearConditionTypeUserLevel, 20, nil)
	otherGroup := grantMission(3, model.MissionClearConditionTypeUserLevel, 10, nil)
	otherGroup.groupId = grantGroupId + 1
	notStarted := grantMission(4, model.MissionClearConditionTypeUserLevel, 10, nil)
	notStarted.startMillis = grantNow + 1
	ended := grantMission(5, model.MissionClearConditionTypeUserLevel, 10, nil)
	ended.endMillis = grantNow
	notGranted := grantMission(6, model.MissionClearConditionTypeUserLevel, 10, nil)
	notGranted.unlock = unlock{}
	existing := grantMission(7, model.MissionClearConditionTypeUserLevel, 10, nil)

	catalog := grantCatalog(false, live, otherLive, otherGroup, notStarted, ended, notGranted, existing)

	user := grantUser()
	user.Missions[7] = store.UserMissionState{MissionId: 7, StartDatetime: 1, ProgressValue: 3, MissionProgressStatusType: int32(model.MissionProgressStatusTypeInProgress)}

	catalog.Grant(user, grantGroupId, grantTime)

	if len(user.Missions) != 3 {
		t.Fatalf("rows = %v, want missions 1, 2 and 7 only", user.Missions)
	}
	for _, id := range []int32{1, 2} {
		want := store.UserMissionState{MissionId: id, StartDatetime: grantNow, MissionProgressStatusType: int32(model.MissionProgressStatusTypeInProgress), LatestVersion: grantNow}
		if got := user.Missions[id]; got != want {
			t.Fatalf("mission %d row = %+v, want %+v", id, got, want)
		}
	}
	if got := user.Missions[7]; got.StartDatetime != 1 || got.ProgressValue != 3 {
		t.Fatalf("existing row was reset: %+v", got)
	}

	user.Missions[1] = store.UserMissionState{MissionId: 1, StartDatetime: grantNow, ProgressValue: 4, MissionProgressStatusType: int32(model.MissionProgressStatusTypeInProgress)}
	catalog.Grant(user, grantGroupId, time.UnixMilli(grantNow+1000))

	if got := user.Missions[1]; got.ProgressValue != 4 || got.StartDatetime != grantNow {
		t.Fatalf("second grant reset the row: %+v", got)
	}
}

func TestEvaluateNeverCreatesRowsOfGrantMissions(t *testing.T) {
	catalog := grantCatalog(true, grantMission(1, model.MissionClearConditionTypeUserLevel, 10, nil))
	user := &store.UserState{Missions: map[int32]store.UserMissionState{}, Status: store.UserStatusState{Level: 50}}

	catalog.Evaluate(user, user, grantTime)

	if len(user.Missions) != 0 {
		t.Fatalf("Evaluate created rows for a grant mission: %v", user.Missions)
	}
}

func TestGrantValue(t *testing.T) {
	inProgress := int32(model.MissionProgressStatusTypeInProgress)
	clear := int32(model.MissionProgressStatusTypeClear)

	user := &store.UserState{
		Status: store.UserStatusState{Level: 7},
		Quests: map[int32]store.UserQuestState{1: {ClearCount: 3}, 2: {ClearCount: 4}, 3: {ClearCount: 10}},
		Costumes: map[string]store.CostumeState{
			"a": {CostumeId: 100, Level: 12, LimitBreakCount: 2},
			"b": {CostumeId: 101, Level: 30, LimitBreakCount: 0},
		},
		CostumeActiveSkills: map[string]store.CostumeActiveSkillState{"a": {Level: 4}, "b": {Level: 9}, "gone": {Level: 15}},
		Weapons: map[string]store.WeaponState{
			"w": {WeaponId: 200, Level: 25},
			"x": {WeaponId: 201, Level: 60},
		},
		WeaponSkills: map[string][]store.WeaponSkillState{
			"w": {{SlotNumber: 1, Level: 3}, {SlotNumber: 2, Level: 8}},
			"x": {{SlotNumber: 1, Level: 5}},
		},
		WeaponAbilities: map[string][]store.WeaponAbilityState{
			"w": {{SlotNumber: 1, Level: 6}},
			"x": {{SlotNumber: 1, Level: 2}},
		},
		Login: store.UserLoginState{TotalLoginCount: 40},
	}

	tests := []struct {
		name       string
		reevaluate bool
		mission    servedMission
		wantStatus int32
		wantValue  int32
	}{
		{"state read", true, grantMission(1, model.MissionClearConditionTypeUserLevel, 10, nil), inProgress, 7},
		{"state read keeps the total login count", true, grantMission(1, model.MissionClearConditionTypeUserLoginByCount, 50, nil), inProgress, 40},
		{"quest clears of the target", true, grantMission(1, model.MissionClearConditionTypeQuestClearByCount, 10, &target{Ids: []int32{1, 2}}), inProgress, 7},
		{"quest clears of all quests", true, grantMission(1, model.MissionClearConditionTypeQuestClearByCount, 100, nil), inProgress, 17},
		{"quest clears are capped at the requirement and clear the mission", true, grantMission(1, model.MissionClearConditionTypeQuestClearByCount, 5, &target{Ids: []int32{2, 3}}), clear, 5},
		{"first login day clears a one day mission", true, grantMission(1, model.MissionClearConditionTypeUserLoginByCountFromUnlock, 1, nil), clear, 1},
		{"first login day counts as one", true, grantMission(1, model.MissionClearConditionTypeUserLoginByCountFromUnlock, 3, nil), inProgress, 1},
		{"costume level takes the highest", true, grantMission(1, model.MissionClearConditionTypeCostumeMaxLevel, 40, nil), inProgress, 30},
		{"costume level within the target", true, grantMission(1, model.MissionClearConditionTypeCostumeMaxLevel, 40, &target{Ids: []int32{100}}), inProgress, 12},
		{"costume level reaching the requirement clears", true, grantMission(1, model.MissionClearConditionTypeCostumeMaxLevel, 20, nil), clear, 20},
		{"costume skill level", true, grantMission(1, model.MissionClearConditionTypeCostumeSkillMaxLevel, 15, nil), inProgress, 9},
		{"costume ability level takes the best slot", true, grantMission(1, model.MissionClearConditionTypeCostumeAbilityMaxLevel, 3, nil), inProgress, 2},
		{"weapon level takes the highest", true, grantMission(1, model.MissionClearConditionTypeWeaponMaxLevel, 90, nil), inProgress, 60},
		{"weapon skill level takes the best slot", true, grantMission(1, model.MissionClearConditionTypeWeaponSkillMaxLevel, 15, nil), inProgress, 8},
		{"weapon ability level", true, grantMission(1, model.MissionClearConditionTypeWeaponAbilityMaxLevel, 15, nil), inProgress, 6},
		{"weapon level within the target", true, grantMission(1, model.MissionClearConditionTypeWeaponMaxLevel, 90, &target{Ids: []int32{200}}), inProgress, 25},
		{"flag off leaves a state read at zero", false, grantMission(1, model.MissionClearConditionTypeUserLevel, 10, nil), inProgress, 0},
		{"flag off leaves quest clears at zero", false, grantMission(1, model.MissionClearConditionTypeQuestClearByCount, 10, nil), inProgress, 0},
		{"flag off leaves login at zero", false, grantMission(1, model.MissionClearConditionTypeUserLoginByCountFromUnlock, 1, nil), inProgress, 0},
		{"flag off leaves levels at zero", false, grantMission(1, model.MissionClearConditionTypeCostumeMaxLevel, 20, nil), inProgress, 0},
		{"source without a value at grant gets nothing", true, grantMission(1, model.MissionClearConditionTypePvpFinishByCount, 5, nil), inProgress, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			catalog := grantCatalog(tt.reevaluate, tt.mission)
			state := store.CloneUserState(*user)
			state.Missions = map[int32]store.UserMissionState{}

			catalog.Grant(&state, grantGroupId, grantTime)

			row, exists := state.Missions[1]
			if !exists {
				t.Fatal("no row granted")
			}
			if row.MissionProgressStatusType != tt.wantStatus || row.ProgressValue != tt.wantValue {
				t.Fatalf("row status %d value %d, want status %d value %d", row.MissionProgressStatusType, row.ProgressValue, tt.wantStatus, tt.wantValue)
			}
		})
	}
}

func TestEvaluateInTheGrantUpdateKeepsTheGrantValue(t *testing.T) {
	catalog := grantCatalog(true,
		grantMission(1, model.MissionClearConditionTypeQuestClearByCount, 10, nil),
		grantMission(2, model.MissionClearConditionTypeUserLoginByCountFromUnlock, 5, nil),
		grantMission(3, model.MissionClearConditionTypeCostumeMaxLevel, 50, nil),
		grantMission(4, model.MissionClearConditionTypeUserLevel, 20, nil),
	)

	before := &store.UserState{
		Status:   store.UserStatusState{Level: 7},
		Quests:   map[int32]store.UserQuestState{1: {ClearCount: 6}},
		Costumes: map[string]store.CostumeState{"a": {CostumeId: 100, Level: 30}},
		Missions: map[int32]store.UserMissionState{},
	}
	after := &store.UserState{Status: before.Status, Quests: before.Quests, Costumes: before.Costumes, Missions: map[int32]store.UserMissionState{}}

	catalog.Grant(after, grantGroupId, grantTime)
	catalog.Evaluate(before, after, grantTime)

	for id, want := range map[int32]int32{1: 6, 2: 1, 3: 30, 4: 7} {
		if got := after.Missions[id].ProgressValue; got != want {
			t.Fatalf("mission %d progress after the grant update = %d, want %d", id, got, want)
		}
	}

	next := store.CloneUserState(*after)
	next.Quests = map[int32]store.UserQuestState{1: {ClearCount: 8}}
	next.Costumes = map[string]store.CostumeState{"a": {CostumeId: 100, Level: 30}, "b": {CostumeId: 101, Level: 20}}
	next.Login.TotalLoginCount = 1
	next.Status.Level = 9

	catalog.Evaluate(after, &next, grantTime)

	for id, want := range map[int32]int32{1: 8, 2: 2, 3: 30, 4: 9} {
		if got := next.Missions[id].ProgressValue; got != want {
			t.Fatalf("mission %d progress after later play = %d, want %d", id, got, want)
		}
	}

	raised := store.CloneUserState(next)
	raised.Costumes = map[string]store.CostumeState{"a": {CostumeId: 100, Level: 30}, "b": {CostumeId: 101, Level: 44}}

	catalog.Evaluate(&next, &raised, grantTime)

	if got := raised.Missions[3].ProgressValue; got != 44 {
		t.Fatalf("costume level progress after a rise = %d, want 44", got)
	}
}

func TestRaisedLevelsAfterTheGrant(t *testing.T) {
	catalog := grantCatalog(true,
		grantMission(1, model.MissionClearConditionTypeCostumeSkillMaxLevel, 10, nil),
		grantMission(2, model.MissionClearConditionTypeCostumeAbilityMaxLevel, 3, nil),
		grantMission(3, model.MissionClearConditionTypeWeaponSkillMaxLevel, 10, nil),
		grantMission(4, model.MissionClearConditionTypeWeaponAbilityMaxLevel, 10, nil),
	)

	before := &store.UserState{
		Costumes:            map[string]store.CostumeState{"a": {CostumeId: 100, LimitBreakCount: 1}},
		CostumeActiveSkills: map[string]store.CostumeActiveSkillState{"a": {Level: 2}},
		Weapons:             map[string]store.WeaponState{"w": {WeaponId: 200}},
		WeaponSkills:        map[string][]store.WeaponSkillState{"w": {{SlotNumber: 1, Level: 2}}},
		WeaponAbilities:     map[string][]store.WeaponAbilityState{"w": {{SlotNumber: 1, Level: 2}}},
		Missions:            map[int32]store.UserMissionState{},
	}
	catalog.Grant(before, grantGroupId, grantTime)

	after := store.CloneUserState(*before)
	after.Costumes = map[string]store.CostumeState{"a": {CostumeId: 100, LimitBreakCount: 3}}
	after.CostumeActiveSkills = map[string]store.CostumeActiveSkillState{"a": {Level: 5}}
	after.WeaponSkills = map[string][]store.WeaponSkillState{"w": {{SlotNumber: 1, Level: 7}}}
	after.WeaponAbilities = map[string][]store.WeaponAbilityState{"w": {{SlotNumber: 1, Level: 4}}}

	catalog.Evaluate(before, &after, grantTime)

	for id, want := range map[int32]int32{1: 5, 2: 3, 3: 7, 4: 4} {
		if got := after.Missions[id].ProgressValue; got != want {
			t.Fatalf("mission %d progress = %d, want %d", id, got, want)
		}
	}
}
