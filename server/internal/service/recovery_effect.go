package service

import (
	"log"
	"math"

	"lunar-tear/server/internal/gameutil"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/runtime"
	"lunar-tear/server/internal/store"
)

func applyRecoveryEffect(cat *runtime.Catalogs, user *store.UserState, targetType, valueType, value, count int32, nowMillis int64) bool {
	switch targetType {
	case model.EffectTargetStaminaRecovery:
		maxMillis := cat.Shop.MaxStaminaMillis[user.Status.Level]
		millis := store.ResolveRecoveryEffectMillis(valueType, value, maxMillis)
		store.RecoverStamina(user, scaledMillis(millis, count), maxMillis, nowMillis)
	case model.EffectTargetBattlePointRecovery:
		rule := cat.GameConfig.BattlePointRule()
		millis := store.ResolveRecoveryEffectMillis(valueType, value, rule.MaxMillis)
		store.RecoverBattlePoint(user, scaledMillis(millis, count), rule, nowMillis)
	default:
		return false
	}

	return true
}

func useEffectItem(cat *runtime.Catalogs, user *store.UserState, consumableItemId, count int32, nowMillis int64) {
	user.ConsumableItems[consumableItemId] -= count
	if user.ConsumableItems[consumableItemId] <= 0 {
		delete(user.ConsumableItems, consumableItemId)
	}

	for _, effect := range cat.ConsumableItem.Effects[consumableItemId] {
		if !applyRecoveryEffect(cat, user, effect.EffectTargetType, effect.EffectValueType, effect.EffectValue, count, nowMillis) {
			log.Printf("[UseEffectItem] unhandled effect targetType=%d valueType=%d value=%d itemId=%d",
				effect.EffectTargetType, effect.EffectValueType, effect.EffectValue, consumableItemId)
		}
	}
}

// Half the int32 range leaves room for the recovered value to be added to the stored one.
func scaledMillis(millis, count int32) int32 {
	scaled, fits := gameutil.MulInt32(millis, count)
	if !fits {
		return math.MaxInt32 / 2
	}

	return scaled
}
