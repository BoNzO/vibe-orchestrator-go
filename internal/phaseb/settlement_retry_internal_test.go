package phaseb

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func authorizedIntentDB(t *testing.T, intentID string) (*storage.DB, string) {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	db, err := storage.Open(filepath.Join(dir, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	runID := "run-" + intentID
	if err := db.CreateRun(ctx, db, runID, "running", "h", "p"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PrepareExecutionIntent(ctx, intentID, runID, dir); err != nil {
		t.Fatal(err)
	}
	if _, err := db.RecordIntentCheckpoint(ctx, intentID, 1, "refs/vibe/checkpoints/"+intentID, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, intentID, 2); err != nil {
		t.Fatal(err)
	}
	return db, runID
}

func TestReviewRetryDeniedOnPendingIntent(t *testing.T) {
	ctx := context.Background()
	db, runID := authorizedIntentDB(t, "intent-pending")
	// Leave an expected gateway authorization so settlement cannot close.
	if _, err := db.ExecContext(ctx, `INSERT INTO gateway_authorizations(intent_id,token_hash,provider,model,path,expires_at,max_requests,max_request_bytes,max_response_bytes,max_output_tokens,timeout_ms,reserved,state,created_at,updated_at) VALUES('intent-pending',?,?,?,?,?,1,1024,1024,16,1000,0,'active','now','now')`,
		strings.Repeat("a", 64), "go", "model", "/v1/chat", "2030-01-01T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	if err := settleAbortedReadOnlyIntent(ctx, db, "intent-pending", runID, "role contract rejected"); !errors.Is(err, opencode.ErrExecutionSettlementUncertain) {
		t.Fatalf("pending intent settlement must be uncertain: %v", err)
	}
	i, err := db.GetExecutionIntent(ctx, "intent-pending")
	if err != nil || i.Phase == "settled" {
		t.Fatalf("pending intent unexpectedly settled: %+v %v", i, err)
	}
}

func TestReviewRetryDeniedOnUnknownExecution(t *testing.T) {
	db, runID := authorizedIntentDB(t, "intent-known")
	if err := confirmSettledAbort(context.Background(), db, "intent-missing", runID); !errors.Is(err, opencode.ErrExecutionSettlementUncertain) {
		t.Fatalf("unknown execution must be uncertain: %v", err)
	}
}

func TestReviewRetryDeniedOnWrongIntent(t *testing.T) {
	ctx := context.Background()
	db, runID := authorizedIntentDB(t, "intent-right")
	if err := settleAbortedReadOnlyIntent(ctx, db, "intent-right", runID, "role contract rejected"); err != nil {
		t.Fatal(err)
	}
	if err := confirmSettledAbort(ctx, db, "intent-right", "run-other"); !errors.Is(err, opencode.ErrExecutionSettlementUncertain) {
		t.Fatalf("wrong run must be uncertain: %v", err)
	}
	if err := confirmSettledAbort(ctx, db, "intent-wrong", runID); !errors.Is(err, opencode.ErrExecutionSettlementUncertain) {
		t.Fatalf("wrong intent must be uncertain: %v", err)
	}
}

func TestPhaseBSettlementUsesRealIntentState(t *testing.T) {
	ctx := context.Background()
	db, runID := authorizedIntentDB(t, "intent-settle")
	rejection := errors.New("phaseb: reviewer output is not a valid review: " + opencode.ErrInvalidStream.Error())
	if err := rejectReadOnlyResult(ctx, db, runID, "intent-settle", rejection); !errors.Is(err, rejection) {
		t.Fatalf("original rejection lost: %v", err)
	}
	i, err := db.GetExecutionIntent(ctx, "intent-settle")
	if err != nil || i.Phase != "settled" || i.Outcome != "aborted" || i.Revision != 4 {
		t.Fatalf("intent not settled aborted: %+v %v", i, err)
	}
}
