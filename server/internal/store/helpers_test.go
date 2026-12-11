package store

import (
	"errors"
	"testing"

	"lunar-tear/server/internal/model"
)

func TestDeductPriceNeverGoesNegative(t *testing.T) {
	user := &UserState{
		ConsumableItems: map[int32]int32{1: 50},
		Gem:             UserGemState{FreeGem: 100, PaidGem: 20},
	}

	if err := DeductPrice(user, model.PriceTypeConsumableItem, 1, 51); err == nil || user.ConsumableItems[1] != 50 {
		t.Errorf("consumable overdraw: err=%v balance=%d", err, user.ConsumableItems[1])
	}
	if err := DeductPrice(user, model.PriceTypeGem, 0, 121); !errors.Is(err, ErrNotEnoughGem) || user.Gem.FreeGem != 100 || user.Gem.PaidGem != 20 {
		t.Errorf("gem overdraw: err=%v gem=%+v", err, user.Gem)
	}
	if err := DeductPrice(user, model.PriceTypeGem, 0, -5); err == nil || user.Gem.FreeGem != 100 {
		t.Errorf("negative price accepted: err=%v gem=%+v", err, user.Gem)
	}

	if err := DeductPrice(user, model.PriceTypeGem, 0, 110); err != nil || user.Gem.FreeGem != 0 || user.Gem.PaidGem != 10 {
		t.Errorf("gem spend: err=%v gem=%+v", err, user.Gem)
	}
}

func TestDeductPossessionChecksBalance(t *testing.T) {
	user := &UserState{Materials: map[int32]int32{7: 3}}

	if err := DeductPossession(user, model.PossessionTypeMaterial, 7, 4); err == nil || user.Materials[7] != 3 {
		t.Errorf("material overdraw: err=%v balance=%d", err, user.Materials[7])
	}
	if err := DeductPossession(user, model.PossessionTypeMaterial, 7, 3); err != nil {
		t.Errorf("exact spend: %v", err)
	}
	if _, left := user.Materials[7]; left {
		t.Errorf("empty material row kept")
	}
}
