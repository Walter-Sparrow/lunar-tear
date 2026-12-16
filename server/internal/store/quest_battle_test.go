package store

import "testing"

func TestAddQuestBattleWave(t *testing.T) {
	user := &UserState{}
	ResetQuestBattle(user, 7)

	AddQuestBattleWave(user, QuestBattleWave{
		CharacterDeathCount: 1, MaxDamage: 500, CostumeSkillUseCount: 2, WeaponSkillUseCount: 3,
		CompanionSkillUseCount: 1, CriticalCount: 4, MaxComboCount: 12, TotalRecoverPoint: 10, MinHpPercent: 90,
	})
	AddQuestBattleWave(user, QuestBattleWave{
		CharacterDeathCount: 2, MaxDamage: 300, CostumeSkillUseCount: 1, WeaponSkillUseCount: 1,
		CompanionSkillUseCount: 0, CriticalCount: 3, MaxComboCount: 20, TotalRecoverPoint: 5, MinHpPercent: 100,
	})

	want := QuestBattleFacts{
		QuestId: 7, WaveCount: 2, CharacterDeathCount: 3, MaxDamage: 500, CostumeSkillUseCount: 3,
		WeaponSkillUseCount: 4, CompanionSkillUseCount: 1, CriticalCount: 7, MaxComboCount: 20,
		TotalRecoverPoint: 15, MinHpPercent: 90,
	}
	if user.QuestBattle != want {
		t.Errorf("facts = %+v, want %+v", user.QuestBattle, want)
	}
}

func TestQuestBattleFor(t *testing.T) {
	user := &UserState{}
	ResetQuestBattle(user, 7)
	AddQuestBattleWave(user, QuestBattleWave{MaxDamage: 1})

	if got := QuestBattleFor(user, 7); !got.HasWaves() {
		t.Errorf("facts of the quest being played are hidden")
	}
	if got := QuestBattleFor(user, 8); got.HasWaves() {
		t.Errorf("facts of another quest are visible")
	}

	ResetQuestBattle(user, 7)
	if got := QuestBattleFor(user, 7); got.HasWaves() {
		t.Errorf("facts survive a reset")
	}
}
