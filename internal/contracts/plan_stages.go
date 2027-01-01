package contracts

import (
	"fmt"
	"unicode/utf8"
)

const (
	// Bounded detail limits keep staged planning concise so each downstream
	// developer prompt stays small enough for one bounded model turn.
	PlanDetailMaxDescription = 512
	PlanDetailMaxCriteria    = 4
	PlanDetailMaxCriterion   = 160
	PlanDetailMaxTotal       = 900
)

// PlanTaskOutline is the bounded outline of one task: operational metadata
// needed for the DAG, ownership and checks, without the verbose prose that
// is supplied by later bounded detail stages.
type PlanTaskOutline struct {
	ID             string   `json:"id"`
	Title          string   `json:"title"`
	DependsOn      []string `json:"depends_on"`
	RequirementIDs []string `json:"requirement_ids"`
	ExpectedFiles  []string `json:"expected_files"`
	Verification   []string `json:"verification"`
}

// PlanOutline is the first bounded planning stage: task metadata only.
// Requirements come deterministically from the canonical PRD; details are
// merged into a complete Plan and validated by the normal acceptance path.
type PlanOutline struct {
	SchemaVersion int               `json:"schema_version"`
	Tasks         []PlanTaskOutline `json:"tasks"`
}

// PlanTaskDetail carries the prose fields of one task in a bounded detail
// stage.
type PlanTaskDetail struct {
	ID                 string   `json:"id"`
	Description        string   `json:"description"`
	AcceptanceCriteria []string `json:"acceptance_criteria"`
}

// PlanTaskDetails is one bounded detail chunk. It names exactly the task IDs
// requested by the controller.
type PlanTaskDetails struct {
	SchemaVersion int              `json:"schema_version"`
	Tasks         []PlanTaskDetail `json:"tasks"`
}

// DecodePlanOutline validates and decodes the bounded outline stage.
func DecodePlanOutline(data []byte) (PlanOutline, error) {
	var o PlanOutline
	doc, err := ExtractJSONDocument(data)
	if err != nil {
		return o, err
	}
	if err := checkSchema("plan-outline", doc); err != nil {
		return o, err
	}
	if err := strictDecode(doc, &o); err != nil {
		return o, err
	}
	if err := ValidatePlanOutline(o); err != nil {
		return o, err
	}
	return o, nil
}

// DecodePlanTaskDetails validates and decodes one bounded detail chunk.
func DecodePlanTaskDetails(data []byte) (PlanTaskDetails, error) {
	var d PlanTaskDetails
	doc, err := ExtractJSONDocument(data)
	if err != nil {
		return d, err
	}
	if err := checkSchema("plan-details", doc); err != nil {
		return d, err
	}
	if err := strictDecode(doc, &d); err != nil {
		return d, err
	}
	if err := ValidatePlanTaskDetails(d); err != nil {
		return d, err
	}
	return d, nil
}

// ValidatePlanOutline enforces the tasks-only outline structure with the same
// path and dependency rules as full plans.
func ValidatePlanOutline(o PlanOutline) error {
	var errs ValidationErrors
	add := func(path, reason string) {
		errs = append(errs, FieldError{Path: path, Reason: reason})
	}
	if o.SchemaVersion != SchemaVersion {
		add("schema_version", fmt.Sprintf("must be %d", SchemaVersion))
	}
	if len(o.Tasks) == 0 {
		add("tasks", "at least one task is required")
	}
	taskIDs := map[string]bool{}
	for i, t := range o.Tasks {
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
			case !taskIDs[dep] && !outlineDependsOnLater(o.Tasks, i, dep):
				add(path+".depends_on", fmt.Sprintf("unknown task %q", dep))
			}
			seenDep[dep] = true
		}
		if len(t.RequirementIDs) == 0 {
			add(path+".requirement_ids", "at least one requirement mapping is required")
		}
		seenReq := map[string]bool{}
		for _, rid := range t.RequirementIDs {
			if rid == "" {
				add(path+".requirement_ids", "requirement id must not be empty")
			}
			if seenReq[rid] {
				add(path+".requirement_ids", fmt.Sprintf("duplicate requirement %q", rid))
			}
			seenReq[rid] = true
		}
		if len(t.ExpectedFiles) == 0 {
			add(path+".expected_files", "at least one expected file is required")
		}
		for j, f := range t.ExpectedFiles {
			if err := ValidateWorkspacePath(f); err != nil {
				add(fmt.Sprintf("%s.expected_files[%d]", path, j), err.Error())
			}
		}
		if len(t.Verification) == 0 {
			add(path+".verification", "at least one verification step is required")
		}
	}
	return errs.Valid()
}

func outlineDependsOnLater(tasks []PlanTaskOutline, i int, dep string) bool {
	for _, t := range tasks[i+1:] {
		if t.ID == dep {
			return true
		}
	}
	return false
}

// ValidatePlanTaskDetails enforces the bounded detail contract.
func ValidatePlanTaskDetails(d PlanTaskDetails) error {
	var errs ValidationErrors
	add := func(path, reason string) {
		errs = append(errs, FieldError{Path: path, Reason: reason})
	}
	if d.SchemaVersion != SchemaVersion {
		add("schema_version", fmt.Sprintf("must be %d", SchemaVersion))
	}
	if len(d.Tasks) == 0 {
		add("tasks", "at least one task detail is required")
	}
	seen := map[string]bool{}
	for i, t := range d.Tasks {
		path := fmt.Sprintf("tasks[%d]", i)
		if t.ID == "" {
			add(path+".id", "must not be empty")
		}
		if seen[t.ID] {
			add(path+".id", "duplicate task id")
		}
		seen[t.ID] = true
		if t.Description == "" {
			add(path+".description", "must not be empty")
		} else if utf8.RuneCountInString(t.Description) > PlanDetailMaxDescription {
			add(path+".description", fmt.Sprintf("must be at most %d characters", PlanDetailMaxDescription))
		}
		if len(t.AcceptanceCriteria) == 0 {
			add(path+".acceptance_criteria", "at least one criterion is required")
		} else if len(t.AcceptanceCriteria) > PlanDetailMaxCriteria {
			add(path+".acceptance_criteria", fmt.Sprintf("at most %d criteria are allowed", PlanDetailMaxCriteria))
		}
		// JSON Schema maxLength counts Unicode code points. The runtime
		// prompt has its own independent UTF-8 byte budget.
		total := utf8.RuneCountInString(t.Description)
		for j, c := range t.AcceptanceCriteria {
			if c == "" {
				add(fmt.Sprintf("%s.acceptance_criteria[%d]", path, j), "must not be empty")
			} else if utf8.RuneCountInString(c) > PlanDetailMaxCriterion {
				add(fmt.Sprintf("%s.acceptance_criteria[%d]", path, j), fmt.Sprintf("must be at most %d characters", PlanDetailMaxCriterion))
			}
			total += utf8.RuneCountInString(c)
		}
		if total > PlanDetailMaxTotal {
			add(path, fmt.Sprintf("description plus acceptance criteria must be at most %d characters", PlanDetailMaxTotal))
		}
	}
	return errs.Valid()
}
