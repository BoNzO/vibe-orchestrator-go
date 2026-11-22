package contracts

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
)

// DecodePlan validates data against the plan schema, then strictly decodes
// and semantically validates it. Unknown fields are rejected. Agent
// output need not be bare JSON: prose and one markdown fence around the
// single document are tolerated, but anything else (no document, two
// documents) is rejected, never guessed.
func DecodePlan(data []byte) (Plan, error) {
	var p Plan
	doc, err := ExtractJSONDocument(data)
	if err != nil {
		return p, err
	}
	if err := checkSchema("plan", doc); err != nil {
		return p, err
	}
	if err := strictDecode(doc, &p); err != nil {
		return p, err
	}
	if err := ValidatePlan(p); err != nil {
		return p, err
	}
	return p, nil
}

// DecodeDeveloperResult validates and decodes a Y result document.
// Prose and one fence around the single document are tolerated as in
// DecodePlan.
func DecodeDeveloperResult(data []byte) (DeveloperResult, error) {
	var r DeveloperResult
	doc, err := ExtractJSONDocument(data)
	if err != nil {
		return r, err
	}
	if err := checkSchema("developer", doc); err != nil {
		return r, err
	}
	if err := strictDecode(doc, &r); err != nil {
		return r, err
	}
	if err := ValidateDeveloperResult(r); err != nil {
		return r, err
	}
	return r, nil
}

// DecodeReview validates and decodes an R/X review document. Prose and
// one fence around the single document are tolerated as in DecodePlan.
func DecodeReview(data []byte) (Review, error) {
	var r Review
	doc, err := ExtractJSONDocument(data)
	if err != nil {
		return r, err
	}
	if err := checkSchema("review", doc); err != nil {
		return r, err
	}
	if err := strictDecode(doc, &r); err != nil {
		return r, err
	}
	if err := ValidateReview(r); err != nil {
		return r, err
	}
	return r, nil
}

func strictDecode(data []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return FieldError{Path: "$", Reason: "malformed JSON: " + err.Error()}
	}
	// dec.More is only meaningful inside arrays/objects; a second Decode
	// against io.EOF is the reliable trailing-data check at top level.
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return FieldError{Path: "$", Reason: "trailing data after JSON document"}
	}
	return nil
}

var requirementIDPattern = regexp.MustCompile(`^(FR|NFR)-[0-9]{2,}$`)

// ValidatePlan enforces structural and semantic rules. Cycle detection is
// owned by the orchestrator DAG, which is the single place for graph logic.
func ValidatePlan(p Plan) error {
	var errs ValidationErrors
	add := func(path, reason string) {
		errs = append(errs, FieldError{Path: path, Reason: reason})
	}
	if p.SchemaVersion != SchemaVersion {
		add("schema_version", fmt.Sprintf("must be %d", SchemaVersion))
	}
	if len(p.Requirements) == 0 {
		add("requirements", "at least one requirement is required")
	}
	reqIDs := map[string]bool{}
	for i, r := range p.Requirements {
		path := fmt.Sprintf("requirements[%d]", i)
		if !requirementIDPattern.MatchString(r.ID) {
			add(path+".id", "must match FR-## or NFR-## (e.g. FR-01)")
		}
		if reqIDs[r.ID] {
			add(path+".id", "duplicate requirement id")
		}
		reqIDs[r.ID] = true
		if r.Text == "" {
			add(path+".text", "must not be empty")
		}
		if r.AcceptanceCriteria == "" {
			add(path+".acceptance_criteria", "must not be empty")
		}
	}
	if len(p.Tasks) == 0 {
		add("tasks", "at least one task is required")
	}
	taskIDs := map[string]bool{}
	for i, t := range p.Tasks {
		path := fmt.Sprintf("tasks[%d]", i)
		if t.ID == "" {
			add(path+".id", "must not be empty")
		}
		if taskIDs[t.ID] {
			add(path+".id", "duplicate task id")
		}
		taskIDs[t.ID] = true
		if t.Title == "" {
			add(path+".title", "must not be empty")
		}
		seenDep := map[string]bool{}
		for _, dep := range t.DependsOn {
			switch {
			case dep == "":
				add(path+".depends_on", "dependency must not be empty")
			case dep == t.ID:
				add(path+".depends_on", "task cannot depend on itself")
			case seenDep[dep]:
				add(path+".depends_on", fmt.Sprintf("duplicate dependency %q", dep))
			case !taskIDs[dep] && !dependsOnLater(p.Tasks, i, dep):
				add(path+".depends_on", fmt.Sprintf("unknown task %q", dep))
			}
			seenDep[dep] = true
		}
		if len(t.RequirementIDs) == 0 {
			add(path+".requirement_ids", "at least one requirement mapping is required")
		}
		for _, rid := range t.RequirementIDs {
			if !reqIDs[rid] {
				add(path+".requirement_ids", fmt.Sprintf("unknown requirement %q", rid))
			}
		}
		if len(t.AcceptanceCriteria) == 0 {
			add(path+".acceptance_criteria", "at least one criterion is required")
		}
		if len(t.ExpectedFiles) == 0 {
			add(path+".expected_files", "at least one expected file is required")
		}
		for i, f := range t.ExpectedFiles {
			if err := ValidateWorkspacePath(f); err != nil {
				add(fmt.Sprintf("%s.expected_files[%d]", path, i), err.Error())
			}
		}
		if len(t.Verification) == 0 {
			add(path+".verification", "at least one verification step is required")
		}
	}
	// Every plan requirement must be mapped to at least one task:
	// declaring a requirement without implementing it fails coverage.
	covered := map[string]bool{}
	for _, t := range p.Tasks {
		for _, rid := range t.RequirementIDs {
			covered[rid] = true
		}
	}
	for id := range reqIDs {
		if !covered[id] {
			add("tasks", "requirement "+id+" is declared but mapped to no task")
		}
	}
	return errs.Valid()
}

// dependsOnLater reports whether dep names a task declared after index i,
// so forward references are accepted while unknown names are rejected.
func dependsOnLater(tasks []PlanTask, i int, dep string) bool {
	for _, t := range tasks[i+1:] {
		if t.ID == dep {
			return true
		}
	}
	return false
}

// ValidateDeveloperResult enforces Y result rules. File existence and claim
// truthfulness are verified independently by the gate runner, never here.
func ValidateDeveloperResult(r DeveloperResult) error {
	var errs ValidationErrors
	add := func(path, reason string) {
		errs = append(errs, FieldError{Path: path, Reason: reason})
	}
	if r.SchemaVersion != SchemaVersion {
		add("schema_version", fmt.Sprintf("must be %d", SchemaVersion))
	}
	if r.TaskID == "" {
		add("task_id", "must not be empty")
	}
	if r.Summary == "" {
		add("summary", "must not be empty")
	}
	for i, f := range r.ChangedFiles {
		if err := ValidateWorkspacePath(f); err != nil {
			add(fmt.Sprintf("changed_files[%d]", i), err.Error())
		}
	}
	if r.SessionID == "" {
		add("session_id", "must not be empty")
	}
	return errs.Valid()
}

// ValidateReview enforces review rules. Verdict CONSEQUENCES
// (approve/rework/...) are decided by the orchestrator, never here.
func ValidateReview(r Review) error {
	var errs ValidationErrors
	add := func(path, reason string) {
		errs = append(errs, FieldError{Path: path, Reason: reason})
	}
	if r.SchemaVersion != SchemaVersion {
		add("schema_version", fmt.Sprintf("must be %d", SchemaVersion))
	}
	if r.TaskID == "" {
		add("task_id", "must not be empty")
	}
	switch r.Verdict {
	case VerdictApprove, VerdictRework, VerdictSplit, VerdictReplan, VerdictBlocked, VerdictReject:
	default:
		add("verdict", fmt.Sprintf("unknown verdict %q", r.Verdict))
	}
	for i, f := range r.Findings {
		path := fmt.Sprintf("findings[%d]", i)
		switch f.Severity {
		case SeverityCritical, SeverityMajor, SeverityMinor:
		default:
			add(path+".severity", fmt.Sprintf("unknown severity %q", f.Severity))
		}
		if f.File == "" {
			add(path+".file", "must not be empty")
		}
		if f.Line < 0 {
			add(path+".line", "must be >= 0 (0 = file level)")
		}
		if f.Scenario == "" {
			add(path+".scenario", "must not be empty")
		}
		if f.Remediation == "" {
			add(path+".remediation", "must not be empty")
		}
	}
	if r.Rationale == "" {
		add("rationale", "must not be empty")
	}
	return errs.Valid()
}

// CheckCoverage requires the plan to cover exactly the requirement IDs
// extracted from the PRD snapshot: no missing, no invented requirements.
func CheckCoverage(prdIDs []string, plan []Requirement) error {
	var errs ValidationErrors
	planned := map[string]bool{}
	for _, r := range plan {
		planned[r.ID] = true
	}
	for _, id := range prdIDs {
		if !planned[id] {
			errs = append(errs, FieldError{Path: "requirements", Reason: "missing PRD requirement " + id})
		}
	}
	want := map[string]bool{}
	for _, id := range prdIDs {
		want[id] = true
	}
	for _, r := range plan {
		if !want[r.ID] {
			errs = append(errs, FieldError{Path: "requirements", Reason: "plan invents requirement " + r.ID})
		}
	}
	return errs.Valid()
}
