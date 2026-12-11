package sqlite

import (
	"database/sql"
	"fmt"

	"lunar-tear/server/internal/database"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
)

func (s *SQLiteStore) CreateUser(uuid string, platform model.ClientPlatform) (int64, error) {
	return inTxResult(s.db, func(tx *sql.Tx) (int64, error) {
		nowMillis := s.clock().UnixMilli()

		res, err := tx.Exec(`INSERT INTO users (uuid, player_id, os_type, platform_type, user_restriction_type,
			register_datetime, game_start_datetime, latest_version, birth_year, birth_month,
			backup_token, charge_money_this_month) VALUES (?, 0, ?, ?, 0, ?, ?, 0, 2000, 1, 'mock-backup-token', 0)`,
			uuid, platform.OsType, platform.PlatformType, nowMillis, nowMillis)
		if err != nil {
			return 0, fmt.Errorf("insert user: %w", err)
		}
		userId, err := res.LastInsertId()
		if err != nil {
			return 0, fmt.Errorf("last insert id: %w", err)
		}

		if _, err := tx.Exec(`UPDATE users SET player_id = ? WHERE user_id = ?`, userId, userId); err != nil {
			return 0, fmt.Errorf("update player_id: %w", err)
		}

		user := store.SeedUserState(userId, uuid, nowMillis, platform)
		if err := writeUserState(tx, userId, user); err != nil {
			return 0, fmt.Errorf("write seed state: %w", err)
		}

		return userId, nil
	})
}

func (s *SQLiteStore) GetUserByUUID(uuid string) (int64, error) {
	return queryUserId(s.db, `SELECT user_id FROM users WHERE uuid = ?`, uuid)
}

func (s *SQLiteStore) GetUserByPlayerId(playerId int64) (int64, error) {
	return queryUserId(s.db, `SELECT user_id FROM users WHERE player_id = ?`, playerId)
}

func (s *SQLiteStore) GetPlayerIds(userIds []int64) (map[int64]int64, error) {
	if len(userIds) == 0 {
		return map[int64]int64{}, nil
	}

	in, args := inClause(userIds)
	playerIds, err := queryByUserId[int64](s.db, `SELECT user_id, player_id FROM users WHERE user_id IN (`+in+`)`, args...)
	if err != nil {
		return nil, fmt.Errorf("query player ids: %w", err)
	}

	return playerIds, nil
}

// ImportUser replaces all data for u.UserId in the database with the
// contents of u.  Any pre-existing rows for that user are deleted first;
// the linked facebook_id is kept.
func (s *SQLiteStore) ImportUser(u *store.UserState) error {
	defer s.userLocks.lock(u.UserId)()

	return inTx(s.db, func(tx *sql.Tx) error { return replaceUser(tx, u) })
}

func replaceUser(tx *sql.Tx, u *store.UserState) error {
	uid := u.UserId

	var facebookId sql.NullInt64
	err := tx.QueryRow(`SELECT facebook_id FROM users WHERE user_id = ?`, uid).Scan(&facebookId)
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("read facebook_id: %w", err)
	}

	if err := database.DeleteUser(tx, uid); err != nil {
		return err
	}

	if _, err := tx.Exec(`INSERT INTO users (user_id, uuid, player_id, os_type, platform_type,
		user_restriction_type, register_datetime, game_start_datetime, latest_version,
		birth_year, birth_month, backup_token, charge_money_this_month, facebook_id)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		uid, u.Uuid, u.PlayerId, u.OsType, u.PlatformType, u.UserRestrictionType,
		u.RegisterDatetime, u.GameStartDatetime, u.LatestVersion,
		u.BirthYear, u.BirthMonth, u.BackupToken, u.ChargeMoneyThisMonth, facebookId); err != nil {
		return fmt.Errorf("insert user: %w", err)
	}

	if err := writeUserState(tx, uid, u); err != nil {
		return fmt.Errorf("write user state: %w", err)
	}
	return nil
}

func (s *SQLiteStore) SetFacebookId(userId int64, facebookId int64) error {
	_, err := s.db.Exec(`UPDATE users SET facebook_id = ? WHERE user_id = ?`, facebookId, userId)
	if err != nil {
		return fmt.Errorf("set facebook_id: %w", err)
	}
	return nil
}

func (s *SQLiteStore) GetUserByFacebookId(facebookId int64) (int64, error) {
	return queryUserId(s.db, `SELECT user_id FROM users WHERE facebook_id = ?`, facebookId)
}

func (s *SQLiteStore) GetFacebookId(userId int64) (int64, error) {
	var fbId sql.NullInt64
	err := s.db.QueryRow(`SELECT facebook_id FROM users WHERE user_id = ?`, userId).Scan(&fbId)
	if err != nil {
		return 0, store.ErrNotFound
	}
	return fbId.Int64, nil
}

func (s *SQLiteStore) ClearFacebookId(userId int64) error {
	_, err := s.db.Exec(`UPDATE users SET facebook_id = NULL WHERE user_id = ?`, userId)
	if err != nil {
		return fmt.Errorf("clear facebook_id: %w", err)
	}
	return nil
}

func (s *SQLiteStore) UpdateUUID(userId int64, newUuid string) error {
	_, err := s.db.Exec(`UPDATE users SET uuid = ? WHERE user_id = ?`, newUuid, userId)
	if err != nil {
		return fmt.Errorf("update uuid: %w", err)
	}
	return nil
}

// mutate must not call UpdateUser or ImportUser for the same user: the per-user lock is not reentrant.
func (s *SQLiteStore) UpdateUser(userId int64, mutate func(*store.UserState)) (store.UserState, error) {
	return s.updateUserTx(userId, func(_ *sql.Tx, user *store.UserState) error {
		mutate(user)
		return nil
	})
}

func (s *SQLiteStore) updateUserTx(userId int64, prepare func(*sql.Tx, *store.UserState) error) (store.UserState, error) {
	defer s.userLocks.lock(userId)()

	before, err := s.LoadUser(userId)
	if err != nil {
		return store.UserState{}, err
	}

	after := store.CloneUserState(before)

	err = inTx(s.db, func(tx *sql.Tx) error {
		if err := prepare(tx, &after); err != nil {
			return err
		}
		if s.onUpdate != nil {
			s.onUpdate(&before, &after, s.clock())
		}
		if err := diffAndSave(tx, userId, &before, &after); err != nil {
			return fmt.Errorf("diff and save: %w", err)
		}
		return nil
	})
	if err != nil {
		return store.UserState{}, err
	}

	return after, nil
}
