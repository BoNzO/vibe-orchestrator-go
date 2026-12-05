package runtimeauthority

import (
	"context"
	"errors"
	"testing"
)

func TestStorageJournalAuditMapsGuestWorkspace(t *testing.T) {
	called := false
	j := (&StorageJournal{}).WithResourcePath(func(path string) (string, error) {
		if path != "/fence/source" {
			return "", errors.New("outside guest scope")
		}
		return "/host/fixture/source", nil
	}).WithAuditIdle(func(_ context.Context, path string) error {
		called = true
		if path != "/host/fixture/source" {
			t.Fatalf("host audit got guest path: %s", path)
		}
		return nil
	})
	if err := j.AuditIdle(context.Background(), "/fence/source"); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("audit skipped")
	}
	called = false
	if err := j.AuditIdle(context.Background(), "/outside"); err == nil || called {
		t.Fatal("invalid mapping reached audit")
	}
}
