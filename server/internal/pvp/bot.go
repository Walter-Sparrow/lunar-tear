package pvp

import (
	"cmp"
	"fmt"
	"maps"
	"math/rand"
	"slices"
	"strings"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/costumebonus"
	"lunar-tear/server/internal/deckpower"
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"

	"google.golang.org/protobuf/proto"
)

const (
	botMaxCount        = 3
	botWeakPercent     = 80
	botMiddlePercent   = 90
	botStrongPercent   = 100
	botWeakPointsGap   = 2 * gapPerStep
	botMiddlePointsGap = gapPerStep
	botStrongPointsGap = 0
)

type botTier struct {
	percent   int64
	pointsGap int32
}

var botTiers = []botTier{
	{botWeakPercent, botWeakPointsGap},
	{botMiddlePercent, botMiddlePointsGap},
	{botStrongPercent, botStrongPointsGap},
}

type BotRequest struct {
	Reference  []*pb.PvpDeckCharacter
	Level      int32
	Points     int32
	Count      int
	TakenNames []string
}

type Bot struct {
	Name   string
	Level  int32
	Points int32
	Deck   []*pb.PvpDeckCharacter
	Card   OpponentCard
}

type botPool struct {
	costumesByRarity      map[int32][]masterdata.EntityMCostume
	weapons               []masterdata.EntityMWeapon
	companionsByAttribute map[int32][]masterdata.EntityMCompanion
	signatureWeapons      map[int32]int32
}

type statusUpRow interface {
	GetStatusCalculationType() int32
	GetHp() int32
	GetAttack() int32
	GetVitality() int32
	GetAgility() int32
	GetCriticalRatio() int32
	GetCriticalAttack() int32
}

func GenerateBots(req BotRequest, cat OpponentCatalogs, pairings map[int32]int32, rng *rand.Rand) []Bot {
	count := min(req.Count, botMaxCount)
	if count <= 0 {
		return nil
	}

	pool := newBotPool(cat, pairings)
	freeNames := freeBotNames(req.TakenNames)

	var bots []Bot
	for _, tier := range botTiers[:count] {
		deck := botDeck(req.Reference, tier, pool, rng, cat)
		if len(deck) == 0 {
			continue
		}

		bots = append(bots, Bot{
			Name:   drawBotName(&freeNames, rng),
			Level:  req.Level,
			Points: max(req.Points-tier.pointsGap, 0),
			Deck:   deck,
			Card:   botCard(deck, cat),
		})
	}

	return bots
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

func (t botTier) stats(row statusUpRow) costumebonus.Stats {
	return costumebonus.Stats{
		Hp:             t.scale(row.GetHp()),
		Attack:         t.scale(row.GetAttack()),
		Vitality:       t.scale(row.GetVitality()),
		Agility:        t.scale(row.GetAgility()),
		CriticalRatio:  t.scale(row.GetCriticalRatio()),
		CriticalAttack: t.scale(row.GetCriticalAttack()),
	}
}

func newBotPool(cat OpponentCatalogs, pairings map[int32]int32) botPool {
	pool := botPool{
		costumesByRarity:      map[int32][]masterdata.EntityMCostume{},
		companionsByAttribute: map[int32][]masterdata.EntityMCompanion{},
		signatureWeapons:      pairings,
	}

	seen := map[int32]bool{}
	for _, costumeId := range slices.Sorted(maps.Keys(pairings)) {
		costume, ok := cat.Costume.Costumes[costumeId]
		stages := weaponStages(pairings[costumeId], cat)
		if !ok || len(stages) == 0 {
			continue
		}
		pool.costumesByRarity[costume.RarityType] = append(pool.costumesByRarity[costume.RarityType], costume)
		for _, stage := range stages {
			if !seen[stage.WeaponId] {
				seen[stage.WeaponId] = true
				pool.weapons = append(pool.weapons, stage)
			}
		}
	}
	slices.SortFunc(pool.weapons, func(a, b masterdata.EntityMWeapon) int { return cmp.Compare(a.WeaponId, b.WeaponId) })

	for _, companionId := range slices.Sorted(maps.Keys(cat.Companion.CompanionById)) {
		companion := cat.Companion.CompanionById[companionId]
		pool.companionsByAttribute[companion.AttributeType] = append(pool.companionsByAttribute[companion.AttributeType], companion)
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

func atOrBelow[T any](byRarity map[int32][]T, rarity int32) []T {
	best := int32(-1)
	for candidate, items := range byRarity {
		if len(items) > 0 && candidate <= rarity && candidate > best {
			best = candidate
		}
	}

	return byRarity[best]
}

func botDeck(reference []*pb.PvpDeckCharacter, tier botTier, pool botPool, rng *rand.Rand, cat OpponentCatalogs) []*pb.PvpDeckCharacter {
	usedCharacters := map[int32]bool{}
	usedWeapons := map[int32]bool{}

	var deck []*pb.PvpDeckCharacter
	for _, slot := range reference[:min(len(reference), botMaxCount)] {
		if bot, ok := botSlot(slot, tier, usedCharacters, usedWeapons, pool, rng, cat); ok {
			deck = append(deck, bot)
		}
	}

	return deck
}

func botSlot(ref *pb.PvpDeckCharacter, tier botTier, usedCharacters, usedWeapons map[int32]bool, pool botPool, rng *rand.Rand, cat OpponentCatalogs) (*pb.PvpDeckCharacter, bool) {
	if ref.GetCostume() == nil || ref.GetMainWeapon() == nil {
		return nil, false
	}

	refCostume, knownCostume := cat.Costume.Costumes[ref.Costume.CostumeId]
	refMain, knownMain := cat.Weapon.Weapons[ref.MainWeapon.WeaponId]
	if !knownCostume || !knownMain {
		return nil, false
	}

	available := map[int32][]masterdata.EntityMCostume{}
	for rarity, costumes := range pool.costumesByRarity {
		available[rarity] = slices.DeleteFunc(slices.Clone(costumes), func(c masterdata.EntityMCostume) bool {
			stage, ok := mainWeaponStage(weaponStages(pool.signatureWeapons[c.CostumeId], cat), refMain.RarityType)

			return usedCharacters[c.CharacterId] || !ok || usedWeapons[stage.WeaponId]
		})
	}

	candidates := atOrBelow(available, refCostume.RarityType)
	if len(candidates) == 0 {
		return nil, false
	}

	costume := candidates[rng.Intn(len(candidates))]
	main, _ := mainWeaponStage(weaponStages(pool.signatureWeapons[costume.CostumeId], cat), refMain.RarityType)

	usedCharacters[costume.CharacterId] = true
	usedWeapons[main.WeaponId] = true

	bot := &pb.PvpDeckCharacter{
		Costume: &pb.CostumeInfo{
			CostumeId:        costume.CostumeId,
			LimitBreakCount:  tier.scale(ref.Costume.LimitBreakCount),
			Level:            tier.level(ref.Costume.Level),
			ActiveSkillLevel: tier.level(ref.Costume.ActiveSkillLevel),
			CharacterLevel:   tier.level(ref.Costume.CharacterLevel),
		},
		MainWeapon:                    botWeapon(ref.MainWeapon, refMain, main, tier, cat),
		Companion:                     botCompanion(ref.Companion, main.AttributeType, tier, pool, rng, cat),
		CharacterBoardStatusUps:       scaleStatusUps(ref.CharacterBoardStatusUps, tier, characterBoardStatusUp),
		CostumeLevelBonusStatusUps:    scaleStatusUps(ref.CostumeLevelBonusStatusUps, tier, costumeLevelBonusStatusUp),
		AwakenStatusUps:               scaleStatusUps(ref.AwakenStatusUps, tier, awakenStatusUp),
		StainedGlassStatusUps:         scaleStatusUps(ref.StainedGlassStatusUps, tier, stainedGlassStatusUp),
		CostumeLotteryEffectStatusUps: scaleStatusUps(ref.CostumeLotteryEffectStatusUps, tier, costumeLotteryEffectStatusUp),
		Thought:                       &pb.ThoughtInfo{},
	}

	for _, part := range ref.Parts {
		bot.Parts = append(bot.Parts, botParts(part, tier))
	}

	for _, refSub := range ref.SubWeapon {
		refMaster, known := cat.Weapon.Weapons[refSub.WeaponId]
		if !known {
			continue
		}
		if sub, ok := subWeaponFor(refMaster.RarityType, costume, main, usedWeapons, pool, rng); ok {
			usedWeapons[sub.WeaponId] = true
			bot.SubWeapon = append(bot.SubWeapon, botWeapon(refSub, refMaster, sub, tier, cat))
		}
	}

	return bot, true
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

func subWeaponFor(rarity int32, costume masterdata.EntityMCostume, main masterdata.EntityMWeapon, used map[int32]bool, pool botPool, rng *rand.Rand) (masterdata.EntityMWeapon, bool) {
	byRarity := map[int32][]masterdata.EntityMWeapon{}
	for _, weapon := range pool.weapons {
		if weapon.WeaponType == costume.SkillfulWeaponType && weapon.AttributeType == main.AttributeType && !used[weapon.WeaponId] {
			byRarity[weapon.RarityType] = append(byRarity[weapon.RarityType], weapon)
		}
	}

	candidates := atOrBelow(byRarity, rarity)
	if len(candidates) == 0 {
		return masterdata.EntityMWeapon{}, false
	}

	return candidates[rng.Intn(len(candidates))], true
}

func botCompanion(ref *pb.CompanionInfo, attribute int32, tier botTier, pool botPool, rng *rand.Rand, cat OpponentCatalogs) *pb.CompanionInfo {
	if ref == nil {
		return nil
	}

	companionId := ref.CompanionId
	category := cat.Companion.CompanionById[ref.CompanionId].CompanionCategoryType
	sameElement := pool.companionsByAttribute[attribute]
	sameCategory := slices.DeleteFunc(slices.Clone(sameElement), func(c masterdata.EntityMCompanion) bool { return c.CompanionCategoryType != category })
	if candidates := firstNonEmpty(sameCategory, sameElement); len(candidates) > 0 {
		companionId = candidates[rng.Intn(len(candidates))].CompanionId
	}

	return &pb.CompanionInfo{CompanionId: companionId, Level: tier.level(ref.Level)}
}

func firstNonEmpty[T any](preferred, fallback []T) []T {
	if len(preferred) > 0 {
		return preferred
	}

	return fallback
}

func botWeapon(ref *pb.WeaponInfo, refMaster, master masterdata.EntityMWeapon, tier botTier, cat OpponentCatalogs) *pb.WeaponInfo {
	var skills []store.WeaponSkillState
	for _, skill := range ref.WeaponSkill {
		for _, row := range cat.Weapon.SkillGroupsByGroupId[refMaster.WeaponSkillGroupId] {
			if row.SkillId == skill.SkillId {
				skills = append(skills, store.WeaponSkillState{SlotNumber: row.SlotNumber, Level: tier.level(skill.Level)})
				break
			}
		}
	}

	var abilities []store.WeaponAbilityState
	for _, ability := range ref.WeaponAbility {
		for _, row := range cat.Weapon.AbilityGroupsByGroupId[refMaster.WeaponAbilityGroupId] {
			if row.AbilityId == ability.AbilityId {
				abilities = append(abilities, store.WeaponAbilityState{SlotNumber: row.SlotNumber, Level: tier.level(ability.Level)})
				break
			}
		}
	}

	return &pb.WeaponInfo{
		WeaponId:            master.WeaponId,
		LimitBreakCount:     tier.scale(ref.LimitBreakCount),
		Level:               tier.level(ref.Level),
		WeaponSkill:         weaponSkills(master, skills, cat),
		WeaponAbility:       weaponAbilities(master, abilities, cat),
		WeaponAwakenAbility: &pb.AwakenAbilityInfo{},
	}
}

func botParts(ref *pb.PartsInfo, tier botTier) *pb.PartsInfo {
	parts := proto.Clone(ref).(*pb.PartsInfo)
	parts.Level = tier.level(parts.Level)
	for _, sub := range parts.SubPartsStatus {
		sub.Level = tier.level(sub.Level)
	}

	return parts
}

func scaleStatusUps[T statusUpRow](rows []T, tier botTier, build func(model.StatusCalculationType, costumebonus.Stats) T) []T {
	var scaled []T
	for _, row := range rows {
		scaled = append(scaled, build(model.StatusCalculationType(row.GetStatusCalculationType()), tier.stats(row)))
	}

	return scaled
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

func freeBotNames(taken []string) []string {
	return slices.DeleteFunc(slices.Clone(botNames), func(name string) bool {
		return slices.ContainsFunc(taken, func(other string) bool { return strings.EqualFold(name, other) })
	})
}

func drawBotName(free *[]string, rng *rand.Rand) string {
	if len(*free) == 0 {
		return botNames[rng.Intn(len(botNames))]
	}

	i := rng.Intn(len(*free))
	name := (*free)[i]
	*free = slices.Delete(*free, i, i+1)

	return name
}
