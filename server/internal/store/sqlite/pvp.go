package sqlite

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

const pvpEntryRank = `(1 + (SELECT COUNT(*) FROM pvp_season_entries o
	WHERE o.season_id = e.season_id AND (o.pvp_point > e.pvp_point
		OR (o.pvp_point = e.pvp_point AND (o.point_updated_at < e.point_updated_at
			OR (o.point_updated_at = e.point_updated_at AND o.user_id < e.user_id))))))`

const pvpEntryColumns = `e.season_id, e.user_id, e.pvp_point, e.point_updated_at,
	e.attack_win_count, e.attack_lose_count, e.defense_win_count, e.defense_lose_count,
	e.defense_pvp_point, e.best_rank, e.final_rank, e.season_reward_claimed`

const pvpBattleColumns = `battle_id, season_id, weekly_version, attacker_user_id, COALESCE(defender_user_id, 0),
	defender_bot_id, state, started_at, finished_at, is_attacker_victory,
	attacker_before_point, attacker_after_point, attacker_before_rank, attacker_after_rank,
	defender_before_point, defender_after_point, defender_after_rank,
	attacker_deck_power, attacker_costume_ids, defender_deck_power, defender_costume_ids`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanPvpEntry(row rowScanner) (store.PvpSeasonEntry, error) {
	var entry store.PvpSeasonEntry
	err := row.Scan(&entry.SeasonId, &entry.UserId, &entry.PvpPoint, &entry.PointUpdatedAt,
		&entry.AttackWinCount, &entry.AttackLoseCount, &entry.DefenseWinCount, &entry.DefenseLoseCount,
		&entry.DefensePvpPoint, &entry.BestRank, &entry.FinalRank, &entry.SeasonRewardClaimed, &entry.Rank)
	if err != nil {
		return entry, err
	}
	if entry.Rank > 0 && (entry.BestRank == 0 || entry.Rank < entry.BestRank) {
		entry.BestRank = entry.Rank
	}

	return entry, nil
}

func scanPvpBattle(row rowScanner) (store.PvpBattle, error) {
	var battle store.PvpBattle
	var attackerCostumes, defenderCostumes string
	err := row.Scan(&battle.BattleId, &battle.SeasonId, &battle.WeeklyVersion, &battle.AttackerUserId, &battle.DefenderUserId,
		&battle.DefenderBotId, &battle.State, &battle.StartedAt, &battle.FinishedAt, &battle.IsAttackerVictory,
		&battle.AttackerBeforePoint, &battle.AttackerAfterPoint, &battle.AttackerBeforeRank, &battle.AttackerAfterRank,
		&battle.DefenderBeforePoint, &battle.DefenderAfterPoint, &battle.DefenderAfterRank,
		&battle.AttackerDeckPower, &attackerCostumes, &battle.DefenderDeckPower, &defenderCostumes)
	if err != nil {
		return battle, err
	}
	if err := json.Unmarshal([]byte(attackerCostumes), &battle.AttackerCostumeIds); err != nil {
		return battle, fmt.Errorf("decode attacker costume ids: %w", err)
	}
	if err := json.Unmarshal([]byte(defenderCostumes), &battle.DefenderCostumeIds); err != nil {
		return battle, fmt.Errorf("decode defender costume ids: %w", err)
	}

	return battle, nil
}

func queryPvpEntry(q queryer, seasonId int32, userId int64) (store.PvpSeasonEntry, bool, error) {
	entry, err := scanPvpEntry(q.QueryRow(`SELECT `+pvpEntryColumns+`, `+pvpEntryRank+`
		FROM pvp_season_entries e WHERE e.season_id = ? AND e.user_id = ?`, seasonId, userId))
	if err == sql.ErrNoRows {
		return entry, false, nil
	}
	if err != nil {
		return entry, false, fmt.Errorf("query pvp entry: %w", err)
	}

	return entry, true, nil
}

func queryPvpBattle(q queryer, battleId int64) (store.PvpBattle, error) {
	battle, err := scanPvpBattle(q.QueryRow(`SELECT `+pvpBattleColumns+` FROM pvp_battles WHERE battle_id = ?`, battleId))
	if err == sql.ErrNoRows {
		return battle, store.ErrNotFound
	}
	if err != nil {
		return battle, fmt.Errorf("query pvp battle: %w", err)
	}

	return battle, nil
}

func queryPvpBattles(s *SQLiteStore, query string, args ...any) ([]store.PvpBattle, error) {
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query pvp battles: %w", err)
	}
	defer rows.Close()

	battles := []store.PvpBattle{}
	for rows.Next() {
		battle, err := scanPvpBattle(rows)
		if err != nil {
			return nil, fmt.Errorf("scan pvp battle: %w", err)
		}
		battles = append(battles, battle)
	}

	return battles, rows.Err()
}

func pvpResultOf(battle store.PvpBattle) store.PvpBattleResult {
	return store.PvpBattleResult{
		SeasonId:            battle.SeasonId,
		AttackerBeforePoint: battle.AttackerBeforePoint,
		AttackerAfterPoint:  battle.AttackerAfterPoint,
		AttackerBeforeRank:  battle.AttackerBeforeRank,
		AttackerAfterRank:   battle.AttackerAfterRank,
		DefenderBeforePoint: battle.DefenderBeforePoint,
		DefenderAfterPoint:  battle.DefenderAfterPoint,
		DefenderAfterRank:   battle.DefenderAfterRank,
		IsAttackerVictory:   battle.IsAttackerVictory,
		Void:                battle.State == store.PvpBattleStateVoid,
	}
}

func raisePvpBestRank(tx *sql.Tx, seasonId int32, userId int64) (int32, error) {
	var rank int32
	if err := tx.QueryRow(`SELECT `+pvpEntryRank+` FROM pvp_season_entries e WHERE e.season_id = ? AND e.user_id = ?`,
		seasonId, userId).Scan(&rank); err != nil {
		return 0, fmt.Errorf("query pvp rank: %w", err)
	}
	if _, err := tx.Exec(`UPDATE pvp_season_entries SET best_rank = ?1
		WHERE season_id = ?2 AND user_id = ?3 AND (best_rank = 0 OR best_rank > ?1)`, rank, seasonId, userId); err != nil {
		return 0, fmt.Errorf("update pvp best rank: %w", err)
	}

	return rank, nil
}

func (s *SQLiteStore) OpenPvpSeason(seasonId int32, nowMillis int64) error {
	return inTx(s.db, func(tx *sql.Tx) error {
		opened, err := exists(tx, `SELECT 1 FROM pvp_seasons WHERE season_id = ?`, seasonId)
		if err != nil {
			return err
		}
		if opened {
			return nil
		}

		if _, err := tx.Exec(`INSERT INTO pvp_season_entries (season_id, user_id, pvp_point, point_updated_at)
			SELECT ?, user_id, pvp_point, point_updated_at FROM pvp_season_entries
			WHERE season_id = (SELECT season_id FROM pvp_seasons ORDER BY opened_at DESC, season_id DESC LIMIT 1)`, seasonId); err != nil {
			return fmt.Errorf("carry over pvp entries: %w", err)
		}
		if _, err := tx.Exec(`INSERT INTO pvp_seasons (season_id, opened_at) VALUES (?, ?)`, seasonId, nowMillis); err != nil {
			return fmt.Errorf("insert pvp season: %w", err)
		}

		return nil
	})
}

func (s *SQLiteStore) PvpOpenSeasonIds() ([]int32, error) {
	rows, err := s.db.Query(`SELECT season_id FROM pvp_seasons WHERE closed_at = 0 ORDER BY season_id`)
	if err != nil {
		return nil, fmt.Errorf("query open pvp seasons: %w", err)
	}
	defer rows.Close()

	seasonIds := []int32{}
	for rows.Next() {
		var seasonId int32
		if err := rows.Scan(&seasonId); err != nil {
			return nil, fmt.Errorf("scan pvp season: %w", err)
		}
		seasonIds = append(seasonIds, seasonId)
	}

	return seasonIds, rows.Err()
}

func (s *SQLiteStore) ClosePvpSeason(seasonId int32, nowMillis int64) error {
	return inTx(s.db, func(tx *sql.Tx) error {
		res, err := tx.Exec(`UPDATE pvp_seasons SET closed_at = ? WHERE season_id = ? AND closed_at = 0`, nowMillis, seasonId)
		if err != nil {
			return fmt.Errorf("close pvp season: %w", err)
		}
		if closed, err := res.RowsAffected(); err != nil || closed == 0 {
			return err
		}

		if _, err := tx.Exec(`UPDATE pvp_season_entries AS e SET final_rank = `+pvpEntryRank+`
			WHERE e.season_id = ? AND e.attack_win_count + e.attack_lose_count > 0`, seasonId); err != nil {
			return fmt.Errorf("set pvp final ranks: %w", err)
		}

		return nil
	})
}

func (s *SQLiteStore) PvpUnclaimedSeasonResults(userId int64) ([]store.PvpSeasonResult, error) {
	rows, err := s.db.Query(`SELECT e.season_id, e.final_rank FROM pvp_season_entries e
		JOIN pvp_seasons s ON s.season_id = e.season_id
		WHERE e.user_id = ? AND s.closed_at != 0 AND e.final_rank > 0 AND e.season_reward_claimed = 0
		ORDER BY s.opened_at, e.season_id`, userId)
	if err != nil {
		return nil, fmt.Errorf("query unclaimed pvp season results: %w", err)
	}
	defer rows.Close()

	results := []store.PvpSeasonResult{}
	for rows.Next() {
		var result store.PvpSeasonResult
		if err := rows.Scan(&result.SeasonId, &result.FinalRank); err != nil {
			return nil, fmt.Errorf("scan pvp season result: %w", err)
		}
		results = append(results, result)
	}

	return results, rows.Err()
}

func (s *SQLiteStore) ClaimPvpSeasonResult(userId int64, seasonId int32) error {
	return inTx(s.db, func(tx *sql.Tx) error {
		if _, err := tx.Exec(`UPDATE pvp_season_entries SET season_reward_claimed = 1 WHERE season_id = ? AND user_id = ?`,
			seasonId, userId); err != nil {
			return fmt.Errorf("claim pvp season result: %w", err)
		}

		return nil
	})
}

func (s *SQLiteStore) EnsurePvpEntry(seasonId int32, userId int64, initialPoint int32, nowMillis int64) (store.PvpSeasonEntry, error) {
	return inTxResult(s.db, func(tx *sql.Tx) (store.PvpSeasonEntry, error) {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO pvp_season_entries (season_id, user_id, pvp_point, point_updated_at)
			VALUES (?, ?, ?, ?)`, seasonId, userId, initialPoint, nowMillis); err != nil {
			return store.PvpSeasonEntry{}, fmt.Errorf("insert pvp entry: %w", err)
		}
		if _, err := raisePvpBestRank(tx, seasonId, userId); err != nil {
			return store.PvpSeasonEntry{}, err
		}

		entry, _, err := queryPvpEntry(tx, seasonId, userId)
		return entry, err
	})
}

func (s *SQLiteStore) PvpEntry(seasonId int32, userId int64) (store.PvpSeasonEntry, bool, error) {
	return queryPvpEntry(s.db, seasonId, userId)
}

func (s *SQLiteStore) PvpEntryCount(seasonId int32) (int, error) {
	return count(s.db, `SELECT COUNT(*) FROM pvp_season_entries WHERE season_id = ?`, seasonId)
}

func (s *SQLiteStore) PvpRankingPage(seasonId int32, rankFrom int32, limit int) ([]store.PvpSeasonEntry, error) {
	rows, err := s.db.Query(`SELECT `+pvpEntryColumns+`, ROW_NUMBER() OVER (ORDER BY e.pvp_point DESC, e.point_updated_at, e.user_id)
		FROM pvp_season_entries e WHERE e.season_id = ?1
		ORDER BY e.pvp_point DESC, e.point_updated_at, e.user_id
		LIMIT ?2 OFFSET ?3`, seasonId, limit, rankFrom-1)
	if err != nil {
		return nil, fmt.Errorf("query pvp ranking: %w", err)
	}
	defer rows.Close()

	entries := []store.PvpSeasonEntry{}
	for rows.Next() {
		entry, err := scanPvpEntry(rows)
		if err != nil {
			return nil, fmt.Errorf("scan pvp ranking entry: %w", err)
		}
		entries = append(entries, entry)
	}

	return entries, rows.Err()
}

func (s *SQLiteStore) PvpRankForPoint(seasonId int32, point int32) (int32, error) {
	var rank int32
	if err := s.db.QueryRow(`SELECT 1 + COUNT(*) FROM pvp_season_entries WHERE season_id = ? AND pvp_point > ?`,
		seasonId, point).Scan(&rank); err != nil {
		return 0, fmt.Errorf("query pvp rank for point: %w", err)
	}

	return rank, nil
}

func (s *SQLiteStore) PvpMatchCandidates(seasonId int32, userId int64) ([]store.PvpMatchCandidate, error) {
	rows, err := s.db.Query(`SELECT u.user_id, e.user_id IS NOT NULL, COALESCE(e.pvp_point, 0),
			CASE WHEN e.user_id IS NULL THEN 0 ELSE `+pvpEntryRank+` END
		FROM users u
		LEFT JOIN pvp_season_entries e ON e.season_id = ?1 AND e.user_id = u.user_id
		WHERE u.user_id != ?3 AND EXISTS (
			SELECT 1 FROM user_decks d
			JOIN user_deck_characters c ON c.user_id = d.user_id
				AND c.user_deck_character_uuid IN (d.user_deck_character_uuid01, d.user_deck_character_uuid02, d.user_deck_character_uuid03)
			WHERE d.user_id = u.user_id AND d.deck_type = ?2
				AND c.user_costume_uuid != '' AND c.main_user_weapon_uuid != '')
		ORDER BY u.user_id`, seasonId, model.DeckTypePvp, userId)
	if err != nil {
		return nil, fmt.Errorf("query pvp match candidates: %w", err)
	}
	defer rows.Close()

	candidates := []store.PvpMatchCandidate{}
	for rows.Next() {
		var candidate store.PvpMatchCandidate
		if err := rows.Scan(&candidate.UserId, &candidate.HasEntry, &candidate.PvpPoint, &candidate.Rank); err != nil {
			return nil, fmt.Errorf("scan pvp match candidate: %w", err)
		}
		candidates = append(candidates, candidate)
	}

	return candidates, rows.Err()
}

func (s *SQLiteStore) PvpMatching(userId int64) ([]store.PvpMatchingSlot, error) {
	rows, err := s.db.Query(`SELECT slot, COALESCE(opponent_user_id, 0), bot_id FROM pvp_matchings WHERE user_id = ? ORDER BY slot`, userId)
	if err != nil {
		return nil, fmt.Errorf("query pvp matching: %w", err)
	}
	defer rows.Close()

	slots := []store.PvpMatchingSlot{}
	for rows.Next() {
		var slot store.PvpMatchingSlot
		if err := rows.Scan(&slot.Slot, &slot.OpponentUserId, &slot.BotId); err != nil {
			return nil, fmt.Errorf("scan pvp matching slot: %w", err)
		}
		slots = append(slots, slot)
	}

	return slots, rows.Err()
}

func (s *SQLiteStore) ReplacePvpMatching(userId int64, slots []store.PvpMatchingSlot) error {
	return inTx(s.db, func(tx *sql.Tx) error {
		if _, err := tx.Exec(`DELETE FROM pvp_matchings WHERE user_id = ?`, userId); err != nil {
			return fmt.Errorf("delete pvp matching: %w", err)
		}

		for _, slot := range slots {
			var opponentUserId any
			if slot.OpponentUserId != 0 {
				opponentUserId = slot.OpponentUserId
			}
			if _, err := tx.Exec(`INSERT INTO pvp_matchings (user_id, slot, opponent_user_id, bot_id) VALUES (?, ?, ?, ?)`,
				userId, slot.Slot, opponentUserId, slot.BotId); err != nil {
				return fmt.Errorf("insert pvp matching slot: %w", err)
			}
		}

		return nil
	})
}

func (s *SQLiteStore) CreatePvpBot(bot store.PvpBot) (int64, error) {
	costumeIds, err := json.Marshal(bot.CostumeIds)
	if err != nil {
		return 0, fmt.Errorf("encode bot costume ids: %w", err)
	}
	attributeTypes, err := json.Marshal(bot.MainWeaponAttributeTypes)
	if err != nil {
		return 0, fmt.Errorf("encode bot attribute types: %w", err)
	}

	return inTxResult(s.db, func(tx *sql.Tx) (int64, error) {
		var botId int64
		if err := tx.QueryRow(`SELECT COALESCE(MAX(bot_id), ?1) + 1 FROM pvp_bots WHERE bot_id > ?1`, store.PvpBotIdBase).Scan(&botId); err != nil {
			return 0, fmt.Errorf("allocate pvp bot id: %w", err)
		}

		if _, err := tx.Exec(`INSERT INTO pvp_bots (bot_id, owner_user_id, name, level, pvp_point, deck_power,
				most_powerful_costume_id, costume_ids, main_weapon_attribute_types, deck, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			botId, bot.OwnerUserId, bot.Name, bot.Level, bot.PvpPoint, bot.DeckPower,
			bot.MostPowerfulCostumeId, string(costumeIds), string(attributeTypes), bot.Deck, bot.CreatedAt); err != nil {
			return 0, fmt.Errorf("insert pvp bot: %w", err)
		}

		return botId, nil
	})
}

func queryPvpBot(q queryer, botId int64) (store.PvpBot, bool, error) {
	var bot store.PvpBot
	var costumeIds, attributeTypes string
	err := q.QueryRow(`SELECT bot_id, owner_user_id, name, level, pvp_point, deck_power, most_powerful_costume_id,
			costume_ids, main_weapon_attribute_types, deck, created_at
		FROM pvp_bots WHERE bot_id = ?`, botId).Scan(&bot.BotId, &bot.OwnerUserId, &bot.Name, &bot.Level, &bot.PvpPoint,
		&bot.DeckPower, &bot.MostPowerfulCostumeId, &costumeIds, &attributeTypes, &bot.Deck, &bot.CreatedAt)
	if err == sql.ErrNoRows {
		return bot, false, nil
	}
	if err != nil {
		return bot, false, fmt.Errorf("query pvp bot: %w", err)
	}

	if err := json.Unmarshal([]byte(costumeIds), &bot.CostumeIds); err != nil {
		return bot, false, fmt.Errorf("decode bot costume ids: %w", err)
	}
	if err := json.Unmarshal([]byte(attributeTypes), &bot.MainWeaponAttributeTypes); err != nil {
		return bot, false, fmt.Errorf("decode bot attribute types: %w", err)
	}

	return bot, true, nil
}

func (s *SQLiteStore) PvpBot(botId int64) (store.PvpBot, bool, error) {
	return queryPvpBot(s.db, botId)
}

func (s *SQLiteStore) DeletePvpBotsOf(ownerUserId int64) error {
	return inTx(s.db, func(tx *sql.Tx) error {
		if _, err := tx.Exec(`DELETE FROM pvp_bots WHERE owner_user_id = ?1
			AND NOT EXISTS (SELECT 1 FROM pvp_matchings m WHERE m.user_id = ?1 AND m.bot_id = pvp_bots.bot_id)
			AND NOT EXISTS (SELECT 1 FROM pvp_battles b WHERE b.defender_bot_id = pvp_bots.bot_id)`, ownerUserId); err != nil {
			return fmt.Errorf("delete pvp bots: %w", err)
		}

		return nil
	})
}

func (s *SQLiteStore) StartPvpBattle(start store.PvpBattleStart) (int64, error) {
	attackerCostumes, err := json.Marshal(start.AttackerCostumeIds)
	if err != nil {
		return 0, fmt.Errorf("encode attacker costume ids: %w", err)
	}
	defenderCostumes, err := json.Marshal(start.DefenderCostumeIds)
	if err != nil {
		return 0, fmt.Errorf("encode defender costume ids: %w", err)
	}

	var defenderUserId any
	if start.DefenderUserId != 0 {
		defenderUserId = start.DefenderUserId
	}

	return inTxResult(s.db, func(tx *sql.Tx) (int64, error) {
		res, err := tx.Exec(`INSERT INTO pvp_battles (season_id, attacker_user_id, defender_user_id, defender_bot_id, state, started_at,
				attacker_deck_power, attacker_costume_ids, defender_deck_power, defender_costume_ids)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			start.SeasonId, start.AttackerUserId, defenderUserId, start.DefenderBotId, store.PvpBattleStateInProgress, start.StartedAt,
			start.AttackerDeckPower, string(attackerCostumes), start.DefenderDeckPower, string(defenderCostumes))
		if err != nil {
			return 0, fmt.Errorf("insert pvp battle: %w", err)
		}

		return res.LastInsertId()
	})
}

func (s *SQLiteStore) PvpInProgressBattle(attackerUserId int64) (store.PvpBattle, bool, error) {
	battle, err := scanPvpBattle(s.db.QueryRow(`SELECT `+pvpBattleColumns+` FROM pvp_battles
		WHERE attacker_user_id = ? AND state = ? ORDER BY battle_id DESC LIMIT 1`, attackerUserId, store.PvpBattleStateInProgress))
	if err == sql.ErrNoRows {
		return battle, false, nil
	}
	if err != nil {
		return battle, false, fmt.Errorf("query in-progress pvp battle: %w", err)
	}

	return battle, true, nil
}

func recordPvpAttack(tx *sql.Tx, battle store.PvpBattle, afterPoint int32, attackerWon bool, nowMillis int64) error {
	if _, err := tx.Exec(`UPDATE pvp_season_entries SET pvp_point = ?3,
			point_updated_at = CASE WHEN pvp_point != ?3 THEN ?4 ELSE point_updated_at END,
			attack_win_count = attack_win_count + CASE WHEN ?5 THEN 1 ELSE 0 END,
			attack_lose_count = attack_lose_count + CASE WHEN ?5 THEN 0 ELSE 1 END
		WHERE season_id = ?1 AND user_id = ?2`,
		battle.SeasonId, battle.AttackerUserId, afterPoint, nowMillis, attackerWon); err != nil {
		return fmt.Errorf("update pvp attacker entry: %w", err)
	}

	return nil
}

func recordPvpDefense(tx *sql.Tx, battle store.PvpBattle, beforePoint, afterPoint int32, attackerWon bool, nowMillis int64) error {
	defenseGain := max(afterPoint-beforePoint, 0)

	if _, err := tx.Exec(`UPDATE pvp_season_entries SET pvp_point = ?3,
			point_updated_at = CASE WHEN pvp_point != ?3 THEN ?4 ELSE point_updated_at END,
			defense_lose_count = defense_lose_count + CASE WHEN ?5 THEN 1 ELSE 0 END,
			defense_win_count = defense_win_count + CASE WHEN ?5 THEN 0 ELSE 1 END,
			defense_pvp_point = defense_pvp_point + CASE WHEN ?5 THEN 0 ELSE ?6 END
		WHERE season_id = ?1 AND user_id = ?2`,
		battle.SeasonId, battle.DefenderUserId, afterPoint, nowMillis, attackerWon, defenseGain); err != nil {
		return fmt.Errorf("update pvp defender entry: %w", err)
	}

	return nil
}

func (s *SQLiteStore) FinishPvpBattle(battleId int64, attackerWon bool, currentSeasonId int32, weeklyVersion, nowMillis int64, settle store.PvpSettleFunc) (store.PvpBattleResult, error) {
	return inTxResult(s.db, func(tx *sql.Tx) (store.PvpBattleResult, error) {
		battle, err := queryPvpBattle(tx, battleId)
		if err != nil {
			return store.PvpBattleResult{}, err
		}
		if battle.State != store.PvpBattleStateInProgress {
			return pvpResultOf(battle), nil
		}

		attacker, attackerFound, err := queryPvpEntry(tx, battle.SeasonId, battle.AttackerUserId)
		if err != nil {
			return store.PvpBattleResult{}, err
		}

		var defender store.PvpSeasonEntry
		defenderFound := true
		if battle.DefenderUserId != 0 {
			defender, defenderFound, err = queryPvpEntry(tx, battle.SeasonId, battle.DefenderUserId)
		} else {
			var defenderBot store.PvpBot
			defenderBot, defenderFound, err = queryPvpBot(tx, battle.DefenderBotId)
			defender.PvpPoint = defenderBot.PvpPoint
		}
		if err != nil {
			return store.PvpBattleResult{}, err
		}

		result := store.PvpBattleResult{
			SeasonId:            battle.SeasonId,
			AttackerBeforePoint: attacker.PvpPoint,
			AttackerAfterPoint:  attacker.PvpPoint,
			AttackerBeforeRank:  attacker.Rank,
			AttackerAfterRank:   attacker.Rank,
			DefenderBeforePoint: defender.PvpPoint,
			DefenderAfterPoint:  defender.PvpPoint,
			DefenderAfterRank:   defender.Rank,
			IsAttackerVictory:   attackerWon,
			Void:                battle.SeasonId != currentSeasonId,
		}
		state := store.PvpBattleStateVoid

		if !result.Void {
			if !attackerFound || !defenderFound {
				return store.PvpBattleResult{}, fmt.Errorf("pvp battle %d: attacker or defender has no entry in season %d: %w", battleId, battle.SeasonId, store.ErrNotFound)
			}
			state = store.PvpBattleStateFinished

			result.AttackerAfterPoint, result.DefenderAfterPoint = settle(attacker.PvpPoint, defender.PvpPoint, attackerWon)

			if err := recordPvpAttack(tx, battle, result.AttackerAfterPoint, attackerWon, nowMillis); err != nil {
				return store.PvpBattleResult{}, err
			}
			if battle.DefenderUserId != 0 {
				if err := recordPvpDefense(tx, battle, defender.PvpPoint, result.DefenderAfterPoint, attackerWon, nowMillis); err != nil {
					return store.PvpBattleResult{}, err
				}
			}

			if result.AttackerAfterRank, err = raisePvpBestRank(tx, battle.SeasonId, battle.AttackerUserId); err != nil {
				return store.PvpBattleResult{}, err
			}
			if battle.DefenderUserId != 0 {
				if result.DefenderAfterRank, err = raisePvpBestRank(tx, battle.SeasonId, battle.DefenderUserId); err != nil {
					return store.PvpBattleResult{}, err
				}
			}
		}

		finishedWeeklyVersion := weeklyVersion
		if result.Void {
			finishedWeeklyVersion = 0
		}
		if _, err := tx.Exec(`UPDATE pvp_battles SET state = ?, weekly_version = ?, finished_at = ?, is_attacker_victory = ?,
				attacker_before_point = ?, attacker_after_point = ?, attacker_before_rank = ?, attacker_after_rank = ?,
				defender_before_point = ?, defender_after_point = ?, defender_after_rank = ?
			WHERE battle_id = ?`,
			state, finishedWeeklyVersion, nowMillis, attackerWon,
			result.AttackerBeforePoint, result.AttackerAfterPoint, result.AttackerBeforeRank, result.AttackerAfterRank,
			result.DefenderBeforePoint, result.DefenderAfterPoint, result.DefenderAfterRank, battleId); err != nil {
			return store.PvpBattleResult{}, fmt.Errorf("finish pvp battle: %w", err)
		}

		return result, nil
	})
}

func (s *SQLiteStore) PvpAttackLog(userId int64, seasonId int32, limit int) ([]store.PvpBattle, error) {
	return queryPvpBattles(s, `SELECT `+pvpBattleColumns+` FROM pvp_battles
		WHERE attacker_user_id = ? AND season_id = ? AND state = ?
		ORDER BY finished_at DESC, battle_id DESC LIMIT ?`, userId, seasonId, store.PvpBattleStateFinished, limit)
}

func (s *SQLiteStore) PvpDefenseLog(userId int64, seasonId int32, limit int) ([]store.PvpBattle, error) {
	return queryPvpBattles(s, `SELECT `+pvpBattleColumns+` FROM pvp_battles
		WHERE defender_user_id = ? AND season_id = ? AND state = ?
		ORDER BY finished_at DESC, battle_id DESC LIMIT ?`, userId, seasonId, store.PvpBattleStateFinished, limit)
}

func (s *SQLiteStore) SettlePvpWeeks(currentWeeklyVersion, nowMillis int64) error {
	return inTx(s.db, func(tx *sql.Tx) error {
		rows, err := tx.Query(`SELECT DISTINCT weekly_version FROM pvp_battles
			WHERE state = ? AND weekly_version > 0 AND weekly_version < ?
				AND weekly_version NOT IN (SELECT weekly_version FROM pvp_weekly_settlements)
			ORDER BY weekly_version`, store.PvpBattleStateFinished, currentWeeklyVersion)
		if err != nil {
			return fmt.Errorf("query unsettled pvp weeks: %w", err)
		}

		weeklyVersions, err := scanInt64s(rows)
		rows.Close()
		if err != nil {
			return fmt.Errorf("scan unsettled pvp weeks: %w", err)
		}

		for _, weeklyVersion := range weeklyVersions {
			if _, err := tx.Exec(`INSERT INTO pvp_weekly_standings (weekly_version, user_id, season_id, final_point, final_rank)
				SELECT ?1, e.user_id, e.season_id, e.pvp_point, `+pvpEntryRank+`
				FROM pvp_season_entries e
				JOIN pvp_battles b ON b.season_id = e.season_id AND b.attacker_user_id = e.user_id
				WHERE b.state = ?2 AND b.weekly_version = ?1
					AND b.battle_id = (SELECT MAX(l.battle_id) FROM pvp_battles l
						WHERE l.attacker_user_id = b.attacker_user_id AND l.state = ?2 AND l.weekly_version = ?1)`,
				weeklyVersion, store.PvpBattleStateFinished); err != nil {
				return fmt.Errorf("insert pvp weekly standings: %w", err)
			}
			if _, err := tx.Exec(`INSERT INTO pvp_weekly_settlements (weekly_version, settled_at) VALUES (?, ?)`,
				weeklyVersion, nowMillis); err != nil {
				return fmt.Errorf("insert pvp weekly settlement: %w", err)
			}
		}

		return nil
	})
}

func (s *SQLiteStore) PvpWeeklyStandings(userId int64) ([]store.PvpWeeklyStanding, error) {
	rows, err := s.db.Query(`SELECT weekly_version, season_id, final_point, final_rank FROM pvp_weekly_standings
		WHERE user_id = ? ORDER BY weekly_version`, userId)
	if err != nil {
		return nil, fmt.Errorf("query pvp weekly standings: %w", err)
	}
	defer rows.Close()

	standings := []store.PvpWeeklyStanding{}
	for rows.Next() {
		var standing store.PvpWeeklyStanding
		if err := rows.Scan(&standing.WeeklyVersion, &standing.SeasonId, &standing.FinalPoint, &standing.FinalRank); err != nil {
			return nil, fmt.Errorf("scan pvp weekly standing: %w", err)
		}
		standings = append(standings, standing)
	}

	return standings, rows.Err()
}
