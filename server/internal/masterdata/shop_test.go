package masterdata

import (
	"testing"
	"time"

	"lunar-tear/server/internal/model"
)

func TestShopLimitedStockResetBoundary(t *testing.T) {
	now := time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC).UnixMilli()
	dayStart := time.Date(2026, 5, 20, 8, 0, 0, 0, time.UTC).UnixMilli()
	monthStart := time.Date(2026, 5, 1, 8, 0, 0, 0, time.UTC).UnixMilli()
	weekStart := time.Date(2026, 5, 18, 8, 0, 0, 0, time.UTC).UnixMilli()

	tests := []struct {
		name  string
		stock ShopLimitedStock
		want  int64
		ok    bool
	}{
		{"daily", ShopLimitedStock{ResetType: model.AutoResetTypeDaily, ResetPeriod: 1}, dayStart, true},
		{"monthly", ShopLimitedStock{ResetType: model.AutoResetTypeMonthly, ResetPeriod: 1}, monthStart, true},
		{"daily every 7 is weekly", ShopLimitedStock{ResetType: model.AutoResetTypeDaily, ResetPeriod: 7}, weekStart, true},
		{"daily every 3", ShopLimitedStock{ResetType: model.AutoResetTypeDaily, ResetPeriod: 3}, 0, false},
		{"none", ShopLimitedStock{ResetType: model.AutoResetTypeNone}, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := tt.stock.ResetBoundary(now)
			if got != tt.want || ok != tt.ok {
				t.Errorf("ResetBoundary = (%d, %v), want (%d, %v)", got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestShopRefreshGemPrice(t *testing.T) {
	catalog := &ShopCatalog{ReplaceableGems: []EntityMShopReplaceableGem{
		{LineupUpdateCountLowerLimit: 3, NecessaryGem: 50},
		{LineupUpdateCountLowerLimit: 2, NecessaryGem: 30},
		{LineupUpdateCountLowerLimit: 1, NecessaryGem: 10},
	}}

	for count, want := range map[int32]int32{0: 0, 1: 10, 2: 30, 3: 50, 9: 50} {
		if got := catalog.RefreshGemPrice(count); got != want {
			t.Errorf("RefreshGemPrice(%d) = %d, want %d", count, got, want)
		}
	}
}

func TestShopLimitedStockExpired(t *testing.T) {
	now := time.Date(2026, 5, 20, 12, 0, 0, 0, time.UTC).UnixMilli()
	dayStart := time.Date(2026, 5, 20, 8, 0, 0, 0, time.UTC).UnixMilli()
	daily := ShopLimitedStock{ResetType: model.AutoResetTypeDaily, ResetPeriod: 1}

	tests := []struct {
		name    string
		stock   ShopLimitedStock
		bought  int32
		changed int64
		want    bool
	}{
		{"changed before the boundary", daily, 3, dayStart - 1, true},
		{"changed at the boundary", daily, 3, dayStart, false},
		{"nothing bought", daily, 0, dayStart - 1, false},
		{"no stated boundary", ShopLimitedStock{ResetType: model.AutoResetTypeNone}, 3, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.stock.Expired(tt.bought, tt.changed, now); got != tt.want {
				t.Errorf("Expired = %v, want %v", got, tt.want)
			}
		})
	}
}
