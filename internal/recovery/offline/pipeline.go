// Package offline composes the trusted M1 execution primitives for an
// explicitly configured, dedicated offline writer domain.
package offline

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/ids"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/admission"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/discovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/enginebridge"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/finalize"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/resolver"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

// Launcher is the trusted offline launcher and its independent effect observer.
type Launcher interface {
	Launch(context.Context, recovery.Intent, *workspace.Lease, opencode.RunConfig) (opencode.Outcome, error)
	StagePath(string) string
	OutputPath(string) string
	ObserveRetainedAll(context.Context, []recovery.Intent) ([]podmanruntime.RetainedEffect, error)
}

// Pipeline has no mutable per-execution state. Each call builds its own bridge
// so concurrent calls still contend on the durable admission control lock.
type Pipeline struct {
	control  string
	journal  PipelineJournal
	runtime  recovery.Runtime
	launcher Launcher
	resolver *resolver.Resolver
	limits   workspace.CandidateLimits
}

type auditedJournal struct {
	sqlitejournal.Journal
	discovery *discovery.Discovery
}

type abortJournal struct{ journal PipelineJournal }

func (j abortJournal) Pending(ctx context.Context) ([]recovery.Intent, error) {
	return j.journal.Pending(ctx)
}
func (j abortJournal) Settle(ctx context.Context, i recovery.Intent, evidence string) error {
	effects, err := j.journal.ListExecutionEffects(ctx, i.ID)
	if err != nil {
		return err
	}
	output, candidate := false, false
	for _, e := range effects {
		output = output || e.Kind == "output" && e.State == "observed"
		candidate = candidate || e.Kind == "candidate" && e.State == "observed"
	}
	outcome := "aborted"
	if output && candidate {
		outcome = "reconciled"
	}
	return j.journal.SettleWithOutcome(ctx, i, outcome, evidence)
}

type verifiedAbortResolver struct{ *resolver.Resolver }

// AbortUnclaimed handles the crash before intent preparation. The trusted
// idle inventory and source baseline are checked under both cooperative locks
// before an abort-only intent atomically claims the already-running attempt.
func (p *Pipeline) AbortUnclaimed(ctx context.Context, runID, workspaceRoot, baseline, attemptID string) (intentID string, err error) {
	control, err := workspace.Acquire(p.control)
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, control.Release()) }()
	source, err := workspace.Acquire(workspaceRoot)
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, source.Release()) }()
	if source.Root() != workspaceRoot {
		return "", storage.ErrIntentConflict
	}
	if err := p.journal.AuditIdle(ctx, workspaceRoot); err != nil {
		return "", err
	}
	if err := workspace.VerifyCleanBaseline(ctx, source, baseline); err != nil {
		return "", err
	}
	id, err := ids.New("intent")
	if err != nil {
		return "", err
	}
	if _, err := p.journal.PrepareForAttempt(ctx, id, runID, workspaceRoot, attemptID); err != nil {
		return "", err
	}
	return id, nil
}

func (v verifiedAbortResolver) Resolve(ctx context.Context, i recovery.Intent, lease *workspace.Lease) (string, error) {
	id, err := v.Resolver.Resolve(ctx, i, lease)
	if err != nil {
		return "", err
	}
	if err := v.Verify(ctx, i, id); err != nil {
		return "", err
	}
	return id, nil
}

func (j auditedJournal) AuditIdle(ctx context.Context, source string) error {
	if err := j.discovery.AuditIdle(ctx, source); err != nil {
		// The request context may already be cancelled. Keep the admission
		// block durable so an uncertain remote or filesystem effect cannot
		// disappear from a later inventory and silently clear the incident.
		qctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, quarantineErr := j.DB.QuarantineDomain(qctx, "historical-audit", "inventory_uncertain")
		return errors.Join(err, quarantineErr)
	}
	return nil
}

// New wires discovery and preservation to one private control domain.
func New(control, records, proofs string, db *storage.DB, runtime recovery.Runtime, launcher Launcher, limits workspace.CandidateLimits) (*Pipeline, error) {
	if db == nil || runtime == nil || launcher == nil {
		return nil, errors.New("offline: missing trusted dependency")
	}
	base := sqlitejournal.Journal{DB: db}
	d, err := discovery.New(base, launcher, records)
	if err != nil {
		return nil, err
	}
	v, err := resolver.New(proofs, d.Discover, resolver.DefaultMaxEntries, resolver.DefaultMaxBytes)
	if err != nil {
		return nil, err
	}
	d.BindAbortedVerifier(v)
	audit := auditedJournal{base, d}
	j := newLocalPipelineJournal(db, audit.AuditIdle)
	return compose(control, runtime, launcher, limits, j, v)
}

// NewWithJournal composes the same product pipeline around a remote typed
// journal. The guest never receives *storage.DB; the host remains the only
// SQLite owner.
func NewWithJournal(control, records, proofs string, journal PipelineJournal, runtime recovery.Runtime, launcher Launcher, limits workspace.CandidateLimits) (*Pipeline, error) {
	if journal == nil || runtime == nil || launcher == nil {
		return nil, errors.New("offline: missing trusted dependency")
	}
	d, err := discovery.New(journal, launcher, records)
	if err != nil {
		return nil, err
	}
	v, err := resolver.New(proofs, d.Discover, resolver.DefaultMaxEntries, resolver.DefaultMaxBytes)
	if err != nil {
		return nil, err
	}
	d.BindAbortedVerifier(v)
	return compose(control, runtime, launcher, limits, journal, v)
}

func compose(control string, runtime recovery.Runtime, launcher Launcher, limits workspace.CandidateLimits, journal PipelineJournal, v *resolver.Resolver) (*Pipeline, error) {
	if _, err := enginebridge.New(control, journal, runtime, v, launcher.Launch); err != nil {
		return nil, err
	}
	return &Pipeline{control: control, journal: journal, runtime: runtime, launcher: launcher, resolver: v, limits: limits}, nil
}

// Execute imports a candidate only after an admitted isolated launch, then
// reconciles and verifies its durable result. A successful outcome is not task
// acceptance. Errors leave the intent blocking new admission for recovery.
func (p *Pipeline) Execute(ctx context.Context, req admission.Request, cfg opencode.RunConfig, changes []workspace.CandidateChange, attemptID string) (opencode.Outcome, storage.ExecutionResult, error) {
	out, err := p.ExecuteSettled(ctx, req, cfg, changes)
	if err != nil {
		return opencode.Outcome{}, storage.ExecutionResult{}, err
	}
	r, err := p.RecoverResult(ctx, req.IntentID, attemptID)
	if err != nil {
		return opencode.Outcome{}, storage.ExecutionResult{}, err
	}
	return out, r, nil
}

// Quiesce proves no writer remains in the dedicated domain. It is the drain
// oracle: a checkpoint or completion claim is forbidden while writers exist.
func (p *Pipeline) Quiesce(ctx context.Context) error {
	if p == nil || p.runtime == nil {
		return errors.New("offline quiesce: runtime unavailable")
	}
	workers, err := p.runtime.Inventory(ctx)
	if err != nil {
		return fmt.Errorf("offline quiesce: %w", err)
	}
	if len(workers) != 0 {
		return errors.New("offline quiesce: writers remain")
	}
	return ctx.Err()
}

// Preflight checks the runtime inventory before an attempt is consumed. It
// reuses the same inventory that admission will require, so unknown or active
// containers fail before any attempt/budget consumption.
func (p *Pipeline) Preflight(ctx context.Context) error {
	if p == nil || p.runtime == nil {
		return errors.New("offline: preflight runtime unavailable")
	}
	workers, err := p.runtime.Inventory(ctx)
	if err != nil {
		return fmt.Errorf("offline preflight inventory: %w", err)
	}
	if len(workers) != 0 {
		return errors.New("offline preflight: writer present; recovery required")
	}
	return nil
}

// ExecuteSettled runs through verified durable settlement and leaves result
// binding for RecoverResult. A crash after this return never replays the
// launcher; the pending settlement blocks fresh admission until completion.
func (p *Pipeline) ExecuteSettled(ctx context.Context, req admission.Request, cfg opencode.RunConfig, changes []workspace.CandidateChange) (opencode.Outcome, error) {
	if err := workspace.ValidateCandidateChanges(changes); err != nil {
		return opencode.Outcome{}, fmt.Errorf("offline: invalid candidate scope: %w", err)
	}
	var candidate workspace.Checkpoint
	launch := func(ctx context.Context, i recovery.Intent, source *workspace.Lease, cfg opencode.RunConfig) (opencode.Outcome, error) {
		var out opencode.Outcome
		var previous storage.ExecutionResult
		var err error
		if req.AttemptID != "" {
			previous, err = p.journal.ReworkResult(ctx, i.RunID, i.ID)
			if err != nil {
				return out, err
			}
		}
		if previous.IntentID != "" {
			out, err = p.launchRework(ctx, i, source, cfg, changes, previous)
		} else {
			out, err = p.launcher.Launch(ctx, i, source, cfg)
		}
		if err != nil {
			return out, err
		}
		if out.ExitCode != 0 || out.TimedOut || out.Cancelled || out.SessionID == "" || out.Result.SessionID != out.SessionID || out.Result.TerminalReason != "stop" || len(out.Result.Errors) != 0 || out.OutputHash == "" {
			return opencode.Outcome{}, errors.New("offline: invalid isolated execution outcome")
		}
		ref, err := workspace.ExpectedCheckpointRef(i.RunID, "candidate-"+i.ID)
		if err != nil {
			return opencode.Outcome{}, err
		}
		stage, err := workspace.Acquire(p.launcher.StagePath(i.ID))
		if err != nil {
			return opencode.Outcome{}, err
		}
		started := false
		expect := func() error {
			started = true
			if err := p.journal.ExpectEffect(ctx, i.ID, "candidate", ref, i.CheckpointCommit); err != nil {
				return err
			}
			recovery.Transition(ctx, "before.candidate")
			return nil
		}
		candidate, err = workspace.ImportWorkerDelta(ctx, source, stage, i.RunID, "candidate-"+i.ID, i.CheckpointCommit, previous.CandidateCommit, changes, p.limits, expect)
		releaseErr := stage.Release()
		if !started && releaseErr == nil && ctx.Err() == nil && errors.Is(err, workspace.ErrNoWorkerCandidate) {
			return out, podmanruntime.ContainedFailure(err)
		}
		err = errors.Join(err, releaseErr)
		if err != nil {
			return opencode.Outcome{}, err
		}
		recovery.Transition(ctx, "after.candidate")
		if candidate.Ref != ref {
			return opencode.Outcome{}, errors.New("offline: candidate reference mismatch")
		}
		if err := p.journal.ObserveEffect(ctx, i.ID, "candidate", ref, candidate.Commit); err != nil {
			return opencode.Outcome{}, err
		}
		return out, nil
	}
	b, err := enginebridge.New(p.control, p.journal, p.runtime, p.resolver, launch)
	if err != nil {
		return opencode.Outcome{}, err
	}
	out, _, err := b.Execute(ctx, req, cfg)
	if err != nil {
		if podmanruntime.IsContainedFailure(err) {
			if recErr := p.recoverContained(ctx, req.IntentID); recErr != nil {
				return opencode.Outcome{}, fmt.Errorf("offline: cannot prove containment (%v): %w", err, recErr)
			}
		}
		return opencode.Outcome{}, err
	}
	return out, nil
}

// recoverContained preserves and settles aborted a deterministic failure whose
// external runtime effects are already contained (worker exited/inactive,
// output preserved, M2 relay stopped/removed and grant revoked). Historical
// intents are still audited by the trusted discovery/resolver before settlement.
func (p *Pipeline) recoverContained(ctx context.Context, intentID string) error {
	i, err := p.journal.GetIntent(ctx, intentID)
	if err != nil {
		return fmt.Errorf("offline: contained intent read: %w", err)
	}
	if i.Phase != "settled" {
		if err := recovery.Recover(ctx, p.control, abortJournal{journal: p.journal}, p.runtime, verifiedAbortResolver{p.resolver}); err != nil {
			return fmt.Errorf("offline: contained failure preservation: %w", err)
		}
	}
	receipt, err := p.journal.ReadSettlement(ctx, intentID)
	if err != nil {
		return fmt.Errorf("offline: aborted receipt: %w", err)
	}
	if receipt.Intent.ID != intentID || receipt.Outcome != "aborted" {
		return errors.New("offline: missing verified abort")
	}
	return p.resolver.VerifyAborted(ctx, receipt.Intent, receipt.Evidence)
}

// RecoverResult completes the durable result protocol after a controller crash
// between reconciliation, result binding and completion. It reads the settled
// receipt and observed candidate/output rows, never starts or replays a worker.
func (p *Pipeline) RecoverResult(ctx context.Context, intentID, attemptID string) (storage.ExecutionResult, error) {
	if intentID == "" {
		return storage.ExecutionResult{}, errors.New("offline recovery: missing intent identity")
	}
	if err := p.reconcileResult(ctx, intentID); err != nil {
		return storage.ExecutionResult{}, err
	}
	receipt, err := p.journal.ReadSettlement(ctx, intentID)
	if err != nil {
		return storage.ExecutionResult{}, fmt.Errorf("offline recovery: settlement receipt: %w", err)
	}
	if receipt.Outcome == "aborted" {
		if err := p.resolver.VerifyAborted(ctx, receipt.Intent, receipt.Evidence); err != nil {
			return storage.ExecutionResult{}, p.quarantineResult(intentID, err)
		}
		return storage.ExecutionResult{}, recovery.ErrExecutionAborted
	}
	if receipt.Outcome != "reconciled" && receipt.Outcome != "completed" {
		return storage.ExecutionResult{}, p.quarantineResult(intentID, errors.New("offline recovery: intent is not reconciled"))
	}
	effects, err := p.journal.ListExecutionEffects(ctx, intentID)
	if err != nil {
		return storage.ExecutionResult{}, p.quarantineResult(intentID, err)
	}
	var candidate, output *storage.ExecutionEffect
	for n := range effects {
		effect := &effects[n]
		switch effect.Kind {
		case "candidate":
			if candidate != nil {
				return storage.ExecutionResult{}, p.quarantineResult(intentID, errors.New("offline recovery: ambiguous candidate ledger"))
			}
			candidate = effect
		case "output":
			if output != nil {
				return storage.ExecutionResult{}, p.quarantineResult(intentID, errors.New("offline recovery: ambiguous output ledger"))
			}
			output = effect
		}
	}
	if candidate == nil || output == nil || candidate.State != "observed" || output.State != "observed" || candidate.Identity == "" || output.Identity == "" {
		return storage.ExecutionResult{}, p.quarantineResult(intentID, errors.New("offline recovery: candidate or output effect incomplete"))
	}
	r := storage.ExecutionResult{IntentID: intentID, AttemptID: attemptID, CandidateRef: candidate.Resource, CandidateCommit: candidate.Identity, OutputHash: output.Identity, Evidence: receipt.Evidence}
	recovery.Transition(ctx, "before.binding")
	if err := p.journal.BindExecutionResult(ctx, r); err != nil {
		return storage.ExecutionResult{}, fmt.Errorf("offline recovery: bind result: %w", err)
	}
	recovery.Transition(ctx, "after.binding")
	if err := finalize.Complete(ctx, p.control, p.journal, p.runtime, p.resolver, p.launcher, r); err != nil {
		return storage.ExecutionResult{}, fmt.Errorf("offline recovery: finalize result: %w", err)
	}
	return r, nil
}

func (p *Pipeline) quarantineResult(intentID string, cause error) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := p.journal.QuarantineExecution(ctx, intentID, "result_inconsistent")
	return errors.Join(cause, err)
}

// m2Scope reports whether the intent owns M2 resources: a network or relay
// effect, or a gateway grant in any state. Only then does resume run the M2
// auto-reconciliation before the existing abort-or-recover path.
func (p *Pipeline) m2Scope(ctx context.Context, id string) (bool, error) {
	effects, err := p.journal.ListExecutionEffects(ctx, id)
	if err != nil {
		return false, err
	}
	for _, e := range effects {
		if (e.Kind == "runtime" || e.Kind == "network" || e.Kind == "relay") && (strings.HasPrefix(e.Resource, "network:") || strings.HasPrefix(e.Resource, "relay:")) {
			return true, nil
		}
	}
	return p.journal.GatewayAuthorizationExists(ctx, id)
}

// reconcileResult resumes only an already imported candidate with durable
// output. Missing or ambiguous effects never cause an agent/import replay.
func (p *Pipeline) reconcileResult(ctx context.Context, id string) error {
	i, err := p.journal.GetIntent(ctx, id)
	if err != nil {
		return err
	}
	if i.Phase == "settled" {
		return nil
	}
	// P0.2b: auto-reconcile interrupted M2 resources before the existing
	// path. Recovered, retained and no-op verdicts continue below;
	// quarantined verdicts stop here with the persistent quarantine already
	// recorded, so the intent stays unsettled, admission stays blocked and a
	// later resume reruns the same reconciliation.
	if scoped, err := p.m2Scope(ctx, id); err != nil {
		return err
	} else if scoped {
		r, ok := p.launcher.(interface {
			M2Reconcile(context.Context, recovery.Intent) (string, error)
		})
		if !ok {
			return errors.New("offline recovery: M2 effects without reconciler")
		}
		verdict, err := r.M2Reconcile(ctx, recovery.Intent{ID: i.ID, RunID: i.RunID, Workspace: i.Workspace, Phase: i.Phase, Revision: i.Revision, CheckpointRef: i.CheckpointRef, CheckpointCommit: i.CheckpointCommit})
		if err != nil {
			return err
		}
		if strings.HasPrefix(verdict, "quarantined-") {
			return nil
		}
	}
	effects, err := p.journal.ListExecutionEffects(ctx, id)
	if err != nil {
		return err
	}
	candidate, output := false, false
	for _, e := range effects {
		candidate = candidate || (e.Kind == "candidate" && e.State == "observed")
		output = output || (e.Kind == "output" && e.State == "observed")
	}
	if i.Phase != "authorized" || !candidate || !output {
		// Only the trusted discovery/resolver may prove an abort. It inventories
		// unjournaled effects and refuses unresolved remote operations.
		if err := recovery.Recover(ctx, p.control, abortJournal{journal: p.journal}, p.runtime, verifiedAbortResolver{p.resolver}); err != nil {
			return fmt.Errorf("offline recovery: incomplete effects not safely abortable: %w", err)
		}
		return nil
	}
	controller, err := enginebridge.New(p.control, p.journal, p.runtime, p.resolver, p.launcher.Launch)
	if err != nil {
		return err
	}
	return controller.Recover(ctx)
}

// launchRework runs under both admission locks after the historical audit.
// Only the disposable export changes. Checkpoint and import stay rooted at B.
func (p *Pipeline) launchRework(ctx context.Context, i recovery.Intent, source *workspace.Lease, cfg opencode.RunConfig, changes []workspace.CandidateChange, r storage.ExecutionResult) (opencode.Outcome, error) {
	var zero opencode.Outcome
	ref, err := workspace.ExpectedCheckpointRef(i.RunID, "candidate-"+r.IntentID)
	if err != nil || ref != r.CandidateRef {
		return zero, storage.ErrIntentConflict
	}
	allowed, err := p.journal.CandidateScope(ctx, r.IntentID, i.RunID)
	if err != nil || len(allowed) != len(changes) {
		return zero, storage.ErrIntentConflict
	}
	for n, path := range allowed {
		if changes[n].Path != path || changes[n].Delete {
			return zero, storage.ErrIntentConflict
		}
	}
	tree, err := workspace.VerifyReworkTree(ctx, source, i.RunID, i.ID, ref, r.CandidateCommit, i.CheckpointCommit, allowed)
	if err != nil {
		return zero, err
	}
	l, ok := p.launcher.(interface {
		LaunchRework(context.Context, recovery.Intent, *workspace.Lease, opencode.RunConfig, workspace.ReworkTree) (opencode.Outcome, error)
	})
	if !ok {
		return zero, errors.New("offline: launcher cannot isolate rework")
	}
	return l.LaunchRework(ctx, i, source, cfg, tree)
}
