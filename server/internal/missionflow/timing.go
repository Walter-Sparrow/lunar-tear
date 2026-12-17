package missionflow

import (
	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

type timing struct {
	termStartMillis int64
	daily           bool
}

func (t timing) stale(row store.UserMissionState, nowMillis int64) bool {
	if row.StartDatetime < t.termStartMillis {
		return true
	}

	return t.daily && row.StartDatetime < gametime.StartOfDayMillisAt(nowMillis)
}

// Only pass terms are re-dated to run again; real saves hold event rows that start hours before their term.
func newTiming(category model.MissionCategoryType, termStartMillis int64) timing {
	t := timing{daily: isDaily(category)}
	if isMissionPass(category) {
		t.termStartMillis = termStartMillis
	}

	return t
}

func isMissionPass(category model.MissionCategoryType) bool {
	return category == model.MissionCategoryTypeMissionPassDaily || category == model.MissionCategoryTypeMissionPassSpecial
}

func isDaily(category model.MissionCategoryType) bool {
	return category == model.MissionCategoryTypeDaily || category == model.MissionCategoryTypeMissionPassDaily
}

func isServedCategory(category model.MissionCategoryType) bool {
	switch category {
	case model.MissionCategoryTypeDaily,
		model.MissionCategoryTypeChallenge,
		model.MissionCategoryTypeWebviewMission,
		model.MissionCategoryTypeSpecial,
		model.MissionCategoryTypeMissionPassDaily,
		model.MissionCategoryTypeMissionPassSpecial,
		model.MissionCategoryTypeComplete,
		model.MissionCategoryTypeShopPurchase,
		model.MissionCategoryTypeEvaluate:
		return true
	}

	return false
}

func observeDailiesCleared(v *updateView, m *servedMission) (int32, bool) {
	var others int
	for _, index := range v.cat.groupMembers[groupTerm{m.groupId, m.termId}] {
		other := &v.cat.missions[index]
		if other.id == m.id || other.source.obtainFor != nil {
			continue
		}
		if v.nowMillis < other.startMillis || v.nowMillis >= other.endMillis || !other.unlock.satisfied(v.user) {
			continue
		}

		others++

		row, exists := v.user.Missions[other.id]
		if !exists || other.timing.stale(row, v.nowMillis) || row.MissionProgressStatusType < int32(model.MissionProgressStatusTypeClear) {
			return 0, false
		}
	}

	return m.required, others > 0
}
