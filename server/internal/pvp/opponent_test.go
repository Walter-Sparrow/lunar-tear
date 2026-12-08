package pvp

import (
	"testing"

	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

func TestDefenseDeckChoice(t *testing.T) {
	deckKey := func(number int32) store.DeckKey {
		return store.DeckKey{DeckType: model.DeckTypePvp, UserDeckNumber: number}
	}

	tests := []struct {
		name   string
		chosen int32
		decks  map[int32]bool
		want   int32
	}{
		{"the chosen deck is usable", 3, map[int32]bool{1: true, 3: true}, 3},
		{"the chosen deck is unusable, deck 1 is used", 3, map[int32]bool{1: true, 3: false}, 1},
		{"only a higher-numbered deck is usable", 0, map[int32]bool{1: false, 4: true, 3: true}, 3},
		{"no usable deck", 2, map[int32]bool{1: false, 2: false}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user := store.UserState{}
			user.EnsureMaps()
			user.Decks = map[store.DeckKey]store.DeckState{}
			user.PvpDefenseDeck.UserDeckNumber = tt.chosen

			for number, usable := range tt.decks {
				uuid := string(rune('a' + number))
				user.DeckCharacters[uuid] = store.DeckCharacterState{UserCostumeUuid: uuid, MainUserWeaponUuid: uuid}
				user.Costumes[uuid] = store.CostumeState{UserCostumeUuid: uuid}
				if usable {
					user.Weapons[uuid] = store.WeaponState{UserWeaponUuid: uuid}
				}
				user.Decks[deckKey(number)] = store.DeckState{DeckType: model.DeckTypePvp, UserDeckNumber: number, UserDeckCharacterUuid01: uuid}
			}

			key, ok := DefenseDeck(user)
			if ok != (tt.want != 0) || key.UserDeckNumber != tt.want {
				t.Errorf("DefenseDeck = %v, %v, want PvP deck %d", key, ok, tt.want)
			}
		})
	}
}

func TestStainedGlassTargets(t *testing.T) {
	costume := masterdata.EntityMCostume{CharacterId: 1, SkillfulWeaponType: 3}
	byCharacter := masterdata.EntityMStainedGlassStatusUpTargetGroup{StatusUpTargetType: int32(model.StainedGlassStatusUpTargetTypeCharacter), TargetValue: 1}
	byWeaponType := masterdata.EntityMStainedGlassStatusUpTargetGroup{StatusUpTargetType: int32(model.StainedGlassStatusUpTargetTypeSkillfulWeapon), TargetValue: 3}

	tests := []struct {
		name    string
		targets []masterdata.EntityMStainedGlassStatusUpTargetGroup
		want    bool
	}{
		{"the character matches", []masterdata.EntityMStainedGlassStatusUpTargetGroup{byCharacter}, true},
		{"the skillful weapon type matches", []masterdata.EntityMStainedGlassStatusUpTargetGroup{byWeaponType}, true},
		{"a character id is not compared with a weapon type", []masterdata.EntityMStainedGlassStatusUpTargetGroup{{StatusUpTargetType: int32(model.StainedGlassStatusUpTargetTypeSkillfulWeapon), TargetValue: 1}}, false},
		{"no target", nil, false},
	}
	for _, tt := range tests {
		if got := stainedGlassTargets(tt.targets, costume); got != tt.want {
			t.Errorf("%s: stainedGlassTargets = %v, want %v", tt.name, got, tt.want)
		}
	}
}
