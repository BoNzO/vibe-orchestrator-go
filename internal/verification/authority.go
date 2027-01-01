package verification

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/ids"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// crashHook is nil in production; internal crash tests set it to exercise a
// real process kill at a deterministic seam.
var crashHook func(string)

// admissionCrashHook is nil in production; crash tests kill a child at the
// admission commit seam.
var admissionCrashHook func(string)

// Admission is the trusted attestation that a verification run was admitted
// with specific material identities. It is the only source of those identities
// for hardened approval; manifest self-claims are never trusted alone.
type Admission struct {
	ID                 string `json:"id"`
	RunID              string `json:"run_id"`
	Scope              string `json:"scope"`
	TaskID             string `json:"task_id"`
	AttemptID          string `json:"attempt_id"`
	CandidateCommit    string `json:"candidate_commit"`
	BaselineCommit     string `json:"baseline_commit"`
	RuntimeIdentity    string `json:"runtime_identity"`
	DependencyIdentity string `json:"dependency_identity"`
	ProtectedTestsHash string `json:"protected_tests_hash"`
	State              string `json:"state"`
	CreatedAt          string `json:"created_at"`
	CompletedAt        string `json:"completed_at"`
}

// Attestation records the independently recomputed current identities. It is
// written by the owner CLI and must match the trusted policy; it is never
// inferred from a previous admission.
type Attestation struct {
	ID                 string `json:"id"`
	RunID              string `json:"run_id"`
	ProtectedTestsHash string `json:"protected_tests_hash"`
	DependencyIdentity string `json:"dependency_identity"`
	RuntimeIdentity    string `json:"runtime_identity"`
	CreatedAt          string `json:"created_at"`
}

// AdmitRequest describes one verification admission.
type AdmitRequest struct {
	RunID              string
	Scope              string
	TaskID             string
	AttemptID          string
	CandidateCommit    string
	BaselineCommit     string
	RuntimeIdentity    string
	DependencyIdentity string
	ProtectedTestsHash string
}

func hex64(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, r := range s {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

func validateAdmit(req AdmitRequest) error {
	if req.RunID == "" || !ValidCommit(req.CandidateCommit) || !ValidCommit(req.BaselineCommit) {
		return fmt.Errorf("verification: admission needs a run and valid commits")
	}
	if req.Scope != ScopeTask && req.Scope != ScopeRun {
		return fmt.Errorf("verification: invalid admission scope %q", req.Scope)
	}
	if req.Scope == ScopeTask && (req.TaskID == "" || req.AttemptID == "") {
		return fmt.Errorf("verification: task admission needs task and attempt")
	}
	if req.Scope == ScopeRun && (req.TaskID != "" || req.AttemptID != "") {
		return fmt.Errorf("verification: run admission must not bind a task")
	}
	if strings.TrimSpace(req.RuntimeIdentity) == "" || strings.TrimSpace(req.DependencyIdentity) == "" || !hex64(req.ProtectedTestsHash) {
		return fmt.Errorf("verification: admission needs attested runtime, dependency and protected-test identities")
	}
	return nil
}

// RecordAttestation stores the current identities. They must match the trusted
// policy; a change in protected tests, runtime or dependencies makes an old
// manifest inapplicable and the CLI refuses this attestation.
func RecordAttestation(ctx context.Context, db *storage.DB, runID, protectedHash, dependency, runtime string) (Attestation, error) {
	if !hex64(protectedHash) || strings.TrimSpace(dependency) == "" || strings.TrimSpace(runtime) == "" {
		return Attestation{}, fmt.Errorf("verification: attestation needs protected, dependency and runtime identities")
	}
	policy, err := LatestPolicy(ctx, db, runID)
	if err != nil {
		return Attestation{}, err
	}
	if policy.Policy.ProtectedTestsHash != protectedHash || policy.Policy.DependencyIdentity != dependency || policy.Policy.RuntimeIdentity != runtime {
		return Attestation{}, fmt.Errorf("%w: current identities differ from the trusted policy", ErrNotApplicable)
	}
	id, err := ids.New("vatt")
	if err != nil {
		return Attestation{}, err
	}
	var out Attestation
	err = db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if _, err := conn.ExecContext(ctx,
			`INSERT INTO verification_attestations(id, run_id, protected_tests_hash, dependency_identity, runtime_identity, created_at)
			 VALUES(?, ?, ?, ?, ?, ?)`, id, runID, protectedHash, dependency, runtime, now(db)); err != nil {
			return err
		}
		var err error
		out, err = attestationConn(ctx, conn, id)
		return err
	})
	return out, err
}

func attestationConn(ctx context.Context, conn storage.Conn, id string) (Attestation, error) {
	var a Attestation
	err := conn.QueryRowContext(ctx,
		`SELECT id, run_id, protected_tests_hash, dependency_identity, runtime_identity, created_at
		 FROM verification_attestations WHERE id=?`, id).
		Scan(&a.ID, &a.RunID, &a.ProtectedTestsHash, &a.DependencyIdentity, &a.RuntimeIdentity, &a.CreatedAt)
	return a, err
}

func latestAttestationConn(ctx context.Context, conn storage.Conn, runID string) (Attestation, error) {
	var a Attestation
	err := conn.QueryRowContext(ctx,
		`SELECT id, run_id, protected_tests_hash, dependency_identity, runtime_identity, created_at
		 FROM verification_attestations WHERE run_id=? ORDER BY created_at DESC, rowid DESC LIMIT 1`, runID).
		Scan(&a.ID, &a.RunID, &a.ProtectedTestsHash, &a.DependencyIdentity, &a.RuntimeIdentity, &a.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return a, ErrNoManifest
	}
	return a, err
}

// AdmitVerification records the trusted admission. Quarantine is checked both
// before and inside the transaction; no admission can bypass it.
func AdmitVerification(ctx context.Context, db *storage.DB, req AdmitRequest) (Admission, error) {
	if err := validateAdmit(req); err != nil {
		return Admission{}, err
	}
	if err := AdmitDomain(ctx, db, req.RunID); err != nil {
		return Admission{}, err
	}
	policy, policyErr := LatestPolicy(ctx, db, req.RunID)
	if policyErr != nil && !errors.Is(policyErr, ErrNoPolicy) {
		return Admission{}, policyErr
	}
	if policyErr == nil {
		if policy.Policy.ProtectedTestsHash != req.ProtectedTestsHash ||
			policy.Policy.RuntimeIdentity != req.RuntimeIdentity ||
			policy.Policy.DependencyIdentity != req.DependencyIdentity {
			return Admission{}, fmt.Errorf("%w: admission identities do not match the trusted policy", ErrNotApplicable)
		}
	}
	id, err := ids.New("vadm")
	if err != nil {
		return Admission{}, err
	}
	var out Admission
	err = db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := quarantinedConn(ctx, conn, req.RunID); err != nil {
			return err
		}
		if admissionCrashHook != nil {
			admissionCrashHook("admission_before_commit")
		}
		if _, err := conn.ExecContext(ctx,
			`INSERT INTO verification_admissions(id, run_id, scope, task_id, attempt_id, candidate_commit, baseline_commit, runtime_identity, dependency_identity, protected_tests_hash, state, created_at)
			 VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'admitted', ?)`,
			id, req.RunID, req.Scope, req.TaskID, req.AttemptID, req.CandidateCommit, req.BaselineCommit,
			req.RuntimeIdentity, req.DependencyIdentity, req.ProtectedTestsHash, now(db)); err != nil {
			return err
		}
		var err error
		out, err = admissionConn(ctx, conn, id)
		return err
	})
	if err != nil {
		return Admission{}, err
	}
	if admissionCrashHook != nil {
		admissionCrashHook("admission_after_commit")
	}
	return out, nil
}

func admissionConn(ctx context.Context, conn storage.Conn, id string) (Admission, error) {
	var a Admission
	err := conn.QueryRowContext(ctx,
		`SELECT id, run_id, scope, task_id, attempt_id, candidate_commit, baseline_commit,
		        runtime_identity, dependency_identity, protected_tests_hash, state, created_at, completed_at
		 FROM verification_admissions WHERE id=?`, id).
		Scan(&a.ID, &a.RunID, &a.Scope, &a.TaskID, &a.AttemptID, &a.CandidateCommit, &a.BaselineCommit,
			&a.RuntimeIdentity, &a.DependencyIdentity, &a.ProtectedTestsHash, &a.State, &a.CreatedAt, &a.CompletedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return a, ErrNoManifest
	}
	return a, err
}

// Admission reads one admission for the dashboard.
func AdmissionByID(ctx context.Context, db *storage.DB, id string) (Admission, error) {
	return admissionConn(ctx, db, id)
}

func latestPolicyConn(ctx context.Context, conn storage.Conn, runID string) (PolicyVersion, error) {
	return scanPolicy(conn.QueryRowContext(ctx,
		`SELECT version, policy_json, policy_hash FROM verification_policies
		 WHERE run_id=? ORDER BY version DESC LIMIT 1`, runID))
}

func policyByVersionConn(ctx context.Context, conn storage.Conn, runID string, version int) (PolicyVersion, error) {
	return scanPolicy(conn.QueryRowContext(ctx,
		`SELECT version, policy_json, policy_hash FROM verification_policies
		 WHERE run_id=? AND version=?`, runID, version))
}

func latestCriteriaConn(ctx context.Context, conn storage.Conn, runID string) (CriteriaVersion, error) {
	return scanCriteria(conn.QueryRowContext(ctx,
		`SELECT version, criteria_json, criteria_hash FROM verification_criteria
		 WHERE run_id=? ORDER BY version DESC LIMIT 1`, runID))
}

func criteriaByVersionConn(ctx context.Context, conn storage.Conn, runID string, version int) (CriteriaVersion, error) {
	return scanCriteria(conn.QueryRowContext(ctx,
		`SELECT version, criteria_json, criteria_hash FROM verification_criteria
		 WHERE run_id=? AND version=?`, runID, version))
}

func manifestForAttemptConn(ctx context.Context, conn storage.Conn, runID, attemptID string) (Manifest, error) {
	return scanManifest(conn.QueryRowContext(ctx,
		`SELECT manifest_json FROM verification_manifests
		 WHERE run_id=? AND attempt_id=? ORDER BY created_at DESC, rowid DESC LIMIT 1`, runID, attemptID))
}

func latestAdmissionForAttemptConn(ctx context.Context, conn storage.Conn, runID, taskID, attemptID string) (Admission, error) {
	var a Admission
	err := conn.QueryRowContext(ctx,
		`SELECT id, run_id, scope, task_id, attempt_id, candidate_commit, baseline_commit,
		        runtime_identity, dependency_identity, protected_tests_hash, state, created_at, completed_at
		 FROM verification_admissions
		 WHERE run_id=? AND task_id=? AND attempt_id=? AND scope='task'
		 ORDER BY created_at DESC, rowid DESC LIMIT 1`, runID, taskID, attemptID).
		Scan(&a.ID, &a.RunID, &a.Scope, &a.TaskID, &a.AttemptID, &a.CandidateCommit, &a.BaselineCommit,
			&a.RuntimeIdentity, &a.DependencyIdentity, &a.ProtectedTestsHash, &a.State, &a.CreatedAt, &a.CompletedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return a, ErrNoManifest
	}
	return a, err
}

func latestRunAdmissionConn(ctx context.Context, conn storage.Conn, runID string) (Admission, error) {
	var a Admission
	err := conn.QueryRowContext(ctx,
		`SELECT id, run_id, scope, task_id, attempt_id, candidate_commit, baseline_commit,
		        runtime_identity, dependency_identity, protected_tests_hash, state, created_at, completed_at
		 FROM verification_admissions
		 WHERE run_id=? AND scope='run' ORDER BY created_at DESC, rowid DESC LIMIT 1`, runID).
		Scan(&a.ID, &a.RunID, &a.Scope, &a.TaskID, &a.AttemptID, &a.CandidateCommit, &a.BaselineCommit,
			&a.RuntimeIdentity, &a.DependencyIdentity, &a.ProtectedTestsHash, &a.State, &a.CreatedAt, &a.CompletedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return a, ErrNoManifest
	}
	return a, err
}

func latestRunManifestConn(ctx context.Context, conn storage.Conn, runID string) (Manifest, error) {
	return scanManifest(conn.QueryRowContext(ctx,
		`SELECT manifest_json FROM verification_manifests
		 WHERE run_id=? AND scope=? ORDER BY created_at DESC, rowid DESC LIMIT 1`, runID, ScopeRun))
}

func latestTaskManifestConn(ctx context.Context, conn storage.Conn, runID, taskID string) (Manifest, error) {
	return scanManifest(conn.QueryRowContext(ctx,
		`SELECT manifest_json FROM verification_manifests
		 WHERE run_id=? AND task_id=? AND scope=? ORDER BY created_at DESC, rowid DESC LIMIT 1`, runID, taskID, ScopeTask))
}

func candidateConn(ctx context.Context, conn storage.Conn, runID string) (Candidate, error) {
	var c Candidate
	err := conn.QueryRowContext(ctx,
		`SELECT i.id, i.workspace, r.candidate_ref, r.candidate_commit, i.checkpoint_commit, r.evidence, r.created_at
		 FROM execution_results r JOIN execution_intents i ON i.id=r.intent_id
		 WHERE i.run_id=? ORDER BY r.created_at DESC, r.rowid DESC LIMIT 1`, runID).
		Scan(&c.IntentID, &c.Workspace, &c.Ref, &c.Commit, &c.Baseline, &c.Evidence, &c.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return c, ErrNoCandidate
	}
	return c, err
}

func quarantinedConn(ctx context.Context, conn storage.Conn, runID string) error {
	if err := pendingRuntimeEffects(ctx, conn); err != nil {
		return err
	}
	var domain int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM execution_domain_incidents WHERE status='open'`).Scan(&domain); err != nil {
		return err
	}
	if domain > 0 {
		return ErrQuarantined
	}
	var open int
	if err := conn.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM execution_incidents WHERE status='open'
		 AND intent_id IN (SELECT id FROM execution_intents WHERE run_id=?)`, runID).Scan(&open); err != nil {
		return err
	}
	if open > 0 {
		return ErrQuarantined
	}
	return nil
}

// SaveManifest publishes evidence only for an admitted verification whose
// material identities match. It recomputes the result set against the trusted
// policy, forces the timestamp, and closes the admission atomically.
func SaveManifest(ctx context.Context, db *storage.DB, m Manifest) (Manifest, error) {
	if m.ID == "" {
		id, err := ids.New("vman")
		if err != nil {
			return Manifest{}, err
		}
		m.ID = id
	}
	if m.RunID == "" || m.AdmissionID == "" || !ValidCommit(m.CandidateCommit) || !ValidCommit(m.BaselineCommit) {
		return Manifest{}, fmt.Errorf("verification: manifest needs run, admission and valid commits")
	}
	if m.Scope != ScopeTask && m.Scope != ScopeRun {
		return Manifest{}, fmt.Errorf("verification: invalid manifest scope")
	}
	var saved Manifest
	err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		adm, err := admissionConn(ctx, conn, m.AdmissionID)
		if err != nil {
			return fmt.Errorf("verification: admission: %w", err)
		}
		if adm.State != "admitted" {
			return fmt.Errorf("verification: admission %s is %s", adm.ID, adm.State)
		}
		if adm.RunID != m.RunID || adm.Scope != m.Scope || adm.TaskID != m.TaskID || adm.AttemptID != m.AttemptID ||
			adm.CandidateCommit != m.CandidateCommit || adm.BaselineCommit != m.BaselineCommit ||
			adm.RuntimeIdentity != m.RuntimeIdentity || adm.DependencyIdentity != m.DependencyIdentity ||
			adm.ProtectedTestsHash != m.ProtectedTestsHash {
			return fmt.Errorf("verification: manifest identities do not match the admitted verification")
		}
		if adm.RuntimeIdentity == "" || adm.DependencyIdentity == "" || !hex64(adm.ProtectedTestsHash) {
			return fmt.Errorf("verification: admitted identities are incomplete")
		}
		if m.Scope == ScopeTask {
			var attemptRun, attemptTask string
			if err := conn.QueryRowContext(ctx, `SELECT run_id, task_id FROM attempts WHERE id=?`, m.AttemptID).Scan(&attemptRun, &attemptTask); err != nil {
				return fmt.Errorf("verification: task attempt not found: %w", err)
			}
			if attemptRun != m.RunID || attemptTask != m.TaskID {
				return fmt.Errorf("verification: attempt belongs to another run/task")
			}
			var boundCandidate string
			err := conn.QueryRowContext(ctx, `SELECT candidate_commit FROM execution_results WHERE attempt_id=? ORDER BY rowid DESC LIMIT 1`, m.AttemptID).Scan(&boundCandidate)
			if err != nil {
				return fmt.Errorf("verification: no durable candidate for the attempt: %w", err)
			}
			if boundCandidate != m.CandidateCommit {
				return fmt.Errorf("verification: candidate does not match the durable attempt result")
			}
		}
		policy, err := policyByVersionConn(ctx, conn, m.RunID, m.PolicyVersion)
		if err != nil {
			return err
		}
		if policy.Hash != m.PolicyHash {
			return fmt.Errorf("verification: policy hash mismatch")
		}
		criteria, err := criteriaByVersionConn(ctx, conn, m.RunID, m.CriteriaVersion)
		if err != nil {
			return err
		}
		if criteria.Hash != m.CriteriaHash {
			return fmt.Errorf("verification: criteria hash mismatch")
		}
		expectedStatus, err := validateResults(policy.Policy, m.Results, m.Scope)
		if err != nil {
			return err
		}
		if m.Status != expectedStatus {
			return fmt.Errorf("verification: status %q is incompatible with the mandatory results", m.Status)
		}
		if err := quarantinedConn(ctx, conn, m.RunID); err != nil {
			return err
		}
		if err := verifyRuntimeEffects(ctx, conn, adm, len(m.Results)); err != nil {
			return err
		}
		m.CreatedAt = now(db)
		hashed, err := m.WithHashes()
		if err != nil {
			return err
		}
		m = hashed
		if crashHook != nil {
			crashHook("manifest_before_commit")
		}
		res, err := conn.ExecContext(ctx,
			`UPDATE verification_admissions SET state='completed', completed_at=? WHERE id=? AND state='admitted'`,
			m.CreatedAt, m.AdmissionID)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n != 1 {
			return fmt.Errorf("verification: admission was already consumed")
		}
		body, err := jsonBytes(m)
		if err != nil {
			return err
		}
		if _, err := conn.ExecContext(ctx,
			`INSERT INTO verification_manifests(id, run_id, task_id, attempt_id, candidate_commit, status, scope, admission_id, manifest_json, created_at)
			 VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			m.ID, m.RunID, m.TaskID, m.AttemptID, m.CandidateCommit, m.Status, m.Scope, m.AdmissionID, string(body), m.CreatedAt); err != nil {
			return fmt.Errorf("verification: save manifest: %w", err)
		}
		saved = m
		return nil
	})
	if err != nil {
		return Manifest{}, err
	}
	if crashHook != nil {
		crashHook("manifest_after_commit")
	}
	return saved, nil
}

func jsonBytes(v any) ([]byte, error) {
	return json.Marshal(v)
}

func validateResults(p Policy, results []CheckResult, scope string) (string, error) {
	checks := map[string]Check{}
	for _, c := range ChecksForScope(p, scope) {
		checks[c.ID] = c
	}
	bindingsByCheck := map[string]map[string]FunctionalBinding{}
	for _, b := range p.FunctionalBindings {
		if bindingsByCheck[b.CheckID] == nil {
			bindingsByCheck[b.CheckID] = map[string]FunctionalBinding{}
		}
		bindingsByCheck[b.CheckID][b.RequirementID] = b
	}
	seen := map[string]bool{}
	failedMandatory := false
	for _, r := range results {
		c, ok := checks[r.ID]
		if !ok {
			return "", fmt.Errorf("verification: result %q is not a policy check", r.ID)
		}
		if seen[r.ID] {
			return "", fmt.Errorf("verification: duplicate result %q", r.ID)
		}
		seen[r.ID] = true
		if r.CommandHash != commandHash(c.Command) {
			return "", fmt.Errorf("verification: command hash mismatch for %q", r.ID)
		}
		if r.Passed != (r.ExitCode == 0 && !r.TimedOut) {
			return "", fmt.Errorf("verification: result %q is internally inconsistent", r.ID)
		}
		bound := bindingsByCheck[r.ID]
		observedByRequirement := map[string]FunctionalEvidence{}
		for _, e := range r.FunctionalEvidence {
			b, ok := bound[e.RequirementID]
			if !ok || e.TestFile != b.TestFile || e.TestName != b.TestName {
				return "", fmt.Errorf("verification: functional evidence on %q is not authorized by the policy", r.ID)
			}
			if _, duplicate := observedByRequirement[e.RequirementID]; duplicate {
				return "", fmt.Errorf("verification: duplicate functional evidence on %q", r.ID)
			}
			observedByRequirement[e.RequirementID] = e
			if e.Passed && (!e.Observed || !r.Passed) {
				return "", fmt.Errorf("verification: functional evidence on %q is inconsistent", r.ID)
			}
		}
		for requirementID := range bound {
			if _, present := observedByRequirement[requirementID]; !present {
				return "", fmt.Errorf("verification: missing functional evidence for %q on %q", requirementID, r.ID)
			}
		}
		if c.Mandatory && !r.Passed {
			failedMandatory = true
		}
	}
	if len(results) != len(checks) {
		return "", fmt.Errorf("verification: result set does not match the policy checks")
	}
	if failedMandatory {
		return StatusFailed, nil
	}
	return StatusPassed, nil
}

// ApprovalCheck reports whether task approval is gated by verification.
type ApprovalCheck struct {
	Enforced bool
	Manifest Manifest
}

// CheckTaskApprovalTx performs the full verification check on the caller's
// transaction connection so the identities that authorize the transition are
// the same ones read at commit time.
func CheckTaskApprovalTx(ctx context.Context, db *storage.DB, conn storage.Conn, taskID, attemptID string) (ApprovalCheck, error) {
	task, err := db.GetTask(ctx, conn, taskID)
	if err != nil {
		return ApprovalCheck{}, err
	}
	run, err := db.GetRun(ctx, conn, task.RunID)
	if err != nil {
		return ApprovalCheck{}, err
	}
	policy, policyErr := latestPolicyConn(ctx, conn, task.RunID)
	hasPolicy := policyErr == nil
	if policyErr != nil && !errors.Is(policyErr, ErrNoPolicy) {
		return ApprovalCheck{}, policyErr
	}
	if !run.Hardened && !hasPolicy {
		return ApprovalCheck{}, nil
	}
	if !hasPolicy {
		return ApprovalCheck{}, fmt.Errorf("%w: hardened run %s", ErrNoPolicy, task.RunID)
	}
	criteria, err := latestCriteriaConn(ctx, conn, task.RunID)
	if err != nil {
		return ApprovalCheck{}, fmt.Errorf("%w: hardened run %s", err, task.RunID)
	}
	if err := quarantinedConn(ctx, conn, task.RunID); err != nil {
		return ApprovalCheck{}, err
	}
	m, err := manifestForAttemptConn(ctx, conn, task.RunID, attemptID)
	if err != nil {
		return ApprovalCheck{}, fmt.Errorf("verification: task approval requires a manifest: %w", err)
	}
	if m.Scope != ScopeTask || m.TaskID != taskID || m.AttemptID != attemptID {
		return ApprovalCheck{}, fmt.Errorf("verification: manifest is not bound to this task attempt")
	}
	if m.Status != StatusPassed {
		return ApprovalCheck{}, fmt.Errorf("verification: manifest %s is %s", m.ID, m.Status)
	}
	adm, err := admissionConn(ctx, conn, m.AdmissionID)
	if err != nil {
		return ApprovalCheck{}, err
	}
	if adm.State != "completed" {
		return ApprovalCheck{}, fmt.Errorf("verification: admission %s is %s", adm.ID, adm.State)
	}
	latestAdm, err := latestAdmissionForAttemptConn(ctx, conn, task.RunID, taskID, attemptID)
	if err != nil || latestAdm.ID != m.AdmissionID {
		return ApprovalCheck{}, fmt.Errorf("%w: a newer verification admission supersedes this manifest", ErrNotApplicable)
	}
	if !identitiesMatch(adm, m) {
		return ApprovalCheck{}, fmt.Errorf("%w: attested identities differ from the manifest", ErrNotApplicable)
	}
	att, err := latestAttestationConn(ctx, conn, task.RunID)
	if err != nil {
		return ApprovalCheck{}, fmt.Errorf("verification: current identities are not attested: %w", err)
	}
	if att.ProtectedTestsHash != m.ProtectedTestsHash || att.RuntimeIdentity != m.RuntimeIdentity || att.DependencyIdentity != m.DependencyIdentity || att.CreatedAt < m.CreatedAt {
		return ApprovalCheck{}, fmt.Errorf("%w: current identities are not attested for this evidence", ErrNotApplicable)
	}
	candidate, err := candidateConn(ctx, conn, task.RunID)
	if err != nil {
		return ApprovalCheck{}, err
	}
	if candidate.Commit != m.CandidateCommit {
		return ApprovalCheck{}, fmt.Errorf("%w: candidate_changed", ErrNotApplicable)
	}
	if criteria.Hash != m.CriteriaHash {
		return ApprovalCheck{}, fmt.Errorf("%w: criteria_changed", ErrNotApplicable)
	}
	if policy.Hash != m.PolicyHash {
		return ApprovalCheck{}, fmt.Errorf("%w: policy_changed", ErrNotApplicable)
	}
	attempt, err := db.GetAttemptByID(ctx, conn, attemptID)
	if err != nil {
		return ApprovalCheck{}, err
	}
	if attempt.EndedAt == "" || !m.FreshAfter(attempt.EndedAt) {
		return ApprovalCheck{}, ErrStale
	}
	return ApprovalCheck{Enforced: true, Manifest: m}, nil
}

func identitiesMatch(adm Admission, m Manifest) bool {
	return adm.RunID == m.RunID && adm.Scope == m.Scope && adm.TaskID == m.TaskID && adm.AttemptID == m.AttemptID &&
		adm.CandidateCommit == m.CandidateCommit && adm.BaselineCommit == m.BaselineCommit &&
		adm.RuntimeIdentity == m.RuntimeIdentity && adm.DependencyIdentity == m.DependencyIdentity &&
		adm.ProtectedTestsHash == m.ProtectedTestsHash &&
		adm.RuntimeIdentity != "" && adm.DependencyIdentity != "" && hex64(adm.ProtectedTestsHash)
}

// CheckTaskApproval is the standalone read-only wrapper for tests and callers
// that are not already inside a transaction.
func CheckTaskApproval(ctx context.Context, db *storage.DB, taskID, attemptID string) (ApprovalCheck, error) {
	var out ApprovalCheck
	err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		var err error
		out, err = CheckTaskApprovalTx(ctx, db, conn, taskID, attemptID)
		return err
	})
	return out, err
}

// CheckRunCompletionTx requires, when verification is enforced, a fresh
// run-scope manifest for the current integrated candidate and an intact
// task-scope manifest for every approved task.
func CheckRunCompletionTx(ctx context.Context, db *storage.DB, conn storage.Conn, runID string) error {
	run, err := db.GetRun(ctx, conn, runID)
	if err != nil {
		return err
	}
	policy, policyErr := latestPolicyConn(ctx, conn, runID)
	hasPolicy := policyErr == nil
	if policyErr != nil && !errors.Is(policyErr, ErrNoPolicy) {
		return policyErr
	}
	if !run.Hardened && !hasPolicy {
		return nil
	}
	if !hasPolicy {
		return fmt.Errorf("%w: hardened run %s", ErrNoPolicy, runID)
	}
	criteria, err := latestCriteriaConn(ctx, conn, runID)
	if err != nil {
		return err
	}
	if err := quarantinedConn(ctx, conn, runID); err != nil {
		return err
	}
	candidate, err := candidateConn(ctx, conn, runID)
	if err != nil {
		return err
	}
	runManifest, err := latestRunManifestConn(ctx, conn, runID)
	if err != nil {
		return fmt.Errorf("verification: run completion requires a run-scope manifest: %w", err)
	}
	if runManifest.Status != StatusPassed {
		return fmt.Errorf("verification: run-scope manifest %s is %s", runManifest.ID, runManifest.Status)
	}
	adm, err := admissionConn(ctx, conn, runManifest.AdmissionID)
	if err != nil {
		return err
	}
	if adm.State != "completed" || !identitiesMatch(adm, runManifest) {
		return fmt.Errorf("%w: run-scope admission is not a completed trusted verification", ErrNotApplicable)
	}
	latestAdm, err := latestRunAdmissionConn(ctx, conn, runID)
	if err != nil || latestAdm.ID != runManifest.AdmissionID {
		return fmt.Errorf("%w: a newer run-scope admission supersedes this manifest", ErrNotApplicable)
	}
	if runManifest.CandidateCommit != candidate.Commit {
		return fmt.Errorf("%w: candidate_changed", ErrNotApplicable)
	}
	if runManifest.CriteriaHash != criteria.Hash || runManifest.PolicyHash != policy.Hash {
		return fmt.Errorf("%w: criteria_or_policy_changed", ErrNotApplicable)
	}
	tasks, err := db.ListTasks(ctx, conn, runID)
	if err != nil {
		return err
	}
	var lastApproval string
	for _, t := range tasks {
		if t.PlanVersionID != run.PlanVersionID || t.Status != "approved" {
			continue
		}
		if t.UpdatedAt > lastApproval {
			lastApproval = t.UpdatedAt
		}
		tm, err := latestTaskManifestConn(ctx, conn, runID, t.ID)
		if err != nil {
			return fmt.Errorf("verification: approved task %s lacks a task manifest: %w", t.ID, err)
		}
		if tm.Status != StatusPassed {
			return fmt.Errorf("verification: task %s manifest %s is %s", t.ID, tm.ID, tm.Status)
		}
	}
	if lastApproval != "" && !runManifest.FreshAfter(lastApproval) {
		return ErrStale
	}
	att, err := latestAttestationConn(ctx, conn, runID)
	if err != nil {
		return fmt.Errorf("verification: current identities are not attested: %w", err)
	}
	if att.ProtectedTestsHash != runManifest.ProtectedTestsHash || att.RuntimeIdentity != runManifest.RuntimeIdentity || att.DependencyIdentity != runManifest.DependencyIdentity || att.CreatedAt < runManifest.CreatedAt {
		return fmt.Errorf("%w: current identities are not attested for this integration", ErrNotApplicable)
	}
	if lastApproval != "" && att.CreatedAt < lastApproval {
		return fmt.Errorf("%w: attestation predates the last approval", ErrNotApplicable)
	}
	return nil
}

// ApplicableRunManifest reads delivery evidence in the same transaction
// that checks completion authority, including admission and attestation freshness.
func ApplicableRunManifest(ctx context.Context, db *storage.DB, runID string) (Manifest, error) {
	var m Manifest
	err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if err := CheckRunCompletionTx(ctx, db, conn, runID); err != nil {
			return err
		}
		var err error
		m, err = latestRunManifestConn(ctx, conn, runID)
		return err
	})
	return m, err
}

// CheckRunCompletion is the standalone wrapper.
func CheckRunCompletion(ctx context.Context, db *storage.DB, runID string) error {
	return db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return CheckRunCompletionTx(ctx, db, conn, runID)
	})
}

// Summary is the read-only verification projection for the dashboard.
type Summary struct {
	Available          bool     `json:"available"`
	Reason             string   `json:"reason,omitempty"`
	ManifestID         string   `json:"manifest_id,omitempty"`
	AdmissionID        string   `json:"admission_id,omitempty"`
	ManifestHash       string   `json:"manifest_hash,omitempty"`
	Status             string   `json:"status,omitempty"`
	CriteriaVersion    int      `json:"criteria_version,omitempty"`
	PolicyVersion      int      `json:"policy_version,omitempty"`
	Applicable         bool     `json:"applicable"`
	ApplicabilityLevel string   `json:"applicability_level"`
	Historical         bool     `json:"historical"`
	Invalidation       string   `json:"invalidation_reason,omitempty"`
	Fulfilled          []string `json:"fulfilled"`
	Unfulfilled        []string `json:"unfulfilled"`
	Waived             []string `json:"waived"`
	ProtectedBound     bool     `json:"protected_bound"`
	RuntimeIdentity    string   `json:"runtime_identity,omitempty"`
	DependencyIdentity string   `json:"dependency_identity,omitempty"`
	CreatedAt          string   `json:"created_at,omitempty"`
}

// SummaryForRun reports validity, full/partial/unknown applicability and the
// historical nature of a passed manifest. It never reads protected files.
func SummaryForRun(ctx context.Context, db *storage.DB, runID string) (Summary, error) {
	out := Summary{Fulfilled: []string{}, Unfulfilled: []string{}, Waived: []string{}, ApplicabilityLevel: "unknown"}
	run, err := db.GetRun(ctx, db, runID)
	if err != nil {
		return out, err
	}
	policy, err := LatestPolicy(ctx, db, runID)
	if errors.Is(err, ErrNoPolicy) {
		if run.Hardened {
			out.Reason = "hardened run without trusted policy"
		} else {
			out.Reason = "no trusted policy"
		}
		return out, nil
	}
	if err != nil {
		return out, err
	}
	criteria, err := LatestCriteria(ctx, db, runID)
	if err != nil {
		out.Reason = "no acceptance criteria"
		return out, nil
	}
	m, err := LatestManifestForRun(ctx, db, runID)
	if errors.Is(err, ErrNoManifest) {
		out.Reason = "no verification manifest"
		return out, nil
	}
	if err != nil {
		return out, err
	}
	out.Available = true
	out.ManifestID = m.ID
	out.AdmissionID = m.AdmissionID
	out.ManifestHash = m.ManifestHash
	out.Status = m.Status
	out.CriteriaVersion = m.CriteriaVersion
	out.PolicyVersion = m.PolicyVersion
	out.RuntimeIdentity = m.RuntimeIdentity
	out.DependencyIdentity = m.DependencyIdentity
	out.ProtectedBound = m.ProtectedTestsHash != ""
	out.CreatedAt = m.CreatedAt
	exp, err := CurrentExpectation(ctx, db, runID)
	switch {
	case errors.Is(err, ErrNoCandidate):
		out.Invalidation = "no_candidate"
	case err != nil:
		return out, err
	default:
		ok, reason := m.Applicability(exp)
		if !ok {
			out.Invalidation = reason
		}
		if ok {
			out.ApplicabilityLevel = "partial"
			adm, admErr := AdmissionByID(ctx, db, m.AdmissionID)
			att, attErr := latestAttestation(ctx, db, runID)
			if admErr == nil && adm.State == "completed" && identitiesMatch(adm, m) &&
				attErr == nil && att.ProtectedTestsHash == m.ProtectedTestsHash &&
				att.RuntimeIdentity == m.RuntimeIdentity && att.DependencyIdentity == m.DependencyIdentity && att.CreatedAt >= m.CreatedAt {
				out.ApplicabilityLevel = "full"
				out.Applicable = true
			} else if admErr != nil && !errors.Is(admErr, ErrNoManifest) {
				return out, admErr
			} else {
				out.Invalidation = "current_identities_not_attested"
			}
		}
	}
	if out.Status == StatusPassed && !out.Applicable {
		out.Historical = true
	}
	results := map[string]CheckResult{}
	for _, r := range m.Results {
		results[r.ID] = r
	}
	for _, c := range criteria.Criteria.Requirements {
		covered, passed := 0, 0
		for _, check := range ChecksForScope(policy.Policy, m.Scope) {
			for _, id := range check.Covers {
				if id == c.ID {
					covered++
					if r, ok := results[check.ID]; ok && r.Passed {
						passed++
					}
				}
			}
		}
		if covered > 0 && passed == covered {
			out.Fulfilled = append(out.Fulfilled, c.ID)
		} else {
			out.Unfulfilled = append(out.Unfulfilled, c.ID)
		}
	}
	decisions, err := DecisionsForRun(ctx, db, runID)
	if err != nil {
		return out, err
	}
	for _, d := range decisions {
		if d.Kind != "waiver" {
			continue
		}
		var payload struct {
			CriterionID string `json:"criterion_id"`
		}
		if json.Unmarshal([]byte(d.Payload), &payload) == nil && payload.CriterionID != "" {
			out.Waived = append(out.Waived, payload.CriterionID)
		}
	}
	return out, nil
}

func latestAttestation(ctx context.Context, db *storage.DB, runID string) (Attestation, error) {
	return latestAttestationConn(ctx, db, runID)
}

// LatestRunManifestTx returns the newest run-scope manifest on the caller's
// transaction connection. It is used for the completion event payload.
func LatestRunManifestTx(ctx context.Context, db *storage.DB, conn storage.Conn, runID string) (Manifest, error) {
	return latestRunManifestConn(ctx, conn, runID)
}

// PolicyForEvidence reads the immutable policy on the approval transaction.
func PolicyForEvidence(ctx context.Context, conn storage.Conn, runID string, version int) (PolicyVersion, error) {
	return policyByVersionConn(ctx, conn, runID, version)
}
