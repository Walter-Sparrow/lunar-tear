package missionflow

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

//go:embed targets.json
var targetsJSON []byte

type target struct {
	Domain        model.MissionTargetDomain `json:"domain"`
	Ids           []int32                   `json:"ids"`
	BoardGroupIds []int32                   `json:"boardGroupIds"`
	LabelType     int32                     `json:"labelType"`
	AutoResetType model.AutoResetType       `json:"autoResetType"`
	Words         []string                  `json:"words"`
	TutorialTypes []model.TutorialType      `json:"tutorialTypes"`
	Rule          model.MissionTargetRule   `json:"rule"`
	Loadout       *target                   `json:"loadout"`
	Only          *target                   `json:"only"`
	All           *target                   `json:"all"`
}

type targets struct {
	OptionGroups map[string]target                     `json:"optionGroups"`
	Details      map[int32]target                      `json:"details"`
	Conditions   map[int32]masterdata.WebviewCondition `json:"conditions"`
	Hidden       map[string][]int32                    `json:"hidden"`
}

func loadTargets() (*targets, error) {
	var t targets
	if err := json.Unmarshal(targetsJSON, &t); err != nil {
		return nil, fmt.Errorf("parse targets: %w", err)
	}

	return &t, nil
}

func (t *targets) resolveGachaIds(entries []store.GachaCatalogEntry) {
	for key, resolved := range t.OptionGroups {
		if resolved.Domain != model.MissionTargetDomainGacha {
			continue
		}

		for _, entry := range entries {
			byLabel := resolved.LabelType != 0 && entry.GachaLabelType == resolved.LabelType
			byReset := resolved.AutoResetType != 0 && model.AutoResetType(entry.GachaAutoResetType) == resolved.AutoResetType
			if byLabel || byReset {
				resolved.Ids = append(resolved.Ids, entry.GachaId)
			}
		}

		if len(resolved.Ids) == 0 {
			delete(t.OptionGroups, key)
			continue
		}

		t.OptionGroups[key] = resolved
	}
}

func (t *targets) resolveShopItemIds(itemIdsByShop map[int32][]int32) {
	for key, resolved := range t.OptionGroups {
		if resolved.Domain != model.MissionTargetDomainShop {
			continue
		}

		var itemIds []int32
		for _, shopId := range resolved.Ids {
			itemIds = append(itemIds, itemIdsByShop[shopId]...)
		}

		if len(itemIds) == 0 {
			delete(t.OptionGroups, key)
			continue
		}

		resolved.Ids = itemIds
		t.OptionGroups[key] = resolved
	}
}

func (t *target) isLoadout() bool {
	return t != nil && (t.Domain == model.MissionTargetDomainLoadoutCostume || t.Domain == model.MissionTargetDomainLoadoutCharacter)
}

func (t *target) hasRule(rule model.MissionTargetRule) bool {
	return t != nil && t.Rule == rule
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

func (t *targets) lookupDetail(detailGroupId int32) (*target, bool) {
	resolved, ok := t.Details[detailGroupId]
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
