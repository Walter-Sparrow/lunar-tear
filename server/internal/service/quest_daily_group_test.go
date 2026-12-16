package service

import (
	"testing"
	"time"

	"lunar-tear/server/internal/store"
)

func TestDailyGroupRewardClaimable(t *testing.T) {
	now := time.Date(2026, 12, 16, 15, 0, 0, 0, time.UTC).UnixMilli()
	dayStart := time.Date(2026, 12, 16, 8, 0, 0, 0, time.UTC).UnixMilli()
	cleared := store.UserQuestState{DailyClearCount: 1, LastClearDatetime: dayStart + 1000}
	clearedYesterday := store.UserQuestState{DailyClearCount: 1, LastClearDatetime: dayStart - 1000}

	cases := []struct {
		name     string
		user     store.UserState
		questIds []int32
		want     bool
	}{
		{"all cleared today", store.UserState{Quests: map[int32]store.UserQuestState{1: cleared, 2: cleared}}, []int32{1, 2}, true},
		{"one cleared yesterday", store.UserState{Quests: map[int32]store.UserQuestState{1: cleared, 2: clearedYesterday}}, []int32{1, 2}, false},
		{"one never played", store.UserState{Quests: map[int32]store.UserQuestState{1: cleared}}, []int32{1, 2}, false},
		{"no quests listed", store.UserState{}, nil, false},
		{
			"already claimed today",
			store.UserState{
				Quests:           map[int32]store.UserQuestState{1: cleared},
				DailyGroupReward: store.DailyGroupRewardState{LastRewardReceiveEventQuestDailyGroupId: 5, LastRewardReceiveDatetime: dayStart + 500},
			},
			[]int32{1}, false,
		},
		{
			"claimed yesterday",
			store.UserState{
				Quests:           map[int32]store.UserQuestState{1: cleared},
				DailyGroupReward: store.DailyGroupRewardState{LastRewardReceiveEventQuestDailyGroupId: 5, LastRewardReceiveDatetime: dayStart - 500},
			},
			[]int32{1}, true,
		},
	}
	for _, c := range cases {
		if got := dailyGroupRewardClaimable(&c.user, c.questIds, now); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
