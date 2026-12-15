package service

import (
	"testing"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

func rhythmBook(liveTypeId, tapCount int32) *pb.PictureBookMeasurableValues {
	return &pb.PictureBookMeasurableValues{
		RhythmInteractionMeasurableValues: &pb.RhythmInteractionMeasurableValues{LiveTypeId: liveTypeId, TapCount: tapCount},
	}
}

func TestAddPictureBookValuesCreditsTheLastStartedQuest(t *testing.T) {
	tests := []struct {
		name   string
		quests map[int32]store.UserQuestState
		book   *pb.PictureBookMeasurableValues
		want   store.RhythmReport
	}{
		{
			name:   "a report after the quest finished credits the last started quest",
			quests: map[int32]store.UserQuestState{325: {LatestStartDatetime: 50, QuestStateType: model.UserQuestStateTypeCleared}},
			book:   rhythmBook(2, 40),
			want:   store.RhythmReport{QuestId: 325, TapCount: 40, ReportDatetime: 100},
		},
		{
			name:   "a later-started other quest wins",
			quests: map[int32]store.UserQuestState{325: {LatestStartDatetime: 50}, 12: {LatestStartDatetime: 80}},
			book:   rhythmBook(2, 40),
			want:   store.RhythmReport{QuestId: 12, TapCount: 40, ReportDatetime: 100},
		},
		{
			name:   "no started quest records nothing",
			quests: map[int32]store.UserQuestState{325: {}},
			book:   rhythmBook(2, 40),
		},
		{
			name: "no quests records nothing",
			book: rhythmBook(2, 40),
		},
		{
			name:   "a live type of zero is ignored",
			quests: map[int32]store.UserQuestState{325: {LatestStartDatetime: 50}},
			book:   rhythmBook(0, 40),
		},
		{
			name:   "no taps is ignored",
			quests: map[int32]store.UserQuestState{325: {LatestStartDatetime: 50}},
			book:   rhythmBook(2, 0),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := &store.UserState{Quests: tt.quests, PlayHistory: map[model.PlayHistoryType]int64{}}

			addPictureBookValues(user, tt.book, 100)

			if user.LatestRhythmReport != tt.want {
				t.Fatalf("LatestRhythmReport = %+v, want %+v", user.LatestRhythmReport, tt.want)
			}
		})
	}
}

func TestAddPictureBookValuesCountsDefeatedWizards(t *testing.T) {
	user := &store.UserState{PlayHistory: map[model.PlayHistoryType]int64{}}

	addPictureBookValues(user, &pb.PictureBookMeasurableValues{DefeatWizardCount: 4}, 100)
	addPictureBookValues(user, &pb.PictureBookMeasurableValues{DefeatWizardCount: -2}, 100)

	if got := user.PlayHistory[model.PlayHistoryTypeWizardsDefeated]; got != 4 {
		t.Fatalf("wizards defeated = %d, want 4", got)
	}
}
