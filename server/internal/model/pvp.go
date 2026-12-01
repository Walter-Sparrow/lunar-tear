package model

type PvpBattleState int32

const (
	PvpBattleStateInProgress PvpBattleState = 0
	PvpBattleStateFinished   PvpBattleState = 1
	PvpBattleStateVoid       PvpBattleState = 2
)
