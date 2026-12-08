package pvp

import (
	"slices"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/deckpower"
)

type slotBuild struct {
	costume   botCostume
	main      *botWeapon
	subs      []*botWeapon
	companion *botCompanion
	parts     []*botParts
	thought   *botThought
}

type organizer struct {
	cat        OpponentCatalogs
	collection botCollection
	element    int32
	healer     bool
}

func organizeDeck(collection botCollection, element int32, healer bool, cat OpponentCatalogs) []*pb.PvpDeckCharacter {
	o := &organizer{cat: cat, collection: collection, element: element, healer: healer}

	var deck []*pb.PvpDeckCharacter
	for slot := range botDeckSlots {
		if character, ok := o.fillSlot(slot); ok {
			deck = append(deck, character)
		}
	}

	return deck
}

func (b slotBuild) character() *pb.PvpDeckCharacter {
	character := &pb.PvpDeckCharacter{
		Costume:                    b.costume.info,
		CharacterBoardStatusUps:    b.costume.boardUps,
		CostumeLevelBonusStatusUps: b.costume.levelUps,
		AwakenAbilities:            b.costume.awakenAbilities,
		StainedGlassStatusUps:      b.costume.glassStatusUps,
		AwakenStatusUps:            b.costume.awakenStatusUps,
		Thought:                    &pb.ThoughtInfo{},
	}
	if b.thought != nil {
		character.Thought = b.thought.info
	}
	if b.main != nil {
		character.MainWeapon = b.main.info
	}
	for _, sub := range b.subs {
		character.SubWeapon = append(character.SubWeapon, sub.info)
	}
	if b.companion != nil {
		character.Companion = b.companion.info
	}
	for _, parts := range b.parts {
		character.Parts = append(character.Parts, parts.info)
	}

	return character
}

func (o *organizer) force(build slotBuild) int32 {
	return deckpower.Calculate([]*pb.PvpDeckCharacter{build.character()}, o.cat.DeckPower).Characters[0]
}

func (o *organizer) fillSlot(slot int) (*pb.PvpDeckCharacter, bool) {
	costume, ok := o.pickCostume(slot)
	if !ok {
		return nil, false
	}

	build := slotBuild{costume: costume}

	main, ok := o.pickMainWeapon(build)
	if !ok {
		return nil, false
	}
	build.main = main

	for range botDeckSubWeapons {
		if sub, ok := o.pickSubWeapon(build); ok {
			build.subs = append(build.subs, sub)
		}
	}

	if companion, ok := o.pickCompanion(build); ok {
		build.companion = companion
	}

	for range botDeckParts {
		if parts, ok := o.pickParts(build); ok {
			build.parts = append(build.parts, parts)
		}
	}

	if thought, ok := o.pickThought(build); ok {
		build.thought = thought
	}

	return build.character(), true
}

func (o *organizer) pickCostume(slot int) (botCostume, bool) {
	candidates := make([]costumeCandidate, len(o.collection.costumes))
	for i, costume := range o.collection.costumes {
		candidates[i] = costume.candidate
	}

	force := func(c costumeCandidate) int32 {
		costume := o.costumeById(c.costumeId)

		return deckpower.CostumePower(slotBuild{costume: costume}.character(), o.cat.DeckPower)
	}

	var picked costumeCandidate
	var ok bool
	if o.healer && slot == botDeckSlots-1 {
		picked, ok = pickRecoveryCostume(candidates, o.element, force)
	} else {
		picked, ok = pickAttackerCostume(candidates, o.element, force)
	}
	if !ok {
		return botCostume{}, false
	}

	costume := o.costumeById(picked.costumeId)
	o.collection.costumes = slices.DeleteFunc(o.collection.costumes, func(c botCostume) bool { return c.master.CharacterId == costume.master.CharacterId })

	return costume, true
}

func (o *organizer) costumeById(costumeId int32) botCostume {
	return o.collection.costumes[slices.IndexFunc(o.collection.costumes, func(c botCostume) bool { return c.master.CostumeId == costumeId })]
}

func (o *organizer) pickMainWeapon(build slotBuild) (*botWeapon, bool) {
	picked, ok := pickMainWeapon(o.weaponCandidates(), build.costume.master.SkillfulWeaponType, o.element, nil, func(w weaponCandidate) int32 {
		weapon := o.weaponById(w.weaponId)
		trial := build
		trial.main = weapon

		return o.force(trial)
	})
	if !ok {
		return nil, false
	}

	return o.takeWeapon(picked.weaponId), true
}

func (o *organizer) pickSubWeapon(build slotBuild) (*botWeapon, bool) {
	excluded := []int32{build.main.candidate.evolutionGroup}
	for _, sub := range build.subs {
		excluded = append(excluded, sub.candidate.evolutionGroup)
	}

	picked, ok := pickSubWeapon(o.weaponCandidates(), build.costume.master.SkillfulWeaponType, excluded, func(w weaponCandidate) int32 {
		trial := build
		trial.subs = append(slices.Clone(build.subs), o.weaponById(w.weaponId))

		return o.force(trial)
	})
	if !ok {
		return nil, false
	}

	return o.takeWeapon(picked.weaponId), true
}

func (o *organizer) pickCompanion(build slotBuild) (*botCompanion, bool) {
	candidates := make([]companionCandidate, len(o.collection.companions))
	for i, companion := range o.collection.companions {
		candidates[i] = companion.candidate
	}

	picked, ok := pickCompanion(candidates, o.element, func(c companionCandidate) int32 {
		trial := build
		trial.companion = &o.collection.companions[slices.IndexFunc(o.collection.companions, func(x botCompanion) bool { return x.candidate.companionId == c.companionId })]

		return o.force(trial)
	})
	if !ok {
		return nil, false
	}

	i := slices.IndexFunc(o.collection.companions, func(c botCompanion) bool { return c.candidate.companionId == picked.companionId })
	companion := o.collection.companions[i]
	o.collection.companions = slices.Delete(o.collection.companions, i, i+1)

	return &companion, true
}

func (o *organizer) pickParts(build slotBuild) (*botParts, bool) {
	candidates := make([]partsCandidate, len(o.collection.parts))
	for i, parts := range o.collection.parts {
		candidates[i] = parts.candidate
	}

	picked, ok := pickParts(candidates, func(p partsCandidate) int32 {
		trial := build
		trial.parts = append(slices.Clone(build.parts), &o.collection.parts[slices.IndexFunc(o.collection.parts, func(x botParts) bool { return x.candidate.partsId == p.partsId })])

		return o.force(trial)
	})
	if !ok {
		return nil, false
	}

	parts := o.collection.parts[slices.IndexFunc(o.collection.parts, func(x botParts) bool { return x.candidate.partsId == picked.partsId })]
	o.collection.parts = slices.DeleteFunc(o.collection.parts, func(x botParts) bool { return x.candidate.groupId == parts.candidate.groupId })

	return &parts, true
}

func (o *organizer) pickThought(build slotBuild) (*botThought, bool) {
	candidates := make([]thoughtCandidate, len(o.collection.thoughts))
	for i, thought := range o.collection.thoughts {
		candidates[i] = thought.candidate
	}

	picked, ok := pickThought(candidates, func(t thoughtCandidate) int32 {
		trial := build
		trial.thought = &o.collection.thoughts[slices.IndexFunc(o.collection.thoughts, func(x botThought) bool { return x.candidate.thoughtId == t.thoughtId })]

		return o.force(trial)
	})
	if !ok {
		return nil, false
	}

	i := slices.IndexFunc(o.collection.thoughts, func(t botThought) bool { return t.candidate.thoughtId == picked.thoughtId })
	thought := o.collection.thoughts[i]
	o.collection.thoughts = slices.Delete(o.collection.thoughts, i, i+1)

	return &thought, true
}

func (o *organizer) weaponCandidates() []weaponCandidate {
	candidates := make([]weaponCandidate, len(o.collection.weapons))
	for i, weapon := range o.collection.weapons {
		candidates[i] = weapon.candidate
	}

	return candidates
}

func (o *organizer) weaponById(weaponId int32) *botWeapon {
	return &o.collection.weapons[slices.IndexFunc(o.collection.weapons, func(w botWeapon) bool { return w.candidate.weaponId == weaponId })]
}

func (o *organizer) takeWeapon(weaponId int32) *botWeapon {
	i := slices.IndexFunc(o.collection.weapons, func(w botWeapon) bool { return w.candidate.weaponId == weaponId })
	weapon := o.collection.weapons[i]
	o.collection.weapons = slices.Delete(o.collection.weapons, i, i+1)

	return &weapon
}
