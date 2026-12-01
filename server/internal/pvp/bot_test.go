package pvp

import (
	"math/rand"
	"slices"
	"strings"
	"testing"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"

	"google.golang.org/protobuf/proto"
)

const (
	weaponTypeA int32 = 3
	weaponTypeB int32 = 4
	attributeX  int32 = 1
	attributeY  int32 = 2

	costumeSS1       int32 = 1101
	costumeSS2       int32 = 1102
	costumeSS3       int32 = 1103
	costumeSS4       int32 = 1104
	costumeS         int32 = 1105
	costumeLegend    int32 = 1107
	costumeNormal    int32 = 1108
	weaponChainSS1   int32 = 2101
	weaponChainSS2   int32 = 2111
	weaponChainSS3   int32 = 2121
	weaponChainSS4   int32 = 2131
	weaponChainS     int32 = 2141
	weaponNormalOnly int32 = 2199

	botSeeds = 40
)

type weaponChain struct {
	rootId       int32
	rarities     []model.RarityType
	weaponType   int32
	attribute    int32
	skillGroup   int32
	abilityGroup int32
}

var weaponChains = []weaponChain{
	{weaponChainSS1, []model.RarityType{model.RarityRare, model.RaritySRare, model.RaritySSRare}, weaponTypeA, attributeX, 20, 30},
	{weaponChainSS2, []model.RarityType{model.RarityRare, model.RaritySRare, model.RaritySSRare}, weaponTypeA, attributeX, 21, 31},
	{weaponChainSS3, []model.RarityType{model.RarityRare, model.RaritySRare, model.RaritySSRare}, weaponTypeB, attributeY, 20, 30},
	{weaponChainSS4, []model.RarityType{model.RarityRare, model.RaritySRare, model.RaritySSRare}, weaponTypeA, attributeX, 20, 30},
	{weaponChainS, []model.RarityType{model.RarityRare, model.RaritySRare}, weaponTypeA, attributeY, 22, 32},
	{weaponNormalOnly, []model.RarityType{model.RarityNormal}, weaponTypeA, attributeX, 20, 30},
}

func botCatalogs() (OpponentCatalogs, map[int32]int32) {
	cat := testCatalogs()

	costume := func(id, characterId, weaponType int32, rarity model.RarityType) masterdata.EntityMCostume {
		return masterdata.EntityMCostume{CostumeId: id, CharacterId: characterId, SkillfulWeaponType: weaponType, RarityType: rarity}
	}
	cat.Costume = &masterdata.CostumeCatalog{Costumes: map[int32]masterdata.EntityMCostume{
		costumeSS1:    costume(costumeSS1, 1, weaponTypeA, model.RaritySSRare),
		costumeSS2:    costume(costumeSS2, 2, weaponTypeA, model.RaritySSRare),
		costumeSS3:    costume(costumeSS3, 3, weaponTypeB, model.RaritySSRare),
		costumeSS4:    costume(costumeSS4, 1, weaponTypeA, model.RaritySSRare),
		costumeS:      costume(costumeS, 4, weaponTypeA, model.RaritySRare),
		costumeLegend: costume(costumeLegend, 6, weaponTypeA, model.RarityLegend),
		costumeNormal: costume(costumeNormal, 7, weaponTypeA, model.RarityNormal),
	}}

	weapons := map[int32]masterdata.EntityMWeapon{}
	next := map[int32]int32{}
	for _, chain := range weaponChains {
		for i, rarity := range chain.rarities {
			id := chain.rootId + int32(i)
			weapons[id] = masterdata.EntityMWeapon{
				WeaponId: id, WeaponType: chain.weaponType, AttributeType: chain.attribute, RarityType: rarity,
				WeaponSkillGroupId: chain.skillGroup, WeaponAbilityGroupId: chain.abilityGroup,
			}
			if i+1 < len(chain.rarities) {
				next[id] = id + 1
			}
		}
	}
	cat.Weapon = &masterdata.WeaponCatalog{
		Weapons:               weapons,
		EvolutionNextWeaponId: next,
		SkillGroupsByGroupId: map[int32][]masterdata.EntityMWeaponSkillGroup{
			20: {{WeaponSkillGroupId: 20, SlotNumber: 1, SkillId: 501}, {WeaponSkillGroupId: 20, SlotNumber: 2, SkillId: 502}},
			21: {{WeaponSkillGroupId: 21, SlotNumber: 1, SkillId: 601}, {WeaponSkillGroupId: 21, SlotNumber: 2, SkillId: 602}},
			22: {{WeaponSkillGroupId: 22, SlotNumber: 1, SkillId: 701}, {WeaponSkillGroupId: 22, SlotNumber: 2, SkillId: 702}},
		},
		AbilityGroupsByGroupId: map[int32][]masterdata.EntityMWeaponAbilityGroup{
			30: {{WeaponAbilityGroupId: 30, SlotNumber: 1, AbilityId: abilityOk}, {WeaponAbilityGroupId: 30, SlotNumber: 2, AbilityId: abilityFromLevel3}},
			31: {{WeaponAbilityGroupId: 31, SlotNumber: 1, AbilityId: abilityOk}, {WeaponAbilityGroupId: 31, SlotNumber: 2, AbilityId: abilityFromLevel3}},
			32: {{WeaponAbilityGroupId: 32, SlotNumber: 1, AbilityId: abilityNoDetail}, {WeaponAbilityGroupId: 32, SlotNumber: 2, AbilityId: abilityFromLevel3}},
		},
	}

	cat.Companion = &masterdata.CompanionCatalog{CompanionById: map[int32]masterdata.EntityMCompanion{
		1: {CompanionId: 1, AttributeType: attributeX, CompanionCategoryType: 1},
		2: {CompanionId: 2, AttributeType: attributeY, CompanionCategoryType: 1},
		3: {CompanionId: 3, AttributeType: attributeY, CompanionCategoryType: 2},
		4: {CompanionId: 4, AttributeType: attributeX, CompanionCategoryType: 2},
	}}

	pairings := map[int32]int32{
		costumeSS1: weaponChainSS1,
		costumeSS2: weaponChainSS2,
		costumeSS3: weaponChainSS3,
		costumeSS4: weaponChainSS4,
		costumeS:   weaponChainS,
	}

	return cat, pairings
}

func statUp[T any](build func(calc model.StatusCalculationType, hp, attack int32) *T) []*T {
	return []*T{build(model.StatusCalculationTypeAdd, 5, 1000)}
}

func referenceWeapon(cat OpponentCatalogs, weaponId int32) *pb.WeaponInfo {
	master := cat.Weapon.Weapons[weaponId]
	info := &pb.WeaponInfo{
		WeaponId:              weaponId,
		Level:                 7,
		LimitBreakCount:       4,
		WeaponAwakenAbility:   &pb.AwakenAbilityInfo{AbilityId: abilityOk, Level: 1},
		WeaponAwakenStatusUps: []*pb.AwakenStatusUpInfo{{StatusCalculationType: int32(model.StatusCalculationTypeAdd), Attack: 50}},
	}

	skillLevels := []int32{7, 1}
	for i, row := range cat.Weapon.SkillGroupsByGroupId[master.WeaponSkillGroupId] {
		info.WeaponSkill = append(info.WeaponSkill, &pb.WeaponSkillInfo{SkillId: row.SkillId, Level: skillLevels[i]})
	}

	abilityLevels := []int32{3, 6}
	for i, row := range cat.Weapon.AbilityGroupsByGroupId[master.WeaponAbilityGroupId] {
		if cat.Opponent.AbilityResolves(row.AbilityId, abilityLevels[i]) {
			info.WeaponAbility = append(info.WeaponAbility, &pb.WeaponAbilityInfo{AbilityId: row.AbilityId, Level: abilityLevels[i]})
		}
	}

	return info
}

func referenceSlot(cat OpponentCatalogs, costumeId, mainWeaponId int32, subWeaponIds ...int32) *pb.PvpDeckCharacter {
	slot := &pb.PvpDeckCharacter{
		Costume:    &pb.CostumeInfo{CostumeId: costumeId, LimitBreakCount: 4, Level: 7, ActiveSkillLevel: 1, CharacterLevel: 100, CostumeLotteryEffectUnlockedSlotCount: 2},
		Companion:  &pb.CompanionInfo{CompanionId: 1, Level: 7},
		MainWeapon: referenceWeapon(cat, mainWeaponId),
		Parts: []*pb.PartsInfo{{
			PartsId: partsOk, Level: 7, PartsMainStatusId: mainStatusOk,
			SubPartsStatus: []*pb.PartsSubStatusInfo{{Level: 1, StatusKindType: 1, StatusCalculationType: 1, StatusChangeValue: 5}},
		}},
		CharacterBoardAbilities:       []*pb.CharacterBoardAbilityInfo{{AbilityId: abilityOk, Level: 1}},
		AwakenAbilities:               []*pb.AwakenAbilityInfo{{AbilityId: abilityOk, Level: 1}},
		CostumeLotteryEffectAbilities: []*pb.CostumeLotteryEffectAbilityInfo{{AbilityId: abilityOk, Level: 1}},
		Thought:                       &pb.ThoughtInfo{ThoughtId: thoughtId},
		CharacterBoardStatusUps: statUp(func(calc model.StatusCalculationType, hp, attack int32) *pb.CharacterBoardStatusUpInfo {
			return &pb.CharacterBoardStatusUpInfo{StatusCalculationType: int32(calc), Hp: hp, Attack: attack}
		}),
		CostumeLevelBonusStatusUps: statUp(func(calc model.StatusCalculationType, hp, attack int32) *pb.CostumeLevelBonusStatusUpInfo {
			return &pb.CostumeLevelBonusStatusUpInfo{StatusCalculationType: int32(calc), Hp: hp, Attack: attack}
		}),
		AwakenStatusUps: statUp(func(calc model.StatusCalculationType, hp, attack int32) *pb.AwakenStatusUpInfo {
			return &pb.AwakenStatusUpInfo{StatusCalculationType: int32(calc), Hp: hp, Attack: attack}
		}),
		StainedGlassStatusUps: statUp(func(calc model.StatusCalculationType, hp, attack int32) *pb.StainedGlassStatusUpInfo {
			return &pb.StainedGlassStatusUpInfo{StatusCalculationType: int32(calc), Hp: hp, Attack: attack}
		}),
		CostumeLotteryEffectStatusUps: statUp(func(calc model.StatusCalculationType, hp, attack int32) *pb.CostumeLotteryEffectStatusUpInfo {
			return &pb.CostumeLotteryEffectStatusUpInfo{StatusCalculationType: int32(calc), Hp: hp, Attack: attack}
		}),
	}

	for _, id := range subWeaponIds {
		slot.SubWeapon = append(slot.SubWeapon, referenceWeapon(cat, id))
	}

	return slot
}

func threeSlotReference(cat OpponentCatalogs) []*pb.PvpDeckCharacter {
	return []*pb.PvpDeckCharacter{
		referenceSlot(cat, costumeSS1, weaponChainSS1+2, weaponChainSS1+1, weaponChainSS1),
		referenceSlot(cat, costumeSS2, weaponChainSS2+2, weaponChainSS2+1),
		referenceSlot(cat, costumeSS3, weaponChainSS3+2, weaponChainSS3+1, weaponChainSS3),
	}
}

func generate(cat OpponentCatalogs, pairings map[int32]int32, reference []*pb.PvpDeckCharacter, count int, seed int64) []Bot {
	req := BotRequest{Reference: reference, DeckPower: 10000, Level: 50, Points: 20000, Count: count}

	return GenerateBots(req, cat, pairings, rand.New(rand.NewSource(seed)))
}

func weaponIds(slot *pb.PvpDeckCharacter) []int32 {
	ids := []int32{slot.MainWeapon.WeaponId}
	for _, sub := range slot.SubWeapon {
		ids = append(ids, sub.WeaponId)
	}

	return ids
}

func TestBotMainWeaponIsSignatureAtReferenceRarityStage(t *testing.T) {
	tests := []struct {
		name          string
		referenceMain int32
		want          int32
	}{
		{"exact rarity", weaponChainS + 1, weaponChainS + 1},
		{"lowest stage rarity", weaponChainS, weaponChainS},
		{"reference above the last stage takes the highest stage", weaponChainSS1 + 2, weaponChainS + 1},
		{"reference below every stage takes the root", weaponNormalOnly, weaponChainS},
	}

	cat, pairings := botCatalogs()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bots := generate(cat, pairings, []*pb.PvpDeckCharacter{referenceSlot(cat, costumeS, tt.referenceMain)}, 1, 1)
			if len(bots) != 1 || len(bots[0].Deck) != 1 {
				t.Fatalf("bots = %v, want one bot with one slot", bots)
			}
			if got := bots[0].Deck[0]; got.Costume.CostumeId != costumeS || got.MainWeapon.WeaponId != tt.want {
				t.Errorf("costume %d weapon %d, want costume %d weapon %d", got.Costume.CostumeId, got.MainWeapon.WeaponId, costumeS, tt.want)
			}
		})
	}
}

func TestBotCostumeRarityFallsBackToTheNearestLower(t *testing.T) {
	tests := []struct {
		name       string
		costumeId  int32
		wantRarity model.RarityType
		wantNoBot  bool
	}{
		{"same rarity", costumeS, model.RaritySRare, false},
		{"no costume of that rarity", costumeLegend, model.RaritySSRare, false},
		{"nothing at or below the reference rarity", costumeNormal, 0, true},
	}

	cat, pairings := botCatalogs()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bots := generate(cat, pairings, []*pb.PvpDeckCharacter{referenceSlot(cat, tt.costumeId, weaponChainSS1)}, 1, 1)
			if tt.wantNoBot {
				if len(bots) != 0 {
					t.Fatalf("bots = %v, want none when no slot can be built", bots)
				}

				return
			}
			if len(bots) != 1 {
				t.Fatalf("got %d bots, want 1", len(bots))
			}
			costume := cat.Costume.Costumes[bots[0].Deck[0].Costume.CostumeId]
			if _, paired := pairings[costume.CostumeId]; !paired || costume.RarityType != tt.wantRarity {
				t.Errorf("costume %d rarity %d paired %v, want a paired costume of rarity %d", costume.CostumeId, costume.RarityType, paired, tt.wantRarity)
			}
		})
	}
}

func TestBotNeverRepeatsACharacterOrAWeapon(t *testing.T) {
	cat, pairings := botCatalogs()
	reference := threeSlotReference(cat)

	for seed := int64(0); seed < botSeeds; seed++ {
		for _, bot := range generate(cat, pairings, reference, 3, seed) {
			characters := map[int32]bool{}
			weapons := map[int32]bool{}
			for _, slot := range bot.Deck {
				character := cat.Costume.Costumes[slot.Costume.CostumeId].CharacterId
				if characters[character] {
					t.Fatalf("seed %d: character %d twice in %s", seed, character, bot.Name)
				}
				characters[character] = true
				for _, id := range weaponIds(slot) {
					if weapons[id] {
						t.Fatalf("seed %d: weapon %d twice in %s", seed, id, bot.Name)
					}
					weapons[id] = true
				}
			}
			if len(bot.Deck) != len(reference) {
				t.Fatalf("seed %d: %d slots, want %d", seed, len(bot.Deck), len(reference))
			}
		}
	}
}

func TestBotSubWeaponsShareTheCostumeWeaponTypeAndTheMainAttribute(t *testing.T) {
	cat, pairings := botCatalogs()
	reference := threeSlotReference(cat)

	for seed := int64(0); seed < botSeeds; seed++ {
		for _, bot := range generate(cat, pairings, reference, 3, seed) {
			for _, slot := range bot.Deck {
				costume := cat.Costume.Costumes[slot.Costume.CostumeId]
				main := cat.Weapon.Weapons[slot.MainWeapon.WeaponId]
				for _, sub := range slot.SubWeapon {
					master := cat.Weapon.Weapons[sub.WeaponId]
					if master.WeaponType != costume.SkillfulWeaponType || master.AttributeType != main.AttributeType {
						t.Fatalf("seed %d: sub %d type %d attribute %d, want type %d attribute %d", seed, sub.WeaponId, master.WeaponType, master.AttributeType, costume.SkillfulWeaponType, main.AttributeType)
					}
				}
			}
		}
	}
}

func TestBotSubWeaponRelaxesToLowerRarityThenIsDropped(t *testing.T) {
	cat, pairings := botCatalogs()
	reference := []*pb.PvpDeckCharacter{referenceSlot(cat, costumeS, weaponChainS+1, weaponChainSS1+1, weaponChainSS1+1)}

	bot := generate(cat, pairings, reference, 1, 1)[0]

	got := weaponIds(bot.Deck[0])
	if want := []int32{weaponChainS + 1, weaponChainS}; !slices.Equal(got, want) {
		t.Errorf("weapons = %v, want the main plus one sub relaxed to the lower rarity, the second sub dropped", got)
	}
}

func TestBotWeaponSkillsAndAbilitiesComeFromTheBotWeapon(t *testing.T) {
	cat, pairings := botCatalogs()
	reference := []*pb.PvpDeckCharacter{referenceSlot(cat, costumeS, weaponChainSS1+2)}

	main := generate(cat, pairings, reference, 1, 1)[0].Deck[0].MainWeapon

	if len(main.WeaponSkill) != 2 || main.WeaponSkill[0].SkillId != 701 || main.WeaponSkill[0].Level != 7 || main.WeaponSkill[1].SkillId != 702 || main.WeaponSkill[1].Level != 1 {
		t.Errorf("skills = %v, want the bot weapon's skill ids with the reference slot levels", main.WeaponSkill)
	}
	if len(main.WeaponAbility) != 1 || main.WeaponAbility[0].AbilityId != abilityFromLevel3 || main.WeaponAbility[0].Level != 6 {
		t.Errorf("abilities = %v, want only the one that resolves, from the bot weapon's slot 2", main.WeaponAbility)
	}
	if main.WeaponAwakenAbility == nil || main.WeaponAwakenAbility.AbilityId != 0 || main.WeaponAwakenAbility.Level != 0 || len(main.WeaponAwakenStatusUps) != 0 {
		t.Errorf("awaken = %v %v, want the zero ability and no status ups", main.WeaponAwakenAbility, main.WeaponAwakenStatusUps)
	}
}

func TestBotCompanionMatchesTheMainWeaponAttribute(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*OpponentCatalogs, *pb.PvpDeckCharacter)
		want   int32
	}{
		{"same element and category as the reference companion", func(*OpponentCatalogs, *pb.PvpDeckCharacter) {}, 2},
		{"no companion of that category keeps the element", func(cat *OpponentCatalogs, _ *pb.PvpDeckCharacter) {
			delete(cat.Companion.CompanionById, 2)
		}, 3},
		{"no companion of that element keeps the reference companion", func(cat *OpponentCatalogs, _ *pb.PvpDeckCharacter) {
			delete(cat.Companion.CompanionById, 2)
			delete(cat.Companion.CompanionById, 3)
		}, 1},
		{"no reference companion", func(_ *OpponentCatalogs, slot *pb.PvpDeckCharacter) { slot.Companion = nil }, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cat, pairings := botCatalogs()
			slot := referenceSlot(cat, costumeS, weaponChainS+1)
			tt.modify(&cat, slot)

			got := generate(cat, pairings, []*pb.PvpDeckCharacter{slot}, 1, 1)[0].Deck[0].Companion
			if tt.want == 0 {
				if got != nil {
					t.Errorf("companion = %v, want nil", got)
				}

				return
			}
			if got == nil || got.CompanionId != tt.want {
				t.Errorf("companion = %v, want id %d", got, tt.want)
			}
		})
	}
}

func TestBotLevelsAndStatusUpsScaleByTier(t *testing.T) {
	type scaled struct {
		costumeLevel, limitBreak, activeSkill, characterLevel, weaponLevel, weaponLimitBreak int32
		skill, secondSkill, ability, secondAbility, companion, parts, subPart, attack, hp    int32
	}
	tests := []struct {
		tier int
		want scaled
	}{
		{0, scaled{5, 3, 1, 80, 5, 3, 5, 1, 2, 4, 5, 5, 1, 800, 4}},
		{1, scaled{6, 3, 1, 90, 6, 3, 6, 1, 2, 5, 6, 6, 1, 900, 4}},
		{2, scaled{7, 4, 1, 100, 7, 4, 7, 1, 3, 6, 7, 7, 1, 1000, 5}},
	}

	cat, pairings := botCatalogs()
	bots := generate(cat, pairings, []*pb.PvpDeckCharacter{referenceSlot(cat, costumeSS1, weaponChainSS1+2)}, 3, 1)
	if len(bots) != len(tests) {
		t.Fatalf("got %d bots, want %d", len(bots), len(tests))
	}

	for _, tt := range tests {
		slot := bots[tt.tier].Deck[0]
		got := scaled{
			slot.Costume.Level, slot.Costume.LimitBreakCount, slot.Costume.ActiveSkillLevel, slot.Costume.CharacterLevel,
			slot.MainWeapon.Level, slot.MainWeapon.LimitBreakCount,
			slot.MainWeapon.WeaponSkill[0].Level, slot.MainWeapon.WeaponSkill[1].Level,
			slot.MainWeapon.WeaponAbility[0].Level, slot.MainWeapon.WeaponAbility[1].Level,
			slot.Companion.Level, slot.Parts[0].Level, slot.Parts[0].SubPartsStatus[0].Level,
			slot.CharacterBoardStatusUps[0].Attack, slot.CharacterBoardStatusUps[0].Hp,
		}
		if got != tt.want {
			t.Errorf("tier %d: %+v, want %+v", tt.tier, got, tt.want)
		}
		for _, attack := range []int32{slot.CostumeLevelBonusStatusUps[0].Attack, slot.AwakenStatusUps[0].Attack, slot.StainedGlassStatusUps[0].Attack, slot.CostumeLotteryEffectStatusUps[0].Attack} {
			if attack != tt.want.attack {
				t.Errorf("tier %d: status-up attack %d, want %d in every list", tt.tier, attack, tt.want.attack)
			}
		}
		if slot.Costume.CostumeLotteryEffectUnlockedSlotCount != 0 {
			t.Errorf("tier %d: unlocked lottery slots = %d, want 0", tt.tier, slot.Costume.CostumeLotteryEffectUnlockedSlotCount)
		}
	}
}

func TestBotPointsPowerAndCountPerTier(t *testing.T) {
	tests := []struct {
		name       string
		points     int32
		count      int
		wantPoints []int32
		wantPower  []int32
	}{
		{"three bots", 1000, 3, []int32{712, 856, 1000}, []int32{8000, 9000, 10000}},
		{"two bots are the two strongest tiers", 1000, 2, []int32{856, 1000}, []int32{9000, 10000}},
		{"one bot is an even match", 1000, 1, []int32{1000}, []int32{10000}},
		{"points never go below zero", 200, 3, []int32{0, 56, 200}, []int32{8000, 9000, 10000}},
		{"nothing wanted", 1000, 0, nil, nil},
		{"more than three are capped", 1000, 5, []int32{712, 856, 1000}, []int32{8000, 9000, 10000}},
	}

	cat, pairings := botCatalogs()
	reference := threeSlotReference(cat)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := BotRequest{Reference: reference, DeckPower: 10000, Level: 50, Points: tt.points, Count: tt.count}
			bots := GenerateBots(req, cat, pairings, rand.New(rand.NewSource(1)))

			var points, power []int32
			names := map[string]bool{}
			for _, bot := range bots {
				points = append(points, bot.Points)
				power = append(power, bot.Card.DeckPower)
				names[bot.Name] = true
				if bot.Level != 50 || !slices.Contains(botNames, bot.Name) {
					t.Errorf("bot %q level %d, want the player's level and a name from the list", bot.Name, bot.Level)
				}
			}
			if !slices.Equal(points, tt.wantPoints) || !slices.Equal(power, tt.wantPower) {
				t.Errorf("points %v power %v, want %v and %v", points, power, tt.wantPoints, tt.wantPower)
			}
			if len(names) != len(bots) {
				t.Errorf("names = %v, want them all different", names)
			}
		})
	}
}

func TestBotNamesSkipTheNamesOfRealOpponents(t *testing.T) {
	cat, pairings := botCatalogs()
	free := slices.Clone(botNames[:3])

	var taken []string
	for _, name := range botNames {
		if !slices.Contains(free, name) {
			taken = append(taken, strings.ToUpper(name))
		}
	}

	req := BotRequest{Reference: threeSlotReference(cat), DeckPower: 10000, Level: 50, Points: 1000, Count: 3, TakenNames: taken}
	bots := GenerateBots(req, cat, pairings, rand.New(rand.NewSource(1)))

	var names []string
	for _, bot := range bots {
		names = append(names, bot.Name)
	}
	slices.Sort(names)
	slices.Sort(free)
	if !slices.Equal(names, free) {
		t.Errorf("names = %v, want exactly the untaken ones %v", names, free)
	}
}

func TestBotDeckHasNoNilFieldsAndNoUnresolvableAbility(t *testing.T) {
	cat, pairings := botCatalogs()
	reference := threeSlotReference(cat)

	for seed := int64(0); seed < botSeeds; seed++ {
		for _, bot := range generate(cat, pairings, reference, 3, seed) {
			for _, slot := range bot.Deck {
				if slot.Costume == nil || slot.MainWeapon == nil || slot.Thought == nil || slot.Thought.ThoughtId != 0 {
					t.Fatalf("seed %d: costume, main weapon or thought is nil or set: %+v", seed, slot)
				}
				if _, known := cat.Costume.Costumes[slot.Costume.CostumeId]; !known {
					t.Fatalf("seed %d: unknown costume %d", seed, slot.Costume.CostumeId)
				}
				if len(slot.CharacterBoardAbilities) != 0 || len(slot.AwakenAbilities) != 0 || len(slot.CostumeLotteryEffectAbilities) != 0 {
					t.Fatalf("seed %d: character-specific ability lists must be empty: %+v", seed, slot)
				}
				for _, weapon := range append([]*pb.WeaponInfo{slot.MainWeapon}, slot.SubWeapon...) {
					if _, known := cat.Weapon.Weapons[weapon.WeaponId]; !known || weapon.WeaponAwakenAbility == nil {
						t.Fatalf("seed %d: weapon %d unknown or without an awaken ability", seed, weapon.WeaponId)
					}
					for _, ability := range weapon.WeaponAbility {
						if !cat.Opponent.AbilityResolves(ability.AbilityId, ability.Level) {
							t.Fatalf("seed %d: ability %d level %d does not resolve", seed, ability.AbilityId, ability.Level)
						}
					}
				}
			}
		}
	}
}

func TestBotsAreDeterministicPerSeed(t *testing.T) {
	cat, pairings := botCatalogs()
	reference := threeSlotReference(cat)

	first := generate(cat, pairings, reference, 3, 7)
	second := generate(cat, pairings, reference, 3, 7)

	if len(first) != 3 || len(second) != 3 {
		t.Fatalf("got %d and %d bots, want 3 each", len(first), len(second))
	}
	for i := range first {
		same := first[i].Name == second[i].Name && first[i].Points == second[i].Points && slices.Equal(first[i].Card.CostumeIds, second[i].Card.CostumeIds) && len(first[i].Deck) == len(second[i].Deck)
		for j := range first[i].Deck {
			same = same && proto.Equal(first[i].Deck[j], second[i].Deck[j])
		}
		if !same {
			t.Errorf("bot %d differs between two runs of the same seed", i)
		}
	}
}

func TestBotCardDescribesTheDeck(t *testing.T) {
	cat, pairings := botCatalogs()
	bot := generate(cat, pairings, threeSlotReference(cat), 1, 3)[0]

	for i, slot := range bot.Deck {
		if bot.Card.CostumeIds[i] != slot.Costume.CostumeId || bot.Card.MainWeaponAttributeTypes[i] != cat.Weapon.Weapons[slot.MainWeapon.WeaponId].AttributeType {
			t.Errorf("slot %d: card %v %v does not match the deck", i, bot.Card.CostumeIds, bot.Card.MainWeaponAttributeTypes)
		}
	}
	if !slices.Contains(bot.Card.CostumeIds, bot.Card.MostPowerfulCostumeId) {
		t.Errorf("most powerful costume %d is not in the deck %v", bot.Card.MostPowerfulCostumeId, bot.Card.CostumeIds)
	}
}

func TestEncodedDeckDecodesToAnEqualDeck(t *testing.T) {
	cat, pairings := botCatalogs()
	deck := generate(cat, pairings, threeSlotReference(cat), 1, 5)[0].Deck

	data, err := EncodeDeck(deck)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	decoded, err := DecodeDeck(data)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}

	if len(decoded) != len(deck) {
		t.Fatalf("decoded %d slots, want %d", len(decoded), len(deck))
	}
	for i := range deck {
		if !proto.Equal(deck[i], decoded[i]) {
			t.Errorf("slot %d differs after the round trip", i)
		}
		if decoded[i].Thought == nil || decoded[i].MainWeapon.WeaponAwakenAbility == nil {
			t.Errorf("slot %d lost a never-nil field in the round trip", i)
		}
	}
}
