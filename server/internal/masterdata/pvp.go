package masterdata

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/utils"
)

type RankRange struct {
	From int32
	To   int32
}

type RankGiftText struct {
	Weekly bool
	Range  RankRange
}

var rankGiftTextPattern = regexp.MustCompile(`^Earned for achieving Arena (Weekly )?Rank (\d+)(?:-(\d+)| (or lower))?$`)

func ParseRankGiftText(text string) (RankGiftText, bool) {
	match := rankGiftTextPattern.FindStringSubmatch(text)
	if match == nil {
		return RankGiftText{}, false
	}

	from, err := strconv.ParseInt(match[2], 10, 32)
	if err != nil {
		return RankGiftText{}, false
	}

	parsed := RankGiftText{Weekly: match[1] != "", Range: RankRange{From: int32(from), To: int32(from)}}
	switch {
	case match[4] != "":
		parsed.Range.To = 0
	case match[3] != "":
		to, err := strconv.ParseInt(match[3], 10, 32)
		if err != nil {
			return RankGiftText{}, false
		}
		parsed.Range.To = int32(to)
	}

	return parsed, true
}

type PvpRankBucket struct {
	RankLowerLimit int32
	RewardGroupId  int32
}

type PvpCatalog struct {
	Seasons                 []EntityMPvpSeason
	GradesByGroup           map[int32][]EntityMPvpGradeGroup
	GroupIdsByGrouping      map[int32][]int32
	OneMatchRewardIdByGroup map[int32]int32
	OneMatchRewards         map[int32][]EntityMPvpReward
	WeeklyGradeRewards      map[int32][]EntityMPvpReward
	WeeklyRankBuckets       map[int32][]PvpRankBucket
	WeeklyRankRewards       map[int32][]EntityMPvpReward
	SeasonRankBuckets       map[int32][]PvpRankBucket
	SeasonRankRewards       map[int32][]EntityMPvpReward
	WeeklyRankGiftTextIds   map[RankRange]int32
	SeasonRankGiftTextIds   map[RankRange]int32
}

type pvpRewardRef struct {
	rewardId  int32
	sortOrder int32
}

func LoadPvpCatalog() (*PvpCatalog, error) {
	seasons, err := utils.ReadTable[EntityMPvpSeason]("m_pvp_season")
	if err != nil {
		return nil, fmt.Errorf("load pvp season table: %w", err)
	}
	grades, err := utils.ReadTable[EntityMPvpGradeGroup]("m_pvp_grade_group")
	if err != nil {
		return nil, fmt.Errorf("load pvp grade group table: %w", err)
	}
	groupings, err := utils.ReadTable[EntityMPvpSeasonGrouping]("m_pvp_season_grouping")
	if err != nil {
		return nil, fmt.Errorf("load pvp season grouping table: %w", err)
	}
	oneMatchGroups, err := utils.ReadTable[EntityMPvpGradeOneMatchRewardGroup]("m_pvp_grade_one_match_reward_group")
	if err != nil {
		return nil, fmt.Errorf("load pvp one match reward group table: %w", err)
	}
	oneMatchRows, err := utils.ReadTable[EntityMPvpGradeOneMatchReward]("m_pvp_grade_one_match_reward")
	if err != nil {
		return nil, fmt.Errorf("load pvp one match reward table: %w", err)
	}
	weeklyGradeRows, err := utils.ReadTable[EntityMPvpGradeWeeklyRewardGroup]("m_pvp_grade_weekly_reward_group")
	if err != nil {
		return nil, fmt.Errorf("load pvp grade weekly reward group table: %w", err)
	}
	weeklyRankGroups, err := utils.ReadTable[EntityMPvpWeeklyRankRewardRankGroup]("m_pvp_weekly_rank_reward_rank_group")
	if err != nil {
		return nil, fmt.Errorf("load pvp weekly rank reward rank group table: %w", err)
	}
	weeklyRankRows, err := utils.ReadTable[EntityMPvpWeeklyRankRewardGroup]("m_pvp_weekly_rank_reward_group")
	if err != nil {
		return nil, fmt.Errorf("load pvp weekly rank reward group table: %w", err)
	}
	seasonRankGroups, err := utils.ReadTable[EntityMPvpSeasonRankRewardRankGroup]("m_pvp_season_rank_reward_rank_group")
	if err != nil {
		return nil, fmt.Errorf("load pvp season rank reward rank group table: %w", err)
	}
	seasonRankRows, err := utils.ReadTable[EntityMPvpSeasonRankRewardGroup]("m_pvp_season_rank_reward_group")
	if err != nil {
		return nil, fmt.Errorf("load pvp season rank reward group table: %w", err)
	}
	giftTexts, err := utils.ReadTable[EntityMGiftText]("m_gift_text")
	if err != nil {
		return nil, fmt.Errorf("load gift text table: %w", err)
	}
	rewardRows, err := utils.ReadTable[EntityMPvpReward]("m_pvp_reward")
	if err != nil {
		return nil, fmt.Errorf("load pvp reward table: %w", err)
	}

	rewardById := make(map[int32]EntityMPvpReward, len(rewardRows))
	for _, row := range rewardRows {
		rewardById[row.PvpRewardId] = row
	}

	catalog := &PvpCatalog{
		Seasons:                 seasons,
		GradesByGroup:           make(map[int32][]EntityMPvpGradeGroup),
		GroupIdsByGrouping:      make(map[int32][]int32),
		OneMatchRewardIdByGroup: make(map[int32]int32, len(oneMatchGroups)),
		WeeklyRankBuckets:       make(map[int32][]PvpRankBucket),
		SeasonRankBuckets:       make(map[int32][]PvpRankBucket),
		WeeklyRankGiftTextIds:   make(map[RankRange]int32),
		SeasonRankGiftTextIds:   make(map[RankRange]int32),
	}

	for _, row := range giftTexts {
		if row.LanguageType != int32(model.LanguageTypeEn) {
			continue
		}

		parsed, ok := ParseRankGiftText(row.Text)
		if !ok {
			continue
		}

		if parsed.Weekly {
			catalog.WeeklyRankGiftTextIds[parsed.Range] = row.GiftTextId
		} else {
			catalog.SeasonRankGiftTextIds[parsed.Range] = row.GiftTextId
		}
	}

	for _, row := range grades {
		catalog.GradesByGroup[row.PvpGradeGroupId] = append(catalog.GradesByGroup[row.PvpGradeGroupId], row)
	}
	for _, rows := range catalog.GradesByGroup {
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].NecessaryPvpPoint < rows[j].NecessaryPvpPoint })
	}

	for _, row := range groupings {
		catalog.GroupIdsByGrouping[row.PvpSeasonGroupingId] = append(catalog.GroupIdsByGrouping[row.PvpSeasonGroupingId], row.GroupId)
	}

	for _, row := range oneMatchGroups {
		catalog.OneMatchRewardIdByGroup[row.PvpGradeOneMatchRewardGroupId] = row.PvpGradeOneMatchRewardId
	}

	for _, row := range weeklyRankGroups {
		catalog.WeeklyRankBuckets[row.PvpWeeklyRankRewardRankGroupId] = append(catalog.WeeklyRankBuckets[row.PvpWeeklyRankRewardRankGroupId],
			PvpRankBucket{RankLowerLimit: row.RankLowerLimit, RewardGroupId: row.PvpWeeklyRankRewardGroupId})
	}
	for _, row := range seasonRankGroups {
		catalog.SeasonRankBuckets[row.PvpSeasonRankRewardRankGroupId] = append(catalog.SeasonRankBuckets[row.PvpSeasonRankRewardRankGroupId],
			PvpRankBucket{RankLowerLimit: row.RankLowerLimit, RewardGroupId: row.PvpSeasonRankRewardGroupId})
	}
	for _, buckets := range []map[int32][]PvpRankBucket{catalog.WeeklyRankBuckets, catalog.SeasonRankBuckets} {
		for _, rows := range buckets {
			sort.SliceStable(rows, func(i, j int) bool { return rows[i].RankLowerLimit < rows[j].RankLowerLimit })
		}
	}

	oneMatchRefs := make(map[int32][]pvpRewardRef)
	for _, row := range oneMatchRows {
		oneMatchRefs[row.PvpGradeOneMatchRewardId] = append(oneMatchRefs[row.PvpGradeOneMatchRewardId], pvpRewardRef{row.PvpRewardId, row.SortOrder})
	}

	weeklyGradeRefs := make(map[int32][]pvpRewardRef)
	for _, row := range weeklyGradeRows {
		weeklyGradeRefs[row.PvpGradeWeeklyRewardGroupId] = append(weeklyGradeRefs[row.PvpGradeWeeklyRewardGroupId], pvpRewardRef{row.PvpRewardId, row.SortOrder})
	}

	weeklyRankRefs := make(map[int32][]pvpRewardRef)
	for _, row := range weeklyRankRows {
		weeklyRankRefs[row.PvpWeeklyRankRewardGroupId] = append(weeklyRankRefs[row.PvpWeeklyRankRewardGroupId], pvpRewardRef{row.PvpRewardId, row.SortOrder})
	}

	seasonRankRefs := make(map[int32][]pvpRewardRef)
	for _, row := range seasonRankRows {
		seasonRankRefs[row.PvpSeasonRankRewardGroupId] = append(seasonRankRefs[row.PvpSeasonRankRewardGroupId], pvpRewardRef{row.PvpRewardId, row.SortOrder})
	}

	if catalog.OneMatchRewards, err = resolvePvpRewards(oneMatchRefs, rewardById); err != nil {
		return nil, fmt.Errorf("resolve pvp one match rewards: %w", err)
	}
	if catalog.WeeklyGradeRewards, err = resolvePvpRewards(weeklyGradeRefs, rewardById); err != nil {
		return nil, fmt.Errorf("resolve pvp weekly grade rewards: %w", err)
	}
	if catalog.WeeklyRankRewards, err = resolvePvpRewards(weeklyRankRefs, rewardById); err != nil {
		return nil, fmt.Errorf("resolve pvp weekly rank rewards: %w", err)
	}
	if catalog.SeasonRankRewards, err = resolvePvpRewards(seasonRankRefs, rewardById); err != nil {
		return nil, fmt.Errorf("resolve pvp season rank rewards: %w", err)
	}

	return catalog, nil
}

func resolvePvpRewards(refsByGroup map[int32][]pvpRewardRef, rewardById map[int32]EntityMPvpReward) (map[int32][]EntityMPvpReward, error) {
	out := make(map[int32][]EntityMPvpReward, len(refsByGroup))

	for groupId, refs := range refsByGroup {
		sort.SliceStable(refs, func(i, j int) bool { return refs[i].sortOrder < refs[j].sortOrder })

		rewards := make([]EntityMPvpReward, 0, len(refs))
		for _, ref := range refs {
			reward, ok := rewardById[ref.rewardId]
			if !ok {
				return nil, fmt.Errorf("group %d references missing reward %d", groupId, ref.rewardId)
			}
			rewards = append(rewards, reward)
		}

		out[groupId] = rewards
	}

	return out, nil
}
