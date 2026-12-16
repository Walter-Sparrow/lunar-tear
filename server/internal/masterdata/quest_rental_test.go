package masterdata

import (
	"testing"

	"lunar-tear/server/internal/model"
)

func TestRentalQuestFollowsFirstFieldScene(t *testing.T) {
	field := int32(model.QuestSceneTypeField)
	scenes := []EntityMQuestScene{
		{QuestSceneId: 12, QuestId: 1, QuestSceneType: field},
		{QuestSceneId: 11, QuestId: 1, QuestSceneType: field},
		{QuestSceneId: 21, QuestId: 2, QuestSceneType: field},
		{QuestSceneId: 22, QuestId: 2, QuestSceneType: field},
		{QuestSceneId: 31, QuestId: 3, QuestSceneType: int32(model.QuestSceneTypeNovel)},
		{QuestSceneId: 32, QuestId: 3, QuestSceneType: field},
		{QuestSceneId: 41, QuestId: 4, QuestSceneType: field},
	}
	groups := map[int32]int32{11: 100, 12: 200, 21: 200, 22: 100, 31: 100, 32: 200}
	rental := map[int32]bool{100: true}

	got := rentalQuestIdsByFirstFieldScene(scenes, groups, rental)

	if len(got) != 1 || !got[1] {
		t.Fatalf("rental quests = %v, want only quest 1", got)
	}
}
