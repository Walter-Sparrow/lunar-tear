package userdata

import (
	"sort"
	"sync/atomic"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/questflow"
	"lunar-tear/server/internal/store"
)

type Projector func(user store.UserState) string

var projectors = make(map[string]Projector)

// Built from one master data load and published whole, so a reload swaps it atomically.
type MasterRefs struct {
	questHandler           *questflow.QuestHandler
	costumeBonus           *masterdata.CostumeBonusCatalog
	labyrinth              *masterdata.LabyrinthCatalog
	webviewPanelMission    *masterdata.WebviewPanelMissionCatalog
	hiddenStory            masterdata.HiddenStoryRequirements
	gimmickOrnamentRefs    map[int32][]masterdata.GimmickOrnamentRef
	gimmickSequenceChains  map[int32][]int32
	hiddenGimmickSequences map[int32]bool
	gimmickSequenceRanks   map[int32]int
	birdGimmicks           map[int32]bool
	portalCageFruit        *masterdata.PortalCageFruit
}

var masterRefsPtr atomic.Pointer[MasterRefs]

func NewMasterRefs(h *questflow.QuestHandler, costumeBonus *masterdata.CostumeBonusCatalog, labyrinth *masterdata.LabyrinthCatalog, portalCageFruit *masterdata.PortalCageFruit) *MasterRefs {
	return &MasterRefs{
		questHandler:           h,
		costumeBonus:           costumeBonus,
		labyrinth:              labyrinth,
		webviewPanelMission:    masterdata.LoadWebviewPanelMissionCatalog(),
		hiddenStory:            masterdata.LoadHiddenStoryRequirements(),
		gimmickOrnamentRefs:    masterdata.LoadGimmickOrnamentRefs(),
		gimmickSequenceChains:  masterdata.LoadGimmickSequenceChains(),
		hiddenGimmickSequences: masterdata.LoadHiddenGimmickSequenceIDs(),
		gimmickSequenceRanks:   masterdata.LoadGimmickSequenceRanks(),
		birdGimmicks:           masterdata.LoadBirdGimmickIDs(),
		portalCageFruit:        portalCageFruit,
	}
}

func SetMasterRefs(r *MasterRefs) {
	masterRefsPtr.Store(r)
}

func masterRefs() *MasterRefs {
	return masterRefsPtr.Load()
}

func register(tableName string, fn Projector) {
	projectors[tableName] = fn
}

func registerStatic(tableNames ...string) {
	for _, name := range tableNames {
		projectors[name] = func(_ store.UserState) string { return "[]" }
	}
}

func projectTable(tableName string, user store.UserState) string {
	fn, ok := projectors[tableName]
	if !ok {
		return "[]"
	}
	s := fn(user)
	if s == "" {
		return "[]"
	}
	return s
}

func sortedStringKeys[T any](rows map[string]T) []string {
	keys := make([]string, 0, len(rows))
	for key := range rows {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func compareGimmickKey(a, b store.GimmickKey) int {
	if a.GimmickSequenceScheduleId != b.GimmickSequenceScheduleId {
		if a.GimmickSequenceScheduleId < b.GimmickSequenceScheduleId {
			return -1
		}
		return 1
	}
	if a.GimmickSequenceId != b.GimmickSequenceId {
		if a.GimmickSequenceId < b.GimmickSequenceId {
			return -1
		}
		return 1
	}
	if a.GimmickId < b.GimmickId {
		return -1
	}
	if a.GimmickId > b.GimmickId {
		return 1
	}
	return 0
}

func compareGimmickOrnamentKey(a, b store.GimmickOrnamentKey) int {
	if cmp := compareGimmickKey(
		store.GimmickKey{
			GimmickSequenceScheduleId: a.GimmickSequenceScheduleId,
			GimmickSequenceId:         a.GimmickSequenceId,
			GimmickId:                 a.GimmickId,
		},
		store.GimmickKey{
			GimmickSequenceScheduleId: b.GimmickSequenceScheduleId,
			GimmickSequenceId:         b.GimmickSequenceId,
			GimmickId:                 b.GimmickId,
		},
	); cmp != 0 {
		return cmp
	}
	if a.GimmickOrnamentIndex < b.GimmickOrnamentIndex {
		return -1
	}
	if a.GimmickOrnamentIndex > b.GimmickOrnamentIndex {
		return 1
	}
	return 0
}
