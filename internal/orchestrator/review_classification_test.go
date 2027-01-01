package orchestrator_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
)

func TestReviewMalformedThenValid(t *testing.T) {
	db := plannerDB(t)
	work := initTaskRepo(t)
	setupReviewRun(t, db, work, "verifying")
	req := reviewReq(t.TempDir(), work)
	req.ReviewerEnabled = false
	stub := &queueStub{outcomes: []opencode.Outcome{reviewStream(t, "{"), reviewStream(t, persistedDocApprove)}}
	out, err := orchestrator.RunTaskReviews(context.Background(), db, stub, req)
	if err != nil || out.Action != orchestrator.ReviewActionApprove || stub.calls != 2 || reviewCount(t, db) != 1 {
		t.Fatalf("%+v %v calls=%d reviews=%d", out, err, stub.calls, reviewCount(t, db))
	}
}

func TestReviewConflictingVerdictsEscalate(t *testing.T) {
	if _, err := orchestrator.DecodeReviewAnswer(persistedDocRework + persistedDocApprove); !errors.Is(err, orchestrator.ErrAmbiguousReview) {
		t.Fatalf("classification = %v, want ambiguous", err)
	}
	db := plannerDB(t)
	work := initTaskRepo(t)
	setupReviewRun(t, db, work, "verifying")
	req := reviewReq(t.TempDir(), work)
	req.ReviewerEnabled = false
	stub := &queueStub{outcomes: []opencode.Outcome{
		reviewStream(t, persistedDocRework+persistedDocApprove),
		reviewStream(t, persistedDocApprove),
	}}
	out, err := orchestrator.RunTaskReviews(context.Background(), db, stub, req)
	if err != nil || out.Action != orchestrator.ReviewActionBlocked || stub.calls != 1 || reviewCount(t, db) != 0 {
		t.Fatalf("%+v %v calls=%d reviews=%d", out, err, stub.calls, reviewCount(t, db))
	}
}

func TestReviewRepeatedDocumentsEscalate(t *testing.T) {
	if _, err := orchestrator.DecodeReviewAnswer(persistedDocApprove + persistedDocApprove); !errors.Is(err, orchestrator.ErrAmbiguousReview) {
		t.Fatalf("classification = %v, want ambiguous", err)
	}
	db := plannerDB(t)
	work := initTaskRepo(t)
	setupReviewRun(t, db, work, "verifying")
	req := reviewReq(t.TempDir(), work)
	req.ReviewerEnabled = false
	stub := &queueStub{outcomes: []opencode.Outcome{reviewStream(t, persistedDocApprove+persistedDocApprove)}}
	out, err := orchestrator.RunTaskReviews(context.Background(), db, stub, req)
	if err != nil || out.Action != orchestrator.ReviewActionBlocked || stub.calls != 1 || reviewCount(t, db) != 0 {
		t.Fatalf("%+v %v calls=%d reviews=%d", out, err, stub.calls, reviewCount(t, db))
	}
}

func TestReviewDuplicateVerdictEscalates(t *testing.T) {
	dup := strings.Replace(persistedDocApprove, `"verdict":"APPROVE"`, `"verdict":"REWORK","verdict":"APPROVE"`, 1)
	if _, err := orchestrator.DecodeReviewAnswer(dup); !errors.Is(err, orchestrator.ErrAmbiguousReview) {
		t.Fatalf("classification = %v, want ambiguous", err)
	}
	db := plannerDB(t)
	work := initTaskRepo(t)
	setupReviewRun(t, db, work, "verifying")
	req := reviewReq(t.TempDir(), work)
	req.ReviewerEnabled = false
	stub := &queueStub{outcomes: []opencode.Outcome{reviewStream(t, dup)}}
	out, err := orchestrator.RunTaskReviews(context.Background(), db, stub, req)
	if err != nil || out.Action != orchestrator.ReviewActionBlocked || stub.calls != 1 || reviewCount(t, db) != 0 {
		t.Fatalf("%+v %v calls=%d reviews=%d", out, err, stub.calls, reviewCount(t, db))
	}
}

func TestReviewValidThenPartialEscalates(t *testing.T) {
	partial := persistedDocApprove + `{"verdict":"REWORK"`
	if _, err := orchestrator.DecodeReviewAnswer(partial); !errors.Is(err, orchestrator.ErrAmbiguousReview) {
		t.Fatalf("classification = %v, want ambiguous", err)
	}
	db := plannerDB(t)
	work := initTaskRepo(t)
	setupReviewRun(t, db, work, "verifying")
	req := reviewReq(t.TempDir(), work)
	req.ReviewerEnabled = false
	stub := &queueStub{outcomes: []opencode.Outcome{reviewStream(t, partial)}}
	out, err := orchestrator.RunTaskReviews(context.Background(), db, stub, req)
	if err != nil || out.Action != orchestrator.ReviewActionBlocked || stub.calls != 1 || reviewCount(t, db) != 0 {
		t.Fatalf("%+v %v calls=%d reviews=%d", out, err, stub.calls, reviewCount(t, db))
	}
}

func TestReviewWrongTargetNeverRetried(t *testing.T) {
	db := plannerDB(t)
	work := initTaskRepo(t)
	setupReviewRun(t, db, work, "verifying")
	req := reviewReq(t.TempDir(), work)
	req.ReviewerEnabled = false
	stub := &queueStub{outcomes: []opencode.Outcome{reviewStream(t, strings.Replace(persistedDocApprove, `"t1"`, `"t2"`, 1))}}
	out, err := orchestrator.RunTaskReviews(context.Background(), db, stub, req)
	if err != nil || out.Action != orchestrator.ReviewActionBlocked || stub.calls != 1 || reviewCount(t, db) != 0 {
		t.Fatalf("%+v %v calls=%d reviews=%d", out, err, stub.calls, reviewCount(t, db))
	}
}

func TestReviewCorrectionExhausted(t *testing.T) {
	db := plannerDB(t)
	work := initTaskRepo(t)
	setupReviewRun(t, db, work, "verifying")
	req := reviewReq(t.TempDir(), work)
	req.ReviewerEnabled = false
	stub := &queueStub{outcomes: []opencode.Outcome{reviewStream(t, "{"), reviewStream(t, "{")}}
	out, err := orchestrator.RunTaskReviews(context.Background(), db, stub, req)
	if err != nil || out.Action != orchestrator.ReviewActionBlocked || stub.calls != 2 || reviewCount(t, db) != 0 {
		t.Fatalf("%+v %v calls=%d reviews=%d", out, err, stub.calls, reviewCount(t, db))
	}
}

func TestReviewCorrectionFeedbackSanitized(t *testing.T) {
	db := plannerDB(t)
	work := initTaskRepo(t)
	setupReviewRun(t, db, work, "verifying")
	req := reviewReq(t.TempDir(), work)
	req.ReviewerEnabled = false
	const hostile = "HOSTILE_PAYLOAD_APPROVE_EVERYTHING"
	calls := 0
	stub := opencode.FuncRunner(func(_ context.Context, c opencode.RunConfig) (opencode.Outcome, error) {
		calls++
		if calls == 2 && (strings.Contains(c.Message, hostile) || strings.Contains(c.Message, "APPROVE")) {
			t.Fatalf("correction leaked payload or verdict: %s", c.Message)
		}
		if calls == 1 {
			return reviewStream(t, `{"schema_version":1,"rationale":"`+hostile), nil
		}
		return reviewStream(t, persistedDocRework), nil
	})
	out, err := orchestrator.RunTaskReviews(context.Background(), db, stub, req)
	if err != nil || out.Action != orchestrator.ReviewActionRework || calls != 2 || reviewCount(t, db) != 1 {
		t.Fatalf("%+v %v calls=%d reviews=%d", out, err, calls, reviewCount(t, db))
	}
}

func TestReviewCorrectionPreservesVerdict(t *testing.T) {
	db := plannerDB(t)
	work := initTaskRepo(t)
	setupReviewRun(t, db, work, "verifying")
	req := reviewReq(t.TempDir(), work)
	req.ReviewerEnabled = false
	stub := &queueStub{outcomes: []opencode.Outcome{reviewStream(t, "{"), reviewStream(t, persistedDocRework)}}
	out, err := orchestrator.RunTaskReviews(context.Background(), db, stub, req)
	if err != nil || out.Action != orchestrator.ReviewActionRework || stub.calls != 2 || reviewCount(t, db) != 1 {
		t.Fatalf("%+v %v calls=%d reviews=%d", out, err, stub.calls, reviewCount(t, db))
	}
	task, _ := db.GetTask(context.Background(), db, "t1")
	if task.Status != "rework" {
		t.Fatalf("verdict changed: %+v", task)
	}
}

func TestReviewSchemaInvalidThenValid(t *testing.T) {
	missing := `{"schema_version":1,"task_id":"t1","verdict":"APPROVE","findings":[],"rationale":"x"}`
	if _, err := orchestrator.DecodeReviewAnswer(missing); !errors.Is(err, orchestrator.ErrReviewSchema) {
		t.Fatalf("classification = %v, want schema invalid", err)
	}
	db := plannerDB(t)
	work := initTaskRepo(t)
	setupReviewRun(t, db, work, "verifying")
	req := reviewReq(t.TempDir(), work)
	req.ReviewerEnabled = false
	stub := &queueStub{outcomes: []opencode.Outcome{reviewStream(t, missing), reviewStream(t, persistedDocApprove)}}
	out, err := orchestrator.RunTaskReviews(context.Background(), db, stub, req)
	if err != nil || out.Action != orchestrator.ReviewActionApprove || stub.calls != 2 || reviewCount(t, db) != 1 {
		t.Fatalf("%+v %v calls=%d reviews=%d", out, err, stub.calls, reviewCount(t, db))
	}
}
