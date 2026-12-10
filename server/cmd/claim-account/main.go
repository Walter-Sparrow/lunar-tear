package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"time"

	"lunar-tear/server/internal/database"
)

func main() {
	dbPath := flag.String("db", "db/game.db", "SQLite database path")
	targetUser := flag.Int64("target-user-id", 0, "user_id of the account to keep")
	targetPlayer := flag.Int64("target-player-id", 0, "player_id of the account to keep")
	targetName := flag.String("target-name", "", "In-game name of the account to keep (must match exactly one account)")
	claimantUser := flag.Int64("claimant-user-id", 0, "user_id of the new account whose uuid the kept account takes over; it is deleted")
	claimantPlayer := flag.Int64("claimant-player-id", 0, "player_id of the new account whose uuid the kept account takes over; it is deleted")
	yes := flag.Bool("yes", false, "Apply the change; without it only the plan is printed")
	flag.Parse()

	db, err := database.Open(*dbPath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	target, err := resolve(db, "target", *targetUser, *targetPlayer, *targetName)
	if err != nil {
		log.Fatal(err)
	}
	claimant, err := resolve(db, "claimant", *claimantUser, *claimantPlayer, "")
	if err != nil {
		log.Fatal(err)
	}
	if target.UserId == claimant.UserId {
		log.Fatalf("target and claimant are the same account (user_id=%d)", target.UserId)
	}

	fmt.Printf("keep:   %s\n", target)
	fmt.Printf("delete: %s\n", claimant)
	fmt.Printf("the kept account takes the uuid of the deleted one and loses its sessions\n")

	if !*yes {
		fmt.Println("nothing changed; pass --yes to apply")
		return
	}

	backup := database.BackupPath(*dbPath, time.Now())
	if err := database.Backup(db, backup); err != nil {
		log.Fatalf("back up database: %v", err)
	}
	fmt.Printf("backup: %s\n", backup)

	tx, err := db.Begin()
	if err != nil {
		log.Fatalf("begin transaction: %v", err)
	}
	defer tx.Rollback()

	if err := database.DeleteUser(tx, claimant.UserId); err != nil {
		log.Fatalf("delete claimant: %v", err)
	}

	if _, err := tx.Exec(`UPDATE users SET uuid = ? WHERE user_id = ?`, claimant.Uuid, target.UserId); err != nil {
		log.Fatalf("update target uuid: %v", err)
	}

	if _, err := tx.Exec(`DELETE FROM sessions WHERE user_id = ?`, target.UserId); err != nil {
		log.Fatalf("delete stale sessions: %v", err)
	}

	if err := tx.Commit(); err != nil {
		log.Fatalf("commit: %v", err)
	}

	fmt.Printf("claimed account:\n")
	fmt.Printf("  user %d (%s): uuid changed %s -> %s\n", target.UserId, target.Name, target.Uuid, claimant.Uuid)
	fmt.Printf("  user %d: deleted\n", claimant.UserId)
}

func resolve(db *sql.DB, role string, userId, playerId int64, name string) (database.UserSummary, error) {
	var column string
	var value any
	given := 0

	if userId != 0 {
		column, value = "user_id", userId
		given++
	}
	if playerId != 0 {
		column, value = "player_id", playerId
		given++
	}
	if name != "" {
		column, value = "name", name
		given++
	}
	if given != 1 {
		return database.UserSummary{}, fmt.Errorf("%s: pass exactly one of --%s-user-id, --%s-player-id (the target also takes --target-name)", role, role, role)
	}

	user, err := database.FindOneUser(db, column, value)
	if err != nil {
		return database.UserSummary{}, fmt.Errorf("%s: %w", role, err)
	}

	return user, nil
}
