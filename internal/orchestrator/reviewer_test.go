package orchestrator_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// queueStub answers each agent run with the next canned outcome.
type queueStub struct {
	outcomes []opencode.Outcome
	calls    int
	onRun    func(int)
}

func (s *queueStub) Run(context.Context, opencode.RunConfig) (opencode.Outcome, error) {
	s.calls++
	if s.onRun != nil {
		s.onRun(s.calls)
	}
	if s.calls > len(s.outcomes) {
		return opencode.Outcome{}, fmt.Errorf("queue stub exhausted")
	}
	return s.outcomes[s.calls-1], nil
}

func reviewOutcomeFor(t *testing.T, verdict contracts.Verdict, taskID string, evidence map[string]string) opencode.Outcome {
	t.Helper()
	findings := "[]"
	if verdict == contracts.VerdictRework {
		findings = `[{"severity":"major","file":"a.go","line":1,"scenario":"bug","remediation":"fix"}]`
	}
	ev := "{}"
	if len(evidence) > 0 {
		raw, _ := json.Marshal(evidence)
		ev = string(raw)
	}
	doc := fmt.Sprintf(`{"schema_version":1,"task_id":%q,"verdict":%q,"findings":%s,"requirement_evidence":%s,"rationale":"reviewed"}`,
		taskID, string(verdict), findings, ev)
	return opencode.Outcome{
		SessionID: "ses_rev",
		Result: opencode.Result{
			Texts:          []string{doc},
			TerminalReason: "stop",
		},
	}
}

func claimEvidence(iface, impl, ref, proof, testFile string) map[string]string {
	raw, _ := json.Marshal(map[string]any{
		"version": 1, "interface": iface, "implementation": impl,
		"implementation_ref": ref, "proof": proof, "test_file": testFile,
	})
	return map[string]string{"FR-01": string(raw)}
}

func devClaimEvidence() map[string]string {
	return claimEvidence("Write Y", "y.txt", "ref:y.txt", "trusted", "vibe_test.go")
}

func setupReviewRun(t *testing.T, db *storage.DB, workDir string, status string) {
	setupReviewAttempt(t, db, status)
	seedReviewProof(t, db, "att-1")
}
func setupReviewAttempt(t *testing.T, db *storage.DB, status string) {
	t.Helper()
	ctx := context.Background()
	err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, "run-1", "running", "h", "p"); err != nil {
			return err
		}
		plan := devTaskPlan()
		if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, plan); err != nil {
			return err
		}
		if err := db.CreateTasks(ctx, conn, "run-1", "pv-1", status, plan.Tasks); err != nil {
			return err
		}
		if err := db.CreateAttempt(ctx, conn, storage.Attempt{
			ID: "att-1", RunID: "run-1", TaskID: "t1", N: 1,
			Status: "succeeded", LeaseToken: 1,
		}); err != nil {
			return err
		}
		if err := db.FinishAttempt(ctx, conn, "att-1", "succeeded", intPtr(0), "outhash", storage.AttemptAudit{}); err != nil {
			return err
		}
		return db.CreateGateResult(ctx, conn, storage.GateResult{
			ID: "g-1", RunID: "run-1", TaskID: "t1", AttemptID: "att-1",
			CommandJSON: `["go","test","./..."]`, ExitCode: 0,
			OutputHash: "h", OutputExcerpt: "ok", Passed: true,
		})
	})
	if err != nil {
		t.Fatal(err)
	}
}

func devTaskPlan() contracts.Plan {
	return contracts.Plan{
		SchemaVersion: contracts.SchemaVersion,
		Requirements: []contracts.Requirement{
			{ID: "FR-01", Text: "Setup", AcceptanceCriteria: "doctor green"},
		},
		Tasks: []contracts.PlanTask{devTask()},
	}
}

func intPtr(i int) *int { return &i }

func reviewReq(runDir, workDir string) orchestrator.ReviewRequest {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		panic(err)
	}
	return orchestrator.ReviewRequest{
		RunID: "run-1", TaskID: "t1", AttemptID: "att-1",
		RunDir: runDir, WorkspaceRoot: root, WorkDir: workDir,
		ReviewerAgent: "reviewer", ReviewerModel: "test/model",
		ReviewerEnabled: true,
		SupervisorAgent: "architect", SupervisorModel: "test/model",
		Executable: "fake-opencode", CLIVersion: "9.9.9",
		SchemaRef:      "internal/contracts/schema/review.schema.json",
		Timeout:        time.Minute,
		MaxOutputBytes: 1 << 20,
		Env:            []string{"PATH=/usr/bin:/bin"},
		MaxAttempts:    3,
		CorrelationID:  "corr-rev",
	}
}

func TestRunTaskReviewsApprove(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupReviewRun(t, db, workDir, "verifying")
	stub := &queueStub{outcomes: []opencode.Outcome{
		reviewOutcomeFor(t, contracts.VerdictApprove, "t1", devClaimEvidence()),
		reviewOutcomeFor(t, contracts.VerdictApprove, "t1", devClaimEvidence()),
	}}
	res, err := orchestrator.RunTaskReviews(ctx, db, stub, reviewReq(t.TempDir(), workDir))
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != orchestrator.ReviewActionApprove {
		t.Fatalf("action: %+v", res)
	}
	if stub.calls != 2 {
		t.Fatalf("expected R+X runs, got %d", stub.calls)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != "approved" {
		t.Fatalf("task: %+v %v", task, err)
	}
}

func TestRunTaskReviewsRework(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupReviewRun(t, db, workDir, "verifying")
	stub := &queueStub{outcomes: []opencode.Outcome{
		reviewOutcomeFor(t, contracts.VerdictRework, "t1", map[string]string{"FR-01": "partial"}),
		reviewOutcomeFor(t, contracts.VerdictRework, "t1", map[string]string{"FR-01": "partial"}),
	}}
	res, err := orchestrator.RunTaskReviews(ctx, db, stub, reviewReq(t.TempDir(), workDir))
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != orchestrator.ReviewActionRework {
		t.Fatalf("action: %+v", res)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != "rework" {
		t.Fatalf("task: %+v %v", task, err)
	}
}

func TestRunTaskReviewsCriticalBlocks(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupReviewRun(t, db, workDir, "verifying")
	rDoc := `{"schema_version":1,"task_id":"t1","verdict":"REWORK","findings":[{"severity":"critical","file":"a.go","line":1,"scenario":"hole","remediation":"fix"}],"requirement_evidence":{"FR-01":"partial"},"rationale":"bad"}`
	xDoc := `{"schema_version":1,"task_id":"t1","verdict":"APPROVE","findings":[],"requirement_evidence":{"FR-01":"gate green"},"rationale":"fine"}`
	stub := &queueStub{outcomes: []opencode.Outcome{
		{SessionID: "s", Result: opencode.Result{Texts: []string{rDoc}, TerminalReason: "stop"}},
		{SessionID: "s", Result: opencode.Result{Texts: []string{xDoc}, TerminalReason: "stop"}},
	}}
	res, err := orchestrator.RunTaskReviews(ctx, db, stub, reviewReq(t.TempDir(), workDir))
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != orchestrator.ReviewActionRework {
		t.Fatalf("critical R finding must block approval, got %+v", res)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != "rework" {
		t.Fatalf("task: %+v %v", task, err)
	}
}

func TestRunTaskReviewsPassesFindingsToSupervisor(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	workDir := initTaskRepo(t)
	setupReviewRun(t, db, workDir, "verifying")
	runDir := t.TempDir()
	rDoc := `{"schema_version":1,"task_id":"t1","verdict":"REWORK","findings":[{"severity":"major","file":"a.go","line":1,"scenario":"R-major-problem","remediation":"fix"}],"requirement_evidence":{},"rationale":"needs review"}`
	xDoc := `{"schema_version":1,"task_id":"t1","verdict":"REWORK","findings":[],"requirement_evidence":{},"rationale":"agreed"}`
	var supervisorPrompt string
	stub := &queueStub{outcomes: []opencode.Outcome{okOutcome(rDoc), okOutcome(xDoc)}}
	stub.onRun = func(call int) {
		if call == 2 {
			content, err := os.ReadFile(filepath.Join(runDir, "prompts", "review-t1-1-architect.md"))
			if err != nil {
				t.Fatal(err)
			}
			supervisorPrompt = string(content)
		}
	}
	if _, err := orchestrator.RunTaskReviews(context.Background(), db, stub, reviewReq(runDir, workDir)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(supervisorPrompt, "R-major-problem") {
		t.Fatalf("supervisor did not receive R's finding: %s", supervisorPrompt)
	}
	// Both reviewers keep their own prompt: neither overwrites the other.
	for _, name := range []string{"review-t1-1-reviewer.md", "review-t1-1-architect.md"} {
		if _, err := os.Stat(filepath.Join(runDir, "prompts", name)); err != nil {
			t.Fatalf("missing reviewer prompt %s: %v", name, err)
		}
	}
}

func TestRunTaskReviewsRejectsReviewerWorktreeChanges(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	workDir := initTaskRepo(t)
	setupReviewRun(t, db, workDir, "verifying")
	runner := opencode.FuncRunner(func(context.Context, opencode.RunConfig) (opencode.Outcome, error) {
		if err := os.WriteFile(filepath.Join(workDir, "tampered.go"), []byte("package tampered\n"), 0o644); err != nil {
			return opencode.Outcome{}, err
		}
		return reviewOutcomeFor(t, contracts.VerdictApprove, "t1", devClaimEvidence()), nil
	})
	res, err := orchestrator.RunTaskReviews(context.Background(), db, runner, reviewReq(t.TempDir(), workDir))
	if err != nil || res.Action != orchestrator.ReviewActionBlocked {
		t.Fatalf("reviewer modification must block approval: %+v %v", res, err)
	}
}

func TestRunTaskReviewsAuditsIgnoredFiles(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name       string
		write      string
		wantAction orchestrator.ReviewAction
	}{
		{name: "service prompt is baseline", wantAction: orchestrator.ReviewActionApprove},
		{name: "ignored user file", write: ".env", wantAction: orchestrator.ReviewActionBlocked},
		{name: "ignored service state", write: ".vibe/state.db", wantAction: orchestrator.ReviewActionBlocked},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := plannerDB(t)
			workDir := initTaskRepo(t)
			if err := os.WriteFile(filepath.Join(workDir, ".gitignore"), []byte(".env\n.vibe/\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			runDir := filepath.Join(workDir, ".vibe", "runs", "run-1")
			if err := os.MkdirAll(runDir, 0o700); err != nil {
				t.Fatal(err)
			}
			setupReviewRun(t, db, workDir, "verifying")
			stub := &queueStub{outcomes: []opencode.Outcome{
				reviewOutcomeFor(t, contracts.VerdictApprove, "t1", devClaimEvidence()),
				reviewOutcomeFor(t, contracts.VerdictApprove, "t1", devClaimEvidence()),
			}}
			stub.onRun = func(call int) {
				if call == 1 && tc.write != "" {
					if err := os.WriteFile(filepath.Join(workDir, filepath.FromSlash(tc.write)), []byte("reviewer write\n"), 0o600); err != nil {
						t.Fatal(err)
					}
				}
			}
			res, err := orchestrator.RunTaskReviews(context.Background(), db, stub, reviewReq(runDir, workDir))
			if err != nil || res.Action != tc.wantAction {
				t.Fatalf("unexpected action after reviewer wrote %q: %+v %v", tc.write, res, err)
			}
		})
	}
}

func TestRunTaskReviewsReplanAction(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupReviewRun(t, db, workDir, "verifying")
	stub := &queueStub{outcomes: []opencode.Outcome{
		reviewOutcomeFor(t, contracts.VerdictReplan, "t1", map[string]string{"FR-01": "x"}),
		reviewOutcomeFor(t, contracts.VerdictReplan, "t1", map[string]string{"FR-01": "x"}),
	}}
	res, err := orchestrator.RunTaskReviews(ctx, db, stub, reviewReq(t.TempDir(), workDir))
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != orchestrator.ReviewActionReplan {
		t.Fatalf("action: %+v", res)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != "blocked" {
		t.Fatalf("task must wait blocked for the replan decision: %+v %v", task, err)
	}
	run, err := db.GetRun(ctx, db, "run-1")
	if err != nil || run.Status != "blocked" {
		t.Fatalf("replan requires a blocked run: %+v %v", run, err)
	}
}

func TestRunTaskReviewsRequiresVerifying(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupReviewRun(t, db, workDir, "running")
	_, err := orchestrator.RunTaskReviews(ctx, db, &stubRunner{outcome: okOutcome(`{}`)},
		reviewReq(t.TempDir(), workDir))
	if err == nil {
		t.Fatal("expected rejection of non-verifying task")
	}
}

func TestRunTaskReviewsRequiresDistinctReviewers(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	workDir := initTaskRepo(t)
	setupReviewRun(t, db, workDir, "verifying")
	req := reviewReq(t.TempDir(), workDir)
	req.ReviewerAgent = req.SupervisorAgent
	if _, err := orchestrator.RunTaskReviews(context.Background(), db, &queueStub{}, req); err == nil {
		t.Fatal("R and X must have distinct persisted identities")
	}
}

func reviewReqNoR(runDir, workDir string) orchestrator.ReviewRequest {
	r := reviewReq(runDir, workDir)
	r.ReviewerEnabled = false
	return r
}

func TestRunTaskReviewsWithoutReviewer(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupReviewRun(t, db, workDir, "verifying")
	stub := &queueStub{outcomes: []opencode.Outcome{
		reviewOutcomeFor(t, contracts.VerdictApprove, "t1", devClaimEvidence()),
	}}
	res, err := orchestrator.RunTaskReviews(ctx, db, stub, reviewReqNoR(t.TempDir(), workDir))
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != orchestrator.ReviewActionApprove {
		t.Fatalf("action: %+v", res)
	}
	if stub.calls != 1 {
		t.Fatalf("expected only the X call, got %d", stub.calls)
	}
}

func TestRunTaskReviewsRunnerError(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupReviewRun(t, db, workDir, "verifying")
	stub := &cancelStub{cancel: func() {}, err: context.DeadlineExceeded}
	res, err := orchestrator.RunTaskReviews(ctx, db, stub, reviewReq(t.TempDir(), workDir))
	if err != nil {
		t.Fatalf("runner failure must be contained as blocked, got error: %v", err)
	}
	if res.Action != orchestrator.ReviewActionBlocked {
		t.Fatalf("action: %+v", res)
	}
	task, rerr := db.GetTask(ctx, db, "t1")
	if rerr != nil || task.Status != "blocked" {
		t.Fatalf("review pipeline failure must block, got %+v %v", task, rerr)
	}
}

func TestRunTaskReviewsBlockedVerdict(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupReviewRun(t, db, workDir, "verifying")
	stub := &queueStub{outcomes: []opencode.Outcome{
		reviewOutcomeFor(t, contracts.VerdictBlocked, "t1", map[string]string{"FR-01": "x"}),
		reviewOutcomeFor(t, contracts.VerdictBlocked, "t1", map[string]string{"FR-01": "x"}),
	}}
	res, err := orchestrator.RunTaskReviews(ctx, db, stub, reviewReq(t.TempDir(), workDir))
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != orchestrator.ReviewActionBlocked {
		t.Fatalf("action: %+v", res)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != "blocked" {
		t.Fatalf("task: %+v %v", task, err)
	}
}

func TestRunTaskReviewsReworkBudgetExhausted(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupReviewRun(t, db, workDir, "verifying")
	stub := &queueStub{outcomes: []opencode.Outcome{
		reviewOutcomeFor(t, contracts.VerdictRework, "t1", map[string]string{"FR-01": "partial"}),
		reviewOutcomeFor(t, contracts.VerdictRework, "t1", map[string]string{"FR-01": "partial"}),
	}}
	req := reviewReq(t.TempDir(), workDir)
	req.MaxAttempts = 1
	res, err := orchestrator.RunTaskReviews(ctx, db, stub, req)
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != orchestrator.ReviewActionBlocked {
		t.Fatalf("exhausted rework budget must block, got %+v", res)
	}
}

func TestRunTaskReviewsSplitVerdict(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupReviewRun(t, db, workDir, "verifying")
	stub := &queueStub{outcomes: []opencode.Outcome{
		reviewOutcomeFor(t, contracts.VerdictSplit, "t1", map[string]string{"FR-01": "x"}),
		reviewOutcomeFor(t, contracts.VerdictSplit, "t1", map[string]string{"FR-01": "x"}),
	}}
	res, err := orchestrator.RunTaskReviews(ctx, db, stub, reviewReq(t.TempDir(), workDir))
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != orchestrator.ReviewActionBlocked {
		t.Fatalf("action: %+v", res)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != "blocked" {
		t.Fatalf("task: %+v %v", task, err)
	}
}

func seedPersistedReview(t *testing.T, db *storage.DB, id, reviewer, doc string) {
	t.Helper()
	rev, err := contracts.DecodeReview([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	err = db.Transact(context.Background(), func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateReview(ctx, conn, id, "run-1", "t1", "att-1", reviewer, rev); err != nil {
			return err
		}
		return db.AppendEvent(ctx, conn, "run-1", "t1", orchestrator.EventTaskReviewed, reviewer,
			`{"review_id":"`+id+`","verdict":"`+string(rev.Verdict)+`"}`, "corr-rev")
	})
	if err != nil {
		t.Fatal(err)
	}
}

func persistedReviewDoc(verdict contracts.Verdict, findings string) string {
	body := map[string]any{
		"schema_version": 1, "task_id": "t1", "verdict": verdict, "findings": json.RawMessage(findings),
		"requirement_evidence": devClaimEvidence(), "rationale": "already judged",
	}
	raw, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}
	return string(raw)
}

var persistedDocApprove = persistedReviewDoc(contracts.VerdictApprove, `[]`)
var persistedDocRework = persistedReviewDoc(contracts.VerdictRework, `[{"severity":"major","file":"a.go","line":1,"scenario":"bug","remediation":"fix"}]`)

func reviewCount(t *testing.T, db *storage.DB) int {
	t.Helper()
	reviews, err := db.ListReviews(context.Background(), db, "att-1")
	if err != nil {
		t.Fatal(err)
	}
	return len(reviews)
}

// A crash after the reviews were persisted but before the approval must
// not spend model calls again: the resume reuses the persisted verdicts.
func TestRunTaskReviewsReusesPersistedReviews(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupReviewRun(t, db, workDir, "verifying")
	seedPersistedReview(t, db, "rev-r", "reviewer", persistedDocApprove)
	seedPersistedReview(t, db, "rev-x", "architect", persistedDocApprove)
	stub := &queueStub{}
	res, err := orchestrator.RunTaskReviews(ctx, db, stub, reviewReq(t.TempDir(), workDir))
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != orchestrator.ReviewActionApprove {
		t.Fatalf("action: %+v", res)
	}
	if stub.calls != 0 {
		t.Fatalf("persisted reviews must not spawn agent runs, got %d", stub.calls)
	}
	if n := reviewCount(t, db); n != 2 {
		t.Fatalf("no duplicate reviews may be persisted, got %d", n)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != "approved" {
		t.Fatalf("task: %+v %v", task, err)
	}
}

func TestRunTaskReviewsReusesPersistedRework(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupReviewRun(t, db, workDir, "verifying")
	seedPersistedReview(t, db, "rev-r", "reviewer", persistedDocRework)
	seedPersistedReview(t, db, "rev-x", "architect", persistedDocRework)
	stub := &queueStub{}
	res, err := orchestrator.RunTaskReviews(ctx, db, stub, reviewReq(t.TempDir(), workDir))
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != orchestrator.ReviewActionRework {
		t.Fatalf("action: %+v", res)
	}
	if stub.calls != 0 {
		t.Fatalf("persisted reviews must not spawn agent runs, got %d", stub.calls)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != "rework" {
		t.Fatalf("task: %+v %v", task, err)
	}
}

// A crash between the R and X persist runs only the missing supervisor:
// the independent review is evidence and must not be bought twice.
func TestRunTaskReviewsOnlyRunsMissingSupervisor(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupReviewRun(t, db, workDir, "verifying")
	seedPersistedReview(t, db, "rev-r", "reviewer", persistedDocRework)
	stub := &queueStub{outcomes: []opencode.Outcome{
		reviewOutcomeFor(t, contracts.VerdictApprove, "t1", devClaimEvidence()),
	}}
	res, err := orchestrator.RunTaskReviews(ctx, db, stub, reviewReq(t.TempDir(), workDir))
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != orchestrator.ReviewActionApprove {
		t.Fatalf("action: %+v", res)
	}
	if stub.calls != 1 {
		t.Fatalf("only the missing supervisor may run, got %d", stub.calls)
	}
	if n := reviewCount(t, db); n != 2 {
		t.Fatalf("expected the persisted R plus one X, got %d", n)
	}
}

// Unrelated dirty paths (build outputs, harness scaffolding, other tasks'
// work) must never enter the review scope: the reviewer reports on the
// task's files, not on whatever else happens to be untracked.
func TestRunTaskReviewsIgnoresOutOfScopeDirt(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupReviewRun(t, db, workDir, "verifying")
	// A compiled binary at the repo root, exactly like the real run that
	// was rejected as "out of scope".
	if err := os.WriteFile(filepath.Join(workDir, "adgr"), []byte("\x00\x01binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	runDir := t.TempDir()
	stub := &queueStub{outcomes: []opencode.Outcome{
		reviewOutcomeFor(t, contracts.VerdictApprove, "t1", devClaimEvidence()),
		reviewOutcomeFor(t, contracts.VerdictApprove, "t1", devClaimEvidence()),
	}}
	if _, err := orchestrator.RunTaskReviews(ctx, db, stub, reviewReq(runDir, workDir)); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"review-t1-1-reviewer.md", "review-t1-1-architect.md"} {
		raw, err := os.ReadFile(filepath.Join(runDir, "prompts", name))
		if err != nil {
			t.Fatalf("missing prompt %s: %v", name, err)
		}
		prompt := string(raw)
		if strings.Contains(prompt, "adgr") {
			t.Fatalf("%s must not list out-of-scope dirt:\n%s", name, prompt)
		}
		if !strings.Contains(prompt, "- y.txt") {
			t.Fatalf("%s must list the task files:\n%s", name, prompt)
		}
		if !strings.Contains(prompt, "Do not report issues about files outside the task files list") {
			t.Fatalf("%s must forbid out-of-scope findings:\n%s", name, prompt)
		}
	}
}

func TestRunTaskReviewsReworkAfterContainedAbortConsumesNoBudget(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	if err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := db.CreateRun(ctx, conn, "run-1", "running", "h", "p"); err != nil {
			return err
		}
		plan := devTaskPlan()
		if err := db.CreatePlanVersion(ctx, conn, "pv-1", "run-1", 1, plan); err != nil {
			return err
		}
		if err := db.CreateTasks(ctx, conn, "run-1", "pv-1", "verifying", plan.Tasks); err != nil {
			return err
		}
		if err := db.CreateAttempt(ctx, conn, storage.Attempt{ID: "att-unknown", RunID: "run-1", TaskID: "t1", N: 1, Status: "unknown", LeaseToken: 1}); err != nil {
			return err
		}
		if err := db.CreateAttempt(ctx, conn, storage.Attempt{ID: "att-1", RunID: "run-1", TaskID: "t1", N: 2, Status: "succeeded", LeaseToken: 2}); err != nil {
			return err
		}
		if err := db.FinishAttempt(ctx, conn, "att-1", "succeeded", intPtr(0), "outhash", storage.AttemptAudit{}); err != nil {
			return err
		}
		if err := db.CreateGateResult(ctx, conn, storage.GateResult{ID: "g-1", RunID: "run-1", TaskID: "t1", AttemptID: "att-1", CommandJSON: `["go","test","./..."]`, ExitCode: 0, OutputHash: "h", OutputExcerpt: "ok", Passed: true}); err != nil {
			return err
		}
		_, err := conn.ExecContext(ctx, `UPDATE tasks SET attempt_count=2 WHERE id='t1'`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	stub := &queueStub{outcomes: []opencode.Outcome{
		reviewOutcomeFor(t, contracts.VerdictRework, "t1", map[string]string{"FR-01": "partial"}),
		reviewOutcomeFor(t, contracts.VerdictRework, "t1", map[string]string{"FR-01": "partial"}),
	}}
	req := reviewReq(t.TempDir(), workDir)
	req.AttemptID = "att-1"
	req.MaxAttempts = 2
	res, err := orchestrator.RunTaskReviews(ctx, db, stub, req)
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != orchestrator.ReviewActionRework {
		t.Fatalf("one productive attempt plus one contained abort must still allow rework, got %+v", res)
	}
	task, err := db.GetTask(ctx, db, "t1")
	if err != nil || task.Status != "rework" {
		t.Fatalf("task: %+v %v", task, err)
	}
}

type flakyReviewRunner struct {
	calls int
}

func (f *flakyReviewRunner) Run(_ context.Context, _ opencode.RunConfig) (opencode.Outcome, error) {
	f.calls++
	if f.calls == 1 {
		return opencode.Outcome{}, fmt.Errorf("agent run failed: %w", opencode.ErrInvalidStream)
	}
	return opencode.Outcome{SessionID: "ses", Result: opencode.Result{Texts: []string{persistedDocApprove}, TerminalReason: "stop"}}, nil
}

func TestRunTaskReviewsRetriesReadOnlyInvalidStream(t *testing.T) {
	t.Parallel()
	db := plannerDB(t)
	ctx := context.Background()
	workDir := initTaskRepo(t)
	setupReviewRun(t, db, workDir, "verifying")
	stub := &flakyReviewRunner{}
	res, err := orchestrator.RunTaskReviews(ctx, db, stub, reviewReq(t.TempDir(), workDir))
	if err != nil {
		t.Fatal(err)
	}
	if res.Action != orchestrator.ReviewActionApprove || stub.calls < 2 {
		t.Fatalf("reviewer retry failed: action=%+v calls=%d", res, stub.calls)
	}
}

func TestReviewPriorGateCompatibility(t *testing.T) {
	ctx := context.Background()
	db := plannerDB(t)
	work := initTaskRepo(t)
	setupReviewAttempt(t, db, "verifying")
	if err := db.CreateGateResult(ctx, db, storage.GateResult{ID: "previous", RunID: "run-1", TaskID: "t1", AttemptID: "att-1", CommandJSON: `["go","test"]`, ExitCode: 1, OutputExcerpt: "--- FAIL: TestBinaryE2E (1s)\n main_test.go:68: PRIVATE_BODY\n--- FAIL: TestStatusAndReindex (0s)\n--- FAIL: TestBad/PRIVATE_BODY\n"}); err != nil {
		t.Fatal(err)
	}
	for i, status := range []string{"unknown", "succeeded"} {
		if err := db.CreateAttempt(ctx, db, storage.Attempt{ID: fmt.Sprintf("att-%d", i+2), RunID: "run-1", TaskID: "t1", N: i + 2, Status: status, LeaseToken: int64(i + 2)}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO execution_intents(id,run_id,workspace,phase,revision,outcome,evidence,created_at,updated_at) VALUES('i','run-1','w','settled',4,'aborted','proof','now','now')"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, "INSERT INTO execution_attempt_claims(attempt_id,intent_id,run_id,created_at) VALUES('att-2','i','run-1','now')"); err != nil {
		t.Fatal(err)
	}
	if err := db.FinishAttempt(ctx, db, "att-3", "succeeded", intPtr(0), "out", storage.AttemptAudit{}); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateGateResult(ctx, db, storage.GateResult{ID: "current", RunID: "run-1", TaskID: "t1", AttemptID: "att-3", CommandJSON: `["go","test","./..."]`, OutputHash: "h", Passed: true}); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	req := reviewReq(dir, work)
	req.AttemptID = "att-3"
	seedReviewProof(t, db, "att-3")
	ok := reviewOutcomeFor(t, contracts.VerdictApprove, "t1", devClaimEvidence())
	out, err := orchestrator.RunTaskReviews(ctx, db, &queueStub{outcomes: []opencode.Outcome{ok, ok}}, req)
	if err != nil || out.Action != orchestrator.ReviewActionApprove {
		t.Fatalf("%+v %v", out, err)
	}
	for _, role := range []string{"reviewer", "architect"} {
		b, err := os.ReadFile(filepath.Join(dir, "prompts", "review-t1-3-"+role+".md"))
		if err != nil {
			t.Fatal(err)
		}
		p := string(b)
		if !strings.Contains(p, "TestBinaryE2E, TestStatusAndReindex") || strings.Contains(p, "PRIVATE_BODY") || !strings.Contains(p, "prior gate") {
			t.Errorf("%s missing isolated prior gate context", role)
		}
	}
}
