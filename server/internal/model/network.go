package model

type ScreenTransitionType int32

const (
	ScreenTransitionTypeSuccess         ScreenTransitionType = 0
	ScreenTransitionTypeStay            ScreenTransitionType = 1
	ScreenTransitionTypeFunctionTop     ScreenTransitionType = 2
	ScreenTransitionTypeTitle           ScreenTransitionType = 3
	ScreenTransitionTypeStayAndUserAuth ScreenTransitionType = 4
	ScreenTransitionTypeNone            ScreenTransitionType = 5
	ScreenTransitionTypeFatalRetry      ScreenTransitionType = 8
	ScreenTransitionTypeFatalNoRetry    ScreenTransitionType = 9
)

type NetworkMessageCode int32

const (
	NetworkMessageCodeFriendRequestAlreadySent NetworkMessageCode = 204001
	NetworkMessageCodeFriendLimitReached       NetworkMessageCode = 204002
	NetworkMessageCodeAlreadyFriends           NetworkMessageCode = 204003
	NetworkMessageCodeFriendNotFound           NetworkMessageCode = 204004
	NetworkMessageCodeCheerAlreadySent         NetworkMessageCode = 204005
	NetworkMessageCodeFriendRequestNotFound    NetworkMessageCode = 204006
	NetworkMessageCodeCheerAlreadyReceived     NetworkMessageCode = 204007
	NetworkMessageCodeFriendRequestBoxFull     NetworkMessageCode = 204008

	NetworkMessageCodeTimeLimitExceeded     NetworkMessageCode = 105000
	NetworkMessageCodeNotEnoughStamina      NetworkMessageCode = 200018
	NetworkMessageCodeNotEnoughBattlePoint  NetworkMessageCode = 200021
	NetworkMessageCodeCharacterNotInLoadout NetworkMessageCode = 205001
	NetworkMessageCodeNotEnoughGem          NetworkMessageCode = 290030
	NetworkMessageCodeProcessFailed         NetworkMessageCode = 900000
)
