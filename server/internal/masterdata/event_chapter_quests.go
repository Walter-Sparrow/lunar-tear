package masterdata

import (
	"fmt"

	"lunar-tear/server/internal/utils"
)

type eventChapterQuest struct {
	QuestId   int32
	SortOrder int32
}

func loadEventChapterQuests() (map[int32][]eventChapterQuest, error) {
	chapters, err := utils.ReadTable[EntityMEventQuestChapter]("m_event_quest_chapter")
	if err != nil {
		return nil, fmt.Errorf("load event quest chapter table: %w", err)
	}
	groups, err := utils.ReadTable[EntityMEventQuestSequenceGroup]("m_event_quest_sequence_group")
	if err != nil {
		return nil, fmt.Errorf("load event quest sequence group table: %w", err)
	}
	sequences, err := utils.ReadTable[EntityMEventQuestSequence]("m_event_quest_sequence")
	if err != nil {
		return nil, fmt.Errorf("load event quest sequence table: %w", err)
	}

	sequencesById := make(map[int32][]EntityMEventQuestSequence, len(sequences))
	for _, seq := range sequences {
		sequencesById[seq.EventQuestSequenceId] = append(sequencesById[seq.EventQuestSequenceId], seq)
	}
	sequenceIdsByGroup := make(map[int32][]int32, len(groups))
	for _, g := range groups {
		sequenceIdsByGroup[g.EventQuestSequenceGroupId] = append(sequenceIdsByGroup[g.EventQuestSequenceGroupId], g.EventQuestSequenceId)
	}

	questsByChapter := make(map[int32][]eventChapterQuest, len(chapters))
	for _, chapter := range chapters {
		for _, sequenceId := range sequenceIdsByGroup[chapter.EventQuestSequenceGroupId] {
			for _, seq := range sequencesById[sequenceId] {
				questsByChapter[chapter.EventQuestChapterId] = append(questsByChapter[chapter.EventQuestChapterId], eventChapterQuest{QuestId: seq.QuestId, SortOrder: seq.SortOrder})
			}
		}
	}

	return questsByChapter, nil
}
