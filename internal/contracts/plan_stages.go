package contracts

import "fmt"

const (
	// Bounded detail limits keep staged planning concise so each downstream
	// developer prompt stays small enough for one bounded model turn.
	PlanDetailMaxDescription = 400
	PlanDetailMaxCriteria    = 6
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

// PlanOutline is the first bounded planning stage. It is not persisted as a
// plan: details are merged into a complete Plan and validated by the normal
// plan acceptance path.
type PlanOutline struct {
	SchemaVersion int               `json:"schema_version"`
	Requirements  []Requirement     `json:"requirements"`
	Tasks         []PlanTaskOutline `json:"tasks"`
	Risks         []string          `json:"risks"`
	OpenQuestions []string          `json:"open_questions"`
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

// ValidatePlanOutline enforces the outline structure with the same path,
// dependency and coverage rules as full plans.
func ValidatePlanOutline(o PlanOutline) error {
	var errs ValidationErrors
	add := func(path, reason string) {
		errs = append(errs, FieldError{Path: path, Reason: reason})
	}
	if o.SchemaVersion != SchemaVersion {
		add("schema_version", fmt.Sprintf("must be %d", SchemaVersion))
	}
	if len(o.Requirements) == 0 {
		add("requirements", "at least one requirement is required")
	}
	reqIDs := map[string]bool{}
	for i, r := range o.Requirements {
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
		for _, rid := range t.RequirementIDs {
			if !reqIDs[rid] {
				add(path+".requirement_ids", fmt.Sprintf("unknown requirement %q", rid))
			}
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
	covered := map[string]bool{}
	for _, t := range o.Tasks {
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
		} else if len(t.Description) > PlanDetailMaxDescription {
			add(path+".description", fmt.Sprintf("must be at most %d characters", PlanDetailMaxDescription))
		}
		if len(t.AcceptanceCriteria) == 0 {
			add(path+".acceptance_criteria", "at least one criterion is required")
		} else if len(t.AcceptanceCriteria) > PlanDetailMaxCriteria {
			add(path+".acceptance_criteria", fmt.Sprintf("at most %d criteria are allowed", PlanDetailMaxCriteria))
		}
		total := len(t.Description)
		for j, c := range t.AcceptanceCriteria {
			if c == "" {
				add(fmt.Sprintf("%s.acceptance_criteria[%d]", path, j), "must not be empty")
			} else if len(c) > PlanDetailMaxCriterion {
				add(fmt.Sprintf("%s.acceptance_criteria[%d]", path, j), fmt.Sprintf("must be at most %d characters", PlanDetailMaxCriterion))
			}
			total += len(c)
		}
		if total > PlanDetailMaxTotal {
			add(path, fmt.Sprintf("description plus acceptance criteria must be at most %d characters", PlanDetailMaxTotal))
		}
	}
	return errs.Valid()
}
