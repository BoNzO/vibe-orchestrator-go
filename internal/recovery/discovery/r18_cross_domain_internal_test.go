package discovery

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

type r18RootJournal struct {
	rows    []recovery.Intent
	history []recovery.Intent
	effects map[string][]Effect
	results map[string]Result
	roots   map[string]string
}

func (j *r18RootJournal) Pending(context.Context) ([]recovery.Intent, error) { return j.rows, nil }
func (j *r18RootJournal) History(context.Context) ([]recovery.Intent, error) {
	return j.history, nil
}
func (j *r18RootJournal) Effects(_ context.Context, id string) ([]Effect, error) {
	return j.effects[id], nil
}
func (j *r18RootJournal) Result(_ context.Context, id string) (Result, bool, error) {
	r, ok := j.results[id]
	return r, ok, nil
}
func (j *r18RootJournal) ObserveEffect(_ context.Context, id, kind, resource, identity string) error {
	for n, e := range j.effects[id] {
		if e.Kind == kind && e.Resource == resource && e.State == "expected" {
			e.State, e.Identity = "observed", identity
			j.effects[id][n] = e
			return nil
		}
	}
	return os.ErrNotExist
}
func (j *r18RootJournal) AuthorizedRoot(_ context.Context, runID string) (string, error) {
	root, ok := j.roots[runID]
	if !ok {
		return "", os.ErrPermission
	}
	return root, nil
}

type r18Observer struct {
	parent  string
	effects []podmanruntime.RetainedEffect
}

func (o *r18Observer) StagePath(id string) string {
	return filepath.Join(o.parent, sha256hex(id))
}
func (o *r18Observer) ObserveRetainedAll(context.Context, []recovery.Intent) ([]podmanruntime.RetainedEffect, error) {
	return o.effects, nil
}
func (o *r18Observer) WorkspacePath(p string) (string, error) { return p, nil }

func r18ObserverFor(parent string) *r18Observer { return &r18Observer{parent: parent} }
func sha256hex(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func r18Run(t *testing.T, root string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=f", "GIT_AUTHOR_EMAIL=f@example.invalid", "GIT_COMMITTER_NAME=f", "GIT_COMMITTER_EMAIL=f@example.invalid")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %s: %v", args, out, err)
	}
	return strings.TrimSpace(string(out))
}

func r18Repo(t *testing.T, dir string) (string, *workspace.Lease) {
	t.Helper()
	for _, p := range []string{dir, filepath.Join(dir, "run", "execution-repo")} {
		if err := os.MkdirAll(p, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	repo := filepath.Join(dir, "run", "execution-repo")
	r18Run(t, repo, "init", "-q")
	if err := os.WriteFile(filepath.Join(repo, "app.txt"), []byte("base\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r18Run(t, repo, "add", "app.txt")
	r18Run(t, repo, "commit", "-qm", "base")
	base := r18Run(t, repo, "rev-parse", "HEAD")
	lease, err := workspace.Acquire(repo)
	if err != nil {
		t.Fatal(err)
	}
	return base, lease
}

func r18Candidate(t *testing.T, lease *workspace.Lease, stage, id, runID string, base string) (workspace.Checkpoint, string) {
	t.Helper()
	if err := os.MkdirAll(stage, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stage, "app.txt"), []byte("candidate "+id+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	agent, err := workspace.Acquire(stage)
	if err != nil {
		t.Fatal(err)
	}
	cand, err := workspace.ImportCandidate(context.Background(), lease, agent, runID, "candidate-"+id, base,
		[]workspace.CandidateChange{{Path: "app.txt"}}, workspace.CandidateLimits{MaxChanges: 1, MaxFileBytes: 1024, MaxTotalBytes: 1024})
	if err != nil {
		_ = agent.Release()
		t.Fatal(err)
	}
	if err := agent.Release(); err != nil {
		t.Fatal(err)
	}
	raw := []byte("output " + id + "\n")
	sum := sha256.Sum256(raw)
	outputHash := hex.EncodeToString(sum[:])
	outputPath := filepath.Join(filepath.Dir(stage), ".outputs", filepath.Base(stage)+".jsonl")
	if err := os.MkdirAll(filepath.Dir(outputPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(outputPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return cand, outputHash
}

// R18: a campaign journal shared across two fresh runtime domains contains a
// durable historical result from domain A whose host artifacts are absent in
// domain B. Domain B completes a worker and candidate and then settles. The
// historical result must be verified through the authorized root of its own
// run without requiring domain A's files in domain B, while result/candidate/
// output bindings remain mandatory and a real historical alteration is refused.
func TestR18CrossDomainHistoricalResultVerification(t *testing.T) {
	ctx := context.Background()
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(parent, 0o700); err != nil {
		t.Fatal(err)
	}
	rootA := filepath.Join(parent, "domain-a")
	rootB := filepath.Join(parent, "domain-b")
	for _, root := range []string{rootA, rootB} {
		for _, sub := range []string{"stages", filepath.Join("stages", ".outputs"), "records", "run"} {
			if err := os.MkdirAll(filepath.Join(root, sub), 0o700); err != nil {
				t.Fatal(err)
			}
		}
	}
	// Domain A: settled worker with a durable candidate, output and result.
	baseA, leaseA := r18Repo(t, rootA)
	t.Cleanup(func() { _ = leaseA.Release() })
	headA, err := workspace.CreateCheckpoint(ctx, leaseA, "run-a", "intent-a", baseA)
	if err != nil {
		t.Fatal(err)
	}
	stageA := filepath.Join(rootA, "stages", sha256hex("intent-a"))
	candA, outHashA := r18Candidate(t, leaseA, stageA, "intent-a", "run-a", headA.Commit)
	outputA := filepath.Join(rootA, "stages", ".outputs", filepath.Base(stageA)+".jsonl")
	containerA := strings.Repeat("a", 64)
	intentA := recovery.Intent{ID: "intent-a", RunID: "run-a", Workspace: "/fence/run/execution-repo", Phase: "settled", Revision: 5, CheckpointRef: headA.Ref, CheckpointCommit: headA.Commit}
	resultA := Result{IntentID: intentA.ID, CandidateRef: candA.Ref, CandidateCommit: candA.Commit, OutputHash: outHashA, Evidence: outHashA}
	// The first domain's VM/filesystem is disposed: its host root is gone.
	if err := os.RemoveAll(rootA); err != nil {
		t.Fatal(err)
	}

	// Domain B: fresh root, fresh source, worker candidate/output observed and
	// pending settlement in the same shared journal history.
	baseB, leaseB := r18Repo(t, rootB)
	t.Cleanup(func() { _ = leaseB.Release() })
	headB, err := workspace.CreateCheckpoint(ctx, leaseB, "run-b", "intent-b", baseB)
	if err != nil {
		t.Fatal(err)
	}
	stageB := filepath.Join(rootB, "stages", sha256hex("intent-b"))
	candB, outHashB := r18Candidate(t, leaseB, stageB, "intent-b", "run-b", headB.Commit)
	outputB := filepath.Join(rootB, "stages", ".outputs", filepath.Base(stageB)+".jsonl")
	containerB := strings.Repeat("b", 64)
	intentB := recovery.Intent{ID: "intent-b", RunID: "run-b", Workspace: filepath.Join(rootB, "run", "execution-repo"), Phase: "authorized", Revision: 3, CheckpointRef: headB.Ref, CheckpointCommit: headB.Commit}
	o := r18ObserverFor(filepath.Join(rootB, "stages"))
	o.effects = []podmanruntime.RetainedEffect{{IntentID: intentB.ID, ID: containerB, Status: "exited", Stage: stageB}}
	j := &r18RootJournal{
		rows:    []recovery.Intent{intentB},
		history: []recovery.Intent{intentA, intentB},
		roots:   map[string]string{"run-a": rootA, "run-b": rootB},
		effects: map[string][]Effect{
			intentA.ID: {
				{Kind: "checkpoint", Resource: headA.Ref, ExpectedIdentity: headA.Commit, State: "observed", Identity: headA.Commit},
				{Kind: "staging", Resource: stageA, ExpectedIdentity: headA.Commit, State: "observed", Identity: headA.Commit},
				{Kind: "output", Resource: outputA, ExpectedIdentity: outHashA, State: "observed", Identity: outHashA},
				{Kind: "candidate", Resource: candA.Ref, ExpectedIdentity: headA.Commit, State: "observed", Identity: candA.Commit},
				{Kind: "container", Resource: "vibe-" + filepath.Base(stageA), ExpectedIdentity: "image", State: "observed", Identity: containerA},
			},
			intentB.ID: {
				{Kind: "checkpoint", Resource: headB.Ref, ExpectedIdentity: headB.Commit, State: "observed", Identity: headB.Commit},
				{Kind: "staging", Resource: stageB, ExpectedIdentity: headB.Commit, State: "observed", Identity: headB.Commit},
				{Kind: "output", Resource: outputB, ExpectedIdentity: outHashB, State: "observed", Identity: outHashB},
				{Kind: "candidate", Resource: candB.Ref, ExpectedIdentity: headB.Commit, State: "observed", Identity: candB.Commit},
				{Kind: "container", Resource: "vibe-" + filepath.Base(stageB), ExpectedIdentity: "image", State: "observed", Identity: containerB},
			},
		},
		results: map[string]Result{intentA.ID: resultA},
	}
	d, err := New(j, o, filepath.Join(rootB, "records"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Discover(ctx, intentB); err != nil {
		t.Fatalf("R18 cross-domain settlement discovery failed: %v", err)
	}

	// A real historical alteration of the result binding must still fail.
	tampered := resultA
	tampered.OutputHash = strings.Repeat("0", 64)
	j.results[intentA.ID] = tampered
	if _, err := d.Discover(ctx, intentB); err == nil || !strings.Contains(err.Error(), "result not bound") {
		t.Fatalf("altered historical result accepted or wrong error: %v", err)
	}
	j.results[intentA.ID] = resultA
	for n, effect := range j.effects[intentA.ID] {
		if effect.Kind == "candidate" {
			changed := effect
			changed.Identity = strings.Repeat("1", 40)
			j.effects[intentA.ID][n] = changed
		}
	}
	if _, err := d.Discover(ctx, intentB); err == nil || !strings.Contains(err.Error(), "result not bound") {
		t.Fatalf("altered historical candidate accepted or wrong error: %v", err)
	}
	// outputFor errors are explicit, not collapsed into a generic binding error.
	for n, effect := range j.effects[intentA.ID] {
		if effect.Kind == "candidate" {
			j.effects[intentA.ID][n] = Effect{Kind: effect.Kind, Resource: effect.Resource, ExpectedIdentity: effect.ExpectedIdentity, State: effect.State, Identity: candA.Commit}
		}
	}
	for n, effect := range j.effects[intentA.ID] {
		if effect.Kind == "staging" {
			changed := effect
			changed.Resource = filepath.Join(filepath.Dir(filepath.Dir(effect.Resource)), "elsewhere", filepath.Base(effect.Resource))
			j.effects[intentA.ID][n] = changed
		}
	}
	if _, err := d.Discover(ctx, intentB); err == nil || !strings.Contains(err.Error(), "result output:") {
		t.Fatalf("explicit outputFor error not propagated: %v", err)
	}
}
