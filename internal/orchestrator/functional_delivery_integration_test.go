package orchestrator_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func functionalDeliverySetup(t *testing.T, taskStatuses []string) *storage.DB {
	t.Helper()
	db := plannerDB(t)
	ctx := context.Background()
	tasks := []contracts.PlanTask{
		{ID: "t1", Title: "Write state", RequirementIDs: []string{"FR-01"}, ExpectedFiles: []string{"state.go", "state_test.go"}, AcceptanceCriteria: []string{"a"}},
		{ID: "t2", Title: "Wire state", RequirementIDs: []string{"FR-01"}, ExpectedFiles: []string{"wire.go"}, AcceptanceCriteria: []string{"b"}},
	}
	plan := contracts.Plan{SchemaVersion: contracts.SchemaVersion, Requirements: []contracts.Requirement{{ID: "FR-01", Text: "Cross-task requirement"}}, Tasks: tasks, Risks: []string{}, OpenQuestions: []string{}}
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, "run-1", "running", "h", "p"); err != nil {
			return err
		}
		if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, plan); err != nil {
			return err
		}
		if err := db.CreateTasks(ctx, conn, "run-1", "pv-1", "pending", tasks); err != nil {
			return err
		}
		for i, st := range taskStatuses {
			task := tasks[i]
			if _, err := conn.ExecContext(ctx, `UPDATE tasks SET status=? WHERE id=?`, st, task.ID); err != nil {
				return err
			}
			if st == "approved" {
				att := "att-" + task.ID
				if err := db.CreateAttempt(ctx, conn, storage.Attempt{ID: att, RunID: "run-1", TaskID: task.ID, N: 1, Status: "succeeded", LeaseToken: 1}); err != nil {
					return err
				}
				if err := db.CreateGateResult(ctx, conn, storage.GateResult{ID: "g-" + task.ID, RunID: "run-1", TaskID: task.ID, AttemptID: att, CommandJSON: `["go","test","./..."]`, Passed: true, OutputHash: "hash-" + task.ID}); err != nil {
					return err
				}
				impl := task.ExpectedFiles[0]
				raw, _ := json.Marshal(map[string]any{"version": 1, "interface": task.Title, "implementation": impl, "implementation_ref": "ref:" + impl, "proof": "gate:g-" + task.ID, "test_file": impl + ".test"})
				if err := db.CreateReview(ctx, conn, "rev-"+task.ID, "run-1", task.ID, att, "architect", contracts.Review{SchemaVersion: contracts.SchemaVersion, TaskID: task.ID, Verdict: contracts.VerdictApprove, RequirementEvidence: map[string]string{"FR-01": string(raw)}, Rationale: "ok"}); err != nil {
					return err
				}
				if _, err := conn.ExecContext(ctx, `UPDATE tasks SET attempt_count=1 WHERE id=?`, task.ID); err != nil {
					return err
				}
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestFunctionalDeliveryIntegrationCrossTaskAndIncomplete(t *testing.T) {
	ctx := context.Background()
	t.Run("complete cross-task coverage builds and writes delivery", func(t *testing.T) {
		db := functionalDeliverySetup(t, []string{"approved", "approved"})
		journal := orchestrator.NewLocalLoopJournal(db)
		m, err := orchestrator.BuildDeliveryManifest(ctx, db, journal, "run-1")
		if err != nil {
			t.Fatal(err)
		}
		if len(m.Functional) != 1 || !m.Functional[0].Satisfied || len(m.Functional[0].Implementations) != 2 {
			t.Fatalf("cross-task functional coverage wrong: %+v incomplete=%v", m.Functional, m.Incomplete)
		}
		dir := t.TempDir()
		if _, err := orchestrator.WriteDeliveryManifest(ctx, db, journal, orchestrator.LoopConfig{RunID: "run-1", RunDir: dir, CorrelationID: "c"}); err != nil {
			t.Fatalf("complete functional delivery refused: %v", err)
		}
		if _, err := os.Stat(filepath.Join(dir, "delivery-manifest.json")); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("one unapproved task blocks delivery", func(t *testing.T) {
		db := functionalDeliverySetup(t, []string{"approved", "pending"})
		journal := orchestrator.NewLocalLoopJournal(db)
		m, err := orchestrator.BuildDeliveryManifest(ctx, db, journal, "run-1")
		if err != nil {
			t.Fatal(err)
		}
		if len(m.Functional) != 1 || m.Functional[0].Satisfied {
			t.Fatalf("incomplete cross-task coverage claimed satisfied: %+v", m.Functional)
		}
		found := false
		for _, reason := range m.Incomplete {
			if reason == "functional_coverage_incomplete" {
				found = true
			}
		}
		if !found {
			t.Fatalf("functional incompleteness not declared: %v", m.Incomplete)
		}
		_, err = orchestrator.WriteDeliveryManifest(ctx, db, journal, orchestrator.LoopConfig{RunID: "run-1", RunDir: t.TempDir(), CorrelationID: "c"})
		if err == nil || !strings.Contains(err.Error(), "functional coverage") {
			t.Fatalf("incomplete functional delivery was written: %v", err)
		}
	})
}
