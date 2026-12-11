package store

import "log"

const StaminaRecoveryDivisor int64 = 180

func SettleStamina(user *UserState, maxStaminaMillis int32, nowMillis int64) {
	settleGauge(&user.Status.StaminaMilliValue, &user.Status.StaminaUpdateDatetime, maxStaminaMillis, StaminaRecoveryDivisor, nowMillis)
}

func ConsumeStamina(user *UserState, costUnits int32, maxStaminaMillis int32, nowMillis int64) {
	consumeGauge(&user.Status.StaminaMilliValue, &user.Status.StaminaUpdateDatetime, costUnits, maxStaminaMillis, StaminaRecoveryDivisor, nowMillis)
	log.Printf("[ConsumeStamina] cost=%d -> remaining=%d", costUnits, user.Status.StaminaMilliValue)
}

func RecoverStamina(user *UserState, millis int32, maxStaminaMillis int32, nowMillis int64) {
	recoverGauge(&user.Status.StaminaMilliValue, &user.Status.StaminaUpdateDatetime, millis, maxStaminaMillis, StaminaRecoveryDivisor, nowMillis)
	log.Printf("[RecoverStamina] +%d -> total=%d", millis, user.Status.StaminaMilliValue)
}

func ReplenishStamina(user *UserState, maxStaminaMillis int32, nowMillis int64) {
	user.Status.StaminaMilliValue = maxStaminaMillis
	user.Status.StaminaUpdateDatetime = nowMillis
	log.Printf("[ReplenishStamina] set to %d", maxStaminaMillis)
}

func HasStamina(user *UserState, costUnits int32, maxStaminaMillis int32, nowMillis int64) bool {
	value, updated := user.Status.StaminaMilliValue, user.Status.StaminaUpdateDatetime
	settleGauge(&value, &updated, maxStaminaMillis, StaminaRecoveryDivisor, nowMillis)

	return int64(value) >= int64(costUnits)*int64(gaugeMilliPerUnit)
}
