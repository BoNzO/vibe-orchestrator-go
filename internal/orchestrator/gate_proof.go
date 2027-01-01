package orchestrator

import (
	"context"
	"fmt"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/logging"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

type gateProof struct {
	Passed  bool
	Summary string
}

func taskGateProof(ctx context.Context, db *storage.DB, taskID, attemptID string) (gateProof, error) {
	var proof gateProof
	err := db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		var err error
		proof, err = taskGateProofTx(ctx, db, conn, taskID, attemptID)
		return err
	})
	return proof, err
}

func taskGateProofTx(ctx context.Context, db *storage.DB, conn storage.Conn, taskID, attemptID string) (gateProof, error) {
	rows, err := db.ListGateResults(ctx, conn, attemptID)
	if err != nil {
		return gateProof{}, err
	}
	if len(rows) > 0 {
		var summary strings.Builder
		passed := true
		for _, g := range rows {
			status := "pass"
			if !g.Passed {
				status = "FAIL"
				passed = false
			}
			fmt.Fprintf(&summary, "- gate:%s %s: %s (exit %d)\n", g.ID, g.CommandJSON, status, g.ExitCode)
			if !g.Passed && strings.TrimSpace(g.OutputExcerpt) != "" {
				finding := truncateRunes(logging.Redact(strings.TrimSpace(g.OutputExcerpt)), 2048)
				for _, line := range strings.Split(finding, "\n") {
					fmt.Fprintf(&summary, "    %s\n", line)
				}
			}
		}
		return gateProof{Passed: passed, Summary: summary.String()}, nil
	}
	check, err := verification.CheckTaskApprovalTx(ctx, db, conn, taskID, attemptID)
	if err != nil {
		return gateProof{}, err
	}
	if !check.Enforced {
		return gateProof{}, fmt.Errorf("no recorded gate results")
	}
	m := check.Manifest
	if m.Status != verification.StatusPassed {
		return gateProof{}, fmt.Errorf("verification manifest %s is %s", m.ID, m.Status)
	}
	proofs := make([]string, 0, len(m.Results))
	for _, r := range m.Results {
		state := "FAIL"
		if r.Passed {
			state = "pass"
		}
		proofs = append(proofs, fmt.Sprintf("%s:%s", r.ID, state))
	}
	return gateProof{
		Passed:  true,
		Summary: fmt.Sprintf("- trusted verification manifest %s: pass (scope=%s, evidence=%s, manifest=%s, proofs=[%s])\n", m.ID, m.Scope, m.EvidenceHash, m.ManifestHash, strings.Join(proofs, ",")),
	}, nil
}
