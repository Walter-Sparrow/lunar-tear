package masterdata

import (
	"reflect"
	"testing"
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
