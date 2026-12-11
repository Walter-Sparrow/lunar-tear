package service

import (
	"testing"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/questflow"
	"lunar-tear/server/internal/runtime"
	"lunar-tear/server/internal/store"
)

func TestSplitByRoom(t *testing.T) {
	tests := []struct {
		name         string
		count, room  int32
		wantReceived int32
		wantOverflow int32
	}{
		{"fits", 3, 10, 3, 0},
		{"exact", 3, 3, 3, 0},
		{"partial", 3, 1, 1, 2},
		{"full", 2, 0, 0, 2},
		{"over the limit", 2, -4, 0, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			received, overflow := splitByRoom(tt.count, tt.room)
			if received != tt.wantReceived || overflow != tt.wantOverflow {
				t.Fatalf("got %d/%d, want %d/%d", received, overflow, tt.wantReceived, tt.wantOverflow)
			}
		})
	}
}

func TestGrantMissionRewardOwnedThought(t *testing.T) {
	cat := &runtime.Catalogs{
		QuestHandler: &questflow.QuestHandler{Granter: &store.PossessionGranter{}},
		GameConfig:   &masterdata.GameConfig{},
	}
	user := &store.UserState{Thoughts: map[string]store.ThoughtState{}}
	reward := masterdata.EntityMMissionReward{PossessionType: int32(model.PossessionTypeThought), PossessionId: 7, Count: 1}

	received, overflow := grantMissionReward(cat, user, reward, 100)
	if received != 1 || overflow != 0 || len(user.Thoughts) != 1 {
		t.Fatalf("first grant: received=%d overflow=%d thoughts=%d", received, overflow, len(user.Thoughts))
	}

	received, overflow = grantMissionReward(cat, user, reward, 200)
	if received != 0 || overflow != 0 || len(user.Thoughts) != 1 {
		t.Fatalf("owned thought: received=%d overflow=%d thoughts=%d", received, overflow, len(user.Thoughts))
	}
}
