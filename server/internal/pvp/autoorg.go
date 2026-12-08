package pvp

import (
	"slices"

	"lunar-tear/server/internal/model"
)

type costumeCandidate struct {
	costumeId    int32
	characterId  int32
	attribute    int32
	ignoreTarget bool
	recovery     map[model.CostumeAutoOrganizationConditionType]int32
}

type weaponCandidate struct {
	weaponId       int32
	weaponType     int32
	attribute      int32
	evolutionGroup int32
}

type companionCandidate struct {
	companionId int32
	attribute   int32
}

type partsCandidate struct {
	partsId int32
	groupId int32
}

type thoughtCandidate struct {
	thoughtId int32
}

var recoveryTypeByElement = map[model.AttributeType]model.CostumeAutoOrganizationConditionType{
	model.AttributeTypeFire:  model.CostumeAutoOrganizationConditionTypeRecoveryCoefficientFire,
	model.AttributeTypeWater: model.CostumeAutoOrganizationConditionTypeRecoveryCoefficientWater,
	model.AttributeTypeWind:  model.CostumeAutoOrganizationConditionTypeRecoveryCoefficientWind,
	model.AttributeTypeLight: model.CostumeAutoOrganizationConditionTypeRecoveryCoefficientLight,
	model.AttributeTypeDark:  model.CostumeAutoOrganizationConditionTypeRecoveryCoefficientDark,
}

func pickAttackerCostume(candidates []costumeCandidate, element int32, force func(costumeCandidate) int32) (costumeCandidate, bool) {
	tier := firstTier(candidates,
		func(c costumeCandidate) bool { return c.attribute == element && !c.ignoreTarget },
		func(c costumeCandidate) bool { return c.attribute == element },
		func(costumeCandidate) bool { return true },
	)

	return bestBy(tier, func(c costumeCandidate) [3]int32 { return [3]int32{force(c), c.costumeId} })
}

func pickRecoveryCostume(candidates []costumeCandidate, element int32, force func(costumeCandidate) int32) (costumeCandidate, bool) {
	elementType := recoveryTypeByElement[model.AttributeType(element)]
	hasElement := func(c costumeCandidate) bool { _, ok := c.recovery[elementType]; return ok }
	hasAny := func(c costumeCandidate) bool { return len(c.recovery) > 0 }

	switch {
	case slices.ContainsFunc(candidates, hasElement):
		return bestBy(slices.DeleteFunc(slices.Clone(candidates), func(c costumeCandidate) bool { return !hasElement(c) }),
			func(c costumeCandidate) [3]int32 { return [3]int32{c.recovery[elementType], force(c), c.costumeId} })
	case slices.ContainsFunc(candidates, hasAny):
		return bestBy(slices.DeleteFunc(slices.Clone(candidates), func(c costumeCandidate) bool { return !hasAny(c) }),
			func(c costumeCandidate) [3]int32 { return [3]int32{highestRecovery(c), force(c), c.costumeId} })
	default:
		return bestBy(candidates, func(c costumeCandidate) [3]int32 { return [3]int32{force(c), c.costumeId} })
	}
}

func highestRecovery(c costumeCandidate) int32 {
	var highest int32
	for _, value := range c.recovery {
		highest = max(highest, value)
	}

	return highest
}

func pickMainWeapon(candidates []weaponCandidate, costumeWeaponType, element int32, excludedGroups []int32, force func(weaponCandidate) int32) (weaponCandidate, bool) {
	allowed := slices.DeleteFunc(slices.Clone(candidates), func(w weaponCandidate) bool { return slices.Contains(excludedGroups, w.evolutionGroup) })
	tier := firstTier(allowed,
		func(w weaponCandidate) bool { return w.weaponType == costumeWeaponType && w.attribute == element },
		func(w weaponCandidate) bool { return w.weaponType == costumeWeaponType },
		func(weaponCandidate) bool { return true },
	)

	return bestBy(tier, func(w weaponCandidate) [3]int32 { return [3]int32{force(w), w.weaponId} })
}

func pickSubWeapon(candidates []weaponCandidate, costumeWeaponType int32, excludedGroups []int32, force func(weaponCandidate) int32) (weaponCandidate, bool) {
	allowed := slices.DeleteFunc(slices.Clone(candidates), func(w weaponCandidate) bool { return slices.Contains(excludedGroups, w.evolutionGroup) })
	tier := firstTier(allowed,
		func(w weaponCandidate) bool { return w.weaponType == costumeWeaponType },
		func(weaponCandidate) bool { return true },
	)

	return bestBy(tier, func(w weaponCandidate) [3]int32 { return [3]int32{force(w), w.weaponId} })
}

func pickCompanion(candidates []companionCandidate, element int32, force func(companionCandidate) int32) (companionCandidate, bool) {
	tier := firstTier(candidates,
		func(c companionCandidate) bool { return c.attribute == element },
		func(companionCandidate) bool { return true },
	)

	return bestBy(tier, func(c companionCandidate) [3]int32 { return [3]int32{force(c), c.companionId} })
}

func pickParts(candidates []partsCandidate, force func(partsCandidate) int32) (partsCandidate, bool) {
	return bestBy(candidates, func(p partsCandidate) [3]int32 { return [3]int32{force(p), p.partsId} })
}

func pickThought(candidates []thoughtCandidate, force func(thoughtCandidate) int32) (thoughtCandidate, bool) {
	return bestBy(candidates, func(t thoughtCandidate) [3]int32 { return [3]int32{force(t), t.thoughtId} })
}

func firstTier[T any](candidates []T, tiers ...func(T) bool) []T {
	for _, keep := range tiers {
		if tier := slices.DeleteFunc(slices.Clone(candidates), func(c T) bool { return !keep(c) }); len(tier) > 0 {
			return tier
		}
	}

	return nil
}

func bestBy[T any](candidates []T, key func(T) [3]int32) (T, bool) {
	var best T
	if len(candidates) == 0 {
		return best, false
	}

	bestKey := key(candidates[0])
	best = candidates[0]
	for _, c := range candidates[1:] {
		if k := key(c); slices.Compare(k[:], bestKey[:]) > 0 {
			best, bestKey = c, k
		}
	}

	return best, true
}
