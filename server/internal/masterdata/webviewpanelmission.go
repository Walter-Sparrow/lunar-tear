package masterdata

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"sort"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/utils"
)

//go:embed webview_panel_pages.json
var webviewPanelPagesJSON []byte

type WebviewPossession struct {
	PossessionType model.PossessionType `json:"possessionType"`
	PossessionId   int32                `json:"possessionId"`
	Count          int32                `json:"count"`
}

type WebviewHighlight struct {
	Text       string `json:"text"`
	Occurrence int32  `json:"occurrence"`
}

type WebviewLink struct {
	DomainType int32 `json:"domainType"`
	DomainId   int32 `json:"domainId"`
}

type WebviewCondition struct {
	Kind         string  `json:"kind"`
	QuestId      int32   `json:"questId,omitempty"`
	CharacterIds []int32 `json:"characterIds,omitempty"`
	Family       string  `json:"family,omitempty"`
}

type WebviewCell struct {
	Index     int32
	MissionId int32
	Required  int32
	Reward    WebviewPossession
	Link      *WebviewLink
	Condition *WebviewCondition
	Word      string
}

type WebviewPage struct {
	AnecdoteId  int32
	Number      int32
	PageId      int32
	ArtId       int32
	Rows        int32
	Cols        int32
	Cells       []WebviewCell
	FlavorTexts map[model.LanguageType]string
	Highlights  []WebviewHighlight
	Reward      []WebviewPossession
}

type WebviewAnecdote struct {
	Id            int32
	Titles        map[model.LanguageType]string
	StartDatetime int64
	EndDatetime   int64
	Pages         []*WebviewPage
}

type WebviewPanelMissionCatalog struct {
	AnecdoteIds    []int32
	Anecdotes      map[int32]*WebviewAnecdote
	Pages          map[int32]*WebviewPage
	PageByMission  map[int32]*WebviewPage
	MissingFootage []int32
}

type webviewFootage struct {
	Words      []string            `json:"words"`
	Highlights []WebviewHighlight  `json:"highlights"`
	PageReward []WebviewPossession `json:"pageReward"`
}

func (c *WebviewPanelMissionCatalog) UnlockPageId(missionId, pageNumber int32) (int32, bool) {
	page, ok := c.PageByMission[missionId]
	if !ok || pageNumber < 1 {
		return 0, false
	}

	pages := c.Anecdotes[page.AnecdoteId].Pages
	if int(pageNumber) > len(pages) {
		return 0, false
	}

	return pages[pageNumber-1].PageId, true
}

func (c *WebviewPanelMissionCatalog) AttachConditions(conditions map[int32]WebviewCondition) {
	for missionId, condition := range conditions {
		page, ok := c.PageByMission[missionId]
		if !ok {
			continue
		}

		for i := range page.Cells {
			if page.Cells[i].MissionId == missionId {
				page.Cells[i].Condition = &condition
			}
		}
	}
}

func (c *WebviewPanelMissionCatalog) EarlierPageIds(missionId int32) ([]int32, bool) {
	page, ok := c.PageByMission[missionId]
	if !ok {
		return nil, false
	}

	var pageIds []int32
	for _, earlier := range c.Anecdotes[page.AnecdoteId].Pages {
		if earlier.Number < page.Number {
			pageIds = append(pageIds, earlier.PageId)
		}
	}

	return pageIds, true
}

func LoadWebviewPanelMissionCatalog() (*WebviewPanelMissionCatalog, error) {
	var footage map[int32]webviewFootage
	if err := json.Unmarshal(webviewPanelPagesJSON, &footage); err != nil {
		return nil, fmt.Errorf("parse webview panel pages: %w", err)
	}

	anecdoteRows, err := utils.ReadTable[EntityMWebviewMission]("m_webview_mission")
	if err != nil {
		return nil, fmt.Errorf("load webview mission table: %w", err)
	}

	titleRows, err := utils.ReadTable[EntityMWebviewMissionTitleText]("m_webview_mission_title_text")
	if err != nil {
		return nil, fmt.Errorf("load webview mission title table: %w", err)
	}

	panelRows, err := utils.ReadTable[EntityMWebviewPanelMission]("m_webview_panel_mission")
	if err != nil {
		return nil, fmt.Errorf("load webview panel mission table: %w", err)
	}

	pageRows, err := utils.ReadTable[EntityMWebviewPanelMissionPage]("m_webview_panel_mission_page")
	if err != nil {
		return nil, fmt.Errorf("load webview panel mission page table: %w", err)
	}

	flavorRows, err := utils.ReadTable[EntityMWebviewPanelMissionCompleteFlavorText]("m_webview_panel_mission_complete_flavor_text")
	if err != nil {
		return nil, fmt.Errorf("load webview flavor text table: %w", err)
	}

	missions, err := utils.ReadTable[EntityMMission]("m_mission")
	if err != nil {
		return nil, fmt.Errorf("load mission table: %w", err)
	}

	groups, err := utils.ReadTable[EntityMMissionGroup]("m_mission_group")
	if err != nil {
		return nil, fmt.Errorf("load mission group table: %w", err)
	}

	rewardRows, err := utils.ReadTable[EntityMMissionReward]("m_mission_reward")
	if err != nil {
		return nil, fmt.Errorf("load mission reward table: %w", err)
	}

	linkRows, err := utils.ReadTable[EntityMMissionLink]("m_mission_link")
	if err != nil {
		return nil, fmt.Errorf("load mission link table: %w", err)
	}

	titles := make(map[int32]map[model.LanguageType]string)
	for _, row := range titleRows {
		if titles[row.WebviewMissionTitleTextId] == nil {
			titles[row.WebviewMissionTitleTextId] = make(map[model.LanguageType]string)
		}
		titles[row.WebviewMissionTitleTextId][model.LanguageType(row.LanguageType)] = row.Text
	}

	flavors := make(map[int32]map[model.LanguageType]string)
	for _, row := range flavorRows {
		if flavors[row.WebviewPanelMissionCompleteFlavorTextId] == nil {
			flavors[row.WebviewPanelMissionCompleteFlavorTextId] = make(map[model.LanguageType]string)
		}
		flavors[row.WebviewPanelMissionCompleteFlavorTextId][model.LanguageType(row.LanguageType)] = row.CompleteFlavorText
	}

	rewards := make(map[int32]WebviewPossession, len(rewardRows))
	for _, row := range rewardRows {
		if _, seen := rewards[row.MissionRewardId]; !seen {
			rewards[row.MissionRewardId] = WebviewPossession{PossessionType: model.PossessionType(row.PossessionType), PossessionId: row.PossessionId, Count: row.Count}
		}
	}

	links := make(map[int32]WebviewLink, len(linkRows))
	for _, row := range linkRows {
		links[row.MissionLinkId] = WebviewLink{DomainType: row.DestinationDomainType, DomainId: row.DestinationDomainId}
	}

	webviewGroups := make(map[int32]struct{})
	for _, group := range groups {
		if model.MissionCategoryType(group.MissionCategoryType) == model.MissionCategoryTypeWebviewMission {
			webviewGroups[group.MissionGroupId] = struct{}{}
		}
	}

	missionsByPageId := make(map[int32][]EntityMMission)
	for _, row := range missions {
		if _, ok := webviewGroups[row.MissionGroupId]; ok {
			pageId := (row.MissionId / 100) % 100
			missionsByPageId[pageId] = append(missionsByPageId[pageId], row)
		}
	}

	pageById := make(map[int32]EntityMWebviewPanelMissionPage, len(pageRows))
	for _, row := range pageRows {
		pageById[row.WebviewPanelMissionPageId] = row
	}

	catalog := &WebviewPanelMissionCatalog{
		Anecdotes:     make(map[int32]*WebviewAnecdote, len(anecdoteRows)),
		Pages:         make(map[int32]*WebviewPage, len(pageRows)),
		PageByMission: make(map[int32]*WebviewPage),
	}

	for _, row := range anecdoteRows {
		catalog.Anecdotes[row.WebviewMissionId] = &WebviewAnecdote{
			Id:            row.WebviewMissionId,
			Titles:        titles[row.TitleTextId],
			StartDatetime: row.StartDatetime,
			EndDatetime:   row.EndDatetime,
		}
		catalog.AnecdoteIds = append(catalog.AnecdoteIds, row.WebviewMissionId)
	}
	sort.Slice(catalog.AnecdoteIds, func(i, j int) bool { return catalog.AnecdoteIds[i] < catalog.AnecdoteIds[j] })

	sort.Slice(panelRows, func(i, j int) bool { return panelRows[i].Page < panelRows[j].Page })

	for _, panel := range panelRows {
		anecdote, ok := catalog.Anecdotes[panel.WebviewPanelMissionId]
		pageRow, pageOk := pageById[panel.WebviewPanelMissionPageId]
		if !ok || !pageOk {
			continue
		}

		rows := missionsByPageId[pageRow.WebviewPanelMissionPageId]
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].SortOrderInMissionGroup < rows[j].SortOrderInMissionGroup })

		side := int32(math.Round(math.Sqrt(float64(len(rows)))))
		if side*side != int32(len(rows)) {
			log.Printf("webview panel page %d: %d missions do not form a square grid, page skipped", pageRow.WebviewPanelMissionPageId, len(rows))
			continue
		}

		page := &WebviewPage{
			AnecdoteId:  anecdote.Id,
			Number:      panel.Page,
			PageId:      pageRow.WebviewPanelMissionPageId,
			ArtId:       pageRow.ImageAssetId,
			Rows:        side,
			Cols:        side,
			FlavorTexts: flavors[pageRow.WebviewPanelMissionCompleteFlavorTextId],
		}

		pageFootage, hasFootage := footage[page.PageId]
		if !hasFootage {
			catalog.MissingFootage = append(catalog.MissingFootage, page.PageId)
		} else if len(pageFootage.Words) != len(rows) {
			return nil, fmt.Errorf("webview panel page %d: %d words for %d cells", page.PageId, len(pageFootage.Words), len(rows))
		}
		page.Highlights = pageFootage.Highlights
		page.Reward = pageFootage.PageReward

		for i, row := range rows {
			cell := WebviewCell{
				Index:     int32(i + 1),
				MissionId: row.MissionId,
				Required:  row.ClearConditionValue,
				Reward:    rewards[row.MissionRewardId],
			}
			if link, ok := links[row.MissionLinkId]; ok {
				cell.Link = &link
			}
			if hasFootage {
				cell.Word = pageFootage.Words[i]
			}

			page.Cells = append(page.Cells, cell)
			catalog.PageByMission[row.MissionId] = page
		}

		anecdote.Pages = append(anecdote.Pages, page)
		catalog.Pages[page.PageId] = page
	}
	sort.Slice(catalog.MissingFootage, func(i, j int) bool { return catalog.MissingFootage[i] < catalog.MissingFootage[j] })

	return catalog, nil
}
