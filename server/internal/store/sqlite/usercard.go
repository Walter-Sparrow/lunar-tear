package sqlite

import (
	"fmt"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

func (s *SQLiteStore) LoadUserCards(userIds []int64) (map[int64]store.UserCard, error) {
	cards := make(map[int64]store.UserCard, len(userIds))
	if len(userIds) == 0 {
		return cards, nil
	}

	in, args := inClause(userIds)

	favoriteCostumeIds := make(map[int64]int32, len(userIds))
	rows, err := s.db.Query(`SELECT u.user_id, u.player_id, p.name, st.level, l.last_login_datetime, p.favorite_costume_id
		FROM users u
		JOIN user_profile p ON p.user_id = u.user_id
		JOIN user_status st ON st.user_id = u.user_id
		JOIN user_login l ON l.user_id = u.user_id
		WHERE u.user_id IN (`+in+`)`, args...)
	if err != nil {
		return nil, fmt.Errorf("query user cards: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var userId int64
		var card store.UserCard
		var favoriteCostumeId int32
		if err := rows.Scan(&userId, &card.PlayerId, &card.Name, &card.Level, &card.LastLoginDatetime, &favoriteCostumeId); err != nil {
			return nil, fmt.Errorf("scan user card: %w", err)
		}
		cards[userId] = card
		favoriteCostumeIds[userId] = favoriteCostumeId
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	maxDeckPowers, err := queryByUserId[int32](s.db, `SELECT user_id, MAX(max_deck_power) FROM user_deck_type_notes
		WHERE user_id IN (`+in+`) GROUP BY user_id`, args...)
	if err != nil {
		return nil, fmt.Errorf("query max deck power: %w", err)
	}

	deckCostumeIds, err := queryByUserId[int32](s.db, `SELECT d.user_id, c.costume_id FROM user_decks d
		JOIN user_deck_characters dc ON dc.user_id = d.user_id AND dc.user_deck_character_uuid = d.user_deck_character_uuid01
		JOIN user_costumes c ON c.user_id = dc.user_id AND c.user_costume_uuid = dc.user_costume_uuid
		WHERE d.deck_type = ? AND d.user_deck_number = 1 AND d.user_id IN (`+in+`)`,
		append([]any{model.DeckTypeQuest}, args...)...)
	if err != nil {
		return nil, fmt.Errorf("query deck costumes: %w", err)
	}

	lowestCostumeIds, err := queryByUserId[int32](s.db, `SELECT user_id, MIN(costume_id) FROM user_costumes
		WHERE user_id IN (`+in+`) GROUP BY user_id`, args...)
	if err != nil {
		return nil, fmt.Errorf("query lowest costumes: %w", err)
	}

	for userId, card := range cards {
		lowestCostumeId, ok := lowestCostumeIds[userId]
		if !ok {
			delete(cards, userId)
			continue
		}
		card.MaxDeckPower = maxDeckPowers[userId]
		switch {
		case favoriteCostumeIds[userId] != 0:
			card.FavoriteCostumeId = favoriteCostumeIds[userId]
		case deckCostumeIds[userId] != 0:
			card.FavoriteCostumeId = deckCostumeIds[userId]
		default:
			card.FavoriteCostumeId = lowestCostumeId
		}
		cards[userId] = card
	}

	return cards, nil
}
