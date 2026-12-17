package masterdata

import "testing"

func TestUnlockPageId(t *testing.T) {
	pageOne := &WebviewPage{AnecdoteId: 1, Number: 1, PageId: 1}
	pageTwo := &WebviewPage{AnecdoteId: 1, Number: 2, PageId: 2}
	otherOne := &WebviewPage{AnecdoteId: 2, Number: 1, PageId: 3}
	catalog := &WebviewPanelMissionCatalog{
		Anecdotes: map[int32]*WebviewAnecdote{
			1: {Id: 1, Pages: []*WebviewPage{pageOne, pageTwo}},
			2: {Id: 2, Pages: []*WebviewPage{otherOne}},
		},
		PageByMission: map[int32]*WebviewPage{21: pageTwo, 31: otherOne},
	}

	tests := []struct {
		name      string
		missionId int32
		number    int32
		want      int32
		wantOk    bool
	}{
		{"first page of its own anecdote", 21, 1, 1, true},
		{"the mission's own page", 21, 2, 2, true},
		{"other anecdote", 31, 1, 3, true},
		{"page number past the anecdote", 31, 2, 0, false},
		{"page number zero", 21, 0, 0, false},
		{"unknown mission", 99, 1, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := catalog.UnlockPageId(tt.missionId, tt.number)
			if got != tt.want || ok != tt.wantOk {
				t.Fatalf("got (%d, %v), want (%d, %v)", got, ok, tt.want, tt.wantOk)
			}
		})
	}
}
