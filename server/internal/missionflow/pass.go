package missionflow

import (
	"cmp"
	"fmt"
	"slices"
	"sort"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/store"
	"lunar-tear/server/internal/utils"
)

type pass struct {
	id            int32
	startMillis   int64
	endMillis     int64
	premiumItemId int32
	levels        []masterdata.EntityMMissionPassLevelGroup
	rewards       []masterdata.EntityMMissionPassRewardGroup
}

func loadPasses() (map[int32]*pass, error) {
	rows, err := utils.ReadTable[masterdata.EntityMMissionPass]("m_mission_pass")
	if err != nil {
		return nil, fmt.Errorf("load mission pass table: %w", err)
	}

	levelRows, err := utils.ReadTable[masterdata.EntityMMissionPassLevelGroup]("m_mission_pass_level_group")
	if err != nil {
		return nil, fmt.Errorf("load mission pass level group table: %w", err)
	}

	rewardRows, err := utils.ReadTable[masterdata.EntityMMissionPassRewardGroup]("m_mission_pass_reward_group")
	if err != nil {
		return nil, fmt.Errorf("load mission pass reward group table: %w", err)
	}

	levelsByGroup := make(map[int32][]masterdata.EntityMMissionPassLevelGroup)
	for _, row := range levelRows {
		levelsByGroup[row.MissionPassLevelGroupId] = append(levelsByGroup[row.MissionPassLevelGroupId], row)
	}

	rewardsByGroup := make(map[int32][]masterdata.EntityMMissionPassRewardGroup)
	for _, row := range rewardRows {
		rewardsByGroup[row.MissionPassRewardGroupId] = append(rewardsByGroup[row.MissionPassRewardGroupId], row)
	}

	passes := make(map[int32]*pass, len(rows))
	for _, row := range rows {
		passes[row.MissionPassId] = &pass{
			id:            row.MissionPassId,
			startMillis:   row.StartDatetime,
			endMillis:     row.EndDatetime,
			premiumItemId: row.PremiumItemId,
			levels:        levelsByGroup[row.MissionPassLevelGroupId],
			rewards:       rewardsByGroup[row.MissionPassRewardGroupId],
		}
	}

	return passes, nil
}

func (p *pass) live(nowMillis int64) bool {
	return nowMillis >= p.startMillis && nowMillis < p.endMillis
}

func (p *pass) ended(nowMillis int64) bool {
	return nowMillis >= p.endMillis
}

func (p *pass) levelAt(point int32) int32 {
	var level int32
	for _, row := range p.levels {
		if row.NecessaryPoint <= point {
			level = max(level, row.Level)
		}
	}

	return level
}

func (p *pass) rewardsBetween(from, to int32, premium bool) []masterdata.EntityMMissionPassRewardGroup {
	var picked []masterdata.EntityMMissionPassRewardGroup
	for _, row := range p.rewards {
		if row.IsPremium == premium && row.Level > from && row.Level <= to {
			picked = append(picked, row)
		}
	}

	sort.SliceStable(picked, func(i, j int) bool {
		if picked[i].Level != picked[j].Level {
			return picked[i].Level < picked[j].Level
		}

		return picked[i].SortOrder < picked[j].SortOrder
	})

	return picked
}

func (p *pass) currentRow(user *store.UserState) store.UserMissionPassPointState {
	row, exists := user.MissionPassPoints[p.id]
	if !exists || row.LatestVersion < p.startMillis {
		return store.UserMissionPassPointState{MissionPassId: p.id}
	}

	return row
}

func (p *pass) receive(user *store.UserState, nowMillis int64) []masterdata.EntityMMissionReward {
	current := p.currentRow(user)
	row := current
	level := p.levelAt(row.Point)

	picked := p.rewardsBetween(row.NoPremiumRewardReceivedLevel, level, false)
	row.NoPremiumRewardReceivedLevel = max(row.NoPremiumRewardReceivedLevel, level)

	if _, owned := user.PremiumItems[p.premiumItemId]; owned && p.premiumItemId != 0 {
		picked = append(picked, p.rewardsBetween(row.PremiumRewardReceivedLevel, level, true)...)
		row.PremiumRewardReceivedLevel = max(row.PremiumRewardReceivedLevel, level)
	}

	if row == current {
		return nil
	}

	row.LatestVersion = nowMillis
	user.MissionPassPoints[p.id] = row

	rewards := make([]masterdata.EntityMMissionReward, 0, len(picked))
	for _, reward := range picked {
		rewards = append(rewards, masterdata.EntityMMissionReward{
			PossessionType: reward.PossessionType,
			PossessionId:   reward.PossessionId,
			Count:          reward.Count,
		})
	}

	return rewards
}

func (c *Catalog) PassLive(passId int32, nowMillis int64) bool {
	p, ok := c.passes[passId]

	return ok && p.live(nowMillis)
}

func (c *Catalog) AddPassPoints(user *store.UserState, passId, points, limit int32, nowMillis int64) int32 {
	p, ok := c.passes[passId]
	if !ok || !p.live(nowMillis) {
		return 0
	}

	row := p.currentRow(user)

	added := points
	if limit > 0 {
		added = min(points, limit-row.Point)
	}
	if added <= 0 {
		return 0
	}

	row.Point = saturatingAdd(row.Point, added)
	row.LatestVersion = nowMillis
	user.MissionPassPoints[passId] = row

	return added
}

func (c *Catalog) ReceivePassRewards(user *store.UserState, passId int32, nowMillis int64) []masterdata.EntityMMissionReward {
	p, ok := c.passes[passId]
	if !ok || !p.live(nowMillis) {
		return nil
	}

	return p.receive(user, nowMillis)
}

func (c *Catalog) ReceiveEndedPassRewards(user *store.UserState, nowMillis int64) (rewards []masterdata.EntityMMissionReward, lastPassId int32) {
	ended := make([]*pass, 0, len(c.passes))
	for _, p := range c.passes {
		if p.ended(nowMillis) {
			ended = append(ended, p)
		}
	}

	slices.SortFunc(ended, func(a, b *pass) int {
		return cmp.Or(cmp.Compare(a.endMillis, b.endMillis), cmp.Compare(a.id, b.id))
	})

	for _, p := range ended {
		if received := p.receive(user, nowMillis); len(received) > 0 {
			rewards = append(rewards, received...)
			lastPassId = p.id
		}
	}

	return rewards, lastPassId
}
