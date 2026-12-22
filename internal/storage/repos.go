package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

// Run is a persisted orchestration run.
type Run struct {
	ID            string
	Status        string
	PRDHash       string
	SnapshotPath  string
	PlanVersionID string
	EngineOwner   string
	// Hardened is the durable classification. It is set at creation and can
	// never change: hardened runs never fall back to the legacy approval path.
	Hardened  bool
	CreatedAt string
	UpdatedAt string
}

// CreateRun inserts a run in its initial status.
func (db *DB) CreateRun(ctx context.Context, conn Conn, id, status, prdHash, snapshotPath string) error {
	return db.CreateRunClassified(ctx, conn, id, status, prdHash, snapshotPath, false)
}

// CreateHardenedRun creates a run whose verification classification is
// hardened by construction. There is no updater for the column.
func (db *DB) CreateHardenedRun(ctx context.Context, conn Conn, id, status, prdHash, snapshotPath string) error {
	return db.CreateRunClassified(ctx, conn, id, status, prdHash, snapshotPath, true)
}

// CreateRunClassified is the single insert path; hardened is immutable after it.
func (db *DB) CreateRunClassified(ctx context.Context, conn Conn, id, status, prdHash, snapshotPath string, hardened bool) error {
	now := db.now()
	flag := 0
	if hardened {
		flag = 1
	}
	_, err := conn.ExecContext(ctx,
		`INSERT INTO runs(id, status, prd_hash, prd_snapshot_path, hardened, created_at, updated_at)
		 VALUES(?, ?, ?, ?, ?, ?, ?)`,
		id, status, prdHash, snapshotPath, flag, now, now)
	if err != nil {
		return fmt.Errorf("storage: create run: %w", err)
	}
	return nil
}

// GetRun loads a run by id.
func (db *DB) GetRun(ctx context.Context, conn Conn, id string) (Run, error) {
	var r Run
	var planVersion, owner sql.NullString
	var hardened int
	err := conn.QueryRowContext(ctx,
		`SELECT id, status, prd_hash, prd_snapshot_path,
		        COALESCE(plan_version_id, ''), COALESCE(engine_owner, ''), hardened,
		        created_at, updated_at FROM runs WHERE id = ?`, id).
		Scan(&r.ID, &r.Status, &r.PRDHash, &r.SnapshotPath, &planVersion, &owner, &hardened, &r.CreatedAt, &r.UpdatedAt)
	if err == sql.ErrNoRows {
		return r, ErrNotFound
	}
	if err != nil {
		return r, fmt.Errorf("storage: get run: %w", err)
	}
	r.PlanVersionID = planVersion.String
	r.EngineOwner = owner.String
	r.Hardened = hardened == 1
	return r, nil
}

// ListRuns returns all runs, newest first.
func (db *DB) ListRuns(ctx context.Context, conn Conn) ([]Run, error) {
	rows, err := conn.QueryContext(ctx,
		`SELECT id, status, prd_hash, prd_snapshot_path,
		        COALESCE(plan_version_id, ''), COALESCE(engine_owner, ''), hardened,
		        created_at, updated_at FROM runs ORDER BY updated_at DESC, id DESC`)
	if err != nil {
		return nil, fmt.Errorf("storage: list runs: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []Run
	for rows.Next() {
		var r Run
		var planVersion, owner sql.NullString
		var hardened int
		if err := rows.Scan(&r.ID, &r.Status, &r.PRDHash, &r.SnapshotPath,
			&planVersion, &owner, &hardened, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, fmt.Errorf("storage: list runs: %w", err)
		}
		r.PlanVersionID = planVersion.String
		r.EngineOwner = owner.String
		r.Hardened = hardened == 1
		out = append(out, r)
	}
	return out, rows.Err()
}

// DeleteRun removes a run row; every operational child table references
// runs or tasks with ON DELETE CASCADE, so one statement clears the whole
// run. The events table intentionally carries no foreign key and is
// guarded by append-only triggers: the audit trail survives deletion by
// design (see ADR 0019). It reports whether a run row was removed: false
// means the run did not exist. Callers must run this inside Transact for
// atomicity.
func (db *DB) DeleteRun(ctx context.Context, conn Conn, id string) (bool, error) {
	res, err := conn.ExecContext(ctx, `DELETE FROM runs WHERE id = ?`, id)
	if err != nil {
		return false, fmt.Errorf("storage: delete run: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("storage: delete run: %w", err)
	}
	return n > 0, nil
}

// AdoptPRDHash stores the snapshot hash on a legacy run created before
// hashing existed. It never changes status or plan linkage.
func (db *DB) AdoptPRDHash(ctx context.Context, conn Conn, id, prdHash string) error {
	res, err := conn.ExecContext(ctx,
		`UPDATE runs SET prd_hash = ?, updated_at = ? WHERE id = ? AND (prd_hash IS NULL OR prd_hash = '')`,
		prdHash, db.now(), id)
	if err != nil {
		return fmt.Errorf("storage: adopt PRD hash: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("storage: adopt PRD hash: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("storage: run %s already has a snapshot hash: %w", id, ErrNotFound)
	}
	return nil
}

// UpdateRun persists status, plan version and engine ownership. Status
// validity is decided by the orchestrator state machine, never here.
func (db *DB) UpdateRun(ctx context.Context, conn Conn, id, status, planVersionID, engineOwner string) error {
	res, err := conn.ExecContext(ctx,
		`UPDATE runs SET status = ?, plan_version_id = NULLIF(?, ''),
		 engine_owner = NULLIF(?, ''), updated_at = ? WHERE id = ?`,
		status, planVersionID, engineOwner, db.now(), id)
	if err != nil {
		return fmt.Errorf("storage: update run: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("storage: update run: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// UpsertRequirements stores the canonical requirement set, updating rows
// that a previous plan version already recorded. Replans re-assert the
// same snapshot wording without violating the primary key.
func (db *DB) UpsertRequirements(ctx context.Context, conn Conn, runID string, reqs []contracts.Requirement) error {
	for _, r := range reqs {
		if _, err := conn.ExecContext(ctx,
			`INSERT INTO requirements(run_id, id, text, acceptance) VALUES(?, ?, ?, ?)
			 ON CONFLICT(run_id, id) DO UPDATE SET text = excluded.text, acceptance = excluded.acceptance`,
			runID, r.ID, r.Text, r.AcceptanceCriteria); err != nil {
			return fmt.Errorf("storage: upsert requirement %s: %w", r.ID, err)
		}
	}
	return nil
}

// RequirementIDs returns the canonical requirement IDs of a run, sorted.
func (db *DB) RequirementIDs(ctx context.Context, conn Conn, runID string) ([]string, error) {
	rows, err := conn.QueryContext(ctx,
		`SELECT id FROM requirements WHERE run_id = ? ORDER BY id`, runID)
	if err != nil {
		return nil, fmt.Errorf("storage: requirement ids: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("storage: requirement ids: %w", err)
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// PlanVersion is a persisted immutable plan.
type PlanVersion struct {
	ID        string
	RunID     string
	Version   int
	PlanJSON  string
	CreatedAt string
}

// CreatePlanVersion stores one immutable plan version.
func (db *DB) CreatePlanVersion(ctx context.Context, conn Conn, id, runID string, version int, plan contracts.Plan) error {
	raw, err := json.Marshal(plan)
	if err != nil {
		return fmt.Errorf("storage: marshal plan: %w", err)
	}
	_, err = conn.ExecContext(ctx,
		`INSERT INTO plan_versions(id, run_id, version, plan_json, created_at)
		 VALUES(?, ?, ?, ?, ?)`,
		id, runID, version, string(raw), db.now())
	if err != nil {
		return fmt.Errorf("storage: create plan version: %w", err)
	}
	return nil
}

// CountPlanVersions returns how many plan versions a run has, so the next
// version number is deterministic.
func (db *DB) CountPlanVersions(ctx context.Context, conn Conn, runID string) (int, error) {
	var n int
	err := conn.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM plan_versions WHERE run_id = ?`, runID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("storage: count plan versions: %w", err)
	}
	return n, nil
}

// GetPlanVersion loads one plan version row.
func (db *DB) GetPlanVersion(ctx context.Context, conn Conn, runID string, version int) (PlanVersion, error) {
	var pv PlanVersion
	err := conn.QueryRowContext(ctx,
		`SELECT id, run_id, version, plan_json, created_at FROM plan_versions
		 WHERE run_id = ? AND version = ?`, runID, version).
		Scan(&pv.ID, &pv.RunID, &pv.Version, &pv.PlanJSON, &pv.CreatedAt)
	if err == sql.ErrNoRows {
		return pv, ErrNotFound
	}
	if err != nil {
		return pv, fmt.Errorf("storage: get plan version: %w", err)
	}
	return pv, nil
}

// Task is a persisted plan task.
type Task struct {
	ID                 string
	RunID              string
	PlanVersionID      string
	Seq                int
	Title              string
	Description        string
	Status             string
	RequirementIDs     []string
	ExpectedFiles      []string
	Verification       []string
	AcceptanceCriteria []string
	AttemptCount       int
	// ForceNextAttempt is a one-shot grant for an extra attempt past the
	// per-task budget, set by an explicit human retry and consumed when
	// that attempt starts.
	ForceNextAttempt bool
	CreatedAt        string
	UpdatedAt        string
}

// CreateTasks stores the tasks of one plan version with their dependencies.
// Seq follows plan order, which keeps scheduling deterministic. All tasks
// are inserted before any dependency: forward references are legal in a
// plan, so a single pass would violate the foreign key.
func (db *DB) CreateTasks(ctx context.Context, conn Conn, runID, planVersionID, status string, tasks []contracts.PlanTask) error {
	for i, t := range tasks {
		reqIDs, err := json.Marshal(t.RequirementIDs)
		if err != nil {
			return fmt.Errorf("storage: marshal requirements: %w", err)
		}
		exp, err := json.Marshal(t.ExpectedFiles)
		if err != nil {
			return fmt.Errorf("storage: marshal expected files: %w", err)
		}
		ver, err := json.Marshal(t.Verification)
		if err != nil {
			return fmt.Errorf("storage: marshal verification: %w", err)
		}
		acc, err := json.Marshal(t.AcceptanceCriteria)
		if err != nil {
			return fmt.Errorf("storage: marshal acceptance: %w", err)
		}
		now := db.now()
		if _, err := conn.ExecContext(ctx,
			`INSERT INTO tasks(id, run_id, plan_version_id, seq, title, description,
			 status, requirement_ids, expected_files, verification,
			 acceptance_criteria, attempt_count, force_next_attempt, created_at, updated_at)
			 VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, 0, ?, ?)`,
			t.ID, runID, planVersionID, i, t.Title, t.Description, status,
			string(reqIDs), string(exp), string(ver), string(acc), now, now); err != nil {
			return fmt.Errorf("storage: create task %s: %w", t.ID, err)
		}
	}
	for _, t := range tasks {
		for _, dep := range t.DependsOn {
			if _, err := conn.ExecContext(ctx,
				`INSERT INTO dependencies(run_id, task_id, depends_on) VALUES(?, ?, ?)`,
				runID, t.ID, dep); err != nil {
				return fmt.Errorf("storage: create dependency %s->%s: %w", t.ID, dep, err)
			}
		}
	}
	return nil
}

// CreateEngineTask inserts one engine-generated repair task into an existing
// plan version with an explicit sequence number. It uses the same durable task
// columns and validation shape as plan tasks; it never creates a new plan or
// changes plan approval history.
func (db *DB) CreateEngineTask(ctx context.Context, conn Conn, runID, planVersionID string, seq int, t contracts.PlanTask, status string) error {
	reqIDs, err := json.Marshal(t.RequirementIDs)
	if err != nil {
		return fmt.Errorf("storage: marshal requirements: %w", err)
	}
	exp, err := json.Marshal(t.ExpectedFiles)
	if err != nil {
		return fmt.Errorf("storage: marshal expected files: %w", err)
	}
	ver, err := json.Marshal(t.Verification)
	if err != nil {
		return fmt.Errorf("storage: marshal verification: %w", err)
	}
	acc, err := json.Marshal(t.AcceptanceCriteria)
	if err != nil {
		return fmt.Errorf("storage: marshal acceptance: %w", err)
	}
	now := db.now()
	if _, err := conn.ExecContext(ctx,
		`INSERT INTO tasks(id, run_id, plan_version_id, seq, title, description,
		 status, requirement_ids, expected_files, verification,
		 acceptance_criteria, attempt_count, force_next_attempt, created_at, updated_at)
		 VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, 0, ?, ?)`,
		t.ID, runID, planVersionID, seq, t.Title, t.Description, status,
		string(reqIDs), string(exp), string(ver), string(acc), now, now); err != nil {
		return fmt.Errorf("storage: create engine task %s: %w", t.ID, err)
	}
	return nil
}

func scanTask(row *sql.Row, rows *sql.Rows) (Task, error) {
	var t Task
	var reqIDs, exp, ver, acc string
	var forced int64
	var scan func(dest ...any) error
	if row != nil {
		scan = row.Scan
	} else {
		scan = rows.Scan
	}
	err := scan(&t.ID, &t.RunID, &t.PlanVersionID, &t.Seq, &t.Title, &t.Description,
		&t.Status, &reqIDs, &exp, &ver, &acc, &t.AttemptCount, &forced, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return t, err
	}
	t.ForceNextAttempt = forced != 0
	decode := func(raw, field string) ([]string, error) {
		var out []string
		if raw == "" {
			return out, nil
		}
		if err := json.Unmarshal([]byte(raw), &out); err != nil {
			return nil, fmt.Errorf("storage: decode %s: %w", field, err)
		}
		return out, nil
	}
	if t.RequirementIDs, err = decode(reqIDs, "requirement_ids"); err != nil {
		return t, err
	}
	if t.ExpectedFiles, err = decode(exp, "expected_files"); err != nil {
		return t, err
	}
	if t.Verification, err = decode(ver, "verification"); err != nil {
		return t, err
	}
	if t.AcceptanceCriteria, err = decode(acc, "acceptance_criteria"); err != nil {
		return t, err
	}
	return t, nil
}

const taskColumns = `id, run_id, plan_version_id, seq, title, description,
	status, requirement_ids, expected_files, verification,
	acceptance_criteria, attempt_count, force_next_attempt, created_at, updated_at`

// GetTask loads one task.
func (db *DB) GetTask(ctx context.Context, conn Conn, id string) (Task, error) {
	t, err := scanTask(conn.QueryRowContext(ctx,
		`SELECT `+taskColumns+` FROM tasks WHERE id = ?`, id), nil)
	if err == sql.ErrNoRows {
		return t, ErrNotFound
	}
	if err != nil {
		return t, fmt.Errorf("storage: get task: %w", err)
	}
	return t, nil
}

// ListTasks returns all tasks of a run in deterministic plan order.
func (db *DB) ListTasks(ctx context.Context, conn Conn, runID string) ([]Task, error) {
	rows, err := conn.QueryContext(ctx,
		`SELECT `+taskColumns+` FROM tasks WHERE run_id = ? ORDER BY seq, id`, runID)
	if err != nil {
		return nil, fmt.Errorf("storage: list tasks: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []Task
	for rows.Next() {
		t, err := scanTask(nil, rows)
		if err != nil {
			return nil, fmt.Errorf("storage: list tasks: %w", err)
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// TaskDependencies maps task id to its dependency ids for a run.
func (db *DB) TaskDependencies(ctx context.Context, conn Conn, runID string) (map[string][]string, error) {
	rows, err := conn.QueryContext(ctx,
		`SELECT task_id, depends_on FROM dependencies WHERE run_id = ? ORDER BY task_id, depends_on`, runID)
	if err != nil {
		return nil, fmt.Errorf("storage: dependencies: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := map[string][]string{}
	for rows.Next() {
		var task, dep string
		if err := rows.Scan(&task, &dep); err != nil {
			return nil, fmt.Errorf("storage: dependencies: %w", err)
		}
		out[task] = append(out[task], dep)
	}
	return out, rows.Err()
}

// UpdateTaskStatus persists a validated status plus attempt count.
func (db *DB) UpdateTaskStatus(ctx context.Context, conn Conn, id, status string, attemptCount int) error {
	res, err := conn.ExecContext(ctx,
		`UPDATE tasks SET status = ?, attempt_count = ?, updated_at = ? WHERE id = ?`,
		status, attemptCount, db.now(), id)
	if err != nil {
		return fmt.Errorf("storage: update task: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("storage: update task: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// SetTaskForced records (true) or consumes (false) the one-shot grant
// for an extra attempt past the per-task budget. The grant is set by an
// explicit human retry and cleared when the forced attempt starts, so
// each grant authorizes exactly one attempt.
func (db *DB) SetTaskForced(ctx context.Context, conn Conn, id string, forced bool) error {
	v := 0
	if forced {
		v = 1
	}
	res, err := conn.ExecContext(ctx,
		`UPDATE tasks SET force_next_attempt = ?, updated_at = ? WHERE id = ?`,
		v, db.now(), id)
	if err != nil {
		return fmt.Errorf("storage: set task forced: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("storage: set task forced: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// Attempt is one execution try of a task.
type Attempt struct {
	ID           string
	RunID        string
	TaskID       string
	N            int
	Status       string
	LeaseToken   int64
	SessionID    string
	PromptHash   string
	CLIVersion   string
	ExitCode     *int
	OutputHash   string
	PID          int64
	InputTokens  int64
	OutputTokens int64
	Cost         float64
	StartedAt    string
	EndedAt      string
}

// CreateAttempt records intent before any subprocess starts.
func (db *DB) CreateAttempt(ctx context.Context, conn Conn, a Attempt) error {
	_, err := conn.ExecContext(ctx,
		`INSERT INTO attempts(id, run_id, task_id, n, status, lease_token,
		 session_id, prompt_hash, cli_version, output_hash, started_at)
		 VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.ID, a.RunID, a.TaskID, a.N, a.Status, a.LeaseToken,
		a.SessionID, a.PromptHash, a.CLIVersion, a.OutputHash, db.now())
	if err != nil {
		return fmt.Errorf("storage: create attempt: %w", err)
	}
	return nil
}

// FinishAttempt marks an attempt terminal with its outcome.
// AttemptAudit is the terminal fingerprint of an attempt: prompt hash,
// CLI version, session, process, provider usage and output hash. It is
// persisted together with the terminal status so the audit trail never
// has a gap.
type AttemptAudit struct {
	PromptHash   string
	CLIVersion   string
	SessionID    string
	PID          int64
	InputTokens  int64
	OutputTokens int64
	Cost         float64
	OutputHash   string
}

func (db *DB) FinishAttempt(ctx context.Context, conn Conn, id, status string, exitCode *int, outputHash string, audit AttemptAudit) error {
	var code sql.NullInt64
	if exitCode != nil {
		code = sql.NullInt64{Int64: int64(*exitCode), Valid: true}
	}
	res, err := conn.ExecContext(ctx,
		`UPDATE attempts SET status = ?, exit_code = ?, output_hash = ?,
		 prompt_hash = ?, cli_version = ?, session_id = ?, pid = ?,
		 input_tokens = ?, output_tokens = ?, cost = ?, ended_at = ?
		 WHERE id = ?`,
		status, code, outputHash, audit.PromptHash, audit.CLIVersion, audit.SessionID,
		audit.PID, audit.InputTokens, audit.OutputTokens, audit.Cost, db.now(), id)
	if err != nil {
		return fmt.Errorf("storage: finish attempt: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("storage: finish attempt: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// CountAttempts returns how many attempts a task already has.
// AttemptsForRun returns every attempt of one run, oldest first. It is a
// read-only projection for the dashboard chronology.
func (db *DB) AttemptsForRun(ctx context.Context, runID string) ([]Attempt, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT id, run_id, task_id, n, status, lease_token, session_id, prompt_hash,
		        cli_version, exit_code, output_hash, started_at, ended_at,
		        pid, input_tokens, output_tokens, cost
		 FROM attempts WHERE run_id=? ORDER BY started_at,id`, runID)
	if err != nil {
		return nil, fmt.Errorf("storage: list attempts: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []Attempt
	for rows.Next() {
		var a Attempt
		var exit sql.NullInt64
		var ended sql.NullString
		if err := rows.Scan(&a.ID, &a.RunID, &a.TaskID, &a.N, &a.Status, &a.LeaseToken,
			&a.SessionID, &a.PromptHash, &a.CLIVersion, &exit, &a.OutputHash,
			&a.StartedAt, &ended, &a.PID, &a.InputTokens, &a.OutputTokens, &a.Cost); err != nil {
			return nil, fmt.Errorf("storage: scan attempt: %w", err)
		}
		if exit.Valid {
			v := int(exit.Int64)
			a.ExitCode = &v
		}
		if ended.Valid {
			a.EndedAt = ended.String
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (db *DB) CountAttempts(ctx context.Context, conn Conn, taskID string) (int, error) {
	var n int
	err := conn.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM attempts WHERE task_id = ?`, taskID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("storage: count attempts: %w", err)
	}
	return n, nil
}

// CountRunAttempts returns how many productive attempts all tasks of a run
// have started. Contained aborted attempts (status "unknown") remain in the
// audit history but do not consume the productive run-level attempt budget.
func (db *DB) CountRunAttempts(ctx context.Context, conn Conn, runID string) (int, error) {
	var n int
	err := conn.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM attempts WHERE run_id = ? AND status<>'unknown'`, runID).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("storage: count run attempts: %w", err)
	}
	return n, nil
}

// GetAttempt loads one attempt by task and sequence number.
func (db *DB) GetAttempt(ctx context.Context, conn Conn, taskID string, n int) (Attempt, error) {
	var a Attempt
	var code sql.NullInt64
	err := conn.QueryRowContext(ctx,
		`SELECT id, run_id, task_id, n, status, lease_token, session_id,
		        prompt_hash, cli_version, exit_code, output_hash,
		        pid, input_tokens, output_tokens, cost,
		        started_at, COALESCE(ended_at, '')
		 FROM attempts WHERE task_id = ? AND n = ?`, taskID, n).
		Scan(&a.ID, &a.RunID, &a.TaskID, &a.N, &a.Status, &a.LeaseToken,
			&a.SessionID, &a.PromptHash, &a.CLIVersion, &code, &a.OutputHash,
			&a.PID, &a.InputTokens, &a.OutputTokens, &a.Cost,
			&a.StartedAt, &a.EndedAt)
	if err == sql.ErrNoRows {
		return a, ErrNotFound
	}
	if err != nil {
		return a, fmt.Errorf("storage: get attempt: %w", err)
	}
	if code.Valid {
		v := int(code.Int64)
		a.ExitCode = &v
	}
	return a, nil
}

// GetAttemptByID loads one attempt by id.
func (db *DB) GetAttemptByID(ctx context.Context, conn Conn, id string) (Attempt, error) {
	var a Attempt
	var code sql.NullInt64
	err := conn.QueryRowContext(ctx,
		`SELECT id, run_id, task_id, n, status, lease_token, session_id,
		        prompt_hash, cli_version, exit_code, output_hash,
		        pid, input_tokens, output_tokens, cost,
		        started_at, COALESCE(ended_at, '')
		 FROM attempts WHERE id = ?`, id).
		Scan(&a.ID, &a.RunID, &a.TaskID, &a.N, &a.Status, &a.LeaseToken,
			&a.SessionID, &a.PromptHash, &a.CLIVersion, &code, &a.OutputHash,
			&a.PID, &a.InputTokens, &a.OutputTokens, &a.Cost,
			&a.StartedAt, &a.EndedAt)
	if err == sql.ErrNoRows {
		return a, ErrNotFound
	}
	if err != nil {
		return a, fmt.Errorf("storage: get attempt: %w", err)
	}
	if code.Valid {
		v := int(code.Int64)
		a.ExitCode = &v
	}
	return a, nil
}

// ListGateResults returns the recorded gate outcomes of one attempt in
// insertion order.
func (db *DB) ListGateResults(ctx context.Context, conn Conn, attemptID string) ([]GateResult, error) {
	rows, err := conn.QueryContext(ctx,
		`SELECT id, run_id, task_id, attempt_id, command_json, exit_code,
		        output_hash, output_excerpt, passed
		 FROM gate_results WHERE attempt_id = ? ORDER BY rowid`, attemptID)
	if err != nil {
		return nil, fmt.Errorf("storage: list gate results: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []GateResult
	for rows.Next() {
		var g GateResult
		var passed int
		if err := rows.Scan(&g.ID, &g.RunID, &g.TaskID, &g.AttemptID,
			&g.CommandJSON, &g.ExitCode, &g.OutputHash, &g.OutputExcerpt,
			&passed); err != nil {
			return nil, fmt.Errorf("storage: list gate results: %w", err)
		}
		g.Passed = passed != 0
		out = append(out, g)
	}
	return out, rows.Err()
}

// ReviewRecord is one persisted typed review with its evidence.
type ReviewRecord struct {
	ID        string
	RunID     string
	TaskID    string
	AttemptID string
	Reviewer  string
	Verdict   string
	Findings  string
	Evidence  string
	Rationale string
	CreatedAt string
}

// ListReviews returns the recorded reviews of one attempt in insertion order.
func (db *DB) ListReviews(ctx context.Context, conn Conn, attemptID string) ([]ReviewRecord, error) {
	rows, err := conn.QueryContext(ctx,
		`SELECT id, run_id, task_id, attempt_id, reviewer, verdict,
		        findings_json, requirement_evidence_json, rationale, created_at
		 FROM reviews WHERE attempt_id = ? ORDER BY rowid`, attemptID)
	if err != nil {
		return nil, fmt.Errorf("storage: list reviews: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []ReviewRecord
	for rows.Next() {
		var r ReviewRecord
		if err := rows.Scan(&r.ID, &r.RunID, &r.TaskID, &r.AttemptID,
			&r.Reviewer, &r.Verdict, &r.Findings, &r.Evidence,
			&r.Rationale, &r.CreatedAt); err != nil {
			return nil, fmt.Errorf("storage: list reviews: %w", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Session records an OpenCode session bound to an attempt.
func (db *DB) CreateSession(ctx context.Context, conn Conn, id, runID, taskID, opencodeSessionID, agent, model string) error {
	_, err := conn.ExecContext(ctx,
		`INSERT INTO sessions(id, run_id, task_id, opencode_session_id, agent, model, created_at)
		 VALUES(?, ?, ?, ?, ?, ?, ?)`,
		id, runID, taskID, opencodeSessionID, agent, model, db.now())
	if err != nil {
		return fmt.Errorf("storage: create session: %w", err)
	}
	return nil
}

// GateResult is one persisted quality-gate outcome.
type GateResult struct {
	ID            string
	RunID         string
	TaskID        string
	AttemptID     string
	CommandJSON   string
	ExitCode      int
	OutputHash    string
	OutputExcerpt string
	Passed        bool
	CreatedAt     string
}

// CreateGateResult stores gate evidence: command, exit code, redacted tail.
func (db *DB) CreateGateResult(ctx context.Context, conn Conn, g GateResult) error {
	passed := 0
	if g.Passed {
		passed = 1
	}
	_, err := conn.ExecContext(ctx,
		`INSERT INTO gate_results(id, run_id, task_id, attempt_id, command_json,
		 exit_code, output_hash, output_excerpt, passed, created_at)
		 VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		g.ID, g.RunID, g.TaskID, g.AttemptID, g.CommandJSON, g.ExitCode,
		g.OutputHash, g.OutputExcerpt, passed, db.now())
	if err != nil {
		return fmt.Errorf("storage: create gate result: %w", err)
	}
	return nil
}

// CreateReview stores a typed review verdict with its findings and the
// requirement evidence cited for the decision.
func (db *DB) CreateReview(ctx context.Context, conn Conn, id, runID, taskID, attemptID, reviewer string, review contracts.Review) error {
	findings, err := json.Marshal(review.Findings)
	if err != nil {
		return fmt.Errorf("storage: marshal findings: %w", err)
	}
	evidence, err := json.Marshal(review.RequirementEvidence)
	if err != nil {
		return fmt.Errorf("storage: marshal evidence: %w", err)
	}
	if string(evidence) == "null" {
		evidence = []byte("{}")
	}
	_, err = conn.ExecContext(ctx,
		`INSERT INTO reviews(id, run_id, task_id, attempt_id, reviewer, verdict,
		 findings_json, requirement_evidence_json, rationale, created_at)
		 VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, runID, taskID, attemptID, reviewer, string(review.Verdict),
		string(findings), string(evidence), review.Rationale, db.now())
	if err != nil {
		return fmt.Errorf("storage: create review: %w", err)
	}
	return nil
}

// Approval is a human decision gate.
type Approval struct {
	ID        string
	RunID     string
	TaskID    string
	Kind      string
	Payload   string
	Risk      string
	Status    string
	Requested string
	DecidedAt string
	DecidedBy string
	Reason    string
	ExpiresAt string
}

// Approval statuses.
const (
	ApprovalPending  = "pending"
	ApprovalApproved = "approved"
	ApprovalRejected = "rejected"
	ApprovalExpired  = "expired"
)

// CreateApproval opens an approval request. Approval and the transition it
// authorizes must commit in the same transaction.
func (db *DB) CreateApproval(ctx context.Context, conn Conn, a Approval) error {
	_, err := conn.ExecContext(ctx,
		`INSERT INTO approvals(id, run_id, task_id, kind, payload_json, risk,
		 status, requested_at, expires_at, decided_by, reason)
		 VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, '', '')`,
		a.ID, a.RunID, nullIfEmpty(a.TaskID), a.Kind, a.Payload, a.Risk,
		ApprovalPending, db.now(), nullIfEmpty(a.ExpiresAt))
	if err != nil {
		return fmt.Errorf("storage: create approval: %w", err)
	}
	return nil
}

// DecideApproval moves a pending approval to approved or rejected.
// Deciding twice or deciding a settled approval fails loudly. An expired
// approval can never be decided: expiry is enforced here so every caller
// (plan flow, skip flow, future CLI) fails closed on stale decisions.
// Engine code must go through the guarded decision flows (ApprovePlan,
// RequestReplan); calling this directly bypasses the run transition.
func (db *DB) DecideApproval(ctx context.Context, conn Conn, id, status, decidedBy, reason string) error {
	if status != ApprovalApproved && status != ApprovalRejected {
		return fmt.Errorf("storage: unknown approval decision %q", status)
	}
	appr, err := db.GetApproval(ctx, conn, id)
	if err != nil {
		return err
	}
	if appr.Status != ApprovalPending {
		return fmt.Errorf("storage: approval %s is not pending: %w", id, ErrNotFound)
	}
	if appr.ExpiresAt != "" {
		expires, err := time.Parse(time.RFC3339Nano, appr.ExpiresAt)
		if err != nil {
			return fmt.Errorf("storage: approval %s has an unreadable expiry: %w", id, err)
		}
		if !db.clock.Now().UTC().Before(expires) {
			return fmt.Errorf("storage: approval %s expired: %w", id, ErrNotFound)
		}
	}
	res, err := conn.ExecContext(ctx,
		`UPDATE approvals SET status = ?, decided_at = ?, decided_by = ?, reason = ?
		 WHERE id = ? AND status = ?`,
		status, db.now(), decidedBy, reason, id, ApprovalPending)
	if err != nil {
		return fmt.Errorf("storage: decide approval: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("storage: decide approval: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("storage: approval %s is not pending: %w", id, ErrNotFound)
	}
	return nil
}

// ExpireApproval marks a pending approval as expired. Expired approvals
// can never be decided; the run must move to blocked or cancelled through
// an explicit transition instead of silently dropping the request.
func (db *DB) ExpireApproval(ctx context.Context, conn Conn, id, decidedBy, reason string) error {
	res, err := conn.ExecContext(ctx,
		`UPDATE approvals SET status = ?, decided_at = ?, decided_by = ?, reason = ?
		 WHERE id = ? AND status = ?`,
		ApprovalExpired, db.now(), decidedBy, reason, id, ApprovalPending)
	if err != nil {
		return fmt.Errorf("storage: expire approval: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("storage: expire approval: %w", err)
	}
	if n == 0 {
		return fmt.Errorf("storage: approval %s is not pending: %w", id, ErrNotFound)
	}
	return nil
}

// GetApproval loads one approval.
func (db *DB) GetApproval(ctx context.Context, conn Conn, id string) (Approval, error) {
	a, err := scanApproval(conn.QueryRowContext(ctx,
		`SELECT id, run_id, COALESCE(task_id, ''), kind, payload_json, risk,
		        status, requested_at, COALESCE(decided_at, ''),
		        decided_by, reason, COALESCE(expires_at, '')
		 FROM approvals WHERE id = ?`, id).Scan)
	if err == sql.ErrNoRows {
		return a, ErrNotFound
	}
	if err != nil {
		return a, fmt.Errorf("storage: get approval: %w", err)
	}
	return a, nil
}

// ListApprovals returns the approvals of a run, newest first.
func (db *DB) ListApprovals(ctx context.Context, conn Conn, runID string) ([]Approval, error) {
	rows, err := conn.QueryContext(ctx,
		`SELECT id, run_id, COALESCE(task_id, ''), kind, payload_json, risk,
		        status, requested_at, COALESCE(decided_at, ''),
		        decided_by, reason, COALESCE(expires_at, '')
		 FROM approvals WHERE run_id = ? ORDER BY requested_at DESC, id DESC`, runID)
	if err != nil {
		return nil, fmt.Errorf("storage: list approvals: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []Approval
	for rows.Next() {
		a, err := scanApproval(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("storage: list approvals: %w", err)
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func scanApproval(scan func(dest ...any) error) (Approval, error) {
	var a Approval
	var taskID, decidedAt, expiresAt sql.NullString
	err := scan(&a.ID, &a.RunID, &taskID, &a.Kind, &a.Payload, &a.Risk,
		&a.Status, &a.Requested, &decidedAt, &a.DecidedBy, &a.Reason, &expiresAt)
	if err != nil {
		return a, err
	}
	a.TaskID = taskID.String
	a.DecidedAt = decidedAt.String
	a.ExpiresAt = expiresAt.String
	return a, nil
}
