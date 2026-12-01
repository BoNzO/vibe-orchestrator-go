package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func TestContinuityRegistryBlocksWhileAnyJournalUnresolved(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".vibe-execution-continuity.json")
	if blocked, _ := blocksRunPlan(mustContinuity(t, path)); blocked {
		t.Fatal("empty registry blocked")
	}
	if err := updateContinuity(path, filepath.Join(dir, "a.db"), "clean"); err != nil {
		t.Fatal(err)
	}
	if blocked, _ := blocksRunPlan(mustContinuity(t, path)); blocked {
		t.Fatal("clean registry blocked")
	}
	if err := updateContinuity(path, filepath.Join(dir, "a.db"), "unresolved"); err != nil {
		t.Fatal(err)
	}
	if blocked, journal := blocksRunPlan(mustContinuity(t, path)); !blocked || journal != filepath.Join(dir, "a.db") {
		t.Fatalf("unresolved journal did not block: blocked=%v journal=%q", blocked, journal)
	}
	if err := updateContinuity(path, filepath.Join(dir, "a.db"), "active"); err != nil {
		t.Fatal(err)
	}
	if blocked, _ := blocksRunPlan(mustContinuity(t, path)); !blocked {
		t.Fatal("active journal did not block")
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("registry mode: %v %v", info, err)
	}
}

func mustContinuity(t *testing.T, path string) continuityRegistry {
	t.Helper()
	reg, err := loadContinuity(path)
	if err != nil {
		t.Fatal(err)
	}
	return reg
}

func TestContinuityRegistryRejectsUnsafeOrCorruptState(t *testing.T) {
	dir := t.TempDir()
	unsafe := filepath.Join(dir, "unsafe.json")
	if err := os.WriteFile(unsafe, []byte(`{"version":1,"domains":[]}`), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadContinuity(unsafe); err == nil {
		t.Fatal("group/world-readable registry accepted")
	}
	corrupt := filepath.Join(dir, "corrupt.json")
	if err := os.WriteFile(corrupt, []byte(`not-json`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadContinuity(corrupt); err == nil {
		t.Fatal("corrupt registry accepted")
	}
	relative := filepath.Join(dir, "relative.json")
	if err := os.WriteFile(relative, []byte(`{"version":1,"domains":[{"db":"relative","status":"unresolved"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadContinuity(relative); err == nil {
		t.Fatal("relative journal entry accepted")
	}
}

func TestJournalUnresolvedTracksAdmissionState(t *testing.T) {
	ctx := context.Background()
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if unresolved, err := journalUnresolved(ctx, db); err != nil || unresolved {
		t.Fatalf("fresh journal reported unresolved: %v %v", unresolved, err)
	}
	if _, err := db.QuarantineDomain(ctx, "manual", "unresolved"); err != nil {
		t.Fatal(err)
	}
	if unresolved, err := journalUnresolved(ctx, db); err != nil || !unresolved {
		t.Fatalf("open domain incident not unresolved: %v %v", unresolved, err)
	}
}

func TestContainRefusesCleanJournal(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dbPath := filepath.Join(root, "state.db")
	db, err := storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	_ = db.Close()
	domainRoot := filepath.Join(root, "authority")
	c := &command{out: &strings.Builder{}, err: &strings.Builder{}, offlineDomainRoot: domainRoot}
	if code := c.runOfflineContain(dbPath, domainRoot); code == ExitOK {
		t.Fatal("contain accepted a clean journal")
	}
	if _, err := os.Stat(continuityPath(domainRoot)); !os.IsNotExist(err) {
		t.Fatalf("contain wrote a registry for a clean journal: %v", err)
	}
}
