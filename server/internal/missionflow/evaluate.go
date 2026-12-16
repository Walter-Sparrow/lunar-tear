package missionflow

import (
	"time"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

func (c *Catalog) Evaluate(before, after *store.UserState, now time.Time) {
	nowMillis := now.UnixMilli()
	view := newUpdateView(before, after, c, nowMillis)

	for i := range c.missions {
		m := &c.missions[i]
		if nowMillis < m.startMillis || nowMillis >= m.endMillis {
			continue
		}

		row, exists := after.Missions[m.id]
		stale := exists && m.timing.stale(row, nowMillis)
		if exists && !stale && row.MissionProgressStatusType >= int32(model.MissionProgressStatusTypeClear) {
			continue
		}
		if !exists && m.unlock.conditionType == model.MissionUnlockConditionTypeGrant {
			continue
		}
		if !m.unlock.satisfied(after) {
			continue
		}

		if !exists {
			row = newMissionRow(m.id, nowMillis)
			after.Missions[m.id] = row
		}

		value, observed := view.value(m)
		if !observed {
			continue
		}

		if stale {
			row = newMissionRow(m.id, nowMillis)
		}

		if next, changed := advance(row, m.source.mode, m.source.mode.next(row.ProgressValue, value), m.required, nowMillis); changed || stale {
			after.Missions[m.id] = next
		}
	}
}

func newMissionRow(missionId int32, nowMillis int64) store.UserMissionState {
	return store.UserMissionState{
		MissionId:                 missionId,
		StartDatetime:             nowMillis,
		MissionProgressStatusType: int32(model.MissionProgressStatusTypeInProgress),
		LatestVersion:             nowMillis,
	}
}

func advance(row store.UserMissionState, mode applyMode, value, required int32, nowMillis int64) (store.UserMissionState, bool) {
	value = max(min(value, required), mode.floor(row.ProgressValue))
	cleared := value >= required
	if value == row.ProgressValue && !cleared {
		return row, false
	}

	row.ProgressValue = value
	row.LatestVersion = nowMillis
	if cleared {
		row.MissionProgressStatusType = int32(model.MissionProgressStatusTypeClear)
		row.ClearDatetime = nowMillis
	}

	return row, true
}

func (u unlock) satisfied(user *store.UserState) bool {
	switch u.conditionType {
	case model.MissionUnlockConditionTypeUnknown, model.MissionUnlockConditionTypeGrant:
		return true
	case model.MissionUnlockConditionTypeQuestClear:
		return user.Quests[u.value].QuestStateType == model.UserQuestStateTypeCleared
	case model.MissionUnlockConditionTypeMissionClearById:
		return user.Missions[u.value].MissionProgressStatusType >= int32(model.MissionProgressStatusTypeClear)
	default:
		return false
	}
}
