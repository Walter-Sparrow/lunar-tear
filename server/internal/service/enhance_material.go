package service

import (
	"cmp"
	"slices"

	"lunar-tear/server/internal/gameutil"
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

type upgradeCost struct {
	materials map[int32]int32
	gold      int32
}

func newUpgradeCost() *upgradeCost {
	return &upgradeCost{materials: map[int32]int32{}}
}

func (c *upgradeCost) addMaterial(materialId, count int32) {
	c.materials[materialId] += count
}

func (c *upgradeCost) affordable(user *store.UserState, goldId int32) bool {
	if !store.HasPossession(user, model.PossessionTypeConsumableItem, goldId, c.gold) {
		return false
	}

	for materialId, count := range c.materials {
		if !store.HasPossession(user, model.PossessionTypeMaterial, materialId, count) {
			return false
		}
	}

	return true
}

func (c *upgradeCost) pay(user *store.UserState, goldId int32) {
	for materialId, count := range c.materials {
		user.Materials[materialId] -= count
		if user.Materials[materialId] <= 0 {
			delete(user.Materials, materialId)
		}
	}
	user.ConsumableItems[goldId] -= c.gold
}

type enhanceMaterialSpend struct {
	exp     int32
	count   int32
	used    map[int32]int32
	surplus map[int32]int32
}

func planEnhanceMaterials(user *store.UserState, requested map[int32]int32, materials map[int32]masterdata.EntityMMaterial, targetWeaponType, sameWeaponExpPermil, expMultiplier, missingExp int32) (enhanceMaterialSpend, bool) {
	spend := enhanceMaterialSpend{used: map[int32]int32{}, surplus: map[int32]int32{}}

	ids := make([]int32, 0, len(requested))
	for materialId, count := range requested {
		if count < 0 {
			return spend, false
		}
		if _, ok := materials[materialId]; !ok {
			return spend, false
		}
		if !store.HasPossession(user, model.PossessionTypeMaterial, materialId, count) {
			return spend, false
		}
		if count == 0 {
			continue
		}

		ids = append(ids, materialId)
	}

	// The order of the client's material list, which is the order it sends them in.
	slices.SortFunc(ids, func(a, b int32) int {
		ma, mb := materials[a], materials[b]

		return cmp.Or(
			cmp.Compare(ma.RarityType, mb.RarityType),
			cmp.Compare(ma.WeaponType, mb.WeaponType),
			cmp.Compare(ma.AttributeType, mb.AttributeType),
			cmp.Compare(ma.MaterialId, mb.MaterialId),
		)
	})

	for _, materialId := range ids {
		mat := materials[materialId]
		count := requested[materialId]

		unitExp := mat.EffectValue
		if mat.WeaponType != 0 && mat.WeaponType == targetWeaponType {
			unitExp = unitExp * sameWeaponExpPermil / 1000
		}
		unitExp *= expMultiplier

		used := gameutil.UnitsUntilExp(missingExp, unitExp, count)
		spend.used[materialId] = used
		spend.exp += unitExp * used
		spend.count += used
		missingExp -= unitExp * used

		if count > used {
			spend.surplus[materialId] = count - used
		}
	}

	return spend, true
}

func (s enhanceMaterialSpend) apply(user *store.UserState) {
	for materialId, used := range s.used {
		user.Materials[materialId] -= used
	}
}
