// Package traceability verifies functional coverage before delivery.
//
// Every PRD requirement must trace through a public interface, an
// implementation file in task scope and an independently observed proof.
// Missing or failed links produce targeted verification/repair actions
// instead of a silent pass.
package traceability

import (
	"fmt"
	"strings"
)

// Requirement is one PRD requirement accepted as input.
type Requirement struct {
	ID                 string `json:"id"`
	Text               string `json:"text"`
	AcceptanceCriteria string `json:"acceptance_criteria,omitempty"`
}

// Task is the plan scope available to satisfy requirements.
type Task struct {
	ID                 string   `json:"id"`
	RequirementIDs     []string `json:"requirement_ids"`
	ExpectedFiles      []string `json:"expected_files"`
	AcceptanceCriteria []string `json:"acceptance_criteria,omitempty"`
}

// Artifact declares one public interface backed by one implementation file.
type Artifact struct {
	RequirementID   string `json:"requirement_id"`
	PublicInterface string `json:"public_interface"`
	Implementation  string `json:"implementation"`
	RequiredProof   string `json:"required_proof"`
	TaskID          string `json:"task_id,omitempty"`
}

// Observation is independent proof evidence for one requirement and proof.
type Observation struct {
	RequirementID   string `json:"requirement_id"`
	TestName        string `json:"test_name"`
	TestFile        string `json:"test_file"`
	EvidenceRef     string `json:"evidence_ref"`
	CandidateCommit string `json:"candidate_commit,omitempty"`
	Passed          bool   `json:"passed"`
	Observed        bool   `json:"observed"`
}

// Input is the complete functional-coverage claim to verify.
type Input struct {
	Requirements    []Requirement `json:"requirements"`
	Tasks           []Task        `json:"tasks"`
	Artifacts       []Artifact    `json:"artifacts"`
	Observations    []Observation `json:"observations"`
	CandidateCommit string        `json:"candidate_commit,omitempty"`
}

// FindingKind names a missing traceability link.
type FindingKind string

const (
	MissingRequirement    FindingKind = "missing_requirement"
	MissingInterface      FindingKind = "missing_interface"
	MissingImplementation FindingKind = "missing_implementation"
	InterfaceOutOfScope   FindingKind = "interface_out_of_scope"
	MissingProof          FindingKind = "missing_proof"
	ProofFailed           FindingKind = "proof_failed"
	ProofUnobserved       FindingKind = "proof_unobserved"
	ProofReferenceMissing FindingKind = "proof_reference_missing"
	ProofWrongCandidate   FindingKind = "proof_wrong_candidate"
)

// Finding is one missing or invalid traceability link.
type Finding struct {
	RequirementID string      `json:"requirement_id"`
	Kind          FindingKind `json:"kind"`
	Detail        string      `json:"detail"`
}

// RepairAction is a targeted verification or repair request for one
// requirement. It never authorizes a broad replan.
type RepairAction struct {
	RequirementID string `json:"requirement_id"`
	Action        string `json:"action"`
	Target        string `json:"target"`
	Reason        string `json:"reason"`
}

// Proof is one verified observation for a required proof name.
type Proof struct {
	TestName    string `json:"test_name"`
	TestFile    string `json:"test_file"`
	EvidenceRef string `json:"evidence_ref"`
	Passed      bool   `json:"passed"`
	Observed    bool   `json:"observed"`
}

// Row is one requirement's traceability matrix entry.
type Row struct {
	RequirementID   string   `json:"requirement_id"`
	Text            string   `json:"text"`
	PublicInterface []string `json:"public_interfaces"`
	Implementations []string `json:"implementations"`
	RequiredProofs  []string `json:"required_proofs"`
	Proofs          []Proof  `json:"proofs"`
	Satisfied       bool     `json:"satisfied"`
	Findings        []string `json:"findings,omitempty"`
}

// Matrix is the verified requirement-to-proof result.
type Matrix struct {
	Rows            []Row          `json:"rows"`
	Findings        []Finding      `json:"findings,omitempty"`
	TargetedRepairs []RepairAction `json:"targeted_repairs,omitempty"`
	Complete        bool           `json:"complete"`
}

// Verify builds the functional coverage matrix. A requirement is satisfied
// only when it maps to a task, a public interface, an implementation file in
// that task's expected_files, and an observed passing proof with a reference.
func Verify(in Input) Matrix {
	out := Matrix{Complete: true}
	tasksByReq := map[string][]Task{}
	for _, t := range in.Tasks {
		for _, rid := range t.RequirementIDs {
			tasksByReq[rid] = append(tasksByReq[rid], t)
		}
	}
	artifactsByReq := map[string][]Artifact{}
	for _, a := range in.Artifacts {
		artifactsByReq[a.RequirementID] = append(artifactsByReq[a.RequirementID], a)
	}
	obsByReq := map[string][]Observation{}
	for _, o := range in.Observations {
		obsByReq[o.RequirementID] = append(obsByReq[o.RequirementID], o)
	}
	addFinding := func(f Finding) {
		out.Complete = false
		out.Findings = append(out.Findings, f)
		out.TargetedRepairs = append(out.TargetedRepairs, targeted(f))
	}
	if len(in.Requirements) == 0 {
		addFinding(Finding{Kind: MissingRequirement, Detail: "no requirements supplied"})
	}
	for _, req := range in.Requirements {
		row := Row{RequirementID: req.ID, Text: req.Text}
		rowFindings := []string{}
		tasks := tasksByReq[req.ID]
		if len(tasks) == 0 {
			f := Finding{RequirementID: req.ID, Kind: MissingRequirement, Detail: "requirement has no mapped task"}
			addFinding(f)
			rowFindings = append(rowFindings, f.Detail)
		}
		scope := map[string]bool{}
		for _, t := range tasks {
			for _, p := range t.ExpectedFiles {
				scope[p] = true
			}
		}
		arts := artifactsByReq[req.ID]
		if len(arts) == 0 {
			f := Finding{RequirementID: req.ID, Kind: MissingInterface, Detail: "requirement has no public interface artifact"}
			addFinding(f)
			rowFindings = append(rowFindings, f.Detail)
		}
		requiredProofs := map[string]bool{}
		for _, a := range arts {
			iface := strings.TrimSpace(a.PublicInterface)
			impl := strings.TrimSpace(a.Implementation)
			proof := strings.TrimSpace(a.RequiredProof)
			if iface == "" {
				f := Finding{RequirementID: req.ID, Kind: MissingInterface, Detail: "artifact has empty public interface"}
				addFinding(f)
				rowFindings = append(rowFindings, f.Detail)
			} else {
				row.PublicInterface = appendUnique(row.PublicInterface, iface)
			}
			if impl == "" {
				f := Finding{RequirementID: req.ID, Kind: MissingImplementation, Detail: "artifact has empty implementation path"}
				addFinding(f)
				rowFindings = append(rowFindings, f.Detail)
			} else {
				row.Implementations = appendUnique(row.Implementations, impl)
				if len(scope) > 0 && !scope[impl] {
					f := Finding{RequirementID: req.ID, Kind: InterfaceOutOfScope, Detail: "implementation " + impl + " is outside mapped task expected_files"}
					addFinding(f)
					rowFindings = append(rowFindings, f.Detail)
				}
			}
			if proof == "" {
				f := Finding{RequirementID: req.ID, Kind: MissingProof, Detail: "artifact has no required proof"}
				addFinding(f)
				rowFindings = append(rowFindings, f.Detail)
			} else {
				requiredProofs[proof] = true
				row.RequiredProofs = appendUnique(row.RequiredProofs, proof)
			}
		}
		observations := obsByReq[req.ID]
		for proofName := range requiredProofs {
			found := false
			for _, o := range observations {
				if o.TestName != proofName {
					continue
				}
				found = true
				if !o.Observed {
					f := Finding{RequirementID: req.ID, Kind: ProofUnobserved, Detail: "proof " + proofName + " was not observed"}
					addFinding(f)
					rowFindings = append(rowFindings, f.Detail)
					continue
				}
				if strings.TrimSpace(o.TestFile) == "" || strings.TrimSpace(o.EvidenceRef) == "" {
					f := Finding{RequirementID: req.ID, Kind: ProofReferenceMissing, Detail: "proof " + proofName + " lacks test file or evidence reference"}
					addFinding(f)
					rowFindings = append(rowFindings, f.Detail)
					continue
				}
				if !o.Passed {
					f := Finding{RequirementID: req.ID, Kind: ProofFailed, Detail: "proof " + proofName + " failed"}
					addFinding(f)
					rowFindings = append(rowFindings, f.Detail)
					continue
				}
				if in.CandidateCommit != "" && o.CandidateCommit != "" && o.CandidateCommit != in.CandidateCommit {
					f := Finding{RequirementID: req.ID, Kind: ProofWrongCandidate, Detail: "proof " + proofName + " is bound to another candidate"}
					addFinding(f)
					rowFindings = append(rowFindings, f.Detail)
					continue
				}
				row.Proofs = append(row.Proofs, Proof{TestName: o.TestName, TestFile: o.TestFile, EvidenceRef: o.EvidenceRef, Passed: true, Observed: true})
			}
			if !found {
				f := Finding{RequirementID: req.ID, Kind: MissingProof, Detail: "required proof " + proofName + " has no observation"}
				addFinding(f)
				rowFindings = append(rowFindings, f.Detail)
			}
		}
		row.Findings = rowFindings
		row.Satisfied = len(rowFindings) == 0 && len(row.PublicInterface) > 0 && len(row.Implementations) > 0 && len(row.Proofs) > 0
		if !row.Satisfied {
			out.Complete = false
		}
		out.Rows = append(out.Rows, row)
	}
	if len(out.Findings) == 0 && len(out.Rows) > 0 {
		for _, row := range out.Rows {
			if !row.Satisfied {
				out.Complete = false
				break
			}
		}
	}
	return out
}

func targeted(f Finding) RepairAction {
	switch f.Kind {
	case MissingInterface, MissingImplementation, InterfaceOutOfScope:
		return RepairAction{RequirementID: f.RequirementID, Action: "repair", Target: "plan_or_implementation_scope", Reason: f.Detail}
	case MissingRequirement:
		return RepairAction{RequirementID: f.RequirementID, Action: "repair", Target: "requirement_task_mapping", Reason: f.Detail}
	default:
		return RepairAction{RequirementID: f.RequirementID, Action: "verify", Target: "required_proof", Reason: f.Detail}
	}
}

func appendUnique(xs []string, v string) []string {
	for _, x := range xs {
		if x == v {
			return xs
		}
	}
	return append(xs, v)
}

// RequireComplete refuses delivery when any functional link is missing.
func (m Matrix) RequireComplete() error {
	if m.Complete {
		return nil
	}
	if len(m.Findings) == 0 {
		return fmt.Errorf("traceability: functional coverage is incomplete")
	}
	f := m.Findings[0]
	return fmt.Errorf("traceability: requirement %s %s: %s", f.RequirementID, f.Kind, f.Detail)
}

// Diagnostics returns a concise reason suitable for approval/delivery errors.
func Diagnostics(m *Matrix) string {
	if m == nil {
		return "matrix missing"
	}
	if m.Complete {
		return "complete"
	}
	if len(m.Findings) == 0 {
		return "incomplete"
	}
	f := m.Findings[0]
	return string(f.Kind) + " for " + f.RequirementID + ": " + f.Detail
}
