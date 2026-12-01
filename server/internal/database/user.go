package database

import (
	"database/sql"
	"fmt"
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
