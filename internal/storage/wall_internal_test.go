package storage

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
)

type mutableClock struct{ t time.Time }

func (c *mutableClock) Now() time.Time { return c.t }

func wallFixture(t *testing.T, semantics string) (*DB, *mutableClock, string) {
	t.Helper()
	ctx := context.Background()
	c := &mutableClock{t: time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)}
	db, err := Open(filepath.Join(t.TempDir(), "state.db"), clock.Clock(c))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run", "ready", "h", "p"); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateBudget(ctx, db, Budget{RunID: "run", MaxAttempts: 1, MaxReplans: 1, MaxWallSeconds: 900, MaxInputTokens: 1000, MaxOutputTokens: 1000, MaxCostUSD: 1, WallSemantics: semantics}); err != nil {
		t.Fatal(err)
	}
	return db, c, "run"
}

func account(t *testing.T, db *DB, c *mutableClock) Budget {
	t.Helper()
	var b Budget
	if err := db.Transact(context.Background(), func(ctx context.Context, conn Conn) error {
		var err error
		b, err = db.AccountWall(ctx, conn, "run", c.Now())
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return b
}

func TestWallCumulativePauseAndResume(t *testing.T) {
	db, c, _ := wallFixture(t, WallSemanticsActiveV2)
	c.t = c.t.Add(30 * time.Second)
	if b := account(t, db, c); b.WallConsumedSeconds != 30 {
		t.Fatalf("planning consumption=%d", b.WallConsumedSeconds)
	}
	if err := db.PauseWallBudget(context.Background(), "run", "quiescent owner wait"); err != nil {
		t.Fatal(err)
	}
	c.t = c.t.Add(21 * time.Minute)
	if b := account(t, db, c); b.WallConsumedSeconds != 30 {
		t.Fatalf("owner wait consumed wall: %d", b.WallConsumedSeconds)
	}
	if err := db.Transact(context.Background(), func(ctx context.Context, conn Conn) error {
		return db.ResumeWall(ctx, conn, "run")
	}); err != nil {
		t.Fatal(err)
	}
	b := account(t, db, c)
	if b.WallConsumedSeconds != 30 {
		t.Fatalf("resume renewed or consumed: %d", b.WallConsumedSeconds)
	}
	if 900-b.WallConsumedSeconds != 870 {
		t.Fatalf("remaining=%d", 900-b.WallConsumedSeconds)
	}
	// Repeated resume does not renew.
	if err := db.Transact(context.Background(), func(ctx context.Context, conn Conn) error {
		return db.ResumeWall(ctx, conn, "run")
	}); err != nil {
		t.Fatal(err)
	}
	if b := account(t, db, c); b.WallConsumedSeconds != 30 {
		t.Fatalf("repeated resume renewed: %d", b.WallConsumedSeconds)
	}
	// Active Y work accumulates.
	c.t = c.t.Add(100 * time.Second)
	if b := account(t, db, c); b.WallConsumedSeconds != 130 {
		t.Fatalf("cumulative=%d", b.WallConsumedSeconds)
	}
}

func TestWallNoPauseConsumesAndCrashIsConservative(t *testing.T) {
	db, c, _ := wallFixture(t, WallSemanticsActiveV2)
	c.t = c.t.Add(30 * time.Second)
	account(t, db, c)
	c.t = c.t.Add(200 * time.Second)
	if b := account(t, db, c); b.WallConsumedSeconds != 230 {
		t.Fatalf("crash interval not consumed: %d", b.WallConsumedSeconds)
	}
	db2, c2, _ := wallFixture(t, WallSemanticsActiveV2)
	c2.t = c2.t.Add(21 * time.Minute)
	if b := account(t, db2, c2); b.WallConsumedSeconds != 1260 {
		t.Fatalf("unverified wait excluded: %d", b.WallConsumedSeconds)
	}
}

func TestWallClockRollbackFailsClosed(t *testing.T) {
	db, c, _ := wallFixture(t, WallSemanticsActiveV2)
	c.t = c.t.Add(30 * time.Second)
	account(t, db, c)
	c.t = c.t.Add(-10 * time.Second)
	var err error
	_ = db.Transact(context.Background(), func(ctx context.Context, conn Conn) error {
		_, err = db.AccountWall(ctx, conn, "run", c.Now())
		return nil
	})
	if err == nil {
		t.Fatal("clock rollback accepted")
	}
}

func TestWallPersistsAcrossRestart(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	c := &mutableClock{t: time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)}
	db, err := Open(filepath.Join(dir, "state.db"), clock.Clock(c))
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run", "ready", "h", "p"); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateBudget(ctx, db, Budget{RunID: "run", MaxAttempts: 1, MaxReplans: 1, MaxWallSeconds: 900, WallSemantics: WallSemanticsActiveV2}); err != nil {
		t.Fatal(err)
	}
	c.t = c.t.Add(30 * time.Second)
	account(t, db, c)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	c.t = c.t.Add(100 * time.Second)
	reopened, err := Open(filepath.Join(dir, "state.db"), clock.Clock(c))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reopened.Close() }()
	var b Budget
	if err := reopened.Transact(ctx, func(ctx context.Context, conn Conn) error {
		var err error
		b, err = reopened.AccountWall(ctx, conn, "run", c.Now())
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if b.WallConsumedSeconds != 130 {
		t.Fatalf("restart consumption=%d", b.WallConsumedSeconds)
	}
	run, err := reopened.GetRun(ctx, reopened, "run")
	if err != nil || run.CreatedAt == "" {
		t.Fatalf("calendar anchor lost: %+v %v", run, err)
	}
}

func TestWallLegacySemanticsNotReinterpreted(t *testing.T) {
	db, c, _ := wallFixture(t, "")
	c.t = c.t.Add(30 * time.Second)
	if b := account(t, db, c); b.WallConsumedSeconds != 0 {
		t.Fatalf("legacy row consumed active seconds: %d", b.WallConsumedSeconds)
	}
	c.t = c.t.Add(1000 * time.Second)
	if b := account(t, db, c); b.WallConsumedSeconds != 0 {
		t.Fatalf("legacy row changed: %d", b.WallConsumedSeconds)
	}
}

// Frequent accounting calls must not lose sub-second active time: advancing
// wall_accounted_at to the raw call time would discard every fraction.
func TestWallFrequentSubsecondAccountingAccumulates(t *testing.T) {
	db, clock, _ := wallFixture(t, WallSemanticsActiveV2)
	ctx := context.Background()
	start := clock.t
	for i := 1; i <= 10; i++ {
		clock.t = start.Add(time.Duration(i) * 300 * time.Millisecond)
		if err := db.Transact(ctx, func(ctx context.Context, conn Conn) error {
			if _, err := db.AccountWall(ctx, conn, "run", clock.Now()); err != nil {
				return err
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	got, err := db.GetBudget(ctx, db, "run")
	if err != nil {
		t.Fatal(err)
	}
	if got.WallConsumedSeconds != 3 {
		t.Fatalf("frequent calls lost active time: consumed=%d", got.WallConsumedSeconds)
	}
}

func TestWallPauseRequiresProofAndResumeWithoutPauseIsNoop(t *testing.T) {
	db, _, _ := wallFixture(t, WallSemanticsActiveV2)
	ctx := context.Background()
	if err := db.PauseWallBudget(ctx, "run", ""); err == nil {
		t.Fatal("wall pause accepted without a quiescence proof")
	}
	if err := db.ResumeWall(ctx, db, "run"); err != nil {
		t.Fatalf("resume on running wall: %v", err)
	}
	legacy, _, _ := wallFixture(t, "")
	if err := legacy.PauseWallBudget(ctx, "run", "quiescent owner wait"); err != nil {
		t.Fatalf("legacy pause: %v", err)
	}
	if err := legacy.ResumeWall(ctx, legacy, "run"); err != nil {
		t.Fatalf("legacy resume: %v", err)
	}
}

func TestAccountWallWithoutBudgetIsNoop(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	got, err := db.AccountWall(ctx, db, "missing", db.Now())
	if err != nil || got.WallConsumedSeconds != 0 {
		t.Fatalf("missing budget: %+v err=%v", got, err)
	}
}
