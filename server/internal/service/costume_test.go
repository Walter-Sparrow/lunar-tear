package service

import (
	"maps"
	"testing"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/store"
)

func TestPayCostumeAwakenCostSelectedMaterial(t *testing.T) {
	// Costume 31025 can awaken using its own stone or a Rainbow Awakening Stone.
	const specific, rainbow, goldId, goldCost int32 = 313194, 313202, 1, 100000
	allowed := []masterdata.EntityMCostumeAwakenMaterialGroup{
		{MaterialId: specific, Count: 1},
		{MaterialId: rainbow, Count: 1},
	}
	tests := []struct {
		name      string
		requested int32
		materials map[int32]int32
		remaining map[int32]int32
	}{
		{"specific only owned", specific, map[int32]int32{specific: 1}, map[int32]int32{}},
		{"rainbow only owned", rainbow, map[int32]int32{rainbow: 1}, map[int32]int32{}},
		{"specific selected", specific, map[int32]int32{specific: 2, rainbow: 4}, map[int32]int32{specific: 1, rainbow: 4}},
		{"rainbow selected", rainbow, map[int32]int32{specific: 2, rainbow: 4}, map[int32]int32{specific: 2, rainbow: 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := &store.UserState{Materials: tt.materials, ConsumableItems: map[int32]int32{goldId: goldCost}}
			if !payCostumeAwakenCost(user, map[int32]int32{tt.requested: 1}, allowed, goldId, goldCost) {
				t.Fatal("awakening cost rejected")
			}
			if !maps.Equal(user.Materials, tt.remaining) || user.ConsumableItems[goldId] != 0 {
				t.Errorf("remaining materials = %v, gold = %d; want %v, 0", user.Materials, user.ConsumableItems[goldId], tt.remaining)
			}
		})
	}
}

func TestPayCostumeAwakenCostRejectsWithoutPayment(t *testing.T) {
	const specific, rainbow, unknown, goldId, goldCost int32 = 313194, 313202, 10, 1, 100000
	allowed := []masterdata.EntityMCostumeAwakenMaterialGroup{
		{MaterialId: specific, Count: 1},
		{MaterialId: rainbow, Count: 1},
	}
	tests := []struct {
		name      string
		requested map[int32]int32
		materials map[int32]int32
		gold      int32
	}{
		{"nil", nil, map[int32]int32{specific: 2, rainbow: 2}, goldCost},
		{"empty", map[int32]int32{}, map[int32]int32{specific: 2, rainbow: 2}, goldCost},
		{"both choices", map[int32]int32{specific: 1, rainbow: 1}, map[int32]int32{specific: 2, rainbow: 2}, goldCost},
		{"zero other choice", map[int32]int32{specific: 1, rainbow: 0}, map[int32]int32{specific: 2, rainbow: 2}, goldCost},
		{"zero unknown", map[int32]int32{specific: 1, unknown: 0}, map[int32]int32{specific: 2}, goldCost},
		{"extra unknown", map[int32]int32{specific: 1, unknown: 1}, map[int32]int32{specific: 2, unknown: 2}, goldCost},
		{"unknown", map[int32]int32{unknown: 1}, map[int32]int32{unknown: 2}, goldCost},
		{"zero count", map[int32]int32{rainbow: 0}, map[int32]int32{rainbow: 2}, goldCost},
		{"negative count", map[int32]int32{rainbow: -1}, map[int32]int32{rainbow: 2}, goldCost},
		{"wrong count", map[int32]int32{specific: 2}, map[int32]int32{specific: 2}, goldCost},
		{"insufficient material", map[int32]int32{specific: 1}, map[int32]int32{rainbow: 2}, goldCost},
		{"insufficient gold", map[int32]int32{rainbow: 1}, map[int32]int32{rainbow: 2}, goldCost - 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := &store.UserState{Materials: maps.Clone(tt.materials), ConsumableItems: map[int32]int32{goldId: tt.gold}}
			if payCostumeAwakenCost(user, tt.requested, allowed, goldId, goldCost) {
				t.Fatal("invalid awakening cost accepted")
			}
			if !maps.Equal(user.Materials, tt.materials) || user.ConsumableItems[goldId] != tt.gold {
				t.Errorf("rejected payment changed inventory: materials = %v, gold = %d", user.Materials, user.ConsumableItems[goldId])
			}
		})
	}
}

func TestPayCostumeAwakenCostUsesMasterQuantity(t *testing.T) {
	const materialId, goldId int32 = 20, 1
	allowed := []masterdata.EntityMCostumeAwakenMaterialGroup{{MaterialId: materialId, Count: 3}}
	user := &store.UserState{Materials: map[int32]int32{materialId: 4}, ConsumableItems: map[int32]int32{goldId: 100}}
	if payCostumeAwakenCost(user, map[int32]int32{materialId: 2}, allowed, goldId, 100) {
		t.Fatal("accepted fewer materials than the master quantity")
	}
	if !payCostumeAwakenCost(user, map[int32]int32{materialId: 3}, allowed, goldId, 100) {
		t.Fatal("rejected the master quantity")
	}
	if user.Materials[materialId] != 1 || user.ConsumableItems[goldId] != 0 {
		t.Errorf("remaining materials = %v, gold = %d; want one material, zero gold", user.Materials, user.ConsumableItems[goldId])
	}
}
