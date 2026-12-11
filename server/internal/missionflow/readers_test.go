package missionflow

import (
	"testing"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

func TestReleasedPanelsCountsOnlyPanelsOfTheBoard(t *testing.T) {
	mask := panelMask([]masterdata.EntityMCharacterBoardPanel{{SortOrder: 1}, {SortOrder: 2}, {SortOrder: 33}, {SortOrder: 64}})
	board := store.CharacterBoardState{
		PanelReleaseBit1: -1,
		PanelReleaseBit2: -2147483647,
		PanelReleaseBit3: 1,
	}

	if got, want := releasedPanels(board, mask), int32(2+2+0); got != want {
		t.Fatalf("releasedPanels = %d, want %d", got, want)
	}
}

func TestPanelMask(t *testing.T) {
	mask := panelMask([]masterdata.EntityMCharacterBoardPanel{{SortOrder: 1}, {SortOrder: 32}, {SortOrder: 33}, {SortOrder: 128}, {SortOrder: 129}})

	want := [4]uint32{1 | 1<<31, 1, 0, 1 << 31}
	if mask != want {
		t.Fatalf("panelMask = %v, want %v", mask, want)
	}
}

func TestHighestObserved(t *testing.T) {
	levels := map[int32]int32{1: 30, 2: 80, 3: 55}

	tests := []struct {
		name         string
		target       *target
		want         int32
		wantObserved bool
	}{
		{"no target takes every id", nil, 80, true},
		{"target takes its ids only", &target{Ids: []int32{1, 3}}, 55, true},
		{"target without raised ids", &target{Ids: []int32{9}}, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, observed := highestObserved(levels, tt.target)
			if got != tt.want || observed != tt.wantObserved {
				t.Fatalf("highestObserved = %d, %v; want %d, %v", got, observed, tt.want, tt.wantObserved)
			}
		})
	}
}

func TestTargetsLookup(t *testing.T) {
	resolved := &targets{OptionGroups: map[string]target{"40:197": {Ids: []int32{25002}}}}

	got, ok := resolved.lookup(model.MissionClearConditionTypeCostumeMaxLevel, 197)
	if !ok || len(got.Ids) != 1 || got.Ids[0] != 25002 {
		t.Fatalf("lookup = %+v, %v", got, ok)
	}

	if _, ok := resolved.lookup(model.MissionClearConditionTypeWeaponMaxLevel, 197); ok {
		t.Fatal("lookup resolved a group of another condition type")
	}
}

func TestEmbeddedTargetsParse(t *testing.T) {
	resolved, err := loadTargets()
	if err != nil {
		t.Fatal(err)
	}
	if len(resolved.OptionGroups) == 0 || len(resolved.hiddenMissionIds()) == 0 {
		t.Fatal("embedded targets are empty")
	}
}
