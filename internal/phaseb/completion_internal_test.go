package phaseb

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

type completionFixture struct {
	t     *testing.T
	ctx   context.Context
	db    *storage.DB
	runID string
}

func newCompletionFixture(t *testing.T) *completionFixture {
	t.Helper()
	ctx := context.Background()
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run-c", "created", "hash", "prd.md"); err != nil {
		t.Fatal(err)
	}
	workspace := filepath.Join(t.TempDir(), "ws")
	i, err := db.PrepareExecutionIntent(ctx, "intent-c", "run-c", workspace)
	if err != nil {
		t.Fatal(err)
	}
	i, err = db.RecordIntentCheckpoint(ctx, "intent-c", i.Revision, "refs/vibe/checkpoints/run-c/intent-c", strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, "intent-c", i.Revision); err != nil {
		t.Fatal(err)
	}
	return &completionFixture{t: t, ctx: ctx, db: db, runID: "run-c"}
}

func (f *completionFixture) effect(kind, resource, identity string) {
	f.t.Helper()
	e, err := f.db.ExpectExecutionEffect(f.ctx, "intent-c", kind, resource, identity)
	if err != nil {
		f.t.Fatal(err)
	}
	if _, err := f.db.RecordExecutionEffect(f.ctx, "intent-c", kind, resource, e.Revision, identity); err != nil {
		f.t.Fatal(err)
	}
}

func (f *completionFixture) grant(observe bool, revoke bool) {
	f.t.Helper()
	tokenHash := strings.Repeat("b", 64)
	if err := f.db.AuthorizeGateway(f.ctx, storage.GatewayAuthorization{
		IntentID: "intent-c", TokenHash: tokenHash, Provider: "opencode-go", Model: "m",
		Path: "/v1/chat/completions", ExpiresAt: time.Now().Add(time.Hour),
		MaxRequests: 2, MaxRequestBytes: 1000, MaxResponseBytes: 1000, MaxOutputTokens: 10, Timeout: time.Minute,
	}); err != nil {
		f.t.Fatal(err)
	}
	if observe {
		if _, err := f.db.ReserveGatewayRequest(f.ctx, "intent-c", tokenHash); err != nil {
			f.t.Fatal(err)
		}
		if err := f.db.ObserveGatewayRequest(f.ctx, "intent-c", 1, storage.GatewayUsage{
			InputTokens: 1, OutputTokens: 1, AllowanceUSD: 0.1, BillingSource: "go",
		}); err != nil {
			f.t.Fatal(err)
		}
	}
	if revoke {
		if revokeErr := f.db.RevokeGateway(f.ctx, "intent-c"); revokeErr != nil && !strings.Contains(revokeErr.Error(), "uncertain") {
			f.t.Fatal(revokeErr)
		}
	}
}

func (f *completionFixture) valid() {
	f.t.Helper()
	f.effect("candidate", "refs/vibe/candidate/intent-c", strings.Repeat("c", 40))
	f.effect("output", filepath.Join(tTempRoot(f.t), "output.jsonl"), strings.Repeat("d", 64))
	f.grant(true, true)
}

func tTempRoot(t *testing.T) string {
	t.Helper()
	return filepath.Dir(t.TempDir())
}

func TestVerifyExecutionCompletionPassesForCompleteM2Run(t *testing.T) {
	f := newCompletionFixture(t)
	f.valid()
	if err := verifyExecutionCompletion(f.ctx, f.db, f.runID, true); err != nil {
		t.Fatal(err)
	}
}

func TestVerifyExecutionCompletionRequiresM2UsageAndRevocation(t *testing.T) {
	t.Run("no-grant", func(t *testing.T) {
		f := newCompletionFixture(t)
		f.effect("candidate", "refs/vibe/candidate/intent-c", strings.Repeat("c", 40))
		f.effect("output", filepath.Join(tTempRoot(t), "output.jsonl"), strings.Repeat("d", 64))
		if err := verifyExecutionCompletion(f.ctx, f.db, f.runID, true); err == nil {
			t.Fatal("M2 run without a grant accepted")
		}
		if err := verifyExecutionCompletion(f.ctx, f.db, f.runID, false); err != nil {
			t.Fatalf("non-M2 run rejected: %v", err)
		}
	})
	t.Run("unrevoked", func(t *testing.T) {
		f := newCompletionFixture(t)
		f.effect("candidate", "refs/vibe/candidate/intent-c", strings.Repeat("c", 40))
		f.effect("output", filepath.Join(tTempRoot(t), "output.jsonl"), strings.Repeat("d", 64))
		f.grant(true, false)
		if err := verifyExecutionCompletion(f.ctx, f.db, f.runID, true); err == nil {
			t.Fatal("unrevoked grant accepted")
		}
	})
	t.Run("no-usage", func(t *testing.T) {
		f := newCompletionFixture(t)
		f.effect("candidate", "refs/vibe/candidate/intent-c", strings.Repeat("c", 40))
		f.effect("output", filepath.Join(tTempRoot(t), "output.jsonl"), strings.Repeat("d", 64))
		f.grant(false, true)
		if err := verifyExecutionCompletion(f.ctx, f.db, f.runID, true); err == nil {
			t.Fatal("grant without observed usage accepted")
		}
	})
	t.Run("pending", func(t *testing.T) {
		f := newCompletionFixture(t)
		f.effect("candidate", "refs/vibe/candidate/intent-c", strings.Repeat("c", 40))
		f.effect("output", filepath.Join(tTempRoot(t), "output.jsonl"), strings.Repeat("d", 64))
		f.grant(false, false)
		if _, err := f.db.ReserveGatewayRequest(f.ctx, "intent-c", strings.Repeat("b", 64)); err != nil {
			t.Fatal(err)
		}
		if err := verifyExecutionCompletion(f.ctx, f.db, f.runID, true); err == nil {
			t.Fatal("pending request accepted")
		}
	})
}

func TestVerifyExecutionCompletionRequiresArtifactsAndNoIncident(t *testing.T) {
	t.Run("no-candidate", func(t *testing.T) {
		f := newCompletionFixture(t)
		f.effect("output", filepath.Join(tTempRoot(t), "output.jsonl"), strings.Repeat("d", 64))
		if err := verifyExecutionCompletion(f.ctx, f.db, f.runID, false); err == nil {
			t.Fatal("run without candidate accepted")
		}
	})
	t.Run("no-output", func(t *testing.T) {
		f := newCompletionFixture(t)
		f.effect("candidate", "refs/vibe/candidate/intent-c", strings.Repeat("c", 40))
		if err := verifyExecutionCompletion(f.ctx, f.db, f.runID, false); err == nil {
			t.Fatal("run without output accepted")
		}
	})
	t.Run("open-incident", func(t *testing.T) {
		f := newCompletionFixture(t)
		f.effect("candidate", "refs/vibe/candidate/intent-c", strings.Repeat("c", 40))
		f.effect("output", filepath.Join(tTempRoot(t), "output.jsonl"), strings.Repeat("d", 64))
		if _, err := f.db.QuarantineExecution(f.ctx, "intent-c", "m2_relay_uncertain"); err != nil {
			t.Fatal(err)
		}
		if err := verifyExecutionCompletion(f.ctx, f.db, f.runID, false); err == nil {
			t.Fatal("open incident accepted")
		}
	})
	t.Run("expected-effect", func(t *testing.T) {
		f := newCompletionFixture(t)
		f.effect("candidate", "refs/vibe/candidate/intent-c", strings.Repeat("c", 40))
		f.effect("output", filepath.Join(tTempRoot(t), "output.jsonl"), strings.Repeat("d", 64))
		if _, err := f.db.ExpectExecutionEffect(f.ctx, "intent-c", "runtime", "relay:intent-c", "sha256:"+strings.Repeat("e", 64)); err != nil {
			t.Fatal(err)
		}
		if err := verifyExecutionCompletion(f.ctx, f.db, f.runID, false); err == nil {
			t.Fatal("expected effect accepted")
		}
	})
}
