package orchestrator_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
)

func runRetryCase(t *testing.T, reqTimeout time.Duration, mutate func(context.Context, *string), firstErr error) (orchestrator.ReviewOutcome, int, int, error) {
	t.Helper()
	db := plannerDB(t)
	work := initTaskRepo(t)
	setupReviewRun(t, db, work, "verifying")
	req := reviewReq(t.TempDir(), work)
	req.ReviewerEnabled = false
	if reqTimeout > 0 {
		req.Timeout = reqTimeout
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	runner := opencode.FuncRunner(func(_ context.Context, cfg opencode.RunConfig) (opencode.Outcome, error) {
		calls++
		if calls == 1 {
			return opencode.Outcome{}, firstErr
		}
		return reviewStream(t, persistedDocApprove), nil
	})
	out, err := orchestrator.RunTaskReviews(ctx, db, runner, req)
	return out, calls, reviewCount(t, db), err
}

func TestReviewRetryAfterConfirmedAbort(t *testing.T) {
	out, calls, stored, err := runRetryCase(t, 0, nil, fmt.Errorf("role contract rejected: %w", orchestrator.ErrReviewFormat))
	if err != nil || out.Action != orchestrator.ReviewActionApprove || calls != 2 || stored != 1 {
		t.Fatalf("%+v %v calls=%d stored=%d", out, err, calls, stored)
	}
}

func TestReviewRetryDeniedOnSettlementError(t *testing.T) {
	err := errors.Join(fmt.Errorf("launcher: %w", opencode.ErrInvalidStream), fmt.Errorf("settlement: %w", opencode.ErrExecutionSettlementUncertain))
	out, calls, stored, runErr := runRetryCase(t, 0, nil, err)
	if runErr != nil || out.Action != orchestrator.ReviewActionBlocked || calls != 1 || stored != 0 {
		t.Fatalf("settlement error must block: %+v %v calls=%d stored=%d", out, runErr, calls, stored)
	}
}

func TestReviewRetryRequiresTypedError(t *testing.T) {
	out, calls, stored, err := runRetryCase(t, 0, nil, errors.New("agent run failed: read-only launcher: invalid event stream"))
	if err != nil || out.Action != orchestrator.ReviewActionBlocked || calls != 1 || stored != 0 {
		t.Fatalf("free text triggered retry: %+v %v calls=%d stored=%d", out, err, calls, stored)
	}
}

func TestReviewRetryPreservesWrappedClassification(t *testing.T) {
	out, calls, stored, err := runRetryCase(t, 0, nil, fmt.Errorf("outer wrapper: %w", fmt.Errorf("inner: %w", opencode.ErrInvalidStream)))
	if err != nil || out.Action != orchestrator.ReviewActionApprove || calls != 2 || stored != 1 {
		t.Fatalf("wrapped typed error lost: %+v %v calls=%d stored=%d", out, err, calls, stored)
	}
}

func TestReviewRetryDeadlineExpired(t *testing.T) {
	db := plannerDB(t)
	work := initTaskRepo(t)
	setupReviewRun(t, db, work, "verifying")
	req := reviewReq(t.TempDir(), work)
	req.ReviewerEnabled = false
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	runner := opencode.FuncRunner(func(_ context.Context, _ opencode.RunConfig) (opencode.Outcome, error) {
		calls++
		if calls == 1 {
			cancel()
			return opencode.Outcome{}, fmt.Errorf("launcher: %w", opencode.ErrInvalidStream)
		}
		return reviewStream(t, persistedDocApprove), nil
	})
	out, err := orchestrator.RunTaskReviews(ctx, db, runner, req)
	if err != nil || out.Action != orchestrator.ReviewActionBlocked || calls != 1 || reviewCount(t, db) != 0 {
		t.Fatalf("deadline did not block retry: %+v %v calls=%d", out, err, calls)
	}
}

func TestReviewRetryCandidateChanged(t *testing.T) {
	db := plannerDB(t)
	work := initTaskRepo(t)
	setupReviewRun(t, db, work, "verifying")
	req := reviewReq(t.TempDir(), work)
	req.ReviewerEnabled = false
	calls := 0
	runner := opencode.FuncRunner(func(_ context.Context, _ opencode.RunConfig) (opencode.Outcome, error) {
		calls++
		if calls == 1 {
			_ = writeFile(work, "changed.go", "package changed\n")
			return opencode.Outcome{}, fmt.Errorf("launcher: %w", opencode.ErrInvalidStream)
		}
		return reviewStream(t, persistedDocApprove), nil
	})
	out, err := orchestrator.RunTaskReviews(context.Background(), db, runner, req)
	if err != nil || out.Action != orchestrator.ReviewActionBlocked || calls != 1 || reviewCount(t, db) != 0 {
		t.Fatalf("candidate change did not block retry: %+v %v calls=%d", out, err, calls)
	}
}

func TestReviewRetryAggregateLimit(t *testing.T) {
	db := plannerDB(t)
	work := initTaskRepo(t)
	setupReviewRun(t, db, work, "verifying")
	req := reviewReq(t.TempDir(), work)
	req.ReviewerEnabled = false
	calls := 0
	runner := opencode.FuncRunner(func(_ context.Context, _ opencode.RunConfig) (opencode.Outcome, error) {
		calls++
		if calls == 1 {
			return opencode.Outcome{}, fmt.Errorf("launcher: %w", opencode.ErrInvalidStream)
		}
		if calls == 2 {
			return reviewStream(t, "{"), nil
		}
		return reviewStream(t, "{"), nil
	})
	out, err := orchestrator.RunTaskReviews(context.Background(), db, runner, req)
	if err != nil || out.Action != orchestrator.ReviewActionBlocked || calls != 3 || reviewCount(t, db) != 0 {
		t.Fatalf("aggregate limit wrong: %+v %v calls=%d", out, err, calls)
	}
}

func TestReviewRetryDoesNotReplayUncertainRuntime(t *testing.T) {
	out, calls, stored, err := runRetryCase(t, 0, nil, fmt.Errorf("stream interrupted: %w", orchestrator.ErrReviewRuntimeUncertain))
	if err != nil || out.Action != orchestrator.ReviewActionBlocked || calls != 1 || stored != 0 {
		t.Fatalf("uncertain runtime retried: %+v %v calls=%d stored=%d", out, err, calls, stored)
	}
}

func writeFile(dir, name, content string) error {
	return os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644)
}

func TestReviewJoinedTerminalErrorsNeverRetry(t *testing.T) {
	for _, terminal := range []error{opencode.ErrExecutionSettlementUncertain, orchestrator.ErrReviewRuntimeUncertain, orchestrator.ErrAmbiguousReview, orchestrator.ErrReviewTargetMismatch} {
		for _, recoverable := range []error{opencode.ErrInvalidStream, orchestrator.ErrReviewFormat, orchestrator.ErrReviewSchema} {
			out, calls, stored, err := runRetryCase(t, 0, nil, errors.Join(recoverable, terminal))
			if err != nil || calls != 1 || stored != 0 || out.Action != orchestrator.ReviewActionBlocked {
				t.Errorf("%v + %v calls=%d stored=%d err=%v", terminal, recoverable, calls, stored, err)
			}
		}
	}
}

func TestReviewTwoFencesNeverRetry(t *testing.T) {
	db := plannerDB(t)
	work := initTaskRepo(t)
	setupReviewRun(t, db, work, "verifying")
	req := reviewReq(t.TempDir(), work)
	req.ReviewerEnabled = false
	fence := func(s string) string { return "```json\n" + s + "\n```\n" }
	stub := &queueStub{outcomes: []opencode.Outcome{reviewStream(t, fence(persistedDocRework)+fence(persistedDocApprove)), reviewStream(t, persistedDocApprove)}}
	out, err := orchestrator.RunTaskReviews(context.Background(), db, stub, req)
	if err != nil || stub.calls != 1 || reviewCount(t, db) != 0 || out.Action != orchestrator.ReviewActionBlocked {
		t.Fatalf("calls=%d action=%v err=%v", stub.calls, out.Action, err)
	}
}
