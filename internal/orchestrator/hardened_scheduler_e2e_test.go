package orchestrator_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/offline"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

type idleRecoveryRuntime struct{}

func (idleRecoveryRuntime) Inventory(context.Context) ([]recovery.Worker, error) { return nil, nil }
func (idleRecoveryRuntime) Stop(context.Context, recovery.Worker) error          { return nil }

type hardenedLauncher struct {
	root          string
	j             sqlitejournal.Journal
	gw            *gateway.Gateway
	usage         gateway.Usage
	launches      int
	stubBLaunches int
	bVersions     []string
	messages      []string
	inputs        []string
}

func (l *hardenedLauncher) StagePath(id string) string {
	h := sha256.Sum256([]byte(id))
	return filepath.Join(l.root, hex.EncodeToString(h[:]))
}
func (l *hardenedLauncher) OutputPath(id string) string {
	return filepath.Join(l.root, ".outputs", filepath.Base(l.StagePath(id))+".jsonl")
}
func (l *hardenedLauncher) ObserveRetainedAll(_ context.Context, history []recovery.Intent) ([]podmanruntime.RetainedEffect, error) {
	var out []podmanruntime.RetainedEffect
	for _, i := range history {
		h := sha256.Sum256([]byte(i.ID))
		out = append(out, podmanruntime.RetainedEffect{IntentID: i.ID, ID: hex.EncodeToString(h[:]), Status: "exited", Stage: l.StagePath(i.ID)})
	}
	return out, nil
}
func (l *hardenedLauncher) Launch(ctx context.Context, i recovery.Intent, lease *workspace.Lease, cfg opencode.RunConfig) (opencode.Outcome, error) {
	return l.LaunchRework(ctx, i, lease, cfg, workspace.ReworkTree{})
}

// LaunchRework exports the independently verified start tree into a fresh stage.
func (l *hardenedLauncher) LaunchRework(ctx context.Context, i recovery.Intent, lease *workspace.Lease, cfg opencode.RunConfig, startTree workspace.ReworkTree) (opencode.Outcome, error) {
	stage := l.StagePath(i.ID)
	if err := l.j.ExpectEffect(ctx, i.ID, "staging", stage, i.CheckpointCommit); err != nil {
		return opencode.Outcome{}, err
	}
	if _, err := startTree.Export(ctx, lease, i.RunID, i.ID, i.CheckpointCommit, stage, workspace.BaselineLimits{MaxFiles: 20, MaxFileBytes: 4096, MaxTotalBytes: 16384}); err != nil {
		return opencode.Outcome{}, err
	}
	if err := l.j.ObserveEffect(ctx, i.ID, "staging", stage, i.CheckpointCommit); err != nil {
		return opencode.Outcome{}, err
	}
	if err := os.WriteFile(filepath.Join(stage, "a.txt"), []byte("A\n"), 0o600); err != nil {
		return opencode.Outcome{}, err
	}
	previous, _ := os.ReadFile(filepath.Join(stage, "b.txt"))
	l.inputs = append(l.inputs, string(previous))
	l.launches++
	l.messages = append(l.messages, cfg.Message)
	b := "B-stub\n"
	if len(l.bVersions) > 0 {
		idx := l.launches - 1
		if idx >= len(l.bVersions) {
			idx = len(l.bVersions) - 1
		}
		b = l.bVersions[idx]
	} else if _, statErr := os.Stat(filepath.Join(stage, "b.txt")); statErr == nil && l.launches > l.stubBLaunches {
		b = "B-final\n"
	}
	if b != "omit" {
		if err := os.WriteFile(filepath.Join(stage, "b.txt"), []byte(b), 0o600); err != nil {
			return opencode.Outcome{}, err
		}
	}
	if err := os.WriteFile(filepath.Join(stage, "scripts", "check"), []byte("agent weakened\n"), 0o600); err != nil {
		return opencode.Outcome{}, err
	}
	name := "vibe-" + filepath.Base(stage)
	if err := l.j.ExpectEffect(ctx, i.ID, "container", name, "fixture-image"); err != nil {
		return opencode.Outcome{}, err
	}
	id := sha256.Sum256([]byte(i.ID))
	if err := l.j.ObserveEffect(ctx, i.ID, "container", name, hex.EncodeToString(id[:])); err != nil {
		return opencode.Outcome{}, err
	}
	raw := []byte(`{"type":"step_finish","sessionID":"fixture","part":{"reason":"stop"}}` + "\n")
	sum := sha256.Sum256(raw)
	hash := hex.EncodeToString(sum[:])
	if err := l.j.ExpectEffect(ctx, i.ID, "output", l.OutputPath(i.ID), hash); err != nil {
		return opencode.Outcome{}, err
	}
	if err := os.WriteFile(l.OutputPath(i.ID), raw, 0o600); err != nil {
		return opencode.Outcome{}, err
	}
	if err := l.j.ObserveEffect(ctx, i.ID, "output", l.OutputPath(i.ID), hash); err != nil {
		return opencode.Outcome{}, err
	}
	if l.gw != nil {
		token, err := l.gw.Authorize(i.ID, gateway.Route{Provider: "opencode-go", Model: "synthetic-model", Path: "/openai/v1/chat/completions"}, gateway.Limits{MaxRequests: 1, MaxRequestBytes: 4096, MaxResponseBytes: 4096, MaxOutputTokens: 16, MaxCostUSD: 0.01, Timeout: 5 * time.Second}, time.Now().Add(time.Hour))
		if err != nil {
			return opencode.Outcome{}, err
		}
		gwReq := httptest.NewRequest(http.MethodPost, "/openai/v1/chat/completions", strings.NewReader(`{"model":"synthetic-model","stream":false,"max_tokens":16,"messages":[]}`))
		gwReq.Header.Set("Authorization", "Bearer "+token)
		gwReq.Header.Set("X-Vibe-Intent", i.ID)
		gwReq.Header.Set("Content-Type", "application/json")
		gwRec := httptest.NewRecorder()
		l.gw.ServeHTTP(gwRec, gwReq)
		if gwRec.Code != http.StatusOK {
			return opencode.Outcome{}, fmt.Errorf("synthetic gateway: %d", gwRec.Code)
		}
		usage, err := l.gw.Summary(i.ID)
		if err != nil {
			return opencode.Outcome{}, err
		}
		l.usage = usage
		if err := l.gw.Revoke(i.ID); err != nil {
			return opencode.Outcome{}, err
		}
	}
	return opencode.Outcome{SessionID: "fixture", Result: opencode.Result{SessionID: "fixture", TerminalReason: "stop"}, OutputHash: hash}, nil
}

func TestHardenedSchedulerE2E(t *testing.T)                  { checkHardenedScheduler(t, "initial") }
func TestR9ReworkPreservesPreviousCandidate(t *testing.T)    { checkHardenedScheduler(t, "retry") }
func TestR9ReworkDoesNotPromoteFailedCandidate(t *testing.T) { checkHardenedScheduler(t, "blocked") }
func TestReworkCrashDoesNotReplayPreviousIntent(t *testing.T) {
	checkHardenedScheduler(t, "interrupted")
}
func checkHardenedScheduler(t *testing.T, scenario string) {
	retry, blocked := scenario != "initial", scenario == "blocked"
	maxAttempts := 1
	if retry {
		maxAttempts = 2
	}
	ctx := context.Background()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(root, "source")
	control := filepath.Join(root, "control")
	stages := filepath.Join(root, "stages")
	records := filepath.Join(root, "records")
	proofs := filepath.Join(root, "proofs")
	protected := filepath.Join(root, "protected")
	for _, p := range []string{source, control, stages, filepath.Join(stages, ".outputs"), records, proofs, filepath.Join(protected, "scripts"), filepath.Join(source, "scripts")} {
		if err := os.MkdirAll(p, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", source}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1", "GIT_AUTHOR_NAME=E2E", "GIT_AUTHOR_EMAIL=e2e@example.invalid", "GIT_COMMITTER_NAME=E2E", "GIT_COMMITTER_EMAIL=e2e@example.invalid")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "-q")
	for path, body := range map[string]string{
		filepath.Join(source, "app.txt"):             "baseline\n",
		filepath.Join(source, "scripts", "check"):    "weak\n",
		filepath.Join(source, "a_test.go"):           "package app\nimport (\"os\";\"testing\")\nfunc TestA(t *testing.T){if b,e:=os.ReadFile(\"a.txt\");e!=nil||len(b)==0{t.Fatal(e)}}\n",
		filepath.Join(source, "b_test.go"):           "package app\nimport (\"os\";\"testing\")\nfunc TestB(t *testing.T){if b,e:=os.ReadFile(\"b.txt\");e!=nil||len(b)==0{t.Fatal(e)}}\n",
		filepath.Join(source, "go.mod"):              "module e2e\n\ngo 1.23\n",
		filepath.Join(protected, "scripts", "check"): "trusted acceptance\n",
		filepath.Join(protected, "a_test.go"):        "package app\nimport (\"os\";\"testing\")\nfunc TestA(t *testing.T){if b,e:=os.ReadFile(\"a.txt\");e!=nil||len(b)==0{t.Fatal(e)}}\n",
	} {
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	git("add", ".")
	git("commit", "-qm", "baseline")
	base := git("rev-parse", "HEAD")

	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	cont := filepath.Join(root, "continuity.json")
	if err := os.WriteFile(cont, []byte(`{"version":1,"domains":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	auth := runtimeauthority.NewStore(filepath.Join(root, "authority.json"))
	auth.ContinuityPath = cont
	rec, guestToken, err := auth.Create(runtimeauthority.CreateRequest{DomainRoot: root, Journal: filepath.Join(root, "state.db"), VMName: "vm-e2e", MachineID: "machine-e2e", InstanceID: "instance-e2e"})
	if err != nil {
		t.Fatal(err)
	}
	guest := runtimeauthority.Guest{DomainRoot: root, Journal: filepath.Join(root, "state.db"), VMName: "vm-e2e", MachineID: "machine-e2e", InstanceID: "instance-e2e", Epoch: rec.Epoch, Token: guestToken}
	plan := contracts.Plan{SchemaVersion: contracts.SchemaVersion,
		Requirements: []contracts.Requirement{{ID: "FR-01", Text: "produce app", AcceptanceCriteria: "app"}},
		Tasks: []contracts.PlanTask{
			{ID: "t1", Title: "A", DependsOn: []string{}, RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"A"}, ExpectedFiles: []string{"a.txt", "b.txt", "scripts/check"}, Verification: []string{"go version"}},
			{ID: "t2", Title: "B", DependsOn: []string{"t1"}, RequirementIDs: []string{"FR-01"}, AcceptanceCriteria: []string{"B"}, ExpectedFiles: []string{"b.txt"}, Verification: []string{"go version"}},
		},
		Risks: []string{}, OpenQuestions: []string{}}
	repoRoot, _ := filepath.Abs(filepath.Join("..", ".."))
	runDir := filepath.Join(root, "run")
	if err := os.Mkdir(runDir, 0o700); err != nil {
		t.Fatal(err)
	}
	req := orchestrator.PlanRequest{RunID: "run-h", PRDMarkdown: "# PRD\nFR-01: app\n", RunDir: runDir, WorkspaceRoot: repoRoot, DeterministicPlan: &plan, Hardened: true, OfflineScope: &orchestrator.OfflineScope{Workspace: source, Baseline: base}, MaxAttempts: maxAttempts, CorrelationID: "corr", RequireApproval: true}
	planned, err := orchestrator.PlanRun(ctx, db, nil, req)
	if err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.ApprovePlan(ctx, db, testClock(), "run-h", planned.ApprovalID, "owner", true, "owner", ""); err != nil {
		t.Fatal(err)
	}
	dependency, err := verification.DependencyIdentity(source, []string{"go.mod"})
	if err != nil {
		t.Fatal(err)
	}
	protectedHash, err := verification.ProtectedIdentity(protected, []string{"scripts/check", "a_test.go"})
	if err != nil {
		t.Fatal(err)
	}
	criteria, err := verification.SaveCriteria(ctx, db, "run-h", "", verification.Criteria{Requirements: []verification.Criterion{{ID: "FR-01", Text: "trusted-a", Mandatory: true}, {ID: "C2", Text: "trusted-b", Mandatory: true}}})
	if err != nil {
		t.Fatal(err)
	}
	policy, err := verification.SavePolicy(ctx, db, "run-h", verification.Policy{
		CriteriaVersion: criteria.Criteria.Version,
		Checks:          []verification.Check{{ID: "trusted-a", Command: []string{"trusted-task"}, Mandatory: true, Covers: []string{"FR-01"}, Scope: verification.ScopeTask}, {ID: "trusted-b", Command: []string{"trusted-final"}, Mandatory: true, Covers: []string{"C2"}, Scope: verification.ScopeRun}},
		ProtectedPaths:  []string{"scripts/check", "a_test.go"}, ProtectedTestsHash: protectedHash, RuntimeIdentity: "fake-runtime/v1", DependencyIdentity: dependency,
		FunctionalBindingVersion: verification.FunctionalBindingVersion,
		FunctionalBindings:       []verification.FunctionalBinding{{RequirementID: "FR-01", CheckID: "trusted-a", TestFile: "a_test.go", TestName: "TestA"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = policy
	gw, err := gateway.New("http://127.0.0.1:9", []byte("synthetic-key"), e2eJSONTransport{})
	if err != nil {
		t.Fatal(err)
	}
	defer gw.Close()
	launcher := &hardenedLauncher{root: stages, j: sqlitejournal.Journal{DB: db}, gw: gw}
	if retry {
		launcher.bVersions = []string{"wrong\n", "B-stub\n", "B-final\n"}
	}
	if blocked {
		launcher.bVersions = []string{"omit", "wrong\n", "B-stub\n"}
	}
	pipeline, err := offline.New(control, records, proofs, db, idleRecoveryRuntime{}, launcher, workspace.CandidateLimits{MaxChanges: 4, MaxFileBytes: 4096, MaxTotalBytes: 16384})
	if err != nil {
		t.Fatal(err)
	}
	verifyRuntime := verification.FakeRuntime{Name: "fake-runtime/v1", Handler: func(r verification.RuntimeRequest) (verification.RuntimeOutcome, error) {
		body, err := os.ReadFile(filepath.Join(r.WorkDir, "scripts", "check"))
		if err != nil {
			return verification.RuntimeOutcome{}, err
		}
		a, err := os.ReadFile(filepath.Join(r.WorkDir, "a.txt"))
		if err != nil || string(a) != "A\n" {
			return verification.RuntimeOutcome{ExitCode: 1}, nil
		}
		bb, err := os.ReadFile(filepath.Join(r.WorkDir, "b.txt"))
		if err != nil {
			return verification.RuntimeOutcome{ExitCode: 1}, nil
		}
		if string(body) != "trusted acceptance\n" {
			return verification.RuntimeOutcome{ExitCode: 1}, nil
		}
		switch r.Command[0] {
		case "trusted-task":
			if !strings.HasPrefix(string(bb), "B") {
				return verification.RuntimeOutcome{ExitCode: 1}, nil
			}
			return verification.RuntimeOutcome{ExitCode: 0, Stdout: "=== RUN   TestA\n--- PASS: TestA (0.00s)\nPASS\n"}, nil
		case "trusted-final":
			if string(bb) != "B-final\n" {
				return verification.RuntimeOutcome{ExitCode: 1}, nil
			}
		default:
			return verification.RuntimeOutcome{ExitCode: 1}, nil
		}
		return verification.RuntimeOutcome{ExitCode: 0}, nil
	}}
	review := &queueStub{outcomes: []opencode.Outcome{
		reviewOutcomeFor(t, contracts.VerdictApprove, planned.Order[0], claimEvidence("A", "a.txt", "ref:a.txt", "trusted-a", "a_test.go")),
		reviewOutcomeFor(t, contracts.VerdictApprove, planned.Order[1], claimEvidence("B", "b.txt", "ref:b.txt", "trusted-a", "a_test.go")),
	}}
	if blocked {
		review.outcomes = []opencode.Outcome{reviewOutcomeFor(t, contracts.VerdictRework, planned.Order[0], map[string]string{"FR-01": "partial"})}
	}
	cfg := orchestrator.LoopConfig{
		RunID: "run-h", RunDir: runDir, WorkspaceRoot: repoRoot, WorkDir: source,
		Executable: "fake", CLIVersion: "9.9.9", ArchitectAgent: "architect", ArchitectModel: "m",
		DeveloperAgent: "developer", DeveloperModel: "m", ReviewerEnabled: false,
		Env: []string{"PATH=/usr/bin:/bin"}, GateCommand: []string{"./scripts/check"},
		SchemaReview:   filepath.Join(repoRoot, "internal/contracts/schema/review.schema.json"),
		TimeoutAttempt: time.Minute, TimeoutGate: time.Minute, TimeoutReview: time.Minute, TimeoutPlan: time.Minute,
		MaxOutputBytes: 1 << 20, MaxAttempts: maxAttempts, MaxReplans: 1, CorrelationID: "corr",
		Offline: &orchestrator.OfflineExecution{Pipeline: pipeline, Invocation: opencode.RunConfig{Agent: "developer", Model: "synthetic", Message: "implement", Timeout: time.Minute}, Runtime: verifyRuntime, ProtectedRoot: protected, DependencyPaths: []string{"go.mod"}, Authority: auth, Guest: guest},
	}
	if scenario == "interrupted" {
		stop, cancel := context.WithCancel(ctx)
		defer cancel()
		stop = recovery.ObserveTransitions(stop, func(name string) {
			if name == "before.bookkeeping" && launcher.launches == 2 {
				cancel()
			}
		})
		if _, err := orchestrator.Loop(stop, db, review, cfg); err == nil || launcher.launches != 2 {
			t.Fatalf("expected interruption after rework settlement: %v launches=%d", err, launcher.launches)
		}
	}
	out, err := orchestrator.Loop(ctx, db, review, cfg)
	if scenario == "interrupted" {
		if err != nil || launcher.launches != 2 || out.Completed || out.RunStatus != "running" {
			t.Fatalf("expected recovery only: %+v %v %v", out, launcher.inputs, err)
		}
		task, e := db.GetTask(ctx, db, planned.Order[0])
		if e != nil || task.Status != "verifying" || task.AttemptCount != 2 {
			t.Fatalf("recovered %+v %v", task, e)
		}
		out, err = orchestrator.Loop(ctx, db, review, cfg)
	}
	if scenario == "interrupted" && launcher.launches != 3 {
		t.Fatalf("replayed or lost attempt: %v %v", launcher.inputs, err)
	}
	if err != nil {
		t.Fatalf("loop: %v", err)
	}
	if blocked {
		if out.Completed || out.RunStatus != "blocked" || len(launcher.inputs) != 3 || launcher.inputs[2] != "wrong\n" {
			t.Fatalf("expected blocked after contained abort and two productive attempts: %q %+v", launcher.inputs, out)
		}
		for n, status := range []string{"unknown", "succeeded", "succeeded"} {
			a, e := db.GetAttempt(ctx, db, planned.Order[0], n+1)
			if e != nil || a.Status != status {
				t.Fatalf("attempt %d %+v %v", n, a, e)
			}
		}
		var promoted int
		if err := db.QueryRowContext(ctx, "SELECT count(*) FROM run_integrated_heads WHERE run_id='run-h'").Scan(&promoted); err != nil || promoted != 0 {
			t.Fatalf("promoted failed task %d %v", promoted, err)
		}
		return
	}
	if retry && (len(launcher.inputs) < 2 || launcher.inputs[1] != "wrong\n") {
		t.Fatalf("rework discarded previous candidate: %q %+v", launcher.inputs, out)
	}
	if !out.Completed || out.RunStatus != "completed" {
		t.Fatalf("run: %+v", out)
	}
	run, err := db.GetRun(ctx, db, "run-h")
	if err != nil || run.Status != "completed" {
		t.Fatalf("run state: %+v %v", run, err)
	}
	candidate, err := verification.LatestCandidate(ctx, db, "run-h")
	if err != nil || candidate.Commit == "" {
		t.Fatalf("candidate: %+v %v", candidate, err)
	}
	manifest, err := verification.LatestManifestForRun(ctx, db, "run-h")
	if err != nil || manifest.Status != verification.StatusPassed || manifest.Scope != verification.ScopeRun {
		t.Fatalf("run manifest: %+v %v", manifest, err)
	}
	executionRepo := filepath.Join(runDir, "execution-repo")
	gitExec := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-C", executionRepo}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_CONFIG_NOSYSTEM=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("execution git %v: %v %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	if strings.Contains(gitExec("show", candidate.Commit+":scripts/check"), "trusted acceptance") {
		t.Fatal("protected test was not restored in the disposable candidate; trusted copy must not alter the candidate")
	}
	if gitExec("show", candidate.Commit+":a.txt") != "A" || gitExec("show", candidate.Commit+":b.txt") != "B-final" {
		t.Fatal("integrated candidate does not contain both task results")
	}
	manifests, err := verification.ManifestsForRun(ctx, db, "run-h")
	if err != nil {
		t.Fatal(err)
	}
	var tasks []verification.Manifest
	for _, m := range manifests {
		if m.Scope == verification.ScopeTask {
			tasks = append(tasks, m)
		}
	}
	if retry {
		if len(tasks) != 3 || tasks[0].BaselineCommit != base || tasks[1].BaselineCommit != base || tasks[0].Status != verification.StatusFailed {
			t.Fatalf("rework chain: %+v", tasks)
		}
		tasks = tasks[1:]
	}
	if len(tasks) != 2 || tasks[1].BaselineCommit != tasks[0].CandidateCommit || tasks[1].CandidateCommit != candidate.Commit {
		t.Fatalf("integrated chain: %+v", tasks)
	}
	t.Logf("B0=%s C1=%s C2=%s", base, tasks[0].CandidateCommit, tasks[1].CandidateCommit)
	t.Logf("task_manifests=%s,%s run_manifest=%s", tasks[0].ID, tasks[1].ID, manifest.ID)
	if git("rev-parse", "HEAD") != base || git("status", "--porcelain") != "" {
		t.Fatal("authoritative checkout altered")
	}
	if launcher.usage.Requests != 1 || launcher.usage.BillingSource != "go" {
		t.Fatalf("gateway usage not bound to scheduler intent: %+v", launcher.usage)
	}
	t.Logf("run=%s baseline=%s candidate=%s", run.Status, base, candidate.Commit)
	t.Logf("run_manifest=%s hash=%s", manifest.ID, manifest.ManifestHash)
	rows, err := db.QueryContext(ctx, `SELECT DISTINCT command_json FROM gate_results WHERE run_id=? ORDER BY command_json`, "run-h")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var commands []string
	for rows.Next() {
		var cmd string
		if err := rows.Scan(&cmd); err != nil {
			t.Fatal(err)
		}
		commands = append(commands, cmd)
	}
	if len(commands) != 1 || !strings.Contains(commands[0], "trusted-task") {
		t.Fatalf("gate command not bound to task policy check: %v", commands)
	}
}

type e2eJSONTransport struct{}

func (e2eJSONTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	body := `{"object":"chat.completion","choices":[],"usage":{"prompt_tokens":3,"completion_tokens":2,"cost":0.0,"opencode":{"billing_source":"go","list_cost":0,"allowance":0.0}}}`
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": []string{"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
}
