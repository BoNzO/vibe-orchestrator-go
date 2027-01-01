package orchestrator_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func TestRecoveryDispatchMatrixPersistsDecisionsAcrossRestart(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "state.db")
	db, err := storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run-rec", "running", "h", "p"); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		cause  error
		class  orchestrator.RecoveryClass
		action orchestrator.RecoveryAction
		req    orchestrator.RecoveryRequest
	}{
		{orchestrator.ErrPlannerSchema, orchestrator.RecoveryPlannerSchema, orchestrator.RecoveryRetryTargeted, orchestrator.RecoveryRequest{TaskID: "t1", MaxAttempts: 2}},
		{orchestrator.ErrLongOutput, orchestrator.RecoveryLongOutput, orchestrator.RecoveryRetryTargeted, orchestrator.RecoveryRequest{TaskID: "t2", MaxAttempts: 2}},
		{orchestrator.ErrCompileCheck, orchestrator.RecoveryCompile, orchestrator.RecoveryRepairTargeted, orchestrator.RecoveryRequest{TaskID: "t3", MaxAttempts: 2}},
		{orchestrator.ErrFunctionalTests, orchestrator.RecoveryFunctionalTests, orchestrator.RecoveryRepairTargeted, orchestrator.RecoveryRequest{TaskID: "t4", MaxAttempts: 2}},
		{orchestrator.ErrAmbiguousReview, orchestrator.RecoveryAmbiguousReview, orchestrator.RecoveryEscalateOwner, orchestrator.RecoveryRequest{TaskID: "t5", MaxAttempts: 2}},
		{orchestrator.ErrOversizedTask, orchestrator.RecoveryOversizedTask, orchestrator.RecoveryReplanSplit, orchestrator.RecoveryRequest{TaskID: "t6", MaxAttempts: 2, MaxReplans: 1}},
		{orchestrator.ErrScopeViolation, orchestrator.RecoveryScope, orchestrator.RecoveryRepairTargeted, orchestrator.RecoveryRequest{TaskID: "t7", MaxAttempts: 2}},
		{orchestrator.ErrInfrastructure, orchestrator.RecoveryInfrastructure, orchestrator.RecoveryRetryTargeted, orchestrator.RecoveryRequest{TaskID: "t8", MaxAttempts: 2}},
		{orchestrator.ErrUncertainProviderCall, orchestrator.RecoveryUncertainProviderCall, orchestrator.RecoveryStopQuarantine, orchestrator.RecoveryRequest{TaskID: "t9", MaxAttempts: 5, MaxReplans: 5}},
		{orchestrator.ErrAmbiguousRequirements, orchestrator.RecoveryAmbiguousRequirements, orchestrator.RecoveryEscalateOwner, orchestrator.RecoveryRequest{TaskID: "t10", MaxAttempts: 2}},
	}
	for _, tc := range cases {
		dec, err := orchestrator.RecordRecoveryDecision(ctx, db, "run-rec", tc.req.TaskID, "c", tc.cause, tc.req)
		if err != nil {
			t.Fatalf("%s: %v", tc.class, err)
		}
		if dec.Class != tc.class || dec.Action != tc.action || dec.Trace == "" {
			t.Fatalf("%s decision = %+v", tc.class, dec)
		}
	}
	// Restart persistence: reopen the same DB and reconstruct every event.
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = storage.Open(dbPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	events, err := db.ListEventsAfter(ctx, db, "run-rec", 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != len(cases) {
		t.Fatalf("persisted recovery decisions = %d, want %d", len(events), len(cases))
	}
	seen := map[orchestrator.RecoveryClass]bool{}
	for _, e := range events {
		if e.Type != "execution.recovery_decision" {
			t.Fatalf("unexpected event %s", e.Type)
		}
		var dec orchestrator.RecoveryDecision
		if err := json.Unmarshal([]byte(e.Payload), &dec); err != nil {
			t.Fatal(err)
		}
		if dec.Trace == "" || !strings.Contains(dec.Trace, "class="+string(dec.Class)) {
			t.Fatalf("unreconstructible decision: %+v", dec)
		}
		seen[dec.Class] = true
	}
	for _, tc := range cases {
		if !seen[tc.class] {
			t.Fatalf("persisted decision missing class %s", tc.class)
		}
	}
}

func TestRecoveryLengthDecisionProductiveIdempotenceAndPersistence(t *testing.T) {
	ctx := context.Background()
	db, journal, runID, taskID := prepareRunningJournalTask(t)
	start, err := journal.BeginTaskAttempt(ctx, orchestrator.TaskAttemptRequest{RunID: runID, TaskID: taskID, MaxAttempts: 2, CorrelationID: "corr"})
	if err != nil {
		t.Fatal(err)
	}
	intent := "intent-len-decision"
	seedAbortedExecution(t, db, runID, intent, start.AttemptID)
	att, err := journal.Attempt(ctx, taskID, start.N)
	if err != nil {
		t.Fatal(err)
	}
	req := orchestrator.FinishOfflineAbortRequest{RunID: runID, Task: storage.Task{ID: taskID, RunID: runID}, Attempt: att, IntentID: intent, MaxAttempts: 2, CorrelationID: "corr", WorkerLength: true}
	for i := 0; i < 2; i++ {
		if err := journal.FinishOfflineAbort(ctx, req); err != nil {
			t.Fatal(err)
		}
	}
	if n := countEvents(t, db, runID, "execution.recovery_decision"); n != 1 {
		t.Fatalf("idempotent abort wrote %d recovery decisions, want 1", n)
	}
	events, err := db.ListEventsAfter(ctx, db, runID, 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, e := range events {
		if e.Type != "execution.recovery_decision" {
			continue
		}
		var dec orchestrator.RecoveryDecision
		if err := json.Unmarshal([]byte(e.Payload), &dec); err != nil {
			t.Fatal(err)
		}
		if dec.Class != orchestrator.RecoveryLongOutput || dec.Action != orchestrator.RecoveryRetryTargeted || !strings.Contains(dec.Trace, "class=long_output") {
			t.Fatalf("productive recovery decision = %+v payload=%s", dec, e.Payload)
		}
		found = true
	}
	if !found {
		t.Fatal("recovery decision event not persisted")
	}
	task, err := db.GetTask(ctx, db, taskID)
	if err != nil || task.Status != "rework" {
		t.Fatalf("bounded length recovery did not requeue: %+v err=%v", task, err)
	}
}
