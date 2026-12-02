package pvp

import (
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

func DefenseDeck(user store.UserState) (store.DeckKey, bool) {
	chosen := store.DeckKey{DeckType: model.DeckTypePvp, UserDeckNumber: user.PvpDefenseDeck.UserDeckNumber}
	if deckUsable(user, chosen) {
		return chosen, true
	}

	first := store.DeckKey{DeckType: model.DeckTypePvp, UserDeckNumber: 1}
	if deckUsable(user, first) {
		return first, true
	}

	var lowest store.DeckKey
	found := false
	for key := range user.Decks {
		if key.DeckType != model.DeckTypePvp || !deckUsable(user, key) {
			continue
		}
		if !found || key.UserDeckNumber < lowest.UserDeckNumber {
			lowest, found = key, true
		}
	}

	return lowest, found
}

func ReferenceDeck(user store.UserState) (store.DeckKey, bool) {
	if key, ok := DefenseDeck(user); ok {
		return key, true
	}

	first := store.DeckKey{DeckType: model.DeckTypeQuest, UserDeckNumber: 1}

	return first, deckUsable(user, first)
}

func deckUsable(user store.UserState, key store.DeckKey) bool {
	deck, ok := user.Decks[key]
	if !ok {
		return false
	}

	for _, uuid := range deckCharacterUuids(deck) {
		character := user.DeckCharacters[uuid]
		_, hasCostume := user.Costumes[character.UserCostumeUuid]
		_, hasWeapon := user.Weapons[character.MainUserWeaponUuid]
		if hasCostume && hasWeapon {
			return true
		}
	}

	return false
}

func deckCharacterUuids(deck store.DeckState) []string {
	return []string{deck.UserDeckCharacterUuid01, deck.UserDeckCharacterUuid02, deck.UserDeckCharacterUuid03}
}
