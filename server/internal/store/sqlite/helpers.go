package sqlite

import (
	"database/sql"
	"fmt"
	"strings"

	"lunar-tear/server/internal/store"
)

type queryer interface {
	QueryRow(query string, args ...any) *sql.Row
}

func inTx(db *sql.DB, fn func(*sql.Tx) error) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	return nil
}

func inTxResult[T any](db *sql.DB, fn func(*sql.Tx) (T, error)) (T, error) {
	var result T
	err := inTx(db, func(tx *sql.Tx) error {
		var err error
		result, err = fn(tx)
		return err
	})
	if err != nil {
		var zero T
		return zero, err
	}

	return result, nil
}

func exists(q queryer, query string, args ...any) (bool, error) {
	var one int
	err := q.QueryRow(query, args...).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("query exists: %w", err)
	}

	return true, nil
}

func count(q queryer, query string, args ...any) (int, error) {
	var n int
	if err := q.QueryRow(query, args...).Scan(&n); err != nil {
		return 0, fmt.Errorf("query count: %w", err)
	}
	return n, nil
}

func queryUserId(q queryer, query string, args ...any) (int64, error) {
	var userId int64
	err := q.QueryRow(query, args...).Scan(&userId)
	if err == sql.ErrNoRows {
		return 0, store.ErrNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("query user id: %w", err)
	}

	return userId, nil
}

func queryByUserId[V any](db *sql.DB, query string, args ...any) (map[int64]V, error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	values := map[int64]V{}
	for rows.Next() {
		var userId int64
		var value V
		if err := rows.Scan(&userId, &value); err != nil {
			return nil, err
		}
		values[userId] = value
	}

	return values, rows.Err()
}

func scanUserIds(rows *sql.Rows) ([]int64, error) {
	userIds := []int64{}
	for rows.Next() {
		var userId int64
		if err := rows.Scan(&userId); err != nil {
			return nil, fmt.Errorf("scan user id: %w", err)
		}
		userIds = append(userIds, userId)
	}

	return userIds, rows.Err()
}

func inClause(ids []int64) (string, []any) {
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return strings.TrimSuffix(strings.Repeat("?,", len(ids)), ","), args
}
