// Package enginebridge connects admitted invocations to verified reconciliation.
// It is not a launcher or a replacement for the legacy engine entry points.
package enginebridge

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/admission"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

// Settlement is a durable journal receipt, not a task acceptance decision.
// Intent contains the settled phase and its incremented revision.
type Settlement struct {
	Intent            recovery.Intent
	Outcome, Evidence string
}

// Journal must read the same durable journal for admission and recovery.
type Journal interface {
	admission.Journal
	recovery.Journal
	ReadSettlement(context.Context, string) (Settlement, error)
	QuarantineEffect(context.Context, string, string) error
}

// Verifier must read back and verify the persisted evidence. It must not merely
// trust the ID returned by Resolve. The concrete resolver supports both methods.
type Verifier interface {
	recovery.Resolver
	Verify(context.Context, recovery.Intent, string) error
}

// Launcher is a trusted, synchronous implementation. It must not execute the
// host executable, forward arbitrary environment variables, mount Git metadata,
// retain the lease or launch after returning. It owns staging and isolation;
// the RunConfig describes the invocation, not authorization for those effects.
type Launcher func(context.Context, recovery.Intent, *workspace.Lease, opencode.RunConfig) (opencode.Outcome, error)

// Controller requires one stable, exclusive control domain. Every writer must
// cooperate, including maintenance tools; the legacy engine does not yet do so.
type Controller struct {
	controlRoot string
	journal     Journal
	runtime     recovery.Runtime
	resolver    Verifier
	launch      Launcher
}

// New constructs the bridge without starting a process or modifying storage.
func New(controlRoot string, journal Journal, runtime recovery.Runtime, resolver Verifier, launch Launcher) (*Controller, error) {
	if controlRoot == "" || journal == nil || runtime == nil || resolver == nil || launch == nil {
		return nil, errors.New("engine bridge: missing trusted dependency")
	}
	if !filepath.IsAbs(controlRoot) || filepath.Clean(controlRoot) != controlRoot {
		return nil, errors.New("engine bridge: control root not canonical")
	}
	actual, err := filepath.EvalSymlinks(controlRoot)
	if err != nil {
		return nil, err
	}
	if actual != controlRoot {
		return nil, errors.New("engine bridge: control root not canonical")
	}
	st, err := os.Stat(controlRoot)
	if err != nil {
		return nil, err
	}
	if !st.IsDir() || st.Mode().Perm()&0077 != 0 {
		return nil, errors.New("engine bridge: control root must be a private directory")
	}
	return &Controller{controlRoot, journal, runtime, resolver, launch}, nil
}

// verifiedResolver ensures the recovery coordinator receives evidence that has
// been read back and verified while its maintenance and workspace locks are held.
type verifiedResolver struct{ Verifier }

func (v verifiedResolver) Resolve(ctx context.Context, i recovery.Intent, lease *workspace.Lease) (string, error) {
	id, err := v.Verifier.Resolve(ctx, i, lease)
	if err != nil {
		return "", err
	}
	if err := v.Verify(ctx, i, id); err != nil {
		return "", fmt.Errorf("engine bridge: evidence verification: %w", err)
	}
	return id, nil
}

// Recover is an explicit maintenance operation. Callers must already exclude
// noncooperating writers. Never treat successful recovery as launch authority.
func (c *Controller) Recover(ctx context.Context) error {
	return recovery.Recover(ctx, c.controlRoot, c.journal, c.runtime, verifiedResolver{c.resolver})
}

// Execute admits a fresh invocation and returns its output only after verified
// reconciliation and a matching durable settlement. Errors return a zero
// outcome; they never replay a launch. An uncertain invocation remains pending
// unless already settled. The caller must investigate/recover explicitly.
// A successful return is not product acceptance or permission to use an old
// checkout as the candidate. There is no legacy host-launch fallback.
func (c *Controller) Execute(ctx context.Context, req admission.Request, cfg opencode.RunConfig) (opencode.Outcome, Settlement, error) {
	var out opencode.Outcome
	var authorized recovery.Intent
	err := admission.Execute(ctx, c.controlRoot, c.journal, c.runtime, req, func(ctx context.Context, i recovery.Intent, lease *workspace.Lease) error {
		authorized = i
		var err error
		out, err = c.launch(ctx, i, lease, cfg)
		if err != nil {
			return err
		}
		if out.ExitCode != 0 || out.TimedOut || out.Cancelled || out.SessionID == "" || out.Result.SessionID != out.SessionID || out.Result.TerminalReason != "stop" || len(out.Result.Errors) != 0 {
			return errors.New("engine bridge: invalid launcher outcome")
		}
		// The legacy runner writes directly to this checkout. An admitted
		// launcher must not do that; the canonical checkout must still be clean.
		// This Git check does not prove integrity of ignored files or special index flags.
		return workspace.VerifyCleanBaseline(ctx, lease, req.Baseline)
	})
	if err != nil {
		return opencode.Outcome{}, Settlement{}, err
	}
	// There is deliberately no lock handoff assumption: Recover reacquires the
	// shared control lock; if that fails we return no result and never retry.
	if err := c.Recover(ctx); err != nil {
		return opencode.Outcome{}, Settlement{}, c.quarantine(req.IntentID, err)
	}
	receipt, err := c.journal.ReadSettlement(ctx, req.IntentID)
	if err != nil {
		return opencode.Outcome{}, Settlement{}, c.quarantine(req.IntentID, err)
	}
	expected := authorized
	expected.Phase = "settled"
	expected.Revision++
	if receipt.Intent != expected || receipt.Outcome != "reconciled" || receipt.Evidence == "" {
		return opencode.Outcome{}, Settlement{}, c.quarantine(req.IntentID, errors.New("engine bridge: settlement mismatch"))
	}
	if err := c.resolver.Verify(ctx, authorized, receipt.Evidence); err != nil {
		return opencode.Outcome{}, Settlement{}, c.quarantine(req.IntentID, fmt.Errorf("engine bridge: settlement evidence: %w", err))
	}
	if err := ctx.Err(); err != nil {
		return opencode.Outcome{}, Settlement{}, c.quarantine(req.IntentID, err)
	}
	return out, receipt, nil
}

// A cancelled request cannot be allowed to cancel its own durable admission
// block. A failed quarantine is returned alongside the original integrity error.
func (c *Controller) quarantine(intentID string, cause error) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return errors.Join(cause, c.journal.QuarantineEffect(ctx, intentID, "settlement_unverified"))
}
