package service

import (
	"context"
	"os"
	"reflect"
	"testing"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/runtime"
	"lunar-tear/server/internal/store"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type weaponTestRepository struct {
	store.UserRepository
	user store.UserState
}

func (r *weaponTestRepository) UpdateUser(_ int64, mutate func(*store.UserState)) (store.UserState, error) {
	mutate(&r.user)
	return r.user, nil
}

func loadWeaponTestHolder(t *testing.T) *runtime.Holder {
	t.Helper()
	const masterPath = "../../assets/release/20240404193219.bin.e"
	if _, err := os.Stat(masterPath); os.IsNotExist(err) {
		t.Skip("local master data asset is unavailable")
	}
	holder, err := runtime.NewHolder(masterPath)
	if err != nil {
		t.Fatal(err)
	}
	return holder
}

func TestWeaponLimitBreakByMaterial(t *testing.T) {
	holder := loadWeaponTestHolder(t)
	config := holder.Get().GameConfig
	catalog := holder.Get().Weapon
	goldID := config.ConsumableItemIdForGold
	const initialGold = 10000000
	const uuid = "weapon"

	tests := []struct {
		name            string
		weaponID        int32
		materials       map[int32]int32
		wantAdded       int32
		limitBreakCount int32
		startingGold    int32
		ownedMaterial   int32
		wantGold        int32
	}{
		{"ineligible owned material", 100001, map[int32]int32{312003: 1}, 0, 0, initialGold, 100, 0},
		{"valid rarity material", 100001, map[int32]int32{312001: 1}, 1, 0, initialGold, 100, 25000},
		{"doubled rarity material", 100001, map[int32]int32{312001: 2}, 0, 0, initialGold, 100, 0},
		{"valid seed rarity material after evolution", 100002, map[int32]int32{312001: 1}, 1, 0, initialGold, 100, 25000},
		{"wrong evolved rarity material", 100002, map[int32]int32{312002: 1}, 0, 0, initialGold, 100, 0},
		{"valid specific rarity substitute", 210022, map[int32]int32{312002: 1}, 1, 0, initialGold, 100, 25000},
		{"valid specific alternative", 210022, map[int32]int32{312011: 1}, 1, 0, initialGold, 100, 25000},
		{"multiple specific alternatives", 210022, map[int32]int32{312002: 1, 312011: 1}, 0, 0, initialGold, 100, 0},
		{"specific excludes generic evolved rarity", 210022, map[int32]int32{312003: 1}, 0, 0, initialGold, 100, 0},
		{"incomplete specific material cost", 500011, map[int32]int32{312201: 1}, 0, 0, initialGold, 100, 0},
		{"valid specific material cost", 500011, map[int32]int32{312201: 10}, 1, 0, initialGold, 100, 2500000},
		{"no materials", 100001, nil, 0, 0, initialGold, 100, 0},
		{"zero count", 100001, map[int32]int32{312001: 0}, 0, 0, initialGold, 100, 0},
		{"negative count", 100001, map[int32]int32{312001: -1}, 0, 0, initialGold, 100, 0},
		{"insufficient gold", 500011, map[int32]int32{312201: 10}, 0, 0, 2499999, 100, 0},
		{"insufficient materials", 500011, map[int32]int32{312201: 10}, 0, 0, initialGold, 9, 0},
		{"last limit break", 500011, map[int32]int32{312201: 10}, 1, config.WeaponLimitBreakAvailableCount - 1, initialGold, 100, 2500000},
		{"already maxed", 100001, map[int32]int32{312001: 1}, 0, config.WeaponLimitBreakAvailableCount, initialGold, 100, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, ok := catalog.Weapons[tt.weaponID]; !ok {
				t.Fatalf("weapon %d missing from master data", tt.weaponID)
			}
			repo := &weaponTestRepository{}
			repo.user.EnsureMaps()
			repo.user.Weapons[uuid] = store.WeaponState{UserWeaponUuid: uuid, WeaponId: tt.weaponID, Level: 1, LimitBreakCount: tt.limitBreakCount}
			repo.user.WeaponNotes[tt.weaponID] = store.WeaponNoteState{WeaponId: tt.weaponID, MaxLevel: 1, MaxLimitBreakCount: tt.limitBreakCount}
			repo.user.ConsumableItems[goldID] = tt.startingGold
			for id := range tt.materials {
				repo.user.Materials[id] = tt.ownedMaterial
			}
			before := store.CloneUserState(repo.user)
			service := NewWeaponServiceServer(repo, nil, holder)
			_, err := service.LimitBreakByMaterial(context.Background(), &pb.LimitBreakByMaterialRequest{UserWeaponUuid: uuid, Materials: tt.materials})
			if tt.wantAdded == 0 {
				wantCode := codes.FailedPrecondition
				if tt.limitBreakCount == config.WeaponLimitBreakAvailableCount {
					wantCode = codes.OK
				}
				if status.Code(err) != wantCode {
					t.Errorf("expected rejection, got %v (limit break count %d)", err, repo.user.Weapons[uuid].LimitBreakCount)
				}
				if !reflect.DeepEqual(store.CloneUserState(repo.user), before) {
					t.Errorf("rejected request mutated state: weapon=%+v, materials=%v, gold=%d, history=%v", repo.user.Weapons[uuid], repo.user.Materials, repo.user.ConsumableItems[goldID], repo.user.PlayHistory)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := repo.user.Weapons[uuid].LimitBreakCount; got != tt.limitBreakCount+tt.wantAdded {
				t.Errorf("limit break count = %d, want %d", got, tt.limitBreakCount+tt.wantAdded)
			}
			if got := repo.user.WeaponNotes[tt.weaponID].MaxLimitBreakCount; got != tt.limitBreakCount+tt.wantAdded {
				t.Errorf("note max limit break count = %d, want %d", got, tt.limitBreakCount+tt.wantAdded)
			}
			if got := repo.user.ConsumableItems[goldID]; got != tt.startingGold-tt.wantGold {
				t.Errorf("gold = %d, want %d", got, tt.startingGold-tt.wantGold)
			}
			for id, count := range tt.materials {
				if got := repo.user.Materials[id]; got != before.Materials[id]-count {
					t.Errorf("remaining material %d = %d, want %d", id, got, before.Materials[id]-count)
				}
			}
			if got := repo.user.PlayHistory[model.PlayHistoryTypeWeaponsAscended]; got != 1 {
				t.Errorf("ascension history = %d, want 1", got)
			}
		})
	}
}

func TestWeaponLimitBreakByWeapon(t *testing.T) {
	holder := loadWeaponTestHolder(t)
	config := holder.Get().GameConfig
	goldID := config.ConsumableItemIdForGold
	catalog := holder.Get().Weapon
	const weaponID int32 = 100001
	const uuid = "target"
	const initialGold = 10000000

	tests := []struct {
		name          string
		materials     []string
		wantConsumed  []string
		wantCode      codes.Code
		startingCount int32
		startingGold  int32
	}{
		{"valid same weapon", []string{"same"}, []string{"same"}, codes.OK, 0, initialGold},
		{"valid evolved variant", []string{"evolved"}, []string{"evolved"}, codes.OK, 0, initialGold},
		{"wrong evolution group", []string{"unrelated"}, nil, codes.FailedPrecondition, 0, initialGold},
		{"mixed valid and invalid", []string{"evolved", "unrelated"}, nil, codes.FailedPrecondition, 0, initialGold},
		{"self and valid", []string{"same", uuid}, nil, codes.FailedPrecondition, 0, initialGold},
		{"valid multiple copies", []string{"same", "evolved"}, []string{"same", "evolved"}, codes.OK, 0, initialGold},
		{"duplicate material UUID", []string{"same", "same"}, nil, codes.FailedPrecondition, 0, initialGold},
		{"missing UUID", []string{"same", "missing"}, nil, codes.FailedPrecondition, 0, initialGold},
		{"empty list", nil, nil, codes.FailedPrecondition, 0, initialGold},
		{"insufficient gold", []string{"same"}, nil, codes.FailedPrecondition, 0, 0},
		{"preserves cap", []string{"same", "evolved"}, []string{"same"}, codes.OK, config.WeaponLimitBreakAvailableCount - 1, initialGold},
		{"invalid beyond cap", []string{"same", "unrelated"}, nil, codes.FailedPrecondition, config.WeaponLimitBreakAvailableCount - 1, initialGold},
		{"already maxed", []string{"same"}, nil, codes.OK, config.WeaponLimitBreakAvailableCount, initialGold},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &weaponTestRepository{}
			repo.user.EnsureMaps()
			for key, id := range map[string]int32{uuid: weaponID, "same": weaponID, "evolved": 100002, "unrelated": 100011} {
				repo.user.Weapons[key] = store.WeaponState{UserWeaponUuid: key, WeaponId: id, Level: 1}
				repo.user.WeaponSkills[key] = []store.WeaponSkillState{{UserWeaponUuid: key, SlotNumber: 1, Level: 1}}
				repo.user.WeaponAbilities[key] = []store.WeaponAbilityState{{UserWeaponUuid: key, SlotNumber: 1, Level: 1}}
				repo.user.WeaponAwakens[key] = store.WeaponAwakenState{UserWeaponUuid: key}
			}
			target := repo.user.Weapons[uuid]
			target.LimitBreakCount = tt.startingCount
			repo.user.Weapons[uuid] = target
			repo.user.WeaponNotes[weaponID] = store.WeaponNoteState{WeaponId: weaponID, MaxLevel: 1, MaxLimitBreakCount: tt.startingCount}
			repo.user.ConsumableItems[goldID] = tt.startingGold
			before := store.CloneUserState(repo.user)
			service := NewWeaponServiceServer(repo, nil, holder)
			_, err := service.LimitBreakByWeapon(context.Background(), &pb.LimitBreakByWeaponRequest{UserWeaponUuid: uuid, MaterialUserWeaponUuids: tt.materials})
			if status.Code(err) != tt.wantCode {
				t.Errorf("status = %v, want %v", err, tt.wantCode)
			}
			if len(tt.wantConsumed) == 0 {
				if !reflect.DeepEqual(before, store.CloneUserState(repo.user)) {
					t.Errorf("rejected request mutated weapons=%v, gold=%d, history=%v", repo.user.Weapons, repo.user.ConsumableItems[goldID], repo.user.PlayHistory)
				}
				return
			}
			wantAdded := int32(len(tt.wantConsumed))
			if got := repo.user.Weapons[uuid].LimitBreakCount; got != tt.startingCount+wantAdded {
				t.Errorf("limit break count = %d, want %d", got, tt.startingCount+wantAdded)
			}
			if got := repo.user.WeaponNotes[weaponID].MaxLimitBreakCount; got != tt.startingCount+wantAdded {
				t.Errorf("note max limit break count = %d, want %d", got, tt.startingCount+wantAdded)
			}
			wantItems := before.ConsumableItems
			wantItems[goldID] -= catalog.LimitBreakCostByWeaponByEnhanceId[catalog.Weapons[weaponID].WeaponSpecificEnhanceId].Evaluate(wantAdded)
			for _, key := range tt.wantConsumed {
				for itemID, count := range catalog.MedalsByWeaponId[before.Weapons[key].WeaponId] {
					wantItems[itemID] += count
				}
				delete(before.Weapons, key)
				delete(before.WeaponSkills, key)
				delete(before.WeaponAbilities, key)
				delete(before.WeaponAwakens, key)
			}
			delete(before.Weapons, uuid)
			actualWeapons := store.CloneUserState(repo.user).Weapons
			delete(actualWeapons, uuid)
			if !reflect.DeepEqual(actualWeapons, before.Weapons) || !reflect.DeepEqual(repo.user.WeaponSkills, before.WeaponSkills) ||
				!reflect.DeepEqual(repo.user.WeaponAbilities, before.WeaponAbilities) || !reflect.DeepEqual(repo.user.WeaponAwakens, before.WeaponAwakens) {
				t.Error("unexpected weapon inventory or component changes")
			}
			if !reflect.DeepEqual(repo.user.ConsumableItems, wantItems) {
				t.Errorf("consumable items = %v, want %v", repo.user.ConsumableItems, wantItems)
			}
			if got := repo.user.PlayHistory[model.PlayHistoryTypeWeaponsAscended]; got != 1 {
				t.Errorf("ascension history = %d, want 1", got)
			}
		})
	}
}
