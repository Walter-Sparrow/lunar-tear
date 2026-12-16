package missionflow

import (
	"math"
	"time"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

func (c *Catalog) Grant(user *store.UserState, missionGroupId int32, now time.Time) {
	nowMillis := now.UnixMilli()
	view := newUpdateView(user, user, c, nowMillis)
	reevaluate := c.reevaluateOnGrant[missionGroupId]

	for i := range c.missions {
		m := &c.missions[i]
		if m.groupId != missionGroupId || m.unlock.conditionType != model.MissionUnlockConditionTypeGrant {
			continue
		}
		if nowMillis < m.startMillis || nowMillis >= m.endMillis {
			continue
		}
		if _, exists := user.Missions[m.id]; exists {
			continue
		}

		row := newMissionRow(m.id, nowMillis)
		if reevaluate && m.source.atGrant != nil {
			if value, ok := m.source.atGrant(view, m.target); ok {
				row, _ = advance(row, m.source.mode, value, m.required, nowMillis)
			}
		}

		user.Missions[m.id] = row
	}
}

func lifetimeQuestClears(v *updateView, t *target) (int32, bool) {
	if t.isLoadout() {
		return 0, false
	}

	var total int64
	for questId, quest := range v.user.Quests {
		if t.contains(questId) {
			total += int64(quest.ClearCount)
		}
	}

	return int32(min(total, math.MaxInt32)), true
}

func firstLoginDay(_ *updateView, _ *target) (int32, bool) {
	return 1, true
}
