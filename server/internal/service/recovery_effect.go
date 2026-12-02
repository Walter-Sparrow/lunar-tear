package service

import (
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/runtime"
	"lunar-tear/server/internal/store"
)

func applyRecoveryEffect(cat *runtime.Catalogs, user *store.UserState, targetType, valueType, value, count int32, nowMillis int64) bool {
	switch targetType {
	case model.EffectTargetStaminaRecovery:
		maxMillis := cat.Shop.MaxStaminaMillis[user.Status.Level]
		millis := store.ResolveRecoveryEffectMillis(valueType, value, maxMillis)
		store.RecoverStamina(user, millis*count, maxMillis, nowMillis)
	case model.EffectTargetBattlePointRecovery:
		rule := cat.GameConfig.BattlePointRule()
		millis := store.ResolveRecoveryEffectMillis(valueType, value, rule.MaxMillis)
		store.RecoverBattlePoint(user, millis*count, rule, nowMillis)
	default:
		return false
	}

	return true
}
