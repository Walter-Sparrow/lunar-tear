package deckpower

import (
	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
)

type Result struct {
	Characters []int32
	Total      int32
}

type actor struct {
	character *pb.PvpDeckCharacter
	costume   masterdata.EntityMCostume
	weapons   []weaponSlot

	own      []masterdata.AbilityStatusEffect
	other    []masterdata.AbilityStatusEffect
	pooled   []masterdata.AbilityStatusEffect
	passives []int32
	power    stats
}

type weaponSlot struct {
	info   *pb.WeaponInfo
	master masterdata.EntityMWeapon
	isMain bool
}

func Calculate(deck []*pb.PvpDeckCharacter, cat *masterdata.DeckPowerCatalog) Result {
	actors := make([]*actor, len(deck))
	for i, character := range deck {
		actors[i] = newActor(character, cat)
	}

	for i, source := range actors {
		for j, target := range actors {
			if source != nil && target != nil && i != j {
				target.other = append(target.other, source.partyStatuses()...)
			}
		}
	}

	for _, a := range actors {
		if a != nil {
			a.power = a.basePower(cat)
		}
	}

	result := Result{Characters: make([]int32, len(deck))}
	for i, a := range actors {
		if a == nil {
			continue
		}
		result.Characters[i] = a.power.hp + a.power.attack + a.power.vitality + a.skillsPower(actors, cat)
		result.Total += result.Characters[i]
	}

	return result
}

func CostumePower(character *pb.PvpDeckCharacter, cat *masterdata.DeckPowerCatalog) int32 {
	costume, known := cat.Costume.Costumes[character.GetCostume().GetCostumeId()]
	if !known {
		return 0
	}

	a := &actor{character: character, costume: costume}
	a.collectAbilities(cat)
	a.power = a.basePower(cat)

	return a.power.hp + a.power.attack + a.power.vitality + a.skillsPower([]*actor{a}, cat)
}

func newActor(character *pb.PvpDeckCharacter, cat *masterdata.DeckPowerCatalog) *actor {
	costume, knownCostume := cat.Costume.Costumes[character.GetCostume().GetCostumeId()]
	main := character.GetMainWeapon()
	mainMaster, knownMain := cat.Weapon.Weapons[main.GetWeaponId()]
	if !knownCostume || !knownMain {
		return nil
	}

	a := &actor{character: character, costume: costume}
	a.weapons = append(a.weapons, weaponSlot{main, mainMaster, true})
	for _, sub := range character.GetSubWeapon() {
		if master, known := cat.Weapon.Weapons[sub.GetWeaponId()]; known {
			a.weapons = append(a.weapons, weaponSlot{sub, master, false})
		}
	}

	a.collectAbilities(cat)

	return a
}

func (a *actor) partyStatuses() []masterdata.AbilityStatusEffect {
	var party []masterdata.AbilityStatusEffect
	for _, status := range a.own {
		if status.Scope == model.AbilityBehaviourStatusApplyScopeTypeParty {
			party = append(party, status)
		}
	}

	return party
}
