package traceability_test

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/traceability"
)

func completeInput() traceability.Input {
	return traceability.Input{
		Requirements: []traceability.Requirement{{ID: "FR-01", Text: "Enforce invariant"}},
		Tasks: []traceability.Task{{
			ID: "T-01", RequirementIDs: []string{"FR-01"},
			ExpectedFiles: []string{"internal/service/state.go", "internal/service/state_test.go"},
		}},
		Artifacts: []traceability.Artifact{{
			RequirementID: "FR-01", PublicInterface: "POST /state", Implementation: "internal/service/state.go",
			RequiredProof: "TestStateTransition",
		}},
		Observations: []traceability.Observation{{
			RequirementID: "FR-01", TestName: "TestStateTransition", TestFile: "internal/service/state_test.go",
			EvidenceRef: "sha256:abc", Passed: true, Observed: true,
		}},
	}
}

func TestFunctionalCoverageCompleteMatrix(t *testing.T) {
	m := traceability.Verify(completeInput())
	if !m.Complete || len(m.Rows) != 1 || len(m.Findings) != 0 || len(m.TargetedRepairs) != 0 {
		t.Fatalf("complete matrix refused: %+v", m)
	}
	row := m.Rows[0]
	if !row.Satisfied || len(row.PublicInterface) != 1 || len(row.Implementations) != 1 || len(row.Proofs) != 1 || len(row.Proofs[0].TestName) == 0 {
		t.Fatalf("incomplete row: %+v", row)
	}
	if err := m.RequireComplete(); err != nil {
		t.Fatal(err)
	}
}

func TestFunctionalCoverageMissingLinksTriggerTargetedVerificationOrRepair(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*traceability.Input)
		kind   traceability.FindingKind
		action string
	}{
		{"missing task", func(in *traceability.Input) { in.Tasks = nil }, traceability.MissingRequirement, "repair"},
		{"missing interface", func(in *traceability.Input) { in.Artifacts[0].PublicInterface = "" }, traceability.MissingInterface, "repair"},
		{"missing implementation", func(in *traceability.Input) { in.Artifacts[0].Implementation = "" }, traceability.MissingImplementation, "repair"},
		{"out of scope", func(in *traceability.Input) { in.Artifacts[0].Implementation = "elsewhere.go" }, traceability.InterfaceOutOfScope, "repair"},
		{"missing proof declaration", func(in *traceability.Input) { in.Artifacts[0].RequiredProof = "" }, traceability.MissingProof, "verify"},
		{"missing observation", func(in *traceability.Input) { in.Observations = nil }, traceability.MissingProof, "verify"},
		{"failed proof", func(in *traceability.Input) { in.Observations[0].Passed = false }, traceability.ProofFailed, "verify"},
		{"unobserved proof", func(in *traceability.Input) { in.Observations[0].Observed = false }, traceability.ProofUnobserved, "verify"},
		{"missing reference", func(in *traceability.Input) { in.Observations[0].EvidenceRef = "" }, traceability.ProofReferenceMissing, "verify"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := completeInput()
			tc.mutate(&in)
			m := traceability.Verify(in)
			if m.Complete || len(m.Findings) == 0 || len(m.TargetedRepairs) == 0 {
				t.Fatalf("incomplete input accepted: %+v", m)
			}
			foundKind, foundAction := false, false
			for _, f := range m.Findings {
				if f.Kind == tc.kind && f.RequirementID == "FR-01" {
					foundKind = true
				}
			}
			for _, r := range m.TargetedRepairs {
				if r.RequirementID == "FR-01" && r.Action == tc.action && strings.TrimSpace(r.Target) != "" && strings.TrimSpace(r.Reason) != "" {
					foundAction = true
				}
			}
			if !foundKind || !foundAction {
				t.Fatalf("missing targeted finding %s/%s: %+v", tc.kind, tc.action, m)
			}
			if err := m.RequireComplete(); err == nil {
				t.Fatal("incomplete matrix passed RequireComplete")
			}
		})
	}
}

func TestFunctionalCoverageRejectsProofBoundToAnotherCandidate(t *testing.T) {
	in := completeInput()
	in.CandidateCommit = "candidate-current"
	in.Observations[0].CandidateCommit = "candidate-old"
	m := traceability.Verify(in)
	if m.Complete || len(m.Findings) == 0 || m.Findings[0].Kind != traceability.ProofWrongCandidate {
		t.Fatalf("wrong-candidate proof accepted: %+v", m)
	}
	in.Observations[0].CandidateCommit = "candidate-current"
	if m := traceability.Verify(in); !m.Complete {
		t.Fatalf("candidate-bound complete proof rejected: %+v", m)
	}
}
