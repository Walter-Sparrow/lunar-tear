package store

import "log"

type BattlePointRule struct {
	MaxMillis      int32
	LimitMillis    int32
	RecoverySecond int32
}

func SettleBattlePoint(user *UserState, rule BattlePointRule, nowMillis int64) {
	settleGauge(&user.PvpStatus.StaminaMilliValue, &user.PvpStatus.StaminaUpdateDatetime, rule.MaxMillis, int64(rule.RecoverySecond), nowMillis)
}

func HasBattlePoint(user *UserState, costUnits int32) bool {
	return user.PvpStatus.StaminaMilliValue >= costUnits*gaugeMilliPerUnit
}

func ConsumeBattlePoint(user *UserState, costUnits int32, rule BattlePointRule, nowMillis int64) {
	consumeGauge(&user.PvpStatus.StaminaMilliValue, &user.PvpStatus.StaminaUpdateDatetime, costUnits, rule.MaxMillis, int64(rule.RecoverySecond), nowMillis)
	log.Printf("[ConsumeBattlePoint] cost=%d -> remaining=%d", costUnits, user.PvpStatus.StaminaMilliValue)
}

func RecoverBattlePoint(user *UserState, millis int32, rule BattlePointRule, nowMillis int64) {
	recoverGauge(&user.PvpStatus.StaminaMilliValue, &user.PvpStatus.StaminaUpdateDatetime, millis, rule.MaxMillis, int64(rule.RecoverySecond), nowMillis)
	user.PvpStatus.StaminaMilliValue = min(user.PvpStatus.StaminaMilliValue, rule.LimitMillis)
	log.Printf("[RecoverBattlePoint] +%d -> total=%d", millis, user.PvpStatus.StaminaMilliValue)
}
