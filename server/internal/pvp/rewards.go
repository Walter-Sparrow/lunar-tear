package pvp

import (
	"sort"

	"lunar-tear/server/internal/masterdata"
)

type OneMatchReward struct {
	RewardId int32
	Rewards  []masterdata.EntityMPvpReward
}

type RankReward struct {
	Position       int32
	RankLowerLimit int32
	Rewards        []masterdata.EntityMPvpReward
}

func OneMatchRewardFor(catalog *masterdata.PvpCatalog, grade masterdata.EntityMPvpGradeGroup) (OneMatchReward, bool) {
	rewardId, ok := catalog.OneMatchRewardIdByGroup[grade.PvpGradeOneMatchRewardGroupId]
	if !ok {
		return OneMatchReward{}, false
	}

	return OneMatchReward{RewardId: rewardId, Rewards: catalog.OneMatchRewards[rewardId]}, true
}

func WeeklyGradeRewards(catalog *masterdata.PvpCatalog, gradeGroupId int32, finalPoints int32) []masterdata.EntityMPvpReward {
	grade, ok := GradeFor(catalog, gradeGroupId, finalPoints)
	if !ok || grade.PvpGradeWeeklyRewardGroupId == 0 {
		return nil
	}

	return catalog.WeeklyGradeRewards[grade.PvpGradeWeeklyRewardGroupId]
}

func WeeklyRankReward(catalog *masterdata.PvpCatalog, season masterdata.EntityMPvpSeason, rank int32) (RankReward, bool) {
	return rankReward(catalog.WeeklyRankBuckets[season.PvpWeeklyRankRewardRankGroupId], catalog.WeeklyRankRewards, rank)
}

func SeasonRankReward(catalog *masterdata.PvpCatalog, season masterdata.EntityMPvpSeason, rank int32) (RankReward, bool) {
	return rankReward(catalog.SeasonRankBuckets[season.PvpSeasonRankRewardRankGroupId], catalog.SeasonRankRewards, rank)
}

func rankReward(buckets []masterdata.PvpRankBucket, rewardsByGroup map[int32][]masterdata.EntityMPvpReward, rank int32) (RankReward, bool) {
	if rank < 1 {
		return RankReward{}, false
	}

	position := -1
	for i, bucket := range buckets {
		if bucket.RankLowerLimit > rank {
			break
		}
		position = i
	}
	if position < 0 {
		return RankReward{}, false
	}

	bucket := buckets[position]

	return RankReward{
		Position:       int32(position + 1),
		RankLowerLimit: bucket.RankLowerLimit,
		Rewards:        rewardsByGroup[bucket.RewardGroupId],
	}, true
}

type WeeklyResult struct {
	WeeklyVersion int64
	SeasonId      int32
}

type ClaimMarkers struct {
	WeeklyVersion int64
	SeasonId      int32
}

type ClaimPlan struct {
	Grant   []WeeklyResult
	Markers ClaimMarkers
}

func HasRewardsToClaim(statusExists bool, weekly []WeeklyResult, markers ClaimMarkers, seasons []masterdata.EntityMPvpSeason, nowMillis int64) bool {
	if !statusExists || len(weekly) == 0 {
		return false
	}

	rows := sortedByVersion(weekly)
	eligible := rows[len(rows)-1]
	if nowMillis-eligible.WeeklyVersion < WeekMillis {
		if len(rows) == 1 {
			return false
		}
		eligible = rows[len(rows)-2]
	}

	if markers.WeeklyVersion != eligible.WeeklyVersion {
		return true
	}
	if markers.SeasonId == eligible.SeasonId {
		return false
	}

	return seasonEnded(seasons, eligible.SeasonId, nowMillis)
}

func PlanClaim(weekly []WeeklyResult, markers ClaimMarkers, seasons []masterdata.EntityMPvpSeason, nowMillis int64) ClaimPlan {
	plan := ClaimPlan{Markers: markers}

	var newestFinished *WeeklyResult
	rows := sortedByVersion(weekly)
	for i, row := range rows {
		if row.WeeklyVersion+WeekMillis > nowMillis {
			break
		}
		newestFinished = &rows[i]
		if row.WeeklyVersion > markers.WeeklyVersion {
			plan.Grant = append(plan.Grant, row)
			plan.Markers.WeeklyVersion = row.WeeklyVersion
		}
	}

	if newestFinished != nil && seasonEnded(seasons, newestFinished.SeasonId, nowMillis) {
		plan.Markers.SeasonId = newestFinished.SeasonId
	}

	return plan
}

func sortedByVersion(weekly []WeeklyResult) []WeeklyResult {
	rows := append([]WeeklyResult(nil), weekly...)
	sort.Slice(rows, func(i, j int) bool { return rows[i].WeeklyVersion < rows[j].WeeklyVersion })

	return rows
}

func seasonEnded(seasons []masterdata.EntityMPvpSeason, seasonId int32, nowMillis int64) bool {
	for _, season := range seasons {
		if season.PvpSeasonId == seasonId {
			return nowMillis > season.SeasonEndDatetime
		}
	}

	return false
}
