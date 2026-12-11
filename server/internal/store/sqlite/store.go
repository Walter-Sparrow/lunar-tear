package sqlite

import (
	"database/sql"
	"time"

	"lunar-tear/server/internal/store"
)

type SQLiteStore struct {
	db        *sql.DB
	clock     store.Clock
	userLocks keyedMutex
	onUpdate  store.UserUpdateHook
}

var (
	_ store.UserRepository    = (*SQLiteStore)(nil)
	_ store.SessionRepository = (*SQLiteStore)(nil)
	_ store.FriendRepository  = (*SQLiteStore)(nil)
	_ store.PvpRepository     = (*SQLiteStore)(nil)
)

func New(db *sql.DB, clock store.Clock) *SQLiteStore {
	if clock == nil {
		clock = time.Now
	}
	return &SQLiteStore{db: db, clock: clock}
}

func (s *SQLiteStore) SetUserUpdateHook(hook store.UserUpdateHook) {
	s.onUpdate = hook
}
