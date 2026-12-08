package pvp

import (
	"slices"
	"testing"
	"time"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
)

func reward(id, count int32) masterdata.EntityMPvpReward {
	return masterdata.EntityMPvpReward{PvpRewardId: id, PossessionType: int32(model.PossessionTypeConsumableItem), PossessionId: 4, Count: count}
}

func TestGradeRewards(t *testing.T) {
	catalog := &masterdata.PvpCatalog{
		GradesByGroup: map[int32][]masterdata.EntityMPvpGradeGroup{
			2: {{PvpGradeId: 1, NecessaryPvpPoint: 0}, {PvpGradeId: 2, NecessaryPvpPoint: 1000, PvpGradeWeeklyRewardGroupId: 27}},
		},
		WeeklyGradeRewards:      map[int32][]masterdata.EntityMPvpReward{27: {reward(111, 20), reward(112, 1)}},
		OneMatchRewardIdByGroup: map[int32]int32{6: 2},
		OneMatchRewards:         map[int32][]masterdata.EntityMPvpReward{2: {reward(20, 2)}},
	}

	if got, ok := WeeklyGradeRewards(catalog, 2, 999); ok || len(got.Rewards) != 0 {
		t.Errorf("a grade without a reward group gave %+v", got)
	}
	if got, ok := WeeklyGradeRewards(catalog, 2, 1000); !ok || got.RewardGroupId != 27 || len(got.Rewards) != 2 {
		t.Errorf("WeeklyGradeRewards = %+v, %v, want group 27 with two rows", got, ok)
	}

	if got, ok := OneMatchRewardFor(catalog, masterdata.EntityMPvpGradeGroup{PvpGradeOneMatchRewardGroupId: 6}); !ok || got.RewardId != 2 {
		t.Errorf("OneMatchRewardFor = %+v, %v, want reward 2", got, ok)
	}
	if _, ok := OneMatchRewardFor(catalog, masterdata.EntityMPvpGradeGroup{}); ok {
		t.Error("a grade without a reward group gave a reward")
	}
}

func TestRankRewards(t *testing.T) {
	buckets := func(limits ...int32) ([]masterdata.PvpRankBucket, map[int32][]masterdata.EntityMPvpReward) {
		out := make([]masterdata.PvpRankBucket, len(limits))
		rewards := map[int32][]masterdata.EntityMPvpReward{}
		for i, limit := range limits {
			out[i] = masterdata.PvpRankBucket{RankLowerLimit: limit, RewardGroupId: int32(i + 1)}
			rewards[int32(i+1)] = []masterdata.EntityMPvpReward{reward(int32(i+1), 1)}
		}

		return out, rewards
	}
	weeklyBuckets, weeklyRewards := buckets(1, 101, 201)
	seasonBuckets, seasonRewards := buckets(1, 2, 4, 11)
	catalog := &masterdata.PvpCatalog{
		WeeklyRankBuckets:     map[int32][]masterdata.PvpRankBucket{1: weeklyBuckets},
		WeeklyRankRewards:     weeklyRewards,
		SeasonRankBuckets:     map[int32][]masterdata.PvpRankBucket{4: seasonBuckets},
		SeasonRankRewards:     seasonRewards,
		WeeklyRankGiftTextIds: map[masterdata.RankRange]int32{{From: 1, To: 100}: 3101},
		SeasonRankGiftTextIds: map[masterdata.RankRange]int32{{From: 4, To: 10}: 3004},
	}
	row := masterdata.EntityMPvpSeason{PvpWeeklyRankRewardRankGroupId: 1, PvpSeasonRankRewardRankGroupId: 4}

	tests := []struct {
		name         string
		weekly       bool
		season       masterdata.EntityMPvpSeason
		rank         int32
		wantPosition int32
		wantGiftText model.GiftTextId
	}{
		{"rank 0", true, row, 0, 0, 0},
		{"weekly last rank of a bucket", true, row, 100, 1, 3101},
		{"weekly next bucket start", true, row, 101, 2, model.GiftTextIdArenaRanking},
		{"weekly far beyond the last limit", true, row, 999999, 3, model.GiftTextIdArenaRanking},
		{"weekly without a rank group", true, masterdata.EntityMPvpSeason{}, 5, 0, 0},
		{"season single-rank bucket", false, row, 2, 2, model.GiftTextIdArenaRanking},
		{"season wide bucket with a text", false, row, 7, 3, 3004},
		{"season open-ended bucket", false, row, 12000, 4, model.GiftTextIdArenaRanking},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rankReward := SeasonRankReward
			if tt.weekly {
				rankReward = WeeklyRankReward
			}

			got, ok := rankReward(catalog, tt.season, tt.rank)
			if ok != (tt.wantPosition != 0) || got.Position != tt.wantPosition || (ok && got.GiftTextId != tt.wantGiftText) {
				t.Errorf("position %d, gift text %d, %v, want %d, %d", got.Position, got.GiftTextId, ok, tt.wantPosition, tt.wantGiftText)
			}
		})
	}
}

func TestParseRankGiftText(t *testing.T) {
	tests := []struct {
		text string
		want masterdata.RankGiftText
		ok   bool
	}{
		{"Earned for achieving Arena Rank 4-10", masterdata.RankGiftText{Range: masterdata.RankRange{From: 4, To: 10}}, true},
		{"Earned for achieving Arena Weekly Rank 3001 or lower", masterdata.RankGiftText{Weekly: true, Range: masterdata.RankRange{From: 3001}}, true},
		{"Earned for achieving Tower Rank 1", masterdata.RankGiftText{}, false},
	}
	for _, tt := range tests {
		if got, ok := masterdata.ParseRankGiftText(tt.text); ok != tt.ok || got != tt.want {
			t.Errorf("ParseRankGiftText(%q) = %+v, %v, want %+v, %v", tt.text, got, ok, tt.want, tt.ok)
		}
	}
}

var gateBase = ms(2026, time.June, 1, 8)

func gateWeek(i int64) int64 { return gateBase + i*WeekMillis }

func gateSeasons() []masterdata.EntityMPvpSeason {
	endsMidWeek3 := gateWeek(3) + WeekMillis/2

	return []masterdata.EntityMPvpSeason{
		season(1, gateWeek(0)-WeekMillis, endsMidWeek3),
		season(2, endsMidWeek3+1, gateWeek(100)),
	}
}

func TestHasRewardsToClaim(t *testing.T) {
	week0 := WeeklyResult{WeeklyVersion: gateWeek(0), SeasonId: 1}
	week1 := WeeklyResult{WeeklyVersion: gateWeek(1), SeasonId: 1}
	season2Week := WeeklyResult{WeeklyVersion: gateWeek(4), SeasonId: 2}

	tests := []struct {
		name         string
		statusExists bool
		weekly       []WeeklyResult
		markers      ClaimMarkers
		now          int64
		want         bool
	}{
		{"no status row", false, []WeeklyResult{week0}, ClaimMarkers{}, gateWeek(2), false},
		{"only a running week", true, []WeeklyResult{week0}, ClaimMarkers{}, gateWeek(0) + WeekMillis - 1, false},
		{"a finished week behind the marker", true, []WeeklyResult{week0}, ClaimMarkers{}, gateWeek(1), true},
		{"the running week is ignored once the finished one is claimed", true, []WeeklyResult{week0, week1}, ClaimMarkers{WeeklyVersion: gateWeek(0), SeasonId: 1}, gateWeek(1) + WeekMillis/2, false},
		{"the season marker is behind an ended season", true, []WeeklyResult{week1}, ClaimMarkers{WeeklyVersion: gateWeek(1)}, gateWeek(5), true},
		{"the season marker is behind a running season", true, []WeeklyResult{season2Week}, ClaimMarkers{WeeklyVersion: gateWeek(4)}, gateWeek(5), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := HasRewardsToClaim(tt.statusExists, tt.weekly, tt.markers, gateSeasons(), tt.now); got != tt.want {
				t.Errorf("HasRewardsToClaim = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPlanClaimSilencesTheGate(t *testing.T) {
	row := func(week int64, seasonId int32) WeeklyResult {
		return WeeklyResult{WeeklyVersion: gateWeek(week), SeasonId: seasonId}
	}

	tests := []struct {
		name      string
		weekly    []WeeklyResult
		markers   ClaimMarkers
		now       int64
		wantGrant []int64
	}{
		{"several unclaimed weeks", []WeeklyResult{row(0, 1), row(1, 1), row(2, 1)}, ClaimMarkers{WeeklyVersion: gateWeek(0), SeasonId: 1}, gateWeek(3), []int64{gateWeek(1), gateWeek(2)}},
		{"a running week is not granted", []WeeklyResult{row(0, 1), row(1, 1)}, ClaimMarkers{}, gateWeek(1) + WeekMillis/2, []int64{gateWeek(0)}},
		{"nothing to claim", []WeeklyResult{row(0, 1)}, ClaimMarkers{WeeklyVersion: gateWeek(0), SeasonId: 1}, gateWeek(2), nil},
		{"the season ended in a week the player fought", []WeeklyResult{row(3, 1)}, ClaimMarkers{}, gateWeek(4) + 1, []int64{gateWeek(3)}},
		{"a new season after an ended one", []WeeklyResult{row(2, 1), row(4, 2)}, ClaimMarkers{WeeklyVersion: gateWeek(2), SeasonId: 1}, gateWeek(5) + 1, []int64{gateWeek(4)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan := PlanClaim(tt.weekly, tt.markers, gateSeasons(), tt.now)

			var grant []int64
			for _, granted := range plan.Grant {
				grant = append(grant, granted.WeeklyVersion)
			}
			if !slices.Equal(grant, tt.wantGrant) {
				t.Errorf("grant = %v, want %v", grant, tt.wantGrant)
			}
			if HasRewardsToClaim(true, tt.weekly, plan.Markers, gateSeasons(), tt.now) {
				t.Error("the gate is still open after the claim")
			}
		})
	}
}
