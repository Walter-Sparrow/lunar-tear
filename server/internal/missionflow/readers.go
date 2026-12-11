package missionflow

import (
	"math/bits"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

type conditionSource struct {
	obtain      func(*updateView, *target) (int32, bool)
	takesTarget bool
	needsTarget bool
}

var conditionSources = map[model.MissionClearConditionType]conditionSource{
	model.MissionClearConditionTypeUserLevel:                         {obtain: fromState(readUserLevel)},
	model.MissionClearConditionTypeUserLoginByCount:                  {obtain: fromState(readTotalLoginCount)},
	model.MissionClearConditionTypeMaxDeckPower:                      {obtain: fromState(readMaxDeckPower)},
	model.MissionClearConditionTypeCostumeMaxLevel:                   {obtain: observeRaisedCostumeLevel, takesTarget: true},
	model.MissionClearConditionTypeWeaponMaxLevel:                    {obtain: observeRaisedWeaponLevel, takesTarget: true},
	model.MissionClearConditionTypeCharacterBoardPanelReleaseByCount: {obtain: fromState(readReleasedPanels), takesTarget: true},
	model.MissionClearConditionTypeReportCount:                       {obtain: fromState(readReportCount)},
	model.MissionClearConditionTypeCharacterRebirthCount:             {obtain: fromState(readRebirthCount), takesTarget: true, needsTarget: true},
}

func fromState(read func(*updateView, *target) int32) func(*updateView, *target) (int32, bool) {
	return func(v *updateView, t *target) (int32, bool) {
		return read(v, t), true
	}
}

type valueKey struct {
	conditionType model.MissionClearConditionType
	optionGroupId int32
}

type observation struct {
	value    int32
	observed bool
}

type updateView struct {
	before         *store.UserState
	user           *store.UserState
	cat            *Catalog
	values         map[valueKey]observation
	raisedCostumes map[int32]int32
	raisedWeapons  map[int32]int32
	groupPanels    map[int32]int32
}

func newUpdateView(before, after *store.UserState, cat *Catalog) *updateView {
	return &updateView{before: before, user: after, cat: cat, values: make(map[valueKey]observation)}
}

func (v *updateView) value(m *servedMission) (int32, bool) {
	key := valueKey{m.conditionType, m.optionGroupId}
	if cached, ok := v.values[key]; ok {
		return cached.value, cached.observed
	}

	value, observed := m.source.obtain(v, m.target)
	v.values[key] = observation{value, observed}

	return value, observed
}

func (v *updateView) raisedCostumeLevels() map[int32]int32 {
	if v.raisedCostumes == nil {
		v.raisedCostumes = make(map[int32]int32)
		for uuid, costume := range v.user.Costumes {
			if previous, existed := v.before.Costumes[uuid]; existed && costume.Level > previous.Level {
				v.raisedCostumes[costume.CostumeId] = max(v.raisedCostumes[costume.CostumeId], costume.Level)
			}
		}
	}

	return v.raisedCostumes
}

func (v *updateView) raisedWeaponLevels() map[int32]int32 {
	if v.raisedWeapons == nil {
		v.raisedWeapons = make(map[int32]int32)
		for uuid, weapon := range v.user.Weapons {
			if previous, existed := v.before.Weapons[uuid]; existed && weapon.Level > previous.Level {
				v.raisedWeapons[weapon.WeaponId] = max(v.raisedWeapons[weapon.WeaponId], weapon.Level)
			}
		}
	}

	return v.raisedWeapons
}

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

func observeRaisedCostumeLevel(v *updateView, t *target) (int32, bool) {
	return highestObserved(v.raisedCostumeLevels(), t)
}

func observeRaisedWeaponLevel(v *updateView, t *target) (int32, bool) {
	return highestObserved(v.raisedWeaponLevels(), t)
}

func highestObserved(levelById map[int32]int32, t *target) (int32, bool) {
	var best int32
	if t == nil {
		for _, level := range levelById {
			best = max(best, level)
		}

		return best, best > 0
	}

	for _, id := range t.Ids {
		best = max(best, levelById[id])
	}

	return best, best > 0
}

func releasedPanels(board store.CharacterBoardState, panelMask [4]uint32) int32 {
	fields := [4]int32{board.PanelReleaseBit1, board.PanelReleaseBit2, board.PanelReleaseBit3, board.PanelReleaseBit4}

	var count int
	for i, field := range fields {
		count += bits.OnesCount32(uint32(field) & panelMask[i])
	}

	return int32(count)
}
