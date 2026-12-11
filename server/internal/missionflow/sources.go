package missionflow

import (
	"math"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

type applyMode int

const (
	applySet applyMode = iota
	applyAdd
)

func (m applyMode) next(current, value int32) int32 {
	if m == applyAdd {
		return int32(min(int64(current)+int64(value), math.MaxInt32))
	}

	return value
}

type conditionSource struct {
	obtain      func(*updateView, *target) (int32, bool)
	mode        applyMode
	domain      model.MissionTargetDomain
	takesTarget bool
	needsTarget bool
}

var conditionSources = map[model.MissionClearConditionType]conditionSource{
	model.MissionClearConditionTypeUserLevel:                         {obtain: fromState(readUserLevel), mode: applySet},
	model.MissionClearConditionTypeUserLoginByCount:                  {obtain: fromState(readTotalLoginCount), mode: applySet},
	model.MissionClearConditionTypeMaxDeckPower:                      {obtain: fromState(readMaxDeckPower), mode: applySet},
	model.MissionClearConditionTypeCostumeMaxLevel:                   {obtain: observeRaisedCostumeLevel, mode: applySet, takesTarget: true},
	model.MissionClearConditionTypeWeaponMaxLevel:                    {obtain: observeRaisedWeaponLevel, mode: applySet, takesTarget: true},
	model.MissionClearConditionTypeCharacterBoardPanelReleaseByCount: {obtain: fromState(readReleasedPanels), mode: applySet, takesTarget: true},
	model.MissionClearConditionTypeReportCount:                       {obtain: fromState(readReportCount), mode: applySet},
	model.MissionClearConditionTypeCharacterRebirthCount:             {obtain: fromState(readRebirthCount), mode: applySet, takesTarget: true, needsTarget: true},

	model.MissionClearConditionTypeQuestClearByCount:                {obtain: counted(countQuestClears), mode: applyAdd, domain: model.MissionTargetDomainQuest, takesTarget: true},
	model.MissionClearConditionTypeConsumeStaminaAmount:             {obtain: counted(countQuestStamina), mode: applyAdd},
	model.MissionClearConditionTypeWeaponLimitBreakByCount:          {obtain: counted(countWeaponLimitBreaks), mode: applyAdd, domain: model.MissionTargetDomainWeapon, takesTarget: true},
	model.MissionClearConditionTypeCostumeLimitBreakByCount:         {obtain: counted(countCostumeLimitBreaks), mode: applyAdd, domain: model.MissionTargetDomainCostume, takesTarget: true},
	model.MissionClearConditionTypeWeaponEnhanceSkillByCount:        {obtain: counted(countWeaponSkillRises), mode: applyAdd, domain: model.MissionTargetDomainWeapon, takesTarget: true},
	model.MissionClearConditionTypeCostumeActiveSkillEnhanceByCount: {obtain: counted(countCostumeActiveSkillRises), mode: applyAdd, domain: model.MissionTargetDomainCostume, takesTarget: true},
	model.MissionClearConditionTypeCostumeAwakenCount:               {obtain: counted(countCostumeAwakens), mode: applyAdd, domain: model.MissionTargetDomainCostume, takesTarget: true},
	model.MissionClearConditionTypeWeaponAwakenCount:                {obtain: counted(countWeaponAwakens), mode: applyAdd},
	model.MissionClearConditionTypeWeaponEvolveByCount:              {obtain: counted(countWeaponEvolutions), mode: applyAdd, domain: model.MissionTargetDomainWeapon, takesTarget: true},
}

func fromState(read func(*updateView, *target) int32) func(*updateView, *target) (int32, bool) {
	return func(v *updateView, t *target) (int32, bool) {
		return read(v, t), true
	}
}

func counted(count func(*updateView, *target) int32) func(*updateView, *target) (int32, bool) {
	return func(v *updateView, t *target) (int32, bool) {
		delta := count(v, t)

		return delta, delta > 0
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
