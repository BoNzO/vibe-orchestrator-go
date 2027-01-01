package campaign

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

type mutableClock struct {
	t time.Time
}

func (c *mutableClock) Now() time.Time { return c.t }

func testSlots() []Slot {
	return []Slot{
		{Slot: 1, Block: "P1-R1", Project: "P1", Repetition: 1, Position: 1, Arm: "A"},
		{Slot: 2, Block: "P1-R1", Project: "P1", Repetition: 1, Position: 2, Arm: "B"},
		{Slot: 3, Block: "P1-R1", Project: "P1", Repetition: 1, Position: 3, Arm: "C"},
	}
}

func testConfig(clock *mutableClock) Config {
	return Config{
		ID: "m5", ProtocolSHA256: strings.Repeat("a", 64),
		GlobalCapUSD: 10.70, PerRunCapUSD: 3.21,
		Deadline: clock.t.Add(time.Hour), Slots: testSlots(),
	}
}

func openLedgerWithClock(t *testing.T, c *mutableClock) (*Ledger, *storage.DB) {
	t.Helper()
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), c)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	l, err := New(db)
	if err != nil {
		t.Fatal(err)
	}
	return l, db
}
