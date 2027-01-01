package traceability_test

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/traceability"
)

const testDigest = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func completeInput() traceability.Input {
	return traceability.Input{
		ContractDigest:  "sha256:contract-v1",
		CandidateCommit: "candidate-current",
		Requirements:    []traceability.Requirement{{ID: "FR-01", Text: "Enforce invariant"}},
		Tasks: []traceability.Task{{
			ID: "T-01", RequirementIDs: []string{"FR-01"}, AttemptID: "att-1",
			ExpectedFiles: []string{"internal/service/state.go", "internal/service/state_test.go"},
		}},
		Artifacts: []traceability.Artifact{{
			RequirementID: "FR-01", PublicInterface: "POST /state", Implementation: "internal/service/state.go",
			ImplementationRef: "func Transition", ImplementationDigest: testDigest,
			RequiredProof: "TestStateTransition", TaskID: "T-01",
		}},
		Observations: []traceability.Observation{{
			RequirementID: "FR-01", TestName: "TestStateTransition", TestFile: "internal/service/state_test.go",
			EvidenceRef: "manifest:vman-1", EvidenceDigest: testDigest, ManifestID: "vman-1",
			ImplementationDigest: testDigest,
			RunID:                "run-1", TaskID: "T-01", AttemptID: "att-1", AdmissionID: "vadm-1", ProofOrigin: "verification_manifest",
			CandidateCommit: "candidate-current", Passed: true, Observed: true,
		}},
	}
}

func TestFunctionalCoverageCompleteMatrix(t *testing.T) {
	m := traceability.Verify(completeInput())
	if !m.Complete || len(m.Rows) != 1 || len(m.Findings) != 0 || len(m.TargetedRepairs) != 0 {
		t.Fatalf("complete matrix refused: %+v", m)
	}
	row := m.Rows[0]
	if !row.Satisfied || row.Status != traceability.StatusVerified || len(row.PublicInterface) != 1 || len(row.Implementations) != 1 || len(row.Proofs) != 1 || len(row.Proofs[0].TestName) == 0 {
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
	in.Observations[0].CandidateCommit = "candidate-old"
	m := traceability.Verify(in)
	if m.Complete || len(m.Findings) == 0 || m.Findings[0].Kind != traceability.ProofWrongCandidate || m.Rows[0].Status != traceability.StatusInvalid {
		t.Fatalf("wrong-candidate proof accepted: %+v", m)
	}
	in.Observations[0].CandidateCommit = "candidate-current"
	if m := traceability.Verify(in); !m.Complete {
		t.Fatalf("candidate-bound complete proof rejected: %+v", m)
	}
}

func TestFunctionalTitleIsNotInterfaceEvidence(t *testing.T) {
	in := completeInput()
	in.Artifacts[0].PublicInterface = ""
	m := traceability.Verify(in)
	if m.Complete || m.Rows[0].Status != traceability.StatusUnverified {
		t.Fatalf("missing explicit interface became verified: %+v", m.Rows[0])
	}
}

func TestFunctionalExpectedFileIsNotImplementationProof(t *testing.T) {
	in := completeInput()
	in.Artifacts[0].ImplementationRef = ""
	m := traceability.Verify(in)
	if m.Complete || m.Rows[0].Status != traceability.StatusUnverified {
		t.Fatalf("expected file alone became implementation proof: %+v", m.Rows[0])
	}
}

func TestFunctionalProductionFileIsNotTestFallback(t *testing.T) {
	in := completeInput()
	in.Observations[0].TestFile = ""
	m := traceability.Verify(in)
	if m.Complete || m.Rows[0].Status != traceability.StatusUnverified {
		t.Fatalf("production file acted as test fallback: %+v", m.Rows[0])
	}
}

func TestFunctionalGreenGateDoesNotCoverAllRequirements(t *testing.T) {
	in := completeInput()
	in.Requirements = append(in.Requirements,
		traceability.Requirement{ID: "FR-02", Text: "Second"},
		traceability.Requirement{ID: "FR-03", Text: "Third"})
	in.Tasks[0].RequirementIDs = []string{"FR-01", "FR-02", "FR-03"}
	in.Observations[0].TestName = "task:T-01"
	in.Artifacts[0].RequiredProof = "task:T-01"
	m := traceability.Verify(in)
	if m.Complete || m.Rows[0].Status != traceability.StatusVerified || m.Rows[1].Status != traceability.StatusUnverified || m.Rows[2].Status != traceability.StatusUnverified {
		t.Fatalf("green aggregate gate covered unmapped requirements: %+v", m.Rows)
	}
}

func TestFunctionalExplicitRequirementProof(t *testing.T) {
	m := traceability.Verify(completeInput())
	if !m.Complete || m.Rows[0].Status != traceability.StatusVerified || len(m.Rows[0].Proofs) != 1 || m.Rows[0].Proofs[0].EvidenceRef == "" || m.Rows[0].Proofs[0].CandidateCommit != "candidate-current" {
		t.Fatalf("explicit proof rejected: %+v", m)
	}
}

func TestFunctionalPartialCoverage(t *testing.T) {
	in := completeInput()
	baseReq := in.Requirements[0]
	baseArt := in.Artifacts[0]
	baseObs := in.Observations[0]
	in.Requirements = []traceability.Requirement{baseReq, {ID: "FR-02", Text: "Second"}, {ID: "FR-03", Text: "Third"}}
	in.Tasks[0].RequirementIDs = []string{"FR-01", "FR-02", "FR-03"}
	for _, id := range []string{"FR-02", "FR-03"} {
		a := baseArt
		a.RequirementID = id
		o := baseObs
		o.RequirementID = id
		o.TestName = "Test" + id
		a.RequiredProof = o.TestName
		in.Artifacts = append(in.Artifacts, a)
		if id == "FR-02" {
			in.Observations = append(in.Observations, o)
		}
	}
	m := traceability.Verify(in)
	verified := 0
	for _, row := range m.Rows {
		if row.Status == traceability.StatusVerified {
			verified++
		}
	}
	if m.Complete || verified != 2 || len(m.Rows) != 3 {
		t.Fatalf("partial coverage wrong: complete=%v verified=%d rows=%+v", m.Complete, verified, m.Rows)
	}
}

func TestFunctionalExplicitSharedProof(t *testing.T) {
	in := completeInput()
	in.Requirements = append(in.Requirements, traceability.Requirement{ID: "FR-02", Text: "Second"})
	in.Tasks[0].RequirementIDs = []string{"FR-01", "FR-02"}
	shared := in.Artifacts[0]
	shared.RequirementID = "FR-02"
	in.Artifacts = append(in.Artifacts, shared)
	obs2 := in.Observations[0]
	obs2.RequirementID = "FR-02"
	in.Observations = append(in.Observations, obs2)
	m := traceability.Verify(in)
	if !m.Complete || m.Rows[0].Status != traceability.StatusVerified || m.Rows[1].Status != traceability.StatusVerified {
		t.Fatalf("explicit shared proof rejected: %+v", m)
	}
}

func TestFunctionalFailedProofCannotBePromoted(t *testing.T) {
	in := completeInput()
	in.Observations[0].Passed = false
	m := traceability.Verify(in)
	if m.Complete || m.Rows[0].Status != traceability.StatusFailed {
		t.Fatalf("failed proof promoted: %+v", m.Rows[0])
	}
}

func TestFunctionalForeignCandidateRejected(t *testing.T) {
	in := completeInput()
	in.Observations[0].CandidateCommit = "foreign"
	m := traceability.Verify(in)
	if m.Complete || m.Rows[0].Status != traceability.StatusInvalid {
		t.Fatalf("foreign candidate accepted: %+v", m.Rows[0])
	}
}

func TestFunctionalWrongAttemptRejected(t *testing.T) {
	in := completeInput()
	in.Tasks[0].AttemptID = "att-1"
	in.Observations[0].AttemptID = "att-other"
	m := traceability.Verify(in)
	if m.Complete || m.Rows[0].Status != traceability.StatusInvalid {
		t.Fatalf("wrong attempt accepted: %+v", m.Rows[0])
	}
}

func TestFunctionalTamperedEvidenceRejected(t *testing.T) {
	in := completeInput()
	in.Observations[0].EvidenceDigest = "tampered"
	m := traceability.Verify(in)
	if m.Complete || m.Rows[0].Status != traceability.StatusInvalid {
		t.Fatalf("tampered evidence accepted: %+v", m.Rows[0])
	}
}

func TestFunctionalChangedImplementationRequiresFreshProof(t *testing.T) {
	in := completeInput()
	in.Artifacts[0].ImplementationDigest = strings.Repeat("b", 64)
	m := traceability.Verify(in)
	if m.Complete || m.Rows[0].Status == traceability.StatusVerified {
		t.Fatalf("changed implementation stayed verified: %+v", m.Rows[0])
	}
}

func TestFunctionalGenericProjectWithoutRecipe(t *testing.T) {
	in := completeInput()
	in.Tasks[0].ID = "any-task"
	in.Artifacts[0].TaskID = "any-task"
	in.Observations[0].TaskID = "any-task"
	m := traceability.Verify(in)
	if !m.Complete || m.Rows[0].Status != traceability.StatusVerified {
		t.Fatalf("generic project rejected: %+v", m)
	}
}

func TestSharedCheckNeedsObservationPerTask(t *testing.T) {
	in := completeInput()
	task, artifact, obs := in.Tasks[0], in.Artifacts[0], in.Observations[0]
	task.ID, task.AttemptID = "T-02", "att-2"
	artifact.TaskID, obs.TaskID, obs.AttemptID = task.ID, task.ID, task.AttemptID
	obs.AdmissionID = "vadm-2"
	in.Tasks = append(in.Tasks, task)
	in.Artifacts = append(in.Artifacts, artifact)
	in.Observations = []traceability.Observation{obs}
	if traceability.Verify(in).Complete {
		t.Error("one check counted for two tasks")
	}
	in.Observations = append(in.Observations, completeInput().Observations[0])
	if !traceability.Verify(in).Complete {
		t.Error("distinct task observations rejected")
	}
}
