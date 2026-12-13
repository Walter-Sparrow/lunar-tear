package missionflow

import (
	"slices"
	"testing"
	"time"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

func claimCatalog() *Catalog {
	return &Catalog{
		rewardIds: map[int32]int32{1: 10, 2: 11, 3: 10, 4: 12, 5: 10, 6: 10},
		rewards: map[int32][]masterdata.EntityMMissionReward{
			10: {{MissionRewardId: 10, PossessionType: 5, PossessionId: 1, Count: 2}, {MissionRewardId: 10, PossessionType: 6, PossessionId: 3, Count: 1}},
			11: {{MissionRewardId: 11, PossessionType: 2, PossessionId: 9, Count: 1}},
			12: {{MissionRewardId: 12, PossessionType: 5, PossessionId: 1, Count: 1}, {MissionRewardId: 12, PossessionType: int32(model.PossessionTypeMissionPassPoint), PossessionId: 0, Count: 10}},
		},
	}
}

func claimUser(statuses map[int32]model.MissionProgressStatusType) *store.UserState {
	user := &store.UserState{Missions: map[int32]store.UserMissionState{}}
	for id, status := range statuses {
		user.Missions[id] = store.UserMissionState{MissionId: id, MissionProgressStatusType: int32(status)}
	}

	return user
}

func TestPlanClaims(t *testing.T) {
	clear := model.MissionProgressStatusTypeClear

	tests := []struct {
		name     string
		statuses map[int32]model.MissionProgressStatusType
		ids      []int32
		want     []int32
	}{
		{"single clear", map[int32]model.MissionProgressStatusType{1: clear}, []int32{1}, []int32{1}},
		{"request order", map[int32]model.MissionProgressStatusType{1: clear, 2: clear}, []int32{2, 1}, []int32{2, 1}},
		{"empty", map[int32]model.MissionProgressStatusType{1: clear}, nil, []int32{}},
		{"nothing claimable", map[int32]model.MissionProgressStatusType{1: model.MissionProgressStatusTypeInProgress, 3: model.MissionProgressStatusTypeRewardReceived}, []int32{1, 3, 2, 99}, []int32{}},
		{"repeated clear id", map[int32]model.MissionProgressStatusType{1: clear}, []int32{1, 1, 1}, []int32{1}},
		{"mixed batch", map[int32]model.MissionProgressStatusType{
			1: clear,
			2: model.MissionProgressStatusTypeInProgress,
			3: model.MissionProgressStatusTypeRewardReceived,
			4: clear,
			5: clear,
		}, []int32{2, 1, 3, 6, 99, 4, 1, 5}, []int32{1, 5}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			claims := claimCatalog().PlanClaims(claimUser(tt.statuses), tt.ids, time.UnixMilli(1000))

			got := make([]int32, 0, len(claims))
			for _, claim := range claims {
				got = append(got, claim.MissionId)
			}
			if !slices.Equal(got, tt.want) {
				t.Fatalf("claims = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPlanClaimsRewards(t *testing.T) {
	user := claimUser(map[int32]model.MissionProgressStatusType{1: model.MissionProgressStatusTypeClear, 2: model.MissionProgressStatusTypeClear})

	claims := claimCatalog().PlanClaims(user, []int32{2, 1}, time.UnixMilli(1000))
	if len(claims) != 2 || claims[0].MissionId != 2 || len(claims[0].Rewards) != 1 || claims[1].MissionId != 1 || len(claims[1].Rewards) != 2 {
		t.Fatalf("claims = %+v", claims)
	}
}

func TestMarkReceived(t *testing.T) {
	user := &store.UserState{Missions: map[int32]store.UserMissionState{
		1: {MissionId: 1, StartDatetime: 7, ProgressValue: 50, MissionProgressStatusType: int32(model.MissionProgressStatusTypeClear), ClearDatetime: 9},
	}}

	MarkReceived(user, 1, time.UnixMilli(100))

	row := user.Missions[1]
	if row.MissionProgressStatusType != int32(model.MissionProgressStatusTypeRewardReceived) || row.ProgressValue != 50 || row.StartDatetime != 7 || row.ClearDatetime != 0 || row.LatestVersion != 100 {
		t.Fatalf("row = %+v", row)
	}
}
