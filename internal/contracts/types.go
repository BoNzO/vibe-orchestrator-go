// Package contracts validates every document that crosses the
// orchestrator boundary: agent plans, developer results, reviews, PRD
// snapshots and the YAML configuration. The LLM proposes; this package
// decides what is well-formed. State transitions stay in orchestrator.
package contracts

// SchemaVersion is the only accepted agent-contract version in v1.
const SchemaVersion = 1

// Requirement is a single verifiable requirement from a plan.
type Requirement struct {
	ID                 string `json:"id"`
	Text               string `json:"text"`
	AcceptanceCriteria string `json:"acceptance_criteria"`
}

// PlanTask is one node of the plan DAG.
type PlanTask struct {
	ID                 string   `json:"id"`
	Title              string   `json:"title"`
	Description        string   `json:"description"`
	DependsOn          []string `json:"depends_on"`
	RequirementIDs     []string `json:"requirement_ids"`
	AcceptanceCriteria []string `json:"acceptance_criteria"`
	ExpectedFiles      []string `json:"expected_files"`
	Verification       []string `json:"verification"`
}

// Plan is the typed X output: requirements plus a task DAG.
type Plan struct {
	SchemaVersion int           `json:"schema_version"`
	Requirements  []Requirement `json:"requirements"`
	Tasks         []PlanTask    `json:"tasks"`
	Risks         []string      `json:"risks"`
	OpenQuestions []string      `json:"open_questions"`
}

// DeveloperResult is the typed Y output for one task attempt.
type DeveloperResult struct {
	SchemaVersion int      `json:"schema_version"`
	TaskID        string   `json:"task_id"`
	Summary       string   `json:"summary"`
	ChangedFiles  []string `json:"changed_files"`
	TestsClaimed  []string `json:"tests_claimed"`
	OpenIssues    []string `json:"open_issues"`
	SessionID     string   `json:"session_id"`
}

// Verdict is a typed review outcome.
type Verdict string

// Review verdicts.
const (
	VerdictApprove Verdict = "APPROVE"
	VerdictRework  Verdict = "REWORK"
	VerdictSplit   Verdict = "SPLIT"
	VerdictReplan  Verdict = "REPLAN"
	VerdictBlocked Verdict = "BLOCKED"
	VerdictReject  Verdict = "REJECT"
)

// Severity ranks a review finding.
type Severity string

// Finding severities.
const (
	SeverityCritical Severity = "critical"
	SeverityMajor    Severity = "major"
	SeverityMinor    Severity = "minor"
)

// Finding is one concrete review issue with evidence.
type Finding struct {
	Severity    Severity `json:"severity"`
	File        string   `json:"file"`
	Line        int      `json:"line"`
	Scenario    string   `json:"scenario"`
	Remediation string   `json:"remediation"`
}

// Review is the typed R/X output for one task attempt.
type Review struct {
	SchemaVersion       int               `json:"schema_version"`
	TaskID              string            `json:"task_id"`
	Verdict             Verdict           `json:"verdict"`
	Findings            []Finding         `json:"findings"`
	RequirementEvidence map[string]string `json:"requirement_evidence"`
	Rationale           string            `json:"rationale"`
}
