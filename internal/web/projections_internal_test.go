package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func boardFixture(t *testing.T) (*storage.DB, contracts.Config, string) {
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
	ws := filepath.Join(dir, "vibe-project")
	if err := db.CreateRun(ctx, db, "run-1", "running", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	plan := contracts.Plan{
		SchemaVersion: contracts.SchemaVersion,
		Requirements:  []contracts.Requirement{{ID: "FR-01", Text: "t", AcceptanceCriteria: "a"}},
		Tasks: []contracts.PlanTask{
			{ID: "t1", Title: "One", Description: "d", DependsOn: []string{}, RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"a"}, ExpectedFiles: []string{"app.txt"}, Verification: []string{"go version"}},
			{ID: "t2", Title: "Two", Description: "d", DependsOn: []string{}, RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"a"}, ExpectedFiles: []string{"app.txt"}, Verification: []string{"go version"}},
		},
		Risks: []string{}, OpenQuestions: []string{},
	}
	if err := db.CreatePlanVersion(ctx, db, "plan-1", "run-1", 1, plan); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateTasks(ctx, db, "run-1", "plan-1", "ready", plan.Tasks); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE tasks SET status='verifying', attempt_count=1 WHERE id='t2'`); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateBudget(ctx, db, storage.Budget{RunID: "run-1", MaxAttempts: 2, MaxReplans: 1, MaxWallSeconds: 3600}); err != nil {
		t.Fatal(err)
	}
	intent, err := db.PrepareExecutionIntent(ctx, "intent-1", "run-1", ws)
	if err != nil {
		t.Fatal(err)
	}
	intent, err = db.RecordIntentCheckpoint(ctx, "intent-1", intent.Revision, "refs/vibe/checkpoints/run-1/intent-1", strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, "intent-1", intent.Revision); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExpectExecutionEffect(ctx, "intent-1", "runtime", "worker-1", "expected"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.RecordExecutionEffect(ctx, "intent-1", "runtime", "worker-1", 1, "expected"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.QuarantineExecution(ctx, "intent-1", "manual"); err != nil {
		t.Fatal(err)
	}
	for _, ev := range [][3]string{
		{"", "run.plan_decided", "owner"},
		{"t1", "agent.text", "orchestrator"},
		{"", "execution.effect.observed", "orchestrator"},
	} {
		if err := db.AppendEvent(ctx, db, "run-1", ev[0], ev[1], ev[2], `{}`, ""); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.CreateAttempt(ctx, db, storage.Attempt{ID: "att-1", RunID: "run-1", TaskID: "t1", N: 1, Status: "succeeded", OutputHash: "out"}); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateReview(ctx, db, "rev-1", "run-1", "t1", "att-1", "reviewer", contracts.Review{TaskID: "t1", Verdict: "approve", Rationale: "looks good"}); err != nil {
		t.Fatal(err)
	}
	cfg := contracts.Config{Agents: contracts.AgentsConfig{
		Architect: contracts.AgentConfig{Model: "planner-model"},
		Developer: contracts.AgentConfig{Model: "dev-model"},
		Reviewer:  contracts.ReviewerConfig{AgentConfig: contracts.AgentConfig{Model: "rev-model"}},
	}}
	return db, cfg, ws
}

func TestClassifyEventProvenance(t *testing.T) {
	cases := []struct{ typ, actor, want string }{
		{"run.plan_decided", "owner", ProvenanceOwnerDecision},
		{"agent.text", "orchestrator", ProvenanceAgentClaim},
		{"run.prompt", "orchestrator", ProvenanceAgentClaim},
		{"execution.effect.observed", "orchestrator", ProvenanceRuntimeObserved},
		{"gateway.request.observed", "orchestrator", ProvenanceRuntimeObserved},
		{"run.agent_started", "orchestrator", ProvenanceRuntimeObserved},
		{"task.running", "orchestrator", ProvenanceControllerTransition},
	}
	for _, tc := range cases {
		if got := classifyEvent(tc.typ, tc.actor); got != tc.want {
			t.Fatalf("classifyEvent(%q,%q)=%q want %q", tc.typ, tc.actor, got, tc.want)
		}
	}
}

func TestBuildBoardPinsTrustedDerivations(t *testing.T) {
	db, cfg, ws := boardFixture(t)
	board, err := buildBoard(context.Background(), db, cfg, ws, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	if board.Project != filepath.Base(ws) || board.Status != "running" {
		t.Fatalf("project/status: %+v", board)
	}
	if board.Writer.Intent != 1 || board.Writer.Max != 1 || board.Writer.Observed != 1 {
		t.Fatalf("writer: %+v", board.Writer)
	}
	if board.Quarantine.RunOpen != 1 || board.Quarantine.Clean {
		t.Fatalf("quarantine: %+v", board.Quarantine)
	}
	if !board.NeedsAttention || len(board.AttentionReasons) != 1 || board.AttentionReasons[0] != "open_execution_incident" {
		t.Fatalf("attention: %+v", board)
	}
	if board.Budget == nil || board.Budget.AttemptsUsed != 1 || board.Budget.AttemptsMax != 2 || board.Budget.Percent != 50 {
		t.Fatalf("budget: %+v", board.Budget)
	}
	if len(board.Tasks) != 2 {
		t.Fatalf("tasks: %+v", board.Tasks)
	}
	byID := map[string]BoardTask{}
	for _, task := range board.Tasks {
		byID[task.ID] = task
	}
	if byID["t1"].Lane != "Ready" || byID["t1"].Agent != "Developer" || byID["t1"].AgentModel != "dev-model" {
		t.Fatalf("t1: %+v", byID["t1"])
	}
	if byID["t2"].Lane != "Verifying" || byID["t2"].Agent != "Reviewer" || byID["t2"].AgentModel != "rev-model" || byID["t2"].Attempts != 1 {
		t.Fatalf("t2: %+v", byID["t2"])
	}
	if len(board.Agents) != 3 || board.Agents[2].State != "waiting" {
		t.Fatalf("agents: %+v", board.Agents)
	}
	if board.LastEvent == nil || board.LastEvent.Provenance != ProvenanceRuntimeObserved {
		t.Fatalf("last event: %+v", board.LastEvent)
	}
}

func TestBuildBoardUnavailableBudgetIsNil(t *testing.T) {
	db, cfg, ws := boardFixture(t)
	if _, err := db.ExecContext(context.Background(), `DELETE FROM budgets WHERE run_id='run-1'`); err != nil {
		t.Fatal(err)
	}
	board, err := buildBoard(context.Background(), db, cfg, ws, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	if board.Budget != nil {
		t.Fatalf("missing budget must be nil/unavailable: %+v", board.Budget)
	}
}

func TestBoardRouteAndNotFound(t *testing.T) {
	db, cfg, ws := boardFixture(t)
	s := &Server{db: db, cfg: cfg, workspace: ws}
	s.routes()
	rec := httptest.NewRecorder()
	s.mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/runs/run-1/board", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var board Board
	if err := json.Unmarshal(rec.Body.Bytes(), &board); err != nil || board.RunID != "run-1" {
		t.Fatalf("body: %s %v", rec.Body.String(), err)
	}
	rec = httptest.NewRecorder()
	s.mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/runs/missing/board", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing run status=%d", rec.Code)
	}
}

func TestBuildChronologyMergesProvenance(t *testing.T) {
	db, cfg, ws := boardFixture(t)
	chronicle, err := buildChronology(context.Background(), db, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]bool{}
	for _, e := range chronicle.Entries {
		kinds[e.Kind] = true
		if e.Kind == "event" && e.Title == "run.plan_decided" && e.Provenance != ProvenanceOwnerDecision {
			t.Fatalf("owner event provenance: %+v", e)
		}
		if e.Kind == "review" && (e.Provenance != ProvenanceAgentClaim || e.Actor != "reviewer") {
			t.Fatalf("review provenance: %+v", e)
		}
	}
	for _, want := range []string{"event", "review", "effect"} {
		if !kinds[want] {
			t.Fatalf("missing kind %q in %+v", want, chronicle.Entries)
		}
	}
	_ = cfg
	_ = ws
}

func TestBuildEvidenceReportsUnavailableCandidateHonestly(t *testing.T) {
	db, _, _ := boardFixture(t)
	evidence, err := buildEvidence(context.Background(), db, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	if evidence.Available || evidence.Reason != "no execution result" {
		t.Fatalf("no result must be unavailable: %+v", evidence)
	}
	if evidence.Checkpoint == nil || evidence.Checkpoint.Ref == "" {
		t.Fatalf("checkpoint missing: %+v", evidence)
	}
	if len(evidence.Effects) != 1 || evidence.Effects[0].Kind != "runtime" {
		t.Fatalf("effects: %+v", evidence.Effects)
	}
	if evidence.Manifest.Available || len(evidence.Incidents) != 1 {
		t.Fatalf("manifest/incidents: %+v", evidence)
	}
	if evidence.Verification.Available || evidence.Verification.Reason != "no trusted policy" {
		t.Fatalf("verification must be explicitly unavailable: %+v", evidence.Verification)
	}
}

func TestChronologyAndEvidenceRoutes(t *testing.T) {
	db, cfg, ws := boardFixture(t)
	s := &Server{db: db, cfg: cfg, workspace: ws}
	s.routes()
	for _, path := range []string{"/api/v1/runs/run-1/chronology", "/api/v1/runs/run-1/evidence"} {
		rec := httptest.NewRecorder()
		s.mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status=%d body=%s", path, rec.Code, rec.Body.String())
		}
	}
	for _, path := range []string{"/api/v1/runs/missing/chronology", "/api/v1/runs/missing/evidence"} {
		rec := httptest.NewRecorder()
		s.mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s missing run status=%d", path, rec.Code)
		}
	}
}

func TestBoardIntentAloneIsNotAnObservedWorker(t *testing.T) {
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
	if err := db.CreateRun(ctx, db, "run-i", "running", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	ws := filepath.Join(dir, "ws")
	i, err := db.PrepareExecutionIntent(ctx, "intent-i", "run-i", ws)
	if err != nil {
		t.Fatal(err)
	}
	i, err = db.RecordIntentCheckpoint(ctx, "intent-i", i.Revision, "refs/vibe/checkpoints/run-i/cp", strings.Repeat("a", 40))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, "intent-i", i.Revision); err != nil {
		t.Fatal(err)
	}
	board, err := buildBoard(ctx, db, contracts.Config{}, ws, "run-i")
	if err != nil {
		t.Fatal(err)
	}
	if board.Writer.Intent != 1 || board.Writer.Observed != 0 {
		t.Fatalf("unsettled intent must not be an observed worker: %+v", board.Writer)
	}
}

func TestBoardDomainIncidentIsNotClean(t *testing.T) {
	db, cfg, ws := boardFixture(t)
	if _, err := db.ExecContext(context.Background(),
		`INSERT INTO execution_domain_incidents(key, code, status, revision, created_at, updated_at)
		 VALUES('dom-1','manual_test','open',1,'2026-12-01T00:00:00Z','2026-12-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	board, err := buildBoard(context.Background(), db, cfg, ws, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	if board.Quarantine.DomainOpen != 1 || board.Quarantine.Clean {
		t.Fatalf("domain incident must make the board unclean: %+v", board.Quarantine)
	}
	for _, reason := range board.AttentionReasons {
		if reason == "open_domain_incident" {
			return
		}
	}
	t.Fatalf("missing domain attention reason: %+v", board.AttentionReasons)
}

// OB-T2: a capped projection must declare that it is incomplete instead of
// presenting a truncated timeline as authoritative.
func TestBuildChronologyDeclaresTruncation(t *testing.T) {
	db, _, _ := boardFixture(t)
	ctx := context.Background()
	for i := 0; i < 2001; i++ {
		if err := db.AppendEvent(ctx, db, "run-1", "", "agent.tick", "agent", "{}", "corr"); err != nil {
			t.Fatal(err)
		}
	}
	out, err := buildChronology(ctx, db, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	if !out.Truncated || len(out.Entries) != 2000 {
		t.Fatalf("truncation not declared: truncated=%v entries=%d", out.Truncated, len(out.Entries))
	}
	found := false
	for _, m := range out.Missing {
		if m == "chronology_truncated" {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing reasons: %v", out.Missing)
	}
}
