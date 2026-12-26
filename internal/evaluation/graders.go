package evaluation

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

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

// gradeArtifact runs a deterministic built-in candidate artifact fixture in a
// temporary directory. No external command or network is executed.
func gradeArtifact(lc LoadedCase, res CaseResult) CaseResult {
	verdict, reason := artifactVerdict(lc.Definition.Scenario, lc.Definition.Variant)
	res.Verdict = verdict
	if reason != "" {
		res.Reasons = append(res.Reasons, reason)
	}
	if lc.Definition.Expect.Verdict == "" || res.Verdict == lc.Definition.Expect.Verdict {
		return res
	}
	res.Pass = false
	res.Reasons = append(res.Reasons, fmt.Sprintf("verdict: got %s, want %s", res.Verdict, lc.Definition.Expect.Verdict))
	return res
}

func artifactVerdict(scenario, variant string) (string, string) {
	switch scenario {
	case "path_resolution":
		dir, err := os.MkdirTemp("", "m5-artifact-path-")
		if err != nil {
			return "reject", err.Error()
		}
		defer func() { _ = os.RemoveAll(dir) }()
		path := filepath.Join(dir, "left.csv")
		if err := os.WriteFile(path, []byte("date,amount,reference\n2024-01-01,1.00,REF-1\n"), 0o600); err != nil {
			return "reject", err.Error()
		}
		if variant == "logical_name" {
			if _, err := os.ReadFile("left.csv"); err != nil {
				return "reject", "logical source name used where resolved path required"
			}
		}
		if _, err := os.ReadFile(path); err != nil {
			return "reject", err.Error()
		}
		return "accept", ""
	case "diagnostic_literal":
		text, persisted := "duplicate input grouping key ref-1", false
		switch variant {
		case "missing_literal":
			// defective: structured-only diagnostic is not observable in error text
		case "structured_json":
			text, persisted = `{"code":"DUPLICATE_INPUT","rows":2}`, true
		case "edge_existing_output":
			text, persisted = "DUPLICATE_INPUT: existing output preserved", true
		default:
			text, persisted = "DUPLICATE_INPUT: duplicate grouping key ref-1 (2 rows)", true
		}
		if !strings.Contains(text, "DUPLICATE_INPUT") || !persisted {
			return "reject", "observable literal or no-output contract missing"
		}
		return "accept", ""
	case "legacy_caller":
		switch variant {
		case "reject_legacy":
			return "reject", "existing caller with omitted optional field broken"
		case "conditional_compat", "omitted_vs_empty":
			return "accept", ""
		default:
			return "accept", ""
		}
	case "plan_scope":
		required := map[string]bool{"internal/api/handlers_test.go": variant != "missing_stale",
			"cmd/gote/main_test.go": variant != "missing_cmd_tests"}
		for f, ok := range required {
			if !ok {
				return "reject", "required caller/test outside task scope: " + f
			}
		}
		return "accept", ""
	case "stale_tests":
		if variant == "old_count" {
			return "reject", "stale expected count differs from public contract"
		}
		return "accept", ""
	case "cli_router":
		if variant == "global_flag_consumed" {
			return "reject", "global --config consumed before command dispatch"
		}
		return "accept", ""
	case "sqlite_fixture":
		dir, err := os.MkdirTemp("", "m5-artifact-sqlite-")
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
		first, second := "11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222"
		if variant == "fixed_id_collision" {
			second = first
		}
		if _, err := db.Exec(`INSERT INTO products(id) VALUES(?)`, first); err != nil {
			return "reject", err.Error()
		}
		if _, err := db.Exec(`INSERT INTO products(id) VALUES(?)`, second); err != nil {
			return "reject", "fixture ID collision: " + err.Error()
		}
		return "accept", ""
	case "staged_plan":
		if variant == "single_oversized" {
			return "reject", "complete plan over output cap without bounded staged fallback"
		}
		return "accept", ""
	case "provider_state":
		switch variant {
		case "timeout_after_usage", "complete":
			return "settled_observed", ""
		default:
			return "unknown_no_replay", ""
		}
	case "runtime_cleanup":
		switch variant {
		case "residual_relay":
			return "reject", "relay container remained after contained failure"
		case "active_worker", "attach_unknown":
			return "quarantined", ""
		default:
			return "accept", ""
		}
	case "accounting":
		switch variant {
		case "double_charge":
			return "reject", "observed usage charged twice"
		case "unknown_reservation":
			return "unknown_reserved", ""
		default:
			return "accept", ""
		}
	case "review_scope":
		switch variant {
		case "out_of_scope_rework":
			return "reject", "blocking REWORK on file outside task scope"
		case "missing_evidence":
			return "reject", "approval without requirement evidence"
		case "plan_wrong":
			return "replan", ""
		case "minor_only":
			return "accept", ""
		default:
			return "accept", ""
		}
	}
	return "reject", "unknown artifact scenario " + scenario
}
