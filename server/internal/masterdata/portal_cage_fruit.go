package masterdata

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"slices"
	"time"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
	"lunar-tear/server/internal/utils"
)

// Master data has no table for what a fruit gives: the list is from the gamerch wiki, the equal odds are made up.
//
//go:embed portal_cage_fruit_drops.json
var portalCageFruitDropsJSON []byte

type FruitDrop struct {
	PossessionType model.PossessionType `json:"possessionType"`
	PossessionId   int32                `json:"possessionId"`
	Count          int32                `json:"count"`
}

type PortalCageFruit struct {
	Drops           []FruitDrop
	MaxStock        int32
	IntervalMinutes int32
}

func LoadPortalCageFruit() (*PortalCageFruit, error) {
	var drops []FruitDrop
	if err := json.Unmarshal(portalCageFruitDropsJSON, &drops); err != nil {
		return nil, fmt.Errorf("parse portal cage fruit drops: %w", err)
	}

	gimmicks, err := utils.ReadTable[EntityMGimmick]("m_gimmick")
	if err != nil {
		return nil, fmt.Errorf("load gimmick table: %w", err)
	}
	intervals, err := utils.ReadTable[EntityMGimmickInterval]("m_gimmick_interval")
	if err != nil {
		return nil, fmt.Errorf("load gimmick interval table: %w", err)
	}

	intervalByGimmick := make(map[int32]EntityMGimmickInterval, len(intervals))
	for _, row := range intervals {
		intervalByGimmick[row.GimmickId] = row
	}

	var fruitGimmickIds []int32
	for _, g := range gimmicks {
		if model.GimmickType(g.GimmickType) != model.GimmickTypeMapOnlyCageIntervalDrop {
			continue
		}
		if _, ok := intervalByGimmick[g.GimmickId]; ok {
			fruitGimmickIds = append(fruitGimmickIds, g.GimmickId)
		}
	}
	if len(fruitGimmickIds) == 0 {
		return nil, fmt.Errorf("no map-only interval drop gimmick with an interval row")
	}
	slices.Sort(fruitGimmickIds)

	row := intervalByGimmick[fruitGimmickIds[0]]
	log.Printf("portal cage fruit loaded: gimmick %d, max %d, interval %d min, %d drops",
		row.GimmickId, row.MaxValue, row.IntervalValue, len(drops))
	return &PortalCageFruit{Drops: drops, MaxStock: row.MaxValue, IntervalMinutes: row.IntervalValue}, nil
}

func FruitStock(nowMillis, startMillis int64, intervalMinutes, maxStock int32) int32 {
	if intervalMinutes <= 0 || nowMillis <= startMillis {
		return 0
	}
	interval := time.Duration(intervalMinutes) * time.Minute
	elapsed := time.Duration(nowMillis-startMillis) * time.Millisecond

	return int32(min(int64(maxStock), int64(elapsed/interval)))
}

func (f *PortalCageFruit) StartMillis(status store.PortalCageStatusState, registerMillis int64) int64 {
	if status.DropItemStartDatetime != 0 {
		return status.DropItemStartDatetime
	}

	return registerMillis
}

func (f *PortalCageFruit) Stock(user store.UserState, nowMillis int64) int32 {
	return FruitStock(nowMillis, f.StartMillis(user.PortalCageStatus, user.RegisterDatetime), f.IntervalMinutes, f.MaxStock)
}

func (f *PortalCageFruit) Pick(stock int32, intn func(int) int) []FruitDrop {
	if len(f.Drops) == 0 {
		return nil
	}

	picks := make([]FruitDrop, 0, stock)
	for range stock {
		picks = append(picks, f.Drops[intn(len(f.Drops))])
	}

	return picks
}
