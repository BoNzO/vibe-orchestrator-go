package orchestrator

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/gates"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func TestNoSyntheticCandidateDigest(t *testing.T) {
	if _, ok := candidateFileDigest(t.TempDir(), "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "absent.go"); ok {
		t.Fatal("missing artifact produced digest")
	}
}
func TestStrictFunctionalClaim(t *testing.T) {
	const raw = `{"version":1,"interface":"One","implementation":"a.go","implementation_ref":"One","proof":"task-test","test_file":"a_test.go"}`
	if _, ok := parseFunctionalClaim(raw); !ok {
		t.Fatal("valid claim rejected")
	}
	for _, bad := range []string{raw + " {}", raw + " [", raw[:len(raw)-1] + `,"pr\u006fof":"other"}`, raw[:len(raw)-1] + `,"Proof":"other"}`} {
		if _, ok := parseFunctionalClaim(bad); ok {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestFunctionalGoMethodReferences(t *testing.T) {
	source := []byte(`package example
type T[P any] struct{}
type U[P, Q any] struct{}
func (*T[P]) Append() {}
func (U[P, Q]) Append() {}
// (*Other).Append
`)
	for symbol, want := range map[string]bool{
		"Append": true, "(*T).Append": true, "U.Append": true,
		"T.Append": false, "(*U).Append": false, "(*Other).Append": false,
		"(*T).Missing": false, "(*T[P]).Append": false,
	} {
		claim := functionalClaim{Implementation: "example.go", ImplementationRef: "ref:example.go#" + symbol}
		if got := validImplementationReference(claim, source); got != want {
			t.Errorf("%s: valid = %t, want %t", symbol, got, want)
		}
	}
}

// SeedLocalCheck runs the mandatory gate in an actual temporary repository.
func SeedLocalCheck(t *testing.T, db *storage.DB, run, task, attempt, id, file string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "scripts"), 0700); err != nil {
		t.Fatal(err)
	}
	testGitFiles(t, dir, map[string]string{file: "implementation\n", localCheck: "#!/bin/sh\n# vibe-covers FR-01 " + file + "\ntest -s " + file + " && echo passed\n"})
	if err := os.Chmod(filepath.Join(dir, localCheck), 0700); err != nil {
		t.Fatal(err)
	}
	chain := exec.Command("git", "-C", dir, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "-qam", "executable")
	if err := chain.Run(); err != nil {
		t.Fatal(err)
	}
	head := localHead(dir)
	ctx := context.Background()
	cmd := []string{"./scripts/check"}
	res, err := gates.RunGate(ctx, gates.GateRequest{WorkDir: dir, Command: cmd, Env: []string{"PATH=/usr/bin:/bin"}, Timeout: time.Minute})
	if err != nil || !res.Passed {
		t.Fatalf("gate: %v %+v", err, res)
	}
	snap, err := gates.SnapshotChanges(dir)
	if err != nil {
		t.Fatal(err)
	}
	proof := captureLocalProof(dir, head, contracts.PlanTask{ExpectedFiles: []string{file}, RequirementIDs: []string{"FR-01"}}, snap, gateResult{id: id, passed: true, hash: res.OutputHash})
	if proof == "" {
		t.Fatal("missing proof")
	}
	if err = db.CreateGateResult(ctx, db, storage.GateResult{ID: id, RunID: run, TaskID: task, AttemptID: attempt, CommandJSON: gates.CommandJSON(cmd), Passed: true, OutputHash: res.OutputHash}); err != nil {
		t.Fatal(err)
	}
	if err = db.AppendEvent(ctx, db, run, task, "gate.local_proof", ActorOrchestrator, proof, id); err != nil {
		t.Fatal(err)
	}
}

func TestLocalGateRequiresPinnedDeclaration(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "scripts"), 0700); err != nil {
		t.Fatal(err)
	}
	head := testGitFiles(t, dir, map[string]string{"app.txt": "real", localCheck: "#!/bin/sh\n# vibe-covers FR-01 app.txt\ntest -s app.txt\n"})
	task := contracts.PlanTask{ExpectedFiles: []string{"app.txt"}, RequirementIDs: []string{"FR-01"}}
	g := gateResult{id: "gate", hash: digestBytes([]byte("ok")), passed: true}
	if captureLocalProof(dir, head, task, gates.WorktreeSnapshot{}, g) == "" {
		t.Fatal("missing authorized check")
	}
	if captureLocalProof(dir, head, task, gates.WorktreeSnapshot{localCheck: "dirty"}, g) != "" {
		t.Fatal("uncommitted check authorized")
	}
	task.RequirementIDs = []string{"FR-02"}
	if captureLocalProof(dir, head, task, gates.WorktreeSnapshot{}, g) != "" {
		t.Fatal("unrelated requirement authorized")
	}
}
