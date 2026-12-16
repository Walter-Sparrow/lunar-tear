package store

type QuestBattleFacts struct {
	QuestId                int32
	WaveCount              int32
	CharacterDeathCount    int32
	MaxDamage              int32
	CostumeSkillUseCount   int32
	WeaponSkillUseCount    int32
	CompanionSkillUseCount int32
	CriticalCount          int32
	MaxComboCount          int32
	TotalRecoverPoint      int64
	MinHpPercent           int32
}

type QuestBattleWave struct {
	CharacterDeathCount    int32
	MaxDamage              int32
	CostumeSkillUseCount   int32
	WeaponSkillUseCount    int32
	CompanionSkillUseCount int32
	CriticalCount          int32
	MaxComboCount          int32
	TotalRecoverPoint      int64
	MinHpPercent           int32
}

func (f QuestBattleFacts) HasWaves() bool {
	return f.WaveCount > 0
}

func ResetQuestBattle(user *UserState, questId int32) {
	user.QuestBattle = QuestBattleFacts{QuestId: questId}
}

func AddQuestBattleWave(user *UserState, wave QuestBattleWave) {
	f := &user.QuestBattle

	f.CharacterDeathCount += wave.CharacterDeathCount
	f.CostumeSkillUseCount += wave.CostumeSkillUseCount
	f.WeaponSkillUseCount += wave.WeaponSkillUseCount
	f.CompanionSkillUseCount += wave.CompanionSkillUseCount
	f.CriticalCount += wave.CriticalCount
	f.TotalRecoverPoint += wave.TotalRecoverPoint
	f.MaxDamage = max(f.MaxDamage, wave.MaxDamage)
	f.MaxComboCount = max(f.MaxComboCount, wave.MaxComboCount)

	if f.WaveCount == 0 {
		f.MinHpPercent = wave.MinHpPercent
	} else {
		f.MinHpPercent = min(f.MinHpPercent, wave.MinHpPercent)
	}
	f.WaveCount++
}

func QuestBattleFor(user *UserState, questId int32) QuestBattleFacts {
	if user.QuestBattle.QuestId != questId {
		return QuestBattleFacts{}
	}

	return user.QuestBattle
}
