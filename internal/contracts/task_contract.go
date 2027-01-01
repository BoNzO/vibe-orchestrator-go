package contracts

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strings"
)

const TaskContractSchemaVersion = 1

var (
	ErrTaskContractValidated = errors.New("contracts: task contract is invalid")
	ErrTaskContractMismatch  = errors.New("contracts: task contract does not match approved plan/task")
	ErrTaskContractActor     = errors.New("contracts: only the owner may change a material task contract")
	ErrTaskContractEvidence  = errors.New("contracts: required verified evidence missing")
)

// DoneCondition is one machine-checkable completion condition. Human judgment
// conditions stay explicitly labeled and cannot be satisfied by a claim.
type DoneCondition struct {
	ID         string `json:"id"`
	Kind       string `json:"kind"` // verification, diff, gate, human
	Operation  string `json:"operation,omitempty"`
	Expected   string `json:"expected,omitempty"`
	CheckID    string `json:"check_id,omitempty"`
	HumanOwned bool   `json:"human_owned,omitempty"`
}

// TaskContract is the immutable execution projection of an approved PlanTask.
type TaskContract struct {
	SchemaVersion  int             `json:"schema_version"`
	PlanVersion    string          `json:"plan_version"`
	PlanTaskID     string          `json:"plan_task_id"`
	RequirementIDs []string        `json:"requirement_ids"`
	ExpectedFiles  []string        `json:"expected_files"`
	Criteria       []string        `json:"acceptance_criteria"`
	Verification   []string        `json:"verification"`
	Required       []string        `json:"required_evidence"`
	DoneWhen       []DoneCondition `json:"done_when"`
	PolicyIdentity string          `json:"policy_identity"`
	Limits         map[string]int  `json:"limits,omitempty"`
	Hash           string          `json:"hash"`
}

// ContractEvidence is typed evidence presented for a contract condition.
// Kind is verified, claimed or human. Only verified evidence with a matching
// check/digest can satisfy a deterministic condition; claims never count.
type ContractEvidence struct {
	Kind    string `json:"kind"`
	CheckID string `json:"check_id"`
	Digest  string `json:"digest"`
	Passed  bool   `json:"passed"`
	Actor   string `json:"actor,omitempty"`
	Note    string `json:"note,omitempty"`
}

func normalizedStrings(in []string, sortValues bool) []string {
	out := append([]string(nil), in...)
	if sortValues {
		sort.Strings(out)
	}
	return out
}

func contractHash(c TaskContract) string {
	cp := c
	cp.Hash = ""
	body, _ := json.Marshal(cp)
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// DeriveTaskContract builds the contract from one PlanTask of an approved plan.
// It never consults a planner or parallel state.
func DeriveTaskContract(planVersion string, task PlanTask, policyIdentity string, limits map[string]int) (TaskContract, error) {
	if strings.TrimSpace(planVersion) == "" {
		return TaskContract{}, fmt.Errorf("%w: plan version required", ErrTaskContractValidated)
	}
	if strings.TrimSpace(task.ID) == "" || len(task.ExpectedFiles) == 0 {
		return TaskContract{}, fmt.Errorf("%w: task id and expected files required", ErrTaskContractValidated)
	}
	if len(task.RequirementIDs) == 0 {
		return TaskContract{}, fmt.Errorf("%w: requirement IDs required", ErrTaskContractValidated)
	}
	if strings.TrimSpace(policyIdentity) == "" {
		return TaskContract{}, fmt.Errorf("%w: policy identity required", ErrTaskContractValidated)
	}
	required := []string{"gate:mandatory"}
	done := []DoneCondition{
		{ID: "gate:mandatory", Kind: "gate", Operation: "scripts/check"},
	}
	for i, cmd := range task.Verification {
		id := fmt.Sprintf("verify:%d", i)
		required = append(required, id)
		done = append(done, DoneCondition{ID: id, Kind: "verification", Operation: cmd, CheckID: id})
	}
	for i, file := range task.ExpectedFiles {
		id := fmt.Sprintf("diff:%d", i)
		required = append(required, id)
		done = append(done, DoneCondition{ID: id, Kind: "diff", Expected: file})
	}
	for i, criterion := range task.AcceptanceCriteria {
		id := fmt.Sprintf("human:%d", i)
		required = append(required, id)
		done = append(done, DoneCondition{ID: id, Kind: "human", Expected: criterion, HumanOwned: true})
	}
	limitsCopy := map[string]int{}
	for k, v := range limits {
		limitsCopy[k] = v
	}
	c := TaskContract{
		SchemaVersion:  TaskContractSchemaVersion,
		PlanVersion:    planVersion,
		PlanTaskID:     task.ID,
		RequirementIDs: normalizedStrings(task.RequirementIDs, false),
		ExpectedFiles:  normalizedStrings(task.ExpectedFiles, false),
		Criteria:       normalizedStrings(task.AcceptanceCriteria, false),
		Verification:   normalizedStrings(task.Verification, false),
		Required:       normalizedStrings(required, true),
		DoneWhen:       done,
		PolicyIdentity: policyIdentity,
		Limits:         limitsCopy,
	}
	c.Hash = contractHash(c)
	return c, nil
}

// ValidateTaskContract rejects a missing/mismatched version, altered criteria,
// scope or verification, or a tampered hash before execution.
func ValidateTaskContract(c TaskContract, planVersion string, task PlanTask) error {
	if c.SchemaVersion != TaskContractSchemaVersion {
		return fmt.Errorf("%w: unsupported schema version %d", ErrTaskContractValidated, c.SchemaVersion)
	}
	if c.Hash == "" || c.Hash != contractHash(c) {
		return fmt.Errorf("%w: hash mismatch", ErrTaskContractMismatch)
	}
	if planVersion != c.PlanVersion || task.ID != c.PlanTaskID {
		return fmt.Errorf("%w: version or task mismatch", ErrTaskContractMismatch)
	}
	if !reflect.DeepEqual(c.RequirementIDs, normalizedStrings(task.RequirementIDs, false)) ||
		!reflect.DeepEqual(c.ExpectedFiles, normalizedStrings(task.ExpectedFiles, false)) ||
		!reflect.DeepEqual(c.Criteria, normalizedStrings(task.AcceptanceCriteria, false)) ||
		!reflect.DeepEqual(c.Verification, normalizedStrings(task.Verification, false)) {
		return fmt.Errorf("%w: approved plan task changed", ErrTaskContractMismatch)
	}
	return nil
}

// ChangeTaskContract authorizes a material contract change only for the owner,
// returning a new derived contract with a new hash. Agents are refused.
func ChangeTaskContract(actor, planVersion, policyIdentity string, current TaskContract, next PlanTask, limits map[string]int) (TaskContract, error) {
	if actor != "owner" {
		return TaskContract{}, fmt.Errorf("%w: actor %q refuses contract edit", ErrTaskContractActor, actor)
	}
	derived, err := DeriveTaskContract(planVersion, next, policyIdentity, limits)
	if err != nil {
		return TaskContract{}, err
	}
	if derived.Hash == current.Hash {
		return TaskContract{}, fmt.Errorf("%w: material change required", ErrTaskContractValidated)
	}
	return derived, nil
}

// ContractSatisfied checks typed evidence for deterministic conditions. A
// claimed result, a human note or a failed check never satisfies a
// deterministic condition; human conditions are reported separately for the
// existing approval guards rather than auto-approved here.
func ContractSatisfied(c TaskContract, evidence []ContractEvidence) (bool, []string) {
	verified := map[string]ContractEvidence{}
	for _, ev := range evidence {
		if ev.Kind != "verified" || !ev.Passed || ev.CheckID == "" || ev.Digest == "" {
			continue
		}
		verified[ev.CheckID] = ev
	}
	var missing []string
	for _, cond := range c.DoneWhen {
		if cond.HumanOwned {
			continue
		}
		if _, ok := verified[cond.ID]; !ok {
			missing = append(missing, cond.ID)
		}
	}
	sort.Strings(missing)
	return len(missing) == 0, missing
}
