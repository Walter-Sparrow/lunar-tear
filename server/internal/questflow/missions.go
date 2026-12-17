package questflow

import (
	"math"
	"slices"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

type missionDeck struct {
	Known                bool
	CharacterIds         []int32
	SkillfulWeaponTypes  []int32
	MainWeaponAttributes []model.AttributeType
}

type missionInput struct {
	Deck   missionDeck
	Battle store.QuestBattleFacts
	Value  int32
	Values []int32
}

type missionVerdict struct {
	Met      bool
	Progress int32
}

type missionEvaluator func(in missionInput) missionVerdict

type missionEntry struct {
	MissionId int32
	Complete  bool
	WasClear  bool
	Verdict   missionVerdict
}

type missionSettlement struct {
	Cleared  []int32
	Complete []int32
}

var missionEvaluators = map[model.QuestMissionConditionType]missionEvaluator{
	model.QuestMissionConditionTypeLessThanOrEqualXPeopleNotAlive: battleAtMost(func(f store.QuestBattleFacts) int64 { return int64(f.CharacterDeathCount) }),
	model.QuestMissionConditionTypeMaxDamage:                      battleAtLeast(func(f store.QuestBattleFacts) int64 { return int64(f.MaxDamage) }),
	model.QuestMissionConditionTypeGreaterThanOrEqualXCostumeSkillUseCount: battleAtLeast(func(f store.QuestBattleFacts) int64 {
		return int64(f.CostumeSkillUseCount)
	}),
	model.QuestMissionConditionTypeGreaterThanOrEqualXWeaponSkillUseCount: battleAtLeast(func(f store.QuestBattleFacts) int64 {
		return int64(f.WeaponSkillUseCount)
	}),
	model.QuestMissionConditionTypeGreaterThanOrEqualXCompanionSkillUseCount: battleAtLeast(func(f store.QuestBattleFacts) int64 {
		return int64(f.CompanionSkillUseCount)
	}),
	model.QuestMissionConditionTypeLessThanOrEqualXCostumeSkillUseCount: battleAtMost(func(f store.QuestBattleFacts) int64 {
		return int64(f.CostumeSkillUseCount)
	}),
	model.QuestMissionConditionTypeLessThanOrEqualXWeaponSkillUseCount: battleAtMost(func(f store.QuestBattleFacts) int64 {
		return int64(f.WeaponSkillUseCount)
	}),
	model.QuestMissionConditionTypeLessThanOrEqualXCompanionSkillUseCount: battleAtMost(func(f store.QuestBattleFacts) int64 {
		return int64(f.CompanionSkillUseCount)
	}),
	model.QuestMissionConditionTypeCriticalCountGe: battleAtLeast(func(f store.QuestBattleFacts) int64 { return int64(f.CriticalCount) }),
	model.QuestMissionConditionTypeComboCountGe:    battleAtLeast(func(f store.QuestBattleFacts) int64 { return int64(f.MaxComboCount) }),
	model.QuestMissionConditionTypeMinHpPercentageGe: battleAtLeast(func(f store.QuestBattleFacts) int64 {
		return int64(f.MinHpPercent)
	}),
	model.QuestMissionConditionTypeWithoutRecoverySkill: battleAtMost(func(f store.QuestBattleFacts) int64 { return f.TotalRecoverPoint }),

	model.QuestMissionConditionTypeSpecifiedCharacterIsInDeck: deckRule(func(d missionDeck, in missionInput) bool {
		return slices.Contains(d.CharacterIds, in.Value)
	}),
	model.QuestMissionConditionTypeCharacterContainAll: deckRule(func(d missionDeck, in missionInput) bool {
		return containsAll(d.CharacterIds, in.Values)
	}),
	model.QuestMissionConditionTypeSpecifiedAttributeMainWeaponIsInDeck: deckRule(func(d missionDeck, in missionInput) bool {
		return slices.Contains(d.MainWeaponAttributes, model.AttributeType(in.Value))
	}),
	model.QuestMissionConditionTypeSpecifiedAttributeMainWeaponAllCharacter: deckRule(func(d missionDeck, in missionInput) bool {
		return len(d.MainWeaponAttributes) > 0 && !slices.ContainsFunc(d.MainWeaponAttributes, func(a model.AttributeType) bool {
			return a != model.AttributeType(in.Value)
		})
	}),
	model.QuestMissionConditionTypeCostumeSkillfulWeaponAnyCharacter: deckRule(func(d missionDeck, in missionInput) bool {
		return slices.Contains(d.SkillfulWeaponTypes, in.Value)
	}),
	model.QuestMissionConditionTypeCostumeSkillfulWeaponContainAll: deckRule(func(d missionDeck, in missionInput) bool {
		return containsAll(d.SkillfulWeaponTypes, in.Values)
	}),
	model.QuestMissionConditionTypeDeckCostumeNumLe: deckRule(func(d missionDeck, in missionInput) bool {
		return int32(len(d.CharacterIds)) <= in.Value
	}),
}

func battleAtLeast(measure func(store.QuestBattleFacts) int64) missionEvaluator {
	return func(in missionInput) missionVerdict {
		if !in.Battle.HasWaves() {
			return missionVerdict{Met: true}
		}

		value := measure(in.Battle)

		return missionVerdict{Met: value >= int64(in.Value), Progress: clampProgress(value)}
	}
}

func battleAtMost(measure func(store.QuestBattleFacts) int64) missionEvaluator {
	return func(in missionInput) missionVerdict {
		if !in.Battle.HasWaves() {
			return missionVerdict{Met: true}
		}

		value := measure(in.Battle)

		return missionVerdict{Met: value <= int64(in.Value), Progress: clampProgress(value)}
	}
}

func deckRule(rule func(deck missionDeck, in missionInput) bool) missionEvaluator {
	return func(in missionInput) missionVerdict {
		if !in.Deck.Known {
			return missionVerdict{Met: true}
		}

		return missionVerdict{Met: rule(in.Deck, in)}
	}
}

func containsAll(have, want []int32) bool {
	for _, v := range want {
		if !slices.Contains(have, v) {
			return false
		}
	}

	return len(want) > 0
}

func clampProgress(value int64) int32 {
	return int32(min(max(value, 0), math.MaxInt32))
}

func judgeMission(def masterdata.EntityMQuestMission, values []int32, deck missionDeck, battle store.QuestBattleFacts) missionVerdict {
	evaluate, ok := missionEvaluators[model.QuestMissionConditionType(def.QuestMissionConditionType)]
	if !ok {
		return missionVerdict{Met: true}
	}

	return evaluate(missionInput{Deck: deck, Battle: battle, Value: def.ConditionValue, Values: values})
}

func settleMissions(entries []missionEntry) missionSettlement {
	var settlement missionSettlement

	regularCount := 0
	allRegularClear := true
	for _, e := range entries {
		if e.Complete {
			continue
		}

		regularCount++
		if e.WasClear {
			continue
		}
		if e.Verdict.Met {
			settlement.Cleared = append(settlement.Cleared, e.MissionId)
			continue
		}
		allRegularClear = false
	}

	if regularCount == 0 || !allRegularClear {
		return settlement
	}

	for _, e := range entries {
		if e.Complete && !e.WasClear {
			settlement.Complete = append(settlement.Complete, e.MissionId)
		}
	}

	return settlement
}

func (h *QuestHandler) resolveMissionDeck(user *store.UserState, questId int32) missionDeck {
	if h.RentalQuestIds[questId] {
		return missionDeck{}
	}

	var deck missionDeck
	for _, slot := range store.ReadDeckSlots(user, model.DeckTypeQuest, user.Quests[questId].UserDeckNumber) {
		costume, ok := user.Costumes[slot.UserCostumeUuid]
		if !ok {
			continue
		}
		costumeDef, ok := h.CostumeById[costume.CostumeId]
		if !ok {
			continue
		}

		deck.Known = true
		deck.CharacterIds = append(deck.CharacterIds, costumeDef.CharacterId)
		deck.SkillfulWeaponTypes = append(deck.SkillfulWeaponTypes, costumeDef.SkillfulWeaponType)
		deck.MainWeaponAttributes = append(deck.MainWeaponAttributes, h.mainWeaponAttribute(user, slot.MainUserWeaponUuid))
	}

	return deck
}

func (h *QuestHandler) mainWeaponAttribute(user *store.UserState, userWeaponUuid string) model.AttributeType {
	weapon, ok := user.Weapons[userWeaponUuid]
	if !ok {
		return model.AttributeTypeUnknown
	}
	weaponDef, ok := h.WeaponById[weapon.WeaponId]
	if !ok {
		return model.AttributeTypeUnknown
	}

	return model.AttributeType(weaponDef.AttributeType)
}

func settleInvisibleMissions(entries []missionEntry) []int32 {
	var cleared []int32
	for _, e := range entries {
		if !e.WasClear && e.Verdict.Met {
			cleared = append(cleared, e.MissionId)
		}
	}

	return cleared
}

func (h *QuestHandler) judgeQuestMissions(user *store.UserState, questId int32) []missionEntry {
	return h.judgeMissionIds(user, questId, h.MissionIdsByQuestId[questId])
}

func (h *QuestHandler) judgeMissionIds(user *store.UserState, questId int32, missionIds []int32) []missionEntry {
	deck := h.resolveMissionDeck(user, questId)
	battle := store.QuestBattleFor(user, questId)

	var entries []missionEntry
	for _, missionId := range missionIds {
		def, ok := h.MissionById[missionId]
		if !ok {
			continue
		}

		entries = append(entries, missionEntry{
			MissionId: missionId,
			Complete:  model.QuestMissionConditionType(def.QuestMissionConditionType) == model.QuestMissionConditionTypeComplete,
			WasClear:  user.QuestMissions[store.QuestMissionKey{QuestId: questId, QuestMissionId: missionId}].IsClear,
			Verdict:   judgeMission(def, h.MissionConditionValuesByGroupId[def.QuestMissionConditionValueGroupId], deck, battle),
		})
	}

	return entries
}

func (h *QuestHandler) recordQuestMissions(user *store.UserState, questId int32, isVictory bool, nowMillis int64) {
	entries := h.judgeQuestMissions(user, questId)
	battle := store.QuestBattleFor(user, questId)

	var settlement missionSettlement
	if isVictory {
		settlement = settleMissions(entries)
	}

	for _, e := range entries {
		key := store.QuestMissionKey{QuestId: questId, QuestMissionId: e.MissionId}
		mission := user.QuestMissions[key]
		mission.QuestId = questId
		mission.QuestMissionId = e.MissionId

		if battle.HasWaves() && !e.Complete {
			mission.ProgressValue = e.Verdict.Progress
		}
		if slices.Contains(settlement.Cleared, e.MissionId) || slices.Contains(settlement.Complete, e.MissionId) {
			mission.IsClear = true
			mission.LatestClearDatetime = nowMillis
		}

		user.QuestMissions[key] = mission
	}

	h.recordInvisibleMissions(user, questId, isVictory, nowMillis)

	store.ResetQuestBattle(user, 0)
}

func (h *QuestHandler) recordInvisibleMissions(user *store.UserState, questId int32, isVictory bool, nowMillis int64) {
	entries := h.judgeMissionIds(user, questId, h.InvisibleMissionIdsByQuestId[questId])
	battle := store.QuestBattleFor(user, questId)

	var cleared []int32
	if isVictory {
		cleared = settleInvisibleMissions(entries)
	}

	for _, e := range entries {
		key := store.QuestMissionKey{QuestId: questId, QuestMissionId: e.MissionId}
		mission := user.QuestMissions[key]
		mission.QuestId = questId
		mission.QuestMissionId = e.MissionId

		if battle.HasWaves() {
			mission.ProgressValue = e.Verdict.Progress
		}
		if slices.Contains(cleared, e.MissionId) {
			mission.IsClear = true
			mission.LatestClearDatetime = nowMillis
		}

		user.QuestMissions[key] = mission
	}
}
