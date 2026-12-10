package database

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

const backupTimeLayout = "20060102T150405Z"

func BackupPath(dbPath string, now time.Time) string {
	return fmt.Sprintf("%s.%s.bak", dbPath, now.UTC().Format(backupTimeLayout))
}

func Backup(db *sql.DB, dest string) error {
	escaped := strings.ReplaceAll(dest, "'", "''")
	if _, err := db.Exec(fmt.Sprintf("VACUUM INTO '%s'", escaped)); err != nil {
		return fmt.Errorf("backup to %s: %w", dest, err)
	}

	return nil
}

var ErrInUse = errors.New("database is in use by another process")

// A WAL database cannot leave WAL mode while another connection holds it, which also covers an idle server.
func RequireIdle(path string) error {
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(0)")
	if err != nil {
		return fmt.Errorf("open sqlite %q: %w", path, err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)

	var mode string
	if err := db.QueryRow(`PRAGMA journal_mode=DELETE`).Scan(&mode); err != nil {
		return fmt.Errorf("%w: %v", ErrInUse, err)
	}
	if !strings.EqualFold(mode, "delete") {
		return fmt.Errorf("%w: journal mode stays %s", ErrInUse, mode)
	}

	if _, err := db.Exec(`BEGIN EXCLUSIVE`); err != nil {
		return fmt.Errorf("%w: %v", ErrInUse, err)
	}
	if _, err := db.Exec(`ROLLBACK`); err != nil {
		return fmt.Errorf("release exclusive lock: %w", err)
	}

	return nil
}
