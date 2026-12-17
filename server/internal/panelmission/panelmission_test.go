package panelmission

import (
	"testing"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

const nowMillis int64 = 1000

func testCatalog() *masterdata.WebviewPanelMissionCatalog {
	reward := masterdata.WebviewPossession{PossessionType: model.PossessionTypeFreeGem, Count: 100}
	pageOne := &masterdata.WebviewPage{
		AnecdoteId: 1, Number: 1, PageId: 1,
		Cells:  []masterdata.WebviewCell{{Index: 1, MissionId: 11, Reward: reward, Word: "Alpha"}, {Index: 2, MissionId: 12, Reward: reward}},
		Reward: []masterdata.WebviewPossession{reward},
	}
	pageTwo := &masterdata.WebviewPage{
		AnecdoteId: 1, Number: 2, PageId: 2,
		Cells: []masterdata.WebviewCell{{Index: 1, MissionId: 21, Reward: reward}},
	}
	anecdote := &masterdata.WebviewAnecdote{Id: 1, StartDatetime: 100, EndDatetime: 2000, Pages: []*masterdata.WebviewPage{pageOne, pageTwo}}

	return &masterdata.WebviewPanelMissionCatalog{
		Anecdotes:     map[int32]*masterdata.WebviewAnecdote{1: anecdote},
		Pages:         map[int32]*masterdata.WebviewPage{1: pageOne, 2: pageTwo},
		PageByMission: map[int32]*masterdata.WebviewPage{11: pageOne, 12: pageOne, 21: pageTwo},
	}
}

func userWith(statuses map[int32]model.MissionProgressStatusType, pages ...int32) *store.UserState {
	user := &store.UserState{}
	user.EnsureMaps()
	for id, status := range statuses {
		user.Missions[id] = store.UserMissionState{MissionId: id, MissionProgressStatusType: int32(status)}
	}
	for _, id := range pages {
		user.WebviewPanelMissions[id] = store.UserWebviewPanelMissionState{WebviewPanelMissionPageId: id, RewardReceiveDatetime: 5}
	}

	return user
}

func TestCellState(t *testing.T) {
	tests := []struct {
		name   string
		user   *store.UserState
		want   model.PanelCellState
		hasRow bool
	}{
		{"no row", userWith(nil), model.PanelCellStateLocked, false},
		{"in progress", userWith(map[int32]model.MissionProgressStatusType{11: model.MissionProgressStatusTypeInProgress}), model.PanelCellStateProgress, true},
		{"clear", userWith(map[int32]model.MissionProgressStatusType{11: model.MissionProgressStatusTypeClear}), model.PanelCellStateClear, true},
		{"received", userWith(map[int32]model.MissionProgressStatusType{11: model.MissionProgressStatusTypeRewardReceived}), model.PanelCellStateReceived, true},
	}

	cell := &testCatalog().Pages[1].Cells[0]
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cellState(tt.user, cell); got != tt.want {
				t.Fatalf("state = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPageRewardState(t *testing.T) {
	received := model.MissionProgressStatusTypeRewardReceived
	tests := []struct {
		name string
		user *store.UserState
		want model.PanelRewardState
	}{
		{"nothing received", userWith(nil), model.PanelRewardStateNone},
		{"one cell received", userWith(map[int32]model.MissionProgressStatusType{11: received}), model.PanelRewardStateNone},
		{"all cells received", userWith(map[int32]model.MissionProgressStatusType{11: received, 12: received}), model.PanelRewardStateClaimable},
		{"page row set", userWith(nil, 1), model.PanelRewardStateReceived},
	}

	page := testCatalog().Pages[1]
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pageRewardState(page, tt.user); got != tt.want {
				t.Fatalf("state = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPageLocked(t *testing.T) {
	tests := []struct {
		name   string
		user   *store.UserState
		pageId int32
		want   bool
	}{
		{"first page is open", userWith(nil), 1, false},
		{"second page before the first reward", userWith(nil), 2, true},
		{"second page after the first reward", userWith(nil, 1), 2, false},
	}

	catalog := testCatalog()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pageLocked(catalog.Anecdotes[1], catalog.Pages[tt.pageId], tt.user); got != tt.want {
				t.Fatalf("locked = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestReceiveCell(t *testing.T) {
	tests := []struct {
		name    string
		user    *store.UserState
		mission int32
		now     int64
		wantErr error
	}{
		{"clear cell", userWith(map[int32]model.MissionProgressStatusType{11: model.MissionProgressStatusTypeClear}), 11, nowMillis, nil},
		{"cell still in progress", userWith(map[int32]model.MissionProgressStatusType{11: model.MissionProgressStatusTypeInProgress}), 11, nowMillis, model.PanelMissionErrorNotClaimable},
		{"already received", userWith(map[int32]model.MissionProgressStatusType{11: model.MissionProgressStatusTypeRewardReceived}), 11, nowMillis, model.PanelMissionErrorNotClaimable},
		{"clear cell on a locked page", userWith(map[int32]model.MissionProgressStatusType{21: model.MissionProgressStatusTypeClear}), 21, nowMillis, model.PanelMissionErrorNotClaimable},
		{"unknown mission", userWith(nil), 99, nowMillis, model.PanelMissionErrorNotFound},
		{"before the start", userWith(map[int32]model.MissionProgressStatusType{11: model.MissionProgressStatusTypeClear}), 11, 50, model.PanelMissionErrorClosed},
		{"after the end", userWith(map[int32]model.MissionProgressStatusType{11: model.MissionProgressStatusTypeClear}), 11, 2000, model.PanelMissionErrorClosed},
	}

	catalog := testCatalog()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rewards, err := ReceiveCell(catalog, tt.user, 1, tt.mission, tt.now)
			if err != tt.wantErr {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if len(rewards) != 1 {
				t.Fatalf("rewards = %v", rewards)
			}
			if got := tt.user.Missions[tt.mission].MissionProgressStatusType; got != int32(model.MissionProgressStatusTypeRewardReceived) {
				t.Fatalf("status = %d", got)
			}
		})
	}
}

func TestCompletePage(t *testing.T) {
	received := model.MissionProgressStatusTypeRewardReceived
	both := map[int32]model.MissionProgressStatusType{11: received, 12: received}
	tests := []struct {
		name    string
		user    *store.UserState
		pageId  int32
		wantErr error
	}{
		{"all cells received", userWith(both), 1, nil},
		{"a cell missing", userWith(map[int32]model.MissionProgressStatusType{11: received}), 1, model.PanelMissionErrorNotClaimable},
		{"already completed", userWith(both, 1), 1, model.PanelMissionErrorNotClaimable},
		{"page without footage completes on its cells", userWith(map[int32]model.MissionProgressStatusType{21: received}, 1), 2, nil},
		{"locked page", userWith(map[int32]model.MissionProgressStatusType{21: received}), 2, model.PanelMissionErrorNotClaimable},
		{"unknown page", userWith(nil), 9, model.PanelMissionErrorNotFound},
	}

	catalog := testCatalog()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := CompletePage(catalog, tt.user, 1, tt.pageId, nowMillis)
			if err != tt.wantErr {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if err == nil && tt.user.WebviewPanelMissions[tt.pageId].RewardReceiveDatetime != nowMillis {
				t.Fatalf("page row not recorded: %+v", tt.user.WebviewPanelMissions[tt.pageId])
			}
		})
	}
}

func TestWordShownOnlyWhenReceived(t *testing.T) {
	cell := &testCatalog().Pages[1].Cells[0]

	clear := buildCell(userWith(map[int32]model.MissionProgressStatusType{11: model.MissionProgressStatusTypeClear}), cell)
	if clear.Word != nil {
		t.Fatalf("word sent before receive: %v", *clear.Word)
	}

	received := buildCell(userWith(map[int32]model.MissionProgressStatusType{11: model.MissionProgressStatusTypeRewardReceived}), cell)
	if received.Word == nil || *received.Word != "Alpha" {
		t.Fatalf("word = %v", received.Word)
	}
}
