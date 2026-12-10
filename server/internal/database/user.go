package database

import (
	"database/sql"
	"fmt"
	"time"
)

type userReference struct {
	table  string
	column string
}

func userReferences(tx *sql.Tx) ([]userReference, error) {
	rows, err := tx.Query(`SELECT m.name, f."from" FROM sqlite_master m, pragma_foreign_key_list(m.name) f
		WHERE m.type = 'table' AND f."table" = 'users'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var refs []userReference
	for rows.Next() {
		var r userReference
		if err := rows.Scan(&r.table, &r.column); err != nil {
			return nil, err
		}
		refs = append(refs, r)
	}

	return refs, rows.Err()
}

func DeleteUser(tx *sql.Tx, userId int64) error {
	refs, err := userReferences(tx)
	if err != nil {
		return fmt.Errorf("list tables referencing users: %w", err)
	}

	for _, r := range refs {
		if _, err := tx.Exec(fmt.Sprintf(`DELETE FROM "%s" WHERE "%s" = ?`, r.table, r.column), userId); err != nil {
			return fmt.Errorf("delete from %s: %w", r.table, err)
		}
	}
	if _, err := tx.Exec(`DELETE FROM users WHERE user_id = ?`, userId); err != nil {
		return fmt.Errorf("delete user: %w", err)
	}

	return nil
}

type UserSummary struct {
	UserId            int64
	PlayerId          int64
	Uuid              string
	Name              string
	Level             int32
	LastLoginDatetime int64
}

func (u UserSummary) String() string {
	lastLogin := "never"
	if u.LastLoginDatetime > 0 {
		lastLogin = time.UnixMilli(u.LastLoginDatetime).UTC().Format(time.RFC3339)
	}

	return fmt.Sprintf("user_id=%d player_id=%d name=%q level=%d last_login=%s uuid=%s",
		u.UserId, u.PlayerId, u.Name, u.Level, lastLogin, u.Uuid)
}

var userSummaryColumns = map[string]string{
	"user_id":   "u.user_id",
	"player_id": "u.player_id",
	"name":      "p.name",
}

// FindUsers returns every user whose column (user_id, player_id or name) equals value.
func FindUsers(db *sql.DB, column string, value any) ([]UserSummary, error) {
	expr, ok := userSummaryColumns[column]
	if !ok {
		return nil, fmt.Errorf("unsupported user column %q", column)
	}

	rows, err := db.Query(`SELECT u.user_id, u.player_id, u.uuid, COALESCE(p.name, ''), COALESCE(s.level, 0),
		COALESCE(l.last_login_datetime, 0)
		FROM users u
		LEFT JOIN user_profile p ON p.user_id = u.user_id
		LEFT JOIN user_status s ON s.user_id = u.user_id
		LEFT JOIN user_login l ON l.user_id = u.user_id
		WHERE `+expr+` = ? ORDER BY u.user_id`, value)
	if err != nil {
		return nil, fmt.Errorf("query users by %s: %w", column, err)
	}
	defer rows.Close()

	var users []UserSummary
	for rows.Next() {
		var u UserSummary
		if err := rows.Scan(&u.UserId, &u.PlayerId, &u.Uuid, &u.Name, &u.Level, &u.LastLoginDatetime); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, u)
	}

	return users, rows.Err()
}

// FindOneUser fails unless exactly one user matches.
func FindOneUser(db *sql.DB, column string, value any) (UserSummary, error) {
	users, err := FindUsers(db, column, value)
	if err != nil {
		return UserSummary{}, err
	}
	if len(users) != 1 {
		return UserSummary{}, fmt.Errorf("%s=%v matches %d users, want exactly 1", column, value, len(users))
	}

	return users[0], nil
}
