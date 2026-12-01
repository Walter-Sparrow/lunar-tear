package friend

import "testing"

var testLimits = Limits{MaxFriends: 100, MaxPendingRequests: 100, MaxSendCheers: 100, MaxReceiveCheers: 100}

func TestCheckSendRequest(t *testing.T) {
	ok := SendRequestFacts{TargetExists: true}
	tests := []struct {
		name   string
		mutate func(*SendRequestFacts)
		want   Reason
	}{
		{"allowed", func(f *SendRequestFacts) {}, Allowed},
		{"self", func(f *SendRequestFacts) { f.IsSelf = true }, SelfTarget},
		{"target missing", func(f *SendRequestFacts) { f.TargetExists = false }, TargetNotFound},
		{"already friends", func(f *SendRequestFacts) { f.AlreadyFriends = true }, AlreadyFriends},
		{"already requested", func(f *SendRequestFacts) { f.AlreadyRequested = true }, AlreadyRequested},
		{"sender 99 friends", func(f *SendRequestFacts) { f.SenderFriendCount = 99 }, Allowed},
		{"sender 100 friends", func(f *SendRequestFacts) { f.SenderFriendCount = 100 }, OwnFriendListFull},
		{"sender 101 friends", func(f *SendRequestFacts) { f.SenderFriendCount = 101 }, OwnFriendListFull},
		{"target 99 friends", func(f *SendRequestFacts) { f.TargetFriendCount = 99 }, Allowed},
		{"target 100 friends", func(f *SendRequestFacts) { f.TargetFriendCount = 100 }, TargetFriendListFull},
		{"target 101 friends", func(f *SendRequestFacts) { f.TargetFriendCount = 101 }, TargetFriendListFull},
		{"target 99 pending", func(f *SendRequestFacts) { f.TargetPendingRequests = 99 }, Allowed},
		{"target 100 pending", func(f *SendRequestFacts) { f.TargetPendingRequests = 100 }, TargetRequestsFull},
		{"target 101 pending", func(f *SendRequestFacts) { f.TargetPendingRequests = 101 }, TargetRequestsFull},
		{"self wins over missing", func(f *SendRequestFacts) { f.IsSelf = true; f.TargetExists = false }, SelfTarget},
		{"already friends wins over full lists", func(f *SendRequestFacts) {
			f.AlreadyFriends = true
			f.SenderFriendCount = 100
		}, AlreadyFriends},
		{"own list full wins over target list full", func(f *SendRequestFacts) {
			f.SenderFriendCount = 100
			f.TargetFriendCount = 100
		}, OwnFriendListFull},
		{"target list full wins over target requests full", func(f *SendRequestFacts) {
			f.TargetFriendCount = 100
			f.TargetPendingRequests = 100
		}, TargetFriendListFull},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := ok
			tt.mutate(&f)
			if got := CheckSendRequest(f, testLimits); got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCheckAcceptRequest(t *testing.T) {
	tests := []struct {
		name      string
		pending   bool
		acceptor  int
		requester int
		want      Reason
	}{
		{"allowed", true, 0, 0, Allowed},
		{"no request", false, 0, 0, RequestNotFound},
		{"acceptor 99", true, 99, 0, Allowed},
		{"acceptor 100", true, 100, 0, OwnFriendListFull},
		{"acceptor 101", true, 101, 0, OwnFriendListFull},
		{"requester 99", true, 0, 99, Allowed},
		{"requester 100", true, 0, 100, TargetFriendListFull},
		{"requester 101", true, 0, 101, TargetFriendListFull},
		{"no request wins over full", false, 100, 100, RequestNotFound},
		{"acceptor full wins over requester full", true, 100, 100, OwnFriendListFull},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CheckAcceptRequest(tt.pending, tt.acceptor, tt.requester, testLimits); got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCheckSendCheer(t *testing.T) {
	tests := []struct {
		name      string
		isFriend  bool
		cheered   bool
		sentToday int
		want      Reason
	}{
		{"allowed", true, false, 0, Allowed},
		{"not friend", false, false, 0, NotFriends},
		{"already cheered", true, true, 0, AlreadyCheeredToday},
		{"99 sent", true, false, 99, Allowed},
		{"100 sent", true, false, 100, SendLimitReached},
		{"101 sent", true, false, 101, SendLimitReached},
		{"not friend wins over cheered", false, true, 100, NotFriends},
		{"already cheered wins over limit", true, true, 100, AlreadyCheeredToday},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CheckSendCheer(tt.isFriend, tt.cheered, tt.sentToday, testLimits); got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCheckCollectCheer(t *testing.T) {
	tests := []struct {
		name      string
		available bool
		collected int
		want      Reason
	}{
		{"allowed", true, 0, Allowed},
		{"nothing to collect", false, 0, NothingToCollect},
		{"99 collected", true, 99, Allowed},
		{"100 collected", true, 100, ReceiveLimitReached},
		{"101 collected", true, 101, ReceiveLimitReached},
		{"nothing wins over limit", false, 100, NothingToCollect},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CheckCollectCheer(tt.available, tt.collected, testLimits); got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestRemainingQuota(t *testing.T) {
	tests := []struct {
		limit, used, want int
	}{
		{100, 0, 100},
		{100, 99, 1},
		{100, 100, 0},
		{100, 101, 0},
	}
	for _, tt := range tests {
		if got := RemainingQuota(tt.limit, tt.used); got != tt.want {
			t.Fatalf("RemainingQuota(%d, %d) = %d, want %d", tt.limit, tt.used, got, tt.want)
		}
	}
}

func TestExpiryCutoffMillis(t *testing.T) {
	const now int64 = 10_000_000_000
	const thirtyDaysMillis int64 = 2_592_000_000
	if got := now - ExpiryCutoffMillis(now); got != thirtyDaysMillis {
		t.Fatalf("cutoff is %d ms before now, want %d", got, thirtyDaysMillis)
	}
}
