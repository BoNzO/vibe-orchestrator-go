package orchestrator

import (
	"context"
	"fmt"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/traceability"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

func firstImplementation(files []string) string {
	for _, f := range files {
		if !strings.HasSuffix(f, "_test.go") {
			return f
		}
	}
	if len(files) == 0 {
		return ""
	}
	return files[0]
}

func firstTestFile(files []string) string {
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			return f
		}
	}
	return firstImplementation(files)
}

// taskFunctionalMatrixTx builds task-scoped functional evidence from
// persisted task scope and observed gate/manifest proof. Model review text is
// intentionally not used as proof; it remains advisory evidence elsewhere.
func taskFunctionalMatrixTx(ctx context.Context, db *storage.DB, conn storage.Conn, task storage.Task, attemptID, candidateCommit string) (*traceability.Matrix, error) {
	if len(task.RequirementIDs) == 0 {
		m := traceability.Verify(traceability.Input{})
		return &m, nil
	}
	input := traceability.Input{CandidateCommit: candidateCommit}
	impl := firstImplementation(task.ExpectedFiles)
	for _, rid := range task.RequirementIDs {
		input.Requirements = append(input.Requirements, traceability.Requirement{ID: rid, Text: rid})
		input.Artifacts = append(input.Artifacts, traceability.Artifact{
			RequirementID: rid, PublicInterface: strings.TrimSpace(task.Title),
			Implementation: impl, RequiredProof: "task:" + task.ID, TaskID: task.ID,
		})
	}
	input.Tasks = append(input.Tasks, traceability.Task{
		ID: task.ID, RequirementIDs: append([]string(nil), task.RequirementIDs...),
		ExpectedFiles: append([]string(nil), task.ExpectedFiles...), AcceptanceCriteria: append([]string(nil), task.AcceptanceCriteria...),
	})
	rows, err := db.ListGateResults(ctx, conn, attemptID)
	if err != nil {
		return nil, err
	}
	var proofName, testFile, evidenceRef, proofCandidate string
	passed, observed := false, false
	if len(rows) > 0 {
		all := true
		ids := make([]string, 0, len(rows))
		for _, g := range rows {
			if g.TaskID != "" && g.TaskID != task.ID {
				continue
			}
			ids = append(ids, g.ID)
			if !g.Passed {
				all = false
			}
		}
		if len(ids) > 0 {
			passed = all
			observed = true
			proofName = "task:" + task.ID
			testFile = firstTestFile(task.ExpectedFiles)
			evidenceRef = "gates:" + strings.Join(ids, ",")
		}
	} else {
		check, cerr := verification.CheckTaskApprovalTx(ctx, db, conn, task.ID, attemptID)
		if cerr == nil && check.Enforced && check.Manifest.Status == verification.StatusPassed {
			passed, observed = true, true
			proofName = "task:" + task.ID
			testFile = firstTestFile(task.ExpectedFiles)
			evidenceRef = check.Manifest.ManifestHash
			proofCandidate = check.Manifest.CandidateCommit
		}
	}
	for _, rid := range task.RequirementIDs {
		input.Observations = append(input.Observations, traceability.Observation{
			RequirementID: rid, TestName: proofName, TestFile: testFile,
			EvidenceRef: evidenceRef, CandidateCommit: proofCandidate,
			Passed: passed, Observed: observed,
		})
	}
	m := traceability.Verify(input)
	return &m, nil
}

func taskFunctionalMatrix(ctx context.Context, db *storage.DB, task storage.Task, attemptID, candidateCommit string) (*traceability.Matrix, error) {
	var out *traceability.Matrix
	err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		var err error
		out, err = taskFunctionalMatrixTx(ctx, db, conn, task, attemptID, candidateCommit)
		return err
	})
	return out, err
}

// runFunctionalMatrix builds delivery-level coverage across the frozen plan
// requirements and all mapped tasks. A requirement distributed across tasks
// needs observed proof for every task mapping it.
func runFunctionalMatrix(ctx context.Context, db *storage.DB, snap LoopSnapshot, tasks []storage.Task, candidateCommit string) (*traceability.Matrix, error) {
	if len(snap.Plan.Requirements) == 0 && len(tasks) == 0 {
		return nil, nil
	}
	input := traceability.Input{CandidateCommit: candidateCommit}
	reqIDs := map[string]bool{}
	for _, req := range snap.Plan.Requirements {
		input.Requirements = append(input.Requirements, traceability.Requirement{ID: req.ID, Text: req.Text, AcceptanceCriteria: req.AcceptanceCriteria})
		reqIDs[req.ID] = true
	}
	if len(input.Requirements) == 0 {
		for _, t := range tasks {
			for _, rid := range t.RequirementIDs {
				if !reqIDs[rid] {
					reqIDs[rid] = true
					input.Requirements = append(input.Requirements, traceability.Requirement{ID: rid, Text: rid})
				}
			}
		}
	}
	for _, t := range tasks {
		if t.PlanVersionID != "" && snap.PlanVersionID != "" && t.PlanVersionID != snap.PlanVersionID {
			continue
		}
		input.Tasks = append(input.Tasks, traceability.Task{
			ID: t.ID, RequirementIDs: append([]string(nil), t.RequirementIDs...),
			ExpectedFiles: append([]string(nil), t.ExpectedFiles...), AcceptanceCriteria: append([]string(nil), t.AcceptanceCriteria...),
		})
		impl := firstImplementation(t.ExpectedFiles)
		approved := TaskStatus(t.Status) == TaskApproved
		var obs traceability.Observation
		if approved && t.AttemptCount > 0 {
			att, err := db.GetAttempt(ctx, db, t.ID, t.AttemptCount)
			if err != nil {
				return nil, fmt.Errorf("orchestrator: functional delivery attempt for task %s: %w", t.ID, err)
			}
			m, err := taskFunctionalMatrix(ctx, db, t, att.ID, candidateCommit)
			if err != nil {
				return nil, err
			}
			if len(m.Rows) > 0 && len(m.Rows[0].Proofs) > 0 {
				p := m.Rows[0].Proofs[0]
				obs = traceability.Observation{TestName: p.TestName, TestFile: p.TestFile, EvidenceRef: p.EvidenceRef, Passed: p.Passed, Observed: p.Observed}
			}
		}
		for _, rid := range t.RequirementIDs {
			input.Artifacts = append(input.Artifacts, traceability.Artifact{
				RequirementID: rid, PublicInterface: strings.TrimSpace(t.Title),
				Implementation: impl, RequiredProof: "task:" + t.ID, TaskID: t.ID,
			})
			o := obs
			o.RequirementID = rid
			if o.TestName == "" {
				o.TestName = "task:" + t.ID
			}
			if o.TestFile == "" {
				o.TestFile = firstTestFile(t.ExpectedFiles)
			}
			if o.EvidenceRef == "" && !approved {
				o.Observed = false
			}
			input.Observations = append(input.Observations, o)
		}
	}
	m := traceability.Verify(input)
	return &m, nil
}

// FunctionalRequirementSummary is the serialized delivery view.
type FunctionalRequirementSummary struct {
	RequirementID   string   `json:"requirement_id"`
	PublicInterface []string `json:"public_interfaces"`
	Implementations []string `json:"implementations"`
	Satisfied       bool     `json:"satisfied"`
}

func summarizeFunctional(m *traceability.Matrix) []FunctionalRequirementSummary {
	if m == nil {
		return nil
	}
	out := make([]FunctionalRequirementSummary, 0, len(m.Rows))
	for _, row := range m.Rows {
		out = append(out, FunctionalRequirementSummary{
			RequirementID: row.RequirementID, PublicInterface: append([]string(nil), row.PublicInterface...),
			Implementations: append([]string(nil), row.Implementations...), Satisfied: row.Satisfied,
		})
	}
	return out
}

var _ = contracts.SchemaVersion
