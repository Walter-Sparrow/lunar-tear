package sqlite

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

const pvpEntryRank = `(1 + (SELECT COUNT(*) FROM pvp_season_entries o
	WHERE o.season_id = e.season_id AND o.pvp_point > e.pvp_point)
	+ (SELECT COUNT(*) FROM pvp_bots b
	WHERE b.season_id = e.season_id AND b.pvp_point > e.pvp_point))`

const pvpEntryColumns = `e.season_id, e.user_id, e.pvp_point, e.point_updated_at,
	e.attack_win_count, e.attack_lose_count, e.defense_win_count, e.defense_lose_count,
	e.defense_pvp_point, e.final_rank, e.season_reward_claimed`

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
		&entry.DefensePvpPoint, &entry.FinalRank, &entry.SeasonRewardClaimed, &entry.Rank)
	if err != nil {
		return entry, err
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
		Void:                battle.State == model.PvpBattleStateVoid,
	}
}

func queryPvpRank(tx *sql.Tx, seasonId int32, userId int64) (int32, error) {
	var rank int32
	if err := tx.QueryRow(`SELECT `+pvpEntryRank+` FROM pvp_season_entries e WHERE e.season_id = ? AND e.user_id = ?`,
		seasonId, userId).Scan(&rank); err != nil {
		return 0, fmt.Errorf("query pvp rank: %w", err)
	}

	return rank, nil
}

func (s *SQLiteStore) OpenPvpSeason(seasonId int32, carryOver bool, nowMillis int64) error {
	return inTx(s.db, func(tx *sql.Tx) error {
		opened, err := exists(tx, `SELECT 1 FROM pvp_seasons WHERE season_id = ?`, seasonId)
		if err != nil {
			return err
		}
		if opened {
			return nil
		}

		if carryOver {
			if _, err := tx.Exec(`INSERT INTO pvp_season_entries (season_id, user_id, pvp_point, point_updated_at)
				SELECT ?, user_id, pvp_point, point_updated_at FROM pvp_season_entries
				WHERE season_id = (SELECT season_id FROM pvp_seasons ORDER BY opened_at DESC, season_id DESC LIMIT 1)`, seasonId); err != nil {
				return fmt.Errorf("carry over pvp entries: %w", err)
			}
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

func (s *SQLiteStore) PvpBestFinalRank(userId int64) (int32, error) {
	var rank int32
	if err := s.db.QueryRow(`SELECT COALESCE(MIN(e.final_rank), 0) FROM pvp_season_entries e
		JOIN pvp_seasons s ON s.season_id = e.season_id
		WHERE e.user_id = ? AND s.closed_at != 0 AND e.final_rank > 0`, userId).Scan(&rank); err != nil {
		return 0, fmt.Errorf("query best final pvp rank: %w", err)
	}

	return rank, nil
}

func (s *SQLiteStore) PvpMatchesPlayed(userId int64) (int64, error) {
	var matches int64
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM pvp_battles WHERE attacker_user_id = ? AND state = ?`,
		userId, model.PvpBattleStateFinished).Scan(&matches); err != nil {
		return 0, fmt.Errorf("query pvp matches played: %w", err)
	}

	return matches, nil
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

// Seasons already claimed by someone else are skipped, so only one caller wins a season.
func (s *SQLiteStore) ClaimPvpRewards(userId int64, seasons []store.PvpSeasonResult, mutate func(*store.UserState, []store.PvpSeasonResult)) (store.UserState, error) {
	return s.updateUserTx(userId, func(tx *sql.Tx, user *store.UserState) error {
		var claimed []store.PvpSeasonResult
		for _, result := range seasons {
			won, err := claimPvpSeason(tx, userId, result.SeasonId)
			if err != nil {
				return err
			}
			if won {
				claimed = append(claimed, result)
			}
		}

		mutate(user, claimed)

		return nil
	})
}

func claimPvpSeason(tx *sql.Tx, userId int64, seasonId int32) (bool, error) {
	res, err := tx.Exec(`UPDATE pvp_season_entries SET season_reward_claimed = 1
		WHERE season_id = ? AND user_id = ? AND season_reward_claimed = 0`, seasonId, userId)
	if err != nil {
		return false, fmt.Errorf("claim pvp season %d: %w", seasonId, err)
	}

	changed, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("claim pvp season %d rows: %w", seasonId, err)
	}

	return changed > 0, nil
}

func (s *SQLiteStore) EnsurePvpEntry(seasonId int32, userId int64, initialPoint int32, nowMillis int64) (store.PvpSeasonEntry, error) {
	return inTxResult(s.db, func(tx *sql.Tx) (store.PvpSeasonEntry, error) {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO pvp_season_entries (season_id, user_id, pvp_point, point_updated_at)
			VALUES (?, ?, ?, ?)`, seasonId, userId, initialPoint, nowMillis); err != nil {
			return store.PvpSeasonEntry{}, fmt.Errorf("insert pvp entry: %w", err)
		}

		entry, _, err := queryPvpEntry(tx, seasonId, userId)
		return entry, err
	})
}

func (s *SQLiteStore) PvpEntry(seasonId int32, userId int64) (store.PvpSeasonEntry, bool, error) {
	return queryPvpEntry(s.db, seasonId, userId)
}

func (s *SQLiteStore) PvpEntryCount(seasonId int32) (int, error) {
	return count(s.db, `SELECT (SELECT COUNT(*) FROM pvp_season_entries WHERE season_id = ?1)
		+ (SELECT COUNT(*) FROM pvp_bots WHERE season_id = ?1)`, seasonId)
}

func (s *SQLiteStore) PvpRankingPage(seasonId int32, rankFrom int32, limit int) ([]store.PvpRankingRow, error) {
	reach := int(rankFrom) - 1 + limit

	rows, err := s.db.Query(`SELECT pvp_point, user_id, bot_id, name, deck_power, most_powerful_costume_id FROM (
			SELECT * FROM (
				SELECT e.pvp_point, e.user_id, 0 AS bot_id, e.point_updated_at, '' AS name, 0 AS deck_power, 0 AS most_powerful_costume_id
				FROM pvp_season_entries e WHERE e.season_id = ?1 ORDER BY e.pvp_point DESC, e.point_updated_at, e.user_id LIMIT ?2)
			UNION ALL
			SELECT * FROM (
				SELECT b.pvp_point, 0, b.bot_id, 0, b.name, b.deck_power, b.most_powerful_costume_id
				FROM pvp_bots b WHERE b.season_id = ?1 ORDER BY b.pvp_point DESC, b.bot_id LIMIT ?2)
		)
		ORDER BY pvp_point DESC, bot_id != 0, point_updated_at, user_id, bot_id
		LIMIT ?3 OFFSET ?4`, seasonId, reach, limit, rankFrom-1)
	if err != nil {
		return nil, fmt.Errorf("query pvp ranking: %w", err)
	}
	defer rows.Close()

	ranking := []store.PvpRankingRow{}
	for rows.Next() {
		var row store.PvpRankingRow
		if err := rows.Scan(&row.PvpPoint, &row.UserId, &row.BotId, &row.Name, &row.DeckPower, &row.MostPowerfulCostumeId); err != nil {
			return nil, fmt.Errorf("scan pvp ranking row: %w", err)
		}
		ranking = append(ranking, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(ranking) == 0 {
		return ranking, nil
	}

	first, err := s.PvpRankForPoint(seasonId, ranking[0].PvpPoint)
	if err != nil {
		return nil, err
	}

	for i := range ranking {
		switch {
		case i == 0:
			ranking[i].Rank = first
		case ranking[i].PvpPoint == ranking[i-1].PvpPoint:
			ranking[i].Rank = ranking[i-1].Rank
		default:
			ranking[i].Rank = rankFrom + int32(i)
		}
	}

	return ranking, nil
}

func (s *SQLiteStore) PvpRankForPoint(seasonId int32, point int32) (int32, error) {
	var rank int32
	if err := s.db.QueryRow(`SELECT 1 + (SELECT COUNT(*) FROM pvp_season_entries WHERE season_id = ?1 AND pvp_point > ?2)
		+ (SELECT COUNT(*) FROM pvp_bots WHERE season_id = ?1 AND pvp_point > ?2)`,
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

func (s *SQLiteStore) PvpBotCandidates(seasonId int32, sameGrade store.PvpPointRange, excludedBotIds []int64, limit int) ([]store.PvpBotCandidate, error) {
	excluded := ""
	if len(excludedBotIds) > 0 {
		ids := make([]string, len(excludedBotIds))
		for i, id := range excludedBotIds {
			ids[i] = strconv.FormatInt(id, 10)
		}
		excluded = ` AND bot_id NOT IN (` + strings.Join(ids, ",") + `)`
	}

	inGrade := `season_id = ?1 AND pvp_point >= ?2 AND pvp_point < ?3` + excluded
	gradeSize, err := count(s.db, `SELECT COUNT(*) FROM pvp_bots WHERE `+inGrade, seasonId, sameGrade.Lower, sameGrade.Upper)
	if err != nil {
		return nil, err
	}

	var picked []store.PvpBotCandidate
	pick := func(query string, args ...any) error {
		rows, err := s.db.Query(query, args...)
		if err != nil {
			return fmt.Errorf("query pvp bot candidates: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var candidate store.PvpBotCandidate
			if err := rows.Scan(&candidate.BotId, &candidate.PvpPoint); err != nil {
				return fmt.Errorf("scan pvp bot candidate: %w", err)
			}
			picked = append(picked, candidate)
		}

		return rows.Err()
	}

	for _, offset := range rand.Perm(gradeSize)[:min(limit, gradeSize)] {
		if err := pick(`SELECT bot_id, pvp_point FROM pvp_bots WHERE `+inGrade+` ORDER BY pvp_point DESC LIMIT 1 OFFSET ?4`,
			seasonId, sameGrade.Lower, sameGrade.Upper, offset); err != nil {
			return nil, err
		}
	}
	if err := pick(`SELECT bot_id, pvp_point FROM pvp_bots WHERE season_id = ?1 AND pvp_point >= ?2`+excluded+` ORDER BY pvp_point, bot_id LIMIT ?3`,
		seasonId, sameGrade.Upper, limit); err != nil {
		return nil, err
	}
	if err := pick(`SELECT bot_id, pvp_point FROM pvp_bots WHERE season_id = ?1 AND pvp_point < ?2`+excluded+` ORDER BY pvp_point DESC, bot_id LIMIT ?3`,
		seasonId, sameGrade.Lower, limit); err != nil {
		return nil, err
	}

	ranks := map[int32]int32{}
	for i := range picked {
		rank, known := ranks[picked[i].PvpPoint]
		if !known {
			if rank, err = s.PvpRankForPoint(seasonId, picked[i].PvpPoint); err != nil {
				return nil, err
			}
			ranks[picked[i].PvpPoint] = rank
		}
		picked[i].Rank = rank
	}

	return picked, nil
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

func (s *SQLiteStore) PvpBotLadderExists(seasonId int32) (bool, error) {
	return exists(s.db, `SELECT 1 FROM pvp_bots WHERE season_id = ? LIMIT 1`, seasonId)
}

func (s *SQLiteStore) CreatePvpBotLadder(seasonId int32, bots []store.PvpBot) error {
	return inTx(s.db, func(tx *sql.Tx) error {
		created, err := exists(tx, `SELECT 1 FROM pvp_bots WHERE season_id = ? LIMIT 1`, seasonId)
		if err != nil {
			return err
		}
		if created {
			return nil
		}

		var lastBotId int64
		if err := tx.QueryRow(`SELECT MAX(?1, COALESCE((SELECT MAX(bot_id) FROM pvp_bots), 0),
				COALESCE((SELECT MAX(defender_bot_id) FROM pvp_battles), 0))`, store.PvpBotIdBase).Scan(&lastBotId); err != nil {
			return fmt.Errorf("allocate pvp bot ids: %w", err)
		}

		if _, err := tx.Exec(`DELETE FROM pvp_bots WHERE season_id != ?
			AND NOT EXISTS (SELECT 1 FROM pvp_matchings m WHERE m.bot_id = pvp_bots.bot_id)
			AND NOT EXISTS (SELECT 1 FROM pvp_battles b WHERE b.defender_bot_id = pvp_bots.bot_id)`, seasonId); err != nil {
			return fmt.Errorf("delete old pvp bots: %w", err)
		}

		insert, err := tx.Prepare(`INSERT INTO pvp_bots (bot_id, season_id, name, level, pvp_point, deck_power,
				most_powerful_costume_id, costume_ids, main_weapon_attribute_types, deck)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
		if err != nil {
			return fmt.Errorf("prepare pvp bot insert: %w", err)
		}
		defer insert.Close()

		for i, bot := range bots {
			costumeIds, err := json.Marshal(bot.CostumeIds)
			if err != nil {
				return fmt.Errorf("encode bot costume ids: %w", err)
			}
			attributeTypes, err := json.Marshal(bot.MainWeaponAttributeTypes)
			if err != nil {
				return fmt.Errorf("encode bot attribute types: %w", err)
			}

			if _, err := insert.Exec(lastBotId+int64(i)+1, seasonId, bot.Name, bot.Level, bot.PvpPoint, bot.DeckPower,
				bot.MostPowerfulCostumeId, string(costumeIds), string(attributeTypes), bot.Deck); err != nil {
				return fmt.Errorf("insert pvp bot: %w", err)
			}
		}

		return nil
	})
}

func queryPvpBot(q queryer, botId int64) (store.PvpBot, bool, error) {
	var bot store.PvpBot
	var costumeIds, attributeTypes string
	err := q.QueryRow(`SELECT bot_id, season_id, name, level, pvp_point, deck_power, most_powerful_costume_id,
			costume_ids, main_weapon_attribute_types
		FROM pvp_bots WHERE bot_id = ?`, botId).Scan(&bot.BotId, &bot.SeasonId, &bot.Name, &bot.Level, &bot.PvpPoint,
		&bot.DeckPower, &bot.MostPowerfulCostumeId, &costumeIds, &attributeTypes)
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

func (s *SQLiteStore) PvpBotDeck(botId int64) ([]byte, bool, error) {
	var deck []byte
	err := s.db.QueryRow(`SELECT deck FROM pvp_bots WHERE bot_id = ?`, botId).Scan(&deck)
	if err == sql.ErrNoRows {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("query pvp bot deck: %w", err)
	}

	return deck, true, nil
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
			start.SeasonId, start.AttackerUserId, defenderUserId, start.DefenderBotId, model.PvpBattleStateInProgress, start.StartedAt,
			start.AttackerDeckPower, string(attackerCostumes), start.DefenderDeckPower, string(defenderCostumes))
		if err != nil {
			return 0, fmt.Errorf("insert pvp battle: %w", err)
		}

		return res.LastInsertId()
	})
}

func (s *SQLiteStore) PvpInProgressBattle(attackerUserId int64) (store.PvpBattle, bool, error) {
	battle, err := scanPvpBattle(s.db.QueryRow(`SELECT `+pvpBattleColumns+` FROM pvp_battles
		WHERE attacker_user_id = ? AND state = ? ORDER BY battle_id DESC LIMIT 1`, attackerUserId, model.PvpBattleStateInProgress))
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
		if battle.State != model.PvpBattleStateInProgress {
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
		state := model.PvpBattleStateVoid

		if !result.Void {
			if !attackerFound || !defenderFound {
				return store.PvpBattleResult{}, fmt.Errorf("pvp battle %d: attacker or defender has no entry in season %d: %w", battleId, battle.SeasonId, store.ErrNotFound)
			}
			state = model.PvpBattleStateFinished

			result.AttackerAfterPoint, result.DefenderAfterPoint = settle(attacker.PvpPoint, defender.PvpPoint, attackerWon)

			if err := recordPvpAttack(tx, battle, result.AttackerAfterPoint, attackerWon, nowMillis); err != nil {
				return store.PvpBattleResult{}, err
			}
			if battle.DefenderUserId != 0 {
				if err := recordPvpDefense(tx, battle, defender.PvpPoint, result.DefenderAfterPoint, attackerWon, nowMillis); err != nil {
					return store.PvpBattleResult{}, err
				}
			} else if _, err := tx.Exec(`UPDATE pvp_bots SET pvp_point = ? WHERE bot_id = ?`, result.DefenderAfterPoint, battle.DefenderBotId); err != nil {
				return store.PvpBattleResult{}, fmt.Errorf("update pvp bot points: %w", err)
			}

			if result.AttackerAfterRank, err = queryPvpRank(tx, battle.SeasonId, battle.AttackerUserId); err != nil {
				return store.PvpBattleResult{}, err
			}
			if battle.DefenderUserId != 0 {
				if result.DefenderAfterRank, err = queryPvpRank(tx, battle.SeasonId, battle.DefenderUserId); err != nil {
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
		ORDER BY finished_at DESC, battle_id DESC LIMIT ?`, userId, seasonId, model.PvpBattleStateFinished, limit)
}

func (s *SQLiteStore) PvpDefenseLog(userId int64, seasonId int32, limit int) ([]store.PvpBattle, error) {
	return queryPvpBattles(s, `SELECT `+pvpBattleColumns+` FROM pvp_battles
		WHERE defender_user_id = ? AND season_id = ? AND state = ?
		ORDER BY finished_at DESC, battle_id DESC LIMIT ?`, userId, seasonId, model.PvpBattleStateFinished, limit)
}

func (s *SQLiteStore) SettlePvpWeeks(currentWeeklyVersion, nowMillis int64) error {
	return inTx(s.db, func(tx *sql.Tx) error {
		rows, err := tx.Query(`SELECT DISTINCT weekly_version FROM pvp_battles
			WHERE state = ? AND weekly_version > 0 AND weekly_version < ?
				AND weekly_version NOT IN (SELECT weekly_version FROM pvp_weekly_settlements)
			ORDER BY weekly_version`, model.PvpBattleStateFinished, currentWeeklyVersion)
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
				weeklyVersion, model.PvpBattleStateFinished); err != nil {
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

func (s *SQLiteStore) PvpPendingWeeklyStandings(userId int64) ([]store.PvpWeeklyStanding, error) {
	rows, err := s.db.Query(`SELECT s.weekly_version, s.season_id, s.final_point, s.final_rank FROM pvp_weekly_standings s
		WHERE s.user_id = ?1 AND NOT EXISTS (SELECT 1 FROM user_pvp_weekly_results r
			WHERE r.user_id = s.user_id AND r.pvp_weekly_version = s.weekly_version)
		ORDER BY s.weekly_version`, userId)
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
