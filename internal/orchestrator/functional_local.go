package orchestrator

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/gates"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/traceability"
)

// A local, uncommitted workspace has no trusted container manifest. Only the
// mandatory gate pinned before execution can authorize a local file check.
// Its committed declaration is "# vibe-covers <requirement> <implementation>".
const localCheck = "scripts/check"

type localProof struct {
	Gate, Output, Snapshot, Script string
	Files                          map[string]string
}

func localHead(dir string) string {
	head, err := exec.Command("git", "-C", dir, "rev-parse", "--verify", "HEAD").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(head))
}

func captureLocalProof(dir, head string, task contracts.PlanTask, snapshot gates.WorktreeSnapshot, g gateResult) string {
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return ""
	}
	script, ok := candidateFile(dir, head, localCheck)
	if !ok || head != localHead(dir) || !g.passed {
		return ""
	}
	if _, dirty := snapshot[localCheck]; dirty {
		return ""
	}
	tree, _ := json.Marshal([]any{head, snapshot})
	p := localProof{Gate: g.id, Output: g.hash, Snapshot: digestBytes(tree), Script: digestBytes(script), Files: map[string]string{}}
	for _, rid := range task.RequirementIDs {
		for _, file := range task.ExpectedFiles {
			if strings.ContainsAny(file+rid, "\r\n") || contracts.ValidateWorkspacePath(file) != nil || file == localCheck || !bytes.Contains(append([]byte("\n"), script...), []byte("\n# vibe-covers "+rid+" "+file+"\n")) {
				continue
			}
			if _, seen := p.Files[rid]; seen {
				return ""
			}
			path, err := filepath.EvalSymlinks(filepath.Join(dir, file))
			if err != nil || path != filepath.Join(dir, file) {
				continue
			}
			info, err := os.Stat(path)
			if err != nil || !info.Mode().IsRegular() {
				continue
			}
			raw, err := os.ReadFile(path)
			if err == nil && len(bytes.TrimSpace(raw)) != 0 {
				p.Files[rid] = file + "=" + digestBytes(raw)
			}
		}
	}
	if len(p.Files) == 0 {
		return ""
	}
	raw, _ := json.Marshal(p)
	return string(raw)
}

func localFunctionalEvidence(ctx context.Context, conn storage.Conn, task storage.Task, attempt string, claims map[string]functionalClaim, rows []storage.GateResult, in *traceability.Input) {
	for _, g := range rows {
		if g.TaskID != task.ID || g.RunID != task.RunID || g.AttemptID != attempt || !g.Passed || g.ExitCode != 0 {
			continue
		}
		var cmd []string
		if json.Unmarshal([]byte(g.CommandJSON), &cmd) != nil || gates.ValidateMandatoryGateCommand(cmd) != nil {
			continue
		}
		var raw string
		if err := conn.QueryRowContext(ctx, `SELECT payload_json FROM events WHERE run_id=? AND task_id=? AND type='gate.local_proof' AND actor=? AND correlation_id=?`, task.RunID, task.ID, ActorOrchestrator, g.ID).Scan(&raw); err != nil {
			continue
		}
		var p localProof
		if json.Unmarshal([]byte(raw), &p) != nil || p.Gate != g.ID || p.Output != g.OutputHash || len(p.Script) != 64 || len(p.Snapshot) != 64 {
			continue
		}
		in.CandidateCommit = p.Snapshot
		for _, rid := range task.RequirementIDs {
			c, ok := claims[rid]
			if !ok || c.TestFile != localCheck || c.ImplementationRef != "ref:"+c.Implementation || (c.Proof != "gate:"+g.ID && c.Proof != "gate:command:"+g.CommandJSON) {
				continue
			}
			digest, ok := strings.CutPrefix(p.Files[rid], c.Implementation+"=")
			if !ok {
				continue
			}
			in.Artifacts = append(in.Artifacts, traceability.Artifact{RequirementID: rid, TaskID: task.ID, ContractDigest: in.ContractDigest, PublicInterface: c.Interface, Implementation: c.Implementation, ImplementationRef: c.ImplementationRef, ImplementationDigest: digest, RequiredProof: c.Proof})
			in.Observations = append(in.Observations, traceability.Observation{RequirementID: rid, TestName: c.Proof, TestFile: localCheck, ImplementationDigest: digest, RunID: task.RunID, TaskID: task.ID, AttemptID: attempt, CandidateCommit: p.Snapshot, Observed: true, Passed: true, EvidenceRef: "gate:" + g.ID, EvidenceDigest: g.OutputHash, ProofOrigin: "local_mandatory_gate"})
		}
	}
}
