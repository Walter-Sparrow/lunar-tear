package sqlite

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"time"

	"lunar-tear/server/internal/store"
)

func (s *SQLiteStore) CreateSession(uuid string, ttl time.Duration) (store.SessionState, error) {
	userId, err := s.GetUserByUUID(uuid)
	if err != nil {
		return store.SessionState{}, store.ErrNotFound
	}

	now := s.clock()
	keyBytes := make([]byte, 16)
	if _, err := rand.Read(keyBytes); err != nil {
		return store.SessionState{}, fmt.Errorf("generate session key: %w", err)
	}
	sessionKey := hex.EncodeToString(keyBytes)
	expireAt := now.Add(ttl)

	err = inTx(s.db, func(tx *sql.Tx) error {
		if _, err := tx.Exec(`DELETE FROM sessions WHERE user_id = ? AND julianday(expire_at) < julianday(?)`,
			userId, now.Format(time.RFC3339Nano)); err != nil {
			return fmt.Errorf("delete expired sessions: %w", err)
		}

		if _, err := tx.Exec(`INSERT INTO sessions (session_key, user_id, uuid, expire_at) VALUES (?, ?, ?, ?)`,
			sessionKey, userId, uuid, expireAt.Format(time.RFC3339Nano)); err != nil {
			return fmt.Errorf("insert session: %w", err)
		}

		return nil
	})
	if err != nil {
		return store.SessionState{}, err
	}

	return store.SessionState{
		SessionKey: sessionKey,
		UserId:     userId,
		Uuid:       uuid,
		ExpireAt:   expireAt,
	}, nil
}

func (s *SQLiteStore) ResolveUserId(sessionKey string) (int64, error) {
	var userId int64
	var expireStr string
	err := s.db.QueryRow(
		`SELECT user_id, expire_at FROM sessions WHERE session_key = ?`, sessionKey,
	).Scan(&userId, &expireStr)
	if err != nil {
		return 0, store.ErrNotFound
	}

	expireAt, err := time.Parse(time.RFC3339Nano, expireStr)
	if err != nil {
		return 0, store.ErrNotFound
	}
	if s.clock().After(expireAt) {
		return 0, store.ErrNotFound
	}

	return userId, nil
}

func (s *SQLiteStore) DeleteOtherSessions(userId int64, keepUuid string) error {
	if _, err := s.db.Exec(`DELETE FROM sessions WHERE user_id = ? AND uuid != ?`, userId, keepUuid); err != nil {
		return fmt.Errorf("delete other sessions: %w", err)
	}

	return nil
}
