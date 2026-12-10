package questflow

import (
	"testing"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

func TestSettleQuestStateAfterFinish(t *testing.T) {
	cases := []struct {
		name       string
		clearCount int32
		isVictory  bool
		start      model.UserQuestStateType
		want       model.UserQuestStateType
	}{
		{"victory keeps state", 0, true, model.UserQuestStateTypeCleared, model.UserQuestStateTypeCleared},
		{"defeat before first clear", 0, false, model.UserQuestStateTypeActive, model.UserQuestStateTypeChallenged},
		{"defeat after a clear", 2, false, model.UserQuestStateTypeActive, model.UserQuestStateTypeCleared},
	}

	for _, c := range cases {
		user := &store.UserState{Quests: map[int32]store.UserQuestState{
			1: {QuestId: 1, QuestStateType: c.start, ClearCount: c.clearCount},
		}}

		settleQuestStateAfterFinish(user, 1, c.isVictory)

		if got := user.Quests[1].QuestStateType; got != c.want {
			t.Errorf("%s: state = %d, want %d", c.name, got, c.want)
		}
	}
}
