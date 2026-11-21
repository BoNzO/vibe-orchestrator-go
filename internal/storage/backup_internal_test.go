package storage

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
)

// A migration retried inside the same second (the busy retry loop) must
// not collide with the backup the previous attempt already wrote:
// VACUUM INTO refuses to overwrite, so a collision turns a transient
// lock into a permanent failure.
func TestMaybeBackupNeverCollides(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "state.db")
	db, err := Open(path, clock.Fixed{T: time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	before, err := filepath.Glob(path + ".bak.*")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.maybeBackup(); err != nil {
		t.Fatalf("second backup in the same second must not collide: %v", err)
	}
	after, err := filepath.Glob(path + ".bak.*")
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != len(before)+1 {
		t.Fatalf("expected one more backup, got %d -> %d", len(before), len(after))
	}
}
