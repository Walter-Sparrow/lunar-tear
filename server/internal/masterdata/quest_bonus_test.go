package masterdata

import (
	"reflect"
	"testing"

	"lunar-tear/server/internal/model"
)

func testQuestBonusCatalog() *QuestBonusCatalog {
	return &QuestBonusCatalog{
		bonusById: map[int32]EntityMQuestBonus{
			1: {QuestBonusId: 1, QuestBonusWeaponGroupId: 10, QuestBonusCostumeSettingGroupId: 20, QuestBonusCharacterGroupId: 30},
		},
		weaponRows: map[int32][]EntityMQuestBonusWeaponGroup{
			10: {
				{WeaponId: 100, LimitBreakCountLowerLimit: 3, QuestBonusEffectGroupId: 1},
				{WeaponId: 100, LimitBreakCountLowerLimit: 4, QuestBonusEffectGroupId: 2},
				{WeaponId: 200, LimitBreakCountLowerLimit: 4, QuestBonusEffectGroupId: 1},
				{WeaponId: 300, LimitBreakCountLowerLimit: 0, QuestBonusEffectGroupId: 1, QuestBonusTermGroupId: 7},
			},
		},
		costumeRows: map[int32][]EntityMQuestBonusCostumeSettingGroup{
			20: {{CostumeId: 500, LimitBreakCountLowerLimit: 2, QuestBonusEffectGroupId: 3}},
		},
		characterRows: map[int32][]EntityMQuestBonusCharacterGroup{
			30: {{CharacterId: 1007, QuestBonusEffectGroupId: 1}, {CharacterId: 1008, QuestBonusEffectGroupId: 4}},
		},
		effectsByGroup: map[int32][]EntityMQuestBonusEffectGroup{
			1: {{SortOrder: 1, QuestBonusType: int32(model.QuestBonusTypeDropReward), QuestBonusEffectId: 11}},
			2: {
				{SortOrder: 1, QuestBonusType: int32(model.QuestBonusTypeDropReward), QuestBonusEffectId: 12},
				{SortOrder: 2, QuestBonusType: int32(model.QuestBonusTypeDropReward), QuestBonusEffectId: 13},
			},
			3: {
				{SortOrder: 1, QuestBonusType: int32(model.QuestBonusTypeAbility), QuestBonusEffectId: 14},
				{SortOrder: 2, QuestBonusType: int32(model.QuestBonusTypeDropReward), QuestBonusEffectId: 11},
			},
			4: {{SortOrder: 1, QuestBonusType: int32(model.QuestBonusTypeExp), QuestBonusEffectId: 15}},
		},
		expPermilById: map[int32]int32{15: 500},
		dropRewardById: map[int32]EntityMQuestBonusDropReward{
			11: {QuestBonusEffectId: 11, PossessionType: int32(model.PossessionTypeConsumableItem), PossessionId: 6055, AdditionalCount: 6},
			12: {QuestBonusEffectId: 12, PossessionType: int32(model.PossessionTypeConsumableItem), PossessionId: 6055, AdditionalCount: 30},
			13: {QuestBonusEffectId: 13, PossessionType: int32(model.PossessionTypeConsumableItem), PossessionId: 6056, AdditionalCount: 30},
		},
		termsByGroupId: map[int32][]EntityMQuestBonusTermGroup{
			7: {{StartDatetime: 1000, EndDatetime: 2000}},
		},
	}
}

func TestQuestBonusDropRewards(t *testing.T) {
	const (
		consumable = int32(model.PossessionTypeConsumableItem)
		now        = int64(1500)
	)
	small := EntityMQuestBonusDropReward{QuestBonusEffectId: 11, PossessionType: consumable, PossessionId: 6055, AdditionalCount: 6}
	big := EntityMQuestBonusDropReward{QuestBonusEffectId: 12, PossessionType: consumable, PossessionId: 6055, AdditionalCount: 30}
	bigSecond := EntityMQuestBonusDropReward{QuestBonusEffectId: 13, PossessionType: consumable, PossessionId: 6056, AdditionalCount: 30}

	tests := []struct {
		name    string
		questId int32
		deck    []QuestBonusDeckMember
		now     int64
		want    []EntityMQuestBonusDropReward
	}{
		{"quest without bonus", 99, []QuestBonusDeckMember{{Weapons: []QuestBonusWeapon{{WeaponId: 100, LimitBreakCount: 4}}}}, now, nil},
		{"weapon matches its exact limit break", 1, []QuestBonusDeckMember{{Weapons: []QuestBonusWeapon{{WeaponId: 100, LimitBreakCount: 3}}}}, now, []EntityMQuestBonusDropReward{small}},
		{"weapon above every listed limit break gets nothing", 1, []QuestBonusDeckMember{{Weapons: []QuestBonusWeapon{{WeaponId: 100, LimitBreakCount: 5}}}}, now, nil},
		{"an effect group yields every drop in sort order", 1, []QuestBonusDeckMember{{Weapons: []QuestBonusWeapon{{WeaponId: 100, LimitBreakCount: 4}}}}, now, []EntityMQuestBonusDropReward{big, bigSecond}},
		{"several weapons add up", 1, []QuestBonusDeckMember{{Weapons: []QuestBonusWeapon{{WeaponId: 100, LimitBreakCount: 3}, {WeaponId: 200, LimitBreakCount: 4}, {WeaponId: 200, LimitBreakCount: 4}}}}, now, []EntityMQuestBonusDropReward{small, small, small}},
		{"every member counts", 1, []QuestBonusDeckMember{{Weapons: []QuestBonusWeapon{{WeaponId: 200, LimitBreakCount: 4}}}, {Weapons: []QuestBonusWeapon{{WeaponId: 200, LimitBreakCount: 4}}}}, now, []EntityMQuestBonusDropReward{small, small}},
		{"weapon inside its term", 1, []QuestBonusDeckMember{{Weapons: []QuestBonusWeapon{{WeaponId: 300, LimitBreakCount: 0}}}}, 1000, []EntityMQuestBonusDropReward{small}},
		{"weapon past the end of its term", 1, []QuestBonusDeckMember{{Weapons: []QuestBonusWeapon{{WeaponId: 300, LimitBreakCount: 0}}}}, 2000, nil},
		{"costume skips effects that are not drops", 1, []QuestBonusDeckMember{{CostumeId: 500, CostumeLimitBreakCount: 2}}, now, []EntityMQuestBonusDropReward{small}},
		{"character ignores limit break", 1, []QuestBonusDeckMember{{CharacterId: 1007}}, now, []EntityMQuestBonusDropReward{small}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := testQuestBonusCatalog().DropRewards(tt.questId, tt.deck, tt.now)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("DropRewards = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestQuestBonusCharacterExpPermil(t *testing.T) {
	tests := []struct {
		name        string
		questId     int32
		characterId int32
		want        int32
	}{
		{"character with an exp bonus", 1, 1008, 500},
		{"character whose bonus is a drop", 1, 1007, 0},
		{"character outside the group", 1, 1009, 0},
		{"quest without bonus", 99, 1008, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := testQuestBonusCatalog().CharacterExpPermil(tt.questId, tt.characterId, 1500)
			if got != tt.want {
				t.Errorf("CharacterExpPermil = %d, want %d", got, tt.want)
			}
		})
	}
}
