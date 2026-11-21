package storage

import (
	"errors"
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
