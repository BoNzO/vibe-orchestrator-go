package podmanruntime

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A command killed by the runtime deadline must surface the context deadline,
// not an opaque "signal: killed" process error.
func TestCommandTimeoutReportsContextDeadline(t *testing.T) {
	script := filepath.Join(t.TempDir(), "podman")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nsleep 10\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	r := &Runtime{binary: script, timeout: 100 * time.Millisecond}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	start := time.Now()
	if _, err := r.command(ctx, "info"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err=%v want context deadline (elapsed=%s)", err, time.Since(start))
	}
	if time.Since(start) > 2*time.Second {
		t.Fatalf("timeout took %s", time.Since(start))
	}
}
