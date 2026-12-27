package service

import (
	"math"
	"testing"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/questflow"
	"lunar-tear/server/internal/runtime"
	"lunar-tear/server/internal/store"
)

func TestGrantShopContentsCostumeDuplicates(t *testing.T) {
	const shopItemID, costumeID, weaponID, stoneID, bookID = 823701, 35036, 350691, 313261, 311271
	const costumeUUID = "owned-costume"
	const nowMillis = 1700000000000
	const weaponLimit = 2

	tests := []struct {
		name            string
		quantity        int32
		costumesPerPack int32
		owned           bool
		bookBalance     int32
		wantStones      int32
		wantBooks       int32
		wantWeapons     int
		wantOverflow    int32
	}{
		{name: "first costume", quantity: 1, costumesPerPack: 1, wantWeapons: 1},
		{name: "owned costume at awakening 3", quantity: 1, costumesPerPack: 1, owned: true, wantStones: 1, wantBooks: 10, wantWeapons: 1},
		{name: "first costume with extra copies", quantity: 2, costumesPerPack: 2, wantStones: 3, wantBooks: 30, wantWeapons: 2},
		{name: "owned costume with weapon overflow", quantity: 3, costumesPerPack: 1, owned: true, wantStones: 3, wantBooks: 30, wantWeapons: 2, wantOverflow: 1},
		{name: "book count saturates", quantity: 1, costumesPerPack: math.MaxInt32, owned: true, bookBalance: 5, wantStones: math.MaxInt32, wantBooks: math.MaxInt32, wantWeapons: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cat := &runtime.Catalogs{
				Shop: &masterdata.ShopCatalog{
					Contents: map[int32][]masterdata.EntityMShopItemContentPossession{
						shopItemID: {
							{PossessionType: int32(model.PossessionTypeCostume), PossessionId: costumeID, Count: tt.costumesPerPack},
							{PossessionType: int32(model.PossessionTypeWeapon), PossessionId: weaponID, Count: 1},
						},
					},
					GroupTypeByItem: map[int32]int32{shopItemID: model.ShopGroupTypePremiumShop},
				},
				GameConfig:   &masterdata.GameConfig{PossessionCountLimitWeapon: weaponLimit},
				QuestHandler: &questflow.QuestHandler{Granter: &store.PossessionGranter{}},
				DupExchange: map[int32][]model.DupExchangeEntry{
					costumeID: {
						{PossessionType: int32(model.PossessionTypeMaterial), PossessionId: bookID, Count: 10},
						{PossessionType: int32(model.PossessionTypeMaterial), PossessionId: stoneID, Count: 1},
					},
				},
			}
			user := &store.UserState{}
			user.EnsureMaps()
			if tt.owned {
				user.Costumes[costumeUUID] = store.CostumeState{
					UserCostumeUuid: costumeUUID, CostumeId: costumeID, Level: 90, AwakenCount: 3,
				}
			}
			user.Materials[bookID] = tt.bookBalance

			overflow := grantShopContents(cat, user, shopItemID, tt.quantity, nowMillis)

			if len(user.Costumes) != 1 || !store.HasPossession(user, model.PossessionTypeCostume, costumeID, 1) {
				t.Errorf("costumes = %v, want one costume %d", user.Costumes, costumeID)
			}
			if tt.owned && (user.Costumes[costumeUUID].AwakenCount != 3 || user.Costumes[costumeUUID].Level != 90) {
				t.Errorf("owned costume changed: %+v", user.Costumes[costumeUUID])
			}
			if got := user.Materials[stoneID]; got != tt.wantStones {
				t.Errorf("awakening stones = %d, want %d", got, tt.wantStones)
			}
			if got := user.Materials[bookID]; got != tt.wantBooks {
				t.Errorf("books = %d, want %d", got, tt.wantBooks)
			}
			if len(user.Weapons) != tt.wantWeapons || !store.HasPossession(user, model.PossessionTypeWeapon, weaponID, int32(tt.wantWeapons)) {
				t.Errorf("weapons = %v, want %d copies of weapon %d", user.Weapons, tt.wantWeapons, weaponID)
			}

			if got := len(user.Gifts.NotReceived); got != int(tt.wantOverflow) {
				t.Errorf("overflow gifts = %d, want %d", got, tt.wantOverflow)
			}
			if tt.wantOverflow == 0 {
				if len(overflow) != 0 {
					t.Errorf("overflow = %v, want none", overflow)
				}
				return
			}
			if len(overflow) != 1 || overflow[0].PossessionType != int32(model.PossessionTypeWeapon) ||
				overflow[0].PossessionId != weaponID || overflow[0].Count != tt.wantOverflow {
				t.Errorf("overflow = %v, want %d copies of weapon %d", overflow, tt.wantOverflow, weaponID)
			}
		})
	}
}

func TestGrantShopContentsCompanionDuplicates(t *testing.T) {
	const shopItemID, companionID, enhancedID, skipTicketID = 609703, 36, 101, 2003
	const companionUUID = "owned-companion"
	const nowMillis = 1700000000000
	const enhancedLevel = 50
	const initialTickets = 7

	tests := []struct {
		name            string
		possessionType  model.PossessionType
		possessionID    int32
		quantity        int32
		copiesPerPack   int32
		owned           bool
		wantLevel       int32
		wantMoreTickets int32
	}{
		{"first companion", model.PossessionTypeCompanion, companionID, 1, 1, false, 1, 0},
		{"owned companion", model.PossessionTypeCompanion, companionID, 1, 1, true, 20, 50},
		{"first companion with extra copies", model.PossessionTypeCompanion, companionID, 2, 2, false, 1, 150},
		{"first enhanced companion with extra copies", model.PossessionTypeCompanionEnhanced, enhancedID, 2, 1, false, enhancedLevel, 50},
		{"owned base companion with enhanced purchase", model.PossessionTypeCompanionEnhanced, enhancedID, 3, 1, true, 20, 150},
		{"owned companion with unknown enhanced template", model.PossessionTypeCompanionEnhanced, companionID, 1, 1, true, 20, 50},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cat := &runtime.Catalogs{
				Shop: &masterdata.ShopCatalog{
					Contents: map[int32][]masterdata.EntityMShopItemContentPossession{
						shopItemID: {{PossessionType: int32(tt.possessionType), PossessionId: tt.possessionID, Count: tt.copiesPerPack}},
					},
				},
				QuestHandler: &questflow.QuestHandler{Granter: &store.PossessionGranter{
					CompanionEnhancedById: map[int32]store.CompanionEnhancedRef{
						enhancedID: {CompanionId: companionID, Level: enhancedLevel},
					},
				}},
				CompanionDupExchange: map[int32][]model.DupExchangeEntry{
					companionID: {{PossessionType: int32(model.PossessionTypeConsumableItem), PossessionId: skipTicketID, Count: 50}},
				},
			}
			user := &store.UserState{}
			user.EnsureMaps()
			user.ConsumableItems[skipTicketID] = initialTickets
			if tt.owned {
				user.Companions[companionUUID] = store.CompanionState{
					UserCompanionUuid: companionUUID, CompanionId: companionID, Level: 20,
				}
			}

			if overflow := grantShopContents(cat, user, shopItemID, tt.quantity, nowMillis); len(overflow) != 0 {
				t.Errorf("overflow = %v, want none", overflow)
			}

			if len(user.Companions) != 1 {
				t.Fatalf("companions = %v, want one companion", user.Companions)
			}
			for uuid, companion := range user.Companions {
				if companion.CompanionId != companionID || companion.Level != tt.wantLevel || (tt.owned && uuid != companionUUID) {
					t.Errorf("companion = %+v, want companion %d at level %d", companion, companionID, tt.wantLevel)
				}
			}
			if got, want := user.ConsumableItems[skipTicketID], initialTickets+tt.wantMoreTickets; got != want {
				t.Errorf("skip tickets = %d, want %d", got, want)
			}
		})
	}
}
