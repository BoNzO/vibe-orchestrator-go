package orchestrator

import (
	"context"
	"errors"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

// RT-T1: integrity precedes everything; the classifier never inspects text.
func TestClassifyFailureOrderAndTypedErrors(t *testing.T) {
	cases := []struct {
		err   error
		class FailureClass
		code  string
	}{
		{verification.ErrNotApplicable, FailureIntegrity, "evidence_invalid"},
		{verification.ErrStale, FailureIntegrity, "evidence_invalid"},
		{verification.ErrNoManifest, FailureIntegrity, "evidence_invalid"},
		{storage.ErrExecutionQuarantined, FailureIntegrity, "state_ambiguous"},
		{storage.ErrIntentConflict, FailureIntegrity, "state_ambiguous"},
		{context.DeadlineExceeded, FailureIntegrity, "timeout_ambiguous"},
		{verification.ErrNotAuthorized, FailureAuthority, "unauthorized"},
		{errors.New("opaque text that says retry"), FailureUnknown, "unclassified"},
	}
	for _, tc := range cases {
		got := ClassifyFailure(tc.err)
		if got.Class != tc.class || got.Code != tc.code {
			t.Fatalf("%v => %+v, want %s/%s", tc.err, got, tc.class, tc.code)
		}
	}
	if got := ClassifyFailure(nil); got.Class != FailureImplementation {
		t.Fatalf("nil => %+v", got)
	}
}

// RT-T9: a classified failure leaves one durable, redacted audit event.
func TestRecordFailureClassPersistsTypedEvent(t *testing.T) {
	ctx := context.Background()
	db, err := storage.Open(t.TempDir()+"/state.db", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run-1", "running", "h", "prd"); err != nil {
		t.Fatal(err)
	}
	if err := RecordFailureClass(ctx, db, "run-1", "t1", "att-1", storage.ErrExecutionQuarantined); err != nil {
		t.Fatal(err)
	}
	events, err := db.ListEventsAfter(ctx, db, "run-1", 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, e := range events {
		if e.Type != "execution.failure_class" {
			continue
		}
		found++
		if e.Payload != `{"class":"integrity","code":"state_ambiguous"}` {
			t.Fatalf("payload: %s", e.Payload)
		}
		if e.CorrelationID != "att-1" {
			t.Fatalf("correlation: %q", e.CorrelationID)
		}
	}
	if found != 1 {
		t.Fatalf("events: %d", found)
	}
}
