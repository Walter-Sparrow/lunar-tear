package panelmission

import (
	"time"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/missionflow"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

type CellView struct {
	Index      int32                        `json:"index"`
	MissionId  int32                        `json:"missionId"`
	NameTextId int32                        `json:"nameTextId"`
	Reward     masterdata.WebviewPossession `json:"reward"`
	Link       *masterdata.WebviewLink      `json:"link,omitempty"`
	Progress   int32                        `json:"progress"`
	Required   int32                        `json:"required"`
	State      model.PanelCellState         `json:"state"`
	Word       *string                      `json:"word"`
}

type PageRewardView struct {
	Items []masterdata.WebviewPossession `json:"items"`
	State model.PanelRewardState         `json:"state"`
}

type PageView struct {
	Page       int32                         `json:"page"`
	PageId     int32                         `json:"pageId"`
	Rows       int32                         `json:"rows"`
	Cols       int32                         `json:"cols"`
	Locked     bool                          `json:"locked"`
	ArtId      int32                         `json:"artId"`
	Cells      []CellView                    `json:"cells"`
	PageReward PageRewardView                `json:"pageReward"`
	FlavorText *string                       `json:"flavorText"`
	Highlights []masterdata.WebviewHighlight `json:"highlights"`
}

type AnecdoteView struct {
	Id            int32      `json:"id"`
	Title         string     `json:"title"`
	StartDatetime int64      `json:"startDatetime"`
	EndDatetime   int64      `json:"endDatetime"`
	Now           int64      `json:"now"`
	Pages         []PageView `json:"pages"`
}

func BuildAnecdote(catalog *masterdata.WebviewPanelMissionCatalog, user *store.UserState, anecdoteId int32, language model.LanguageType, nowMillis int64) (AnecdoteView, error) {
	anecdote, err := openAnecdote(catalog, anecdoteId, nowMillis)
	if err != nil {
		return AnecdoteView{}, err
	}

	view := AnecdoteView{
		Id:            anecdote.Id,
		Title:         localized(anecdote.Titles, language),
		StartDatetime: anecdote.StartDatetime,
		EndDatetime:   anecdote.EndDatetime,
		Now:           nowMillis,
		Pages:         make([]PageView, 0, len(anecdote.Pages)),
	}
	for _, page := range anecdote.Pages {
		view.Pages = append(view.Pages, buildPage(anecdote, page, user, language))
	}

	return view, nil
}

func ReceiveCell(catalog *masterdata.WebviewPanelMissionCatalog, user *store.UserState, anecdoteId, missionId int32, nowMillis int64) ([]masterdata.WebviewPossession, error) {
	anecdote, err := openAnecdote(catalog, anecdoteId, nowMillis)
	if err != nil {
		return nil, err
	}

	page, ok := catalog.PageByMission[missionId]
	if !ok || page.AnecdoteId != anecdote.Id {
		return nil, model.PanelMissionErrorNotFound
	}

	cell := cellOf(page, missionId)
	if pageLocked(anecdote, page, user) || cellState(user, cell) != model.PanelCellStateClear || !store.CanGrant(cell.Reward.PossessionType) {
		return nil, model.PanelMissionErrorNotClaimable
	}

	missionflow.MarkReceived(user, missionId, time.UnixMilli(nowMillis))

	return []masterdata.WebviewPossession{cell.Reward}, nil
}

func CompletePage(catalog *masterdata.WebviewPanelMissionCatalog, user *store.UserState, anecdoteId, pageId int32, nowMillis int64) ([]masterdata.WebviewPossession, error) {
	anecdote, err := openAnecdote(catalog, anecdoteId, nowMillis)
	if err != nil {
		return nil, err
	}

	page, ok := catalog.Pages[pageId]
	if !ok || page.AnecdoteId != anecdote.Id {
		return nil, model.PanelMissionErrorNotFound
	}

	if pageLocked(anecdote, page, user) || pageRewardState(page, user) != model.PanelRewardStateClaimable {
		return nil, model.PanelMissionErrorNotClaimable
	}

	user.WebviewPanelMissions[pageId] = store.UserWebviewPanelMissionState{
		WebviewPanelMissionPageId: pageId,
		RewardReceiveDatetime:     nowMillis,
		LatestVersion:             nowMillis,
	}

	return page.Reward, nil
}

func BuildPage(catalog *masterdata.WebviewPanelMissionCatalog, user *store.UserState, anecdoteId, pageId int32, language model.LanguageType) (PageView, error) {
	anecdote := catalog.Anecdotes[anecdoteId]
	page, ok := catalog.Pages[pageId]
	if anecdote == nil || !ok {
		return PageView{}, model.PanelMissionErrorNotFound
	}

	return buildPage(anecdote, page, user, language), nil
}

func BuildCell(catalog *masterdata.WebviewPanelMissionCatalog, user *store.UserState, missionId int32) (CellView, error) {
	page, ok := catalog.PageByMission[missionId]
	if !ok {
		return CellView{}, model.PanelMissionErrorNotFound
	}

	return buildCell(user, cellOf(page, missionId)), nil
}

func openAnecdote(catalog *masterdata.WebviewPanelMissionCatalog, anecdoteId int32, nowMillis int64) (*masterdata.WebviewAnecdote, error) {
	anecdote, ok := catalog.Anecdotes[anecdoteId]
	if !ok {
		return nil, model.PanelMissionErrorNotFound
	}
	if nowMillis < anecdote.StartDatetime || nowMillis >= anecdote.EndDatetime {
		return nil, model.PanelMissionErrorClosed
	}

	return anecdote, nil
}

func buildPage(anecdote *masterdata.WebviewAnecdote, page *masterdata.WebviewPage, user *store.UserState, language model.LanguageType) PageView {
	view := PageView{
		Page:   page.Number,
		PageId: page.PageId,
		Rows:   page.Rows,
		Cols:   page.Cols,
		Locked: pageLocked(anecdote, page, user),
		ArtId:  page.ArtId,
		Cells:  make([]CellView, 0, len(page.Cells)),
		PageReward: PageRewardView{
			Items: page.Reward,
			State: pageRewardState(page, user),
		},
	}
	if view.PageReward.Items == nil {
		view.PageReward.Items = []masterdata.WebviewPossession{}
	}

	for i := range page.Cells {
		view.Cells = append(view.Cells, buildCell(user, &page.Cells[i]))
	}

	if view.PageReward.State == model.PanelRewardStateReceived {
		text := localized(page.FlavorTexts, language)
		view.FlavorText = &text
		view.Highlights = page.Highlights
	}

	return view
}

func buildCell(user *store.UserState, cell *masterdata.WebviewCell) CellView {
	state := cellState(user, cell)
	view := CellView{
		Index:      cell.Index,
		MissionId:  cell.MissionId,
		NameTextId: cell.NameTextId,
		Reward:     cell.Reward,
		Link:       cell.Link,
		Progress:   user.Missions[cell.MissionId].ProgressValue,
		Required:   cell.Required,
		State:      state,
	}
	if state == model.PanelCellStateReceived && cell.Word != "" {
		view.Word = &cell.Word
	}

	return view
}

func cellState(user *store.UserState, cell *masterdata.WebviewCell) model.PanelCellState {
	row, exists := user.Missions[cell.MissionId]
	if !exists {
		return model.PanelCellStateLocked
	}

	switch model.MissionProgressStatusType(row.MissionProgressStatusType) {
	case model.MissionProgressStatusTypeRewardReceived:
		return model.PanelCellStateReceived
	case model.MissionProgressStatusTypeClear:
		return model.PanelCellStateClear
	}

	return model.PanelCellStateProgress
}

func pageRewardState(page *masterdata.WebviewPage, user *store.UserState) model.PanelRewardState {
	if user.WebviewPanelMissions[page.PageId].RewardReceiveDatetime != 0 {
		return model.PanelRewardStateReceived
	}

	for i := range page.Cells {
		if cellState(user, &page.Cells[i]) != model.PanelCellStateReceived {
			return model.PanelRewardStateNone
		}
	}

	return model.PanelRewardStateClaimable
}

func pageLocked(anecdote *masterdata.WebviewAnecdote, page *masterdata.WebviewPage, user *store.UserState) bool {
	if page.Number <= 1 {
		return false
	}

	for _, previous := range anecdote.Pages {
		if previous.Number == page.Number-1 {
			return user.WebviewPanelMissions[previous.PageId].RewardReceiveDatetime == 0
		}
	}

	return true
}

func cellOf(page *masterdata.WebviewPage, missionId int32) *masterdata.WebviewCell {
	for i := range page.Cells {
		if page.Cells[i].MissionId == missionId {
			return &page.Cells[i]
		}
	}

	return nil
}

func localized(texts map[model.LanguageType]string, language model.LanguageType) string {
	if text, ok := texts[language]; ok {
		return text
	}

	return texts[model.LanguageTypeEn]
}
