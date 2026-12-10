package masterdata

import (
	"reflect"
	"testing"

	"lunar-tear/server/internal/store"
)

func TestCollectReachedTierRewards(t *testing.T) {
	c := &BigHuntCatalog{
		ScoreRewardThresholds: map[int32][]ScoreRewardThreshold{
			1: {
				{NecessaryScore: 0, BigHuntRewardGroupId: 10},
				{NecessaryScore: 2000, BigHuntRewardGroupId: 11},
				{NecessaryScore: 4000, BigHuntRewardGroupId: 12},
			},
		},
		RewardItems: map[int32][]RewardItem{
			10: {{PossessionType: 3, PossessionId: 1, Count: 1}},
			11: {{PossessionType: 3, PossessionId: 1, Count: 2}},
			12: {{PossessionType: 3, PossessionId: 1, Count: 3}},
		},
	}

	cases := []struct {
		name  string
		score int64
		want  []RewardItem
	}{
		{"no score", 0, nil},
		{"first tier", 1, c.RewardItems[10]},
		{"exact threshold", 2000, c.RewardItems[11]},
		{"between tiers", 3999, c.RewardItems[11]},
		{"above top tier", 9000, c.RewardItems[12]},
	}
	for _, tc := range cases {
		if got := c.CollectReachedTierRewards(1, tc.score); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
	if got := c.CollectReachedTierRewards(99, 5000); got != nil {
		t.Errorf("unknown group: got %v", got)
	}
}

func TestWeeklyAttributeRewardsUsesScheduleAtWeekStart(t *testing.T) {
	c := &BigHuntCatalog{
		WeeklyRewardSchedulesByAttr: map[int32][]ScoreRewardScheduleEntry{
			2: {
				{BigHuntScoreRewardGroupId: 21, StartDatetime: 5000},
				{BigHuntScoreRewardGroupId: 11, StartDatetime: 1000},
			},
		},
		ScoreRewardThresholds: map[int32][]ScoreRewardThreshold{
			11: {{NecessaryScore: 1, BigHuntRewardGroupId: 110}},
			21: {{NecessaryScore: 1, BigHuntRewardGroupId: 210}},
		},
		RewardItems: map[int32][]RewardItem{
			110: {{PossessionType: 3, PossessionId: 1, Count: 1}},
			210: {{PossessionType: 3, PossessionId: 1, Count: 9}},
		},
	}

	if got := c.WeeklyAttributeRewards(2, 4000, 10); !reflect.DeepEqual(got, c.RewardItems[110]) {
		t.Errorf("week before the schedule switch: got %v", got)
	}
	if got := c.WeeklyAttributeRewards(2, 5000, 10); !reflect.DeepEqual(got, c.RewardItems[210]) {
		t.Errorf("week at the schedule switch: got %v", got)
	}
	if got := c.WeeklyAttributeRewards(7, 5000, 10); got != nil {
		t.Errorf("attribute without schedule: got %v", got)
	}
}

func TestSumRewardItems(t *testing.T) {
	got := SumRewardItems([]RewardItem{
		{PossessionType: 3, PossessionId: 1, Count: 2},
		{PossessionType: 3, PossessionId: 2, Count: 1},
		{PossessionType: 3, PossessionId: 1, Count: 5},
		{PossessionType: 4, PossessionId: 1, Count: 1},
	})
	want := []RewardItem{
		{PossessionType: 3, PossessionId: 1, Count: 7},
		{PossessionType: 3, PossessionId: 2, Count: 1},
		{PossessionType: 4, PossessionId: 1, Count: 1},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestBigHuntWeeklyClaimable(t *testing.T) {
	statuses := map[int64]store.BigHuntWeeklyStatus{
		100: {IsReceivedWeeklyReward: false},
		200: {IsReceivedWeeklyReward: true},
	}

	cases := []struct {
		name    string
		version int64
		want    bool
	}{
		{"unreceived row", 100, true},
		{"received row", 200, false},
		{"missing row", 300, false},
	}
	for _, tc := range cases {
		if got := BigHuntWeeklyClaimable(statuses, tc.version); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}
