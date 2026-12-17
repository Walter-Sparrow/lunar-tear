package questflow

import (
	"slices"
	"testing"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

func battleOf(f store.QuestBattleFacts) store.QuestBattleFacts {
	f.WaveCount = 1

	return f
}

func TestMissionEvaluators(t *testing.T) {
	deck := missionDeck{
		Known:                true,
		CharacterIds:         []int32{1008, 1009, 1013},
		SkillfulWeaponTypes:  []int32{1, 5, 5},
		MainWeaponAttributes: []model.AttributeType{model.AttributeTypeFire, model.AttributeTypeFire, model.AttributeTypeDark},
	}
	allFire := missionDeck{
		Known:                true,
		CharacterIds:         []int32{1008},
		MainWeaponAttributes: []model.AttributeType{model.AttributeTypeFire, model.AttributeTypeFire},
	}

	cases := []struct {
		name         string
		condition    model.QuestMissionConditionType
		value        int32
		values       []int32
		deck         missionDeck
		battle       store.QuestBattleFacts
		met          bool
		wantProgress int32
	}{
		{"deaths at the limit", model.QuestMissionConditionTypeLessThanOrEqualXPeopleNotAlive, 1, nil, deck, battleOf(store.QuestBattleFacts{CharacterDeathCount: 1}), true, 1},
		{"deaths over the limit", model.QuestMissionConditionTypeLessThanOrEqualXPeopleNotAlive, 1, nil, deck, battleOf(store.QuestBattleFacts{CharacterDeathCount: 2}), false, 2},
		{"no deaths allowed and none", model.QuestMissionConditionTypeLessThanOrEqualXPeopleNotAlive, 0, nil, deck, battleOf(store.QuestBattleFacts{}), true, 0},
		{"max damage at the value", model.QuestMissionConditionTypeMaxDamage, 300, nil, deck, battleOf(store.QuestBattleFacts{MaxDamage: 300}), true, 300},
		{"max damage under the value", model.QuestMissionConditionTypeMaxDamage, 300, nil, deck, battleOf(store.QuestBattleFacts{MaxDamage: 299}), false, 299},
		{"costume skills at the value", model.QuestMissionConditionTypeGreaterThanOrEqualXCostumeSkillUseCount, 1, nil, deck, battleOf(store.QuestBattleFacts{CostumeSkillUseCount: 1}), true, 1},
		{"costume skills under the value", model.QuestMissionConditionTypeGreaterThanOrEqualXCostumeSkillUseCount, 1, nil, deck, battleOf(store.QuestBattleFacts{}), false, 0},
		{"weapon skills at the value", model.QuestMissionConditionTypeGreaterThanOrEqualXWeaponSkillUseCount, 2, nil, deck, battleOf(store.QuestBattleFacts{WeaponSkillUseCount: 2}), true, 2},
		{"weapon skills under the value", model.QuestMissionConditionTypeGreaterThanOrEqualXWeaponSkillUseCount, 2, nil, deck, battleOf(store.QuestBattleFacts{WeaponSkillUseCount: 1}), false, 1},
		{"companion skills at the value", model.QuestMissionConditionTypeGreaterThanOrEqualXCompanionSkillUseCount, 1, nil, deck, battleOf(store.QuestBattleFacts{CompanionSkillUseCount: 1}), true, 1},
		{"companion skills under the value", model.QuestMissionConditionTypeGreaterThanOrEqualXCompanionSkillUseCount, 1, nil, deck, battleOf(store.QuestBattleFacts{}), false, 0},
		{"costume skills at the cap", model.QuestMissionConditionTypeLessThanOrEqualXCostumeSkillUseCount, 5, nil, deck, battleOf(store.QuestBattleFacts{CostumeSkillUseCount: 5}), true, 5},
		{"costume skills over the cap", model.QuestMissionConditionTypeLessThanOrEqualXCostumeSkillUseCount, 5, nil, deck, battleOf(store.QuestBattleFacts{CostumeSkillUseCount: 6}), false, 6},
		{"weapon skills at the cap", model.QuestMissionConditionTypeLessThanOrEqualXWeaponSkillUseCount, 10, nil, deck, battleOf(store.QuestBattleFacts{WeaponSkillUseCount: 10}), true, 10},
		{"weapon skills over the cap", model.QuestMissionConditionTypeLessThanOrEqualXWeaponSkillUseCount, 10, nil, deck, battleOf(store.QuestBattleFacts{WeaponSkillUseCount: 11}), false, 11},
		{"companion skills at the cap", model.QuestMissionConditionTypeLessThanOrEqualXCompanionSkillUseCount, 1, nil, deck, battleOf(store.QuestBattleFacts{CompanionSkillUseCount: 1}), true, 1},
		{"companion skills over the cap", model.QuestMissionConditionTypeLessThanOrEqualXCompanionSkillUseCount, 1, nil, deck, battleOf(store.QuestBattleFacts{CompanionSkillUseCount: 2}), false, 2},
		{"criticals at the value", model.QuestMissionConditionTypeCriticalCountGe, 5, nil, deck, battleOf(store.QuestBattleFacts{CriticalCount: 5}), true, 5},
		{"criticals under the value", model.QuestMissionConditionTypeCriticalCountGe, 5, nil, deck, battleOf(store.QuestBattleFacts{CriticalCount: 4}), false, 4},
		{"combo at the value", model.QuestMissionConditionTypeComboCountGe, 15, nil, deck, battleOf(store.QuestBattleFacts{MaxComboCount: 15}), true, 15},
		{"combo under the value", model.QuestMissionConditionTypeComboCountGe, 15, nil, deck, battleOf(store.QuestBattleFacts{MaxComboCount: 14}), false, 14},
		{"hp at the value", model.QuestMissionConditionTypeMinHpPercentageGe, 80, nil, deck, battleOf(store.QuestBattleFacts{MinHpPercent: 80}), true, 80},
		{"hp under the value", model.QuestMissionConditionTypeMinHpPercentageGe, 80, nil, deck, battleOf(store.QuestBattleFacts{MinHpPercent: 79}), false, 79},
		{"no recovery", model.QuestMissionConditionTypeWithoutRecoverySkill, 0, nil, deck, battleOf(store.QuestBattleFacts{}), true, 0},
		{"some recovery", model.QuestMissionConditionTypeWithoutRecoverySkill, 0, nil, deck, battleOf(store.QuestBattleFacts{TotalRecoverPoint: 1}), false, 1},
		{"character in deck", model.QuestMissionConditionTypeSpecifiedCharacterIsInDeck, 1009, nil, deck, battleOf(store.QuestBattleFacts{}), true, 0},
		{"character not in deck", model.QuestMissionConditionTypeSpecifiedCharacterIsInDeck, 1010, nil, deck, battleOf(store.QuestBattleFacts{}), false, 0},
		{"all characters in deck", model.QuestMissionConditionTypeCharacterContainAll, 0, []int32{1008, 1013}, deck, battleOf(store.QuestBattleFacts{}), true, 0},
		{"one character missing", model.QuestMissionConditionTypeCharacterContainAll, 0, []int32{1008, 1019}, deck, battleOf(store.QuestBattleFacts{}), false, 0},
		{"main weapon attribute present", model.QuestMissionConditionTypeSpecifiedAttributeMainWeaponIsInDeck, int32(model.AttributeTypeDark), nil, deck, battleOf(store.QuestBattleFacts{}), true, 0},
		{"main weapon attribute absent", model.QuestMissionConditionTypeSpecifiedAttributeMainWeaponIsInDeck, int32(model.AttributeTypeLight), nil, deck, battleOf(store.QuestBattleFacts{}), false, 0},
		{"all main weapons share the attribute", model.QuestMissionConditionTypeSpecifiedAttributeMainWeaponAllCharacter, int32(model.AttributeTypeFire), nil, allFire, battleOf(store.QuestBattleFacts{}), true, 0},
		{"one main weapon differs", model.QuestMissionConditionTypeSpecifiedAttributeMainWeaponAllCharacter, int32(model.AttributeTypeFire), nil, deck, battleOf(store.QuestBattleFacts{}), false, 0},
		{"skilful weapon of any character", model.QuestMissionConditionTypeCostumeSkillfulWeaponAnyCharacter, 5, nil, deck, battleOf(store.QuestBattleFacts{}), true, 0},
		{"skilful weapon of no character", model.QuestMissionConditionTypeCostumeSkillfulWeaponAnyCharacter, 2, nil, deck, battleOf(store.QuestBattleFacts{}), false, 0},
		{"all skilful weapons covered", model.QuestMissionConditionTypeCostumeSkillfulWeaponContainAll, 0, []int32{1, 5}, deck, battleOf(store.QuestBattleFacts{}), true, 0},
		{"one skilful weapon uncovered", model.QuestMissionConditionTypeCostumeSkillfulWeaponContainAll, 0, []int32{1, 3}, deck, battleOf(store.QuestBattleFacts{}), false, 0},
		{"deck size at the limit", model.QuestMissionConditionTypeDeckCostumeNumLe, 3, nil, deck, battleOf(store.QuestBattleFacts{}), true, 0},
		{"deck size over the limit", model.QuestMissionConditionTypeDeckCostumeNumLe, 2, nil, deck, battleOf(store.QuestBattleFacts{}), false, 0},
	}

	for _, c := range cases {
		got := missionEvaluators[c.condition](missionInput{Deck: c.deck, Battle: c.battle, Value: c.value, Values: c.values})

		if got.Met != c.met || got.Progress != c.wantProgress {
			t.Errorf("%s: got %+v, want met=%v progress=%d", c.name, got, c.met, c.wantProgress)
		}
	}
}

func TestMissionEvaluatorsWithoutFacts(t *testing.T) {
	battleConditions := []model.QuestMissionConditionType{
		model.QuestMissionConditionTypeLessThanOrEqualXPeopleNotAlive,
		model.QuestMissionConditionTypeMaxDamage,
		model.QuestMissionConditionTypeGreaterThanOrEqualXWeaponSkillUseCount,
		model.QuestMissionConditionTypeMinHpPercentageGe,
		model.QuestMissionConditionTypeWithoutRecoverySkill,
	}
	for _, condition := range battleConditions {
		got := missionEvaluators[condition](missionInput{Deck: missionDeck{Known: true}, Value: 1_000_000})
		if !got.Met {
			t.Errorf("condition %d without waves: not met", condition)
		}
	}

	deckConditions := []model.QuestMissionConditionType{
		model.QuestMissionConditionTypeSpecifiedCharacterIsInDeck,
		model.QuestMissionConditionTypeSpecifiedAttributeMainWeaponIsInDeck,
		model.QuestMissionConditionTypeDeckCostumeNumLe,
	}
	for _, condition := range deckConditions {
		got := missionEvaluators[condition](missionInput{Battle: battleOf(store.QuestBattleFacts{}), Value: 99})
		if !got.Met {
			t.Errorf("condition %d with unknown deck: not met", condition)
		}
	}
}

func TestJudgeMissionUnevaluatedTypeClears(t *testing.T) {
	def := masterdata.EntityMQuestMission{QuestMissionConditionType: int32(model.QuestMissionConditionTypeSpecifiedCostumeIsInDeck), ConditionValue: 1}

	got := judgeMission(def, nil, missionDeck{Known: true}, battleOf(store.QuestBattleFacts{}))

	if !got.Met {
		t.Errorf("unevaluated type: not met")
	}
}

func TestSettleMissions(t *testing.T) {
	met := missionVerdict{Met: true}
	failed := missionVerdict{}

	cases := []struct {
		name         string
		entries      []missionEntry
		wantCleared  []int32
		wantComplete []int32
	}{
		{
			"all met clears everything",
			[]missionEntry{{MissionId: 1, Verdict: met}, {MissionId: 2, Verdict: met}, {MissionId: 9, Complete: true}},
			[]int32{1, 2}, []int32{9},
		},
		{
			"a failed mission blocks the completion bonus",
			[]missionEntry{{MissionId: 1, Verdict: met}, {MissionId: 2, Verdict: failed}, {MissionId: 9, Complete: true}},
			[]int32{1}, nil,
		},
		{
			"an earlier clear stays cleared and is not paid again",
			[]missionEntry{{MissionId: 1, WasClear: true, Verdict: failed}, {MissionId: 2, Verdict: met}, {MissionId: 9, Complete: true}},
			[]int32{2}, []int32{9},
		},
		{
			"completion pays when the last mission is cleared on a later run",
			[]missionEntry{{MissionId: 1, WasClear: true, Verdict: failed}, {MissionId: 2, WasClear: true, Verdict: failed}, {MissionId: 9, Complete: true}},
			nil, []int32{9},
		},
		{
			"completion already cleared is not paid again",
			[]missionEntry{{MissionId: 1, Verdict: met}, {MissionId: 9, Complete: true, WasClear: true}},
			[]int32{1}, nil,
		},
		{
			"no regular missions pays nothing",
			[]missionEntry{{MissionId: 9, Complete: true}},
			nil, nil,
		},
	}

	for _, c := range cases {
		got := settleMissions(c.entries)

		if !slices.Equal(got.Cleared, c.wantCleared) || !slices.Equal(got.Complete, c.wantComplete) {
			t.Errorf("%s: got %+v, want cleared=%v complete=%v", c.name, got, c.wantCleared, c.wantComplete)
		}
	}
}

func TestSettleInvisibleMissions(t *testing.T) {
	entries := []missionEntry{
		{MissionId: 50001, Verdict: missionVerdict{Met: true}},
		{MissionId: 50002, Verdict: missionVerdict{Met: false}},
		{MissionId: 50003, WasClear: true, Verdict: missionVerdict{Met: false}},
		{MissionId: 50004, WasClear: true, Verdict: missionVerdict{Met: true}},
	}

	got := settleInvisibleMissions(entries)

	if !slices.Equal(got, []int32{50001}) {
		t.Errorf("cleared = %v, want [50001]", got)
	}
}
