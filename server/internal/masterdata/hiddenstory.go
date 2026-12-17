package masterdata

import (
	"fmt"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/utils"
)

const maxEvaluateDepth = 16

type HiddenStoryRequirements struct {
	MissionIdsByGimmickId map[int32][]int32
}

func LoadHiddenStoryRequirements() (HiddenStoryRequirements, error) {
	gimmicks, err := utils.ReadTable[EntityMGimmick]("m_gimmick")
	if err != nil {
		return HiddenStoryRequirements{}, fmt.Errorf("load gimmick table: %w", err)
	}

	conditions, err := utils.ReadTable[EntityMEvaluateCondition]("m_evaluate_condition")
	if err != nil {
		return HiddenStoryRequirements{}, fmt.Errorf("load evaluate condition table: %w", err)
	}

	valueGroups, err := utils.ReadTable[EntityMEvaluateConditionValueGroup]("m_evaluate_condition_value_group")
	if err != nil {
		return HiddenStoryRequirements{}, fmt.Errorf("load evaluate condition value group table: %w", err)
	}

	condById := make(map[int32]EntityMEvaluateCondition, len(conditions))
	for _, c := range conditions {
		condById[c.EvaluateConditionId] = c
	}

	valuesByGroup := make(map[int32]map[int32]int64)
	for _, vg := range valueGroups {
		if valuesByGroup[vg.EvaluateConditionValueGroupId] == nil {
			valuesByGroup[vg.EvaluateConditionValueGroupId] = make(map[int32]int64)
		}
		valuesByGroup[vg.EvaluateConditionValueGroupId][vg.GroupIndex] = vg.Value
	}

	var missionIdsOf func(conditionId int32, depth int) []int32
	missionIdsOf = func(conditionId int32, depth int) []int32 {
		condition, ok := condById[conditionId]
		if !ok || depth > maxEvaluateDepth {
			return nil
		}

		values := valuesByGroup[condition.EvaluateConditionValueGroupId]

		switch model.EvaluateConditionFunctionType(condition.EvaluateConditionFunctionType) {
		case model.EvaluateConditionFunctionTypeRecursion:
			var ids []int32
			for _, subConditionId := range values {
				ids = append(ids, missionIdsOf(int32(subConditionId), depth+1)...)
			}

			return ids
		case model.EvaluateConditionFunctionTypeMissionClear:
			if missionId, ok := values[defaultGroupIndex]; ok {
				return []int32{int32(missionId)}
			}
		}

		return nil
	}

	requirements := HiddenStoryRequirements{MissionIdsByGimmickId: make(map[int32][]int32)}
	for _, gimmick := range gimmicks {
		if model.GimmickType(gimmick.GimmickType) != model.GimmickTypeReport {
			continue
		}

		if ids := missionIdsOf(gimmick.ClearEvaluateConditionId, 0); len(ids) > 0 {
			requirements.MissionIdsByGimmickId[gimmick.GimmickId] = ids
		}
	}

	return requirements, nil
}
