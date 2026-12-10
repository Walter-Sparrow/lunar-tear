package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"

	"lunar-tear/server/internal/database"
)

const (
	gameDBPath   = "db/game.db"
	backupDir    = "db/backups"
	backupSuffix = ".bak"
)

const banner = `
  _                        _____
 | |  _  _ _ _  __ _ _ _  |_   _|___ __ _ _ _
 | |_| || | ' \/ _` + "`" + ` | '_|   | |/ -_)/ _` + "`" + ` | '_|
 |____\_,_|_||_\__,_|_|     |_|\___|\__,_|_|

 ╭──────────────────────────────╮
 │   RESTORE                    │
 ╰──────────────────────────────╯
`

func main() {
	lipgloss.EnableLegacyWindowsANSI(os.Stdout)
	lipgloss.EnableLegacyWindowsANSI(os.Stderr)
	fmt.Print(banner)

	chosen, ok := pickBackup()
	if !ok {
		return
	}
	if !confirmOverwrite(chosen) {
		fmt.Println("  cancelled — nothing changed")
		return
	}
	if err := doRestore(chosen); err != nil {
		fmt.Fprintf(os.Stderr, "  restore failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("  restored %s from %s\n", gameDBPath, chosen)
}

func pickBackup() (string, bool) {
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "  no backups found in", backupDir)
		return "", false
	}
	var backups []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasPrefix(e.Name(), "game.db.") && strings.HasSuffix(e.Name(), backupSuffix) {
			backups = append(backups, e.Name())
		}
	}
	if len(backups) == 0 {
		fmt.Fprintln(os.Stderr, "  no backups found in", backupDir)
		return "", false
	}
	sort.Slice(backups, func(i, j int) bool { return backups[i] > backups[j] })

	options := make([]huh.Option[string], 0, len(backups)+1)
	for _, name := range backups {
		options = append(options, huh.NewOption(name, name))
	}
	options = append(options, huh.NewOption("Cancel", ""))

	var chosen string
	if err := huh.NewSelect[string]().
		Title("Pick a backup to restore").
		Description("db/game.db will be replaced by the chosen file.").
		Options(options...).
		Value(&chosen).
		Run(); err != nil || chosen == "" {
		return "", false
	}
	return chosen, true
}

func confirmOverwrite(chosen string) bool {
	confirm := false
	if err := huh.NewConfirm().
		Title("Overwrite db/game.db?").
		Description(fmt.Sprintf(
			"This will REPLACE db/game.db with %s.\n"+
				"Any progress since that backup will be lost.\n"+
				"The current db/game.db is backed up to db/backups first.",
			chosen)).
		Affirmative("Yes, restore").
		Negative("Cancel").
		Value(&confirm).
		Run(); err != nil {
		return false
	}
	return confirm
}

func doRestore(chosen string) error {
	src := filepath.Join(backupDir, chosen)
	if _, err := os.Stat(src); errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%s no longer exists", src)
	}

	if _, err := os.Stat(gameDBPath); err == nil {
		if err := database.RequireIdle(gameDBPath); err != nil {
			return fmt.Errorf("%s is open, stop the server and the wizard first: %w", gameDBPath, err)
		}
		if err := backupCurrent(); err != nil {
			return err
		}
	}

	if err := replaceFile(src, gameDBPath); err != nil {
		return err
	}

	return nil
}

func backupCurrent() error {
	dest := filepath.Join(backupDir, "game.db."+time.Now().UTC().Format("20060102T150405Z")+backupSuffix)

	db, err := database.Open(gameDBPath)
	if err != nil {
		return fmt.Errorf("open current database: %w", err)
	}
	defer db.Close()

	if err := database.Backup(db, dest); err != nil {
		return fmt.Errorf("back up current database: %w", err)
	}
	fmt.Printf("  current database saved to %s\n", dest)

	return nil
}

// The copy lands in a temp file beside the target and is renamed over it, so an interrupted
// restore leaves the old database intact.
func replaceFile(src, dst string) error {
	if err := os.Remove(dst + "-wal"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.Remove(dst + "-shm"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	tmp, err := os.CreateTemp(filepath.Dir(dst), filepath.Base(dst)+".restore-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	if _, err := io.Copy(tmp, in); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	return os.Rename(tmp.Name(), dst)
}
