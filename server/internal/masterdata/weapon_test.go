package masterdata

import (
	"reflect"
	"testing"
)

func TestWeaponLimitBreakMaterials(t *testing.T) {
	catalog := &WeaponCatalog{
		Weapons: map[int32]EntityMWeapon{
			1: {WeaponId: 1, RarityType: 20},
			2: {WeaponId: 2, RarityType: 30},
			3: {WeaponId: 3, RarityType: 40, WeaponSpecificLimitBreakMaterialGroupId: 50},
		},
		SeedWeaponIdByWeaponId: map[int32]int32{1: 1, 2: 1},
		LimitBreakMaterialsByRarity: map[int32][]EntityMWeaponRarityLimitBreakMaterialGroup{
			20: {{MaterialId: 312001, Count: 1}},
			30: {{MaterialId: 312002, Count: 1}},
			40: {{MaterialId: 312003, Count: 1}},
		},
		LimitBreakMaterialsByGroup: map[int32][]EntityMWeaponSpecificLimitBreakMaterialGroup{
			50: {
				{LimitBreakCountLowerLimit: 2, MaterialId: 312201, Count: 10},
				{LimitBreakCountLowerLimit: 0, MaterialId: 312004, Count: 1},
				{LimitBreakCountLowerLimit: 3, MaterialId: 312202, Count: 10},
				{LimitBreakCountLowerLimit: 2, MaterialId: 312205, Count: 10},
			},
		},
	}
	tests := []struct {
		name            string
		weaponId        int32
		limitBreakCount int32
		want            map[int32]int32
	}{
		{"seed weapon", 1, 0, map[int32]int32{312001: 1}},
		{"evolved seed rarity", 2, 0, map[int32]int32{312001: 1}},
		{"specific group overrides rarity", 3, 0, map[int32]int32{312004: 1}},
		{"specific lower limit remains valid", 3, 1, map[int32]int32{312004: 1}},
		{"specific threshold alternatives", 3, 2, map[int32]int32{312201: 10, 312205: 10}},
		{"specific later threshold", 3, 3, map[int32]int32{312202: 10}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := catalog.LimitBreakMaterials(catalog.Weapons[tt.weaponId], tt.limitBreakCount)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("limit break materials = %v, want %v", got, tt.want)
			}
		})
	}
	if got := catalog.SeedWeaponId(2); got != 1 {
		t.Errorf("evolved weapon seed = %d, want 1", got)
	}
	if got := catalog.SeedWeaponId(3); got != 3 {
		t.Errorf("ungrouped weapon seed = %d, want 3", got)
	}
}
