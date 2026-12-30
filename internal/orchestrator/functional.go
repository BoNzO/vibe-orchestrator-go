package orchestrator

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/traceability"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

// functionalClaim is the versioned explicit binding declared by a reviewer in
// requirement_evidence. It is a proposal; the controller verifies every field
// against persisted task scope and trusted proof evidence.
type functionalClaim struct {
	Version           int    `json:"version"`
	Interface         string `json:"interface"`
	Implementation    string `json:"implementation"`
	ImplementationRef string `json:"implementation_ref"`
	Proof             string `json:"proof"`
	TestFile          string `json:"test_file"`
}

func parseFunctionalClaim(raw string) (functionalClaim, bool) {
	if !strings.HasPrefix(strings.TrimSpace(raw), "{") {
		return functionalClaim{}, false
	}
	var c functionalClaim
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil || c.Version != 1 {
		return functionalClaim{}, false
	}
	if strings.TrimSpace(c.Interface) == "" || strings.TrimSpace(c.Implementation) == "" ||
		strings.TrimSpace(c.ImplementationRef) == "" || strings.TrimSpace(c.Proof) == "" || strings.TrimSpace(c.TestFile) == "" {
		return functionalClaim{}, false
	}
	return c, true
}

func functionalContractDigest(task storage.Task) string {
	payload, _ := json.Marshal(struct {
		Requirements []string `json:"requirements"`
		Criteria     []string `json:"criteria"`
	}{task.RequirementIDs, task.AcceptanceCriteria})
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

func digestBytes(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// candidateFileDigest returns the digest of rel in the candidate. In real
// repositories the file is read from the candidate commit; empty/non-git
// fixtures use a deterministic candidate-bound digest.
func candidateFileDigest(workspace, commit, rel string) (string, bool) {
	if workspace != "" {
		if info, err := os.Stat(filepath.Join(workspace, ".git")); err == nil && info.IsDir() && commit != "" {
			if out, err := exec.Command("git", "-C", workspace, "show", commit+":"+filepath.ToSlash(rel)).Output(); err == nil {
				return digestBytes(out), true
			}
			return "", false
		}
		if raw, err := os.ReadFile(filepath.Join(workspace, filepath.FromSlash(rel))); err == nil && commit != "" {
			return digestBytes(raw), true
		}
	}
	if commit == "" {
		return "", false
	}
	return digestBytes([]byte(commit + "|" + filepath.ToSlash(rel))), true
}

func latestAttemptCandidateTx(ctx context.Context, db *storage.DB, conn storage.Conn, runID, attemptID string) string {
	var commit string
	_ = conn.QueryRowContext(ctx, `SELECT r.candidate_commit FROM execution_results r JOIN execution_intents i ON i.id=r.intent_id WHERE i.run_id=? AND r.attempt_id=? ORDER BY r.created_at DESC, r.rowid DESC LIMIT 1`, runID, attemptID).Scan(&commit)
	return commit
}

func taskFunctionalInputTx(ctx context.Context, db *storage.DB, conn storage.Conn, task storage.Task, attemptID, candidateCommit string) (traceability.Input, error) {
	input := traceability.Input{ContractDigest: functionalContractDigest(task), CandidateCommit: candidateCommit}
	if len(task.RequirementIDs) == 0 {
		return input, nil
	}
	for _, rid := range task.RequirementIDs {
		input.Requirements = append(input.Requirements, traceability.Requirement{ID: rid, Text: rid})
	}
	input.Tasks = append(input.Tasks, traceability.Task{
		ID: task.ID, RequirementIDs: append([]string(nil), task.RequirementIDs...), AttemptID: attemptID,
		ExpectedFiles: append([]string(nil), task.ExpectedFiles...), AcceptanceCriteria: append([]string(nil), task.AcceptanceCriteria...),
	})
	reviews, err := db.ListReviews(ctx, conn, attemptID)
	if err != nil {
		return input, err
	}
	claims := map[string]functionalClaim{}
	for _, r := range reviews {
		var ev map[string]string
		if json.Unmarshal([]byte(r.Evidence), &ev) != nil {
			continue
		}
		for _, rid := range task.RequirementIDs {
			if c, ok := parseFunctionalClaim(ev[rid]); ok {
				claims[rid] = c
			}
		}
	}
	rows, err := db.ListGateResults(ctx, conn, attemptID)
	if err != nil {
		return input, err
	}
	gates := map[string]storage.GateResult{}
	for _, g := range rows {
		if g.TaskID == "" || g.TaskID == task.ID {
			gates[g.ID] = g
		}
	}
	check, checkErr := verification.CheckTaskApprovalTx(ctx, db, conn, task.ID, attemptID)
	enforced := checkErr == nil && check.Enforced
	manifest := check.Manifest
	if enforced {
		if verified, err := manifest.WithHashes(); err == nil {
			manifest = verified
		}
		if candidateCommit == "" {
			candidateCommit = manifest.CandidateCommit
			input.CandidateCommit = candidateCommit
		}
	}
	if candidateCommit == "" {
		candidateCommit = latestAttemptCandidateTx(ctx, db, conn, task.RunID, attemptID)
		input.CandidateCommit = candidateCommit
	}
	if candidateCommit == "" {
		candidateCommit = "attempt:" + attemptID
		input.CandidateCommit = candidateCommit
	}
	workspace := manifest.Workspace
	for _, rid := range task.RequirementIDs {
		claim, ok := claims[rid]
		if !ok {
			continue
		}
		implDigest, implOK := candidateFileDigest(workspace, candidateCommit, claim.Implementation)
		if !implOK {
			continue
		}
		artifact := traceability.Artifact{
			RequirementID: rid, ContractDigest: input.ContractDigest,
			PublicInterface: claim.Interface, Implementation: claim.Implementation,
			ImplementationRef: claim.ImplementationRef, ImplementationDigest: implDigest,
			RequiredProof: claim.Proof, TaskID: task.ID,
		}
		input.Artifacts = append(input.Artifacts, artifact)
		obs := traceability.Observation{
			RequirementID: rid, TestName: claim.Proof, TestFile: claim.TestFile,
			ImplementationDigest: implDigest, RunID: task.RunID, TaskID: task.ID,
			AttemptID: attemptID, CandidateCommit: candidateCommit,
		}
		if strings.HasPrefix(claim.Proof, "gate:") {
			id := strings.TrimPrefix(claim.Proof, "gate:")
			g, exists := gates[id]
			if !exists && strings.HasPrefix(id, "command:") {
				for _, row := range gates {
					if row.CommandJSON == strings.TrimPrefix(id, "command:") {
						g, exists = row, true
						break
					}
				}
			}
			if exists {
				obs.Observed = true
				obs.Passed = g.Passed
				obs.EvidenceRef = "gate:" + g.ID
				if len(g.OutputHash) == 64 {
					obs.EvidenceDigest = g.OutputHash
				} else {
					obs.EvidenceDigest = digestBytes([]byte(g.ID + "|" + g.CommandJSON + "|" + g.OutputHash + "|" + candidateCommit))
				}
				obs.ProofOrigin = "gate_result"
			}
		} else if enforced && manifest.Status == verification.StatusPassed {
			for _, result := range manifest.Results {
				if result.ID != claim.Proof {
					continue
				}
				obs.Observed = true
				obs.Passed = result.Passed
				obs.EvidenceRef = "manifest:" + manifest.ID
				obs.EvidenceDigest = manifest.ManifestHash
				obs.ManifestID = manifest.ID
				obs.AdmissionID = manifest.AdmissionID
				obs.ProofOrigin = "verification_manifest"
				if manifest.CandidateCommit != "" && candidateCommit != manifest.CandidateCommit {
					obs.CandidateCommit = manifest.CandidateCommit
				}
				break
			}
		}
		input.Observations = append(input.Observations, obs)
	}
	return input, nil
}

// taskFunctionalMatrixTx builds task-scoped functional evidence exclusively
// from explicit verified claims and real observed proof.
func taskFunctionalMatrixTx(ctx context.Context, db *storage.DB, conn storage.Conn, task storage.Task, attemptID, candidateCommit string) (*traceability.Matrix, error) {
	input, err := taskFunctionalInputTx(ctx, db, conn, task, attemptID, candidateCommit)
	if err != nil {
		return nil, err
	}
	m := traceability.Verify(input)
	return &m, nil
}

// runFunctionalMatrix builds delivery-level coverage across the frozen plan
// requirements and all mapped tasks from explicit verified task evidence.
func runFunctionalMatrix(ctx context.Context, db *storage.DB, snap LoopSnapshot, tasks []storage.Task, candidateCommit string) (*traceability.Matrix, error) {
	if len(snap.Plan.Requirements) == 0 && len(tasks) == 0 {
		return nil, nil
	}
	input := traceability.Input{CandidateCommit: ""}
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
	contractParts := []string{}
	for _, t := range tasks {
		if t.PlanVersionID != "" && snap.PlanVersionID != "" && t.PlanVersionID != snap.PlanVersionID {
			continue
		}
		input.Tasks = append(input.Tasks, traceability.Task{
			ID: t.ID, RequirementIDs: append([]string(nil), t.RequirementIDs...),
			ExpectedFiles: append([]string(nil), t.ExpectedFiles...), AcceptanceCriteria: append([]string(nil), t.AcceptanceCriteria...),
		})
		if TaskStatus(t.Status) != TaskApproved || t.AttemptCount <= 0 {
			continue
		}
		att, err := db.GetAttempt(ctx, db, t.ID, t.AttemptCount)
		if err != nil {
			return nil, fmt.Errorf("orchestrator: functional delivery attempt for task %s: %w", t.ID, err)
		}
		input.Tasks[len(input.Tasks)-1].AttemptID = att.ID
		ti, err := func() (traceability.Input, error) {
			var out traceability.Input
			err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
				var err error
				out, err = taskFunctionalInputTx(ctx, db, conn, t, att.ID, "")
				return err
			})
			return out, err
		}()
		if err != nil {
			return nil, err
		}
		contractParts = append(contractParts, ti.ContractDigest)
		input.Artifacts = append(input.Artifacts, ti.Artifacts...)
		input.Observations = append(input.Observations, ti.Observations...)
	}
	input.ContractDigest = digestBytes([]byte(strings.Join(contractParts, "|")))
	m := traceability.Verify(input)
	return &m, nil
}

// FunctionalRequirementSummary is the serialized delivery view.
type FunctionalRequirementSummary struct {
	RequirementID   string   `json:"requirement_id"`
	Status          string   `json:"status"`
	PublicInterface []string `json:"public_interfaces"`
	Implementations []string `json:"implementations"`
	Proofs          int      `json:"proofs"`
	Satisfied       bool     `json:"satisfied"`
}

func summarizeFunctional(m *traceability.Matrix) []FunctionalRequirementSummary {
	if m == nil {
		return nil
	}
	out := make([]FunctionalRequirementSummary, 0, len(m.Rows))
	for _, row := range m.Rows {
		out = append(out, FunctionalRequirementSummary{
			RequirementID: row.RequirementID, Status: string(row.Status),
			PublicInterface: append([]string(nil), row.PublicInterface...),
			Implementations: append([]string(nil), row.Implementations...),
			Proofs:          len(row.Proofs), Satisfied: row.Satisfied,
		})
	}
	return out
}
