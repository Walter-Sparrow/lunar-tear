package missionflow

import (
	"fmt"
	"sort"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
	"lunar-tear/server/internal/utils"
)

type unlock struct {
	conditionType model.MissionUnlockConditionType
	value         int32
}

type groupTerm struct {
	groupId int32
	termId  int32
}

type possession struct {
	possessionType model.PossessionType
	possessionId   int32
}

type servedMission struct {
	id            int32
	groupId       int32
	termId        int32
	timing        timing
	conditionType model.MissionClearConditionType
	optionGroupId int32
	detailGroupId int32
	required      int32
	startMillis   int64
	endMillis     int64
	unlock        unlock
	target        *target
	source        conditionSource
	possessions   []possession

	earlierPageIds []int32

	countsAfterClear bool
}

type Catalog struct {
	missions      []servedMission
	groupMembers  map[groupTerm][]int
	timings       map[int32]timing
	passes        map[int32]*pass
	rewardIds     map[int32]int32
	rewards       map[int32][]masterdata.EntityMMissionReward
	reportItemIds map[int32]struct{}
	reportNeeds   map[int32][]int32
	boardGroupIds map[int32]int32
	panelMasks    map[int32][4]uint32
	questStamina  map[int32]int32
	questBosses   map[int32]int32
	costumeChars  map[int32]int32
	exploreGroups map[int32]model.ExploreGroup
	goldItemId    int32
	shopStock     map[int32]masterdata.ShopLimitedStock

	reevaluateOnGrant   map[int32]bool
	costumeAbilitySlots map[int32][]int32
	abilityLevelRows    map[int32][]masterdata.EntityMCostumeAbilityLevelGroup

	challengeMissionIds map[int32]struct{}
	panelConditions     map[int32]masterdata.WebviewCondition
}

func Load(boards *masterdata.CharacterBoardCatalog, quests *masterdata.QuestCatalog, shop *masterdata.ShopCatalog, explore *masterdata.ExploreCatalog, costumes *masterdata.CostumeCatalog, gachaEntries []store.GachaCatalogEntry, webview *masterdata.WebviewPanelMissionCatalog, goldItemId int32) (*Catalog, error) {
	missions, err := utils.ReadTable[masterdata.EntityMMission]("m_mission")
	if err != nil {
		return nil, fmt.Errorf("load mission table: %w", err)
	}

	groups, err := utils.ReadTable[masterdata.EntityMMissionGroup]("m_mission_group")
	if err != nil {
		return nil, fmt.Errorf("load mission group table: %w", err)
	}

	terms, err := utils.ReadTable[masterdata.EntityMMissionTerm]("m_mission_term")
	if err != nil {
		return nil, fmt.Errorf("load mission term table: %w", err)
	}

	unlocks, err := utils.ReadTable[masterdata.EntityMMissionUnlockCondition]("m_mission_unlock_condition")
	if err != nil {
		return nil, fmt.Errorf("load mission unlock condition table: %w", err)
	}

	importantItems, err := utils.ReadTable[masterdata.EntityMImportantItem]("m_important_item")
	if err != nil {
		return nil, fmt.Errorf("load important item table: %w", err)
	}

	rewards, err := utils.ReadTable[masterdata.EntityMMissionReward]("m_mission_reward")
	if err != nil {
		return nil, fmt.Errorf("load mission reward table: %w", err)
	}

	completeRows, err := utils.ReadTable[masterdata.EntityMCompleteMissionGroup]("m_complete_mission_group")
	if err != nil {
		return nil, fmt.Errorf("load complete mission group table: %w", err)
	}

	abilitySlots, err := utils.ReadTable[masterdata.EntityMCostumeAbilityGroup]("m_costume_ability_group")
	if err != nil {
		return nil, fmt.Errorf("load costume ability group table: %w", err)
	}

	abilityLevels, err := utils.ReadTable[masterdata.EntityMCostumeAbilityLevelGroup]("m_costume_ability_level_group")
	if err != nil {
		return nil, fmt.Errorf("load costume ability level group table: %w", err)
	}

	resolved, err := loadTargets()
	if err != nil {
		return nil, err
	}

	hiddenStories, err := masterdata.LoadHiddenStoryRequirements()
	if err != nil {
		return nil, fmt.Errorf("load hidden story requirements: %w", err)
	}

	itemIdsByShop, err := loadShopItemIds()
	if err != nil {
		return nil, err
	}

	resolved.resolveShopItemIds(itemIdsByShop)
	resolved.resolveGachaIds(gachaEntries)

	passes, err := loadPasses()
	if err != nil {
		return nil, err
	}

	questBosses, err := loadBossCounts(quests)
	if err != nil {
		return nil, err
	}

	catalog := &Catalog{
		timings:       make(map[int32]timing, len(missions)),
		passes:        passes,
		rewardIds:     make(map[int32]int32, len(missions)),
		rewards:       make(map[int32][]masterdata.EntityMMissionReward),
		reportItemIds: make(map[int32]struct{}),
		reportNeeds:   hiddenStories.MissionIdsByGimmickId,
		boardGroupIds: make(map[int32]int32, len(boards.BoardById)),
		panelMasks:    make(map[int32][4]uint32, len(boards.BoardById)),
		questStamina:  make(map[int32]int32, len(quests.QuestById)),
		questBosses:   questBosses,
		costumeChars:  make(map[int32]int32, len(costumes.Costumes)),
		exploreGroups: explore.GroupByExplore,
		goldItemId:    goldItemId,
		shopStock:     make(map[int32]masterdata.ShopLimitedStock, len(shop.Items)),

		reevaluateOnGrant:   make(map[int32]bool, len(shop.MissionPacks)),
		costumeAbilitySlots: make(map[int32][]int32, len(costumes.Costumes)),
		abilityLevelRows:    make(map[int32][]masterdata.EntityMCostumeAbilityLevelGroup, len(abilityLevels)),

		challengeMissionIds: make(map[int32]struct{}),
		panelConditions:     resolved.Conditions,
	}

	for shopItemId, item := range shop.Items {
		if stock, ok := shop.LimitedStock[item.ShopItemLimitedStockId]; ok {
			catalog.shopStock[shopItemId] = stock
		}
	}

	for _, packs := range shop.MissionPacks {
		for _, pack := range packs {
			catalog.reevaluateOnGrant[pack.MissionGroupId] = pack.IsReevaluateOnGrant
		}
	}

	for _, row := range abilityLevels {
		catalog.abilityLevelRows[row.CostumeAbilityLevelGroupId] = append(catalog.abilityLevelRows[row.CostumeAbilityLevelGroupId], row)
	}

	slotsByGroup := make(map[int32][]int32)
	for _, row := range abilitySlots {
		slotsByGroup[row.CostumeAbilityGroupId] = append(slotsByGroup[row.CostumeAbilityGroupId], row.CostumeAbilityLevelGroupId)
	}

	for costumeId, costume := range costumes.Costumes {
		catalog.costumeChars[costumeId] = costume.CharacterId
		catalog.costumeAbilitySlots[costumeId] = slotsByGroup[costume.CostumeAbilityGroupId]
	}

	for questId, quest := range quests.QuestById {
		catalog.questStamina[questId] = quest.Stamina
	}

	for _, item := range importantItems {
		if item.ReportId != 0 {
			catalog.reportItemIds[item.ImportantItemId] = struct{}{}
		}
	}

	for boardId, board := range boards.BoardById {
		catalog.boardGroupIds[boardId] = board.CharacterBoardGroupId
		catalog.panelMasks[boardId] = panelMask(boards.PanelsByBoardId[boardId])
	}

	categoryByGroup := make(map[int32]model.MissionCategoryType, len(groups))
	for _, group := range groups {
		categoryByGroup[group.MissionGroupId] = model.MissionCategoryType(group.MissionCategoryType)
	}

	termById := make(map[int32]masterdata.EntityMMissionTerm, len(terms))
	for _, term := range terms {
		termById[term.MissionTermId] = term
	}

	unlockById := make(map[int32]masterdata.EntityMMissionUnlockCondition, len(unlocks))
	for _, row := range unlocks {
		unlockById[row.MissionUnlockConditionId] = row
	}

	for _, reward := range rewards {
		catalog.rewards[reward.MissionRewardId] = append(catalog.rewards[reward.MissionRewardId], reward)
	}

	for _, row := range missions {
		// Evaluate missions have no reward and are never claimed; a claim would turn Clear into RewardReceived, which the report dialog reads as not clear.
		// Webview missions are claimed only through the panel mission web API.
		if category := categoryByGroup[row.MissionGroupId]; category != model.MissionCategoryTypeEvaluate && category != model.MissionCategoryTypeWebviewMission {
			catalog.rewardIds[row.MissionId] = row.MissionRewardId
		}
		if categoryByGroup[row.MissionGroupId] == model.MissionCategoryTypeChallenge && model.MissionClearConditionType(row.MissionClearConditionType) != model.MissionClearConditionTypeMissionClearByCount {
			catalog.challengeMissionIds[row.MissionId] = struct{}{}
		}
		if term, ok := termById[row.MissionTermId]; ok {
			catalog.timings[row.MissionId] = newTiming(categoryByGroup[row.MissionGroupId], term.StartDatetime)
		}
	}

	possessionsByMission := groupPossessions(completeRows)
	hidden := resolved.hiddenMissionIds()

	for _, row := range missions {
		conditionType := model.MissionClearConditionType(row.MissionClearConditionType)
		source, ok := conditionSources[conditionType]
		if !ok {
			continue
		}
		if _, isHidden := hidden[row.MissionId]; isHidden {
			continue
		}

		category := categoryByGroup[row.MissionGroupId]
		if !isServedCategory(category) {
			continue
		}

		term, ok := termById[row.MissionTermId]
		if !ok {
			continue
		}

		missionUnlock, ok := resolveUnlock(row, unlockById, webview)
		if !ok {
			continue
		}

		missionTarget, ok := resolveTarget(row, conditionType, source, resolved)
		if !ok {
			continue
		}

		var earlierPageIds []int32
		if row.MissionUnlockConditionDetailGroupId != 0 {
			earlierPageIds, _ = webview.EarlierPageIds(row.MissionId)
		}

		missionPossessions := possessionsByMission[row.MissionId]
		if conditionType == model.MissionClearConditionTypePossessionComplete && len(missionPossessions) == 0 {
			continue
		}

		catalog.missions = append(catalog.missions, servedMission{
			id:            row.MissionId,
			groupId:       row.MissionGroupId,
			termId:        row.MissionTermId,
			timing:        catalog.timings[row.MissionId],
			conditionType: conditionType,
			optionGroupId: row.MissionClearConditionOptionGroupId,
			detailGroupId: row.MissionClearConditionOptionDetailGroupId,
			required:      row.ClearConditionValue,
			startMillis:   term.StartDatetime,
			endMillis:     term.EndDatetime,
			unlock:        missionUnlock,
			target:        missionTarget,
			source:        source,
			possessions:   missionPossessions,

			earlierPageIds: earlierPageIds,

			countsAfterClear: category == model.MissionCategoryTypeEvaluate,
		})
	}

	catalog.sortByUnlockDepth()
	catalog.indexGroupMembers()

	return catalog, nil
}

func loadShopItemIds() (map[int32][]int32, error) {
	shops, err := utils.ReadTable[masterdata.EntityMShop]("m_shop")
	if err != nil {
		return nil, fmt.Errorf("load shop table: %w", err)
	}

	cellGroups, err := utils.ReadTable[masterdata.EntityMShopItemCellGroup]("m_shop_item_cell_group")
	if err != nil {
		return nil, fmt.Errorf("load shop item cell group table: %w", err)
	}

	cells, err := utils.ReadTable[masterdata.EntityMShopItemCell]("m_shop_item_cell")
	if err != nil {
		return nil, fmt.Errorf("load shop item cell table: %w", err)
	}

	itemIdByCell := make(map[int32]int32, len(cells))
	for _, cell := range cells {
		itemIdByCell[cell.ShopItemCellId] = cell.ShopItemId
	}

	itemIdsByGroup := make(map[int32][]int32, len(cellGroups))
	for _, group := range cellGroups {
		if itemId, ok := itemIdByCell[group.ShopItemCellId]; ok {
			itemIdsByGroup[group.ShopItemCellGroupId] = append(itemIdsByGroup[group.ShopItemCellGroupId], itemId)
		}
	}

	itemIdsByShop := make(map[int32][]int32, len(shops))
	for _, shop := range shops {
		itemIdsByShop[shop.ShopId] = itemIdsByGroup[shop.ShopItemCellGroupId]
	}

	return itemIdsByShop, nil
}

func (c *Catalog) PanelConditions() map[int32]masterdata.WebviewCondition {
	return c.panelConditions
}

func (c *Catalog) ServedCount() int {
	return len(c.missions)
}

func (c *Catalog) ServedIds() []int32 {
	ids := make([]int32, 0, len(c.missions))
	for _, m := range c.missions {
		ids = append(ids, m.id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	return ids
}

func resolveUnlock(row masterdata.EntityMMission, unlockById map[int32]masterdata.EntityMMissionUnlockCondition, webview *masterdata.WebviewPanelMissionCatalog) (unlock, bool) {
	if row.MissionUnlockConditionDetailGroupId != 0 {
		if _, ok := webview.EarlierPageIds(row.MissionId); !ok {
			return unlock{}, false
		}
	}
	if row.MissionUnlockConditionId == 0 {
		return unlock{}, true
	}

	condition, ok := unlockById[row.MissionUnlockConditionId]
	if !ok {
		return unlock{}, false
	}

	conditionType := model.MissionUnlockConditionType(condition.MissionUnlockConditionType)
	if conditionType == model.MissionUnlockConditionTypeWebviewPanelMissionClearByPageNumber {
		pageId, ok := webview.UnlockPageId(row.MissionId, condition.ConditionValue)

		return unlock{conditionType: conditionType, value: pageId}, ok
	}
	if conditionType != model.MissionUnlockConditionTypeGrant && conditionType != model.MissionUnlockConditionTypeQuestClear && conditionType != model.MissionUnlockConditionTypeMissionClearById && conditionType != model.MissionUnlockConditionTypeEvaluate {
		return unlock{}, false
	}

	return unlock{conditionType: conditionType, value: condition.ConditionValue}, true
}

func resolveTarget(row masterdata.EntityMMission, conditionType model.MissionClearConditionType, source conditionSource, resolved *targets) (*target, bool) {
	if row.MissionClearConditionOptionGroupId == 0 && row.MissionClearConditionOptionDetailGroupId == 0 {
		return nil, !source.needsTarget
	}
	if !source.takesTarget {
		return nil, false
	}

	resolvedTarget, ok := lookupTarget(row, conditionType, resolved)
	if !ok || !source.accepts(resolvedTarget.Domain) {
		return nil, false
	}

	return resolvedTarget, true
}

func lookupTarget(row masterdata.EntityMMission, conditionType model.MissionClearConditionType, resolved *targets) (*target, bool) {
	if row.MissionClearConditionOptionDetailGroupId != 0 {
		return resolved.lookupDetail(row.MissionClearConditionOptionDetailGroupId)
	}

	return resolved.lookup(conditionType, row.MissionClearConditionOptionGroupId)
}

func groupPossessions(rows []masterdata.EntityMCompleteMissionGroup) map[int32][]possession {
	byMission := make(map[int32][]possession)
	for _, row := range rows {
		byMission[row.MissionId] = append(byMission[row.MissionId], possession{
			possessionType: model.PossessionType(row.PossessionType),
			possessionId:   row.PossessionId,
		})
	}

	return byMission
}

func panelMask(panels []masterdata.EntityMCharacterBoardPanel) [4]uint32 {
	var mask [4]uint32
	for _, panel := range panels {
		index := (panel.SortOrder - 1) / 32
		if index < 0 || int(index) >= len(mask) {
			continue
		}
		mask[index] |= 1 << ((panel.SortOrder - 1) % 32)
	}

	return mask
}

func (c *Catalog) sortByUnlockDepth() {
	indexById := make(map[int32]int, len(c.missions))
	for i, m := range c.missions {
		indexById[m.id] = i
	}

	depths := make(map[int32]int, len(c.missions))
	visiting := make(map[int32]bool)

	var depthOf func(id int32) int
	depthOf = func(id int32) int {
		if depth, ok := depths[id]; ok {
			return depth
		}
		if visiting[id] {
			return 0
		}
		visiting[id] = true

		depth := 0
		m := c.missions[indexById[id]]
		if m.unlock.conditionType == model.MissionUnlockConditionTypeMissionClearById {
			if _, served := indexById[m.unlock.value]; served {
				depth = depthOf(m.unlock.value) + 1
			}
		}

		visiting[id] = false
		depths[id] = depth

		return depth
	}

	for _, m := range c.missions {
		depthOf(m.id)
	}

	sort.SliceStable(c.missions, func(i, j int) bool {
		if aggregate(&c.missions[i]) != aggregate(&c.missions[j]) {
			return aggregate(&c.missions[j])
		}

		return depthOf(c.missions[i].id) < depthOf(c.missions[j].id)
	})
}

func aggregate(m *servedMission) bool {
	return m.source.obtainFor != nil
}

func (c *Catalog) indexGroupMembers() {
	c.groupMembers = make(map[groupTerm][]int)
	for i := range c.missions {
		key := groupTerm{c.missions[i].groupId, c.missions[i].termId}
		c.groupMembers[key] = append(c.groupMembers[key], i)
	}
}
