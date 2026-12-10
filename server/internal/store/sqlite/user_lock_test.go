package sqlite

import (
	"context"
	"path/filepath"
	"sync"
	"testing"

	"lunar-tear/server/internal/database"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/store"
	"lunar-tear/server/migrations"
)

func TestUpdateUserSerializesOverlappingUpdates(t *testing.T) {
	db, err := database.Open(filepath.Join(t.TempDir(), "game.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer db.Close()

	if err := migrations.Up(context.Background(), db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	s := New(db, nil)
	userId, err := s.CreateUser("uuid-1", model.ClientPlatform{})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	before, err := s.LoadUser(userId)
	if err != nil {
		t.Fatalf("load user: %v", err)
	}

	const updates = 32
	var wg sync.WaitGroup
	for range updates {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.UpdateUser(userId, func(u *store.UserState) { u.Gem.FreeGem++ }); err != nil {
				t.Errorf("update user: %v", err)
			}
		}()
	}
	wg.Wait()

	after, err := s.LoadUser(userId)
	if err != nil {
		t.Fatalf("load user: %v", err)
	}
	if got, want := after.Gem.FreeGem, before.Gem.FreeGem+updates; got != want {
		t.Fatalf("free gem = %d, want %d", got, want)
	}
}

func TestKeyedMutexReleasesAfterPanic(t *testing.T) {
	var k keyedMutex

	func() {
		defer func() { _ = recover() }()
		unlock := k.lock(1)
		defer unlock()
		panic("mutate failed")
	}()

	k.lock(1)()
	if len(k.entries) != 0 {
		t.Fatalf("entries left behind: %d", len(k.entries))
	}
}
