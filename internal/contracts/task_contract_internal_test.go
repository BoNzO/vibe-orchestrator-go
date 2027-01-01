package contracts

import (
	"errors"
	"reflect"
	"testing"
)

func sampleTask() PlanTask {
	return PlanTask{ID: "t1", Title: "Task", DependsOn: []string{}, RequirementIDs: []string{"FR-01", "FR-02"},
		AcceptanceCriteria: []string{"file exists", "behavior correct"}, ExpectedFiles: []string{"a.txt"},
		Verification: []string{"go test ./..."}}
}

func TestDeriveTaskContractFromApprovedTaskImmutable(t *testing.T) {
	task := sampleTask()
	c, err := DeriveTaskContract("plan-v1", task, "pol-v1", map[string]int{"max_attempts": 2})
	if err != nil {
		t.Fatal(err)
	}
	if c.Hash == "" || c.PlanTaskID != task.ID || c.PlanVersion != "plan-v1" {
		t.Fatalf("bad contract: %+v", c)
	}
	if err := ValidateTaskContract(c, "plan-v1", task); err != nil {
		t.Fatalf("valid contract rejected: %v", err)
	}
	if err := ValidateTaskContract(c, "plan-v2", task); !errors.Is(err, ErrTaskContractMismatch) {
		t.Fatalf("plan mismatch accepted: %v", err)
	}
	changed := task
	changed.AcceptanceCriteria = append([]string(nil), task.AcceptanceCriteria...)
	changed.AcceptanceCriteria[0] = "weakened criterion"
	if err := ValidateTaskContract(c, "plan-v1", changed); !errors.Is(err, ErrTaskContractMismatch) {
		t.Fatalf("altered criteria accepted: %v", err)
	}
	changed = task
	changed.ExpectedFiles = []string{"b.txt"}
	if err := ValidateTaskContract(c, "plan-v1", changed); !errors.Is(err, ErrTaskContractMismatch) {
		t.Fatalf("altered scope accepted: %v", err)
	}
	changed = task
	changed.Verification = []string{"go version"}
	if err := ValidateTaskContract(c, "plan-v1", changed); !errors.Is(err, ErrTaskContractMismatch) {
		t.Fatalf("altered verification accepted: %v", err)
	}
	tampered := c
	tampered.Criteria = append([]string(nil), c.Criteria...)
	tampered.Criteria[0] = "tampered"
	if err := ValidateTaskContract(tampered, "plan-v1", task); !errors.Is(err, ErrTaskContractMismatch) {
		t.Fatalf("tampered contract accepted: %v", err)
	}
	if _, err := DeriveTaskContract("plan-v1", PlanTask{ID: "empty"}, "pol-v1", nil); !errors.Is(err, ErrTaskContractValidated) {
		t.Fatalf("invalid task accepted: %v", err)
	}
}

func TestTaskContractOwnerChangeAndEvidenceBinding(t *testing.T) {
	task := sampleTask()
	c, _ := DeriveTaskContract("plan-v1", task, "pol-v1", nil)
	next := task
	next.Verification = []string{"go test ./...", "go vet ./..."}
	if _, err := ChangeTaskContract("developer", "plan-v1", "pol-v1", c, next, nil); !errors.Is(err, ErrTaskContractActor) {
		t.Fatalf("agent contract edit accepted: %v", err)
	}
	changed, err := ChangeTaskContract("owner", "plan-v1", "pol-v1", c, next, nil)
	if err != nil {
		t.Fatal(err)
	}
	if changed.Hash == c.Hash || !reflect.DeepEqual(changed.Verification, next.Verification) {
		t.Fatal("owner change did not produce new contract identity")
	}
	if err := ValidateTaskContract(changed, "plan-v1", next); err != nil {
		t.Fatalf("owner-changed contract invalid: %v", err)
	}
	// Claims and failed/human evidence cannot satisfy deterministic conditions.
	ok, missing := ContractSatisfied(c, []ContractEvidence{
		{Kind: "claimed", CheckID: "gate:mandatory", Digest: "d", Passed: true},
		{Kind: "human", CheckID: "verify:0", Digest: "d", Passed: true, Note: "agent says pass"},
		{Kind: "verified", CheckID: "verify:0", Digest: "d", Passed: false},
	})
	if ok || len(missing) == 0 {
		t.Fatalf("claims/failures satisfied contract: ok=%v missing=%v", ok, missing)
	}
	// Complete verified evidence satisfies deterministic conditions; human
	// criteria remain separately reported, not auto-approved.
	var ev []ContractEvidence
	for _, cond := range c.DoneWhen {
		if cond.HumanOwned {
			continue
		}
		ev = append(ev, ContractEvidence{Kind: "verified", CheckID: cond.ID, Digest: "sha256:ok", Passed: true})
	}
	ok, missing = ContractSatisfied(c, ev)
	if !ok || len(missing) != 0 {
		t.Fatalf("verified evidence not accepted: ok=%v missing=%v", ok, missing)
	}
	// ContractSatisfied never claims human criteria: they are not in missing and
	// are handled by the existing typed approval guards.
	for _, cond := range c.DoneWhen {
		if cond.Kind == "human" && !cond.HumanOwned {
			t.Fatalf("human condition not labeled: %+v", cond)
		}
	}
}
