package orchestrator

import (
	"context"
	"errors"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func drainDB(t *testing.T) *storage.DB {
	t.Helper()
	ctx := context.Background()
	db, err := storage.Open(t.TempDir()+"/state.db", nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run-d", "running", "h", "prd"); err != nil {
		t.Fatal(err)
	}
	return db
}

func drainEvents(t *testing.T, db *storage.DB) map[string]int {
	t.Helper()
	events, err := db.ListEventsAfter(context.Background(), db, "run-d", 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]int{}
	for _, e := range events {
		out[e.Type]++
	}
	return out
}

// FM-19: a verified stop records requested+verified and never an ambiguous
// claim.
func TestDrainAttemptRecordsVerifiedStop(t *testing.T) {
	db := drainDB(t)
	if err := DrainAttempt(context.Background(), db, "run-d", "", "c", "sigterm", func(context.Context) error { return nil }); err != nil {
		t.Fatal(err)
	}
	got := drainEvents(t, db)
	if got["execution.drain.requested"] != 1 || got["execution.drain.verified"] != 1 || got["execution.drain.ambiguous"] != 0 {
		t.Fatalf("events: %v", got)
	}
}

// FM-18/20: writers that remain (or an unreadable oracle) are ambiguous: the
// drain fails closed and declares nothing verified.
func TestDrainAttemptAmbiguousNeverClaimsVerified(t *testing.T) {
	db := drainDB(t)
	err := DrainAttempt(context.Background(), db, "run-d", "", "c", "sigterm", func(context.Context) error {
		return errors.New("offline quiesce: writers remain")
	})
	if err == nil {
		t.Fatal("ambiguous drain reported success")
	}
	got := drainEvents(t, db)
	if got["execution.drain.verified"] != 0 || got["execution.drain.ambiguous"] != 1 {
		t.Fatalf("events: %v", got)
	}
}

// A drain must still run when the journal is unavailable: it stops writers and
// makes no persistence claim.
func TestDrainAttemptWithoutJournalStillQuiesces(t *testing.T) {
	called := false
	err := DrainAttempt(context.Background(), nil, "run-d", "", "c", "sigterm", func(context.Context) error {
		called = true
		return nil
	})
	if err != nil || !called {
		t.Fatalf("drain without journal: called=%v err=%v", called, err)
	}
	if err := DrainAttempt(context.Background(), nil, "run-d", "", "c", "sigterm", nil); err == nil {
		t.Fatal("missing oracle accepted")
	}
}

// TM-09: a missing progress observation is declared, and an existing one is
// measured, so a drain record can never show a false zero.
func TestProgressAgeDeclaresMissingObservation(t *testing.T) {
	db := drainDB(t)
	if _, observed := ProgressAge(context.Background(), db, "run-d"); observed {
		t.Fatal("missing event reported as observed")
	}
	if err := db.AppendEvent(context.Background(), db, "run-d", "", "run.started", "orchestrator", "{}", "c"); err != nil {
		t.Fatal(err)
	}
	age, observed := ProgressAge(context.Background(), db, "run-d")
	if !observed || age < 0 {
		t.Fatalf("age=%v observed=%v", age, observed)
	}
	if _, observed := ProgressAge(context.Background(), nil, "run-d"); observed {
		t.Fatal("nil journal reported observed")
	}
}
