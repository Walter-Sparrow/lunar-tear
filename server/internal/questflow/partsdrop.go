package questflow

import (
	"math/rand"

	"lunar-tear/server/internal/model"
)

// SS-rare parts counted on each dungeon floor in a community sample of 51 runs per floor.
const dungeonSampleRuns = 51

var dungeonSSRarePartsByFloor = map[int32]int32{
	8:  3,
	9:  8,
	10: 19,
}

func (h *QuestHandler) rollDropPartsId(questId, dropRewardId int32, ssRareRows int) int32 {
	run := h.PartsRunByDropRewardId[dropRewardId]
	partsId := run[rand.Intn(len(run))]

	if h.PartsById[partsId].RarityType != model.RaritySSRare {
		return partsId
	}

	measured, ok := dungeonSSRarePartsByFloor[h.DungeonFloorByQuestId[questId]]
	if !ok || rand.Intn(dungeonSampleRuns*ssRareRows) < int(measured) {
		return partsId
	}

	return h.PartsIdAtRarity(partsId, model.RaritySRare)
}

func (h *QuestHandler) countSSRarePartsRows(dropRewardIds []int32) int {
	count := 0
	for _, id := range dropRewardIds {
		if run := h.PartsRunByDropRewardId[id]; len(run) > 0 && h.PartsById[run[0]].RarityType == model.RaritySSRare {
			count++
		}
	}

	return count
}
