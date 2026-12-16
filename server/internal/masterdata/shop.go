package masterdata

import (
	"fmt"
	"sort"

	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/utils"
)

type ExchangeShopCell struct {
	SortOrder  int32
	ShopItemId int32
}

type ShopLimitedStock struct {
	MaxCount    int32
	ResetType   model.AutoResetType
	ResetPeriod int32
}

// The client only labels daily and monthly resets with their boundary. A daily
// reset spread over a week is the weekly one, which turns over on the game's
// week boundary; any other period has no stated boundary.
func (s ShopLimitedStock) ResetBoundary(nowMillis int64) (int64, bool) {
	if s.isWeekly() {
		return gametime.WeeklyVersion(nowMillis), true
	}
	if s.ResetPeriod != 1 {
		return 0, false
	}

	switch s.ResetType {
	case model.AutoResetTypeDaily:
		return gametime.StartOfDayMillisAt(nowMillis), true
	case model.AutoResetTypeMonthly:
		return gametime.StartOfMonthMillisAt(nowMillis), true
	}

	return 0, false
}

func (s ShopLimitedStock) Expired(boughtCount int32, lastChangedMillis, nowMillis int64) bool {
	if boughtCount == 0 {
		return false
	}

	boundary, ok := s.ResetBoundary(nowMillis)

	return ok && lastChangedMillis < boundary
}

func (s ShopLimitedStock) IsEnforced() bool {
	return s.ResetType == model.AutoResetTypeNone || s.ResetPeriod == 1 || s.isWeekly()
}

func (s ShopLimitedStock) isWeekly() bool {
	return s.ResetType == model.AutoResetTypeDaily && s.ResetPeriod == model.ShopWeeklyResetPeriodDays
}

type ShopCatalog struct {
	Items             map[int32]EntityMShopItem
	Contents          map[int32][]EntityMShopItemContentPossession
	Effects           map[int32][]EntityMShopItemContentEffect
	MaxStaminaMillis  map[int32]int32 // level -> max stamina in millis
	LimitedStock      map[int32]ShopLimitedStock
	ReplaceableGems   []EntityMShopReplaceableGem  // sorted by LineupUpdateCountLowerLimit descending
	ItemShopPool      []int32                      // shop item IDs for the replaceable item shop, sorted by cell sort order
	ExchangeShopCells map[int32][]ExchangeShopCell // shopId -> sorted cells for exchange shops
	GroupTypeByItem   map[int32]int32              // shop item id -> ShopGroupType, item shop and exchange shop items only
	MissionPacks      map[int32][]EntityMShopItemContentMission
}

func LoadShopCatalog() (*ShopCatalog, error) {
	items, err := utils.ReadTable[EntityMShopItem]("m_shop_item")
	if err != nil {
		return nil, fmt.Errorf("load shop item table: %w", err)
	}
	contents, err := utils.ReadTable[EntityMShopItemContentPossession]("m_shop_item_content_possession")
	if err != nil {
		return nil, fmt.Errorf("load shop content possession table: %w", err)
	}
	effects, err := utils.ReadTable[EntityMShopItemContentEffect]("m_shop_item_content_effect")
	if err != nil {
		return nil, fmt.Errorf("load shop content effect table: %w", err)
	}
	missionPacks, err := utils.ReadTable[EntityMShopItemContentMission]("m_shop_item_content_mission")
	if err != nil {
		return nil, fmt.Errorf("load shop content mission table: %w", err)
	}
	userLevels, err := utils.ReadTable[EntityMUserLevel]("m_user_level")
	if err != nil {
		return nil, fmt.Errorf("load user level table: %w", err)
	}
	stockRows, err := utils.ReadTable[EntityMShopItemLimitedStock]("m_shop_item_limited_stock")
	if err != nil {
		return nil, fmt.Errorf("load shop item limited stock table: %w", err)
	}

	catalog := &ShopCatalog{
		Items:            make(map[int32]EntityMShopItem, len(items)),
		Contents:         make(map[int32][]EntityMShopItemContentPossession, len(contents)),
		Effects:          make(map[int32][]EntityMShopItemContentEffect, len(effects)),
		MaxStaminaMillis: make(map[int32]int32, len(userLevels)),
		LimitedStock:     make(map[int32]ShopLimitedStock, len(stockRows)),
		MissionPacks:     make(map[int32][]EntityMShopItemContentMission, len(missionPacks)),
	}
	for _, row := range items {
		catalog.Items[row.ShopItemId] = row
	}
	for _, row := range contents {
		catalog.Contents[row.ShopItemId] = append(catalog.Contents[row.ShopItemId], row)
	}
	for _, row := range effects {
		catalog.Effects[row.ShopItemId] = append(catalog.Effects[row.ShopItemId], row)
	}
	for _, row := range missionPacks {
		catalog.MissionPacks[row.ShopItemId] = append(catalog.MissionPacks[row.ShopItemId], row)
	}
	for _, ul := range userLevels {
		catalog.MaxStaminaMillis[ul.UserLevel] = ul.MaxStamina * 1000
	}
	for _, row := range stockRows {
		catalog.LimitedStock[row.ShopItemLimitedStockId] = ShopLimitedStock{
			MaxCount:    row.MaxCount,
			ResetType:   model.AutoResetType(row.ShopItemAutoResetType),
			ResetPeriod: row.ShopItemAutoResetPeriod,
		}
	}

	catalog.ReplaceableGems, err = utils.ReadTable[EntityMShopReplaceableGem]("m_shop_replaceable_gem")
	if err != nil {
		return nil, fmt.Errorf("load shop replaceable gem table: %w", err)
	}
	sort.Slice(catalog.ReplaceableGems, func(i, j int) bool {
		return catalog.ReplaceableGems[i].LineupUpdateCountLowerLimit > catalog.ReplaceableGems[j].LineupUpdateCountLowerLimit
	})

	shops, err := utils.ReadTable[EntityMShop]("m_shop")
	if err != nil {
		return nil, fmt.Errorf("load shop table: %w", err)
	}
	cellGroups, err := utils.ReadTable[EntityMShopItemCellGroup]("m_shop_item_cell_group")
	if err != nil {
		return nil, fmt.Errorf("load shop item cell group table: %w", err)
	}
	cells, err := utils.ReadTable[EntityMShopItemCell]("m_shop_item_cell")
	if err != nil {
		return nil, fmt.Errorf("load shop item cell table: %w", err)
	}

	cellIdToItemId := make(map[int32]int32, len(cells))
	for _, c := range cells {
		cellIdToItemId[c.ShopItemCellId] = c.ShopItemId
	}

	cellGroupByCGId := make(map[int32][]EntityMShopItemCellGroup, len(cellGroups))
	for _, cg := range cellGroups {
		cellGroupByCGId[cg.ShopItemCellGroupId] = append(cellGroupByCGId[cg.ShopItemCellGroupId], cg)
	}

	catalog.ExchangeShopCells = make(map[int32][]ExchangeShopCell)
	catalog.GroupTypeByItem = make(map[int32]int32)
	for _, s := range shops {
		entries := cellGroupByCGId[s.ShopItemCellGroupId]
		if len(entries) == 0 {
			continue
		}

		switch s.ShopGroupType {
		case model.ShopGroupTypeItemShop:
			var poolCells []ExchangeShopCell
			for _, cg := range entries {
				if itemId, ok := cellIdToItemId[cg.ShopItemCellId]; ok {
					poolCells = append(poolCells, ExchangeShopCell{cg.SortOrder, itemId})
				}
			}
			sort.Slice(poolCells, func(i, j int) bool { return poolCells[i].SortOrder < poolCells[j].SortOrder })
			catalog.ItemShopPool = make([]int32, len(poolCells))
			for i, pc := range poolCells {
				catalog.ItemShopPool[i] = pc.ShopItemId
				catalog.GroupTypeByItem[pc.ShopItemId] = model.ShopGroupTypeItemShop
			}

		case model.ShopGroupTypePremiumShop:
			for _, cg := range entries {
				if itemId, ok := cellIdToItemId[cg.ShopItemCellId]; ok {
					catalog.GroupTypeByItem[itemId] = model.ShopGroupTypePremiumShop
				}
			}

		case model.ShopGroupTypeExchangeShop:
			var sc []ExchangeShopCell
			for _, cg := range entries {
				if itemId, ok := cellIdToItemId[cg.ShopItemCellId]; ok {
					sc = append(sc, ExchangeShopCell{cg.SortOrder, itemId})
				}
			}
			sort.Slice(sc, func(i, j int) bool { return sc[i].SortOrder < sc[j].SortOrder })
			catalog.ExchangeShopCells[s.ShopId] = sc
			for _, c := range sc {
				catalog.GroupTypeByItem[c.ShopItemId] = model.ShopGroupTypeExchangeShop
			}
		}
	}

	return catalog, nil
}

// Mirrors the client's price lookup: the row with the highest lower limit not
// above the stored update count, free when none applies.
func (c *ShopCatalog) RefreshGemPrice(lineupUpdateCount int32) int32 {
	for _, row := range c.ReplaceableGems {
		if row.LineupUpdateCountLowerLimit <= lineupUpdateCount {
			return row.NecessaryGem
		}
	}

	return 0
}
