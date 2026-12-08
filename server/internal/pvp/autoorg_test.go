package pvp

import (
	"testing"

	"lunar-tear/server/internal/model"
)

const (
	elementFire  int32 = int32(model.AttributeTypeFire)
	elementWater int32 = int32(model.AttributeTypeWater)
	typeSword    int32 = 1
	typeSpear    int32 = 2
)

var (
	fireRecovery  = model.CostumeAutoOrganizationConditionTypeRecoveryCoefficientFire
	waterRecovery = model.CostumeAutoOrganizationConditionTypeRecoveryCoefficientWater
	windRecovery  = model.CostumeAutoOrganizationConditionTypeRecoveryCoefficientWind
)

type recoveryRows = map[model.CostumeAutoOrganizationConditionType]int32

func TestPickAttackerCostume(t *testing.T) {
	forces := map[int32]int32{1: 100, 2: 500, 3: 300, 4: 900, 5: 300}
	force := func(c costumeCandidate) int32 { return forces[c.costumeId] }

	tests := []struct {
		name       string
		candidates []costumeCandidate
		want       int32
	}{
		{"the element without the ignore row beats a stronger one with it", []costumeCandidate{{costumeId: 1, attribute: elementFire}, {costumeId: 2, attribute: elementFire, ignoreTarget: true}, {costumeId: 4, attribute: elementWater}}, 1},
		{"ignore-target costumes of the element come before other elements", []costumeCandidate{{costumeId: 2, attribute: elementFire, ignoreTarget: true}, {costumeId: 4, attribute: elementWater}}, 2},
		{"any costume when none has the element", []costumeCandidate{{costumeId: 1, attribute: elementWater}, {costumeId: 4, attribute: elementWater, ignoreTarget: true}}, 4},
		{"equal force goes to the larger id", []costumeCandidate{{costumeId: 3, attribute: elementFire}, {costumeId: 5, attribute: elementFire}}, 5},
	}
	for _, tt := range tests {
		if got, ok := pickAttackerCostume(tt.candidates, elementFire, force); !ok || got.costumeId != tt.want {
			t.Errorf("%s: picked %d, %v, want %d", tt.name, got.costumeId, ok, tt.want)
		}
	}
}

func TestPickRecoveryCostume(t *testing.T) {
	forces := map[int32]int32{1: 100, 2: 500, 3: 300, 4: 900, 5: 300}
	force := func(c costumeCandidate) int32 { return forces[c.costumeId] }

	tests := []struct {
		name       string
		candidates []costumeCandidate
		want       int32
	}{
		{"the row of the element ranks by its value before force", []costumeCandidate{{costumeId: 1, recovery: recoveryRows{fireRecovery: 8}}, {costumeId: 2, recovery: recoveryRows{fireRecovery: 5}}, {costumeId: 4, recovery: recoveryRows{waterRecovery: 99}}}, 1},
		{"equal value falls back to force, then to the larger id", []costumeCandidate{{costumeId: 2, recovery: recoveryRows{fireRecovery: 5}}, {costumeId: 3, recovery: recoveryRows{fireRecovery: 5}}, {costumeId: 5, recovery: recoveryRows{fireRecovery: 5}}}, 2},
		{"without a row of the element the highest value of any row decides", []costumeCandidate{{costumeId: 1, recovery: recoveryRows{waterRecovery: 7}}, {costumeId: 2, recovery: recoveryRows{waterRecovery: 3, windRecovery: 9}}, {costumeId: 4}}, 2},
		{"without any recovery row the strongest costume is taken", []costumeCandidate{{costumeId: 1}, {costumeId: 4}, {costumeId: 3}}, 4},
	}
	for _, tt := range tests {
		if got, ok := pickRecoveryCostume(tt.candidates, elementFire, force); !ok || got.costumeId != tt.want {
			t.Errorf("%s: picked %d, %v, want %d", tt.name, got.costumeId, ok, tt.want)
		}
	}
}

func TestPickWeapons(t *testing.T) {
	forces := map[int32]int32{1: 100, 2: 500, 3: 300, 4: 900, 5: 500}
	force := func(w weaponCandidate) int32 { return forces[w.weaponId] }

	mains := []struct {
		name       string
		candidates []weaponCandidate
		want       int32
	}{
		{"type and element beat a stronger weapon of the type", []weaponCandidate{{weaponId: 1, weaponType: typeSword, attribute: elementFire}, {weaponId: 4, weaponType: typeSword, attribute: elementWater}}, 1},
		{"the type with any element before other types", []weaponCandidate{{weaponId: 2, weaponType: typeSword, attribute: elementWater}, {weaponId: 4, weaponType: typeSpear, attribute: elementFire}}, 2},
		{"any weapon when none has the type", []weaponCandidate{{weaponId: 3, weaponType: typeSpear}, {weaponId: 4, weaponType: typeSpear}}, 4},
		{"equal force goes to the larger id", []weaponCandidate{{weaponId: 2, weaponType: typeSword, attribute: elementFire}, {weaponId: 5, weaponType: typeSword, attribute: elementFire}}, 5},
	}
	for _, tt := range mains {
		if got, ok := pickMainWeapon(tt.candidates, typeSword, elementFire, nil, force); !ok || got.weaponId != tt.want {
			t.Errorf("main, %s: picked %d, %v, want %d", tt.name, got.weaponId, ok, tt.want)
		}
	}

	groups := []weaponCandidate{{weaponId: 1, weaponType: typeSword, evolutionGroup: 7}, {weaponId: 3, weaponType: typeSword, evolutionGroup: 8}, {weaponId: 2, weaponType: typeSword, evolutionGroup: 9}}
	if got, _ := pickMainWeapon(groups, typeSword, elementFire, []int32{9}, force); got.weaponId != 3 {
		t.Errorf("main with an excluded group: picked %d, want 3", got.weaponId)
	}

	if got, _ := pickSubWeapon([]weaponCandidate{{weaponId: 1, weaponType: typeSword, attribute: elementWater}, {weaponId: 4, weaponType: typeSpear, attribute: elementFire}}, typeSword, nil, force); got.weaponId != 1 {
		t.Errorf("sub: picked %d, want 1: the type regardless of element", got.weaponId)
	}
	if got, _ := pickSubWeapon(groups, typeSword, []int32{7, 9}, force); got.weaponId != 3 {
		t.Errorf("sub with main and first sub groups excluded: picked %d, want 3", got.weaponId)
	}
	if got, _ := pickSubWeapon([]weaponCandidate{{weaponId: 2, weaponType: typeSword, evolutionGroup: 7}, {weaponId: 3, weaponType: typeSpear, evolutionGroup: 8}}, typeSword, []int32{7}, force); got.weaponId != 3 {
		t.Errorf("sub falling back to another type: picked %d, want 3", got.weaponId)
	}
}

func TestPickCompanionPartsAndThought(t *testing.T) {
	companions := []companionCandidate{{companionId: 1, attribute: elementWater}, {companionId: 2, attribute: elementFire}, {companionId: 3, attribute: elementFire}}
	companionForce := func(c companionCandidate) int32 { return map[int32]int32{1: 900, 2: 200, 3: 200}[c.companionId] }

	if got, _ := pickCompanion(companions, elementFire, companionForce); got.companionId != 3 {
		t.Errorf("companion of the element: picked %d, want 3", got.companionId)
	}
	if got, _ := pickCompanion(companions[:1], elementFire, companionForce); got.companionId != 1 {
		t.Errorf("companion without the element: picked %d, want 1", got.companionId)
	}

	parts := []partsCandidate{{partsId: 10}, {partsId: 20}, {partsId: 30}}
	if got, _ := pickParts(parts, func(p partsCandidate) int32 { return map[int32]int32{10: 50, 20: 70, 30: 70}[p.partsId] }); got.partsId != 30 {
		t.Errorf("parts: picked %d, want 30", got.partsId)
	}

	thoughts := []thoughtCandidate{{thoughtId: 1}, {thoughtId: 2}, {thoughtId: 3}}
	if got, _ := pickThought(thoughts, func(th thoughtCandidate) int32 { return map[int32]int32{1: 100, 2: 400, 3: 400}[th.thoughtId] }); got.thoughtId != 3 {
		t.Errorf("thought: picked %d, want 3", got.thoughtId)
	}
	if _, ok := pickThought(nil, nil); ok {
		t.Error("picked a thought from an empty list")
	}
}
