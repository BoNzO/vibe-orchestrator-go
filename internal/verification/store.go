package verification

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/ids"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// ErrNoCandidate means no execution result binds a candidate commit to the run.
var ErrNoCandidate = errors.New("verification: no candidate commit for run")

// ErrQuarantined blocks verification while the run or the account domain has
// an open execution incident. Verification uses the real M1 admission state
// instead of inventing a second admission authority.
var ErrQuarantined = errors.New("verification: execution domain quarantined")

// Decision is one owner decision in the verification history.
type Decision struct {
	ID        string `json:"id"`
	RunID     string `json:"run_id"`
	Kind      string `json:"kind"`
	Actor     string `json:"actor"`
	Approved  bool   `json:"approved"`
	Reason    string `json:"reason"`
	Payload   string `json:"payload"`
	CreatedAt string `json:"created_at"`
}

// Candidate is the authoritative candidate commit currently bound to a run.
type Candidate struct {
	IntentID  string
	Workspace string
	Ref       string
	Commit    string
	Baseline  string
	Evidence  string
	CreatedAt string
}

func now(db *storage.DB) string { return db.Now().UTC().Format(time.RFC3339Nano) }

func insertDecision(ctx context.Context, db *storage.DB, conn storage.Conn, runID, kind, actor string, approved bool, reason string, payload any) error {
	id, err := ids.New("vdec")
	if err != nil {
		return err
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("verification: marshal decision: %w", err)
	}
	_, err = conn.ExecContext(ctx,
		`INSERT INTO verification_decisions(id, run_id, kind, actor, approved, reason, payload_json, created_at)
		 VALUES(?, ?, ?, ?, ?, ?, ?, ?)`,
		id, runID, kind, actor, boolInt(approved), reason, string(body), now(db))
	return err
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

// SaveCriteria stores a new immutable criteria version. The first version may
// be created by the owner without a separate authorization; every material
// change needs a non-empty authorization and is recorded in the decision log.
// SaveCriteria is the owner-side write path. There is no actor parameter:
// ownership comes from the local CLI trust boundary, never from caller input.
func SaveCriteria(ctx context.Context, db *storage.DB, runID, authorization string, c Criteria) (CriteriaVersion, error) {
	actor := ActorOwner
	if err := ValidateCriteria(c); err != nil {
		return CriteriaVersion{}, err
	}
	var out CriteriaVersion
	err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		var max int
		if err := conn.QueryRowContext(ctx, `SELECT COALESCE(MAX(version),0) FROM verification_criteria WHERE run_id=?`, runID).Scan(&max); err != nil {
			return err
		}
		if max > 0 && strings.TrimSpace(authorization) == "" {
			return fmt.Errorf("%w: material criteria change", ErrNotAuthorized)
		}
		c.Version = max + 1
		hash := CriteriaHash(c)
		body, err := json.Marshal(c)
		if err != nil {
			return err
		}
		if _, err := conn.ExecContext(ctx,
			`INSERT INTO verification_criteria(run_id, version, criteria_json, criteria_hash, actor, authorization, created_at)
			 VALUES(?, ?, ?, ?, ?, ?, ?)`,
			runID, c.Version, string(body), hash, actor, authorization, now(db)); err != nil {
			return err
		}
		if max > 0 {
			if err := insertDecision(ctx, db, conn, runID, "criteria_change", actor, true, authorization, map[string]any{"criteria_version": c.Version, "criteria_hash": hash}); err != nil {
				return err
			}
		}
		out = CriteriaVersion{Criteria: c, Hash: hash}
		return nil
	})
	if err != nil {
		return CriteriaVersion{}, err
	}
	return out, nil
}

func scanCriteria(row *sql.Row) (CriteriaVersion, error) {
	var version int
	var raw, hash string
	if err := row.Scan(&version, &raw, &hash); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return CriteriaVersion{}, ErrNoCriteria
		}
		return CriteriaVersion{}, err
	}
	var c Criteria
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return CriteriaVersion{}, fmt.Errorf("%w: criteria: %v", ErrCorrupt, err)
	}
	c.Version = version
	if CriteriaHash(c) != hash {
		return CriteriaVersion{}, fmt.Errorf("%w: criteria hash mismatch", ErrCorrupt)
	}
	return CriteriaVersion{Criteria: c, Hash: hash}, nil
}

// LatestCriteria returns the active criteria version for a run.
func LatestCriteria(ctx context.Context, db *storage.DB, runID string) (CriteriaVersion, error) {
	return scanCriteria(db.QueryRowContext(ctx,
		`SELECT version, criteria_json, criteria_hash FROM verification_criteria
		 WHERE run_id=? ORDER BY version DESC LIMIT 1`, runID))
}

// CriteriaByVersion returns one immutable criteria version.
func CriteriaByVersion(ctx context.Context, db *storage.DB, runID string, version int) (CriteriaVersion, error) {
	return scanCriteria(db.QueryRowContext(ctx,
		`SELECT version, criteria_json, criteria_hash FROM verification_criteria
		 WHERE run_id=? AND version=?`, runID, version))
}

// SavePolicy stores a new immutable policy version bound to an existing
// criteria version. Only the owner may change the trusted policy.
func SavePolicy(ctx context.Context, db *storage.DB, runID string, p Policy) (PolicyVersion, error) {
	if p.CriteriaVersion <= 0 {
		return PolicyVersion{}, fmt.Errorf("verification: policy must bind a criteria version")
	}
	criteria, err := CriteriaByVersion(ctx, db, runID, p.CriteriaVersion)
	if err != nil {
		return PolicyVersion{}, err
	}
	if err := ValidatePolicy(p, &criteria.Criteria); err != nil {
		return PolicyVersion{}, err
	}
	var out PolicyVersion
	err = db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		var max int
		if err := conn.QueryRowContext(ctx, `SELECT COALESCE(MAX(version),0) FROM verification_policies WHERE run_id=?`, runID).Scan(&max); err != nil {
			return err
		}
		p.Version = max + 1
		hash := PolicyHash(p)
		body, err := json.Marshal(p)
		if err != nil {
			return err
		}
		if _, err := conn.ExecContext(ctx,
			`INSERT INTO verification_policies(run_id, version, policy_json, policy_hash, criteria_version, actor, created_at)
			 VALUES(?, ?, ?, ?, ?, ?, ?)`,
			runID, p.Version, string(body), hash, p.CriteriaVersion, ActorOwner, now(db)); err != nil {
			return err
		}
		if max > 0 {
			if err := insertDecision(ctx, db, conn, runID, "policy_change", ActorOwner, true, "", map[string]any{"policy_version": p.Version, "policy_hash": hash}); err != nil {
				return err
			}
		}
		out = PolicyVersion{Policy: p, Hash: hash}
		return nil
	})
	if err != nil {
		return PolicyVersion{}, err
	}
	return out, nil
}

func scanPolicy(row *sql.Row) (PolicyVersion, error) {
	var version int
	var raw, hash string
	if err := row.Scan(&version, &raw, &hash); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return PolicyVersion{}, ErrNoPolicy
		}
		return PolicyVersion{}, err
	}
	var p Policy
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		return PolicyVersion{}, fmt.Errorf("%w: policy: %v", ErrCorrupt, err)
	}
	p.Version = version
	if PolicyHash(p) != hash {
		return PolicyVersion{}, fmt.Errorf("%w: policy hash mismatch", ErrCorrupt)
	}
	return PolicyVersion{Policy: p, Hash: hash}, nil
}

// LatestPolicy returns the active trusted policy for a run.
func LatestPolicy(ctx context.Context, db *storage.DB, runID string) (PolicyVersion, error) {
	return scanPolicy(db.QueryRowContext(ctx,
		`SELECT version, policy_json, policy_hash FROM verification_policies
		 WHERE run_id=? ORDER BY version DESC LIMIT 1`, runID))
}

// PolicyByVersion returns one immutable policy version.
func PolicyByVersion(ctx context.Context, db *storage.DB, runID string, version int) (PolicyVersion, error) {
	return scanPolicy(db.QueryRowContext(ctx,
		`SELECT version, policy_json, policy_hash FROM verification_policies
		 WHERE run_id=? AND version=?`, runID, version))
}

func ValidCommit(s string) bool {
	if s == "" || strings.ToLower(s) != s {
		return false
	}
	for _, r := range s {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return len(s) == 40 || len(s) == 64
}

func scanManifest(row *sql.Row) (Manifest, error) {
	var raw string
	if err := row.Scan(&raw); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Manifest{}, ErrNoManifest
		}
		return Manifest{}, err
	}
	return decodeManifest(raw)
}

func decodeManifest(raw string) (Manifest, error) {
	var m Manifest
	if err := json.Unmarshal([]byte(raw), &m); err != nil {
		return Manifest{}, fmt.Errorf("%w: manifest: %v", ErrCorrupt, err)
	}
	if err := ValidateManifest(m); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

// LoadManifest returns one manifest by id.
func LoadManifest(ctx context.Context, db *storage.DB, id string) (Manifest, error) {
	return scanManifest(db.QueryRowContext(ctx,
		`SELECT manifest_json FROM verification_manifests WHERE id=?`, id))
}

// ManifestForAttempt returns the manifest bound to one attempt.
func ManifestForAttempt(ctx context.Context, db *storage.DB, runID, attemptID string) (Manifest, error) {
	return scanManifest(db.QueryRowContext(ctx,
		`SELECT manifest_json FROM verification_manifests
		 WHERE run_id=? AND attempt_id=? ORDER BY created_at DESC, rowid DESC LIMIT 1`, runID, attemptID))
}

// LatestManifestForRun returns the newest manifest for the run.
func LatestManifestForRun(ctx context.Context, db *storage.DB, runID string) (Manifest, error) {
	return scanManifest(db.QueryRowContext(ctx,
		`SELECT manifest_json FROM verification_manifests
		 WHERE run_id=? ORDER BY created_at DESC, rowid DESC LIMIT 1`, runID))
}

// ManifestsForRun returns the historical manifests of one run, oldest first.
func ManifestsForRun(ctx context.Context, db *storage.DB, runID string) ([]Manifest, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT manifest_json FROM verification_manifests WHERE run_id=? ORDER BY created_at, rowid`, runID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []Manifest
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		m, err := decodeManifest(raw)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// DecisionsForRun returns the owner decision history, oldest first.
func DecisionsForRun(ctx context.Context, db *storage.DB, runID string) ([]Decision, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT id, run_id, kind, actor, approved, reason, payload_json, created_at
		 FROM verification_decisions WHERE run_id=? ORDER BY created_at, rowid`, runID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []Decision
	for rows.Next() {
		var d Decision
		var approved int
		if err := rows.Scan(&d.ID, &d.RunID, &d.Kind, &d.Actor, &approved, &d.Reason, &d.Payload, &d.CreatedAt); err != nil {
			return nil, err
		}
		d.Approved = approved == 1
		out = append(out, d)
	}
	return out, rows.Err()
}

// RecordWaiver records an explicit owner waiver. A waiver is history and
// reporting only: it never turns a mandatory check green or counts as
// fulfillment.
func RecordWaiver(ctx context.Context, db *storage.DB, runID, criterionID, reason string) error {
	actor := ActorOwner
	if strings.TrimSpace(criterionID) == "" || strings.TrimSpace(reason) == "" {
		return fmt.Errorf("verification: waiver needs a criterion and reason")
	}
	return db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return insertDecision(ctx, db, conn, runID, "waiver", actor, false, reason, map[string]any{"criterion_id": criterionID})
	})
}

// AdmitDomain applies the persisted admission state before a verification
// run: any open run incident or account-domain incident blocks it. It is
// read-only and never clears or resets quarantine.
func AdmitDomain(ctx context.Context, db *storage.DB, runID string) error {
	if err := pendingRuntimeEffects(ctx, db); err != nil {
		return err
	}
	domainOpen, err := db.OpenDomainIncidentCount(ctx)
	if err != nil {
		return err
	}
	if domainOpen > 0 {
		return ErrQuarantined
	}
	intents, err := db.ExecutionIntentsForRun(ctx, runID)
	if err != nil {
		return err
	}
	ids := make(map[string]bool, len(intents))
	for _, i := range intents {
		ids[i.ID] = true
	}
	open, err := db.UnresolvedExecutionIncidents(ctx)
	if err != nil {
		return err
	}
	for _, inc := range open {
		if ids[inc.IntentID] {
			return ErrQuarantined
		}
	}
	return nil
}

// LatestCandidate returns the newest execution result bound to the run.
func LatestCandidate(ctx context.Context, db *storage.DB, runID string) (Candidate, error) {
	intents, err := db.ExecutionIntentsForRun(ctx, runID)
	if err != nil {
		return Candidate{}, err
	}
	var best Candidate
	for _, i := range intents {
		r, err := db.GetExecutionResult(ctx, i.ID)
		if errors.Is(err, storage.ErrNotFound) {
			continue
		}
		if err != nil {
			return Candidate{}, err
		}
		if best.Commit == "" || r.CreatedAt > best.CreatedAt {
			best = Candidate{IntentID: i.ID, Workspace: i.Workspace, Ref: r.CandidateRef, Commit: r.CandidateCommit, Baseline: i.CheckpointCommit, Evidence: r.Evidence, CreatedAt: r.CreatedAt}
		}
	}
	if best.Commit == "" {
		return Candidate{}, ErrNoCandidate
	}
	return best, nil
}

// CurrentExpectation re-derives what the database can establish now: the
// candidate, criteria and policy identities. Protected tests, runtime and
// dependency identities are established by the runner, not by the web process.
func CurrentExpectation(ctx context.Context, db *storage.DB, runID string) (Expectation, error) {
	criteria, err := LatestCriteria(ctx, db, runID)
	if err != nil {
		return Expectation{}, err
	}
	policy, err := LatestPolicy(ctx, db, runID)
	if err != nil {
		return Expectation{}, err
	}
	candidate, err := LatestCandidate(ctx, db, runID)
	if err != nil {
		return Expectation{}, err
	}
	return Expectation{CandidateCommit: candidate.Commit, CriteriaHash: criteria.Hash, PolicyHash: policy.Hash}, nil
}

// Summary is the read-only verification projection for the dashboard.
