// Package traceability verifies functional coverage before approval and
// delivery. A requirement is VERIFIED only through an explicit chain:
// contract digest -> interface -> implementation reference -> explicit proof
// -> observed result/manifest -> candidate and provenance. No title, expected
// file or aggregate green gate is treated as proof.
package traceability

import (
	"fmt"
	"path"
	"strings"
)

// Status is the explicit evidence state of a requirement or proof.
type Status string

const (
	StatusUnverified Status = "UNVERIFIED"
	StatusVerified   Status = "VERIFIED"
	StatusFailed     Status = "FAILED"
	StatusInvalid    Status = "INVALID"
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
	AttemptID          string   `json:"attempt_id,omitempty"`
	ExpectedFiles      []string `json:"expected_files"`
	AcceptanceCriteria []string `json:"acceptance_criteria,omitempty"`
}

// Artifact declares one explicit public interface backed by one implementation
// file and a verifiable implementation reference in the candidate.
type Artifact struct {
	RequirementID        string `json:"requirement_id"`
	ContractDigest       string `json:"contract_digest,omitempty"`
	PublicInterface      string `json:"public_interface"`
	Implementation       string `json:"implementation"`
	ImplementationRef    string `json:"implementation_ref"`
	ImplementationDigest string `json:"implementation_digest"`
	RequiredProof        string `json:"required_proof"`
	TaskID               string `json:"task_id,omitempty"`
}

// Observation is independent proof evidence for one requirement and proof.
// Every field is required for VERIFIED; candidate and provenance mismatches
// are INVALID rather than unverified.
type Observation struct {
	RequirementID        string `json:"requirement_id"`
	TestName             string `json:"test_name"`
	TestFile             string `json:"test_file"`
	EvidenceRef          string `json:"evidence_ref"`
	EvidenceDigest       string `json:"evidence_digest"`
	ManifestID           string `json:"manifest_id,omitempty"`
	ImplementationDigest string `json:"implementation_digest"`
	RunID                string `json:"run_id,omitempty"`
	TaskID               string `json:"task_id,omitempty"`
	AttemptID            string `json:"attempt_id,omitempty"`
	AdmissionID          string `json:"admission_id,omitempty"`
	ProofOrigin          string `json:"proof_origin,omitempty"`
	CandidateCommit      string `json:"candidate_commit,omitempty"`
	Passed               bool   `json:"passed"`
	Observed             bool   `json:"observed"`
	Deferred             bool   `json:"deferred,omitempty"`
}

// Input is the complete functional-coverage claim to verify.
type Input struct {
	InvalidBindings     map[string]bool `json:"-"`
	ContractDigest      string          `json:"contract_digest"`
	Requirements        []Requirement   `json:"requirements"`
	Tasks               []Task          `json:"tasks"`
	Artifacts           []Artifact      `json:"artifacts"`
	Observations        []Observation   `json:"observations"`
	CandidateCommit     string          `json:"candidate_commit,omitempty"`
	IntegratedCandidate string          `json:"integrated_candidate,omitempty"`
	CandidateAncestry   map[string]bool `json:"candidate_ancestry,omitempty"`
	TaskScoped          bool            `json:"-"`
}

// FindingKind names a missing or invalid traceability link.
type FindingKind string

const (
	MissingRequirement             FindingKind = "missing_requirement"
	MissingContract                FindingKind = "missing_contract_digest"
	MissingInterface               FindingKind = "missing_interface"
	MissingImplementation          FindingKind = "missing_implementation"
	MissingImplementationReference FindingKind = "missing_implementation_reference"
	InterfaceOutOfScope            FindingKind = "interface_out_of_scope"
	MissingProof                   FindingKind = "missing_proof"
	ProofFailed                    FindingKind = "proof_failed"
	ProofUnobserved                FindingKind = "proof_unobserved"
	ProofReferenceMissing          FindingKind = "proof_reference_missing"
	ProofWrongCandidate            FindingKind = "proof_wrong_candidate"
	ProofWrongAttempt              FindingKind = "proof_wrong_attempt"
	ProofTampered                  FindingKind = "proof_tampered"
	ImplementationChanged          FindingKind = "implementation_changed_requires_fresh_proof"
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
	TestName             string `json:"test_name"`
	TestFile             string `json:"test_file"`
	EvidenceRef          string `json:"evidence_ref"`
	EvidenceDigest       string `json:"evidence_digest,omitempty"`
	ManifestID           string `json:"manifest_id,omitempty"`
	ImplementationDigest string `json:"implementation_digest,omitempty"`
	RunID                string `json:"run_id,omitempty"`
	TaskID               string `json:"task_id,omitempty"`
	AttemptID            string `json:"attempt_id,omitempty"`
	AdmissionID          string `json:"admission_id,omitempty"`
	ProofOrigin          string `json:"proof_origin,omitempty"`
	CandidateCommit      string `json:"candidate_commit,omitempty"`
	Status               Status `json:"status"`
	Passed               bool   `json:"passed"`
	Observed             bool   `json:"observed"`
}

// Row is one requirement's traceability matrix entry.
type Row struct {
	RequirementID   string   `json:"requirement_id"`
	Text            string   `json:"text"`
	PublicInterface []string `json:"public_interfaces"`
	Implementations []string `json:"implementations"`
	RequiredProofs  []string `json:"required_proofs"`
	Proofs          []Proof  `json:"proofs"`
	Status          Status   `json:"status"`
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

func hex64(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, r := range s {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

// Verify builds the functional coverage matrix with explicit evidence states.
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
		row := Row{RequirementID: req.ID, Text: req.Text, Status: StatusUnverified}
		rowFindings := []string{}
		invalid, failed, unverified := false, false, false
		mark := func(kind FindingKind, detail string, status Status) {
			f := Finding{RequirementID: req.ID, Kind: kind, Detail: detail}
			addFinding(f)
			rowFindings = append(rowFindings, detail)
			switch status {
			case StatusInvalid:
				invalid = true
			case StatusFailed:
				failed = true
			default:
				unverified = true
			}
		}
		if in.InvalidBindings[req.ID] {
			mark(ProofTampered, "invalid or conflicting evidence binding", StatusInvalid)
		}
		if strings.TrimSpace(in.ContractDigest) == "" {
			mark(MissingContract, "missing contract digest", StatusUnverified)
		}
		tasks := tasksByReq[req.ID]
		if len(tasks) == 0 {
			mark(MissingRequirement, "requirement has no mapped task", StatusUnverified)
		}
		scope := map[string]bool{}
		taskByID := map[string]Task{}
		for _, t := range tasks {
			taskByID[t.ID] = t
			for _, p := range t.ExpectedFiles {
				scope[path.Clean(p)] = true
			}
		}
		arts := artifactsByReq[req.ID]
		if len(arts) == 0 {
			mark(MissingInterface, "requirement has no explicit interface artifact", StatusUnverified)
		}
		type proofKey struct{ task, name string }
		requiredProofs := map[proofKey]string{}
		var proofOrder []proofKey
		for _, a := range arts {
			iface := strings.TrimSpace(a.PublicInterface)
			impl := strings.TrimSpace(a.Implementation)
			ref := strings.TrimSpace(a.ImplementationRef)
			proof := strings.TrimSpace(a.RequiredProof)
			if iface == "" {
				mark(MissingInterface, "artifact has empty explicit public interface", StatusUnverified)
			} else {
				row.PublicInterface = appendUnique(row.PublicInterface, iface)
			}
			if impl == "" {
				mark(MissingImplementation, "artifact has empty implementation path", StatusUnverified)
			} else {
				row.Implementations = appendUnique(row.Implementations, impl)
				if !scope[path.Clean(impl)] {
					mark(InterfaceOutOfScope, "implementation "+impl+" is outside mapped task expected_files", StatusUnverified)
				}
				if strings.HasSuffix(impl, "_test.go") {
					mark(MissingImplementation, "implementation "+impl+" is a test file, not production implementation", StatusUnverified)
				}
			}
			if ref == "" {
				mark(MissingImplementationReference, "artifact has no explicit implementation reference", StatusUnverified)
			}
			if !hex64(a.ImplementationDigest) {
				mark(MissingImplementationReference, "artifact has no candidate-bound implementation digest", StatusUnverified)
			}
			if a.TaskID != "" {
				if _, ok := taskByID[a.TaskID]; !ok {
					mark(MissingRequirement, "artifact task "+a.TaskID+" is not mapped to requirement", StatusUnverified)
				}
			}
			if proof == "" {
				mark(MissingProof, "artifact has no explicit required proof", StatusUnverified)
			} else {
				key := proofKey{a.TaskID, proof}
				if prev, seen := requiredProofs[key]; !seen {
					proofOrder = append(proofOrder, key)
				} else if prev != a.ImplementationDigest {
					mark(ProofTampered, "conflicting implementation digests", StatusInvalid)
				}
				requiredProofs[key] = a.ImplementationDigest
				row.RequiredProofs = appendUnique(row.RequiredProofs, proof)
			}
		}
		for _, t := range tasks {
			found := false
			for _, a := range arts {
				if a.TaskID == t.ID && strings.TrimSpace(a.Implementation) != "" {
					found = true
					break
				}
			}
			if !found {
				mark(MissingImplementation, "task "+t.ID+" has no explicit artifact for requirement", StatusUnverified)
			}
		}
		observations := obsByReq[req.ID]
		verifiedProofs := 0
		for _, key := range proofOrder {
			proofName := key.name
			matched := false
			for _, o := range observations {
				if o.TestName != proofName || (o.TaskID != key.task && key.task != "" && requiredProofs[proofKey{o.TaskID, proofName}] != "") {
					continue
				}
				matched = true
				if o.Deferred {
					// Requirement-level behavioral proof is deferred to the
					// integrated candidate; task-local evidence must not claim
					// the whole requirement is verified.
					continue
				}
				status := StatusVerified
				if !o.Observed {
					mark(ProofUnobserved, "proof "+proofName+" was not observed", StatusUnverified)
					status = StatusUnverified
				} else if strings.TrimSpace(o.TestFile) == "" {
					mark(ProofReferenceMissing, "proof "+proofName+" lacks explicit test file", StatusUnverified)
					status = StatusUnverified
				} else if strings.TrimSpace(o.EvidenceRef) == "" {
					mark(ProofReferenceMissing, "proof "+proofName+" lacks evidence reference", StatusUnverified)
					status = StatusUnverified
				} else if strings.TrimSpace(o.ProofOrigin) == "" || strings.TrimSpace(o.RunID) == "" || strings.TrimSpace(o.TaskID) == "" || strings.TrimSpace(o.AttemptID) == "" {
					mark(ProofReferenceMissing, "proof "+proofName+" lacks provenance", StatusUnverified)
					status = StatusUnverified
				} else if o.ProofOrigin == "verification_manifest" && strings.TrimSpace(o.AdmissionID) == "" {
					mark(ProofReferenceMissing, "proof "+proofName+" from manifest lacks admission", StatusUnverified)
					status = StatusUnverified
				} else if wantTask := key.task; wantTask != "" && o.TaskID != wantTask {
					mark(ProofWrongAttempt, "proof "+proofName+" belongs to another task", StatusInvalid)
					status = StatusInvalid
				} else if strings.TrimSpace(o.CandidateCommit) == "" {
					mark(ProofWrongCandidate, "proof "+proofName+" lacks candidate commit", StatusUnverified)
					status = StatusUnverified
				} else if !candidateBound(in, o.CandidateCommit) {
					mark(ProofWrongCandidate, "proof "+proofName+" is bound to another candidate", StatusInvalid)
					status = StatusInvalid
				} else if o.AttemptID != taskAttempt(taskByID, o.TaskID) && taskAttempt(taskByID, o.TaskID) != "" {
					mark(ProofWrongAttempt, "proof "+proofName+" belongs to another attempt", StatusInvalid)
					status = StatusInvalid
				} else if !hex64(o.EvidenceDigest) {
					mark(ProofTampered, "proof "+proofName+" has invalid evidence digest", StatusInvalid)
					status = StatusInvalid
				} else if !hex64(o.ImplementationDigest) || (requiredProofs[key] != "" && o.ImplementationDigest != requiredProofs[key]) {
					mark(ImplementationChanged, "proof "+proofName+" does not match current implementation digest", StatusInvalid)
					status = StatusInvalid
				} else if !o.Passed {
					mark(ProofFailed, "proof "+proofName+" was observed and failed", StatusFailed)
					status = StatusFailed
				}
				if status == StatusVerified {
					verifiedProofs++
					row.Proofs = append(row.Proofs, Proof{
						TestName: o.TestName, TestFile: o.TestFile, EvidenceRef: o.EvidenceRef,
						EvidenceDigest: o.EvidenceDigest, ManifestID: o.ManifestID,
						ImplementationDigest: o.ImplementationDigest, RunID: o.RunID,
						TaskID: o.TaskID, AttemptID: o.AttemptID, AdmissionID: o.AdmissionID,
						ProofOrigin: o.ProofOrigin, CandidateCommit: o.CandidateCommit,
						Status: status, Passed: o.Passed, Observed: o.Observed,
					})
				}
			}
			if !matched {
				mark(MissingProof, "required proof "+proofName+" has no explicit observation", StatusUnverified)
			}
		}
		row.Findings = rowFindings
		switch {
		case invalid:
			row.Status = StatusInvalid
		case failed:
			row.Status = StatusFailed
		case unverified || len(requiredProofs) == 0 || verifiedProofs == 0:
			row.Status = StatusUnverified
		default:
			row.Status = StatusVerified
		}
		row.Satisfied = row.Status == StatusVerified && len(row.PublicInterface) > 0 && len(row.Implementations) > 0 && len(row.Proofs) > 0
		if !row.Satisfied {
			out.Complete = false
		}
		out.Rows = append(out.Rows, row)
	}
	if len(out.Findings) > 0 || len(out.Rows) == 0 {
		out.Complete = false
	}
	if len(out.Findings) == 0 && len(out.Rows) > 0 {
		for _, row := range out.Rows {
			if !row.Satisfied {
				out.Complete = false
				break
			}
		}
	}
	if in.TaskScoped && len(out.Findings) == 0 && len(out.Rows) > 0 {
		complete := true
		for _, row := range out.Rows {
			if len(row.PublicInterface) == 0 || len(row.Implementations) == 0 || len(row.RequiredProofs) == 0 {
				complete = false
				break
			}
		}
		if complete {
			out.Complete = true
		}
	}
	return out
}

func candidateBound(in Input, proofCandidate string) bool {
	if in.CandidateCommit != "" {
		return proofCandidate == in.CandidateCommit
	}
	if in.IntegratedCandidate != "" {
		if proofCandidate == in.IntegratedCandidate {
			return true
		}
		return in.CandidateAncestry[proofCandidate]
	}
	return true
}

func taskAttempt(tasks map[string]Task, id string) string {
	if t, ok := tasks[id]; ok {
		return t.AttemptID
	}
	return ""
}

func targeted(f Finding) RepairAction {
	switch f.Kind {
	case MissingInterface, MissingImplementation, MissingImplementationReference, InterfaceOutOfScope:
		return RepairAction{RequirementID: f.RequirementID, Action: "repair", Target: "plan_or_implementation_scope", Reason: f.Detail}
	case MissingRequirement:
		return RepairAction{RequirementID: f.RequirementID, Action: "repair", Target: "requirement_task_mapping", Reason: f.Detail}
	case MissingContract:
		return RepairAction{RequirementID: f.RequirementID, Action: "repair", Target: "contract_digest", Reason: f.Detail}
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
