package health_test

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/health"
)

func TestCheckStableShape(t *testing.T) {
	t.Parallel()
	h := health.Check(1763520000)
	if !h.OK {
		t.Fatal("expected ok=true")
	}
	if h.TS != 1763520000 {
		t.Fatalf("expected fixed ts, got %d", h.TS)
	}
	if !strings.HasPrefix(h.Runtime, "go") {
		t.Fatalf("unexpected runtime %q", h.Runtime)
	}
}

func TestCheckDefaultsToNow(t *testing.T) {
	t.Parallel()
	before := int64(1763520000)
	h := health.Check(0)
	if h.TS < before {
		t.Fatalf("expected ts >= %d, got %d", before, h.TS)
	}
}
