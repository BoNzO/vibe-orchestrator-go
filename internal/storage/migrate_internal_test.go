package storage

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// isBusyError decides the SQLite retry loop: a false positive stalls
// startup for the whole deadline, a false negative fails migration on a
// transient lock. Both directions matter.
func TestIsBusyError(t *testing.T) {
	t.Parallel()
	busy := []error{
		errors.New("database is locked"),
		errors.New("database table is locked"),
		errors.New("database is busy"),
		errors.New("SQLITE_BUSY: busy"),
	}
	for _, err := range busy {
		if !isBusyError(err) {
			t.Errorf("must retry on %q", err)
		}
	}
	notBusy := []error{
		nil,
		errors.New("syntax error"),
		errors.New("no such table: runs"),
		errors.New("disk I/O error"),
	}
	for _, err := range notBusy {
		if isBusyError(err) {
			t.Errorf("must not retry on %v", err)
		}
	}
}

// A database written by a newer binary must be refused, never silently
// downgraded: opening it with an older binary would corrupt state.
func TestMigrateRefusesNewerDatabase(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	db, err := Open(dir+"/state.db", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	ctx := context.Background()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := db.sql.ExecContext(ctx,
		`INSERT INTO schema_migrations(version, applied_at) VALUES(?, 'x')`, currentVersion+1); err != nil {
		t.Fatal(err)
	}
	err = db.Migrate(ctx)
	if err == nil || !strings.Contains(err.Error(), "newer than binary") {
		t.Fatalf("newer database must be refused, got %v", err)
	}
}
