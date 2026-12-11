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

func (c *Catalog) PlanClaims(user *store.UserState, missionIds []int32) []Claim {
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
		if !grantable(c.rewards[rewardId]) {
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

func grantable(rewards []masterdata.EntityMMissionReward) bool {
	for _, reward := range rewards {
		if !store.CanGrant(model.PossessionType(reward.PossessionType)) {
			return false
		}
	}

	return true
}
