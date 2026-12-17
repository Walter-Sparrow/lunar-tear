package missionflow

import (
	"math"
	"slices"
	"strings"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

func observePvpStreakStep(v *updateView, _ *target) (int32, bool) {
	if !pvpConcluded(v) {
		return 0, false
	}
	if pvpWon(v) {
		return 1, true
	}

	return 0, true
}

func highestObserved(levelById map[int32]int32, t *target) (int32, bool) {
	var best int32
	if t == nil {
		for _, level := range levelById {
			best = max(best, level)
		}

		return best, best > 0
	}

	for _, id := range t.Ids {
		best = max(best, levelById[id])
	}

	return best, best > 0
}

func observeExploreRunScore(v *updateView, t *target) (int32, bool) {
	run := v.user.LatestExploreRun
	if run.FinishDatetime == v.before.LatestExploreRun.FinishDatetime || (t != nil && !v.cat.exploreInGroupOf(run.ExploreId, t)) {
		return 0, false
	}

	return run.Score, true
}

func observeMessageWord(v *updateView, t *target) (int32, bool) {
	message := strings.ToLower(v.user.Profile.Message)
	for _, word := range t.Words {
		if word != "" && strings.Contains(message, strings.ToLower(word)) {
			return 1, true
		}
	}

	return 0, false
}

func observeRhythmTaps(v *updateView, t *target) (int32, bool) {
	report := v.user.LatestRhythmReport
	if report.ReportDatetime == v.before.LatestRhythmReport.ReportDatetime || !t.contains(report.QuestId) {
		return 0, false
	}

	return report.TapCount, true
}

func observePvpRank(v *updateView, m *servedMission) (int32, bool) {
	rank := v.user.PvpStatus.LatestMatchRank
	if !pvpConcluded(v) || rank <= 0 || rank > m.required {
		return 0, false
	}

	return m.required, true
}

func observeChallengesCleared(v *updateView, _ *servedMission) (int32, bool) {
	var cleared int32
	for missionId := range v.cat.challengeMissionIds {
		row, exists := v.user.Missions[missionId]
		if exists && row.MissionProgressStatusType >= int32(model.MissionProgressStatusTypeClear) && !v.cat.timings[missionId].stale(row, v.nowMillis) {
			cleared++
		}
	}

	return cleared, true
}

func observeBigHuntRunScore(v *updateView, t *target) (int32, bool) {
	run, finished := v.finishedBigHuntRun()
	if !finished || !t.contains(run.BigHuntBossId) {
		return 0, false
	}
	if t.hasRule(model.MissionTargetRuleBossScoreWithLoadout) && !v.bigHuntLoadoutHolds(t.Loadout) {
		return 0, false
	}

	return int32(min(run.Score, math.MaxInt32)), true
}

// The battle detail is saved before the finish request and cleared by it, so only the prior state still holds it.
func (v *updateView) bigHuntLoadoutHolds(t *target) bool {
	infos := v.before.BigHuntBattleDetail.CostumeBattleInfo

	for _, id := range t.Ids {
		if !slices.ContainsFunc(infos, func(info store.BigHuntCostumeBattleInfo) bool { return v.cat.loadoutIdOf(info.CostumeId, t) == id }) {
			return false
		}
	}

	return true
}

func (v *updateView) finishedBigHuntRun() (store.BigHuntRun, bool) {
	run := v.user.LatestBigHuntRun

	return run, run.FinishDatetime != v.before.LatestBigHuntRun.FinishDatetime
}

func (c *Catalog) exploreInGroupOf(exploreId int32, t *target) bool {
	group, known := c.exploreGroups[exploreId]
	if !known {
		return false
	}

	for _, id := range t.Ids {
		if c.exploreGroups[id] == group {
			return true
		}
	}

	return false
}
