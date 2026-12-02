package pvp

import (
	"testing"
	"time"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
)

func reward(id, count int32) masterdata.EntityMPvpReward {
	return masterdata.EntityMPvpReward{
		PvpRewardId:    id,
		PossessionType: int32(model.PossessionTypeConsumableItem),
		PossessionId:   4,
		Count:          count,
	}
}

func oneMatchCatalog() *masterdata.PvpCatalog {
	catalog := &masterdata.PvpCatalog{
		OneMatchRewardIdByGroup: map[int32]int32{},
		OneMatchRewards:         map[int32][]masterdata.EntityMPvpReward{},
	}
	for grade := int32(1); grade <= 25; grade++ {
		rewardId := grade - 8
		switch {
		case grade <= 5:
			rewardId = 1
		case grade <= 10:
			rewardId = 2
		}
		catalog.OneMatchRewardIdByGroup[grade] = rewardId
		catalog.OneMatchRewards[rewardId] = []masterdata.EntityMPvpReward{reward(rewardId*10, rewardId), reward(rewardId*10+1, rewardId)}
	}

	return catalog
}

func TestOneMatchRewardFor(t *testing.T) {
	catalog := oneMatchCatalog()

	tests := []struct {
		name        string
		rewardGroup int32
		wantId      int32
	}{
		{"first grade", 1, 1},
		{"last grade of the first tier", 5, 1},
		{"first grade of the second tier", 6, 2},
		{"last grade of the second tier", 10, 2},
		{"first grade of the offset tier", 11, 3},
		{"top grade", 25, 17},
		{"grade without a reward group", 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := OneMatchRewardFor(catalog, masterdata.EntityMPvpGradeGroup{PvpGradeOneMatchRewardGroupId: tt.rewardGroup})
			if ok != (tt.wantId != 0) || got.RewardId != tt.wantId {
				t.Fatalf("OneMatchRewardFor = %d, %v, want %d", got.RewardId, ok, tt.wantId)
			}
			if ok && (len(got.Rewards) != 2 || got.Rewards[0].Count != tt.wantId) {
				t.Errorf("rewards = %+v, want the two rows of reward %d", got.Rewards, tt.wantId)
			}
		})
	}
}

func TestWeeklyGradeRewards(t *testing.T) {
	catalog := &masterdata.PvpCatalog{
		GradesByGroup: map[int32][]masterdata.EntityMPvpGradeGroup{
			2: {
				{PvpGradeId: 1, NecessaryPvpPoint: 0, PvpGradeWeeklyRewardGroupId: 0},
				{PvpGradeId: 2, NecessaryPvpPoint: 1000, PvpGradeWeeklyRewardGroupId: 27},
			},
		},
		WeeklyGradeRewards: map[int32][]masterdata.EntityMPvpReward{
			27: {reward(111, 20), reward(112, 1)},
		},
	}

	tests := []struct {
		name   string
		points int32
		want   int
	}{
		{"grade without a reward group", 999, 0},
		{"grade with a reward group", 1000, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := WeeklyGradeRewards(catalog, 2, tt.points)
			if len(got.Rewards) != tt.want || ok != (tt.want != 0) {
				t.Errorf("WeeklyGradeRewards = %d rows, %v, want %d", len(got.Rewards), ok, tt.want)
			}
			if ok && got.RewardGroupId != 27 {
				t.Errorf("reward group = %d, want 27", got.RewardGroupId)
			}
		})
	}
}

func rankCatalog(limits []int32) ([]masterdata.PvpRankBucket, map[int32][]masterdata.EntityMPvpReward) {
	buckets := make([]masterdata.PvpRankBucket, len(limits))
	rewards := map[int32][]masterdata.EntityMPvpReward{}
	for i, limit := range limits {
		groupId := int32(i + 1)
		buckets[i] = masterdata.PvpRankBucket{RankLowerLimit: limit, RewardGroupId: groupId}
		rewards[groupId] = []masterdata.EntityMPvpReward{reward(groupId, groupId)}
	}

	return buckets, rewards
}

func TestRankRewards(t *testing.T) {
	weeklyBuckets, weeklyRewards := rankCatalog([]int32{1, 101, 201, 301, 401, 501, 1001, 1501, 2001, 3001})
	seasonBuckets, seasonRewards := rankCatalog([]int32{1, 2, 3, 4, 11, 51, 101, 501, 1001, 5001, 10001, 20001, 30001, 50001})
	catalog := &masterdata.PvpCatalog{
		WeeklyRankBuckets: map[int32][]masterdata.PvpRankBucket{1: weeklyBuckets},
		WeeklyRankRewards: weeklyRewards,
		SeasonRankBuckets: map[int32][]masterdata.PvpRankBucket{4: seasonBuckets},
		SeasonRankRewards: seasonRewards,
	}
	row := masterdata.EntityMPvpSeason{PvpWeeklyRankRewardRankGroupId: 1, PvpSeasonRankRewardRankGroupId: 4}
	noGroups := masterdata.EntityMPvpSeason{}

	tests := []struct {
		name         string
		weekly       bool
		season       masterdata.EntityMPvpSeason
		rank         int32
		wantPosition int32
	}{
		{"weekly rank 0", true, row, 0, 0},
		{"weekly first bucket start", true, row, 1, 1},
		{"weekly last rank of a bucket", true, row, 100, 1},
		{"weekly next bucket start", true, row, 101, 2},
		{"weekly last bucket start", true, row, 3001, 10},
		{"weekly far beyond the last limit", true, row, 999999, 10},
		{"weekly without a rank group", true, noGroups, 5, 0},
		{"season rank 0", false, row, 0, 0},
		{"season rank 1", false, row, 1, 1},
		{"season single-rank bucket", false, row, 3, 3},
		{"season last rank before a wide bucket", false, row, 10, 4},
		{"season wide bucket start", false, row, 11, 5},
		{"season last bucket start", false, row, 50001, 14},
		{"season without a rank group", false, noGroups, 5, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got RankReward
			var ok bool
			if tt.weekly {
				got, ok = WeeklyRankReward(catalog, tt.season, tt.rank)
			} else {
				got, ok = SeasonRankReward(catalog, tt.season, tt.rank)
			}

			if ok != (tt.wantPosition != 0) || got.Position != tt.wantPosition {
				t.Fatalf("position = %d, %v, want %d", got.Position, ok, tt.wantPosition)
			}
			if ok && (len(got.Rewards) != 1 || got.Rewards[0].Count != tt.wantPosition) {
				t.Errorf("rewards = %+v, want the rows of bucket %d", got.Rewards, tt.wantPosition)
			}
		})
	}
}

func TestParseRankGiftText(t *testing.T) {
	tests := []struct {
		name string
		text string
		want masterdata.RankGiftText
		ok   bool
	}{
		{"season single rank", "Earned for achieving Arena Rank 1", masterdata.RankGiftText{Range: masterdata.RankRange{From: 1, To: 1}}, true},
		{"season range", "Earned for achieving Arena Rank 4-10", masterdata.RankGiftText{Range: masterdata.RankRange{From: 4, To: 10}}, true},
		{"season open end", "Earned for achieving Arena Rank 50001 or lower", masterdata.RankGiftText{Range: masterdata.RankRange{From: 50001}}, true},
		{"weekly range", "Earned for achieving Arena Weekly Rank 1-100", masterdata.RankGiftText{Weekly: true, Range: masterdata.RankRange{From: 1, To: 100}}, true},
		{"weekly open end", "Earned for achieving Arena Weekly Rank 3001 or lower", masterdata.RankGiftText{Weekly: true, Range: masterdata.RankRange{From: 3001}}, true},
		{"weekly rewards text", "Earned from Arena weekly rewards.", masterdata.RankGiftText{}, false},
		{"unrelated text", "Earned for achieving Tower Rank 1", masterdata.RankGiftText{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := masterdata.ParseRankGiftText(tt.text)
			if ok != tt.ok || got != tt.want {
				t.Errorf("ParseRankGiftText = %+v, %v, want %+v, %v", got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestRankRewardGiftText(t *testing.T) {
	weeklyBuckets, weeklyRewards := rankCatalog([]int32{1, 101, 201})
	seasonBuckets, seasonRewards := rankCatalog([]int32{1, 2, 4, 11})
	catalog := &masterdata.PvpCatalog{
		WeeklyRankBuckets: map[int32][]masterdata.PvpRankBucket{1: weeklyBuckets},
		WeeklyRankRewards: weeklyRewards,
		SeasonRankBuckets: map[int32][]masterdata.PvpRankBucket{4: seasonBuckets},
		SeasonRankRewards: seasonRewards,
		WeeklyRankGiftTextIds: map[masterdata.RankRange]int32{
			{From: 1, To: 100}:   3101,
			{From: 101, To: 200}: 3102,
			{From: 201}:          3103,
		},
		SeasonRankGiftTextIds: map[masterdata.RankRange]int32{
			{From: 1, To: 1}:  3001,
			{From: 4, To: 10}: 3004,
			{From: 11}:        3005,
		},
	}
	row := masterdata.EntityMPvpSeason{PvpWeeklyRankRewardRankGroupId: 1, PvpSeasonRankRewardRankGroupId: 4}

	tests := []struct {
		name          string
		weekly        bool
		rank          int32
		wantGiftText  model.GiftTextId
		wantRewardGrp int32
	}{
		{"weekly first bucket", true, 50, 3101, 1},
		{"weekly middle bucket", true, 150, 3102, 2},
		{"weekly open-ended bucket", true, 5000, 3103, 3},
		{"season single-rank bucket", false, 1, 3001, 1},
		{"season range without a text falls back", false, 2, model.GiftTextIdArenaRanking, 2},
		{"season wide bucket", false, 7, 3004, 3},
		{"season open-ended bucket", false, 12000, 3005, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got RankReward
			if tt.weekly {
				got, _ = WeeklyRankReward(catalog, row, tt.rank)
			} else {
				got, _ = SeasonRankReward(catalog, row, tt.rank)
			}

			if got.GiftTextId != tt.wantGiftText || got.RewardGroupId != tt.wantRewardGrp {
				t.Errorf("gift text %d, reward group %d, want %d, %d", got.GiftTextId, got.RewardGroupId, tt.wantGiftText, tt.wantRewardGrp)
			}
		})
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
	afterWeek1 := gateWeek(1) + WeekMillis/2

	tests := []struct {
		name         string
		statusExists bool
		weekly       []WeeklyResult
		markers      ClaimMarkers
		now          int64
		want         bool
	}{
		{"no status row", false, []WeeklyResult{week0}, ClaimMarkers{}, gateWeek(2), false},
		{"no weekly rows", true, nil, ClaimMarkers{}, gateWeek(2), false},
		{"only a running week", true, []WeeklyResult{week0}, ClaimMarkers{}, gateWeek(0) + WeekMillis - 1, false},
		{"finished week behind the marker", true, []WeeklyResult{week0}, ClaimMarkers{}, gateWeek(1), true},
		{"running week is ignored, finished one is claimed", true, []WeeklyResult{week0, week1}, ClaimMarkers{WeeklyVersion: gateWeek(0), SeasonId: 1}, afterWeek1, false},
		{"unsorted rows use the newest", true, []WeeklyResult{week1, week0}, ClaimMarkers{WeeklyVersion: gateWeek(0), SeasonId: 1}, gateWeek(2), true},
		{"season marker behind an ended season", true, []WeeklyResult{week1}, ClaimMarkers{WeeklyVersion: gateWeek(1)}, gateWeek(5), true},
		{"season marker behind a running season", true, []WeeklyResult{season2Week}, ClaimMarkers{WeeklyVersion: gateWeek(4)}, gateWeek(5), false},
		{"unknown season", true, []WeeklyResult{{WeeklyVersion: gateWeek(0), SeasonId: 99}}, ClaimMarkers{WeeklyVersion: gateWeek(0)}, gateWeek(5), false},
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
		name        string
		weekly      []WeeklyResult
		markers     ClaimMarkers
		now         int64
		wantGrant   []int64
		wantMarkers ClaimMarkers
	}{
		{
			"first claim with one finished week",
			[]WeeklyResult{row(0, 1)}, ClaimMarkers{}, gateWeek(1) + 1,
			[]int64{gateWeek(0)}, ClaimMarkers{WeeklyVersion: gateWeek(0)},
		},
		{
			"several unclaimed weeks",
			[]WeeklyResult{row(0, 1), row(1, 1), row(2, 1)}, ClaimMarkers{WeeklyVersion: gateWeek(0), SeasonId: 1}, gateWeek(3),
			[]int64{gateWeek(1), gateWeek(2)}, ClaimMarkers{WeeklyVersion: gateWeek(2), SeasonId: 1},
		},
		{
			"running week on top of a finished one",
			[]WeeklyResult{row(0, 1), row(1, 1)}, ClaimMarkers{}, gateWeek(1) + WeekMillis/2,
			[]int64{gateWeek(0)}, ClaimMarkers{WeeklyVersion: gateWeek(0)},
		},
		{
			"nothing to claim",
			[]WeeklyResult{row(0, 1)}, ClaimMarkers{WeeklyVersion: gateWeek(0), SeasonId: 1}, gateWeek(2),
			nil, ClaimMarkers{WeeklyVersion: gateWeek(0), SeasonId: 1},
		},
		{
			"season ended in a week the player fought",
			[]WeeklyResult{row(3, 1)}, ClaimMarkers{}, gateWeek(4) + 1,
			[]int64{gateWeek(3)}, ClaimMarkers{WeeklyVersion: gateWeek(3), SeasonId: 1},
		},
		{
			"season ended while the newest row is from an earlier week of it",
			[]WeeklyResult{row(1, 1)}, ClaimMarkers{WeeklyVersion: gateWeek(1)}, gateWeek(8),
			nil, ClaimMarkers{WeeklyVersion: gateWeek(1), SeasonId: 1},
		},
		{
			"new season rows after an ended one",
			[]WeeklyResult{row(2, 1), row(4, 2)}, ClaimMarkers{WeeklyVersion: gateWeek(2), SeasonId: 1}, gateWeek(5) + 1,
			[]int64{gateWeek(4)}, ClaimMarkers{WeeklyVersion: gateWeek(4), SeasonId: 1},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			plan := PlanClaim(tt.weekly, tt.markers, gateSeasons(), tt.now)

			var grant []int64
			for _, row := range plan.Grant {
				grant = append(grant, row.WeeklyVersion)
			}
			if len(grant) != len(tt.wantGrant) {
				t.Fatalf("grant = %v, want %v", grant, tt.wantGrant)
			}
			for i := range grant {
				if grant[i] != tt.wantGrant[i] {
					t.Fatalf("grant = %v, want %v", grant, tt.wantGrant)
				}
			}
			if plan.Markers != tt.wantMarkers {
				t.Errorf("markers = %+v, want %+v", plan.Markers, tt.wantMarkers)
			}
			if HasRewardsToClaim(true, tt.weekly, plan.Markers, gateSeasons(), tt.now) {
				t.Error("gate still true after the claim")
			}
		})
	}
}
