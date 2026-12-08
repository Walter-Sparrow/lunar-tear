package pvp

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"math/rand"
	"runtime"
	"slices"
	"sync"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/costumebonus"
	"lunar-tear/server/internal/deckpower"
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/partslottery"
	"lunar-tear/server/internal/store"

	"google.golang.org/protobuf/proto"
)

const (
	LadderSize = 4000

	botMaxPercent          = 100
	botMinPercent          = 1
	botBuildTries          = 6
	botTargetMarginDivisor = 8
	botCalibrationStep     = 5
	botCalibrationDecks    = 6

	botMaxPlayerLevel      = 120
	botContenderPercent    = 20
	botMaxCharacterLevel   = 10
	botMaxCostumeBreaks    = 4
	botMaxWeaponBreaks     = 4
	botWeaponAwakenPercent = 70
	botMaxCompanionLevel   = 50
	botMaxPartsLevel       = 15
	botPartsSubStatusLevel = 1

	botCostumeCountMin   = 8
	botCostumeCountMax   = 12
	botWeaponCountMin    = 20
	botWeaponCountMax    = 30
	botCompanionCountMin = 3
	botCompanionCountMax = 5
	botPartsCount        = 12
	botThoughtCount      = 6

	botSignatureWeaponPercent = 60
	botHealerPercent          = 50
	botDeckSlots              = 3
	botDeckSubWeapons         = 2
	botDeckParts              = 3
)

var botElements = []int32{
	int32(model.AttributeTypeFire),
	int32(model.AttributeTypeWater),
	int32(model.AttributeTypeWind),
	int32(model.AttributeTypeLight),
	int32(model.AttributeTypeDark),
}

type rarityMix struct {
	weak   int32
	strong int32
}

var rarityMixes = map[int32]rarityMix{
	model.RarityNormal: {4, 0},
	model.RarityRare:   {6, 1},
	model.RaritySRare:  {4, 4},
	model.RaritySSRare: {1, 20},
	model.RarityLegend: {0, 4},
}

type botTier struct {
	percent int64
}

type LadderBot struct {
	Name     string
	Level    int32
	PvpPoint int32
	Card     OpponentCard
	Deck     []*pb.PvpDeckCharacter
}

type poolCostume struct {
	master    masterdata.EntityMCostume
	attribute int32
}

type botPool struct {
	costumeScores    map[int32]int32
	stainedGlasses   []masterdata.EntityMStainedGlass
	boardBonuses     map[int32]costumebonus.Bonus
	costumesByRarity map[int32][]poolCostume
	weaponsByRarity  map[int32][]masterdata.EntityMWeapon
	companions       []masterdata.EntityMCompanion
	partsByRarity    map[int32][]masterdata.EntityMParts
	thoughtsByRarity map[int32][]masterdata.EntityMThought
	signatureWeapons map[int32]int32
	evolutionGroups  map[int32]int32
}

type botCostume struct {
	master          masterdata.EntityMCostume
	candidate       costumeCandidate
	info            *pb.CostumeInfo
	boardUps        []*pb.CharacterBoardStatusUpInfo
	levelUps        []*pb.CostumeLevelBonusStatusUpInfo
	awakenAbilities []*pb.AwakenAbilityInfo
	awakenStatusUps []*pb.AwakenStatusUpInfo
	glassStatusUps  []*pb.StainedGlassStatusUpInfo
}

type botWeapon struct {
	candidate weaponCandidate
	info      *pb.WeaponInfo
}

type botCompanion struct {
	candidate companionCandidate
	info      *pb.CompanionInfo
}

type botParts struct {
	candidate partsCandidate
	info      *pb.PartsInfo
}

type botThought struct {
	candidate thoughtCandidate
	info      *pb.ThoughtInfo
}

type botCollection struct {
	costumes   []botCostume
	weapons    []botWeapon
	companions []botCompanion
	parts      []botParts
	thoughts   []botThought
}

func GenerateLadder(cat OpponentCatalogs, pairings map[int32]int32, nameMaxLength int, rng *rand.Rand) []LadderBot {
	pool := newBotPool(cat, pairings)
	names := ladderNames(LadderSize, nameMaxLength, rng)
	calibration := calibrateStrength(pool, cat, rng)

	seeds := make([]int64, LadderSize)
	for i := range seeds {
		seeds[i] = rng.Int63()
	}
	points := ladderPoints(LadderSize, rng)

	bots := make([]LadderBot, LadderSize)
	indices := make(chan int)
	var workers sync.WaitGroup
	for range runtime.NumCPU() {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for i := range indices {
				low, high := ladderForceRange(int32(i + 1))
				deck, card, percent := buildTargetedDeck(pool, cat, calibration, low, high, rand.New(rand.NewSource(seeds[i])))

				bots[i] = LadderBot{
					Name:     names[i],
					Level:    botTier{percent: percent}.level(botMaxPlayerLevel),
					PvpPoint: points[i],
					Card:     card,
					Deck:     deck,
				}
			}
		}()
	}
	for i := range bots {
		indices <- i
	}
	close(indices)
	workers.Wait()

	return bots
}

type strengthCalibration struct {
	percents []int64
	forces   []int32
}

func calibrateStrength(pool botPool, cat OpponentCatalogs, rng *rand.Rand) strengthCalibration {
	var percents []int64
	for percent := int64(botMinPercent); percent < botMaxPercent; percent += botCalibrationStep {
		percents = append(percents, percent)
	}
	percents = append(percents, botMaxPercent)

	seeds := make([]int64, len(percents))
	for i := range seeds {
		seeds[i] = rng.Int63()
	}

	medians := make([]int32, len(percents))
	jobs := make(chan int)
	var workers sync.WaitGroup
	for range runtime.NumCPU() {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for i := range jobs {
				jobRng := rand.New(rand.NewSource(seeds[i]))
				forces := make([]int32, botCalibrationDecks)
				for j := range forces {
					forces[j] = botCard(dealBotDeck(botTier{percent: percents[i]}, pool, cat, jobRng), cat).DeckPower
				}
				slices.Sort(forces)
				medians[i] = forces[len(forces)/2]
			}
		}()
	}
	for i := range percents {
		jobs <- i
	}
	close(jobs)
	workers.Wait()

	for i := 1; i < len(medians); i++ {
		medians[i] = max(medians[i], medians[i-1])
	}

	return strengthCalibration{percents: percents, forces: medians}
}

func (c strengthCalibration) percentFor(force int32) int64 {
	i := slices.IndexFunc(c.forces, func(f int32) bool { return f >= force })
	switch {
	case i < 0:
		return botMaxPercent
	case i == 0:
		return c.percents[0]
	}

	span := int64(c.forces[i] - c.forces[i-1])
	if span == 0 {
		return c.percents[i]
	}

	return c.percents[i-1] + (c.percents[i]-c.percents[i-1])*int64(force-c.forces[i-1])/span
}

func buildTargetedDeck(pool botPool, cat OpponentCatalogs, calibration strengthCalibration, low, high int32, rng *rand.Rand) ([]*pb.PvpDeckCharacter, OpponentCard, int64) {
	margin := (high - low) / botTargetMarginDivisor
	target := low + margin + rng.Int31n(high-low-2*margin)
	percent := calibration.percentFor(target)

	var bestDeck []*pb.PvpDeckCharacter
	var bestCard OpponentCard
	var bestPercent int64
	bestDistance := int32(math.MaxInt32)
	for range botBuildTries {
		deck := dealBotDeck(botTier{percent: percent}, pool, cat, rng)
		card := botCard(deck, cat)

		distance := max(low-card.DeckPower, card.DeckPower-(high-1), 0)
		if distance < bestDistance {
			bestDeck, bestCard, bestPercent, bestDistance = deck, card, percent, distance
		}
		if distance == 0 {
			break
		}

		percent = min(max(percent*int64(target)/int64(max(card.DeckPower, 1)), botMinPercent), botMaxPercent)
	}

	return bestDeck, bestCard, bestPercent
}

func EncodeDeck(deck []*pb.PvpDeckCharacter) ([]byte, error) {
	return proto.Marshal(&pb.StartBattleResponse{OpponentDeckCharacter: deck})
}

func DecodeDeck(data []byte) ([]*pb.PvpDeckCharacter, error) {
	var container pb.StartBattleResponse
	if err := proto.Unmarshal(data, &container); err != nil {
		return nil, fmt.Errorf("decode bot deck: %w", err)
	}

	return container.OpponentDeckCharacter, nil
}

func (t botTier) scale(value int32) int32 {
	return int32(int64(value) * t.percent / 100)
}

func (t botTier) level(value int32) int32 {
	if value < 1 {
		return value
	}

	return max(t.scale(value), 1)
}

func (t botTier) dealtCount(lowest, highest int, rng *rand.Rand) int {
	floor := lowest + int(int64(highest-lowest)*t.percent/100)

	return floor + rng.Intn(highest-floor+1)
}

func (t botTier) stats(stats costumebonus.Stats) costumebonus.Stats {
	return costumebonus.Stats{
		Hp:             t.scale(stats.Hp),
		Attack:         t.scale(stats.Attack),
		Vitality:       t.scale(stats.Vitality),
		Agility:        t.scale(stats.Agility),
		CriticalRatio:  t.scale(stats.CriticalRatio),
		CriticalAttack: t.scale(stats.CriticalAttack),
	}
}

var boardStatusUpKinds = map[model.CharacterBoardStatusUpType]model.StatusKindType{
	model.CharacterBoardStatusUpTypeAgilityAdd:       model.StatusKindTypeAgility,
	model.CharacterBoardStatusUpTypeAgilityMultiply:  model.StatusKindTypeAgility,
	model.CharacterBoardStatusUpTypeAttackAdd:        model.StatusKindTypeAttack,
	model.CharacterBoardStatusUpTypeAttackMultiply:   model.StatusKindTypeAttack,
	model.CharacterBoardStatusUpTypeCritAttackAdd:    model.StatusKindTypeCriticalAttack,
	model.CharacterBoardStatusUpTypeCritRatioAdd:     model.StatusKindTypeCriticalRatio,
	model.CharacterBoardStatusUpTypeHpAdd:            model.StatusKindTypeHp,
	model.CharacterBoardStatusUpTypeHpMultiply:       model.StatusKindTypeHp,
	model.CharacterBoardStatusUpTypeVitalityAdd:      model.StatusKindTypeVitality,
	model.CharacterBoardStatusUpTypeVitalityMultiply: model.StatusKindTypeVitality,
}

func fullBoardBonuses(board *masterdata.CharacterBoardCatalog) map[int32]costumebonus.Bonus {
	bonuses := map[int32]costumebonus.Bonus{}
	for _, panel := range board.PanelById {
		for _, effect := range board.ReleaseEffectsByGroupId[panel.CharacterBoardPanelReleaseEffectGroupId] {
			if model.CharacterBoardEffectType(effect.CharacterBoardEffectType) != model.CharacterBoardEffectTypeStatusUp {
				continue
			}

			statusUp, ok := board.StatusUpById[effect.CharacterBoardEffectId]
			if !ok {
				continue
			}

			statusUpType := model.CharacterBoardStatusUpType(statusUp.CharacterBoardStatusUpType)
			for _, target := range board.EffectTargetsByGroupId[statusUp.CharacterBoardEffectTargetGroupId] {
				if target.TargetValue == 0 {
					continue
				}
				bonus := bonuses[target.TargetValue]
				bonus.Accumulate(model.StatusUpTypeToCalcType(statusUpType), boardStatusUpKinds[statusUpType], effect.EffectValue)
				bonuses[target.TargetValue] = bonus

				break
			}
		}
	}

	return bonuses
}

func newBotPool(cat OpponentCatalogs, pairings map[int32]int32) botPool {
	pool := botPool{
		boardBonuses:     fullBoardBonuses(cat.CharacterBoard),
		costumesByRarity: map[int32][]poolCostume{},
		weaponsByRarity:  map[int32][]masterdata.EntityMWeapon{},
		partsByRarity:    map[int32][]masterdata.EntityMParts{},
		thoughtsByRarity: map[int32][]masterdata.EntityMThought{},
		signatureWeapons: pairings,
		evolutionGroups:  map[int32]int32{},
	}

	seen := map[int32]bool{}
	for _, costumeId := range slices.Sorted(maps.Keys(pairings)) {
		costume, known := cat.Costume.Costumes[costumeId]
		proper, hasAttribute := cat.DeckPower.ProperAttributeHp[costumeId]
		stages := weaponStages(pairings[costumeId], cat)
		if !known || !hasAttribute || len(stages) == 0 {
			continue
		}
		pool.costumesByRarity[costume.RarityType] = append(pool.costumesByRarity[costume.RarityType], poolCostume{costume, proper.CostumeProperAttributeType})
		for _, stage := range stages {
			if seen[stage.WeaponId] {
				continue
			}
			seen[stage.WeaponId] = true
			pool.weaponsByRarity[stage.RarityType] = append(pool.weaponsByRarity[stage.RarityType], stage)
			pool.evolutionGroups[stage.WeaponId] = stages[len(stages)-1].WeaponId
		}
	}

	for _, id := range slices.Sorted(maps.Keys(cat.Opponent.StainedGlasses)) {
		pool.stainedGlasses = append(pool.stainedGlasses, cat.Opponent.StainedGlasses[id])
	}

	pool.companions = slices.Collect(maps.Values(cat.Companion.CompanionById))
	slices.SortFunc(pool.companions, func(a, b masterdata.EntityMCompanion) int { return cmp.Compare(a.CompanionId, b.CompanionId) })

	for _, partsId := range slices.Sorted(maps.Keys(cat.Parts.PartsById)) {
		parts := cat.Parts.PartsById[partsId]
		if cat.Opponent.PartsGroupIds[parts.PartsGroupId] {
			pool.partsByRarity[parts.RarityType] = append(pool.partsByRarity[parts.RarityType], parts)
		}
	}

	for _, thoughtId := range slices.Sorted(maps.Keys(cat.Opponent.Thoughts)) {
		thought := cat.Opponent.Thoughts[thoughtId]
		if cat.Opponent.AbilityResolves(thought.AbilityId, thought.AbilityLevel) {
			pool.thoughtsByRarity[thought.RarityType] = append(pool.thoughtsByRarity[thought.RarityType], thought)
		}
	}

	pool.costumeScores = map[int32]int32{}
	for _, costumes := range pool.costumesByRarity {
		for _, costume := range costumes {
			strongest := newBotCostume(costume, pool, botTier{percent: botMaxPercent}, cat)
			pool.costumeScores[costume.master.CostumeId] = deckpower.CostumePower(slotBuild{costume: strongest}.character(), cat.DeckPower)
		}
	}

	return pool
}

func weaponStages(rootId int32, cat OpponentCatalogs) []masterdata.EntityMWeapon {
	var stages []masterdata.EntityMWeapon
	visited := map[int32]bool{}
	for id := rootId; !visited[id]; id = cat.Weapon.EvolutionNextWeaponId[id] {
		visited[id] = true
		weapon, ok := cat.Weapon.Weapons[id]
		if !ok {
			break
		}
		stages = append(stages, weapon)
	}

	return stages
}

func mainWeaponStage(stages []masterdata.EntityMWeapon, rarity int32) (masterdata.EntityMWeapon, bool) {
	if len(stages) == 0 {
		return masterdata.EntityMWeapon{}, false
	}

	if i := slices.IndexFunc(stages, func(w masterdata.EntityMWeapon) bool { return w.RarityType == rarity }); i >= 0 {
		return stages[i], true
	}

	chosen := stages[0]
	for _, stage := range stages {
		if stage.RarityType <= rarity {
			chosen = stage
		}
	}

	return chosen, true
}

func dealBotDeck(tier botTier, pool botPool, cat OpponentCatalogs, rng *rand.Rand) []*pb.PvpDeckCharacter {
	collection := dealCollection(tier, pool, cat, rng)
	element := botElements[rng.Intn(len(botElements))]
	healer := rng.Intn(100) < botHealerPercent

	return organizeDeck(collection, element, healer, cat)
}

func dealCollection(tier botTier, pool botPool, cat OpponentCatalogs, rng *rand.Rand) botCollection {
	var collection botCollection

	collection.costumes = dealCostumes(tier, pool, cat, rng)
	collection.weapons = dealWeapons(tier, pool, collection.costumes, cat, rng)

	for _, i := range rng.Perm(len(pool.companions))[:min(len(pool.companions), tier.dealtCount(botCompanionCountMin, botCompanionCountMax, rng))] {
		companion := pool.companions[i]
		collection.companions = append(collection.companions, botCompanion{
			candidate: companionCandidate{companionId: companion.CompanionId, attribute: companion.AttributeType},
			info:      &pb.CompanionInfo{CompanionId: companion.CompanionId, Level: tier.level(botMaxCompanionLevel)},
		})
	}

	collection.parts = dealParts(tier, pool, rng)
	collection.thoughts = dealThoughts(tier, pool, rng)

	return collection
}

func dealCostumes(tier botTier, pool botPool, cat OpponentCatalogs, rng *rand.Rand) []botCostume {
	remaining := map[int32][]poolCostume{}
	for rarity, costumes := range pool.costumesByRarity {
		remaining[rarity] = slices.Clone(costumes)
	}

	count := tier.dealtCount(botCostumeCountMin, botCostumeCountMax, rng)
	var dealt []botCostume
	for len(dealt) < count {
		rarity, ok := drawRarity(remaining, tier, rng)
		if !ok {
			break
		}

		picked := remaining[rarity][rng.Intn(len(remaining[rarity]))]
		for range int(tier.percent / botContenderPercent) {
			if contender := remaining[rarity][rng.Intn(len(remaining[rarity]))]; pool.costumeScores[contender.master.CostumeId] > pool.costumeScores[picked.master.CostumeId] {
				picked = contender
			}
		}
		for r, costumes := range remaining {
			remaining[r] = slices.DeleteFunc(costumes, func(c poolCostume) bool { return c.master.CharacterId == picked.master.CharacterId })
		}

		dealt = append(dealt, newBotCostume(picked, pool, tier, cat))
	}

	levels := make(map[string]store.CostumeState, len(dealt))
	for i, costume := range dealt {
		levels[fmt.Sprint(i)] = store.CostumeState{CostumeId: costume.master.CostumeId, Level: costume.info.Level}
	}

	bonuses := costumebonus.LevelBonusesByCharacter(cat.CostumeBonus, levels)
	for i := range dealt {
		dealt[i].levelUps = convertRows(bonusRowsOf(bonuses, dealt[i].master.CharacterId), costumeLevelBonusStatusUp)
	}

	return dealt
}

func newBotCostume(picked poolCostume, pool botPool, tier botTier, cat OpponentCatalogs) botCostume {
	limitBreaks := tier.scale(botMaxCostumeBreaks)
	rarity := picked.master.RarityType

	candidate := costumeCandidate{
		costumeId:   picked.master.CostumeId,
		characterId: picked.master.CharacterId,
		attribute:   picked.attribute,
		recovery:    map[model.CostumeAutoOrganizationConditionType]int32{},
	}
	for _, row := range cat.Costume.AutoOrganizationByCostumeId[picked.master.CostumeId] {
		condition := model.CostumeAutoOrganizationConditionType(row.CostumeAutoOrganizationConditionType)
		if condition == model.CostumeAutoOrganizationConditionTypeAttackerIgnoreTarget {
			candidate.ignoreTarget = true
		} else {
			candidate.recovery[condition] = row.TargetValue
		}
	}

	board := pool.boardBonuses[picked.master.CharacterId]
	boardRows := []statRow{
		{model.StatusCalculationTypeAdd, tier.stats(board.Add)},
		{model.StatusCalculationTypeMultiply, tier.stats(board.Multiply)},
	}

	awakenCount := tier.scale(int32(len(cat.Costume.AwakenEffectsByGroupAndStep[cat.Costume.AwakenByCostumeId[picked.master.CostumeId].CostumeAwakenEffectGroupId])))
	var awakenBonus costumebonus.Bonus
	for step := int32(1); step <= awakenCount; step++ {
		effect := cat.Costume.AwakenEffectsByGroupAndStep[cat.Costume.AwakenByCostumeId[picked.master.CostumeId].CostumeAwakenEffectGroupId][step]
		if model.CostumeAwakenEffectType(effect.CostumeAwakenEffectType) != model.CostumeAwakenEffectTypeStatusUp {
			continue
		}
		for _, row := range cat.Costume.AwakenStatusUpByGroup[effect.CostumeAwakenEffectId] {
			awakenBonus.Accumulate(model.StatusCalculationType(row.StatusCalculationType), model.StatusKindType(row.StatusKindType), row.EffectValue)
		}
	}

	var glass costumebonus.Bonus
	for _, glassRow := range pool.stainedGlasses {
		if !stainedGlassTargets(cat.Opponent.StainedGlassTargets[glassRow.StainedGlassStatusUpTargetGroupId], picked.master) {
			continue
		}
		for _, row := range cat.Opponent.StainedGlassStatusUps[glassRow.StainedGlassStatusUpGroupId] {
			glass.Accumulate(model.StatusCalculationType(row.StatusCalculationType), model.StatusKindType(row.StatusKindType), row.EffectValue)
		}
	}
	glassRows := []statRow{
		{model.StatusCalculationTypeAdd, tier.stats(glass.Add)},
		{model.StatusCalculationTypeMultiply, tier.stats(glass.Multiply)},
	}

	return botCostume{
		glassStatusUps:  convertRows(glassRows, stainedGlassStatusUp),
		master:          picked.master,
		candidate:       candidate,
		boardUps:        convertRows(boardRows, characterBoardStatusUp),
		awakenAbilities: costumeAwakenAbilities(store.CostumeState{CostumeId: picked.master.CostumeId, AwakenCount: awakenCount}, cat),
		awakenStatusUps: convertRows(bonusRows(awakenBonus), awakenStatusUp),
		info: &pb.CostumeInfo{
			CostumeId:        picked.master.CostumeId,
			LimitBreakCount:  limitBreaks,
			Level:            tier.level(cat.Costume.MaxLevelByRarity[rarity].Evaluate(limitBreaks)),
			ActiveSkillLevel: tier.level(cat.Costume.ActiveSkillMaxLevelByRarity[rarity].Evaluate(limitBreaks)),
			CharacterLevel:   tier.level(botMaxCharacterLevel),
		},
	}
}

func dealWeapons(tier botTier, pool botPool, costumes []botCostume, cat OpponentCatalogs, rng *rand.Rand) []botWeapon {
	remaining := map[int32][]masterdata.EntityMWeapon{}
	for rarity, weapons := range pool.weaponsByRarity {
		remaining[rarity] = slices.Clone(weapons)
	}

	var dealt []botWeapon
	take := func(weapon masterdata.EntityMWeapon) {
		for rarity, weapons := range remaining {
			remaining[rarity] = slices.DeleteFunc(weapons, func(w masterdata.EntityMWeapon) bool { return w.WeaponId == weapon.WeaponId })
		}
		dealt = append(dealt, newBotWeapon(weapon, pool, tier, cat))
	}

	for _, costume := range costumes {
		if rng.Intn(100) >= botSignatureWeaponPercent {
			continue
		}
		rarity, ok := drawRarity(pool.weaponsByRarity, tier, rng)
		stage, found := mainWeaponStage(weaponStages(pool.signatureWeapons[costume.master.CostumeId], cat), rarity)
		if ok && found && !slices.ContainsFunc(dealt, func(w botWeapon) bool { return w.candidate.weaponId == stage.WeaponId }) {
			take(stage)
		}
	}

	count := tier.dealtCount(botWeaponCountMin, botWeaponCountMax, rng)
	for len(dealt) < count {
		rarity, ok := drawRarity(remaining, tier, rng)
		if !ok {
			break
		}
		take(remaining[rarity][rng.Intn(len(remaining[rarity]))])
	}

	return dealt
}

func newBotWeapon(master masterdata.EntityMWeapon, pool botPool, tier botTier, cat OpponentCatalogs) botWeapon {
	enhanceId := master.WeaponSpecificEnhanceId
	limitBreaks := tier.scale(botMaxWeaponBreaks)

	var skills []store.WeaponSkillState
	skillLevel := tier.level(cat.Weapon.SkillMaxLevelByEnhanceId[enhanceId].Evaluate(limitBreaks))
	for _, row := range cat.Weapon.SkillGroupsByGroupId[master.WeaponSkillGroupId] {
		skills = append(skills, store.WeaponSkillState{SlotNumber: row.SlotNumber, Level: skillLevel})
	}

	var abilities []store.WeaponAbilityState
	abilityLevel := tier.level(cat.Weapon.AbilityMaxLevelByEnhanceId[enhanceId].Evaluate(limitBreaks))
	for _, row := range cat.Weapon.AbilityGroupsByGroupId[master.WeaponAbilityGroupId] {
		abilities = append(abilities, store.WeaponAbilityState{SlotNumber: row.SlotNumber, Level: abilityLevel})
	}

	level := tier.level(cat.Weapon.MaxLevelByEnhanceId[enhanceId].Evaluate(limitBreaks))
	awakenAbility, awakenStatusUps := &pb.AwakenAbilityInfo{}, []*pb.AwakenStatusUpInfo(nil)
	if awaken, ok := cat.Weapon.AwakenByWeaponId[master.WeaponId]; ok && tier.percent >= botWeaponAwakenPercent {
		awakenAbility, awakenStatusUps = weaponAwakenEffects(master.WeaponId, cat)
		level = tier.level(cat.Weapon.MaxLevelByEnhanceId[enhanceId].Evaluate(limitBreaks) + awaken.LevelLimitUp)
	}

	return botWeapon{
		candidate: weaponCandidate{
			weaponId:       master.WeaponId,
			weaponType:     master.WeaponType,
			attribute:      master.AttributeType,
			evolutionGroup: pool.evolutionGroups[master.WeaponId],
		},
		info: &pb.WeaponInfo{
			WeaponId:              master.WeaponId,
			LimitBreakCount:       limitBreaks,
			Level:                 level,
			WeaponSkill:           weaponSkills(master, skills, cat),
			WeaponAbility:         weaponAbilities(master, abilities, cat),
			WeaponAwakenAbility:   awakenAbility,
			WeaponAwakenStatusUps: awakenStatusUps,
		},
	}
}

func dealParts(tier botTier, pool botPool, rng *rand.Rand) []botParts {
	usedGroups := map[int32]bool{}

	var dealt []botParts
	for len(dealt) < botPartsCount {
		rarity, ok := drawRarity(pool.partsByRarity, tier, rng)
		if !ok {
			break
		}

		picked := pool.partsByRarity[rarity][rng.Intn(len(pool.partsByRarity[rarity]))]
		if usedGroups[picked.PartsGroupId] {
			continue
		}
		usedGroups[picked.PartsGroupId] = true

		dealt = append(dealt, botParts{
			candidate: partsCandidate{partsId: picked.PartsId, groupId: picked.PartsGroupId},
			info:      newBotPartsInfo(picked, tier),
		})
	}

	return dealt
}

func dealThoughts(tier botTier, pool botPool, rng *rand.Rand) []botThought {
	remaining := map[int32][]masterdata.EntityMThought{}
	for rarity, thoughts := range pool.thoughtsByRarity {
		remaining[rarity] = slices.Clone(thoughts)
	}

	var dealt []botThought
	for len(dealt) < botThoughtCount {
		rarity, ok := drawRarity(remaining, tier, rng)
		if !ok {
			break
		}

		i := rng.Intn(len(remaining[rarity]))
		picked := remaining[rarity][i]
		remaining[rarity] = slices.Delete(remaining[rarity], i, i+1)

		dealt = append(dealt, botThought{
			candidate: thoughtCandidate{thoughtId: picked.ThoughtId},
			info:      &pb.ThoughtInfo{ThoughtId: picked.ThoughtId},
		})
	}

	return dealt
}

func newBotPartsInfo(parts masterdata.EntityMParts, tier botTier) *pb.PartsInfo {
	level := tier.level(botMaxPartsLevel)
	info := &pb.PartsInfo{
		PartsId:           parts.PartsId,
		Level:             level,
		PartsMainStatusId: partslottery.RollMainStatusId(parts.PartsStatusMainLotteryGroupId),
	}

	opened := partslottery.RollInitialSubStatusCount(parts.PartsInitialLotteryId)
	for slot := int32(1); slot <= int32(level)/3 && slot <= 4; slot++ {
		opened = max(opened, slot)
	}

	var taken []partslottery.Stat
	for range opened {
		sub, ok := partslottery.RollSubStatus(parts.PartsStatusSubLotteryGroupId, taken)
		if !ok {
			break
		}
		taken = append(taken, sub.Stat)
		info.SubPartsStatus = append(info.SubPartsStatus, &pb.PartsSubStatusInfo{
			Level:                 botPartsSubStatusLevel,
			StatusKindType:        int32(sub.Stat.Kind),
			StatusCalculationType: int32(sub.Stat.Calculation),
			StatusChangeValue:     sub.Value,
		})
	}

	return info
}

var botRarities = []int32{model.RarityNormal, model.RarityRare, model.RaritySRare, model.RaritySSRare, model.RarityLegend}

func drawRarity[T any](byRarity map[int32][]T, tier botTier, rng *rand.Rand) (int32, bool) {
	var rarities [5]int32
	var weights [5]int64
	var count int
	var total int64
	for _, rarity := range botRarities {
		if len(byRarity[rarity]) == 0 {
			continue
		}

		mix := rarityMixes[rarity]
		rarities[count] = rarity
		weights[count] = max(int64(mix.weak)*100+int64(mix.strong-mix.weak)*tier.percent, 0)
		total += weights[count]
		count++
	}
	if count == 0 {
		return 0, false
	}
	if total == 0 {
		return rarities[rng.Intn(count)], true
	}

	roll := rng.Int63n(total)
	for i := range count {
		if roll < weights[i] {
			return rarities[i], true
		}
		roll -= weights[i]
	}

	return rarities[count-1], true
}

func botCard(deck []*pb.PvpDeckCharacter, cat OpponentCatalogs) OpponentCard {
	force := deckpower.Calculate(deck, cat.DeckPower)
	card := OpponentCard{DeckPower: force.Total}

	var highestPower int32
	for i, slot := range deck {
		card.MainWeaponAttributeTypes = append(card.MainWeaponAttributeTypes, cat.Weapon.Weapons[slot.MainWeapon.WeaponId].AttributeType)
		card.CostumeIds = append(card.CostumeIds, slot.Costume.CostumeId)
		if i == 0 || force.Characters[i] > highestPower {
			highestPower = force.Characters[i]
			card.MostPowerfulCostumeId = slot.Costume.CostumeId
		}
	}

	return card
}
