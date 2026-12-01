package store

import "lunar-tear/server/internal/friend"

type FriendEntry struct {
	UserId          int64
	CheerReceived   bool
	CheerSent       bool
	StaminaReceived bool
}

type FriendList struct {
	Friends            []FriendEntry
	SentCheerCount     int
	ReceivedCheerCount int
}

type FriendRepository interface {
	FriendList(userId int64, dayVersion int64) (FriendList, error)
	IncomingRequestUserIds(userId int64, nowMillis int64) ([]int64, error)
	PendingRequestCount(userId int64, nowMillis int64) (int, error)
	RecommendedUserIds(userId int64, nowMillis int64, limit int) ([]int64, error)
	AreFriends(userId, otherUserId int64) (bool, error)

	SendRequest(fromUserId, toUserId int64, nowMillis int64, limits friend.Limits) (friend.Reason, error)
	AcceptRequest(userId, requesterUserId int64, nowMillis int64, limits friend.Limits) (friend.Reason, error)
	DeclineRequests(userId int64, requesterUserIds []int64) error
	DeleteFriend(userId, friendUserId int64) error

	SendCheer(userId, friendUserId int64, dayVersion, nowMillis int64, limits friend.Limits) (friend.Reason, error)
	SendCheers(userId int64, dayVersion, nowMillis int64, limits friend.Limits) ([]int64, error)
	CollectCheer(userId, friendUserId int64, dayVersion, nowMillis int64, limits friend.Limits) (friend.Reason, error)
	CollectCheers(userId int64, dayVersion, nowMillis int64, limits friend.Limits) ([]int64, error)
}
