//go:build windows

package cli

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsContinuityIdentityAndLock(t *testing.T) {
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.db"), filepath.Join(dir, "b.db")
	for _, path := range []string{a, b} {
		if err := os.WriteFile(path, []byte("journal"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	va, ia, err := identityOf(a)
	if err != nil {
		t.Fatal(err)
	}
	vb, ib, err := identityOf(b)
	if err != nil {
		t.Fatal(err)
	}
	if va == vb && ia == ib {
		t.Fatal("distinct journals have the same identity")
	}
	lock, err := acquireContinuityLock(filepath.Join(dir, "domain"))
	if err != nil {
		t.Fatal(err)
	}
	if err := lock.release(); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(a)
	if err != nil {
		t.Fatal(err)
	}
	if credentialOwnedByCurrentUser(info) {
		t.Fatal("Windows credential ownership was assumed from POSIX mode")
	}
}
