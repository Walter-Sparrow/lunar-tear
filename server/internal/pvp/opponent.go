package pvp

import (
	"cmp"
	"slices"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/costumebonus"
	"lunar-tear/server/internal/deckpower"
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

type OpponentCatalogs struct {
	Opponent       *masterdata.PvpOpponentCatalog
	Costume        *masterdata.CostumeCatalog
	CostumeBonus   *masterdata.CostumeBonusCatalog
	CharacterBoard *masterdata.CharacterBoardCatalog
	Weapon         *masterdata.WeaponCatalog
	Parts          *masterdata.PartsCatalog
	Companion      *masterdata.CompanionCatalog
	DeckPower      *masterdata.DeckPowerCatalog
}

type OpponentCard struct {
	DeckPower                int32
	MainWeaponAttributeTypes []int32
	CostumeIds               []int32
	MostPowerfulCostumeId    int32
}

type deckSlot struct {
	character     store.DeckCharacterState
	costume       store.CostumeState
	costumeMaster masterdata.EntityMCostume
	weapon        store.WeaponState
	weaponMaster  masterdata.EntityMWeapon
}

type statRow struct {
	calc  model.StatusCalculationType
	stats costumebonus.Stats
}

var statusCalculationTypes = []model.StatusCalculationType{
	model.StatusCalculationTypeAdd,
	model.StatusCalculationTypeMultiply,
}

func OpponentDeck(user store.UserState, key store.DeckKey, cat OpponentCatalogs) []*pb.PvpDeckCharacter {
	slots := sendableSlots(user, key, cat)
	levelBonuses := costumebonus.LevelBonusesByCharacter(cat.CostumeBonus, user.Costumes)
	lotteryStatusUps := costumebonus.LotteryStatusUpsByCostume(cat.CostumeBonus, user.Costumes, user.CostumeLotteryEffects)
	lotteryAbilities := costumebonus.LotteryAbilities(cat.CostumeBonus, user.Costumes, user.CostumeLotteryEffects)

	deck := make([]*pb.PvpDeckCharacter, 0, len(slots))
	for _, slot := range slots {
		characterId := slot.costumeMaster.CharacterId
		costumeUuid := slot.costume.UserCostumeUuid

		opponent := &pb.PvpDeckCharacter{
			Costume: &pb.CostumeInfo{
				CostumeId:                             slot.costume.CostumeId,
				LimitBreakCount:                       slot.costume.LimitBreakCount,
				Level:                                 slot.costume.Level,
				ActiveSkillLevel:                      max(user.CostumeActiveSkills[costumeUuid].Level, 1),
				CharacterLevel:                        user.Characters[characterId].Level,
				CostumeLotteryEffectUnlockedSlotCount: slot.costume.CostumeLotteryEffectUnlockedSlotCount,
			},
			Companion:                     companionInfo(user, slot.character, cat),
			MainWeapon:                    weaponInfo(user, slot.weapon, slot.weaponMaster, cat),
			CharacterBoardAbilities:       characterBoardAbilities(user, characterId, cat),
			CharacterBoardStatusUps:       convertRows(boardRows(user, characterId), characterBoardStatusUp),
			CostumeLevelBonusStatusUps:    convertRows(bonusRowsOf(levelBonuses, characterId), costumeLevelBonusStatusUp),
			AwakenAbilities:               costumeAwakenAbilities(slot.costume, cat),
			AwakenStatusUps:               convertRows(costumeAwakenRows(user, costumeUuid), awakenStatusUp),
			Thought:                       &pb.ThoughtInfo{ThoughtId: resolvedThoughtId(user, slot.character, cat)},
			StainedGlassStatusUps:         convertRows(stainedGlassRows(user, slot.costumeMaster, cat), stainedGlassStatusUp),
			CostumeLotteryEffectStatusUps: convertRows(bonusRowsOf(lotteryStatusUps, costumeUuid), costumeLotteryEffectStatusUp),
		}

		for _, ability := range lotteryAbilities {
			if ability.UserCostumeUuid == costumeUuid && cat.Opponent.AbilityResolves(ability.AbilityId, ability.AbilityLevel) {
				opponent.CostumeLotteryEffectAbilities = append(opponent.CostumeLotteryEffectAbilities, &pb.CostumeLotteryEffectAbilityInfo{AbilityId: ability.AbilityId, Level: ability.AbilityLevel})
			}
		}

		for _, uuid := range user.DeckSubWeapons[slot.character.UserDeckCharacterUuid] {
			sub, ok := user.Weapons[uuid]
			subMaster, known := cat.Weapon.Weapons[sub.WeaponId]
			if ok && known {
				opponent.SubWeapon = append(opponent.SubWeapon, weaponInfo(user, sub, subMaster, cat))
			}
		}

		for _, uuid := range user.DeckParts[slot.character.UserDeckCharacterUuid] {
			if parts, ok := partsInfo(user, uuid, cat); ok {
				opponent.Parts = append(opponent.Parts, parts)
			}
		}

		deck = append(deck, opponent)
	}

	return deck
}

func OpponentCardOf(user store.UserState, key store.DeckKey, cat OpponentCatalogs) (OpponentCard, bool) {
	slots := sendableSlots(user, key, cat)
	if len(slots) == 0 {
		return OpponentCard{}, false
	}

	force := deckpower.Calculate(OpponentDeck(user, key, cat), cat.DeckPower)
	card := OpponentCard{DeckPower: force.Total}

	var highestPower int32
	for i, slot := range slots {
		card.MainWeaponAttributeTypes = append(card.MainWeaponAttributeTypes, slot.weaponMaster.AttributeType)
		card.CostumeIds = append(card.CostumeIds, slot.costume.CostumeId)
		if i == 0 || force.Characters[i] > highestPower {
			highestPower = force.Characters[i]
			card.MostPowerfulCostumeId = slot.costume.CostumeId
		}
	}

	return card, true
}

func sendableSlots(user store.UserState, key store.DeckKey, cat OpponentCatalogs) []deckSlot {
	var slots []deckSlot
	for _, uuid := range deckCharacterUuids(user.Decks[key]) {
		if slot, ok := resolveSlot(user, uuid, cat); ok {
			slots = append(slots, slot)
		}
	}

	return slots
}

// The client dereferences the costume and the main weapon without a null check, and looks the costume up in master data.
func resolveSlot(user store.UserState, deckCharacterUuid string, cat OpponentCatalogs) (deckSlot, bool) {
	character, hasCharacter := user.DeckCharacters[deckCharacterUuid]
	costume, hasCostume := user.Costumes[character.UserCostumeUuid]
	weapon, hasWeapon := user.Weapons[character.MainUserWeaponUuid]
	costumeMaster, knownCostume := cat.Costume.Costumes[costume.CostumeId]
	weaponMaster, knownWeapon := cat.Weapon.Weapons[weapon.WeaponId]
	if !hasCharacter || !hasCostume || !hasWeapon || !knownCostume || !knownWeapon {
		return deckSlot{}, false
	}

	return deckSlot{character, costume, costumeMaster, weapon, weaponMaster}, true
}

func companionInfo(user store.UserState, character store.DeckCharacterState, cat OpponentCatalogs) *pb.CompanionInfo {
	companion, ok := user.Companions[character.UserCompanionUuid]
	if _, known := cat.Companion.CompanionById[companion.CompanionId]; !ok || !known {
		return nil
	}

	return &pb.CompanionInfo{CompanionId: companion.CompanionId, Level: companion.Level}
}

func resolvedThoughtId(user store.UserState, character store.DeckCharacterState, cat OpponentCatalogs) int32 {
	thoughtId := user.Thoughts[character.UserThoughtUuid].ThoughtId
	thought, known := cat.Opponent.Thoughts[thoughtId]
	if !known || !cat.Opponent.AbilityResolves(thought.AbilityId, thought.AbilityLevel) {
		return 0
	}

	return thoughtId
}

func weaponInfo(user store.UserState, weapon store.WeaponState, master masterdata.EntityMWeapon, cat OpponentCatalogs) *pb.WeaponInfo {
	awakenAbility, awakenStatusUps := weaponAwaken(user, weapon, cat)

	return &pb.WeaponInfo{
		WeaponId:              weapon.WeaponId,
		LimitBreakCount:       weapon.LimitBreakCount,
		Level:                 weapon.Level,
		WeaponSkill:           weaponSkills(master, user.WeaponSkills[weapon.UserWeaponUuid], cat),
		WeaponAbility:         weaponAbilities(master, user.WeaponAbilities[weapon.UserWeaponUuid], cat),
		WeaponAwakenAbility:   awakenAbility,
		WeaponAwakenStatusUps: awakenStatusUps,
	}
}

func weaponAwaken(user store.UserState, weapon store.WeaponState, cat OpponentCatalogs) (*pb.AwakenAbilityInfo, []*pb.AwakenStatusUpInfo) {
	if _, awakened := user.WeaponAwakens[weapon.UserWeaponUuid]; !awakened {
		return &pb.AwakenAbilityInfo{}, nil
	}

	return weaponAwakenEffects(weapon.WeaponId, cat)
}

func weaponAwakenEffects(weaponId int32, cat OpponentCatalogs) (*pb.AwakenAbilityInfo, []*pb.AwakenStatusUpInfo) {
	ability := &pb.AwakenAbilityInfo{}

	var statusUps costumebonus.Bonus
	for _, effect := range cat.Opponent.WeaponAwakenEffects[cat.Weapon.AwakenByWeaponId[weaponId].WeaponAwakenEffectGroupId] {
		switch model.WeaponAwakenEffectType(effect.WeaponAwakenEffectType) {
		case model.WeaponAwakenEffectTypeAbility:
			row, ok := cat.Opponent.WeaponAwakenAbilities[effect.WeaponAwakenEffectId]
			if ok && cat.Opponent.AbilityResolves(row.AbilityId, row.AbilityLevel) {
				ability = &pb.AwakenAbilityInfo{AbilityId: row.AbilityId, Level: row.AbilityLevel}
			}
		case model.WeaponAwakenEffectTypeStatusUp:
			for _, row := range cat.Opponent.WeaponAwakenStatusUps[effect.WeaponAwakenEffectId] {
				statusUps.Accumulate(model.StatusCalculationType(row.StatusCalculationType), model.StatusKindType(row.StatusKindType), row.EffectValue)
			}
		}
	}

	return ability, convertRows(bonusRows(statusUps), awakenStatusUp)
}

func weaponSkills(master masterdata.EntityMWeapon, stored []store.WeaponSkillState, cat OpponentCatalogs) []*pb.WeaponSkillInfo {
	rows := cat.Weapon.SkillGroupsByGroupId[master.WeaponSkillGroupId]

	var skills []*pb.WeaponSkillInfo
	for _, skill := range sortedBySlot(stored, func(s store.WeaponSkillState) int32 { return s.SlotNumber }) {
		if i := slices.IndexFunc(rows, func(r masterdata.EntityMWeaponSkillGroup) bool { return r.SlotNumber == skill.SlotNumber }); i >= 0 {
			skills = append(skills, &pb.WeaponSkillInfo{SkillId: rows[i].SkillId, Level: skill.Level})
		}
	}

	return skills
}

func weaponAbilities(master masterdata.EntityMWeapon, stored []store.WeaponAbilityState, cat OpponentCatalogs) []*pb.WeaponAbilityInfo {
	rows := cat.Weapon.AbilityGroupsByGroupId[master.WeaponAbilityGroupId]

	var abilities []*pb.WeaponAbilityInfo
	for _, ability := range sortedBySlot(stored, func(a store.WeaponAbilityState) int32 { return a.SlotNumber }) {
		i := slices.IndexFunc(rows, func(r masterdata.EntityMWeaponAbilityGroup) bool { return r.SlotNumber == ability.SlotNumber })
		if i >= 0 && cat.Opponent.AbilityResolves(rows[i].AbilityId, ability.Level) {
			abilities = append(abilities, &pb.WeaponAbilityInfo{AbilityId: rows[i].AbilityId, Level: ability.Level})
		}
	}

	return abilities
}

func partsInfo(user store.UserState, uuid string, cat OpponentCatalogs) (*pb.PartsInfo, bool) {
	parts, ok := user.Parts[uuid]
	master, known := cat.Parts.PartsById[parts.PartsId]
	_, knownMain := cat.Parts.PartsStatusMainById[parts.PartsStatusMainId]
	if !ok || !known || !cat.Opponent.PartsGroupIds[master.PartsGroupId] || !knownMain {
		return nil, false
	}

	info := &pb.PartsInfo{PartsId: parts.PartsId, Level: parts.Level, PartsMainStatusId: parts.PartsStatusMainId}

	var subs []store.PartsStatusSubState
	for key, sub := range user.PartsStatusSubs {
		if key.UserPartsUuid == uuid {
			subs = append(subs, sub)
		}
	}

	for _, sub := range sortedBySlot(subs, func(s store.PartsStatusSubState) int32 { return s.StatusIndex }) {
		info.SubPartsStatus = append(info.SubPartsStatus, &pb.PartsSubStatusInfo{
			Level:                 sub.Level,
			StatusKindType:        sub.StatusKindType,
			StatusCalculationType: sub.StatusCalculationType,
			StatusChangeValue:     sub.StatusChangeValue,
		})
	}

	return info, true
}

func characterBoardAbilities(user store.UserState, characterId int32, cat OpponentCatalogs) []*pb.CharacterBoardAbilityInfo {
	var stored []store.CharacterBoardAbilityState
	for key, ability := range user.CharacterBoardAbilities {
		if key.CharacterId == characterId {
			stored = append(stored, ability)
		}
	}

	var abilities []*pb.CharacterBoardAbilityInfo
	for _, ability := range sortedBySlot(stored, func(a store.CharacterBoardAbilityState) int32 { return a.AbilityId }) {
		if cat.Opponent.AbilityResolves(ability.AbilityId, ability.Level) {
			abilities = append(abilities, &pb.CharacterBoardAbilityInfo{AbilityId: ability.AbilityId, Level: ability.Level})
		}
	}

	return abilities
}

func costumeAwakenAbilities(costume store.CostumeState, cat OpponentCatalogs) []*pb.AwakenAbilityInfo {
	steps := cat.Costume.AwakenEffectsByGroupAndStep[cat.Costume.AwakenByCostumeId[costume.CostumeId].CostumeAwakenEffectGroupId]

	var abilities []*pb.AwakenAbilityInfo
	for step := int32(1); step <= costume.AwakenCount; step++ {
		effect, ok := steps[step]
		if !ok || model.CostumeAwakenEffectType(effect.CostumeAwakenEffectType) != model.CostumeAwakenEffectTypeAbility {
			continue
		}
		ability, ok := cat.Opponent.CostumeAwakenAbilities[effect.CostumeAwakenEffectId]
		if ok && cat.Opponent.AbilityResolves(ability.AbilityId, ability.AbilityLevel) {
			abilities = append(abilities, &pb.AwakenAbilityInfo{AbilityId: ability.AbilityId, Level: ability.AbilityLevel})
		}
	}

	return abilities
}

func stainedGlassRows(user store.UserState, costume masterdata.EntityMCostume, cat OpponentCatalogs) []statRow {
	var total costumebonus.Bonus
	applied := false
	for itemId := range user.ImportantItems {
		glass, ok := cat.Opponent.StainedGlasses[cat.Opponent.StainedGlassByItemId[itemId]]
		if !ok || !stainedGlassTargets(cat.Opponent.StainedGlassTargets[glass.StainedGlassStatusUpTargetGroupId], costume) {
			continue
		}
		for _, row := range cat.Opponent.StainedGlassStatusUps[glass.StainedGlassStatusUpGroupId] {
			total.Accumulate(model.StatusCalculationType(row.StatusCalculationType), model.StatusKindType(row.StatusKindType), row.EffectValue)
		}
		applied = true
	}

	if !applied {
		return nil
	}

	return bonusRows(total)
}

func stainedGlassTargets(targets []masterdata.EntityMStainedGlassStatusUpTargetGroup, costume masterdata.EntityMCostume) bool {
	for _, target := range targets {
		switch model.StainedGlassStatusUpTargetType(target.StatusUpTargetType) {
		case model.StainedGlassStatusUpTargetTypeCharacter:
			if target.TargetValue == costume.CharacterId {
				return true
			}
		case model.StainedGlassStatusUpTargetTypeSkillfulWeapon:
			if target.TargetValue == costume.SkillfulWeaponType {
				return true
			}
		}
	}

	return false
}

func boardRows(user store.UserState, characterId int32) []statRow {
	var rows []statRow
	for _, calc := range statusCalculationTypes {
		if row, ok := user.CharacterBoardStatusUps[store.CharacterBoardStatusUpKey{CharacterId: characterId, StatusCalculationType: int32(calc)}]; ok {
			rows = append(rows, statRow{calc, costumebonus.Stats{Hp: row.Hp, Attack: row.Attack, Vitality: row.Vitality, Agility: row.Agility, CriticalRatio: row.CriticalRatio, CriticalAttack: row.CriticalAttack}})
		}
	}

	return rows
}

func costumeAwakenRows(user store.UserState, costumeUuid string) []statRow {
	var rows []statRow
	for _, calc := range statusCalculationTypes {
		if row, ok := user.CostumeAwakenStatusUps[store.CostumeAwakenStatusKey{UserCostumeUuid: costumeUuid, StatusCalculationType: calc}]; ok {
			rows = append(rows, statRow{calc, costumebonus.Stats{Hp: row.Hp, Attack: row.Attack, Vitality: row.Vitality, Agility: row.Agility, CriticalRatio: row.CriticalRatio, CriticalAttack: row.CriticalAttack}})
		}
	}

	return rows
}

func bonusRowsOf[K comparable](bonuses map[K]costumebonus.Bonus, key K) []statRow {
	bonus, ok := bonuses[key]
	if !ok {
		return nil
	}

	return bonusRows(bonus)
}

func bonusRows(bonus costumebonus.Bonus) []statRow {
	rows := make([]statRow, 0, len(statusCalculationTypes))
	for _, calc := range statusCalculationTypes {
		rows = append(rows, statRow{calc, bonus.For(calc)})
	}

	return rows
}

func convertRows[T any](rows []statRow, build func(model.StatusCalculationType, costumebonus.Stats) *T) []*T {
	var converted []*T
	for _, row := range rows {
		converted = append(converted, build(row.calc, row.stats))
	}

	return converted
}

func sortedBySlot[T any](items []T, slot func(T) int32) []T {
	sorted := slices.Clone(items)
	slices.SortFunc(sorted, func(a, b T) int { return cmp.Compare(slot(a), slot(b)) })

	return sorted
}

func awakenStatusUp(calc model.StatusCalculationType, s costumebonus.Stats) *pb.AwakenStatusUpInfo {
	return &pb.AwakenStatusUpInfo{StatusCalculationType: int32(calc), Hp: s.Hp, Attack: s.Attack, Vitality: s.Vitality, Agility: s.Agility, CriticalRatio: s.CriticalRatio, CriticalAttack: s.CriticalAttack}
}

func characterBoardStatusUp(calc model.StatusCalculationType, s costumebonus.Stats) *pb.CharacterBoardStatusUpInfo {
	return &pb.CharacterBoardStatusUpInfo{StatusCalculationType: int32(calc), Hp: s.Hp, Attack: s.Attack, Vitality: s.Vitality, Agility: s.Agility, CriticalRatio: s.CriticalRatio, CriticalAttack: s.CriticalAttack}
}

func costumeLevelBonusStatusUp(calc model.StatusCalculationType, s costumebonus.Stats) *pb.CostumeLevelBonusStatusUpInfo {
	return &pb.CostumeLevelBonusStatusUpInfo{StatusCalculationType: int32(calc), Hp: s.Hp, Attack: s.Attack, Vitality: s.Vitality, Agility: s.Agility, CriticalRatio: s.CriticalRatio, CriticalAttack: s.CriticalAttack}
}

func stainedGlassStatusUp(calc model.StatusCalculationType, s costumebonus.Stats) *pb.StainedGlassStatusUpInfo {
	return &pb.StainedGlassStatusUpInfo{StatusCalculationType: int32(calc), Hp: s.Hp, Attack: s.Attack, Vitality: s.Vitality, Agility: s.Agility, CriticalRatio: s.CriticalRatio, CriticalAttack: s.CriticalAttack}
}

func costumeLotteryEffectStatusUp(calc model.StatusCalculationType, s costumebonus.Stats) *pb.CostumeLotteryEffectStatusUpInfo {
	return &pb.CostumeLotteryEffectStatusUpInfo{StatusCalculationType: int32(calc), Hp: s.Hp, Attack: s.Attack, Vitality: s.Vitality, Agility: s.Agility, CriticalRatio: s.CriticalRatio, CriticalAttack: s.CriticalAttack}
}
