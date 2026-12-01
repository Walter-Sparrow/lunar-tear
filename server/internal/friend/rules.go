package friend

const (
	RequestLifetimeMillis int64 = 30 * 24 * 60 * 60 * 1000
	StaminaMilliPerCheer  int32 = 1000
)

type Reason int32

const (
	Allowed Reason = iota
	SelfTarget
	TargetNotFound
	AlreadyFriends
	OwnFriendListFull
	TargetFriendListFull
	AlreadyRequested
	TargetRequestsFull
	RequestNotFound
	NotFriends
	AlreadyCheeredToday
	SendLimitReached
	NothingToCollect
	ReceiveLimitReached
)

type Limits struct {
	MaxFriends         int
	MaxPendingRequests int
	MaxSendCheers      int
	MaxReceiveCheers   int
}

type SendRequestFacts struct {
	IsSelf                bool
	TargetExists          bool
	AlreadyFriends        bool
	AlreadyRequested      bool
	SenderFriendCount     int
	TargetFriendCount     int
	TargetPendingRequests int
}

func ExpiryCutoffMillis(nowMillis int64) int64 {
	return nowMillis - RequestLifetimeMillis
}

func CheckSendRequest(f SendRequestFacts, l Limits) Reason {
	switch {
	case f.IsSelf:
		return SelfTarget
	case !f.TargetExists:
		return TargetNotFound
	case f.AlreadyFriends:
		return AlreadyFriends
	case f.AlreadyRequested:
		return AlreadyRequested
	case f.SenderFriendCount >= l.MaxFriends:
		return OwnFriendListFull
	case f.TargetFriendCount >= l.MaxFriends:
		return TargetFriendListFull
	case f.TargetPendingRequests >= l.MaxPendingRequests:
		return TargetRequestsFull
	}
	return Allowed
}

func CheckAcceptRequest(requestPending bool, acceptorFriendCount, requesterFriendCount int, l Limits) Reason {
	switch {
	case !requestPending:
		return RequestNotFound
	case acceptorFriendCount >= l.MaxFriends:
		return OwnFriendListFull
	case requesterFriendCount >= l.MaxFriends:
		return TargetFriendListFull
	}
	return Allowed
}

func CheckSendCheer(isFriend, alreadyCheeredToday bool, sentToday int, l Limits) Reason {
	switch {
	case !isFriend:
		return NotFriends
	case alreadyCheeredToday:
		return AlreadyCheeredToday
	case sentToday >= l.MaxSendCheers:
		return SendLimitReached
	}
	return Allowed
}

func CheckCollectCheer(cheerAvailable bool, collectedToday int, l Limits) Reason {
	switch {
	case !cheerAvailable:
		return NothingToCollect
	case collectedToday >= l.MaxReceiveCheers:
		return ReceiveLimitReached
	}
	return Allowed
}

func RemainingQuota(limit, used int) int {
	return max(limit-used, 0)
}
