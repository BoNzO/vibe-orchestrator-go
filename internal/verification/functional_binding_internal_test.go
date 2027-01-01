package verification

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func bindingPolicy(base Policy, binding FunctionalBinding) Policy {
	base.FunctionalBindingVersion = FunctionalBindingVersion
	base.FunctionalBindings = []FunctionalBinding{binding}
	return base
}

func TestValidatePolicyRejectsIncompleteFunctionalBindings(t *testing.T) {
	criteria := &Criteria{Requirements: []Criterion{{ID: "C1", Text: "criterion", Mandatory: true}}}
	check := Check{ID: "functional", Command: []string{"go", "test", "-v", "-count=1", "-run", "^TestBound$", "./internal/x"}, Mandatory: true, Covers: []string{"C1"}, Scope: ScopeTask}
	valid := Policy{
		Version: 2, CriteriaVersion: 1, Checks: []Check{check},
		ProtectedPaths:     []string{"internal/x/bound_test.go"},
		ProtectedTestsHash: HashBytes([]byte("p")), RuntimeIdentity: "runtime", DependencyIdentity: "deps",
		FunctionalBindingVersion: FunctionalBindingVersion,
		FunctionalBindings:       []FunctionalBinding{{RequirementID: "FR-01", CheckID: "functional", TestFile: "internal/x/bound_test.go", TestName: "TestBound"}},
	}
	if err := ValidatePolicy(valid, criteria); err != nil {
		t.Fatalf("valid binding policy rejected: %v", err)
	}
	runScoped := valid
	runScoped.Checks = append([]Check(nil), valid.Checks...)
	runScoped.Checks[0].Scope = ScopeRun
	if err := ValidatePolicy(runScoped, criteria); err != nil {
		t.Fatalf("valid run-scope requirement binding rejected: %v", err)
	}
	cases := map[string]func(*Policy){
		"missing version":          func(p *Policy) { p.FunctionalBindingVersion = 0 },
		"unsupported version":      func(p *Policy) { p.FunctionalBindingVersion = 2 },
		"no bindings with version": func(p *Policy) { p.FunctionalBindings = nil },
		"duplicate requirement": func(p *Policy) {
			p.FunctionalBindings = append(p.FunctionalBindings, p.FunctionalBindings[0])
		},
		"unknown check":     func(p *Policy) { p.FunctionalBindings[0].CheckID = "absent" },
		"empty scope check": func(p *Policy) { p.Checks[0].Scope = "" },
		"unprotected test":  func(p *Policy) { p.ProtectedPaths = []string{"other_test.go"} },
		"run-only test": func(p *Policy) {
			p.RunOnlyProtectedPaths = []string{"internal/x/bound_test.go"}
		},
		"invalid test name": func(p *Policy) { p.FunctionalBindings[0].TestName = "testBound" },
		"non test file": func(p *Policy) {
			p.FunctionalBindings[0].TestFile = "internal/x/bound.go"
			p.ProtectedPaths = []string{"internal/x/bound.go"}
		},
		"empty requirement": func(p *Policy) { p.FunctionalBindings[0].RequirementID = " " },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			p := valid
			p.Checks = append([]Check(nil), valid.Checks...)
			p.ProtectedPaths = append([]string(nil), valid.ProtectedPaths...)
			p.RunOnlyProtectedPaths = append([]string(nil), valid.RunOnlyProtectedPaths...)
			p.FunctionalBindings = append([]FunctionalBinding(nil), valid.FunctionalBindings...)
			mutate(&p)
			if err := ValidatePolicy(p, criteria); err == nil {
				t.Fatalf("incomplete binding policy accepted: %+v", p.FunctionalBindings)
			}
		})
	}
}

func TestLegacyPolicyHasNoFunctionalBindingAndHashStaysStable(t *testing.T) {
	p := Policy{
		Version: 1, CriteriaVersion: 1,
		Checks:             []Check{{ID: "trusted", Command: []string{"trusted"}, Mandatory: true, Covers: []string{"C1"}}},
		ProtectedTestsHash: HashBytes([]byte("p")), RuntimeIdentity: "r", DependencyIdentity: "d",
	}
	if _, ok := FunctionalBindingFor(p, "FR-01"); ok {
		t.Fatal("legacy policy invented a requirement binding")
	}
	if len(FunctionalBindingsForCheck(p, "trusted")) != 0 {
		t.Fatal("legacy policy invented check bindings")
	}
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "functional_binding") {
		t.Fatalf("legacy policy serialization changed: %s", raw)
	}
	// The legacy hash must remain the hash of the serialized legacy policy.
	if got, want := PolicyHash(p), PolicyHash(normalizePolicy(p)); got != want {
		t.Fatalf("legacy policy hash unstable: %s != %s", got, want)
	}
}

func TestValidateResultsRequiresExplicitObservedEvidence(t *testing.T) {
	p := Policy{
		CriteriaVersion:          1,
		Checks:                   []Check{{ID: "functional", Command: []string{"go", "test", "-v"}, Mandatory: true, Scope: ScopeTask}},
		ProtectedPaths:           []string{"internal/x/bound_test.go"},
		FunctionalBindingVersion: FunctionalBindingVersion,
		FunctionalBindings:       []FunctionalBinding{{RequirementID: "FR-01", CheckID: "functional", TestFile: "internal/x/bound_test.go", TestName: "TestBound"}},
	}
	commandHash := CommandHash(p.Checks[0].Command)
	result := func(evidence ...FunctionalEvidence) []CheckResult {
		return []CheckResult{{ID: "functional", CommandHash: commandHash, ExitCode: 0, Passed: true, FunctionalEvidence: evidence}}
	}
	good := FunctionalEvidence{RequirementID: "FR-01", TestFile: "internal/x/bound_test.go", TestName: "TestBound", Observed: true, Passed: true}
	if status, err := validateResults(p, result(good), ScopeTask); err != nil || status != StatusPassed {
		t.Fatalf("valid observed evidence rejected: %s %v", status, err)
	}
	if _, err := validateResults(p, result(), ScopeTask); err == nil || !strings.Contains(err.Error(), "missing functional evidence") {
		t.Fatalf("missing functional evidence accepted: %v", err)
	}
	if _, err := validateResults(p, result(FunctionalEvidence{RequirementID: "FR-01", TestFile: "internal/x/bound_test.go", TestName: "Other", Observed: true, Passed: true}), ScopeTask); err == nil {
		t.Fatal("unbound test evidence accepted")
	}
	unobserved := good
	unobserved.Observed = false
	unobserved.Passed = false
	if status, err := validateResults(p, result(unobserved), ScopeTask); err != nil || status != StatusPassed {
		t.Fatalf("manifest structural validation changed: %s %v", status, err)
	}
	forged := good
	forged.Passed = true
	failed := result(forged)
	failed[0].ExitCode = 1
	failed[0].Passed = false
	if _, err := validateResults(p, failed, ScopeTask); err == nil {
		t.Fatal("failed result carried passed functional evidence")
	}
}

func TestObserveGoTestOutputRequiresNamedTest(t *testing.T) {
	output := "=== RUN   TestBound\n--- PASS: TestBound (0.01s)\nPASS\n"
	if observed, pass, fail := observeGoTestOutput(output, "TestBound"); !observed || !pass || fail {
		t.Fatalf("named test not observed: %v %v %v", observed, pass, fail)
	}
	generic := "ok  \tgithub.com/example/x\t0.01s\n"
	if observed, _, _ := observeGoTestOutput(generic, "TestBound"); observed {
		t.Fatal("generic green go test certified a named behavioral test")
	}
	sub := "=== RUN   TestBound/child\n--- PASS: TestBound/child (0.00s)\n"
	if observed, _, _ := observeGoTestOutput(sub, "TestBound"); observed {
		t.Fatal("subtest marker certified the root test")
	}
	failing := "=== RUN   TestBound\n--- FAIL: TestBound (0.01s)\n"
	if observed, pass, fail := observeGoTestOutput(failing, "TestBound"); !observed || pass || !fail {
		t.Fatalf("failing named test misclassified: %v %v %v", observed, pass, fail)
	}
}

func TestRunnerRecordsFunctionalEvidenceFromActualOutput(t *testing.T) {
	ws, base, cand := candidateRepo(t)
	prot := protectedRoot(t)
	if err := os.MkdirAll(filepath.Join(prot, "internal", "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(prot, "internal", "x", "bound_test.go"), []byte("package x\nfunc TestBound(t *testing.T){}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	criteria := CriteriaVersion{Criteria: Criteria{Version: 1, Requirements: []Criterion{{ID: "C1", Text: "trusted", Mandatory: true}}}}
	criteria.Hash = CriteriaHash(criteria.Criteria)
	policy := runnerPolicy(t, criteria, true)
	policy.Policy.Checks = []Check{{ID: "functional", Command: []string{"go", "test", "-v", "-count=1", "-run", "^TestBound$", "./internal/x"}, Mandatory: true, Covers: []string{"C1"}, Scope: ScopeTask}}
	policy.Policy.ProtectedPaths = []string{"internal/x/bound_test.go"}
	policy.Policy = bindingPolicy(policy.Policy, FunctionalBinding{RequirementID: "FR-01", CheckID: "functional", TestFile: "internal/x/bound_test.go", TestName: "TestBound"})
	policy.Hash = PolicyHash(policy.Policy)
	if err := ValidatePolicy(policy.Policy, &criteria.Criteria); err != nil {
		t.Fatal(err)
	}
	db, _ := fixture(t)
	adm := runnerAdmission(t, db, prot, base, cand, policy)
	run := func(stdout string) Manifest {
		t.Helper()
		r := Runner{Admit: admitFor(db), Runtime: FakeRuntime{Handler: func(RuntimeRequest) (RuntimeOutcome, error) {
			return RuntimeOutcome{ExitCode: 0, Stdout: stdout}, nil
		}}}
		m, err := r.Run(context.Background(), runnerRequest(ws, prot, base, cand, criteria, policy, adm))
		if err != nil {
			t.Fatal(err)
		}
		if err := ValidateManifest(m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	// The admission is consumed only by SaveManifest, not Runner.Run, so the
	// same admission can be reused for this observation test.
	observed := run("=== RUN   TestBound\n--- PASS: TestBound (0.00s)\nPASS\n")
	if len(observed.Results) != 1 || len(observed.Results[0].FunctionalEvidence) != 1 {
		t.Fatalf("missing evidence: %+v", observed.Results)
	}
	ev := observed.Results[0].FunctionalEvidence[0]
	if !ev.Observed || !ev.Passed || ev.TestName != "TestBound" || ev.TestFile != "internal/x/bound_test.go" || ev.RequirementID != "FR-01" {
		t.Fatalf("wrong evidence: %+v", ev)
	}
	generic := run("ok  \tgithub.com/example/x\t0.01s\n")
	ev = generic.Results[0].FunctionalEvidence[0]
	if ev.Observed || ev.Passed {
		t.Fatalf("generic test run produced evidence: %+v", ev)
	}
}

func TestMandatoryCoverageCannotUseOptionalCheck(t *testing.T) {
	for _, mode := range []string{"criterion", ScopeRun, ScopeTask} {
		t.Run(mode, func(t *testing.T) {
			db, _ := fixture(t)
			criteria, saved := configure(t, db)
			p := saved.Policy
			p.Checks[0].Mandatory = false
			if mode != "criterion" {
				p.Checks[0].Scope = mode
				p.Checks = append(p.Checks, Check{ID: "other", Command: []string{"other"}, Mandatory: true, Covers: []string{"C1"}})
				p.ProtectedPaths = []string{"bound_test.go"}
				p = bindingPolicy(p, FunctionalBinding{RequirementID: "FR-01", CheckID: "trusted", TestFile: "bound_test.go", TestName: "TestBound"})
			}
			if ValidatePolicy(p, &criteria.Criteria) == nil {
				t.Error("optional check accepted by validator")
			}
			if _, err := SavePolicy(context.Background(), db, testRun, p); err == nil {
				t.Error("optional check persisted")
			}
		})
	}
}
