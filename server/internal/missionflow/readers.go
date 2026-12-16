package missionflow

import (
	"math/bits"

	"lunar-tear/server/internal/store"
)

func (v *updateView) releasedPanelsByGroup() map[int32]int32 {
	if v.groupPanels == nil {
		v.groupPanels = make(map[int32]int32)
		for boardId, board := range v.user.CharacterBoards {
			if groupId, ok := v.cat.boardGroupIds[boardId]; ok {
				v.groupPanels[groupId] += releasedPanels(board, v.cat.panelMasks[boardId])
			}
		}
	}

	return v.groupPanels
}

func readUserLevel(v *updateView, _ *target) int32 {
	return v.user.Status.Level
}

func readTotalLoginCount(v *updateView, _ *target) int32 {
	return v.user.Login.TotalLoginCount
}

func readMaxDeckPower(v *updateView, _ *target) int32 {
	var best int32
	for _, note := range v.user.DeckTypeNotes {
		best = max(best, note.MaxDeckPower)
	}

	return best
}

func readReleasedPanels(v *updateView, t *target) int32 {
	byGroup := v.releasedPanelsByGroup()

	var total int32
	if t == nil {
		for _, count := range byGroup {
			total += count
		}

		return total
	}

	for _, groupId := range t.BoardGroupIds {
		total += byGroup[groupId]
	}

	return total
}

func readReportCount(v *updateView, _ *target) int32 {
	var count int32
	for itemId, owned := range v.user.ImportantItems {
		if _, isReport := v.cat.reportItemIds[itemId]; isReport && owned > 0 {
			count++
		}
	}

	return count
}

func readRebirthCount(v *updateView, t *target) int32 {
	var best int32
	for _, characterId := range t.Ids {
		best = max(best, v.user.CharacterRebirths[characterId].RebirthCount)
	}

	return best
}

func readFavoriteCostumeSet(v *updateView, _ *target) int32 {
	if v.user.Profile.FavoriteCostumeId != 0 {
		return 1
	}

	return 0
}

func readLibraryElements(v *updateView, _ *target) int32 {
	return store.CountLibrary(v.user).Total()
}

func readTransferCompleted(v *updateView, _ *target) int32 {
	if v.user.FacebookId != 0 {
		return 1
	}

	return 0
}

func releasedPanels(board store.CharacterBoardState, panelMask [4]uint32) int32 {
	fields := [4]int32{board.PanelReleaseBit1, board.PanelReleaseBit2, board.PanelReleaseBit3, board.PanelReleaseBit4}

	var count int
	for i, field := range fields {
		count += bits.OnesCount32(uint32(field) & panelMask[i])
	}

	return int32(count)
}

func observePossessionsOwned(v *updateView, m *servedMission) (int32, bool) {
	var owned int32
	for _, item := range m.possessions {
		if store.HasPossession(v.user, item.possessionType, item.possessionId, 1) {
			owned++
		}
	}

	return owned, true
}
