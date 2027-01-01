package discovery_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/discovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

type journal struct {
	rows, history []recovery.Intent
	effects       map[string][]discovery.Effect
	results       map[string]discovery.Result
}

func (j *journal) Pending(context.Context) ([]recovery.Intent, error) { return j.rows, nil }
func (j *journal) History(context.Context) ([]recovery.Intent, error) {
	if j.history == nil {
		return j.rows, nil
	}
	return j.history, nil
}
func (j *journal) Effects(_ context.Context, id string) ([]discovery.Effect, error) {
	return j.effects[id], nil
}
func (j *journal) Result(_ context.Context, id string) (discovery.Result, bool, error) {
	r, ok := j.results[id]
	return r, ok, nil
}
func (j *journal) ObserveEffect(_ context.Context, id, kind, resource, identity string) error {
	for n, e := range j.effects[id] {
		if e.Kind == kind && e.Resource == resource && e.State == "expected" {
			e.State = "observed"
			e.Identity = identity
			j.effects[id][n] = e
			return nil
		}
	}
	return errors.New("effect expectation missing")
}

type observer struct {
	parent        string
	effects       []podmanruntime.RetainedEffect
	err           error
	workspacePath func(string) (string, error)
}

func (o *observer) WorkspacePath(p string) (string, error) {
	if o.workspacePath != nil {
		return o.workspacePath(p)
	}
	return p, nil
}

func (o *observer) StagePath(id string) string {
	h := sha256.Sum256([]byte(id))
	return filepath.Join(o.parent, hex.EncodeToString(h[:]))
}
func (o *observer) ObserveRetained(context.Context, recovery.Intent) ([]podmanruntime.RetainedEffect, error) {
	return o.effects, o.err
}
func (o *observer) ObserveRetainedAll(context.Context, []recovery.Intent) ([]podmanruntime.RetainedEffect, error) {
	return o.effects, o.err
}
func mkdir(t *testing.T, p string) {
	t.Helper()
	if err := os.Mkdir(p, 0700); err != nil {
		t.Fatal(err)
	}
}
func write(t *testing.T, p, s string) {
	t.Helper()
	if err := os.WriteFile(p, []byte(s), 0600); err != nil {
		t.Fatal(err)
	}
}
func git(t *testing.T, p string, args ...string) string {
	t.Helper()
	b, e := exec.Command("git", append([]string{"-C", p}, args...)...).CombinedOutput()
	if e != nil {
		t.Fatalf("git: %v %s", e, b)
	}
	return strings.TrimSpace(string(b))
}
func TestDiscovery(t *testing.T) {
	ctx := context.Background()
	root, e := filepath.EvalSymlinks(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	src, stage, records := filepath.Join(root, "src"), filepath.Join(root, "stage"), filepath.Join(root, "records")
	for _, p := range []string{src, stage, records} {
		mkdir(t, p)
	}
	git(t, src, "init", "-q")
	git(t, src, "config", "user.name", "Fixture")
	git(t, src, "config", "user.email", "fixture@example.invalid")
	write(t, filepath.Join(src, "app"), "base")
	git(t, src, "add", "app")
	git(t, src, "commit", "-qm", "base")
	lease, e := workspace.Acquire(src)
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		if e := lease.Release(); e != nil {
			t.Error(e)
		}
	})
	i := recovery.Intent{ID: "intent", RunID: "run", Workspace: src, Phase: "prepared", Revision: 1}
	j := &journal{rows: []recovery.Intent{i}}
	o := &observer{parent: stage}
	d, e := discovery.New(j, o, records)
	if e != nil {
		t.Fatal(e)
	}
	first, e := d.Discover(ctx, i)
	if e != nil || len(first.Roots) != 0 || len(first.Effects) != 64 {
		t.Fatalf("prepared: %+v %v", first, e)
	}
	cp, e := workspace.CreateCheckpoint(ctx, lease, i.RunID, i.ID, git(t, src, "rev-parse", "HEAD"))
	if e != nil {
		t.Fatal(e)
	}
	i.Phase = "authorized"
	i.Revision = 3
	i.CheckpointRef = cp.Ref
	i.CheckpointCommit = cp.Commit
	j.rows[0] = i
	j.effects = map[string][]discovery.Effect{i.ID: {
		{Kind: "checkpoint", Resource: cp.Ref, ExpectedIdentity: cp.Commit, State: "observed", Identity: cp.Commit},
	}}
	reject := func() {
		t.Helper()
		if _, e := d.Discover(ctx, i); e == nil {
			t.Fatal("accepted uncertain effects")
		}
	}
	reject()
	mkdir(t, o.StagePath(i.ID))
	write(t, filepath.Join(o.StagePath(i.ID), "app"), "changed")
	o.effects = []podmanruntime.RetainedEffect{{IntentID: i.ID, ID: strings.Repeat("a", 64), Status: "exited", Stage: o.StagePath(i.ID)}}
	reject()
	j.effects[i.ID] = append(j.effects[i.ID],
		discovery.Effect{Kind: "staging", Resource: o.StagePath(i.ID), ExpectedIdentity: i.CheckpointCommit, State: "observed", Identity: i.CheckpointCommit},
		discovery.Effect{Kind: "container", Resource: "vibe-" + filepath.Base(o.StagePath(i.ID)), ExpectedIdentity: "image", State: "expected"})
	got, e := d.Discover(ctx, i)
	if e != nil || len(got.Roots) != 1 || got.Roots[0] != o.StagePath(i.ID) {
		t.Fatalf("authorized: %+v %v", got, e)
	}
	if j.effects[i.ID][2].State != "observed" || j.effects[i.ID][2].Identity != strings.Repeat("a", 64) {
		t.Fatal("container created before receipt was not durably attached")
	}
	outputRoot := filepath.Join(stage, ".outputs")
	mkdir(t, outputRoot)
	outputPath := filepath.Join(outputRoot, filepath.Base(o.StagePath(i.ID))+".jsonl")
	write(t, outputPath, "captured output\n")
	reject()
	h := sha256.Sum256([]byte("captured output\n"))
	outputHash := hex.EncodeToString(h[:])
	j.effects[i.ID] = append(j.effects[i.ID], discovery.Effect{Kind: "output", Resource: outputPath, ExpectedIdentity: outputHash, State: "expected"})
	got, e = d.Discover(ctx, i)
	if e != nil || j.effects[i.ID][3].State != "observed" || j.effects[i.ID][3].Identity != outputHash {
		t.Fatalf("output created before journal observation not attached: %+v %v", got, e)
	}
	write(t, outputPath, "tampered output\n")
	reject()
	write(t, outputPath, "captured output\n")
	agent, err := workspace.Acquire(o.StagePath(i.ID))
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := workspace.ImportCandidate(ctx, lease, agent, i.RunID, "candidate-intent", i.CheckpointCommit, []workspace.CandidateChange{{Path: "app"}}, workspace.CandidateLimits{MaxChanges: 1, MaxFileBytes: 1024, MaxTotalBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	if err := agent.Release(); err != nil {
		t.Fatal(err)
	}
	j.effects[i.ID] = append(j.effects[i.ID], discovery.Effect{Kind: "candidate", Resource: candidate.Ref, ExpectedIdentity: i.CheckpointCommit, State: "observed", Identity: candidate.Commit})
	got, e = d.Discover(ctx, i)
	if e != nil || len(got.Roots) != 1 {
		t.Fatalf("current candidate blocked before result binding: %+v %v", got, e)
	}
	again, e := d.Discover(ctx, i)
	if e != nil || again.Effects != got.Effects {
		t.Fatalf("retry: %+v %v", again, e)
	}
	j.rows = append(j.rows, i)
	reject()
	j.rows = j.rows[:1]
	o.err = errors.New("runtime unavailable")
	reject()
	o.err = nil
	o.effects[0].Stage = stage
	reject()
	o.effects[0].Stage = o.StagePath(i.ID)
	mkdir(t, filepath.Join(stage, "unknown"))
	reject()
	if e := os.Remove(filepath.Join(stage, "unknown")); e != nil {
		t.Fatal(e)
	}
	write(t, filepath.Join(records, got.Effects+".json"), "tampered")
	reject()
}

func TestDiscoverySequentialHistory(t *testing.T) {
	ctx := context.Background()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	src, stage, records := filepath.Join(root, "src"), filepath.Join(root, "stage"), filepath.Join(root, "records")
	for _, p := range []string{src, stage, records} {
		mkdir(t, p)
	}
	git(t, src, "init", "-q")
	git(t, src, "config", "user.name", "Fixture")
	git(t, src, "config", "user.email", "fixture@example.invalid")
	write(t, filepath.Join(src, "app"), "base")
	git(t, src, "add", "app")
	git(t, src, "commit", "-qm", "base")
	base := git(t, src, "rev-parse", "HEAD")
	lease, err := workspace.Acquire(src)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lease.Release() })
	firstCP, err := workspace.CreateCheckpoint(ctx, lease, "run1", "first", base)
	if err != nil {
		t.Fatal(err)
	}
	secondCP, err := workspace.CreateCheckpoint(ctx, lease, "run2", "second", base)
	if err != nil {
		t.Fatal(err)
	}
	first := recovery.Intent{ID: "first", RunID: "run1", Workspace: src, Phase: "settled", Revision: 4, CheckpointRef: firstCP.Ref, CheckpointCommit: base}
	second := recovery.Intent{ID: "second", RunID: "run2", Workspace: src, Phase: "authorized", Revision: 3, CheckpointRef: secondCP.Ref, CheckpointCommit: base}
	j := &journal{rows: []recovery.Intent{second}, history: []recovery.Intent{first, second}}
	o := &observer{parent: stage}
	for _, id := range []string{first.ID, second.ID} {
		mkdir(t, o.StagePath(id))
		write(t, filepath.Join(o.StagePath(id), "app"), "changed")
	}
	agent, err := workspace.Acquire(o.StagePath(first.ID))
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := workspace.ImportCandidate(ctx, lease, agent, first.RunID, "candidate-first", base, []workspace.CandidateChange{{Path: "app"}}, workspace.CandidateLimits{MaxChanges: 2, MaxFileBytes: 1024, MaxTotalBytes: 2048})
	if err != nil {
		t.Fatal(err)
	}
	if err := agent.Release(); err != nil {
		t.Fatal(err)
	}
	outputRoot := filepath.Join(stage, ".outputs")
	mkdir(t, outputRoot)
	outputPath := filepath.Join(outputRoot, filepath.Base(o.StagePath(first.ID))+".jsonl")
	write(t, outputPath, "historical stdout\n")
	outputDigest := sha256.Sum256([]byte("historical stdout\n"))
	outputHash := hex.EncodeToString(outputDigest[:])
	o.effects = []podmanruntime.RetainedEffect{
		{IntentID: first.ID, ID: strings.Repeat("a", 64), Status: "exited", Stage: o.StagePath(first.ID)},
		{IntentID: second.ID, ID: strings.Repeat("b", 64), Status: "exited", Stage: o.StagePath(second.ID)},
	}
	j.effects = map[string][]discovery.Effect{}
	for _, past := range []recovery.Intent{first, second} {
		j.effects[past.ID] = []discovery.Effect{
			{Kind: "checkpoint", Resource: past.CheckpointRef, ExpectedIdentity: base, State: "observed", Identity: base},
			{Kind: "staging", Resource: o.StagePath(past.ID), ExpectedIdentity: base, State: "observed", Identity: base},
			{Kind: "container", Resource: "vibe-" + filepath.Base(o.StagePath(past.ID)), ExpectedIdentity: "image", State: "observed", Identity: o.effects[0].ID},
		}
	}
	j.effects[second.ID][2].Identity = o.effects[1].ID
	j.effects[first.ID] = append(j.effects[first.ID],
		discovery.Effect{Kind: "candidate", Resource: candidate.Ref, ExpectedIdentity: base, State: "observed", Identity: candidate.Commit},
		discovery.Effect{Kind: "output", Resource: outputPath, ExpectedIdentity: outputHash, State: "observed", Identity: outputHash})
	j.results = map[string]discovery.Result{first.ID: {IntentID: first.ID, CandidateRef: candidate.Ref, CandidateCommit: candidate.Commit, OutputHash: outputHash, Evidence: "evidence"}}
	d, err := discovery.New(j, o, records)
	if err != nil {
		t.Fatal(err)
	}
	got, err := d.Discover(ctx, second)
	if err != nil || len(got.Roots) != 1 || got.Roots[0] != o.StagePath(second.ID) {
		t.Fatalf("sequential discovery: %+v %v", got, err)
	}
	retained := o.effects
	o.effects = o.effects[1:]
	if _, err := d.Discover(ctx, second); err == nil {
		t.Fatal("missing historical container accepted")
	}
	o.effects = retained
	if err := os.Rename(o.StagePath(first.ID), o.StagePath(first.ID)+"-hidden"); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Discover(ctx, second); err == nil {
		t.Fatal("missing historical stage accepted")
	}
	if err := os.Rename(o.StagePath(first.ID)+"-hidden", o.StagePath(first.ID)); err != nil {
		t.Fatal(err)
	}
	git(t, src, "update-ref", candidate.Ref, base)
	if _, err := d.Discover(ctx, second); err == nil {
		t.Fatal("altered historical candidate accepted")
	}
	git(t, src, "update-ref", candidate.Ref, candidate.Commit)
	// Evolving execution base: audit the settled history while HEAD is the
	// approved candidate, without conflating it with the historical checkpoint.
	git(t, src, "checkout", "--detach", candidate.Commit)
	rows, history, effects := j.rows, j.history, o.effects
	j.rows = nil
	j.history = []recovery.Intent{first}
	o.effects = effects[:1]
	hiddenSecond := filepath.Join(root, "hidden-second")
	if err := os.Rename(o.StagePath(second.ID), hiddenSecond); err != nil {
		t.Fatal(err)
	}
	git(t, src, "update-ref", "-d", secondCP.Ref)
	if err := d.AuditIdle(ctx, src); err != nil {
		t.Fatalf("audit with evolving head: %v", err)
	}
	other := filepath.Join(root, "new-source")
	mkdir(t, other)
	git(t, other, "init", "-q")
	git(t, other, "config", "user.name", "Fixture")
	git(t, other, "config", "user.email", "fixture@example.invalid")
	write(t, filepath.Join(other, "app"), "fresh")
	git(t, other, "add", "app")
	git(t, other, "commit", "-qm", "fresh")
	if err := d.AuditIdle(ctx, other); err != nil {
		t.Fatalf("audit separate clean source with settled historical execution workspace: %v", err)
	}
	fresh := recovery.Intent{ID: "fresh-intent", RunID: "fresh-run", Workspace: other, Phase: "prepared", Revision: 1}
	j.rows = []recovery.Intent{fresh}
	j.history = []recovery.Intent{first, fresh}
	if _, err := d.Discover(ctx, fresh); err != nil {
		t.Fatalf("discover intent on separate source with settled history: %v", err)
	}
	fresh.Phase = "settled"
	j.rows = nil
	j.history = []recovery.Intent{first, fresh}
	if err := d.AuditIdle(ctx, src); err != nil {
		t.Fatalf("audit return to historical workspace after separate source: %v", err)
	}
	if err := os.Rename(hiddenSecond, o.StagePath(second.ID)); err != nil {
		t.Fatal(err)
	}
	git(t, src, "update-ref", secondCP.Ref, base)
	j.rows, j.history, o.effects = rows, history, effects
	if _, err := d.Discover(ctx, second); err == nil {
		t.Fatal("current discover accepted HEAD different from its checkpoint")
	}
	git(t, src, "update-ref", candidate.Ref, base)
	j.history = []recovery.Intent{first}
	if err := d.AuditIdle(ctx, src); err == nil {
		t.Fatal("audit accepted an altered historical candidate")
	}
}

// R7: a grounded REWORK leaves the first task attempt settled and starts a
// second attempt. Both isolated reviewers bind results to the same task
// candidate ref and commit as the worker attempt, so discovery sees the same
// candidate checkpoint more than once. Admission before the second worker must
// still verify it once and preserve every effect/result binding.
// R7 fixture: a grounded REWORK leaves the first task attempt settled and
// both isolated reviewers bind results to the same task candidate ref and
// commit as the worker attempt, so discovery sees the same candidate
// checkpoint more than once.
func reworkDiscoveryFixture(t *testing.T) (context.Context, string, *journal, *observer, *discovery.Discovery) {
	ctx := context.Background()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	src, stage, records := filepath.Join(root, "src"), filepath.Join(root, "stage"), filepath.Join(root, "records")
	for _, p := range []string{src, stage, records, filepath.Join(stage, ".outputs")} {
		mkdir(t, p)
	}
	git(t, src, "init", "-q")
	git(t, src, "config", "user.name", "Fixture")
	git(t, src, "config", "user.email", "fixture@example.invalid")
	write(t, filepath.Join(src, "app"), "base")
	git(t, src, "add", "app")
	git(t, src, "commit", "-qm", "base")
	base := git(t, src, "rev-parse", "HEAD")
	lease, err := workspace.Acquire(src)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lease.Release() })

	workerID, reviewerID, supervisorID := "intent-worker", "intent-review", "intent-supervisor"
	checkpoints := map[string]workspace.Checkpoint{}
	for _, id := range []string{workerID, reviewerID, supervisorID} {
		cp, err := workspace.CreateCheckpoint(ctx, lease, "run", id, base)
		if err != nil {
			t.Fatal(err)
		}
		checkpoints[id] = cp
	}
	o := &observer{parent: stage}
	for _, id := range []string{workerID, reviewerID, supervisorID} {
		mkdir(t, o.StagePath(id))
	}
	write(t, filepath.Join(o.StagePath(workerID), "app"), "candidate")
	agent, err := workspace.Acquire(o.StagePath(workerID))
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := workspace.ImportCandidate(ctx, lease, agent, "run", "candidate-"+workerID, base,
		[]workspace.CandidateChange{{Path: "app"}}, workspace.CandidateLimits{MaxChanges: 1, MaxFileBytes: 1024, MaxTotalBytes: 1024})
	if err != nil {
		t.Fatal(err)
	}
	if err := agent.Release(); err != nil {
		t.Fatal(err)
	}

	j := &journal{
		effects: map[string][]discovery.Effect{},
		results: map[string]discovery.Result{},
	}
	for _, id := range []string{workerID, reviewerID, supervisorID} {
		cp := checkpoints[id]
		outputPath := filepath.Join(stage, ".outputs", filepath.Base(o.StagePath(id))+".jsonl")
		write(t, outputPath, "captured "+id+"\n")
		digest := sha256.Sum256([]byte("captured " + id + "\n"))
		outputHash := hex.EncodeToString(digest[:])
		containerID := sha256hex("container-" + id)
		o.effects = append(o.effects, podmanruntime.RetainedEffect{
			IntentID: id, ID: containerID, Status: "exited", Stage: o.StagePath(id),
		})
		j.effects[id] = []discovery.Effect{
			{Kind: "checkpoint", Resource: cp.Ref, ExpectedIdentity: base, State: "observed", Identity: base},
			{Kind: "staging", Resource: o.StagePath(id), ExpectedIdentity: base, State: "observed", Identity: base},
			{Kind: "container", Resource: "vibe-" + filepath.Base(o.StagePath(id)), ExpectedIdentity: "image", State: "observed", Identity: containerID},
			{Kind: "output", Resource: outputPath, ExpectedIdentity: outputHash, State: "observed", Identity: outputHash},
			{Kind: "candidate", Resource: candidate.Ref, ExpectedIdentity: base, State: "observed", Identity: candidate.Commit},
		}
		j.results[id] = discovery.Result{
			IntentID: id, CandidateRef: candidate.Ref, CandidateCommit: candidate.Commit,
			OutputHash: outputHash, Evidence: outputHash,
		}
		j.history = append(j.history, recovery.Intent{
			ID: id, RunID: "run", Workspace: src, Phase: "settled", Revision: 4,
			CheckpointRef: cp.Ref, CheckpointCommit: base,
		})
	}
	d, err := discovery.New(j, o, records)
	if err != nil {
		t.Fatal(err)
	}
	return ctx, src, j, o, d
}
func TestDiscoveryDeduplicatesSharedCandidateCheckpointAfterRework(t *testing.T) {
	ctx, src, _, _, d := reworkDiscoveryFixture(t)
	if err := d.AuditIdle(ctx, src); err != nil {
		t.Fatalf("admission after rework rejected shared candidate checkpoint: %v", err)
	}
}

// R8: the guest sees the same execution workspace through two views: worker
// intents were prepared with /fence paths while host-side reviewer intents were
// journaled with the host fixture root. Discovery must localize historical
// workspaces before Git verification, or the second worker's recovery fails on
// the host path that does not exist inside the guest.
func TestDiscoveryLocalizesHistoricalWorkspaceForVerification(t *testing.T) {
	ctx, src, j, o, d := reworkDiscoveryFixture(t)
	const hostRoot = "/host/fixture"
	o.workspacePath = func(p string) (string, error) {
		if p == hostRoot {
			return src, nil
		}
		return p, nil
	}
	j.history[1].Workspace = hostRoot
	if err := d.AuditIdle(ctx, src); err != nil {
		t.Fatalf("historical workspace view was not localized: %v", err)
	}
}
