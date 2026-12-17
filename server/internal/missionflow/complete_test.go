package missionflow

import (
	"testing"
	"time"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

func TestObservePossessionsOwned(t *testing.T) {
	items := []possession{
		{model.PossessionTypeCostume, 100},
		{model.PossessionTypeCostume, 200},
		{model.PossessionTypeCostume, 300},
	}

	tests := []struct {
		name  string
		owned []int32
		want  int32
	}{
		{"none owned", nil, 0},
		{"some owned", []int32{100, 300}, 2},
		{"all owned", []int32{100, 200, 300}, 3},
		{"same costume owned twice counts once", []int32{100, 100}, 1},
		{"unlisted costume is ignored", []int32{999}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := &store.UserState{Costumes: map[string]store.CostumeState{}}
			for i, costumeId := range tt.owned {
				uuid := string(rune('a' + i))
				user.Costumes[uuid] = store.CostumeState{UserCostumeUuid: uuid, CostumeId: costumeId}
			}

			view := newUpdateView(user, user, &Catalog{}, 0)

			got, observed := observePossessionsOwned(view, &servedMission{possessions: items})
			if !observed || got != tt.want {
				t.Fatalf("got (%d, %v), want (%d, true)", got, observed, tt.want)
			}
		})
	}
}

func TestGroupPossessions(t *testing.T) {
	rows := []masterdata.EntityMCompleteMissionGroup{
		{MissionId: 1, PossessionType: int32(model.PossessionTypeCostume), PossessionId: 10},
		{MissionId: 2, PossessionType: int32(model.PossessionTypeCostume), PossessionId: 20},
		{MissionId: 1, PossessionType: int32(model.PossessionTypeCostume), PossessionId: 11},
	}

	got := groupPossessions(rows)

	if len(got[1]) != 2 || len(got[2]) != 1 {
		t.Fatalf("grouped = %v", got)
	}
	if len(got[3]) != 0 {
		t.Fatalf("mission without rows has items: %v", got[3])
	}
}

func TestEvaluateClearsCompleteMission(t *testing.T) {
	cat := &Catalog{missions: []servedMission{{
		id:            1,
		conditionType: model.MissionClearConditionTypePossessionComplete,
		required:      2,
		endMillis:     1 << 40,
		source:        conditionSources[model.MissionClearConditionTypePossessionComplete],
		possessions:   []possession{{model.PossessionTypeCostume, 100}, {model.PossessionTypeCostume, 200}},
	}}}

	user := &store.UserState{
		Missions: map[int32]store.UserMissionState{},
		Costumes: map[string]store.CostumeState{"a": {CostumeId: 100}, "b": {CostumeId: 200}},
	}

	cat.Evaluate(user, user, time.UnixMilli(1000))

	if got := user.Missions[1].MissionProgressStatusType; got != int32(model.MissionProgressStatusTypeClear) {
		t.Fatalf("status = %d", got)
	}
}

func TestIsServedCategory(t *testing.T) {
	tests := []struct {
		category model.MissionCategoryType
		want     bool
	}{
		{model.MissionCategoryTypeDaily, true},
		{model.MissionCategoryTypeChallenge, true},
		{model.MissionCategoryTypeSpecial, true},
		{model.MissionCategoryTypeMissionPassDaily, true},
		{model.MissionCategoryTypeMissionPassSpecial, true},
		{model.MissionCategoryTypeComplete, true},
		{model.MissionCategoryTypeEvaluate, true},
		{model.MissionCategoryTypeUnknown, false},
	}

	for _, tt := range tests {
		if got := isServedCategory(tt.category); got != tt.want {
			t.Errorf("isServedCategory(%d) = %v, want %v", tt.category, got, tt.want)
		}
	}
}
