package service

import (
	"context"
	"os"
	"reflect"
	"testing"

	pb "lunar-tear/server/gen/proto"
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/runtime"
	"lunar-tear/server/internal/store"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type costumeLimitBreakTestRepository struct {
	store.UserRepository
	user store.UserState
}

func (r *costumeLimitBreakTestRepository) UpdateUser(_ int64, mutate func(*store.UserState)) (store.UserState, error) {
	mutate(&r.user)
	return r.user, nil
}

func TestCostumeLimitBreakMaterials(t *testing.T) {
	const masterPath = "../../assets/release/20240404193219.bin.e"
	if _, err := os.Stat(masterPath); os.IsNotExist(err) {
		t.Skip("local master data asset is unavailable")
	}
	holder, err := runtime.NewHolder(masterPath)
	if err != nil {
		t.Fatal(err)
	}
	catalog := holder.Get().Costume
	goldID := holder.Get().GameConfig.ConsumableItemIdForGold

	const (
		costumeID   int32 = 10100
		specificID  int32 = 311027
		genericID   int32 = 311001
		goldCost    int32 = 25000
		initialGold int32 = 10000000
	)
	if _, ok := catalog.Costumes[costumeID]; !ok {
		t.Fatalf("costume %d missing from master data", costumeID)
	}
	const uuid = "costume"

	tests := []struct {
		name      string
		materials map[int32]int32
		wantCode  codes.Code
	}{
		{"mixed partial material options", map[int32]int32{specificID: 5, genericID: 5}, codes.FailedPrecondition},
		{"multiple full material options", map[int32]int32{specificID: 10, genericID: 10}, codes.FailedPrecondition},
		{"full option with another zero quantity", map[int32]int32{specificID: 10, genericID: 0}, codes.FailedPrecondition},
		{"specific material option", map[int32]int32{specificID: 10}, codes.OK},
		{"generic material option", map[int32]int32{genericID: 10}, codes.OK},
		{"insufficient quantity", map[int32]int32{specificID: 5}, codes.FailedPrecondition},
		{"excess quantity", map[int32]int32{genericID: 11}, codes.FailedPrecondition},
		{"ineligible material", map[int32]int32{1: 10}, codes.FailedPrecondition},
		{"empty materials", nil, codes.FailedPrecondition},
		{"zero quantity", map[int32]int32{specificID: 0}, codes.FailedPrecondition},
		{"negative quantity", map[int32]int32{specificID: -10}, codes.FailedPrecondition},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &costumeLimitBreakTestRepository{}
			repo.user.EnsureMaps()
			repo.user.Costumes[uuid] = store.CostumeState{UserCostumeUuid: uuid, CostumeId: costumeID, Level: 1}
			repo.user.ConsumableItems[goldID] = initialGold
			repo.user.Materials[specificID] = 20
			repo.user.Materials[genericID] = 20
			for id := range tt.materials {
				repo.user.Materials[id] = 20
			}
			before := store.CloneUserState(repo.user)
			service := NewCostumeServiceServer(repo, nil, holder)
			_, err := service.LimitBreak(context.Background(), &pb.LimitBreakRequest{UserCostumeUuid: uuid, Materials: tt.materials})
			if status.Code(err) != tt.wantCode {
				t.Errorf("status = %v, want %v", err, tt.wantCode)
			}
			if tt.wantCode != codes.OK {
				if !reflect.DeepEqual(store.CloneUserState(repo.user), before) {
					t.Errorf("rejected request mutated costume=%+v, materials=%v, gold=%d, history=%v", repo.user.Costumes[uuid], repo.user.Materials, repo.user.ConsumableItems[goldID], repo.user.PlayHistory)
				}
				return
			}
			if got := repo.user.Costumes[uuid].LimitBreakCount; got != 1 {
				t.Errorf("limit break count = %d, want 1", got)
			}
			if got := repo.user.ConsumableItems[goldID]; got != initialGold-goldCost {
				t.Errorf("gold remaining = %d, want %d", got, initialGold-goldCost)
			}
			for id, owned := range before.Materials {
				if got := repo.user.Materials[id]; got != owned-tt.materials[id] {
					t.Errorf("material %d remaining = %d, want %d", id, got, owned-tt.materials[id])
				}
			}
			if got := repo.user.PlayHistory[model.PlayHistoryTypeCharactersAscended]; got != 1 {
				t.Errorf("ascension history = %d, want 1", got)
			}
		})
	}
}

func TestCostumeLimitBreakMaterialRowCounts(t *testing.T) {
	catalog := masterdata.CostumeCatalog{
		LimitBreakRarityGroupByRarity: map[int32]int32{4: 1},
		LimitBreakMaterialsByRarityGroup: map[int32][]masterdata.EntityMCostumeLimitBreakMaterialRarityGroup{
			1: {{MaterialId: 311001, Count: 5}},
		},
		LimitBreakMaterialsByGroup: map[int32][]masterdata.EntityMCostumeLimitBreakMaterialGroup{
			2: {{MaterialId: 311027, Count: 10}},
		},
	}
	costume := masterdata.EntityMCostume{RarityType: 4, CostumeLimitBreakMaterialGroupId: 2}
	for _, tt := range []struct {
		materialID int32
		count      int32
		want       bool
	}{
		{311001, 5, true},
		{311001, 10, false},
		{311027, 10, true},
		{311027, 5, false},
	} {
		if got := catalog.MatchesLimitBreakMaterial(costume, tt.materialID, tt.count); got != tt.want {
			t.Errorf("material %d, count %d: got %v, want %v", tt.materialID, tt.count, got, tt.want)
		}
	}
}
