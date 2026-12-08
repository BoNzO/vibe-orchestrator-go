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
