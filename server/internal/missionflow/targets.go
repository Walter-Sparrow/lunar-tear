package missionflow

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"

	"lunar-tear/server/internal/model"
)

//go:embed targets.json
var targetsJSON []byte

type target struct {
	Domain        model.MissionTargetDomain `json:"domain"`
	Ids           []int32                   `json:"ids"`
	BoardGroupIds []int32                   `json:"boardGroupIds"`
}

type targets struct {
	OptionGroups map[string]target  `json:"optionGroups"`
	Hidden       map[string][]int32 `json:"hidden"`
}

func loadTargets() (*targets, error) {
	var t targets
	if err := json.Unmarshal(targetsJSON, &t); err != nil {
		return nil, fmt.Errorf("parse targets: %w", err)
	}

	return &t, nil
}

func (t *target) contains(id int32) bool {
	return t == nil || slices.Contains(t.Ids, id)
}

func (t *targets) lookup(conditionType model.MissionClearConditionType, optionGroupId int32) (*target, bool) {
	resolved, ok := t.OptionGroups[fmt.Sprintf("%d:%d", conditionType, optionGroupId)]
	if !ok {
		return nil, false
	}

	return &resolved, true
}

func (t *targets) hiddenMissionIds() map[int32]struct{} {
	hidden := make(map[int32]struct{})
	for _, ids := range t.Hidden {
		for _, id := range ids {
			hidden[id] = struct{}{}
		}
	}

	return hidden
}
