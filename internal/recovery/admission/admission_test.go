package admission_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/admission"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

var errFailure = errors.New("injected failure")

type journal struct {
	row                      recovery.Intent
	fail                     string
	pendingCalls, badPending int
	expected, observed       bool
}

type claimedJournal struct {
	*journal
	claimed string
}

func (j *claimedJournal) PrepareForAttempt(ctx context.Context, id, run, root, attempt string) (recovery.Intent, error) {
	j.claimed = attempt
	return j.Prepare(ctx, id, run, root)
}

func (*journal) AuditIdle(context.Context, string) error { return nil }

func (j *journal) Pending(context.Context) ([]recovery.Intent, error) {
	j.pendingCalls++
	if j.fail == "pending" {
		return nil, errFailure
	}
	if j.pendingCalls == j.badPending {
		return []recovery.Intent{{ID: "unexpected"}}, nil
	}
	if j.row.ID == "" || j.row.Phase == "settled" {
		return nil, nil
	}
	return []recovery.Intent{j.row}, nil
}
func (j *journal) Prepare(_ context.Context, id, run, root string) (recovery.Intent, error) {
	if j.fail == "prepare" {
		return recovery.Intent{}, errFailure
	}
	if j.row.ID == "" {
		j.row = recovery.Intent{ID: id, RunID: run, Workspace: root, Phase: "prepared", Revision: 1}
	}
	return j.row, nil
}
func (j *journal) RecordCheckpoint(_ context.Context, _ string, _ int64, ref, sha string) (recovery.Intent, error) {
	if !j.expected || !j.observed {
		return recovery.Intent{}, errors.New("checkpoint effect not journaled")
	}
	if j.fail == "record" {
		return recovery.Intent{}, errFailure
	}
	j.row.Phase = "checkpointed"
	j.row.Revision++
	j.row.CheckpointRef = ref
	j.row.CheckpointCommit = sha
	if j.fail == "bad record" {
		j.row.Revision++
	}
	return j.row, nil
}
func (j *journal) ExpectEffect(_ context.Context, id, kind, resource, expected string) error {
	if id != j.row.ID || kind != "checkpoint" || expected == "" || resource != "refs/vibe/checkpoints/"+j.row.RunID+"/"+id || gitRefExists(j.row.Workspace, resource) {
		return errors.New("checkpoint expectation not before effect")
	}
	j.expected = true
	return nil
}
func (j *journal) ObserveEffect(_ context.Context, id, kind, resource, identity string) error {
	if !j.expected || id != j.row.ID || kind != "checkpoint" || resource != "refs/vibe/checkpoints/"+j.row.RunID+"/"+id || identity == "" || !gitRefExists(j.row.Workspace, resource) {
		return errors.New("checkpoint observation mismatch")
	}
	j.observed = true
	return nil
}
func gitRefExists(root, ref string) bool {
	return exec.Command("git", "-C", root, "show-ref", "--verify", "--quiet", ref).Run() == nil
}
func (j *journal) Authorize(context.Context, string, int64) (recovery.Intent, error) {
	if j.fail == "authorize" {
		return recovery.Intent{}, errFailure
	}
	j.row.Phase = "authorized"
	j.row.Revision++
	if j.fail == "bad authorize" {
		j.row.Revision++
	}
	return j.row, nil
}

func (*journal) Settle(context.Context, recovery.Intent, string) error { return errFailure }

type resolver struct{}

func (resolver) Resolve(context.Context, recovery.Intent, *workspace.Lease) (string, error) {
	return "", errFailure
}

type runtime struct{ calls, busyAt, failAt int }

func (r *runtime) Inventory(context.Context) ([]recovery.Worker, error) {
	r.calls++
	if r.calls == r.failAt {
		return nil, errFailure
	}
	if r.calls == r.busyAt {
		return []recovery.Worker{{ID: "writer"}}, nil
	}
	return nil, nil
}
func (*runtime) Stop(context.Context, recovery.Worker) error { return errFailure }
func git(t *testing.T, root string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %s %v", args, out, err)
	}
	return strings.TrimSpace(string(out))
}
func fixture(t *testing.T) (string, admission.Request) {
	t.Helper()
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root, control := filepath.Join(parent, "repo"), filepath.Join(parent, "control")
	for _, p := range []string{root, control} {
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	git(t, root, "init", "-q")
	git(t, root, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false", "commit", "--allow-empty", "-m", "baseline")
	return control, admission.Request{IntentID: "intent-1", RunID: "run-1", Workspace: root, Baseline: git(t, root, "rev-parse", "HEAD")}
}
func TestExecute(t *testing.T) {
	control, req := fixture(t)
	j, r := &journal{}, &runtime{}
	ctx := context.Background()
	calls := 0
	launch := func(_ context.Context, i recovery.Intent, l *workspace.Lease) error {
		calls++
		if i.Phase != "authorized" || i.Revision != 3 || l.Root() != req.Workspace || i != j.row {
			t.Fatalf("invalid launch: %+v", i)
		}
		// A simultaneous controller and recovery cannot acquire the shared barrier.
		done := make(chan error, 1)
		go func() {
			done <- admission.Execute(ctx, control, j, r, req, func(context.Context, recovery.Intent, *workspace.Lease) error { return errFailure })
		}()
		if err := <-done; !errors.Is(err, workspace.ErrBusy) {
			t.Fatalf("concurrent admission: %v", err)
		}
		if err := recovery.Recover(ctx, control, j, r, resolver{}); !errors.Is(err, workspace.ErrBusy) {
			t.Fatalf("concurrent recovery: %v", err)
		}
		return nil
	}
	if err := admission.Execute(ctx, control, j, r, req, launch); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || j.row.Phase != "authorized" {
		t.Fatal("intent must stay pending")
	}
	if err := admission.Execute(ctx, control, j, r, req, launch); err == nil {
		t.Fatal("pending replay admitted")
	}
	j.row.Phase = "settled"
	if err := admission.Execute(ctx, control, j, r, req, launch); err == nil {
		t.Fatal("settled replay admitted")
	}
	if calls != 1 {
		t.Fatal("duplicate launch")
	}
}

func TestExecuteRequiresDurableAttemptClaim(t *testing.T) {
	control, req := fixture(t)
	req.AttemptID = "attempt-1"
	r := &runtime{}
	if err := admission.Execute(context.Background(), control, &journal{}, r, req, func(context.Context, recovery.Intent, *workspace.Lease) error { return nil }); err == nil {
		t.Fatal("unclaimable product attempt admitted")
	}
	j := &claimedJournal{journal: &journal{}}
	if err := admission.Execute(context.Background(), control, j, r, req, func(context.Context, recovery.Intent, *workspace.Lease) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if j.claimed != req.AttemptID || j.row.Phase != "authorized" {
		t.Fatalf("attempt claim not used: %s %+v", j.claimed, j.row)
	}
}
func TestReject(t *testing.T) {
	for _, tc := range []struct {
		name, fail               string
		busy, failAt, badPending int
		wantCalls                int
	}{
		{name: "pending", fail: "pending"}, {name: "prepare", fail: "prepare"}, {name: "record", fail: "record"}, {name: "bad record", fail: "bad record"}, {name: "authorize", fail: "authorize"}, {name: "bad authorize", fail: "bad authorize"},
		{name: "writer before prepare", busy: 1}, {name: "writer before authorize", busy: 2}, {name: "writer after authorize", busy: 3}, {name: "writer after launch", busy: 4, wantCalls: 1}, {name: "inventory error", failAt: 1}, {name: "unexpected pending", badPending: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			control, req := fixture(t)
			j := &journal{fail: tc.fail, badPending: tc.badPending}
			r := &runtime{busyAt: tc.busy, failAt: tc.failAt}
			calls := 0
			err := admission.Execute(context.Background(), control, j, r, req, func(context.Context, recovery.Intent, *workspace.Lease) error { calls++; return nil })
			if err == nil || calls != tc.wantCalls {
				t.Fatalf("error=%v calls=%d", err, calls)
			}
		})
	}
}
func TestBaselineAndLaunchFailure(t *testing.T) {
	control, req := fixture(t)
	j, r := &journal{}, &runtime{}
	ctx := context.Background()
	calls := 0
	launch := func(context.Context, recovery.Intent, *workspace.Lease) error { calls++; return errFailure }
	bad := req
	bad.Baseline = strings.Repeat("0", 40)
	if err := admission.Execute(ctx, control, j, r, bad, launch); err == nil {
		t.Fatal("wrong baseline accepted")
	}
	git(t, req.Workspace, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false", "commit", "--allow-empty", "-m", "advanced")
	if err := admission.Execute(ctx, control, j, r, req, launch); err == nil {
		t.Fatal("advanced HEAD accepted")
	}
	git(t, req.Workspace, "reset", "--hard", req.Baseline)
	if err := os.WriteFile(filepath.Join(req.Workspace, "dirty"), []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := admission.Execute(ctx, control, j, r, req, launch); err == nil {
		t.Fatal("dirty baseline accepted")
	}
	if err := os.Remove(filepath.Join(req.Workspace, "dirty")); err != nil {
		t.Fatal(err)
	}
	if calls != 0 || j.row.ID != "" {
		t.Fatal("early external effects")
	}
	if err := admission.Execute(ctx, control, j, r, req, launch); !errors.Is(err, errFailure) {
		t.Fatalf("launch failure: %v", err)
	}
	if calls != 1 || j.row.Phase != "authorized" {
		t.Fatal("uncertain launch lost")
	}
}
func TestInvalidAndCancelled(t *testing.T) {
	control, req := fixture(t)
	j, r := &journal{}, &runtime{}
	launch := func(context.Context, recovery.Intent, *workspace.Lease) error { return errFailure }
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := admission.Execute(ctx, control, j, r, req, launch); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := admission.Execute(context.Background(), control, nil, r, req, launch); err == nil {
		t.Fatal("nil accepted")
	}
	if err := admission.Execute(context.Background(), req.Workspace, j, r, req, launch); err == nil {
		t.Fatal("overlapping barrier accepted")
	}
}
