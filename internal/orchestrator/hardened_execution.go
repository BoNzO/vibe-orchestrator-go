package orchestrator

import (
	"context"
	"fmt"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gates"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

func offlineSchedulerReview(ctx context.Context, db *storage.DB, journal LoopJournal, runner AgentRunner, cfg LoopConfig, hardened bool, taskID, attemptID string, out *LoopResult) (bool, error) {
	if !hardened {
		return stopOfflineReview(out)
	}
	if err := journal.VerifyTask(ctx, cfg, taskID, attemptID); err != nil {
		return false, err
	}
	return reviewStep(ctx, db, journal, runner, cfg, taskID, attemptID, out)
}

func hardenedDeps(cfg LoopConfig) (verification.Runtime, string, error) {
	if cfg.Offline == nil || cfg.Offline.Runtime == nil || cfg.Offline.ProtectedRoot == "" || len(cfg.Offline.DependencyPaths) == 0 || cfg.Offline.Authority == nil {
		return nil, "", fmt.Errorf("orchestrator: hardened run requires an admitted runtime, protected root, dependency inputs and host authority")
	}
	if err := cfg.Offline.Authority.ValidateGuest(cfg.Offline.Guest); err != nil {
		return nil, "", fmt.Errorf("orchestrator: guest authority rejected: %w", err)
	}
	return cfg.Offline.Runtime, cfg.Offline.ProtectedRoot, nil
}

func verifyHardenedTask(ctx context.Context, db *storage.DB, cfg LoopConfig, taskID, attemptID string) error {
	runtime, protectedRoot, err := hardenedDeps(cfg)
	if err != nil {
		return err
	}
	criteria, err := verification.LatestCriteria(ctx, db, cfg.RunID)
	if err != nil {
		return err
	}
	policy, err := verification.LatestPolicy(ctx, db, cfg.RunID)
	if err != nil {
		return err
	}
	candidate, err := verification.LatestCandidate(ctx, db, cfg.RunID)
	if err != nil {
		return err
	}
	candidate.Workspace, err = verificationWorkspace(cfg, candidate.Workspace)
	if err != nil {
		return err
	}
	dependency, err := verification.DependencyIdentityAtCommit(candidate.Workspace, candidate.Commit, cfg.Offline.DependencyPaths)
	if err != nil {
		return err
	}
	protectedHash, err := verification.ProtectedIdentity(protectedRoot, policy.Policy.ProtectedPaths)
	if err != nil {
		return err
	}
	adm, err := verification.AdmitVerification(ctx, db, verification.AdmitRequest{
		RunID: cfg.RunID, Scope: verification.ScopeTask, TaskID: taskID, AttemptID: attemptID,
		CandidateCommit: candidate.Commit, BaselineCommit: candidate.Baseline,
		RuntimeIdentity: runtime.Identity(), DependencyIdentity: dependency, ProtectedTestsHash: protectedHash,
	})
	if err != nil {
		return err
	}
	runner := verification.Runner{Runtime: runtime, Admit: func(ctx context.Context) error {
		return verification.AdmitDomain(ctx, db, cfg.RunID)
	}}
	manifest, err := runner.Run(ctx, verification.VerifyRequest{
		RunID: cfg.RunID, TaskID: taskID, AttemptID: attemptID,
		Workspace: candidate.Workspace, ProtectedRoot: protectedRoot,
		CandidateRef: candidate.Ref, CandidateCommit: candidate.Commit, BaselineCommit: candidate.Baseline,
		Criteria: criteria, Policy: policy, Admission: adm,
	})
	if err != nil {
		return err
	}
	saved, err := verification.SaveManifest(ctx, db, manifest)
	if err != nil {
		return err
	}
	checks := map[string]verification.Check{}
	for _, check := range policy.Policy.Checks {
		checks[check.ID] = check
	}
	for _, result := range saved.Results {
		check, ok := checks[result.ID]
		if !ok {
			return fmt.Errorf("orchestrator: gate result %q has no policy check", result.ID)
		}
		if err := db.CreateGateResult(ctx, db, storage.GateResult{
			ID: "trusted-" + saved.ID + "-" + result.ID, RunID: cfg.RunID, TaskID: taskID, AttemptID: attemptID,
			CommandJSON: gates.CommandJSON(check.Command), ExitCode: result.ExitCode,
			OutputHash: result.OutputHash, OutputExcerpt: result.OutputExcerpt, Passed: result.Passed,
		}); err != nil {
			return err
		}
	}
	_, err = verification.RecordAttestation(ctx, db, cfg.RunID, protectedHash, dependency, runtime.Identity())
	return err
}

func verifyHardenedRunScope(ctx context.Context, db *storage.DB, cfg LoopConfig) error {
	run, err := db.GetRun(ctx, db, cfg.RunID)
	if err != nil {
		return err
	}
	if !run.Hardened {
		return nil
	}
	runtime, protectedRoot, err := hardenedDeps(cfg)
	if err != nil {
		return err
	}
	criteria, err := verification.LatestCriteria(ctx, db, cfg.RunID)
	if err != nil {
		return err
	}
	policy, err := verification.LatestPolicy(ctx, db, cfg.RunID)
	if err != nil {
		return err
	}
	candidate, err := verification.LatestCandidate(ctx, db, cfg.RunID)
	if err != nil {
		return err
	}
	head, err := db.IntegratedHead(ctx, db, cfg.RunID)
	if err != nil {
		return fmt.Errorf("orchestrator: integrated head unavailable: %w", err)
	}
	if head.Commit != candidate.Commit {
		return fmt.Errorf("orchestrator: latest candidate %s is not the authorized integrated head %s", candidate.Commit, head.Commit)
	}
	candidate.Workspace, err = verificationWorkspace(cfg, candidate.Workspace)
	if err != nil {
		return err
	}
	dependency, err := verification.DependencyIdentityAtCommit(candidate.Workspace, candidate.Commit, cfg.Offline.DependencyPaths)
	if err != nil {
		return err
	}
	protectedHash, err := verification.ProtectedIdentity(protectedRoot, policy.Policy.ProtectedPaths)
	if err != nil {
		return err
	}
	adm, err := verification.AdmitVerification(ctx, db, verification.AdmitRequest{
		RunID: cfg.RunID, Scope: verification.ScopeRun,
		CandidateCommit: candidate.Commit, BaselineCommit: candidate.Baseline,
		RuntimeIdentity: runtime.Identity(), DependencyIdentity: dependency, ProtectedTestsHash: protectedHash,
	})
	if err != nil {
		return err
	}
	runner := verification.Runner{Runtime: runtime, Admit: func(ctx context.Context) error {
		return verification.AdmitDomain(ctx, db, cfg.RunID)
	}}
	manifest, err := runner.Run(ctx, verification.VerifyRequest{
		RunID: cfg.RunID, Workspace: candidate.Workspace, ProtectedRoot: protectedRoot,
		CandidateRef: candidate.Ref, CandidateCommit: candidate.Commit, BaselineCommit: candidate.Baseline,
		Criteria: criteria, Policy: policy, Admission: adm,
	})
	if err != nil {
		return err
	}
	saved, err := verification.SaveManifest(ctx, db, manifest)
	if err != nil {
		return err
	}
	if _, err := verification.RecordAttestation(ctx, db, cfg.RunID, protectedHash, dependency, runtime.Identity()); err != nil {
		return err
	}
	if saved.Status != verification.StatusPassed {
		return fmt.Errorf("%w: %s", verification.ErrChecksFailed, manifestFinding(saved))
	}
	return nil
}

// manifestFinding renders the failed checks of a verification manifest as a
// bounded, already-redacted finding for the repair prompt.
func manifestFinding(m verification.Manifest) string {
	var parts []string
	for _, result := range m.Results {
		if result.Passed {
			continue
		}
		line := fmt.Sprintf("%s failed (exit %d)", result.ID, result.ExitCode)
		if excerpt := strings.TrimSpace(result.OutputExcerpt); excerpt != "" {
			line += ":\n" + excerpt
		}
		parts = append(parts, line)
	}
	if len(parts) == 0 {
		return "run-scope verification failed with no failed check detail"
	}
	return strings.Join(parts, "\n")
}

func verificationWorkspace(cfg LoopConfig, logical string) (string, error) {
	if cfg.Offline != nil && cfg.Offline.WorkspacePath != nil {
		return cfg.Offline.WorkspacePath(logical)
	}
	return logical, nil
}
