package verification

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

const (
	testRun  = "run-1"
	testTask = "t-1"
	testAtt  = "att-1"
)

func fixture(t *testing.T) (*storage.DB, string) {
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
	ws := filepath.Join(dir, "ws")
	if err := db.CreateRun(ctx, db, testRun, "running", "h", "prd.md"); err != nil {
		t.Fatal(err)
	}
	plan := contracts.Plan{
		SchemaVersion: contracts.SchemaVersion,
		Requirements:  []contracts.Requirement{{ID: "FR-1", Text: "t", AcceptanceCriteria: "a"}},
		Tasks:         []contracts.PlanTask{{ID: testTask, Title: "One", Description: "d", DependsOn: []string{}, RequirementIDs: []string{"FR-1"}, AcceptanceCriteria: []string{"a"}, ExpectedFiles: []string{"app.txt"}, Verification: []string{"go version"}}},
		Risks:         []string{}, OpenQuestions: []string{},
	}
	if err := db.CreatePlanVersion(ctx, db, "pv-1", testRun, 1, plan); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateTasks(ctx, db, testRun, "pv-1", "verifying", plan.Tasks); err != nil {
		t.Fatal(err)
	}
	if err := db.UpdateRun(ctx, db, testRun, "running", "pv-1", ""); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateAttempt(ctx, db, storage.Attempt{ID: testAtt, RunID: testRun, TaskID: testTask, N: 1, Status: "succeeded"}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE attempts SET ended_at='2000-01-01T00:00:00Z' WHERE id=?`, testAtt); err != nil {
		t.Fatal(err)
	}
	return db, ws
}

func seedCandidate(t *testing.T, db *storage.DB, ws, intentID, baseCommit, candCommit string) {
	t.Helper()
	ctx := context.Background()
	intent, err := db.PrepareExecutionIntent(ctx, intentID, testRun, ws)
	if err != nil {
		t.Fatal(err)
	}
	intent, err = db.RecordIntentCheckpoint(ctx, intentID, intent.Revision, "refs/vibe/checkpoints/run-1/"+intentID, baseCommit)
	if err != nil {
		t.Fatal(err)
	}
	intent, err = db.AuthorizeExecutionIntent(ctx, intentID, intent.Revision)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.SettleExecutionIntent(ctx, intentID, intent.Revision, "authorized", "reconciled", strings.Repeat("e", 64)); err != nil {
		t.Fatal(err)
	}
	if err := db.BindExecutionResult(ctx, storage.ExecutionResult{
		IntentID: intentID, AttemptID: testAtt,
		CandidateRef: "refs/vibe/checkpoints/run-1/" + intentID + "/candidate", CandidateCommit: candCommit,
		OutputHash: strings.Repeat("c", 64), Evidence: strings.Repeat("e", 64),
	}); err != nil {
		t.Fatal(err)
	}
}

func configure(t *testing.T, db *storage.DB) (CriteriaVersion, PolicyVersion) {
	t.Helper()
	ctx := context.Background()
	criteria, err := SaveCriteria(ctx, db, testRun, "", Criteria{Requirements: []Criterion{{ID: "C1", Text: "must pass", Mandatory: true}}})
	if err != nil {
		t.Fatal(err)
	}
	policy, err := SavePolicy(ctx, db, testRun, Policy{
		CriteriaVersion:    criteria.Criteria.Version,
		Checks:             []Check{{ID: "trusted", Command: []string{"trusted-check"}, Mandatory: true, Covers: []string{"C1"}}},
		ProtectedTestsHash: HashBytes([]byte("protected")), RuntimeIdentity: "fake/v1", DependencyIdentity: "deps/v1",
	})
	if err != nil {
		t.Fatal(err)
	}
	return criteria, policy
}

func admit(t *testing.T, db *storage.DB, scope, task, attempt, cand, base string) Admission {
	t.Helper()
	adm, err := AdmitVerification(context.Background(), db, AdmitRequest{
		RunID: testRun, Scope: scope, TaskID: task, AttemptID: attempt,
		CandidateCommit: cand, BaselineCommit: base,
		RuntimeIdentity: "fake/v1", DependencyIdentity: "deps/v1",
		ProtectedTestsHash: HashBytes([]byte("protected")),
	})
	if err != nil {
		t.Fatal(err)
	}
	return adm
}

func manifestFor(t *testing.T, db *storage.DB, adm Admission, criteria CriteriaVersion, policy PolicyVersion, pass bool) Manifest {
	t.Helper()
	cmdHash := commandHash(policy.Policy.Checks[0].Command)
	m, err := SaveManifest(context.Background(), db, Manifest{
		AdmissionID: adm.ID, Scope: adm.Scope, RunID: testRun, TaskID: adm.TaskID, AttemptID: adm.AttemptID,
		CandidateRef: "refs/vibe/checkpoints/run-1/x/candidate", CandidateCommit: adm.CandidateCommit, BaselineCommit: adm.BaselineCommit,
		CriteriaVersion: criteria.Criteria.Version, CriteriaHash: criteria.Hash,
		PolicyVersion: policy.Policy.Version, PolicyHash: policy.Hash,
		RuntimeIdentity: adm.RuntimeIdentity, DependencyIdentity: adm.DependencyIdentity,
		ProtectedTestsHash: adm.ProtectedTestsHash,
		Results:            []CheckResult{{ID: "trusted", CommandHash: cmdHash, ExitCode: 0, Passed: pass}},
		Status:             StatusPassed,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RecordAttestation(context.Background(), db, testRun, adm.ProtectedTestsHash, adm.DependencyIdentity, adm.RuntimeIdentity); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestCriteriaMaterialChangeAndPolicyValidation(t *testing.T) {
	db, _ := fixture(t)
	ctx := context.Background()
	c := Criteria{Requirements: []Criterion{{ID: "C1", Text: "one", Mandatory: true}}}
	v1, err := SaveCriteria(ctx, db, testRun, "", c)
	if err != nil || v1.Criteria.Version != 1 {
		t.Fatalf("v1: %+v %v", v1, err)
	}
	c.Requirements = append(c.Requirements, Criterion{ID: "C2", Text: "two", Mandatory: false})
	if _, err := SaveCriteria(ctx, db, testRun, "", c); !errors.Is(err, ErrNotAuthorized) {
		t.Fatalf("material change without authorization: %v", err)
	}
	if _, err := SaveCriteria(ctx, db, testRun, "owner-approved", c); err != nil {
		t.Fatal(err)
	}
	decisions, err := DecisionsForRun(ctx, db, testRun)
	if err != nil || len(decisions) != 1 || decisions[0].Kind != "criteria_change" {
		t.Fatalf("decisions: %+v %v", decisions, err)
	}
	if _, err := SavePolicy(ctx, db, testRun, Policy{CriteriaVersion: 2, Checks: []Check{{ID: "x", Command: []string{"sh", "-c", "true"}}}, ProtectedTestsHash: HashBytes([]byte("p")), RuntimeIdentity: "r", DependencyIdentity: "d"}); err == nil {
		t.Fatal("shell policy must be rejected")
	}
	if _, err := SavePolicy(ctx, db, testRun, Policy{CriteriaVersion: 2, Checks: []Check{{ID: "x", Command: []string{"trusted"}}}, ProtectedTestsHash: HashBytes([]byte("p")), RuntimeIdentity: "r", DependencyIdentity: "d"}); err == nil {
		t.Fatal("uncovered mandatory criterion must be rejected")
	}
}

func TestManifestAuthenticity(t *testing.T) {
	db, ws := fixture(t)
	ctx := context.Background()
	base, cand := strings.Repeat("a", 40), strings.Repeat("b", 40)
	seedCandidate(t, db, ws, "intent-1", base, cand)
	criteria, policy := configure(t, db)
	adm := admit(t, db, ScopeTask, testTask, testAtt, cand, base)
	cmdHash := commandHash(policy.Policy.Checks[0].Command)
	valid := Manifest{
		AdmissionID: adm.ID, Scope: ScopeTask, RunID: testRun, TaskID: testTask, AttemptID: testAtt,
		CandidateRef: "refs/vibe/checkpoints/run-1/x/candidate", CandidateCommit: cand, BaselineCommit: base,
		CriteriaVersion: criteria.Criteria.Version, CriteriaHash: criteria.Hash,
		PolicyVersion: policy.Policy.Version, PolicyHash: policy.Hash,
		RuntimeIdentity: "fake/v1", DependencyIdentity: "deps/v1", ProtectedTestsHash: adm.ProtectedTestsHash,
		Results: []CheckResult{{ID: "trusted", CommandHash: cmdHash, Passed: true}}, Status: StatusPassed,
	}
	cases := []struct {
		name string
		edit func(*Manifest)
	}{
		{"no admission", func(m *Manifest) { m.AdmissionID = "" }},
		{"runtime mismatch", func(m *Manifest) { m.RuntimeIdentity = "other" }},
		{"wrong command hash", func(m *Manifest) { m.Results[0].CommandHash = "x" }},
		{"unknown check", func(m *Manifest) { m.Results = append(m.Results, CheckResult{ID: "ghost", Passed: true}) }},
		{"duplicate check", func(m *Manifest) { m.Results = append(m.Results, m.Results[0]) }},
		{"red as passed", func(m *Manifest) { m.Results[0].ExitCode = 1 }},
		{"missing mandatory result", func(m *Manifest) { m.Results = nil }},
	}
	for _, tc := range cases {
		m := valid
		m.Results = append([]CheckResult(nil), valid.Results...)
		tc.edit(&m)
		if _, err := SaveManifest(ctx, db, m); err == nil {
			t.Fatalf("%s: forged manifest accepted", tc.name)
		}
	}
	saved, err := SaveManifest(ctx, db, valid)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LoadManifest(ctx, db, saved.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := PolicyByVersion(ctx, db, testRun, policy.Policy.Version); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveManifest(ctx, db, valid); err == nil {
		t.Fatal("a consumed admission must not publish a second manifest")
	}
	m, err := ManifestForAttempt(ctx, db, testRun, testAtt)
	if err != nil || m.ManifestHash != saved.ManifestHash {
		t.Fatalf("load: %+v %v", m, err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE verification_manifests SET manifest_json=replace(manifest_json, '"status":"passed"', '"status":"failed"')`); err != nil {
		t.Fatal(err)
	}
	if _, err := ManifestForAttempt(ctx, db, testRun, testAtt); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("tampered evidence: %v", err)
	}
}

func TestHardenedClassificationAndLegacyCompatibility(t *testing.T) {
	ctx := context.Background()
	db, ws := fixture(t)
	base, cand := strings.Repeat("a", 40), strings.Repeat("b", 40)
	seedCandidate(t, db, ws, "intent-1", base, cand)
	if _, err := db.ExecContext(ctx, `UPDATE runs SET hardened=1 WHERE id=?`, testRun); err == nil {
		t.Fatal("hardening must be immutable")
	}
	if err := db.CreateHardenedRun(ctx, db, "run-h", "running", "h2", "p2.md"); err != nil {
		t.Fatal(err)
	}
	if check, err := CheckTaskApproval(ctx, db, testTask, testAtt); err != nil || check.Enforced {
		t.Fatalf("legacy run without policy must stay legacy: %+v %v", check, err)
	}
	// A legacy run that already has a policy keeps enforcement (no authority loss).
	criteria, policy := configure(t, db)
	if _, err := CheckTaskApproval(ctx, db, testTask, testAtt); !errors.Is(err, ErrNoManifest) {
		t.Fatalf("policy-bound legacy run must fail closed: %v", err)
	}
	// Hardened run without policy fails closed.
	_ = policy
	if err := db.CreatePlanVersion(ctx, db, "pv-h", "run-h", 1, contracts.Plan{SchemaVersion: contracts.SchemaVersion, Requirements: []contracts.Requirement{{ID: "FR-1", Text: "t", AcceptanceCriteria: "a"}}, Tasks: []contracts.PlanTask{{ID: "th", Title: "h", DependsOn: []string{}, RequirementIDs: []string{"FR-1"}, AcceptanceCriteria: []string{"a"}, ExpectedFiles: []string{"app.txt"}}}, Risks: []string{}, OpenQuestions: []string{}}); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateTasks(ctx, db, "run-h", "pv-h", "verifying", []contracts.PlanTask{{ID: "th", Title: "h", DependsOn: []string{}, RequirementIDs: []string{"FR-1"}, AcceptanceCriteria: []string{"a"}, ExpectedFiles: []string{"app.txt"}}}); err != nil {
		t.Fatal(err)
	}
	if err := db.CreateAttempt(ctx, db, storage.Attempt{ID: "att-h", RunID: "run-h", TaskID: "th", N: 1, Status: "succeeded"}); err != nil {
		t.Fatal(err)
	}
	if _, err := CheckTaskApproval(ctx, db, "th", "att-h"); !errors.Is(err, ErrNoPolicy) {
		t.Fatalf("hardened run without policy: %v", err)
	}
	_ = criteria
}

func TestApprovalFullApplicabilityAndSupersession(t *testing.T) {
	db, ws := fixture(t)
	ctx := context.Background()
	base, cand := strings.Repeat("a", 40), strings.Repeat("b", 40)
	seedCandidate(t, db, ws, "intent-1", base, cand)
	criteria, policy := configure(t, db)
	adm := admit(t, db, ScopeTask, testTask, testAtt, cand, base)
	manifestFor(t, db, adm, criteria, policy, true)
	check, err := CheckTaskApproval(ctx, db, testTask, testAtt)
	if err != nil || !check.Enforced {
		t.Fatalf("approval: %+v %v", check, err)
	}
	// A changed runtime without a new policy is refused at admission: owner
	// values are bound to the policy, not supplied by the caller.
	if _, err := AdmitVerification(ctx, db, AdmitRequest{RunID: testRun, Scope: ScopeTask, TaskID: testTask, AttemptID: testAtt, CandidateCommit: cand, BaselineCommit: base, RuntimeIdentity: "fake/v2", DependencyIdentity: "deps/v1", ProtectedTestsHash: HashBytes([]byte("protected"))}); !errors.Is(err, ErrNotApplicable) {
		t.Fatalf("identity change must not be admitted: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO execution_domain_incidents(key, code, status, revision, created_at, updated_at) VALUES('dom','x','open',1,'2026-12-01T00:00:00Z','2026-12-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := CheckTaskApproval(ctx, db, testTask, testAtt); !errors.Is(err, ErrQuarantined) {
		t.Fatalf("quarantine must win: %v", err)
	}
}

func TestRunCompletionRequiresFreshRunScopeManifest(t *testing.T) {
	db, ws := fixture(t)
	ctx := context.Background()
	base, cand := strings.Repeat("a", 40), strings.Repeat("b", 40)
	seedCandidate(t, db, ws, "intent-1", base, cand)
	criteria, policy := configure(t, db)
	if _, err := db.ExecContext(ctx, `UPDATE tasks SET status='approved' WHERE id=?`, testTask); err != nil {
		t.Fatal(err)
	}
	taskAdm := admit(t, db, ScopeTask, testTask, testAtt, cand, base)
	manifestFor(t, db, taskAdm, criteria, policy, true)
	runAdm := admit(t, db, ScopeRun, "", "", cand, base)
	manifestFor(t, db, runAdm, criteria, policy, true)
	if err := CheckRunCompletion(ctx, db, testRun); err != nil {
		t.Fatalf("completion: %v", err)
	}
	// A task approval newer than the run-scope manifest requires fresh evidence.
	if _, err := db.ExecContext(ctx, `UPDATE tasks SET updated_at='2999-01-01T00:00:00Z' WHERE id=?`, testTask); err != nil {
		t.Fatal(err)
	}
	if err := CheckRunCompletion(ctx, db, testRun); !errors.Is(err, ErrStale) {
		t.Fatalf("stale run-scope evidence: %v", err)
	}
	// A different integrated candidate invalidates the run-scope manifest.
	if _, err := db.ExecContext(ctx, `UPDATE tasks SET updated_at='2000-01-01T00:00:00Z' WHERE id=?`, testTask); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE execution_results SET candidate_commit=? WHERE intent_id='intent-1'`, strings.Repeat("d", 40)); err != nil {
		t.Fatal(err)
	}
	if err := CheckRunCompletion(ctx, db, testRun); !errors.Is(err, ErrNotApplicable) {
		t.Fatalf("candidate change: %v", err)
	}
}

func TestSummaryLevelsAndWaivers(t *testing.T) {
	db, ws := fixture(t)
	ctx := context.Background()
	base, cand := strings.Repeat("a", 40), strings.Repeat("b", 40)
	seedCandidate(t, db, ws, "intent-1", base, cand)
	criteria, policy := configure(t, db)
	adm := admit(t, db, ScopeTask, testTask, testAtt, cand, base)
	manifestFor(t, db, adm, criteria, policy, true)
	sum, err := SummaryForRun(ctx, db, testRun)
	if err != nil || !sum.Available || !sum.Applicable || sum.ApplicabilityLevel != "full" || sum.Historical {
		t.Fatalf("summary: %+v %v", sum, err)
	}
	if len(sum.Fulfilled) != 1 || sum.Fulfilled[0] != "C1" {
		t.Fatalf("fulfilled: %+v", sum)
	}
	if err := RecordWaiver(ctx, db, testRun, "C1", "owner accepts"); err != nil {
		t.Fatal(err)
	}
	sum, err = SummaryForRun(ctx, db, testRun)
	if err != nil || len(sum.Waived) != 1 || len(sum.Fulfilled) != 1 {
		t.Fatalf("waiver must not change fulfillment: %+v %v", sum, err)
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM verification_admissions`); err != nil {
		t.Fatal(err)
	}
	sum, err = SummaryForRun(ctx, db, testRun)
	if err != nil || sum.ApplicabilityLevel != "partial" || sum.Applicable || !sum.Historical {
		t.Fatalf("partial/historical: %+v %v", sum, err)
	}
}

func TestAuthorityRuntimeRejectsStaleGeneration(t *testing.T) {
	dir := t.TempDir()
	journal := filepath.Join(dir, "state.db")
	if err := os.WriteFile(journal, []byte("j"), 0o600); err != nil {
		t.Fatal(err)
	}
	store := runtimeauthority.NewStore(filepath.Join(dir, "authority.json"))
	cont := filepath.Join(dir, "continuity.json")
	if err := os.WriteFile(cont, []byte(`{"version":1,"domains":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	store.ContinuityPath = cont
	rec, token, err := store.Create(runtimeauthority.CreateRequest{DomainRoot: dir, Journal: journal, VMName: "vm", MachineID: "m", InstanceID: "i"})
	if err != nil {
		t.Fatal(err)
	}
	guest := runtimeauthority.Guest{DomainRoot: dir, Journal: journal, VMName: "vm", MachineID: "m", InstanceID: "i", Epoch: rec.Epoch, Token: token}
	rt, err := NewAuthorityRuntime(store, guest, FakeRuntime{Name: "fake-runtime/v1"})
	if err != nil {
		t.Fatal(err)
	}
	if rt.Identity() != "fake-runtime/v1" {
		t.Fatalf("identity: %q", rt.Identity())
	}
	if _, err := rt.Run(context.Background(), RuntimeRequest{}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.RequestFence(rec.Epoch, "test"); err != nil {
		t.Fatal(err)
	}
	if _, err := rt.Run(context.Background(), RuntimeRequest{}); err == nil {
		t.Fatal("stale guest generation must be rejected")
	}
}
