package missionflow

import (
	"slices"
	"time"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

type Claim struct {
	MissionId int32
	Rewards   []masterdata.EntityMMissionReward
}

func (c *Catalog) PlanClaims(user *store.UserState, missionIds []int32, now time.Time) []Claim {
	nowMillis := now.UnixMilli()
	claims := make([]Claim, 0, len(missionIds))
	seen := make(map[int32]struct{}, len(missionIds))

	for _, missionId := range missionIds {
		if _, duplicate := seen[missionId]; duplicate {
			continue
		}
		seen[missionId] = struct{}{}

		rewardId, known := c.rewardIds[missionId]
		row, exists := user.Missions[missionId]
		if !known || !exists || row.MissionProgressStatusType != int32(model.MissionProgressStatusTypeClear) {
			continue
		}
		if c.timings[missionId].stale(row, nowMillis) {
			continue
		}
		if !c.grantable(c.rewards[rewardId], nowMillis) {
			continue
		}

		claims = append(claims, Claim{MissionId: missionId, Rewards: slices.Clone(c.rewards[rewardId])})
	}

	return claims
}

func MarkReceived(user *store.UserState, missionId int32, now time.Time) {
	row := user.Missions[missionId]
	row.MissionProgressStatusType = int32(model.MissionProgressStatusTypeRewardReceived)
	row.ClearDatetime = 0
	row.LatestVersion = now.UnixMilli()
	user.Missions[missionId] = row
}

func (c *Catalog) grantable(rewards []masterdata.EntityMMissionReward, nowMillis int64) bool {
	for _, reward := range rewards {
		possessionType := model.PossessionType(reward.PossessionType)
		if possessionType == model.PossessionTypeMissionPassPoint {
			if !c.PassLive(reward.PossessionId, nowMillis) {
				return false
			}

			continue
		}

		if !store.CanGrant(possessionType) {
			return false
		}
	}

	return true
}
