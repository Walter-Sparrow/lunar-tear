package store

import "lunar-tear/server/internal/model"

const gaugeMilliPerUnit int32 = 1000

func settleGauge(value *int32, updateDatetime *int64, maxMillis int32, recoverySecond int64, nowMillis int64) {
	stored := int64(*value)
	maxMilli := int64(maxMillis)
	if stored >= maxMilli {
		return
	}

	elapsed := nowMillis - *updateDatetime
	if elapsed <= 0 {
		return
	}

	regen := elapsed / recoverySecond
	*value = int32(min(stored+regen, maxMilli))
	*updateDatetime = nowMillis
}

func consumeGauge(value *int32, updateDatetime *int64, costUnits int32, maxMillis int32, recoverySecond int64, nowMillis int64) {
	settleGauge(value, updateDatetime, maxMillis, recoverySecond, nowMillis)
	*value = max(*value-costUnits*gaugeMilliPerUnit, 0)
	*updateDatetime = nowMillis
}

func recoverGauge(value *int32, updateDatetime *int64, millis int32, maxMillis int32, recoverySecond int64, nowMillis int64) {
	settleGauge(value, updateDatetime, maxMillis, recoverySecond, nowMillis)
	*value += millis
	*updateDatetime = nowMillis
}

func ResolveRecoveryEffectMillis(effectValueType, effectValue, maxMillis int32) int32 {
	switch effectValueType {
	case model.EffectValueFixed:
		return effectValue * 1000
	case model.EffectValuePermil:
		return effectValue * maxMillis / 1000
	default:
		return 0
	}
}
