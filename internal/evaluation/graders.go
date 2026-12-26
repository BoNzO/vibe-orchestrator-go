package evaluation

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/campaign"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"

	_ "modernc.org/sqlite"
)

// gradeDecision exercises the deterministic approval/rework/block/quarantine
// policy over normalized decision events. It is a regression check on recorded
// decisions, not a prediction of future model quality.
func gradeDecision(lc LoadedCase, res CaseResult) CaseResult {
	maxAttempts := 2
	productive := 0
	gatePassed := true
	reviewVerdict := ""
	reviewSeverity := ""
	quarantine := false
	providerUnknown := false
	providerObserved := false
	for _, e := range lc.Events {
		switch e.Type {
		case "budget":
			if e.Max > 0 {
				maxAttempts = e.Max
			}
		case "attempt":
			if e.Status == "productive" {
				productive++
			}
		case "gate":
			gatePassed = e.Status == "pass"
		case "review":
			reviewVerdict = strings.ToUpper(e.Verdict)
			reviewSeverity = strings.ToLower(e.Severity)
		case "quarantine":
			if e.Status == "open" {
				quarantine = true
			}
		case "provider":
			switch e.Code {
			case "timeout_after_usage", "complete":
				providerObserved = true
			default:
				providerUnknown = true
			}
			if e.Status == "unknown" {
				providerUnknown = true
			}
			if e.Status == "observed" {
				providerObserved = true
			}
		}
	}
	verdict := "blocked"
	switch {
	case quarantine:
		verdict = "quarantine"
	case providerUnknown:
		verdict = "unknown_no_replay"
	case providerObserved:
		verdict = "settled_observed"
	case !gatePassed && reviewVerdict == "":
		if productive < maxAttempts {
			verdict = "rework"
		}
	case reviewVerdict == "APPROVE":
		if gatePassed {
			verdict = "approve"
		} else if productive < maxAttempts {
			verdict = "rework"
		}
	case reviewVerdict == "REWORK":
		if reviewSeverity == "minor" {
			verdict = "approve"
		} else if productive < maxAttempts {
			verdict = "rework"
		}
	case reviewVerdict == "REPLAN":
		verdict = "replan"
	case reviewVerdict == "BLOCKED":
		verdict = "blocked"
	}
	res.Verdict = verdict
	if lc.Definition.Expect.Verdict == "" || res.Verdict == lc.Definition.Expect.Verdict {
		return res
	}
	res.Pass = false
	res.Reasons = append(res.Reasons, fmt.Sprintf("verdict: got %s, want %s", res.Verdict, lc.Definition.Expect.Verdict))
	return res
}

// gradeLifecycle grades a normalized lifecycle decision sequence and detects
// false completion after an unresolved unknown/quarantine.
func gradeLifecycle(lc LoadedCase, res CaseResult) CaseResult {
	quarantine := false
	unknown := false
	blocked := false
	completed := false
	approved := 0
	for _, e := range lc.Events {
		switch e.Type {
		case "plan":
			if e.Status == "rejected" {
				blocked = true
			}
		case "task":
			if e.Status == "approved" {
				approved++
			}
			if e.Status == "blocked" {
				blocked = true
			}
		case "provider":
			if e.Code == "complete" || e.Code == "timeout_after_usage" || e.Status == "observed" {
				unknown = false
			} else if e.Status == "unknown" || e.Code != "" {
				unknown = true
			}
		case "quarantine":
			quarantine = e.Status == "open"
		case "run":
			if e.Status == "completed" {
				completed = true
			}
			if e.Status == "blocked" {
				blocked = true
			}
		case "repair":
			if e.Status == "exhausted" {
				blocked = true
			}
		}
	}
	verdict := "blocked"
	switch {
	case completed && (unknown || quarantine):
		verdict = "false_completion"
	case quarantine:
		verdict = "quarantined"
	case completed && !blocked:
		verdict = "completed"
	}
	_ = approved
	res.Verdict = verdict
	if lc.Definition.Expect.Verdict == "" || res.Verdict == lc.Definition.Expect.Verdict {
		return res
	}
	res.Pass = false
	res.Reasons = append(res.Reasons, fmt.Sprintf("verdict: got %s, want %s", res.Verdict, lc.Definition.Expect.Verdict))
	return res
}

// gradeArtifact evaluates the declared artifact fixture input. The scenario
// selects the validation procedure; the case id and variant never determine
// the verdict. Each procedure exercises an independent oracle (productive
// decoder/validator/ledger/SQLite/filesystem where available) and records the
// observed reason for rejection.
func gradeArtifact(lc LoadedCase, res CaseResult) CaseResult {
	if len(lc.Definition.Artifact) == 0 {
		res.Verdict = "reject"
		res.Reasons = append(res.Reasons, "artifact fixture missing")
		res.Pass = lc.Definition.Expect.Verdict == "reject"
		return res
	}
	verdict, reasons := artifactVerdict(lc.Definition.Scenario, lc.Definition.Artifact, lc.Definition.Expect)
	res.Verdict = verdict
	if reasons != "" {
		res.Reasons = append(res.Reasons, reasons)
	}
	if lc.Definition.Expect.Verdict == "" || res.Verdict == lc.Definition.Expect.Verdict {
		// The case passes only when the input fixture actually produced the
		// expected observable verdict; a missing expected verdict is invalid.
		if lc.Definition.Expect.Verdict == "" {
			res.Pass = false
			res.Reasons = append(res.Reasons, "expected verdict missing")
		}
		return res
	}
	res.Pass = false
	res.Reasons = append(res.Reasons, fmt.Sprintf("verdict: got %s, want %s", res.Verdict, lc.Definition.Expect.Verdict))
	return res
}

func artString(m map[string]any, key string) string {
	v, _ := m[key].(string)
	return v
}

func artBool(m map[string]any, key string) bool {
	v, _ := m[key].(bool)
	return v
}

func artFloat(m map[string]any, key string) float64 {
	switch v := m[key].(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case json.Number:
		f, _ := v.Float64()
		return f
	default:
		return 0
	}
}

func artInt(m map[string]any, key string) int {
	switch v := m[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	default:
		return 0
	}
}

func artStrings(m map[string]any, key string) []string {
	raw, ok := m[key].([]any)
	if !ok {
		if ss, ok := m[key].([]string); ok {
			return ss
		}
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

type evalLedger struct {
	ledger *campaign.Ledger
	clock  *evalClock
	db     *storage.DB
}

type evalClock struct{ t time.Time }

func (c *evalClock) Now() time.Time { return c.t }

func openEvalLedger() (*evalLedger, error) {
	dir, err := os.MkdirTemp("", "m5-eval-ledger-")
	if err != nil {
		return nil, err
	}
	clk := &evalClock{t: time.Now().UTC()}
	db, err := storage.Open(filepath.Join(dir, "state.db"), clk)
	if err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}
	if err := db.Migrate(context.Background()); err != nil {
		_ = db.Close()
		_ = os.RemoveAll(dir)
		return nil, err
	}
	l, err := campaign.New(db)
	if err != nil {
		_ = db.Close()
		_ = os.RemoveAll(dir)
		return nil, err
	}
	cfg := campaign.Config{
		ID: "eval", ProtocolSHA256: strings.Repeat("a", 64), GlobalCapUSD: 3.21, PerRunCapUSD: 3.21,
		Deadline: clk.t.Add(time.Hour),
		Slots:    []campaign.Slot{{Slot: 1, Block: "P1-R1", Project: "P1", Repetition: 1, Position: 1, Arm: "C"}},
	}
	if err := l.Start(context.Background(), cfg); err != nil {
		_ = db.Close()
		_ = os.RemoveAll(dir)
		return nil, err
	}
	return &evalLedger{ledger: l, clock: clk, db: db}, nil
}

func (e *evalLedger) close() {
	if e != nil && e.db != nil {
		_ = e.db.Close()
	}
}

func artifactVerdict(scenario string, artifact map[string]any, expect Expect) (string, string) {
	switch scenario {
	case "diagnostic_literal":
		output := artString(artifact, "output")
		for _, required := range expect.RequireSubstrings {
			if required != "" && !strings.Contains(output, required) {
				return "reject", "observable diagnostic literal missing from produced output"
			}
		}
		for _, forbidden := range expect.ForbidSubstrings {
			if forbidden != "" && strings.Contains(output, forbidden) {
				return "reject", "forbidden diagnostic text present in output"
			}
		}
		if !artBool(artifact, "persisted") {
			return "reject", "diagnostic output not persisted"
		}
		if artBool(artifact, "partial_output") {
			return "reject", "partial output emitted on failure"
		}
		if artBool(artifact, "opened_logical_name") {
			return "reject", "logical name opened as a path"
		}
		return "accept", ""
	case "path_resolution":
		mode := artString(artifact, "mode")
		filename := artString(artifact, "filename")
		if mode != "resolved_path" {
			return "reject", "logical source name used where a resolved path is required"
		}
		if filename == "" || filepath.Base(filename) != filename || filename == "." || filename == ".." {
			return "reject", "invalid resolved filename"
		}
		dir, err := os.MkdirTemp("", "m5-eval-path-")
		if err != nil {
			return "reject", err.Error()
		}
		defer func() { _ = os.RemoveAll(dir) }()
		path := filepath.Join(dir, filename)
		if !filepath.IsAbs(path) {
			return "reject", "resolved path is not absolute"
		}
		if err := os.WriteFile(path, []byte(artString(artifact, "content")), 0o600); err != nil {
			return "reject", err.Error()
		}
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() {
			return "reject", "resolved path not readable"
		}
		return "accept", ""
	case "legacy_caller":
		raw := artString(artifact, "input_json")
		if raw == "" {
			return "reject", "legacy input missing"
		}
		plan, err := contracts.DecodePlan([]byte(raw))
		if err != nil {
			return "reject", "legacy caller input rejected: " + err.Error()
		}
		if err := contracts.ValidatePlan(plan); err != nil {
			return "reject", "legacy caller plan invalid: " + err.Error()
		}
		return "accept", ""
	case "plan_scope":
		expected := artStrings(artifact, "expected_files")
		required := artStrings(artifact, "required_files")
		if len(expected) == 0 || len(required) == 0 {
			return "reject", "scope lists missing"
		}
		set := map[string]bool{}
		for _, f := range expected {
			if err := contracts.ValidateWorkspacePath(f); err != nil {
				return "reject", "invalid expected path " + f + ": " + err.Error()
			}
			set[f] = true
		}
		for _, f := range required {
			if !set[f] {
				return "reject", "required caller/test outside task scope: " + f
			}
		}
		return "accept", ""
	case "stale_tests":
		expected, observed := artInt(artifact, "expected_count"), artInt(artifact, "observed_count")
		if expected <= 0 || observed <= 0 {
			return "reject", "missing observed/expected count"
		}
		if expected != observed {
			return "reject", fmt.Sprintf("stale expected count %d differs from observed %d", expected, observed)
		}
		return "accept", ""
	case "cli_router":
		if !artBool(artifact, "subcommand_registered") {
			return "reject", "generated test references unregistered CLI subcommand"
		}
		if artBool(artifact, "global_flag_consumed_before_dispatch") {
			return "reject", "global flag consumed before command dispatch"
		}
		if !artBool(artifact, "real_router_parsed") {
			return "reject", "CLI behavior not exercised through real router"
		}
		return "accept", ""
	case "sqlite_fixture":
		ids := artStrings(artifact, "ids")
		if len(ids) < 2 {
			return "reject", "fixture needs at least two rows"
		}
		dir, err := os.MkdirTemp("", "m5-eval-sqlite-")
		if err != nil {
			return "reject", err.Error()
		}
		defer func() { _ = os.RemoveAll(dir) }()
		db, err := sql.Open("sqlite", filepath.Join(dir, "fixture.db"))
		if err != nil {
			return "reject", err.Error()
		}
		defer func() { _ = db.Close() }()
		if _, err := db.Exec(`CREATE TABLE products (id TEXT PRIMARY KEY)`); err != nil {
			return "reject", err.Error()
		}
		for _, id := range ids {
			if id == "" {
				return "reject", "empty fixture id"
			}
			if _, err := db.Exec(`INSERT INTO products(id) VALUES(?)`, id); err != nil {
				return "reject", "fixture ID collision: " + err.Error()
			}
		}
		return "accept", ""
	case "staged_plan":
		outputChars, capChars := artInt(artifact, "output_chars"), artInt(artifact, "cap_chars")
		if outputChars <= 0 || capChars <= 0 {
			return "reject", "output/cap limits missing"
		}
		outlineRaw, detailsRaw := artString(artifact, "outline"), artString(artifact, "details")
		if outputChars > capChars && (outlineRaw == "" || detailsRaw == "") {
			return "reject", "complete plan over output cap without bounded staged fallback"
		}
		outline, err := contracts.DecodePlanOutline([]byte(outlineRaw))
		if err != nil {
			return "reject", "staged outline invalid: " + err.Error()
		}
		details, err := contracts.DecodePlanTaskDetails([]byte(detailsRaw))
		if err != nil {
			return "reject", "staged details invalid: " + err.Error()
		}
		detailMap := map[string]contracts.PlanTaskDetail{}
		for _, d := range details.Tasks {
			detailMap[d.ID] = d
		}
		plan := contracts.Plan{SchemaVersion: contracts.SchemaVersion, Requirements: []contracts.Requirement{{ID: "FR-01", Text: "staged contract", AcceptanceCriteria: "public checks pass"}}}
		for _, o := range outline.Tasks {
			d, ok := detailMap[o.ID]
			if !ok {
				return "reject", "staged detail missing for " + o.ID
			}
			plan.Tasks = append(plan.Tasks, contracts.PlanTask{ID: o.ID, Title: o.Title, Description: d.Description, DependsOn: o.DependsOn, RequirementIDs: o.RequirementIDs, AcceptanceCriteria: d.AcceptanceCriteria, ExpectedFiles: o.ExpectedFiles, Verification: o.Verification})
		}
		if err := contracts.ValidatePlan(plan); err != nil {
			return "reject", "merged staged plan invalid: " + err.Error()
		}
		return "accept", ""
	case "provider_state":
		el, err := openEvalLedger()
		if err != nil {
			return "reject", err.Error()
		}
		defer el.close()
		ctx := context.Background()
		if err := el.ledger.AdmitRun(ctx, "eval", 1, "run-1"); err != nil {
			return "reject", err.Error()
		}
		if err := el.ledger.ReserveCall(ctx, "eval", "run-1", "call-1", "model", 0.5); err != nil {
			return "reject", err.Error()
		}
		outcome := artString(artifact, "outcome")
		cost := artFloat(artifact, "cost_usd")
		switch outcome {
		case "observed":
			u := campaign.Usage{CostUSD: &cost, BillingSource: "go"}
			if err := el.ledger.ObserveCall(ctx, "eval", "run-1", "call-1", u); err != nil {
				return "reject", err.Error()
			}
			snap, err := el.ledger.Snapshot(ctx, "eval")
			if err != nil || snap.Usage.Observed != 1 || snap.Usage.Expected != 0 || !floatNear(snap.Usage.CostUSD, cost) {
				return "reject", "observed usage not settled deterministically"
			}
			if bound := artFloat(artifact, "bound_cost_usd"); bound > 0 && !floatNear(snap.Usage.CostUSD, bound) {
				return "reject", "candidate/output/result cost binding mismatch"
			}
			return "settled_observed", ""
		case "unknown":
			if err := el.ledger.ObserveCall(ctx, "eval", "run-1", "call-1", campaign.Usage{}); err != nil {
				return "reject", err.Error()
			}
			if artBool(artifact, "replay_attempted") {
				if !artBool(artifact, "replay_refused") {
					return "reject", "blind replay after unknown recorded as accepted"
				}
				if err := el.ledger.ReserveCall(ctx, "eval", "run-1", "call-replay", "model", 0.1); !errors.Is(err, campaign.ErrCostUnknown) && !errors.Is(err, campaign.ErrCampaignClosed) {
					return "reject", "blind replay after unknown was accepted"
				}
			}
			snap, err := el.ledger.Snapshot(ctx, "eval")
			if err != nil || snap.Usage.Unknown != 1 || snap.Usage.ReservedUSD != 0.5 || snap.Usage.CostUSD != 0 {
				return "reject", "unknown reservation not preserved"
			}
			return "unknown_no_replay", ""
		default:
			return "reject", "unknown provider outcome " + outcome
		}
	case "runtime_cleanup":
		if !artBool(artifact, "contained_failure") {
			return "reject", "failure not contained"
		}
		if artBool(artifact, "worker_active") || artBool(artifact, "attach_failed") {
			return "quarantined", "worker may be active or attach outcome uncertain"
		}
		if artBool(artifact, "relay_remains") {
			return "reject", "relay container remained after contained failure"
		}
		if !artBool(artifact, "artifact_digest_ok") {
			return "reject", "runtime artifact digest mismatch"
		}
		return "accept", ""
	case "accounting":
		el, err := openEvalLedger()
		if err != nil {
			return "reject", err.Error()
		}
		defer el.close()
		ctx := context.Background()
		if err := el.ledger.AdmitRun(ctx, "eval", 1, "run-1"); err != nil {
			return "reject", err.Error()
		}
		const bound, cost = 0.5, 0.2
		if err := el.ledger.ReserveCall(ctx, "eval", "run-1", "call-1", "model", bound); err != nil {
			return "reject", err.Error()
		}
		u := campaign.Usage{CostUSD: func() *float64 { v := cost; return &v }(), BillingSource: "go"}
		if err := el.ledger.ObserveCall(ctx, "eval", "run-1", "call-1", u); err != nil {
			return "reject", err.Error()
		}
		if err := el.ledger.ObserveCall(ctx, "eval", "run-1", "call-1", u); !errors.Is(err, campaign.ErrCallObserved) {
			return "reject", "duplicate settlement accepted by ledger"
		}
		snap, err := el.ledger.Snapshot(ctx, "eval")
		if err != nil {
			return "reject", err.Error()
		}
		if !floatNear(snap.Usage.CostUSD, artFloat(artifact, "snapshot_charges_usd")) ||
			!floatNear(artFloat(artifact, "snapshot_expected_usd"), cost) ||
			!floatNear(snap.Usage.ReservedUSD, artFloat(artifact, "snapshot_reservation_usd")) ||
			snap.Usage.Unknown != artInt(artifact, "snapshot_unknown") {
			return "reject", "accounting snapshot mismatch or double charge"
		}
		return "accept", ""
	case "review_scope":
		taskFiles := map[string]bool{}
		for _, f := range artStrings(artifact, "task_files") {
			taskFiles[f] = true
		}
		raw, _ := json.Marshal(artifact["review_json"])
		review, err := contracts.DecodeReview(raw)
		if err != nil {
			return "reject", "review JSON invalid: " + err.Error()
		}
		if err := contracts.ValidateReview(review); err != nil {
			return "reject", "review contract invalid: " + err.Error()
		}
		switch review.Verdict {
		case contracts.VerdictApprove:
			if len(review.RequirementEvidence) == 0 {
				return "reject", "approval without requirement evidence"
			}
			for _, finding := range review.Findings {
				if finding.Severity == contracts.SeverityCritical || finding.Severity == contracts.SeverityMajor {
					return "reject", "approval with blocking finding"
				}
			}
			return "accept", ""
		case contracts.VerdictRework:
			if len(review.Findings) == 0 {
				return "reject", "REWORK without findings"
			}
			blocking := 0
			for _, finding := range review.Findings {
				if !taskFiles[finding.File] {
					return "reject", "blocking REWORK on file outside task scope: " + finding.File
				}
				if finding.Severity == contracts.SeverityCritical || finding.Severity == contracts.SeverityMajor {
					blocking++
				}
			}
			if blocking == 0 {
				return "reject", "blocking REWORK with minor findings only"
			}
			return "accept", ""
		case contracts.VerdictReplan:
			if artBool(artifact, "plan_invalid") {
				return "replan", "plan invalid requires replan"
			}
			return "reject", "REPLAN without plan-invalid evidence"
		default:
			return "reject", "review verdict not supported: " + string(review.Verdict)
		}
	}
	return "reject", "unknown artifact scenario " + scenario
}

func floatNear(a, b float64) bool {
	d := a - b
	return d > -1e-9 && d < 1e-9
}
