//go:build linux || darwin

package recovery_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

type journal struct {
	rows           []recovery.Intent
	err, settleErr error
	settled        int
}

func (j *journal) Pending(context.Context) ([]recovery.Intent, error) {
	return append([]recovery.Intent(nil), j.rows...), j.err
}
func (j *journal) Settle(_ context.Context, i recovery.Intent, _ string) error {
	if j.settleErr != nil {
		return j.settleErr
	}
	for n, r := range j.rows {
		if r == i {
			j.rows = append(j.rows[:n], j.rows[n+1:]...)
			j.settled++
			return nil
		}
	}
	return errors.New("stale")
}

type runtime struct {
	workers      []recovery.Worker
	err, stopErr error
	sticky       bool
	stops        int
}

func (r *runtime) Inventory(context.Context) ([]recovery.Worker, error) {
	return append([]recovery.Worker(nil), r.workers...), r.err
}
func (r *runtime) Stop(_ context.Context, w recovery.Worker) error {
	r.stops++
	if r.stopErr != nil {
		return r.stopErr
	}
	if !r.sticky {
		for n, v := range r.workers {
			if v == w {
				r.workers = append(r.workers[:n], r.workers[n+1:]...)
				break
			}
		}
	}
	return nil
}

type resolver func(context.Context, recovery.Intent, *workspace.Lease) (string, error)

func (r resolver) Resolve(c context.Context, i recovery.Intent, l *workspace.Lease) (string, error) {
	return r(c, i, l)
}
func fixture(t *testing.T) (string, recovery.Intent) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	control := filepath.Join(root, "control")
	repo := filepath.Join(root, "repo")
	for _, p := range []string{control, repo} {
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	return control, recovery.Intent{ID: "i1", RunID: "run", Workspace: repo, Phase: "prepared", Revision: 1}
}
func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	c := exec.Command("git", args...)
	c.Dir = dir
	b, e := c.CombinedOutput()
	if e != nil {
		t.Fatalf("git %v: %v %s", args, e, b)
	}
	return strings.TrimSpace(string(b))
}
func checkpoint(t *testing.T, i recovery.Intent) recovery.Intent {
	t.Helper()
	git(t, i.Workspace, "init", "-q")
	git(t, i.Workspace, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "commit", "--allow-empty", "-qm", "base")
	l, e := workspace.Acquire(i.Workspace)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if e := l.Release(); e != nil {
			t.Error(e)
		}
	}()
	cp, e := workspace.CreateCheckpoint(context.Background(), l, i.RunID, "one", git(t, i.Workspace, "rev-parse", "HEAD"))
	if e != nil {
		t.Fatal(e)
	}
	i.CheckpointRef = cp.Ref
	i.CheckpointCommit = cp.Commit
	i.Phase = "authorized"
	i.Revision = 3
	return i
}
func worker(i recovery.Intent) recovery.Worker {
	return recovery.Worker{ID: "worker", IntentID: i.ID, RunID: i.RunID, Workspace: i.Workspace}
}
func TestRecoverAuthorized(t *testing.T) {
	control, i := fixture(t)
	i = checkpoint(t, i)
	j := &journal{rows: []recovery.Intent{i}}
	r := &runtime{workers: []recovery.Worker{worker(i)}}
	calls := 0
	resolve := resolver(func(_ context.Context, _ recovery.Intent, l *workspace.Lease) (string, error) {
		calls++
		if len(r.workers) != 0 || l.Root() != i.Workspace {
			t.Fatal("not quiescent or wrong lease")
		}
		if other, e := workspace.Acquire(i.Workspace); e == nil {
			_ = other.Release()
			t.Fatal("lease not held")
		}
		return "evidence-1", nil
	})
	if e := recovery.Recover(context.Background(), control, j, r, resolve); e != nil {
		t.Fatal(e)
	}
	if j.settled != 1 || calls != 1 || r.stops != 1 {
		t.Fatal("missing recovery steps")
	}
	if e := recovery.Recover(context.Background(), control, j, r, resolve); e != nil || calls != 1 {
		t.Fatalf("retry: %v", e)
	}
}
func TestRecoverRefusesUncertainty(t *testing.T) {
	for _, name := range []string{"unknown", "duplicate", "stop-error", "sticky", "early", "inventory-error", "evidence-error", "empty-evidence", "settle-error", "checkpoint-missing", "invalid-phase", "duplicate-intent", "busy", "journal-error", "cancelled", "wrong-ref", "reappears"} {
		t.Run(name, func(t *testing.T) {
			control, i := fixture(t)
			j := &journal{rows: []recovery.Intent{i}}
			r := &runtime{}
			ctx := context.Background()
			resolve := resolver(func(context.Context, recovery.Intent, *workspace.Lease) (string, error) { return "evidence", nil })
			switch name {
			case "unknown":
				r.workers = []recovery.Worker{{ID: "orphan"}}
			case "duplicate":
				r.workers = []recovery.Worker{worker(i), worker(i)}
			case "stop-error":
				r.workers = []recovery.Worker{worker(i)}
				r.stopErr = errors.New("stop")
			case "sticky":
				r.workers = []recovery.Worker{worker(i)}
				r.sticky = true
			case "early":
				r.workers = []recovery.Worker{worker(i)}
			case "inventory-error":
				r.err = errors.New("inventory")
			case "evidence-error":
				resolve = func(context.Context, recovery.Intent, *workspace.Lease) (string, error) {
					return "", errors.New("evidence")
				}
			case "empty-evidence":
				resolve = func(context.Context, recovery.Intent, *workspace.Lease) (string, error) { return "", nil }
			case "settle-error":
				j.settleErr = errors.New("CAS")
			case "checkpoint-missing":
				i = checkpoint(t, i)
				git(t, i.Workspace, "update-ref", "-d", i.CheckpointRef)
				j.rows[0] = i
			case "invalid-phase":
				j.rows[0].Phase = "settled"
			case "duplicate-intent":
				j.rows = append(j.rows, i)
			case "busy":
				l, e := workspace.Acquire(i.Workspace)
				if e != nil {
					t.Fatal(e)
				}
				t.Cleanup(func() {
					if e := l.Release(); e != nil {
						t.Error(e)
					}
				})
			case "journal-error":
				j.err = errors.New("journal")
			case "cancelled":
				c, cancel := context.WithCancel(ctx)
				cancel()
				ctx = c
			case "wrong-ref":
				i = checkpoint(t, i)
				i.CheckpointRef = "refs/vibe/checkpoints/other/one"
				j.rows[0] = i
			case "reappears":
				resolve = func(context.Context, recovery.Intent, *workspace.Lease) (string, error) {
					r.workers = []recovery.Worker{worker(i)}
					return "evidence", nil
				}
			}
			if e := recovery.Recover(ctx, control, j, r, resolve); e == nil {
				t.Fatal("accepted uncertainty")
			}
			if j.settled != 0 {
				t.Fatal("settled uncertain intent")
			}
		})
	}
}
func TestRecoveryMissingDependencies(t *testing.T) {
	if e := recovery.Recover(context.Background(), "", nil, nil, nil); e == nil {
		t.Fatal("accepted missing dependencies")
	}
}
