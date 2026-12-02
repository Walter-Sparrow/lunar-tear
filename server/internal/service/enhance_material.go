package service

import (
	"cmp"
	"log"
	"slices"

	"lunar-tear/server/internal/gameutil"
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/store"
)

type enhanceMaterialSpend struct {
	exp     int32
	count   int32
	surplus map[int32]int32
}

func spendEnhanceMaterials(user *store.UserState, requested map[int32]int32, materials map[int32]masterdata.EntityMMaterial, targetWeaponType, sameWeaponExpPermil, expMultiplier, missingExp int32) enhanceMaterialSpend {
	spend := enhanceMaterialSpend{surplus: map[int32]int32{}}

	ids := make([]int32, 0, len(requested))
	for materialId, count := range requested {
		if _, ok := materials[materialId]; !ok {
			log.Printf("[EnhanceMaterial] material id=%d not found, skipping", materialId)
			continue
		}
		if cur := user.Materials[materialId]; cur < count {
			log.Printf("[EnhanceMaterial] insufficient material id=%d have=%d need=%d", materialId, cur, count)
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
		user.Materials[materialId] -= used
		spend.exp += unitExp * used
		spend.count += used
		missingExp -= unitExp * used

		if count > used {
			spend.surplus[materialId] = count - used
		}
	}

	return spend
}
