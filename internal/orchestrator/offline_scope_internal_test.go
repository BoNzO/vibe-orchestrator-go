package orchestrator

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/admission"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

type recoveryScopeJournal struct {
	LoopJournal
	host OfflineScope
}

func (*recoveryScopePipeline) Quiesce(context.Context) error { return nil }

func (j recoveryScopeJournal) Attempt(context.Context, string, int) (storage.Attempt, error) {
	return storage.Attempt{ID: "attempt-1"}, nil
}
func (j recoveryScopeJournal) AttemptClaim(context.Context, string, string) (string, bool, error) {
	return "", false, nil
}
func (j recoveryScopeJournal) OfflineScope(context.Context, string) (OfflineScope, error) {
	return j.host, nil
}

type recoveryScopePipeline struct {
	workspace, baseline string
	called              bool
}

func (*recoveryScopePipeline) Execute(context.Context, admission.Request, opencode.RunConfig, []workspace.CandidateChange, string) (opencode.Outcome, storage.ExecutionResult, error) {
	panic("replayed execution")
}
func (*recoveryScopePipeline) RecoverResult(context.Context, string, string) (storage.ExecutionResult, error) {
	panic("unclaimed recovery reached result")
}
func (p *recoveryScopePipeline) AbortUnclaimed(_ context.Context, _, workspace, baseline, _ string) (string, error) {
	p.workspace, p.baseline, p.called = workspace, baseline, true
	return "", errors.New("abort reached")
}

func TestOfflineRecoveryUsesValidatedGuestScope(t *testing.T) {
	guest, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	baseline := strings.Repeat("a", 40)
	pipe := &recoveryScopePipeline{}
	cfg := LoopConfig{RunID: "run-1", Offline: &OfflineExecution{Pipeline: pipe, Scope: &OfflineScope{Workspace: guest, Baseline: baseline}}}
	j := recoveryScopeJournal{host: OfflineScope{Workspace: "/host-only/missing", Baseline: baseline}}
	err = recoverOfflineTask(context.Background(), j, cfg, storage.Task{ID: "task-1", AttemptCount: 1})
	if err == nil || err.Error() != "abort reached" || !pipe.called || pipe.workspace != guest || pipe.baseline != baseline {
		t.Fatalf("guest recovery scope lost: err=%v pipe=%+v", err, pipe)
	}
}

type preflightFailPipeline struct{ recoveryScopePipeline }

func (*preflightFailPipeline) Preflight(context.Context) error {
	return errors.New("inventory blocked")
}

type preflightJournal struct {
	LoopJournal
	began bool
	err   error
}

func (j *preflightJournal) BeginTaskAttempt(context.Context, TaskAttemptRequest) (AttemptStart, error) {
	j.began = true
	return AttemptStart{AttemptID: "attempt"}, j.err
}

func TestOfflinePreflightFailureDoesNotConsumeAttempt(t *testing.T) {
	guest, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	pipe := &preflightFailPipeline{}
	cfg := LoopConfig{RunID: "run-1", Offline: &OfflineExecution{Pipeline: pipe, Scope: &OfflineScope{Workspace: guest, Baseline: strings.Repeat("a", 40)}}}
	j := &preflightJournal{}
	snap := LoopSnapshot{Run: storage.Run{ID: "run-1", PlanVersionID: "pv"}, Tasks: []storage.Task{{ID: "task", PlanVersionID: "pv", ExpectedFiles: []string{"app.txt"}}}}
	if _, err := executeOfflineTask(context.Background(), j, cfg, "task", snap); err == nil {
		t.Fatal("preflight failure admitted the attempt")
	}
	if j.began {
		t.Fatal("attempt consumed before admission inventory")
	}
}

func TestHardenedOfflineRequiresPreflight(t *testing.T) {
	guest, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cfg := LoopConfig{RunID: "run-1", Offline: &OfflineExecution{Pipeline: &recoveryScopePipeline{}, Scope: &OfflineScope{Workspace: guest, Baseline: strings.Repeat("a", 40)}}}
	j := &preflightJournal{}
	snap := LoopSnapshot{Run: storage.Run{ID: "run-1", PlanVersionID: "pv", Hardened: true}, Tasks: []storage.Task{{ID: "task", PlanVersionID: "pv", ExpectedFiles: []string{"app.txt"}}}}
	if _, err := executeOfflineTask(context.Background(), j, cfg, "task", snap); err == nil || !strings.Contains(err.Error(), "lacks admission preflight") {
		t.Fatalf("hardened pipeline without preflight: %v", err)
	}
	if j.began {
		t.Fatal("attempt consumed without preflight")
	}
}

type preflightPassPipeline struct{ recoveryScopePipeline }

func (*preflightPassPipeline) Preflight(context.Context) error { return nil }

func TestOfflinePreflightEmptyInventoryAllowsAttempt(t *testing.T) {
	guest, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cfg := LoopConfig{RunID: "run-1", Offline: &OfflineExecution{Pipeline: &preflightPassPipeline{}, Scope: &OfflineScope{Workspace: guest, Baseline: strings.Repeat("a", 40)}}}
	j := &preflightJournal{err: errors.New("stop after begin")}
	snap := LoopSnapshot{Run: storage.Run{ID: "run-1", PlanVersionID: "pv", Hardened: true}, Tasks: []storage.Task{{ID: "task", PlanVersionID: "pv", ExpectedFiles: []string{"app.txt"}}}}
	_, _ = executeOfflineTask(context.Background(), j, cfg, "task", snap)
	if !j.began {
		t.Fatal("clean preflight blocked the attempt")
	}
}
