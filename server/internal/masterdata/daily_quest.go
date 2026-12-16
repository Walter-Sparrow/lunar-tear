package masterdata

import (
	"fmt"
	"sort"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/utils"
)

type DailyQuestCatalog struct {
	groups              []EntityMEventQuestDailyGroup
	targetChapterIds    map[int32][]int32
	rewardsById         map[int32][]EntityMEventQuestDailyGroupCompleteReward
	chapterById         map[int32]EntityMEventQuestChapter
	questIdsByChapterId map[int32][]int32
	schedulesByQuestId  map[int32][]questSchedule
	cage                cageDailyQuest
}

func loadDailyQuestCatalog() (*DailyQuestCatalog, error) {
	groups, err := utils.ReadTable[EntityMEventQuestDailyGroup]("m_event_quest_daily_group")
	if err != nil {
		return nil, fmt.Errorf("load event quest daily group table: %w", err)
	}

	targetRows, err := utils.ReadTable[EntityMEventQuestDailyGroupTargetChapter]("m_event_quest_daily_group_target_chapter")
	if err != nil {
		return nil, fmt.Errorf("load event quest daily group target chapter table: %w", err)
	}
	sort.SliceStable(targetRows, func(i, j int) bool {
		if targetRows[i].EventQuestDailyGroupTargetChapterId != targetRows[j].EventQuestDailyGroupTargetChapterId {
			return targetRows[i].EventQuestDailyGroupTargetChapterId < targetRows[j].EventQuestDailyGroupTargetChapterId
		}
		return targetRows[i].SortOrder < targetRows[j].SortOrder
	})
	targetChapterIds := make(map[int32][]int32, len(targetRows))
	for _, row := range targetRows {
		targetChapterIds[row.EventQuestDailyGroupTargetChapterId] = append(targetChapterIds[row.EventQuestDailyGroupTargetChapterId], row.EventQuestChapterId)
	}

	rewardRows, err := utils.ReadTable[EntityMEventQuestDailyGroupCompleteReward]("m_event_quest_daily_group_complete_reward")
	if err != nil {
		return nil, fmt.Errorf("load event quest daily group complete reward table: %w", err)
	}
	sort.SliceStable(rewardRows, func(i, j int) bool {
		if rewardRows[i].EventQuestDailyGroupCompleteRewardId != rewardRows[j].EventQuestDailyGroupCompleteRewardId {
			return rewardRows[i].EventQuestDailyGroupCompleteRewardId < rewardRows[j].EventQuestDailyGroupCompleteRewardId
		}
		return rewardRows[i].SortOrder < rewardRows[j].SortOrder
	})
	rewardsById := make(map[int32][]EntityMEventQuestDailyGroupCompleteReward, len(rewardRows))
	for _, row := range rewardRows {
		rewardsById[row.EventQuestDailyGroupCompleteRewardId] = append(rewardsById[row.EventQuestDailyGroupCompleteRewardId], row)
	}

	chapters, err := utils.ReadTable[EntityMEventQuestChapter]("m_event_quest_chapter")
	if err != nil {
		return nil, fmt.Errorf("load event quest chapter table: %w", err)
	}
	chapterById := make(map[int32]EntityMEventQuestChapter, len(chapters))
	for _, chapter := range chapters {
		chapterById[chapter.EventQuestChapterId] = chapter
	}

	chapterQuests, err := loadEventChapterQuests()
	if err != nil {
		return nil, err
	}
	questIdsByChapterId := make(map[int32][]int32, len(chapterQuests))
	for chapterId, quests := range chapterQuests {
		for _, quest := range quests {
			questIdsByChapterId[chapterId] = append(questIdsByChapterId[chapterId], quest.QuestId)
		}
	}

	schedulesByQuestId, err := loadQuestSchedules()
	if err != nil {
		return nil, err
	}

	cage, err := loadCageDailyQuest()
	if err != nil {
		return nil, err
	}

	return &DailyQuestCatalog{
		groups:              groups,
		targetChapterIds:    targetChapterIds,
		rewardsById:         rewardsById,
		chapterById:         chapterById,
		questIdsByChapterId: questIdsByChapterId,
		schedulesByQuestId:  schedulesByQuestId,
		cage:                cage,
	}, nil
}

func loadQuestSchedules() (map[int32][]questSchedule, error) {
	rows, err := utils.ReadTable[EntityMQuestSchedule]("m_quest_schedule")
	if err != nil {
		return nil, fmt.Errorf("load quest schedule table: %w", err)
	}
	scheduleById := make(map[int32]questSchedule, len(rows))
	for _, row := range rows {
		cron, err := parseQuestCron(row.QuestScheduleCronExpression)
		if err != nil {
			return nil, fmt.Errorf("quest schedule %d: %w", row.QuestScheduleId, err)
		}

		scheduleById[row.QuestScheduleId] = questSchedule{startMillis: row.StartDatetime, endMillis: row.EndDatetime, cron: cron}
	}

	correspondences, err := utils.ReadTable[EntityMQuestScheduleCorrespondence]("m_quest_schedule_correspondence")
	if err != nil {
		return nil, fmt.Errorf("load quest schedule correspondence table: %w", err)
	}
	byQuestId := make(map[int32][]questSchedule, len(correspondences))
	for _, row := range correspondences {
		if schedule, ok := scheduleById[row.QuestScheduleId]; ok {
			byQuestId[row.QuestId] = append(byQuestId[row.QuestId], schedule)
		}
	}

	return byQuestId, nil
}

type cageDailyQuest struct {
	schedules          []EntityMPortalCageAccessPointFunctionGroupSchedule
	chapterIdByGroupId map[int32]int32
}

// Only the first scene is read: the data holds a single portal cage scene.
func loadCageDailyQuest() (cageDailyQuest, error) {
	scenes, err := utils.ReadTable[EntityMPortalCageScene]("m_portal_cage_scene")
	if err != nil {
		return cageDailyQuest{}, fmt.Errorf("load portal cage scene table: %w", err)
	}
	gates, err := utils.ReadTable[EntityMPortalCageGate]("m_portal_cage_gate")
	if err != nil {
		return cageDailyQuest{}, fmt.Errorf("load portal cage gate table: %w", err)
	}
	scheduleRows, err := utils.ReadTable[EntityMPortalCageAccessPointFunctionGroupSchedule]("m_portal_cage_access_point_function_group_schedule")
	if err != nil {
		return cageDailyQuest{}, fmt.Errorf("load portal cage access point function group schedule table: %w", err)
	}
	functionRows, err := utils.ReadTable[EntityMPortalCageAccessPointFunctionGroup]("m_portal_cage_access_point_function_group")
	if err != nil {
		return cageDailyQuest{}, fmt.Errorf("load portal cage access point function group table: %w", err)
	}

	var out cageDailyQuest
	if len(scenes) == 0 {
		return out, nil
	}
	sort.Slice(scenes, func(i, j int) bool { return scenes[i].PortalCageSceneId < scenes[j].PortalCageSceneId })

	var scheduleId int32
	for _, gate := range gates {
		if gate.PortalCageGateId == scenes[0].PortalCageGateId && model.PortalCageGatePosition(gate.GatePositionIndex) == model.PortalCageGatePositionDailyQuest {
			scheduleId = gate.PortalCageAccessPointFunctionGroupScheduleId
		}
	}
	for _, row := range scheduleRows {
		if row.PortalCageAccessPointFunctionGroupScheduleId == scheduleId {
			out.schedules = append(out.schedules, row)
		}
	}
	sort.Slice(out.schedules, func(i, j int) bool { return out.schedules[i].PriorityDesc > out.schedules[j].PriorityDesc })

	sort.Slice(functionRows, func(i, j int) bool {
		return functionRows[i].AccessPointFunctionIndex < functionRows[j].AccessPointFunctionIndex
	})
	out.chapterIdByGroupId = make(map[int32]int32, len(functionRows))
	for _, row := range functionRows {
		if _, ok := out.chapterIdByGroupId[row.AccessPointFunctionGroupId]; !ok {
			out.chapterIdByGroupId[row.AccessPointFunctionGroupId] = row.AccessPointFunctionId
		}
	}

	return out, nil
}

func (c cageDailyQuest) chapterIdAt(millis int64) (int32, bool) {
	for _, row := range c.schedules {
		if model.PortalCageAccessPointType(row.AccessPointType) != model.PortalCageAccessPointTypeDailyQuest {
			continue
		}
		if row.StartDatetime <= millis && millis <= row.EndDatetime {
			chapterId, ok := c.chapterIdByGroupId[row.AccessPointFunctionGroupId]
			return chapterId, ok
		}
	}

	return 0, false
}

// The client builds the tab only while exactly one group is within its period.
func (c *DailyQuestCatalog) GroupAt(millis int64) (EntityMEventQuestDailyGroup, bool) {
	var found EntityMEventQuestDailyGroup
	count := 0
	for _, group := range c.groups {
		if group.StartDatetime <= millis && millis <= group.EndDatetime {
			found = group
			count++
		}
	}

	return found, count == 1
}

func (c *DailyQuestCatalog) RewardsOf(group EntityMEventQuestDailyGroup) []EntityMEventQuestDailyGroupCompleteReward {
	return c.rewardsById[group.EventQuestDailyGroupCompleteRewardId]
}

func (c *DailyQuestCatalog) chapterOpenQuestAt(chapterId int32, millis int64) (int32, bool) {
	chapter, ok := c.chapterById[chapterId]
	if !ok || millis < chapter.StartDatetime || millis > chapter.EndDatetime {
		return 0, false
	}

	var open []int32
	for _, questId := range c.questIdsByChapterId[chapterId] {
		if questOpenAt(c.schedulesByQuestId[questId], millis) {
			open = append(open, questId)
		}
	}
	if len(open) != 1 {
		return 0, false
	}

	return open[0], true
}

// Same order as the client: the portal cage daily quest first, then the one open quest of each target chapter.
// A chapter without exactly one open quest drops out.
func (c *DailyQuestCatalog) QuestIdsAt(group EntityMEventQuestDailyGroup, millis int64) []int32 {
	var questIds []int32
	seen := make(map[int32]bool)
	add := func(chapterId int32) {
		if questId, ok := c.chapterOpenQuestAt(chapterId, millis); ok && !seen[questId] {
			seen[questId] = true
			questIds = append(questIds, questId)
		}
	}

	if chapterId, ok := c.cage.chapterIdAt(millis); ok {
		add(chapterId)
	}
	for _, chapterId := range c.targetChapterIds[group.EventQuestDailyGroupTargetChapterId] {
		add(chapterId)
	}

	return questIds
}
