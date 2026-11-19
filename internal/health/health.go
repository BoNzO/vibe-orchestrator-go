// Package health reports a minimal runtime health snapshot.
package health

import (
	"runtime"
	"time"
)

// Status is a minimal health payload. Pass now != 0 in tests
// for a deterministic timestamp.
type Status struct {
	OK      bool
	Runtime string
	TS      int64
}

// Check returns the current health snapshot.
func Check(now int64) Status {
	ts := now
	if ts == 0 {
		ts = time.Now().Unix()
	}
	return Status{OK: true, Runtime: runtime.Version(), TS: ts}
}
