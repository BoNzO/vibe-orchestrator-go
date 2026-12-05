//go:build windows

package runtimeauthority

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsJournalIdentityBindsFile(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.db"), filepath.Join(dir, "b.db")
	for _, path := range []string{a, b} {
		if err := os.WriteFile(path, []byte("journal"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	volumeA, idA, err := journalIdentity(a)
	if err != nil {
		t.Fatal(err)
	}
	volumeAgain, idAgain, err := journalIdentity(a)
	if err != nil {
		t.Fatal(err)
	}
	volumeB, idB, err := journalIdentity(b)
	if err != nil {
		t.Fatal(err)
	}
	if idA == 0 || volumeA != volumeAgain || idA != idAgain || (volumeA == volumeB && idA == idB) {
		t.Fatalf("journal file identity is not stable and distinct")
	}
}
