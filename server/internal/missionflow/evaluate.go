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
		if exists && !stale && row.MissionProgressStatusType >= int32(model.MissionProgressStatusTypeClear) && !m.countsAfterClear {
			continue
		}
		if !exists && m.unlock.conditionType == model.MissionUnlockConditionTypeGrant {
			continue
		}
		if !view.unlocked(m, exists) {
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

		if next, changed := advanceRow(m, row, value, nowMillis); changed || stale {
			after.Missions[m.id] = next
		}
	}
}

func advanceRow(m *servedMission, row store.UserMissionState, value int32, nowMillis int64) (store.UserMissionState, bool) {
	next := m.source.mode.next(row.ProgressValue, value)
	if m.countsAfterClear {
		return advanceUncapped(row, m.source.mode, next, m.required, nowMillis)
	}

	return advance(row, m.source.mode, next, m.required, nowMillis)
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

func advanceUncapped(row store.UserMissionState, mode applyMode, value, required int32, nowMillis int64) (store.UserMissionState, bool) {
	value = max(value, mode.floor(row.ProgressValue))
	reached := value >= required && row.MissionProgressStatusType < int32(model.MissionProgressStatusTypeClear)
	if value == row.ProgressValue && !reached {
		return row, false
	}

	row.ProgressValue = value
	row.LatestVersion = nowMillis
	if reached {
		row.MissionProgressStatusType = int32(model.MissionProgressStatusTypeClear)
	}

	return row, true
}

func (v *updateView) unlocked(m *servedMission, rowExists bool) bool {
	if !m.earlierPagesReceived(v.user) {
		return false
	}

	if m.unlock.conditionType == model.MissionUnlockConditionTypeEvaluate {
		if rowExists {
			return true
		}

		_, needed := v.reportNeeds()[m.id]

		return needed
	}

	return m.unlock.satisfied(v.user)
}

func (v *updateView) reportNeeds() map[int32]struct{} {
	if v.reportNeeded == nil {
		v.reportNeeded = make(map[int32]struct{})
		for key, unlockRow := range v.user.Gimmick.Unlocks {
			if !unlockRow.IsUnlocked || v.user.Gimmick.Progress[key].IsGimmickCleared {
				continue
			}
			for _, missionId := range v.cat.reportNeeds[key.GimmickId] {
				v.reportNeeded[missionId] = struct{}{}
			}
		}
	}

	return v.reportNeeded
}

func (u unlock) satisfied(user *store.UserState) bool {
	switch u.conditionType {
	case model.MissionUnlockConditionTypeUnknown, model.MissionUnlockConditionTypeGrant:
		return true
	case model.MissionUnlockConditionTypeQuestClear:
		return user.Quests[u.value].QuestStateType == model.UserQuestStateTypeCleared
	case model.MissionUnlockConditionTypeMissionClearById:
		return user.Missions[u.value].MissionProgressStatusType >= int32(model.MissionProgressStatusTypeClear)
	case model.MissionUnlockConditionTypeWebviewPanelMissionClearByPageNumber:
		return user.WebviewPanelMissions[u.value].RewardReceiveDatetime != 0
	default:
		return false
	}
}

func (m *servedMission) earlierPagesReceived(user *store.UserState) bool {
	for _, pageId := range m.earlierPageIds {
		if user.WebviewPanelMissions[pageId].RewardReceiveDatetime == 0 {
			return false
		}
	}

	return true
}
