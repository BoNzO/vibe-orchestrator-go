package phaseb

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

// syntheticSupervisor is the host oracle for the single controller-marker
// fixture. It cannot approve generic tasks: it requires the real hardened
// verification/attestation checks and independently reads the exact candidate
// bytes. The verdict still travels through the normal review state machine.
type syntheticSupervisor struct {
	db        *storage.DB
	request   orchestrator.ReviewRequest
	workspace func(string) (string, error)
}

func (r syntheticSupervisor) Run(ctx context.Context, _ opencode.RunConfig) (opencode.Outcome, error) {
	if _, err := verification.CheckTaskApproval(ctx, r.db, r.request.TaskID, r.request.AttemptID); err != nil {
		return opencode.Outcome{}, err
	}
	task, err := r.db.GetTask(ctx, r.db, r.request.TaskID)
	if err != nil {
		return opencode.Outcome{}, err
	}
	if task.RunID != r.request.RunID || len(task.ExpectedFiles) != 1 || task.ExpectedFiles[0] != "app.txt" || len(task.RequirementIDs) == 0 {
		return opencode.Outcome{}, fmt.Errorf("phaseb: supervisor supports only the controller-marker fixture")
	}
	candidate, err := verification.LatestCandidate(ctx, r.db, r.request.RunID)
	if err != nil {
		return opencode.Outcome{}, err
	}
	root, err := r.workspace(candidate.Workspace)
	if err != nil {
		return opencode.Outcome{}, err
	}
	raw, err := exec.CommandContext(ctx, "git", "-C", root, "show", candidate.Commit+":app.txt").Output()
	if err != nil || string(raw) != "V1_CONTROLLER_IN_VM_OK\n" {
		return opencode.Outcome{}, fmt.Errorf("phaseb: candidate controller marker mismatch")
	}
	manifest, err := verification.ManifestForAttempt(ctx, r.db, r.request.RunID, r.request.AttemptID)
	if err != nil {
		return opencode.Outcome{}, err
	}
	proofID := ""
	for _, result := range manifest.Results {
		if result.Passed {
			proofID = result.ID
			break
		}
	}
	if proofID == "" {
		return opencode.Outcome{}, fmt.Errorf("phaseb: controller marker manifest has no passed proof")
	}
	claimRaw, err := json.Marshal(map[string]any{
		"version": 1, "interface": "controller marker", "implementation": task.ExpectedFiles[0],
		"implementation_ref": "ref:" + task.ExpectedFiles[0], "proof": proofID, "test_file": "app_test.go",
	})
	if err != nil {
		return opencode.Outcome{}, err
	}
	evidence := make(map[string]string, len(task.RequirementIDs))
	for _, id := range task.RequirementIDs {
		evidence[id] = string(claimRaw)
	}
	review := contracts.Review{SchemaVersion: contracts.SchemaVersion, TaskID: task.ID, Verdict: contracts.VerdictApprove, Findings: []contracts.Finding{}, RequirementEvidence: evidence, Rationale: "exact controller marker independently verified"}
	body, err := json.Marshal(review)
	if err != nil {
		return opencode.Outcome{}, err
	}
	return opencode.Outcome{Result: opencode.Result{TerminalReason: "stop", Texts: []string{string(body)}}}, nil
}
