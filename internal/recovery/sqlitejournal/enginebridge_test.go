package sqlitejournal_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/admission"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/enginebridge"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/resolver"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

var errBridgeInterrupted = errors.New("simulated interruption")

type fixtureBridgeJournal struct{ sqlitejournal.Journal }

func (fixtureBridgeJournal) AuditIdle(context.Context, string) error { return nil }

// This runtime simulates the writer surviving a controller restart. It is not
// evidence of real Podman behavior; the existing M1.6B live test covers that.
type bridgeRuntime struct {
	worker *recovery.Worker
	stops  int
}

func (r *bridgeRuntime) Inventory(context.Context) ([]recovery.Worker, error) {
	if r.worker == nil {
		return nil, nil
	}
	return []recovery.Worker{*r.worker}, nil
}
func (r *bridgeRuntime) Stop(_ context.Context, w recovery.Worker) error {
	if r.worker == nil || *r.worker != w {
		return errBridgeInterrupted
	}
	r.worker = nil
	r.stops++
	return nil
}
func bridgeGit(t *testing.T, root string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	b, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %s: %v", args, b, err)
	}
	return strings.TrimSpace(string(b))
}
func TestEngineBridgeSQLiteRestart(t *testing.T) {
	ctx := context.Background()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	src, control, outputs, store := filepath.Join(root, "source"), filepath.Join(root, "control"), filepath.Join(root, "outputs"), filepath.Join(root, "evidence")
	for _, p := range []string{src, control, outputs, store} {
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	bridgeGit(t, src, "init", "-q")
	if err := os.WriteFile(filepath.Join(src, "base.txt"), []byte("baseline"), 0600); err != nil {
		t.Fatal(err)
	}
	bridgeGit(t, src, "add", "base.txt")
	bridgeGit(t, src, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false", "commit", "-m", "baseline")
	req := admission.Request{IntentID: "first", RunID: "run", Workspace: src, Baseline: bridgeGit(t, src, "rev-parse", "HEAD")}
	// Only fixture-controlled outputs are in scope. The effects digest is synthetic;
	// production still needs a complete and independently durable discovery ledger.
	v, err := resolver.New(store, func(_ context.Context, i recovery.Intent) (resolver.Inventory, error) {
		return resolver.Inventory{Roots: []string{filepath.Join(outputs, i.ID)}, Effects: strings.Repeat("a", 64)}, nil
	}, 20, 4096)
	if err != nil {
		t.Fatal(err)
	}
	r := &bridgeRuntime{}
	launches := 0
	launch := func(ctx context.Context, i recovery.Intent, lease *workspace.Lease, _ opencode.RunConfig) (opencode.Outcome, error) {
		launches++
		p := filepath.Join(outputs, i.ID)
		if _, err := workspace.ExportBaseline(ctx, lease, i.CheckpointCommit, p, workspace.BaselineLimits{MaxFiles: 10, MaxFileBytes: 100, MaxTotalBytes: 100}); err != nil {
			return opencode.Outcome{}, err
		}
		if err := os.WriteFile(filepath.Join(p, "result"), []byte(i.ID), 0600); err != nil {
			return opencode.Outcome{}, err
		}
		if i.ID == "interrupted" {
			r.worker = &recovery.Worker{ID: "synthetic-worker", IntentID: i.ID, RunID: i.RunID, Workspace: i.Workspace}
			return opencode.Outcome{}, errBridgeInterrupted
		}
		return opencode.Outcome{SessionID: "session", Result: opencode.Result{SessionID: "session", TerminalReason: "stop", Texts: []string{"ok"}}}, nil
	}
	dbPath := filepath.Join(root, "state.db")
	interrupted := req
	interrupted.IntentID = "interrupted"
	func() {
		db, err := storage.Open(dbPath, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := db.Close(); err != nil {
				t.Error(err)
			}
		}()
		if err := db.Migrate(ctx); err != nil {
			t.Fatal(err)
		}
		if err := db.CreateRun(ctx, db, req.RunID, "created", "hash", "prd.md"); err != nil {
			t.Fatal(err)
		}
		j := sqlitejournal.Journal{DB: db}
		c, err := enginebridge.New(control, fixtureBridgeJournal{j}, r, v, launch)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := c.Execute(ctx, interrupted, opencode.RunConfig{}); !errors.Is(err, errBridgeInterrupted) {
			t.Fatalf("interruption: %v", err)
		}
		if _, err := j.ReadSettlement(ctx, interrupted.IntentID); err == nil {
			t.Fatal("interrupted intent settled")
		}
	}()
	// Reopen the on-disk journal and construct a new controller. This is a
	// simulated interruption plus real database reopen, not an OS-level crash.
	db, err := storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	j := sqlitejournal.Journal{DB: db}
	c, err := enginebridge.New(control, fixtureBridgeJournal{j}, r, v, launch)
	if err != nil {
		t.Fatal(err)
	}
	third := req
	third.IntentID = "third"
	if _, _, err := c.Execute(ctx, third, opencode.RunConfig{}); err == nil || launches != 1 {
		t.Fatal("writer admitted while intent pending")
	}
	if err := c.Recover(ctx); err != nil {
		t.Fatal(err)
	}
	receipt, err := j.ReadSettlement(ctx, interrupted.IntentID)
	if err != nil || receipt.Intent.Phase != "settled" || r.stops != 1 || launches != 1 {
		t.Fatalf("recovery: %+v %v", receipt, err)
	}
	authorized := receipt.Intent
	authorized.Phase = "authorized"
	authorized.Revision--
	if err := v.Verify(ctx, authorized, receipt.Evidence); err != nil {
		t.Fatal(err)
	}
	if err := c.Recover(ctx); err != nil {
		t.Fatalf("repeated recovery: %v", err)
	}
	if _, _, err := c.Execute(ctx, interrupted, opencode.RunConfig{}); err == nil || launches != 1 {
		t.Fatal("interrupted invocation replayed")
	}
	if _, _, err := c.Execute(ctx, third, opencode.RunConfig{}); !errors.Is(err, storage.ErrExecutionQuarantined) || launches != 1 {
		t.Fatalf("unbound result allowed a new writer: %v", err)
	}
	if bridgeGit(t, src, "status", "--porcelain") != "" || bridgeGit(t, src, "rev-parse", "HEAD") != req.Baseline {
		t.Fatal("canonical checkout altered")
	}
}
