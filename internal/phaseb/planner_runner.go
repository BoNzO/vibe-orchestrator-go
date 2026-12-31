package phaseb

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/ids"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

// newIsolatedPlanner wires architect X to the read-only M2 launcher. The run
// directory (PRD snapshot, prompt, staged schema) is mounted read-only as the
// container workspace; host paths in the message are rewritten to /workspace.
// The plan intent is prepared, checkpointed and authorized so the gateway can
// reserve one bounded grant, then settled with the captured output hash.
func newIsolatedPlanner(c Config, launcher *podmanruntime.OfflineLauncher, db *storage.DB, runDir string) (orchestrator.AgentRunner, error) {
	if c.PlannerAgent != "plan" || c.PlannerModel == "" || c.PlanSchema == "" {
		return nil, errors.New("phaseb: isolated planner incomplete")
	}
	return newIsolatedAgent(c, launcher, db, runDir, podmanruntime.ReadOnlyPlanner, c.PlannerModel)
}

// newIsolatedReviewer wires reviewer R to the same read-only launcher. The
// role label and the prompt distinguish it from X; both use OpenCode's
// read-only plan agent.
func newIsolatedReviewer(c Config, launcher *podmanruntime.OfflineLauncher, db *storage.DB, runDir string) (orchestrator.AgentRunner, error) {
	if c.ReviewerAgent != "plan" || c.ReviewerModel == "" {
		return nil, errors.New("phaseb: isolated reviewer incomplete")
	}
	return newIsolatedAgent(c, launcher, db, runDir, podmanruntime.ReadOnlyReviewer, c.ReviewerModel)
}

func newIsolatedAgent(c Config, launcher *podmanruntime.OfflineLauncher, db *storage.DB, runDir string, role podmanruntime.ReadOnlyRole, model string) (orchestrator.AgentRunner, error) {
	if launcher == nil || db == nil {
		return nil, errors.New("phaseb: isolated agent requires launcher and journal")
	}
	base, err := filepath.EvalSymlinks(runDir)
	if err != nil || base != runDir {
		return nil, errors.New("phaseb: planner run directory unavailable")
	}
	return opencode.FuncRunner(func(ctx context.Context, cfg opencode.RunConfig) (opencode.Outcome, error) {
		var out opencode.Outcome
		intentID, err := ids.New("intent")
		if err != nil {
			return out, err
		}
		workspace, baseline, candidate, err := isolatedPlan(ctx, db, c, role)
		if err != nil {
			return out, err
		}
		if _, err := db.PrepareExecutionIntent(ctx, intentID, c.RunID, workspace); err != nil {
			return out, err
		}
		_, checkpointCommit, err := recordIsolatedCheckpoint(ctx, db, workspace, c.RunID, intentID, baseline)
		if err != nil {
			return out, err
		}
		if _, err := db.AuthorizeExecutionIntent(ctx, intentID, 2); err != nil {
			return out, err
		}
		intent := recovery.Intent{ID: intentID, RunID: c.RunID, Workspace: workspace, Phase: "authorized", Revision: 3}
		cfg.Executable, cfg.WorkDir, cfg.SessionID = "", "", ""
		cfg.Env, cfg.OnStart, cfg.OnActivity = nil, nil, nil
		cfg.Model = model
		// The bind must be the canonical stage path: the retained inventory
		// keys ownership on it, so role snapshots are exported there.
		digest := sha256.Sum256([]byte(intentID))
		stage := filepath.Join(c.Stages, hex.EncodeToString(digest[:]))
		if err := os.MkdirAll(filepath.Dir(stage), 0o700); err != nil {
			return out, err
		}
		var candRef, candCommit string
		if role == podmanruntime.ReadOnlyReviewer {
			cfg.Message, candRef, candCommit, err = reviewStageForCandidate(ctx, c, db, intentID, stage, cfg.Message, candidate, checkpointCommit)
		} else {
			cfg.Message, err = plannerStage(ctx, c, db, intentID, stage, cfg.Message)
		}
		if err != nil {
			return opencode.Outcome{}, err
		}
		cfg.Timeout = c.attemptTimeout()
		cfg.MaxOutputBytes = 8 << 20
		// OpenCode's read-only primary agent is "plan" for both roles; the
		// container role label distinguishes X from R.
		cfg.Agent = "plan"
		out, err = launcher.LaunchReadOnly(ctx, intent, role, stage, cfg)
		if err != nil {
			_ = orchestrator.RecordFailureClass(ctx, db, c.RunID, "", intentID, err)
			if settlementErr := settleAbortedReadOnlyIntent(ctx, db, intentID, c.RunID, "agent launch failed"); settlementErr != nil {
				return opencode.Outcome{}, errors.Join(err, settlementErr)
			}
			return opencode.Outcome{}, err
		}
		// The read-only output is the verified artifact: the controller decodes
		// the role contract before closing, then completes through the same
		// audited result protocol as the worker (settle -> bind -> verify).
		if err := verifyReadOnlyResult(role, cfg.Message, out.Result); err != nil {
			return opencode.Outcome{}, rejectReadOnlyResult(ctx, db, c.RunID, intentID, err)
		}
		if role == podmanruntime.ReadOnlyPlanner {
			// A planner produces no repository change: there is no candidate
			// commit ahead of the checkpoint, so the intent closes aborted and
			// never claims a verified result that Git cannot back.
			if _, err := db.SettleExecutionIntent(ctx, intentID, 3, "authorized", "aborted", out.OutputHash); err != nil {
				return opencode.Outcome{}, err
			}
			return out, nil
		}
		// The reviewer's result is bound to the reviewed candidate commit,
		// which must descend from the checkpoint (verified by discovery).
		if _, err := db.ExpectExecutionEffect(ctx, intentID, "candidate", candRef, checkpointCommit); err != nil {
			return opencode.Outcome{}, err
		}
		if _, err := db.RecordExecutionEffect(ctx, intentID, "candidate", candRef, 1, candCommit); err != nil {
			return opencode.Outcome{}, err
		}
		if _, err := db.SettleExecutionIntent(ctx, intentID, 3, "authorized", "reconciled", out.OutputHash); err != nil {
			return opencode.Outcome{}, err
		}
		result := storage.ExecutionResult{IntentID: intentID, CandidateRef: candRef, CandidateCommit: candCommit, OutputHash: out.OutputHash, Evidence: out.OutputHash}
		if err := db.BindExecutionResult(ctx, result); err != nil {
			return opencode.Outcome{}, err
		}
		if err := db.CompleteVerifiedExecutionResult(ctx, result, 4); err != nil {
			return opencode.Outcome{}, err
		}
		return out, nil
	}), nil
}

// reviewStage materializes the latest candidate commit into a private stage and
// copies the review prompt and staged schema into <stage>/.vibe-review. The
// stage is mounted read-only by the launcher; the message is rewritten so the
// container reads /workspace/.vibe-review instead of host paths.
func reviewStage(ctx context.Context, c Config, db *storage.DB, intentID, stage, message string) (string, string, string, error) {
	cand, err := verification.LatestCandidate(ctx, db, c.RunID)
	if err != nil {
		return "", "", "", fmt.Errorf("phaseb: reviewer candidate unavailable: %w", err)
	}
	return reviewStageForCandidate(ctx, c, db, intentID, stage, message, cand, cand.Baseline)
}

func reviewStageForCandidate(ctx context.Context, c Config, db *storage.DB, intentID, stage, message string, cand verification.Candidate, baseline string) (string, string, string, error) {
	if err := os.MkdirAll(filepath.Dir(stage), 0o700); err != nil {
		return "", "", "", err
	}
	if baseline != cand.Baseline || baseline == "" {
		return "", "", "", errors.New("phaseb: reviewer baseline is not the candidate parent baseline")
	}
	promptPath, err := reviewPathArg(message, "instructions in ")
	if err != nil {
		return "", "", "", err
	}
	schemaPath, err := reviewPathArg(message, "validate against ")
	if err != nil {
		return "", "", "", err
	}
	candidateWorkspace, err := guestToHost(c.Root, cand.Workspace)
	if err != nil {
		return "", "", "", err
	}
	lease, err := workspace.Acquire(candidateWorkspace)
	if err != nil {
		return "", "", "", err
	}
	defer func() { _ = lease.Release() }()
	limits := workspace.BaselineLimits{MaxFiles: 10000, MaxFileBytes: 16 << 20, MaxTotalBytes: 256 << 20}
	if _, err := db.ExpectExecutionEffect(ctx, intentID, "staging", stage, baseline); err != nil {
		return "", "", "", err
	}
	if _, err := workspace.ExportBaseline(ctx, lease, cand.Commit, stage, limits); err != nil {
		return "", "", "", err
	}
	if _, err := db.RecordExecutionEffect(ctx, intentID, "staging", stage, 1, baseline); err != nil {
		return "", "", "", err
	}
	trusted := filepath.Join(stage, ".vibe-review")
	if err := os.Mkdir(trusted, 0o700); err != nil {
		return "", "", "", err
	}
	// The guest receives a stable instruction filename. The host retains the
	// attempt and reviewer identity in the original prompt path and journal.
	guestPrompt := "instructions.md"
	if filepath.Base(schemaPath) == guestPrompt {
		return "", "", "", fmt.Errorf("review: schema collides with instruction path")
	}
	if err := copyTrusted(promptPath, filepath.Join(trusted, guestPrompt)); err != nil {
		return "", "", "", err
	}
	if err := copyTrusted(schemaPath, filepath.Join(trusted, filepath.Base(schemaPath))); err != nil {
		return "", "", "", err
	}
	rewritten := strings.ReplaceAll(message, schemaPath, "/workspace/.vibe-review/"+filepath.Base(schemaPath))
	rewritten = strings.ReplaceAll(rewritten, promptPath, "/workspace/.vibe-review/"+guestPrompt)
	if c.SyntheticVariant == syntheticTrialV1 {
		rewritten, err = trialReviewMessage(promptPath, rewritten)
		if err != nil {
			return "", "", "", err
		}
	}
	return rewritten, cand.Ref, cand.Commit, nil
}

// plannerStage exports the baseline snapshot and the prompt into the canonical
// stage so the planner reads the same paths the inventory will attest.
func plannerStage(ctx context.Context, c Config, db *storage.DB, intentID, stage, message string) (string, error) {
	if err := os.MkdirAll(filepath.Dir(stage), 0o700); err != nil {
		return "", err
	}
	if _, err := reviewPathArg(message, "instructions in "); err != nil {
		return "", err
	}
	lease, err := workspace.Acquire(c.Source)
	if err != nil {
		return "", err
	}
	limits := workspace.BaselineLimits{MaxFiles: 10000, MaxFileBytes: 16 << 20, MaxTotalBytes: 256 << 20}
	if _, err := db.ExpectExecutionEffect(ctx, intentID, "staging", stage, c.Baseline); err != nil {
		_ = lease.Release()
		return "", err
	}
	const outlineSchema = "schema.plan-outline.schema.json"
	compact := message == orchestrator.PromptMessage(filepath.Join(c.runDir(), orchestrator.CompactOutlinePrompt), filepath.Join(c.runDir(), outlineSchema))
	if compact {
		err = workspace.ExportBaselineIndex(ctx, lease, c.Baseline, stage, limits)
	} else {
		_, err = workspace.ExportBaseline(ctx, lease, c.Baseline, stage, limits)
	}
	releaseErr := lease.Release()
	if err != nil {
		return "", err
	}
	if releaseErr != nil {
		return "", releaseErr
	}
	if _, err := db.RecordExecutionEffect(ctx, intentID, "staging", stage, 1, c.Baseline); err != nil {
		return "", err
	}
	// The planner prompt, PRD snapshot and schema are run artifacts outside the
	// source baseline. Stage a private copy inside the read-only workspace and
	// rewrite every host run-directory path so the isolated agent never asks
	// for an external host directory.
	runDest := filepath.Join(stage, ".vibe-run")
	if compact {
		err = copyOutlineInputs(c.runDir(), runDest, outlineSchema)
	} else {
		err = copyRunArtifacts(c.runDir(), runDest)
	}
	if err != nil {
		return "", err
	}
	return strings.ReplaceAll(message, c.runDir(), "/workspace/.vibe-run"), nil
}

// Never copy execution-repo or previous prompts into an index-only retry.
func copyOutlineInputs(source, dest, schema string) error {
	if err := os.MkdirAll(filepath.Join(dest, "prompts"), 0700); err != nil {
		return err
	}
	for _, rel := range []string{orchestrator.CompactOutlinePrompt, "prd.md", schema} {
		path := filepath.Join(source, rel)
		if st, err := os.Lstat(path); err != nil || !st.Mode().IsRegular() || st.Size() > 64<<10 {
			return errors.New("phaseb: invalid compact outline input")
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		raw = bytes.ReplaceAll(raw, []byte(source), []byte("/workspace/.vibe-run"))
		if err := os.WriteFile(filepath.Join(dest, rel), raw, 0600); err != nil {
			return err
		}
	}
	return nil
}

func copyRunArtifacts(source, dest string) error {
	return filepath.WalkDir(source, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(source, p)
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dest, rel), 0o700)
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("phaseb: nonregular run artifact %s", rel)
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		raw = bytes.ReplaceAll(raw, []byte(source), []byte("/workspace/.vibe-run"))
		return os.WriteFile(filepath.Join(dest, rel), raw, 0o600)
	})
}

// reviewPathArg extracts the absolute path that follows marker in a prompt
// message and stops at the sentence terminator.
func reviewPathArg(message, marker string) (string, error) {
	i := strings.Index(message, marker)
	if i < 0 {
		return "", errors.New("phaseb: review prompt path missing")
	}
	rest := message[i+len(marker):]
	end := len(rest)
	if k := strings.Index(rest, ". "); k >= 0 {
		end = k
	}
	p := strings.TrimRight(rest[:end], ".")
	if !filepath.IsAbs(p) {
		return "", errors.New("phaseb: review prompt path not absolute")
	}
	return p, nil
}

func copyTrusted(from, to string) error {
	raw, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, raw, 0o600)
}

// recordIsolatedCheckpoint leaves the same durable ledger shape admission
// produces: a journaled git ref plus an expected+observed checkpoint effect
// bound to the recorded commit.
func recordIsolatedCheckpoint(ctx context.Context, db *storage.DB, source, runID, intentID, baseline string) (string, string, error) {
	ref, err := workspace.ExpectedCheckpointRef(runID, intentID)
	if err != nil {
		return "", "", err
	}
	if _, err := db.ExpectExecutionEffect(ctx, intentID, "checkpoint", ref, baseline); err != nil {
		return "", "", err
	}
	lease, err := workspace.Acquire(source)
	if err != nil {
		return "", "", err
	}
	cp, err := workspace.CreateCheckpoint(ctx, lease, runID, intentID, baseline)
	releaseErr := lease.Release()
	if err != nil {
		return "", "", err
	}
	if releaseErr != nil {
		return "", "", releaseErr
	}
	if cp.Ref != ref {
		return "", "", errors.New("phaseb: checkpoint reference mismatch")
	}
	if _, err := db.RecordIntentCheckpoint(ctx, intentID, 1, cp.Ref, cp.Commit); err != nil {
		return "", "", err
	}
	if _, err := db.RecordExecutionEffect(ctx, intentID, "checkpoint", cp.Ref, 1, cp.Commit); err != nil {
		return "", "", err
	}
	return cp.Ref, cp.Commit, nil
}

// Settle an authorized read-only intent aborted and prove the authoritative
// journal state before any caller may consider a retry.
func settleAbortedReadOnlyIntent(ctx context.Context, db *storage.DB, id, runID, evidence string) error {
	if _, err := db.SettleExecutionIntent(context.WithoutCancel(ctx), id, 3, "authorized", "aborted", evidence); err != nil {
		return fmt.Errorf("%w: %v", opencode.ErrExecutionSettlementUncertain, err)
	}
	return confirmSettledAbort(ctx, db, id, runID)
}

func confirmSettledAbort(ctx context.Context, db *storage.DB, id, runID string) error {
	intent, err := db.GetExecutionIntent(ctx, id)
	if err != nil {
		return fmt.Errorf("%w: %v", opencode.ErrExecutionSettlementUncertain, err)
	}
	if intent.ID != id || intent.RunID != runID || intent.Phase != "settled" || intent.Outcome != "aborted" {
		return fmt.Errorf("%w: intent=%s run=%s phase=%s outcome=%s", opencode.ErrExecutionSettlementUncertain, intent.ID, intent.RunID, intent.Phase, intent.Outcome)
	}
	return nil
}

// Never advertise a retryable format error until the prior intent is settled.
func rejectReadOnlyResult(ctx context.Context, db *storage.DB, runID, id string, rejection error) error {
	if settlementErr := settleAbortedReadOnlyIntent(ctx, db, id, runID, "role contract rejected"); settlementErr != nil {
		return errors.Join(rejection, settlementErr)
	}
	return rejection
}

func verifyReadOnlyResult(role podmanruntime.ReadOnlyRole, message string, result opencode.Result) error {
	if role == podmanruntime.ReadOnlyReviewer {
		text, err := result.ReviewText()
		if err != nil {
			return err
		}
		return verifyRoleOutput(role, message, text)
	}
	return verifyRoleOutput(role, message, result.Text())
}

// verifyRoleOutput is the controller-side verification for a read-only intent:
// the planner must return a schema-valid plan and the reviewer a valid review.
func verifyRoleOutput(role podmanruntime.ReadOnlyRole, message, output string) error {
	switch role {
	case podmanruntime.ReadOnlyPlanner:
		schema, err := reviewPathArg(message, "The JSON must validate against ")
		if err != nil {
			return err
		}
		name := filepath.Base(schema)
		switch name {
		case "schema.plan.schema.json", "plan.schema.json":
			_, err = contracts.DecodePlan([]byte(output))
		case "schema.plan-outline.schema.json":
			_, err = contracts.DecodePlanOutline([]byte(output))
		case "schema.plan-detail-slots.schema.json":
			_, err = contracts.DecodePlanDetailSlots([]byte(output))
		case "schema.plan-details.schema.json":
			_, err = contracts.DecodePlanTaskDetails([]byte(output))
		default:
			return errors.New("phaseb: unknown planner schema")
		}
		if err != nil {
			return fmt.Errorf("phaseb: planner contract rejected: %s: %w", name, err)
		}
	case podmanruntime.ReadOnlyReviewer:
		if _, err := orchestrator.DecodeReviewAnswer(output); err != nil {
			return fmt.Errorf("phaseb: reviewer output is not a valid review: %w", err)
		}
	default:
		return errors.New("phaseb: unsupported read-only role")
	}
	return nil
}

// isolatedPlan is where the agent's intent lives and which durable baseline
// its checkpoint must pin. A reviewer judges the latest candidate in the
// workspace that holds it; its intent baseline is that candidate's recorded
// parent baseline, not the run's initial baseline, so a second attempt's
// candidate commit is bound to the correct parent in the journal. The planner
// works on the fixture source at the run baseline.
func isolatedPlan(ctx context.Context, db *storage.DB, c Config, role podmanruntime.ReadOnlyRole) (string, string, verification.Candidate, error) {
	if role != podmanruntime.ReadOnlyReviewer {
		return c.Source, c.Baseline, verification.Candidate{}, nil
	}
	cand, err := verification.LatestCandidate(ctx, db, c.RunID)
	if err != nil {
		return "", "", verification.Candidate{}, err
	}
	workspace, err := guestToHost(c.Root, cand.Workspace)
	return workspace, cand.Baseline, cand, err
}

// isolatedWorkspace is where the agent's intent lives. A reviewer judges the
// candidate in the workspace that holds it (the isolated execution repo); the
// planner works on the fixture source.
func isolatedWorkspace(ctx context.Context, db *storage.DB, c Config, role podmanruntime.ReadOnlyRole) (string, error) {
	workspace, _, _, err := isolatedPlan(ctx, db, c, role)
	return workspace, err
}
