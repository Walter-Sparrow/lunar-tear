package pvp

import (
	"slices"
	"testing"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

const (
	abilityOk         int32 = 10
	abilityNoDetail   int32 = 11
	abilityUnknown    int32 = 12
	abilityFromLevel3 int32 = 13

	costumeA       int32 = 101
	costumeB       int32 = 102
	costumeUnknown int32 = 199
	characterA     int32 = 1
	characterB     int32 = 2
	weaponMain     int32 = 201
	weaponOther    int32 = 202
	weaponType     int32 = 3
	thoughtId      int32 = 401
	partsOk        int32 = 301
	partsNoGroup   int32 = 302
	partsUnknown   int32 = 303
	partsGroupOk   int32 = 5
	partsGroupGone int32 = 6
	mainStatusOk   int32 = 1
	mainStatusGone int32 = 99
	glassItemBase  int32 = 7000
)

func abilityLevels(groupId int32, details ...int32) []masterdata.EntityMAbilityLevelGroup {
	rows := make([]masterdata.EntityMAbilityLevelGroup, len(details))
	for i, detailId := range details {
		rows[i] = masterdata.EntityMAbilityLevelGroup{AbilityLevelGroupId: groupId, LevelLowerLimit: int32(i), AbilityDetailId: detailId}
	}

	return rows
}

func testCatalogs() OpponentCatalogs {
	cat := OpponentCatalogs{
		Opponent: &masterdata.PvpOpponentCatalog{
			AbilityLevelGroupIds: map[int32]int32{abilityOk: 1, abilityNoDetail: 2, abilityFromLevel3: 3},
			AbilityLevels: map[int32][]masterdata.EntityMAbilityLevelGroup{
				1: abilityLevels(1, 1),
				2: abilityLevels(2, 98),
				3: {{AbilityLevelGroupId: 3, LevelLowerLimit: 3, AbilityDetailId: 1}},
			},
			AbilityDetailIds: map[int32]bool{1: true},
			PartsGroupIds:    map[int32]bool{partsGroupOk: true},
			Thoughts:         map[int32]masterdata.EntityMThought{thoughtId: {ThoughtId: thoughtId, AbilityId: abilityOk, AbilityLevel: 1}},
			CostumeAwakenAbilities: map[int32]masterdata.EntityMCostumeAwakenAbility{
				1: {CostumeAwakenAbilityId: 1, AbilityId: abilityOk, AbilityLevel: 1},
				2: {CostumeAwakenAbilityId: 2, AbilityId: abilityNoDetail, AbilityLevel: 1},
			},
			WeaponAwakenEffects: map[int32][]masterdata.EntityMWeaponAwakenEffectGroup{
				40: {
					{WeaponAwakenEffectGroupId: 40, WeaponAwakenEffectType: int32(model.WeaponAwakenEffectTypeStatusUp), WeaponAwakenEffectId: 50},
					{WeaponAwakenEffectGroupId: 40, WeaponAwakenEffectType: int32(model.WeaponAwakenEffectTypeAbility), WeaponAwakenEffectId: 60},
				},
			},
			WeaponAwakenAbilities: map[int32]masterdata.EntityMWeaponAwakenAbility{60: {WeaponAwakenAbilityId: 60, AbilityId: abilityOk, AbilityLevel: 1}},
			WeaponAwakenStatusUps: map[int32][]masterdata.EntityMWeaponAwakenStatusUpGroup{
				50: {
					{WeaponAwakenStatusUpGroupId: 50, StatusKindType: int32(model.StatusKindTypeAttack), StatusCalculationType: int32(model.StatusCalculationTypeMultiply), EffectValue: 25},
					{WeaponAwakenStatusUpGroupId: 50, StatusKindType: int32(model.StatusKindTypeHp), StatusCalculationType: int32(model.StatusCalculationTypeMultiply), EffectValue: 20},
				},
			},
			StainedGlasses: map[int32]masterdata.EntityMStainedGlass{
				1: {StainedGlassId: 1, StainedGlassStatusUpTargetGroupId: 10, StainedGlassStatusUpGroupId: 100},
				2: {StainedGlassId: 2, StainedGlassStatusUpTargetGroupId: 20, StainedGlassStatusUpGroupId: 200},
				3: {StainedGlassId: 3, StainedGlassStatusUpTargetGroupId: 30, StainedGlassStatusUpGroupId: 300},
				4: {StainedGlassId: 4, StainedGlassStatusUpTargetGroupId: 10, StainedGlassStatusUpGroupId: 400},
			},
			StainedGlassTargets: map[int32][]masterdata.EntityMStainedGlassStatusUpTargetGroup{
				10: {{StatusUpTargetType: int32(model.StainedGlassStatusUpTargetTypeCharacter), TargetValue: characterA}},
				20: {{StatusUpTargetType: int32(model.StainedGlassStatusUpTargetTypeSkillfulWeapon), TargetValue: weaponType}},
				30: {
					{StatusUpTargetType: int32(model.StainedGlassStatusUpTargetTypeCharacter), TargetValue: characterB},
					{StatusUpTargetType: int32(model.StainedGlassStatusUpTargetTypeSkillfulWeapon), TargetValue: weaponType + 1},
				},
			},
			StainedGlassStatusUps: map[int32][]masterdata.EntityMStainedGlassStatusUpGroup{
				100: {{StatusKindType: int32(model.StatusKindTypeAttack), StatusCalculationType: int32(model.StatusCalculationTypeAdd), EffectValue: 300}},
				200: {{StatusKindType: int32(model.StatusKindTypeHp), StatusCalculationType: int32(model.StatusCalculationTypeAdd), EffectValue: 4000}},
				300: {{StatusKindType: int32(model.StatusKindTypeVitality), StatusCalculationType: int32(model.StatusCalculationTypeAdd), EffectValue: 999}},
				400: {{StatusKindType: int32(model.StatusKindTypeAttack), StatusCalculationType: int32(model.StatusCalculationTypeMultiply), EffectValue: 5}},
			},
			StainedGlassByItemId: map[int32]int32{glassItemBase + 1: 1, glassItemBase + 2: 2, glassItemBase + 3: 3, glassItemBase + 4: 4},
		},
		Costume: &masterdata.CostumeCatalog{
			Costumes: map[int32]masterdata.EntityMCostume{
				costumeA: {CostumeId: costumeA, CharacterId: characterA, SkillfulWeaponType: weaponType},
				costumeB: {CostumeId: costumeB, CharacterId: characterB, SkillfulWeaponType: weaponType + 1},
			},
			AwakenByCostumeId: map[int32]masterdata.EntityMCostumeAwaken{costumeA: {CostumeId: costumeA, CostumeAwakenEffectGroupId: 70}},
			AwakenEffectsByGroupAndStep: map[int32]map[int32]masterdata.EntityMCostumeAwakenEffectGroup{
				70: {
					1: {AwakenStep: 1, CostumeAwakenEffectType: int32(model.CostumeAwakenEffectTypeStatusUp), CostumeAwakenEffectId: 1},
					2: {AwakenStep: 2, CostumeAwakenEffectType: int32(model.CostumeAwakenEffectTypeAbility), CostumeAwakenEffectId: 1},
					3: {AwakenStep: 3, CostumeAwakenEffectType: int32(model.CostumeAwakenEffectTypeAbility), CostumeAwakenEffectId: 2},
					4: {AwakenStep: 4, CostumeAwakenEffectType: int32(model.CostumeAwakenEffectTypeAbility), CostumeAwakenEffectId: 1},
				},
			},
		},
		CostumeBonus: &masterdata.CostumeBonusCatalog{
			Costumes: map[int32]masterdata.EntityMCostume{
				costumeA: {CostumeId: costumeA, CharacterId: characterA, CostumeLevelBonusId: 80},
				costumeB: {CostumeId: costumeB, CharacterId: characterB},
			},
			LevelBonuses: map[int32][]masterdata.EntityMCostumeLevelBonus{
				80: {
					{CostumeLevelBonusId: 80, Level: 5, CostumeLevelBonusType: int32(model.CostumeLevelBonusTypeAttackAdd), EffectValue: 50},
					{CostumeLevelBonusId: 80, Level: 10, CostumeLevelBonusType: int32(model.CostumeLevelBonusTypeAttackMultiply), EffectValue: 3},
				},
			},
			LotteryEffects: map[masterdata.CostumeLotterySlotKey]masterdata.EntityMCostumeLotteryEffect{
				{CostumeId: costumeA, SlotNumber: 1}: {CostumeLotteryEffectOddsGroupId: 90},
				{CostumeId: costumeA, SlotNumber: 2}: {CostumeLotteryEffectOddsGroupId: 91},
				{CostumeId: costumeA, SlotNumber: 3}: {CostumeLotteryEffectOddsGroupId: 92},
			},
			LotteryOdds: map[masterdata.CostumeLotteryOddsKey]masterdata.EntityMCostumeLotteryEffectOddsGroup{
				{OddsGroupId: 90, OddsNumber: 1}: {CostumeLotteryEffectType: int32(model.CostumeLotteryEffectTypeStatusUp), CostumeLotteryEffectTargetId: 95},
				{OddsGroupId: 91, OddsNumber: 1}: {CostumeLotteryEffectType: int32(model.CostumeLotteryEffectTypeAbility), CostumeLotteryEffectTargetId: 96},
				{OddsGroupId: 92, OddsNumber: 1}: {CostumeLotteryEffectType: int32(model.CostumeLotteryEffectTypeAbility), CostumeLotteryEffectTargetId: 97},
			},
			StatusUpTargets: map[int32][]masterdata.EntityMCostumeLotteryEffectTargetStatusUp{
				95: {{StatusKindType: int32(model.StatusKindTypeCriticalAttack), StatusCalculationType: int32(model.StatusCalculationTypeAdd), EffectValue: 200}},
			},
			AbilityTargets: map[int32]masterdata.EntityMCostumeLotteryEffectTargetAbility{
				96: {AbilityId: abilityOk, AbilityLevel: 1},
				97: {AbilityId: abilityNoDetail, AbilityLevel: 1},
			},
		},
		Weapon: &masterdata.WeaponCatalog{
			Weapons: map[int32]masterdata.EntityMWeapon{
				weaponMain:  {WeaponId: weaponMain, AttributeType: 2, WeaponSkillGroupId: 20, WeaponAbilityGroupId: 30},
				weaponOther: {WeaponId: weaponOther, AttributeType: 4},
			},
			SkillGroupsByGroupId: map[int32][]masterdata.EntityMWeaponSkillGroup{
				20: {{WeaponSkillGroupId: 20, SlotNumber: 1, SkillId: 501}, {WeaponSkillGroupId: 20, SlotNumber: 2, SkillId: 502}},
			},
			AbilityGroupsByGroupId: map[int32][]masterdata.EntityMWeaponAbilityGroup{
				30: {
					{WeaponAbilityGroupId: 30, SlotNumber: 1, AbilityId: abilityOk},
					{WeaponAbilityGroupId: 30, SlotNumber: 2, AbilityId: abilityNoDetail},
					{WeaponAbilityGroupId: 30, SlotNumber: 3, AbilityId: abilityUnknown},
				},
			},
			AwakenByWeaponId: map[int32]masterdata.EntityMWeaponAwaken{weaponMain: {WeaponId: weaponMain, WeaponAwakenEffectGroupId: 40}},
		},
		Parts: &masterdata.PartsCatalog{
			PartsById: map[int32]masterdata.EntityMParts{
				partsOk:      {PartsId: partsOk, PartsGroupId: partsGroupOk},
				partsNoGroup: {PartsId: partsNoGroup, PartsGroupId: partsGroupGone},
			},
			PartsStatusMainById: map[int32]masterdata.EntityMPartsStatusMain{mainStatusOk: {}},
		},
		Companion: &masterdata.CompanionCatalog{CompanionById: map[int32]masterdata.EntityMCompanion{1: {CompanionId: 1}}},
	}
	cat.DeckPower = testDeckPower(cat)

	return cat
}

func testDeckPower(cat OpponentCatalogs) *masterdata.DeckPowerCatalog {
	return &masterdata.DeckPowerCatalog{
		Costume:   cat.Costume,
		Weapon:    cat.Weapon,
		Companion: cat.Companion,
		Parts:     cat.Parts,
		Opponent:  cat.Opponent,
		Constants: map[model.PowerCalculationConstantValueType]int32{model.PowerCalculationConstantValueTypeCostumeHpCoefficient: 1000},
		CostumeStatus: map[int32]masterdata.StatusFormulas{
			costumeA: {Hp: masterdata.StatusFormula{Base: 10}},
			costumeB: {Hp: masterdata.StatusFormula{Base: 30}},
		},
	}
}

func addSlot(user *store.UserState, name string, costumeId, weaponId int32) string {
	deckCharacterUuid := "dc-" + name
	costumeUuid := "costume-" + name
	weaponUuid := "weapon-" + name
	user.DeckCharacters[deckCharacterUuid] = store.DeckCharacterState{
		UserDeckCharacterUuid: deckCharacterUuid,
		UserCostumeUuid:       costumeUuid,
		MainUserWeaponUuid:    weaponUuid,
	}
	user.Costumes[costumeUuid] = store.CostumeState{UserCostumeUuid: costumeUuid, CostumeId: costumeId, Level: 30}
	if weaponId != 0 {
		user.Weapons[weaponUuid] = store.WeaponState{UserWeaponUuid: weaponUuid, WeaponId: weaponId, Level: 20}
	}

	return deckCharacterUuid
}

func newUser() store.UserState {
	user := store.UserState{}
	user.EnsureMaps()
	user.Decks = map[store.DeckKey]store.DeckState{}

	return user
}

func putDeck(user *store.UserState, key store.DeckKey, uuids ...string) {
	deck := store.DeckState{DeckType: key.DeckType, UserDeckNumber: key.UserDeckNumber}
	for i, uuid := range uuids {
		switch i {
		case 0:
			deck.UserDeckCharacterUuid01 = uuid
		case 1:
			deck.UserDeckCharacterUuid02 = uuid
		case 2:
			deck.UserDeckCharacterUuid03 = uuid
		}
	}
	user.Decks[key] = deck
}

var pvpDeck1 = store.DeckKey{DeckType: model.DeckTypePvp, UserDeckNumber: 1}

func singleSlotUser(costumeId, weaponId int32) store.UserState {
	user := newUser()
	putDeck(&user, pvpDeck1, addSlot(&user, "a", costumeId, weaponId))

	return user
}

func TestOpponentDeckNeverNilFieldsOnMinimalSlot(t *testing.T) {
	deck := OpponentDeck(singleSlotUser(costumeA, weaponMain), pvpDeck1, testCatalogs())
	if len(deck) != 1 {
		t.Fatalf("got %d characters, want 1", len(deck))
	}

	character := deck[0]
	if character.Costume == nil || character.MainWeapon == nil || character.Thought == nil || character.MainWeapon.WeaponAwakenAbility == nil {
		t.Fatalf("a never-nil field is nil: %+v", character)
	}
	if character.Companion != nil {
		t.Errorf("companion = %v, want nil when the slot has none", character.Companion)
	}
	if character.Thought.ThoughtId != 0 {
		t.Errorf("thoughtId = %d, want 0 without a thought", character.Thought.ThoughtId)
	}
	if got := character.MainWeapon.WeaponAwakenAbility; got.AbilityId != 0 || got.Level != 0 {
		t.Errorf("weaponAwakenAbility = %v, want zero values when not awakened", got)
	}
	if character.Costume.ActiveSkillLevel != 1 {
		t.Errorf("activeSkillLevel = %d, want 1 when no skill row is stored", character.Costume.ActiveSkillLevel)
	}
	if character.Costume.CostumeId != costumeA || character.Costume.Level != 30 || character.MainWeapon.WeaponId != weaponMain || character.MainWeapon.Level != 20 {
		t.Errorf("costume or weapon not copied from the state: %v %v", character.Costume, character.MainWeapon)
	}
}

func TestOpponentDeckDropsUnsendableSlots(t *testing.T) {
	tests := []struct {
		name string
		slot [3][2]int32
		want []int32
	}{
		{"slot without a main weapon is dropped and the rest keep their order", [3][2]int32{{costumeA, weaponMain}, {costumeB, 0}, {costumeA, weaponOther}}, []int32{weaponMain, weaponOther}},
		{"costume unknown to master data is dropped", [3][2]int32{{costumeUnknown, weaponMain}, {costumeB, weaponOther}}, []int32{weaponOther}},
		{"weapon unknown to master data is dropped", [3][2]int32{{costumeA, 999}, {costumeB, weaponOther}}, []int32{weaponOther}},
		{"nothing sendable", [3][2]int32{{costumeA, 0}}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := newUser()
			var uuids []string
			for i, slot := range tt.slot {
				if slot[0] != 0 {
					uuids = append(uuids, addSlot(&user, string(rune('a'+i)), slot[0], slot[1]))
				}
			}
			putDeck(&user, pvpDeck1, uuids...)

			var got []int32
			for _, character := range OpponentDeck(user, pvpDeck1, testCatalogs()) {
				got = append(got, character.MainWeapon.WeaponId)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("weapons = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestOpponentDeckDropsUnresolvableAbilities(t *testing.T) {
	user := singleSlotUser(costumeA, weaponMain)
	weaponUuid := "weapon-a"
	user.WeaponAbilities[weaponUuid] = []store.WeaponAbilityState{
		{UserWeaponUuid: weaponUuid, SlotNumber: 3, Level: 1},
		{UserWeaponUuid: weaponUuid, SlotNumber: 2, Level: 1},
		{UserWeaponUuid: weaponUuid, SlotNumber: 1, Level: 1},
	}
	user.CharacterBoardAbilities[store.CharacterBoardAbilityKey{CharacterId: characterA, AbilityId: abilityFromLevel3}] = store.CharacterBoardAbilityState{CharacterId: characterA, AbilityId: abilityFromLevel3, Level: 1}
	user.CharacterBoardAbilities[store.CharacterBoardAbilityKey{CharacterId: characterA, AbilityId: abilityOk}] = store.CharacterBoardAbilityState{CharacterId: characterA, AbilityId: abilityOk, Level: 1}
	user.CostumeLotteryEffects[store.CostumeLotteryEffectKey{UserCostumeUuid: "costume-a", SlotNumber: 2}] = store.CostumeLotteryEffectState{OddsNumber: 1}
	user.CostumeLotteryEffects[store.CostumeLotteryEffectKey{UserCostumeUuid: "costume-a", SlotNumber: 3}] = store.CostumeLotteryEffectState{OddsNumber: 1}

	character := OpponentDeck(user, pvpDeck1, testCatalogs())[0]

	if got := character.MainWeapon.WeaponAbility; len(got) != 1 || got[0].AbilityId != abilityOk {
		t.Errorf("weapon abilities = %v, want only the resolving one", got)
	}
	if got := character.CharacterBoardAbilities; len(got) != 1 || got[0].AbilityId != abilityOk {
		t.Errorf("character board abilities = %v, want the ability below its lowest level limit dropped", got)
	}
	if got := character.CostumeLotteryEffectAbilities; len(got) != 1 || got[0].AbilityId != abilityOk {
		t.Errorf("lottery effect abilities = %v, want only the resolving one", got)
	}
}

func TestOpponentDeckUnresolvableThoughtAndAwakenAbilityAreZero(t *testing.T) {
	cat := testCatalogs()
	cat.Opponent.Thoughts[thoughtId] = masterdata.EntityMThought{ThoughtId: thoughtId, AbilityId: abilityNoDetail, AbilityLevel: 1}
	cat.Opponent.WeaponAwakenAbilities[60] = masterdata.EntityMWeaponAwakenAbility{WeaponAwakenAbilityId: 60, AbilityId: abilityUnknown, AbilityLevel: 1}

	user := singleSlotUser(costumeA, weaponMain)
	user.Thoughts["thought"] = store.ThoughtState{UserThoughtUuid: "thought", ThoughtId: thoughtId}
	character := user.DeckCharacters["dc-a"]
	character.UserThoughtUuid = "thought"
	user.DeckCharacters["dc-a"] = character
	user.WeaponAwakens["weapon-a"] = store.WeaponAwakenState{UserWeaponUuid: "weapon-a"}

	got := OpponentDeck(user, pvpDeck1, cat)[0]

	if got.Thought == nil || got.Thought.ThoughtId != 0 {
		t.Errorf("thought = %v, want thoughtId 0 for a thought whose ability does not resolve", got.Thought)
	}
	if ability := got.MainWeapon.WeaponAwakenAbility; ability == nil || ability.AbilityId != 0 || ability.Level != 0 {
		t.Errorf("weaponAwakenAbility = %v, want zero values", ability)
	}
}

func TestOpponentDeckWeaponSlotsFollowMasterGroups(t *testing.T) {
	user := singleSlotUser(costumeA, weaponMain)
	user.WeaponSkills["weapon-a"] = []store.WeaponSkillState{{SlotNumber: 2, Level: 7}, {SlotNumber: 1, Level: 3}, {SlotNumber: 9, Level: 1}}
	user.WeaponAwakens["weapon-a"] = store.WeaponAwakenState{UserWeaponUuid: "weapon-a"}

	weapon := OpponentDeck(user, pvpDeck1, testCatalogs())[0].MainWeapon

	wantSkills := []*pb.WeaponSkillInfo{{SkillId: 501, Level: 3}, {SkillId: 502, Level: 7}}
	if len(weapon.WeaponSkill) != len(wantSkills) {
		t.Fatalf("skills = %v, want %v", weapon.WeaponSkill, wantSkills)
	}
	for i, want := range wantSkills {
		if weapon.WeaponSkill[i].SkillId != want.SkillId || weapon.WeaponSkill[i].Level != want.Level {
			t.Errorf("skill %d = %v, want %v", i, weapon.WeaponSkill[i], want)
		}
	}
	if weapon.WeaponAwakenAbility.AbilityId != abilityOk {
		t.Errorf("awaken ability = %v, want the master awaken ability for an awakened weapon", weapon.WeaponAwakenAbility)
	}
	if got := weapon.WeaponAwakenStatusUps; len(got) != 2 || got[0].StatusCalculationType != int32(model.StatusCalculationTypeAdd) || got[1].Attack != 25 || got[1].Hp != 20 {
		t.Errorf("awaken status ups = %v, want an ADD entry and a MULTIPLY entry with attack 25 and hp 20", got)
	}
}

func TestOpponentDeckSubWeaponsKeepOrderAndUnknownOnesAreDropped(t *testing.T) {
	user := singleSlotUser(costumeA, weaponMain)
	user.Weapons["sub-1"] = store.WeaponState{UserWeaponUuid: "sub-1", WeaponId: weaponOther}
	user.Weapons["sub-2"] = store.WeaponState{UserWeaponUuid: "sub-2", WeaponId: weaponMain}
	user.Weapons["sub-3"] = store.WeaponState{UserWeaponUuid: "sub-3", WeaponId: 999}
	user.DeckSubWeapons["dc-a"] = []string{"sub-2", "missing", "sub-3", "sub-1"}

	var got []int32
	for _, weapon := range OpponentDeck(user, pvpDeck1, testCatalogs())[0].SubWeapon {
		got = append(got, weapon.WeaponId)
	}
	if want := []int32{weaponMain, weaponOther}; !slices.Equal(got, want) {
		t.Errorf("sub weapons = %v, want %v", got, want)
	}
}

func TestOpponentDeckPartsAreValidatedAndKeepOrder(t *testing.T) {
	user := singleSlotUser(costumeA, weaponMain)
	user.Parts["p1"] = store.PartsState{UserPartsUuid: "p1", PartsId: partsOk, Level: 4, PartsStatusMainId: mainStatusOk}
	user.Parts["p2"] = store.PartsState{UserPartsUuid: "p2", PartsId: partsUnknown, PartsStatusMainId: mainStatusOk}
	user.Parts["p3"] = store.PartsState{UserPartsUuid: "p3", PartsId: partsNoGroup, PartsStatusMainId: mainStatusOk}
	user.Parts["p4"] = store.PartsState{UserPartsUuid: "p4", PartsId: partsOk, PartsStatusMainId: mainStatusGone}
	user.Parts["p5"] = store.PartsState{UserPartsUuid: "p5", PartsId: partsOk, Level: 9, PartsStatusMainId: mainStatusOk}
	user.PartsStatusSubs[store.PartsStatusSubKey{UserPartsUuid: "p5", StatusIndex: 2}] = store.PartsStatusSubState{StatusIndex: 2, StatusChangeValue: 22}
	user.PartsStatusSubs[store.PartsStatusSubKey{UserPartsUuid: "p5", StatusIndex: 1}] = store.PartsStatusSubState{StatusIndex: 1, StatusChangeValue: 11}
	user.PartsStatusSubs[store.PartsStatusSubKey{UserPartsUuid: "p1", StatusIndex: 1}] = store.PartsStatusSubState{StatusIndex: 1, StatusChangeValue: 5}
	user.DeckParts["dc-a"] = []string{"p5", "p2", "p3", "p4", "p1"}

	parts := OpponentDeck(user, pvpDeck1, testCatalogs())[0].Parts

	if len(parts) != 2 || parts[0].Level != 9 || parts[1].Level != 4 {
		t.Fatalf("parts = %v, want only the two valid ones in stored order", parts)
	}
	if subs := parts[0].SubPartsStatus; len(subs) != 2 || subs[0].StatusChangeValue != 11 || subs[1].StatusChangeValue != 22 {
		t.Errorf("sub statuses = %v, want the part's own rows ordered by index", subs)
	}
}

func TestOpponentDeckStatusUpsMapRowForRow(t *testing.T) {
	user := singleSlotUser(costumeA, weaponMain)
	costume := user.Costumes["costume-a"]
	costume.Level = 10
	costume.AwakenCount = 3
	user.Costumes["costume-a"] = costume
	user.CharacterBoardStatusUps[store.CharacterBoardStatusUpKey{CharacterId: characterA, StatusCalculationType: int32(model.StatusCalculationTypeAdd)}] = store.CharacterBoardStatusUpState{Attack: 100, Hp: 7}
	user.CharacterBoardStatusUps[store.CharacterBoardStatusUpKey{CharacterId: characterA, StatusCalculationType: int32(model.StatusCalculationTypeMultiply)}] = store.CharacterBoardStatusUpState{Attack: 5}
	user.CharacterBoardStatusUps[store.CharacterBoardStatusUpKey{CharacterId: characterB, StatusCalculationType: int32(model.StatusCalculationTypeAdd)}] = store.CharacterBoardStatusUpState{Attack: 9999}
	user.CostumeAwakenStatusUps[store.CostumeAwakenStatusKey{UserCostumeUuid: "costume-a", StatusCalculationType: model.StatusCalculationTypeMultiply}] = store.CostumeAwakenStatusUpState{Vitality: 12}
	user.CostumeLotteryEffects[store.CostumeLotteryEffectKey{UserCostumeUuid: "costume-a", SlotNumber: 1}] = store.CostumeLotteryEffectState{OddsNumber: 1}

	character := OpponentDeck(user, pvpDeck1, testCatalogs())[0]

	if got := character.CharacterBoardStatusUps; len(got) != 2 || got[0].Attack != 100 || got[0].Hp != 7 || got[1].Attack != 5 || got[1].StatusCalculationType != int32(model.StatusCalculationTypeMultiply) {
		t.Errorf("board status ups = %v, want the character's ADD and MULTIPLY rows only", got)
	}
	if got := character.AwakenStatusUps; len(got) != 1 || got[0].StatusCalculationType != int32(model.StatusCalculationTypeMultiply) || got[0].Vitality != 12 {
		t.Errorf("costume awaken status ups = %v, want the one stored MULTIPLY row", got)
	}
	if got := character.CostumeLevelBonusStatusUps; len(got) != 2 || got[0].Attack != 50 || got[1].Attack != 3 {
		t.Errorf("level bonus status ups = %v, want ADD attack 50 and MULTIPLY attack 3 from the master rows up to level 10", got)
	}
	if got := character.CostumeLotteryEffectStatusUps; len(got) != 2 || got[0].CriticalAttack != 200 || got[1].CriticalAttack != 0 {
		t.Errorf("lottery status ups = %v, want ADD critical attack 200 and an empty MULTIPLY entry", got)
	}
	if got := character.AwakenAbilities; len(got) != 1 || got[0].AbilityId != abilityOk {
		t.Errorf("costume awaken abilities = %v, want the resolving ability of step 2 only (step 3 does not resolve, step 4 is beyond the awaken count)", got)
	}
}

func TestOpponentDeckStainedGlassFollowsTargetRule(t *testing.T) {
	tests := []struct {
		name       string
		costumeId  int32
		items      []int32
		wantAdd    costumeStats
		wantMult   int32
		wantNoList bool
	}{
		{"character target and weapon type target both apply", costumeA, []int32{1, 2}, costumeStats{attack: 300, hp: 4000}, 0, false},
		{"a target group matches if any of its rows does", costumeB, []int32{3}, costumeStats{vitality: 999}, 0, false},
		{"ADD and MULTIPLY are summed apart", costumeA, []int32{1, 4}, costumeStats{attack: 300}, 5, false},
		{"glass for another character and weapon type is skipped", costumeA, []int32{3}, costumeStats{}, 0, true},
		{"no owned glass", costumeA, nil, costumeStats{}, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := singleSlotUser(tt.costumeId, weaponMain)
			for _, glass := range tt.items {
				user.ImportantItems[glassItemBase+glass] = 1
			}
			user.ImportantItems[glassItemBase+500] = 1

			got := OpponentDeck(user, pvpDeck1, testCatalogs())[0].StainedGlassStatusUps

			if tt.wantNoList {
				if len(got) != 0 {
					t.Errorf("stained glass status ups = %v, want none", got)
				}
				return
			}
			if len(got) != 2 {
				t.Fatalf("stained glass status ups = %v, want an ADD and a MULTIPLY entry", got)
			}
			add := costumeStats{attack: got[0].Attack, hp: got[0].Hp, vitality: got[0].Vitality}
			if got[0].StatusCalculationType != int32(model.StatusCalculationTypeAdd) || add != tt.wantAdd || got[1].Attack != tt.wantMult {
				t.Errorf("add = %+v multiply attack = %d, want %+v and %d", add, got[1].Attack, tt.wantAdd, tt.wantMult)
			}
		})
	}
}

type costumeStats struct{ attack, hp, vitality int32 }

func TestDefenseDeckChoice(t *testing.T) {
	usable := func(user *store.UserState, number int32) {
		name := string(rune('a' + number))
		putDeck(user, store.DeckKey{DeckType: model.DeckTypePvp, UserDeckNumber: number}, addSlot(user, name, costumeA, weaponMain))
	}
	unusable := func(user *store.UserState, number int32) {
		name := string(rune('a' + number))
		putDeck(user, store.DeckKey{DeckType: model.DeckTypePvp, UserDeckNumber: number}, addSlot(user, name, costumeA, 0))
	}

	tests := []struct {
		name   string
		chosen int32
		decks  map[int32]bool
		want   int32
	}{
		{"chosen deck is usable", 3, map[int32]bool{1: true, 3: true}, 3},
		{"chosen deck is unusable, deck 1 is used", 3, map[int32]bool{1: true, 3: false}, 1},
		{"none chosen, deck 1 usable", 0, map[int32]bool{1: true, 2: true}, 1},
		{"only a higher-numbered deck is usable", 0, map[int32]bool{1: false, 4: true, 3: true}, 3},
		{"no usable deck", 2, map[int32]bool{1: false, 2: false}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := newUser()
			user.PvpDefenseDeck.UserDeckNumber = tt.chosen
			for number, ok := range tt.decks {
				if ok {
					usable(&user, number)
				} else {
					unusable(&user, number)
				}
			}
			questKey := store.DeckKey{DeckType: model.DeckTypeQuest, UserDeckNumber: 1}
			putDeck(&user, questKey, addSlot(&user, "quest", costumeA, weaponMain))

			key, ok := DefenseDeck(user)

			if ok != (tt.want != 0) || key.UserDeckNumber != tt.want || (ok && key.DeckType != model.DeckTypePvp) {
				t.Errorf("DefenseDeck = %v, %v, want PvP deck %d", key, ok, tt.want)
			}
		})
	}
}

func TestReferenceDeck(t *testing.T) {
	questKey := store.DeckKey{DeckType: model.DeckTypeQuest, UserDeckNumber: 1}

	t.Run("a usable defense deck is the reference", func(t *testing.T) {
		user := newUser()
		putDeck(&user, pvpDeck1, addSlot(&user, "pvp", costumeA, weaponMain))
		putDeck(&user, questKey, addSlot(&user, "quest", costumeA, weaponMain))

		if key, ok := ReferenceDeck(user); !ok || key != pvpDeck1 {
			t.Errorf("ReferenceDeck = %v, %v, want PvP deck 1", key, ok)
		}
	})
	t.Run("quest deck 1 stands in without a usable PvP deck", func(t *testing.T) {
		user := newUser()
		putDeck(&user, pvpDeck1, addSlot(&user, "pvp", costumeA, 0))
		putDeck(&user, questKey, addSlot(&user, "quest", costumeA, weaponMain))

		if key, ok := ReferenceDeck(user); !ok || key != questKey {
			t.Errorf("ReferenceDeck = %v, %v, want quest deck 1", key, ok)
		}
	})
	t.Run("nothing usable", func(t *testing.T) {
		user := newUser()
		putDeck(&user, questKey, addSlot(&user, "quest", costumeA, 0))

		if key, ok := ReferenceDeck(user); ok {
			t.Errorf("ReferenceDeck = %v, true, want none", key)
		}
	})
}

func TestOpponentCard(t *testing.T) {
	user := newUser()
	uuids := []string{
		addSlot(&user, "a", costumeA, weaponMain),
		addSlot(&user, "b", costumeB, weaponOther),
		addSlot(&user, "c", costumeA, weaponMain),
	}
	putDeck(&user, pvpDeck1, uuids...)

	card, ok := OpponentCardOf(user, pvpDeck1, testCatalogs())

	if !ok || card.DeckPower != 50 || card.MostPowerfulCostumeId != costumeB ||
		!slices.Equal(card.MainWeaponAttributeTypes, []int32{2, 4, 2}) || !slices.Equal(card.CostumeIds, []int32{costumeA, costumeB, costumeA}) {
		t.Errorf("card = %+v, %v, want the computed force and the strongest costume", card, ok)
	}
}

func TestOpponentCardTieGoesToTheFirstSentSlot(t *testing.T) {
	user := newUser()
	putDeck(&user, pvpDeck1, addSlot(&user, "a", costumeA, weaponMain), addSlot(&user, "c", costumeA, weaponMain))

	card, ok := OpponentCardOf(user, pvpDeck1, testCatalogs())

	if !ok || card.DeckPower != 20 || card.MostPowerfulCostumeId != costumeA {
		t.Errorf("card = %+v, %v, want force 20 and the first slot's costume", card, ok)
	}
}

func TestOpponentCardSkipsDroppedSlotsAndIsAbsentWithoutAny(t *testing.T) {
	user := newUser()
	putDeck(&user, pvpDeck1, addSlot(&user, "a", costumeUnknown, weaponMain), addSlot(&user, "b", costumeB, weaponOther))

	card, ok := OpponentCardOf(user, pvpDeck1, testCatalogs())
	if !ok || !slices.Equal(card.CostumeIds, []int32{costumeB}) || card.MostPowerfulCostumeId != costumeB {
		t.Errorf("card = %+v, %v, want only the sendable slot and never the unknown costume", card, ok)
	}

	if _, ok := OpponentCardOf(user, store.DeckKey{DeckType: model.DeckTypePvp, UserDeckNumber: 9}, testCatalogs()); ok {
		t.Error("a missing deck produced a card")
	}
}
