package clock_test

import (
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
)

func TestFixedReturnsInstant(t *testing.T) {
	t.Parallel()
	fixed := time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)
	c := clock.Fixed{T: fixed}
	if got := c.Now(); !got.Equal(fixed) {
		t.Fatalf("expected %v, got %v", fixed, got)
	}
}

func TestSystemReturnsNonZeroUTC(t *testing.T) {
	t.Parallel()
	got := clock.System{}.Now()
	if got.IsZero() {
		t.Fatal("expected non-zero time")
	}
	if got.Location() != time.UTC {
		t.Fatalf("expected UTC, got %v", got.Location())
	}
}
