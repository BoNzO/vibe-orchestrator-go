package enginebridge_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/admission"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/enginebridge"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/resolver"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

var errInjected = errors.New("injected error")

type journal struct {
	row                                 recovery.Intent
	evidence                            string
	incident                            string
	badReceipt, failReceipt, failSettle bool
}

func (*journal) AuditIdle(context.Context, string) error { return nil }

func (j *journal) Pending(context.Context) ([]recovery.Intent, error) {
	if j.row.ID == "" || j.row.Phase == "settled" {
		return nil, nil
	}
	return []recovery.Intent{j.row}, nil
}
func (j *journal) Prepare(_ context.Context, id, run, root string) (recovery.Intent, error) {
	if j.row.ID == "" {
		j.row = recovery.Intent{ID: id, RunID: run, Workspace: root, Phase: "prepared", Revision: 1}
	}
	return j.row, nil
}
func (j *journal) RecordCheckpoint(_ context.Context, id string, rev int64, ref, commit string) (recovery.Intent, error) {
	if j.row.ID != id || j.row.Revision != rev || j.row.Phase != "prepared" {
		return recovery.Intent{}, errInjected
	}
	j.row.Phase = "checkpointed"
	j.row.Revision++
	j.row.CheckpointRef = ref
	j.row.CheckpointCommit = commit
	return j.row, nil
}
func (j *journal) Authorize(_ context.Context, id string, rev int64) (recovery.Intent, error) {
	if j.row.ID != id || j.row.Revision != rev || j.row.Phase != "checkpointed" {
		return recovery.Intent{}, errInjected
	}
	j.row.Phase = "authorized"
	j.row.Revision++
	return j.row, nil
}
func (j *journal) ExpectEffect(context.Context, string, string, string, string) error  { return nil }
func (j *journal) ObserveEffect(context.Context, string, string, string, string) error { return nil }
func (j *journal) QuarantineEffect(_ context.Context, id, code string) error {
	if id != j.row.ID {
		return errInjected
	}
	j.incident = code
	return nil
}
func (j *journal) Settle(_ context.Context, i recovery.Intent, e string) error {
	if j.failSettle || j.row != i {
		return errInjected
	}
	j.row.Phase = "settled"
	j.row.Revision++
	j.evidence = e
	return nil
}
func (j *journal) ReadSettlement(_ context.Context, id string) (enginebridge.Settlement, error) {
	if j.failReceipt || j.row.ID != id || j.row.Phase != "settled" {
		return enginebridge.Settlement{}, errInjected
	}
	r := enginebridge.Settlement{Intent: j.row, Outcome: "reconciled", Evidence: j.evidence}
	if j.badReceipt {
		r.Intent.RunID = "different"
	}
	return r, nil
}

type runtime struct {
	workers []recovery.Worker
	stops   int
}

func (r *runtime) Inventory(context.Context) ([]recovery.Worker, error) { return r.workers, nil }
func (r *runtime) Stop(_ context.Context, w recovery.Worker) error {
	if len(r.workers) != 1 || r.workers[0] != w {
		return errInjected
	}
	r.stops++
	r.workers = nil
	return nil
}

type verifier struct {
	*resolver.Resolver
	calls, failAt int
	failResolve   bool
	afterVerify   func()
}

func (v *verifier) Resolve(ctx context.Context, i recovery.Intent, l *workspace.Lease) (string, error) {
	if v.failResolve {
		return "", errInjected
	}
	return v.Resolver.Resolve(ctx, i, l)
}
func (v *verifier) Verify(ctx context.Context, i recovery.Intent, id string) error {
	v.calls++
	if v.calls == v.failAt {
		return errInjected
	}
	err := v.Resolver.Verify(ctx, i, id)
	if v.calls == 2 && v.afterVerify != nil {
		v.afterVerify()
	}
	return err
}

func git(t *testing.T, root string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", root}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %s: %v", args, out, err)
	}
	return strings.TrimSpace(string(out))
}
func fixture(t *testing.T) (string, admission.Request, string, *verifier) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	src, control, output, store := filepath.Join(root, "repo"), filepath.Join(root, "control"), filepath.Join(root, "output"), filepath.Join(root, "evidence")
	for _, p := range []string{src, control, output, store} {
		if err := os.Mkdir(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	git(t, src, "init", "-q")
	if err := os.WriteFile(filepath.Join(src, "base.txt"), []byte("baseline"), 0600); err != nil {
		t.Fatal(err)
	}
	git(t, src, "add", "base.txt")
	git(t, src, "-c", "user.name=Test", "-c", "user.email=test@example.invalid", "-c", "commit.gpgsign=false", "commit", "-m", "base")
	req := admission.Request{IntentID: "intent", RunID: "run", Workspace: src, Baseline: git(t, src, "rev-parse", "HEAD")}
	// The test supplies synthetic discovery; it does not certify external effects.
	r, err := resolver.New(store, func(context.Context, recovery.Intent) (resolver.Inventory, error) {
		return resolver.Inventory{Roots: []string{output}, Effects: strings.Repeat("a", 64)}, nil
	}, 30, 4096)
	if err != nil {
		t.Fatal(err)
	}
	return control, req, output, &verifier{Resolver: r}
}
func goodOutcome() opencode.Outcome {
	return opencode.Outcome{SessionID: "session", Result: opencode.Result{SessionID: "session", TerminalReason: "stop", Texts: []string{"result"}}}
}
func newController(t *testing.T, control string, j *journal, r *runtime, v *verifier, l enginebridge.Launcher) *enginebridge.Controller {
	t.Helper()
	c, err := enginebridge.New(control, j, r, v, l)
	if err != nil {
		t.Fatal(err)
	}
	return c
}
func TestExecuteVerified(t *testing.T) {
	control, req, output, v := fixture(t)
	j, r := &journal{}, &runtime{}
	ctx := context.Background()
	calls := 0
	var candidate workspace.Checkpoint
	c := newController(t, control, j, r, v, func(ctx context.Context, i recovery.Intent, l *workspace.Lease, cfg opencode.RunConfig) (opencode.Outcome, error) {
		calls++
		if i != j.row || i.Phase != "authorized" || l.Root() != req.Workspace || cfg.Message != "prompt" {
			t.Fatal("launch not bound to authorization")
		}
		staged := filepath.Join(output, "staged")
		if _, err := workspace.ExportBaseline(ctx, l, i.CheckpointCommit, staged, workspace.BaselineLimits{MaxFiles: 10, MaxFileBytes: 100, MaxTotalBytes: 100}); err != nil {
			return opencode.Outcome{}, err
		}
		original, err := os.ReadFile(filepath.Join(staged, "base.txt"))
		if err != nil || string(original) != "baseline" {
			t.Fatalf("staging: %q %v", original, err)
		}
		if err := os.WriteFile(filepath.Join(staged, "base.txt"), []byte("preserved"), 0600); err != nil {
			return opencode.Outcome{}, err
		}
		agent, err := workspace.Acquire(staged)
		if err != nil {
			return opencode.Outcome{}, err
		}
		candidate, err = workspace.ImportCandidate(ctx, l, agent, i.RunID, i.ID+"-candidate", i.CheckpointCommit, []workspace.CandidateChange{{Path: "base.txt"}}, workspace.CandidateLimits{MaxChanges: 10, MaxFileBytes: 100, MaxTotalBytes: 100})
		if err := errors.Join(err, agent.Release()); err != nil {
			return opencode.Outcome{}, err
		}
		return goodOutcome(), nil
	})
	out, receipt, err := c.Execute(ctx, req, opencode.RunConfig{Message: "prompt"})
	if err != nil || out.Result.Text() != "result" || receipt.Intent.Phase != "settled" || receipt.Intent.Revision != 4 || receipt.Evidence == "" || v.calls != 2 || calls != 1 {
		t.Fatalf("execute: %+v %+v %v", out, receipt, err)
	}
	if _, _, err := c.Execute(ctx, req, opencode.RunConfig{}); err == nil || calls != 1 {
		t.Fatal("replay admitted")
	}
	if git(t, req.Workspace, "rev-parse", "HEAD") != req.Baseline || git(t, req.Workspace, "status", "--porcelain") != "" {
		t.Fatal("canonical checkout changed")
	}
	if candidate.Commit == "" || git(t, req.Workspace, "show", candidate.Commit+":base.txt") != "preserved" || git(t, req.Workspace, "rev-parse", candidate.Ref) != candidate.Commit {
		t.Fatal("candidate not preserved")
	}
}
func TestInterruptedLaunch(t *testing.T) {
	control, req, output, v := fixture(t)
	j, r := &journal{}, &runtime{}
	ctx := context.Background()
	calls := 0
	c := newController(t, control, j, r, v, func(_ context.Context, i recovery.Intent, _ *workspace.Lease, _ opencode.RunConfig) (opencode.Outcome, error) {
		calls++
		r.workers = []recovery.Worker{{ID: "orphan", IntentID: i.ID, RunID: i.RunID, Workspace: i.Workspace}}
		if err := os.WriteFile(filepath.Join(output, "partial"), []byte("interrupted"), 0600); err != nil {
			t.Fatal(err)
		}
		return goodOutcome(), errInjected
	})
	out, receipt, err := c.Execute(ctx, req, opencode.RunConfig{})
	if !errors.Is(err, errInjected) || out.SessionID != "" || receipt.Evidence != "" || j.row.Phase != "authorized" || r.stops != 0 {
		t.Fatalf("uncertain launch: %+v %+v %v", out, receipt, err)
	}
	next := req
	next.IntentID = "next"
	if _, _, err := c.Execute(ctx, next, opencode.RunConfig{}); err == nil || calls != 1 {
		t.Fatal("new launch admitted despite pending intent")
	}
	if err := c.Recover(ctx); err != nil {
		t.Fatal(err)
	}
	if r.stops != 1 || j.row.Phase != "settled" || j.evidence == "" || calls != 1 {
		t.Fatal("recovery did not settle orphan without replay")
	}
	if err := c.Recover(ctx); err != nil {
		t.Fatal(err)
	}
}
func TestFailuresWithholdResult(t *testing.T) {
	for _, name := range []string{"resolve", "verify", "settle", "receipt", "receipt-mismatch", "post-verify", "bad-outcome", "writer", "cancel", "late-cancel", "dirty-source"} {
		t.Run(name, func(t *testing.T) {
			control, req, _, v := fixture(t)
			j, r := &journal{}, &runtime{}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			switch name {
			case "resolve":
				v.failResolve = true
			case "verify":
				v.failAt = 1
			case "settle":
				j.failSettle = true
			case "receipt":
				j.failReceipt = true
			case "receipt-mismatch":
				j.badReceipt = true
			case "post-verify":
				v.failAt = 2
			case "writer":
				r.workers = []recovery.Worker{{ID: "unknown"}}
			case "late-cancel":
				v.afterVerify = cancel
			}
			c := newController(t, control, j, r, v, func(context.Context, recovery.Intent, *workspace.Lease, opencode.RunConfig) (opencode.Outcome, error) {
				out := goodOutcome()
				if name == "bad-outcome" {
					out.Result.TerminalReason = "length"
				}
				if name == "cancel" {
					cancel()
				}
				if name == "dirty-source" {
					if err := os.WriteFile(filepath.Join(req.Workspace, "unexpected"), []byte("legacy write"), 0600); err != nil {
						t.Fatal(err)
					}
				}
				return out, nil
			})
			out, receipt, err := c.Execute(ctx, req, opencode.RunConfig{})
			if err == nil || out.SessionID != "" || receipt.Evidence != "" {
				t.Fatalf("result exposed: %+v %+v %v", out, receipt, err)
			}
			switch name {
			case "receipt", "receipt-mismatch", "post-verify", "late-cancel":
				if j.row.Phase != "settled" {
					t.Fatal("expected durable settlement already committed")
				}
				if j.incident == "" {
					t.Fatal("settled but unverified result was not quarantined")
				}
			case "writer":
				if j.row.ID != "" {
					t.Fatal("unknown writer admitted")
				}
			default:
				if j.row.Phase != "authorized" {
					t.Fatalf("pending intent lost: %+v", j.row)
				}
			}
		})
	}
}
func TestRejectMissingDependencies(t *testing.T) {
	if _, err := enginebridge.New("", nil, nil, nil, nil); err == nil {
		t.Fatal("accepted missing dependencies")
	}
}

func TestControlRoot(t *testing.T) {
	control, _, _, v := fixture(t)
	j, r := &journal{}, &runtime{}
	launch := func(context.Context, recovery.Intent, *workspace.Lease, opencode.RunConfig) (opencode.Outcome, error) {
		return goodOutcome(), nil
	}
	parent := filepath.Dir(control)
	link := filepath.Join(parent, "alias")
	if err := os.Symlink(control, link); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(parent, "file")
	if err := os.WriteFile(file, []byte("file"), 0600); err != nil {
		t.Fatal(err)
	}
	public := filepath.Join(parent, "public")
	if err := os.Mkdir(public, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(public, 0755); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"relative", control + "/.", link, file, public, filepath.Join(parent, "missing")} {
		if _, err := enginebridge.New(path, j, r, v, launch); err == nil {
			t.Fatalf("unsafe root accepted: %s", path)
		}
	}
}
