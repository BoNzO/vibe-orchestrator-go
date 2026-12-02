package storage

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func readonlyFixture(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "journal.db")
	db, err := Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestOpenReadOnlyRejectsInvalidAndPendingSidecars(t *testing.T) {
	if _, err := OpenReadOnly(""); err == nil {
		t.Fatal("empty path accepted")
	}
	if _, err := OpenReadOnly(t.TempDir()); err == nil {
		t.Fatal("directory accepted")
	}
	path := readonlyFixture(t)
	link := filepath.Join(t.TempDir(), "link.db")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenReadOnly(link); err == nil {
		t.Fatal("symlink accepted")
	}
	if err := os.WriteFile(path+"-wal", []byte("pending"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenReadOnly(path); !errors.Is(err, ErrJournalWALPending) {
		t.Fatalf("non-empty WAL accepted: %v", err)
	}
}

func TestReadOnlyUnchangedRejectsAppearanceAndReplacement(t *testing.T) {
	path := readonlyFixture(t)
	ro, err := OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ro.Close() }()
	if err := os.WriteFile(path+"-wal", nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := ro.ReadOnlyUnchanged(); !errors.Is(err, ErrJournalWALPending) {
		t.Fatalf("late zero-length WAL accepted: %v", err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := ro.ReadOnlyUnchanged(); !errors.Is(err, ErrJournalWALPending) {
		t.Fatalf("replaced journal accepted: %v", err)
	}
	db, err := Open(filepath.Join(t.TempDir(), "writable.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.ReadOnlyUnchanged(); err == nil {
		t.Fatal("writable handle accepted as snapshot")
	}
}
