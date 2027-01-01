package orchestrator

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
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
	var fields map[string]json.RawMessage
	if contracts.ValidateJSONObject([]byte(raw)) != nil || json.Unmarshal([]byte(raw), &fields) != nil || len(fields) != 6 {
		return functionalClaim{}, false
	}
	for _, key := range []string{"version", "interface", "implementation", "implementation_ref", "proof", "test_file"} {
		if fields[key] == nil {
			return functionalClaim{}, false
		}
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

func sameFunctionalBinding(a, b functionalClaim) bool {
	a.Interface = b.Interface
	return a == b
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

// Read only ordinary files from the exact object, including in linked worktrees.
func candidateFile(workspace, commit, rel string) ([]byte, bool) {
	if workspace == "" || !verification.ValidCommit(commit) || !fs.ValidPath(rel) || rel == "." {
		return nil, false
	}
	if _, err := os.Lstat(filepath.Join(workspace, ".git")); err != nil {
		return nil, false
	}
	git := func(args ...string) ([]byte, error) {
		return exec.Command("git", append([]string{"--no-replace-objects", "--literal-pathspecs", "-C", workspace}, args...)...).Output()
	}
	meta, err := git("ls-tree", "-z", commit, "--", rel)
	if err != nil || (!bytes.HasPrefix(meta, []byte("100644 blob ")) && !bytes.HasPrefix(meta, []byte("100755 blob "))) {
		return nil, false
	}
	raw, err := git("cat-file", "blob", commit+":"+rel)
	return raw, err == nil
}

func candidateFileDigest(workspace, commit, rel string) (string, bool) {
	raw, ok := candidateFile(workspace, commit, rel)
	if !ok {
		return "", false
	}
	return digestBytes(raw), true
}

func taskFunctionalInputTx(ctx context.Context, db *storage.DB, conn storage.Conn, task storage.Task, attemptID, deliveryCandidate, deliveryWorkspace string) (traceability.Input, error) {
	input := traceability.Input{ContractDigest: functionalContractDigest(task)}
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
	differentDescriptions := map[string]bool{}
	input.InvalidBindings = map[string]bool{}
	for _, r := range reviews {
		var ev map[string]string
		if json.Unmarshal([]byte(r.Evidence), &ev) != nil || (ev != nil && contracts.ValidateJSONObject([]byte(r.Evidence)) != nil) {
			for _, rid := range task.RequirementIDs {
				input.InvalidBindings[rid] = true
			}
			continue
		}
		for _, rid := range task.RequirementIDs {
			if _, exists := ev[rid]; !exists {
				continue
			}
			c, ok := parseFunctionalClaim(ev[rid])
			if !ok {
				input.InvalidBindings[rid] = true
				continue
			}
			if prior, seen := claims[rid]; seen {
				// Keep the first description. Only run-scope bindings allow
				// different wording, and all structured fields must still match.
				if prior.Interface != c.Interface {
					differentDescriptions[rid] = true
				}
				if !sameFunctionalBinding(prior, c) {
					input.InvalidBindings[rid] = true
				}
				continue
			}
			claims[rid] = c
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
	enforced := false
	var manifest verification.Manifest
	if deliveryCandidate != "" {
		if m, err := verification.ManifestForAttempt(ctx, db, task.RunID, attemptID); err == nil &&
			m.Status == verification.StatusPassed && m.Scope == verification.ScopeTask &&
			m.TaskID == task.ID && m.AttemptID == attemptID && verification.ValidateManifest(m) == nil {
			manifest, enforced = m, true
		}
	} else {
		check, checkErr := verification.CheckTaskApprovalTx(ctx, db, conn, task.ID, attemptID)
		if checkErr == nil && !check.Enforced {
			for rid := range differentDescriptions {
				input.InvalidBindings[rid] = true
			}
			localFunctionalEvidence(ctx, conn, task, attemptID, claims, rows, &input)
			return input, nil
		}
		if checkErr == nil && check.Enforced {
			manifest, enforced = check.Manifest, true
		}
	}
	if enforced {
		if err := verification.ValidateManifest(manifest); err != nil {
			return input, fmt.Errorf("functional coverage: %w", err)
		}
	}
	if !enforced || !verification.ValidCommit(manifest.CandidateCommit) {
		return input, nil
	}
	policy, err := verification.PolicyForEvidence(ctx, conn, task.RunID, manifest.PolicyVersion)
	if err != nil || policy.Hash != manifest.PolicyHash {
		return input, fmt.Errorf("functional coverage: invalid policy for %s", task.ID)
	}
	proofCandidate := manifest.CandidateCommit
	workspace := manifest.Workspace
	input.CandidateCommit = proofCandidate
	// Delivery checks the current implementation digest at the integrated
	// candidate while preserving each historical proof's original candidate.
	artifactCommit := proofCandidate
	artifactWS := workspace
	if deliveryCandidate != "" {
		artifactCommit = deliveryCandidate
		if deliveryWorkspace != "" {
			artifactWS = deliveryWorkspace
		}
	}
	taskApproval := deliveryCandidate == ""
	for _, rid := range task.RequirementIDs {
		claim, ok := claims[rid]
		if !ok {
			continue
		}
		binding, bound := verification.FunctionalBindingFor(policy.Policy, rid)
		if !bound {
			// Legacy policies without explicit requirement bindings authorize no
			// functional coverage for this requirement.
			continue
		}
		if claim.TestFile != binding.TestFile || claim.Implementation == binding.TestFile {
			input.InvalidBindings[rid] = true
			continue
		}
		var check verification.Check
		checkFound := false
		for _, candidateCheck := range policy.Policy.Checks {
			if candidateCheck.ID == binding.CheckID {
				check, checkFound = candidateCheck, true
				break
			}
		}
		if !checkFound {
			input.InvalidBindings[rid] = true
			continue
		}
		requirementScoped := check.Scope == verification.ScopeRun
		gateRef := "gate:trusted-" + manifest.ID + "-" + binding.CheckID
		if requirementScoped {
			if claim.Proof != binding.CheckID {
				input.InvalidBindings[rid] = true
				continue
			}
		} else if differentDescriptions[rid] || (claim.Proof != binding.CheckID && claim.Proof != gateRef) {
			input.InvalidBindings[rid] = true
			continue
		}
		impl, implOK := candidateFile(workspace, proofCandidate, claim.Implementation)
		proofDigest := digestBytes(impl)
		if !implOK {
			continue
		}
		artifactDigest := proofDigest
		if artifactWS != workspace || artifactCommit != proofCandidate {
			current, ok := candidateFile(artifactWS, artifactCommit, claim.Implementation)
			if !ok || !validImplementationReference(claim, current) {
				input.InvalidBindings[rid] = true
				continue
			}
			artifactDigest = digestBytes(current)
		}
		if testRaw, testOK := candidateFile(workspace, proofCandidate, binding.TestFile); testOK {
			testHash := digestBytes(testRaw)
			current, exists := candidateFileDigest(artifactWS, artifactCommit, binding.TestFile)
			if !exists || current != testHash || testHash == proofDigest || !validFunctionalReference(claim, binding.TestName, impl, testRaw) {
				input.InvalidBindings[rid] = true
				continue
			}
		} else if len(bytes.TrimSpace(impl)) == 0 || !validImplementationReference(claim, impl) {
			input.InvalidBindings[rid] = true
			continue
		}
		artifact := traceability.Artifact{
			RequirementID: rid, ContractDigest: input.ContractDigest,
			PublicInterface: claim.Interface, Implementation: claim.Implementation,
			ImplementationRef: claim.ImplementationRef, ImplementationDigest: artifactDigest,
			RequiredProof: binding.TestName, TaskID: task.ID,
		}
		input.Artifacts = append(input.Artifacts, artifact)
		if requirementScoped {
			if taskApproval {
				input.TaskScoped = true
				input.Observations = append(input.Observations, traceability.Observation{
					RequirementID: rid, TestName: binding.TestName, TestFile: binding.TestFile,
					ImplementationDigest: proofDigest, RunID: task.RunID, TaskID: task.ID,
					AttemptID: attemptID, CandidateCommit: proofCandidate,
					EvidenceRef: "deferred:integrated_candidate", EvidenceDigest: manifest.ManifestHash,
					ProofOrigin: "deferred_integrated_verification", Deferred: true,
				})
			}
			// Delivery collects the bound requirement check from the fresh
			// run-scope integration manifest, not from historical task proofs.
			continue
		}
		obs := traceability.Observation{
			RequirementID: rid, TestName: binding.TestName, TestFile: binding.TestFile,
			ImplementationDigest: proofDigest, RunID: task.RunID, TaskID: task.ID,
			AttemptID: attemptID, CandidateCommit: proofCandidate,
		}
		resultFound := false
		gateMissing := false
		for _, result := range manifest.Results {
			if result.ID != binding.CheckID {
				continue
			}
			resultFound = true
			if verification.CommandHash(check.Command) != result.CommandHash {
				input.InvalidBindings[rid] = true
				break
			}
			if claim.Proof == gateRef {
				g, found := gates["trusted-"+manifest.ID+"-"+result.ID]
				if !found || g.OutputHash == "" {
					resultFound = false
					gateMissing = true
					break
				}
				if g.OutputHash != result.OutputHash || g.Passed != result.Passed || g.TaskID != task.ID || g.RunID != task.RunID {
					input.InvalidBindings[rid] = true
					break
				}
			}
			for _, ev := range result.FunctionalEvidence {
				if ev.RequirementID != rid || ev.TestFile != binding.TestFile || ev.TestName != binding.TestName {
					continue
				}
				obs.Observed = ev.Observed
				obs.Passed = ev.Passed && result.Passed
				obs.EvidenceRef = "manifest:" + manifest.ID
				obs.EvidenceDigest = manifest.ManifestHash
				obs.ManifestID = manifest.ID
				obs.AdmissionID = manifest.AdmissionID
				obs.ProofOrigin = "verification_manifest"
				break
			}
		}
		if !resultFound && !gateMissing {
			input.InvalidBindings[rid] = true
		}
		input.Observations = append(input.Observations, obs)
	}
	return input, nil
}

// taskFunctionalMatrixTx builds task-scoped functional evidence exclusively
// from explicit verified claims and real observed proof.
func taskFunctionalMatrixTx(ctx context.Context, db *storage.DB, conn storage.Conn, task storage.Task, attemptID, candidateCommit string) (*traceability.Matrix, error) {
	input, err := taskFunctionalInputTx(ctx, db, conn, task, attemptID, candidateCommit, "")
	if err != nil {
		return nil, err
	}
	m := traceability.Verify(input)
	return &m, nil
}

// runFunctionalMatrix builds delivery-level coverage across the frozen plan
// requirements and all mapped tasks from explicit verified task evidence.
func runFunctionalMatrix(ctx context.Context, db *storage.DB, snap LoopSnapshot, tasks []storage.Task, candidateCommit, workspace string) (*traceability.Matrix, error) {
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
	input.InvalidBindings = map[string]bool{}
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
		ti, err := taskFunctionalInputTx(ctx, db, db, t, att.ID, candidateCommit, workspace)
		if err != nil {
			return nil, err
		}
		for rid := range ti.InvalidBindings {
			input.InvalidBindings[rid] = true
		}
		contractParts = append(contractParts, ti.ContractDigest)
		input.Artifacts = append(input.Artifacts, ti.Artifacts...)
		input.Observations = append(input.Observations, ti.Observations...)
	}
	if err := appendIntegratedFunctionalObservations(ctx, db, snap.Run.ID, candidateCommit, &input); err != nil {
		return nil, err
	}
	input.ContractDigest = digestBytes([]byte(strings.Join(contractParts, "|")))
	input.IntegratedCandidate = candidateCommit
	input.CandidateAncestry = map[string]bool{}
	if candidateCommit != "" && workspace != "" {
		if info, err := os.Stat(filepath.Join(workspace, ".git")); err == nil && info.IsDir() {
			for _, o := range input.Observations {
				if o.CandidateCommit == "" || o.CandidateCommit == candidateCommit {
					input.CandidateAncestry[o.CandidateCommit] = true
					continue
				}
				if cmd := exec.Command("git", "-C", workspace, "merge-base", "--is-ancestor", o.CandidateCommit, candidateCommit); cmd.Run() == nil {
					input.CandidateAncestry[o.CandidateCommit] = true
				}
			}
		} else {
			for _, o := range input.Observations {
				if o.CandidateCommit == candidateCommit {
					input.CandidateAncestry[o.CandidateCommit] = true
				}
			}
		}
	}
	m := traceability.Verify(input)
	return &m, nil
}

// appendIntegratedFunctionalObservations binds requirement-level run-scope
// checks to the integrated candidate. Task-scope bindings keep their historical
// task-manifest observations; run-scope bindings must be observed and passed in
// the latest run-scope verification manifest for this exact candidate.
func appendIntegratedFunctionalObservations(ctx context.Context, db *storage.DB, runID, candidateCommit string, input *traceability.Input) error {
	if candidateCommit == "" {
		return nil
	}
	policy, err := verification.LatestPolicy(ctx, db, runID)
	if err != nil {
		if errors.Is(err, verification.ErrNoPolicy) {
			return nil
		}
		return err
	}
	hasRunBinding := false
	for _, binding := range policy.Policy.FunctionalBindings {
		for _, check := range policy.Policy.Checks {
			if check.ID == binding.CheckID && check.Scope == verification.ScopeRun {
				hasRunBinding = true
			}
		}
	}
	if !hasRunBinding {
		return nil
	}
	runManifest, err := verification.ApplicableRunManifest(ctx, db, runID)
	if errors.Is(err, verification.ErrNoManifest) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("functional coverage: %w", err)
	}
	if runManifest.CandidateCommit != candidateCommit || runManifest.PolicyHash != policy.Hash {
		return fmt.Errorf("functional coverage: %w", verification.ErrNotApplicable)
	}
	artifacts := map[string]traceability.Artifact{}
	for _, a := range input.Artifacts {
		if a.TaskID != "" {
			artifacts[a.RequirementID+"\x00"+a.TaskID] = a
		}
	}
	for _, binding := range policy.Policy.FunctionalBindings {
		var check verification.Check
		checkFound := false
		for _, c := range policy.Policy.Checks {
			if c.ID == binding.CheckID {
				check, checkFound = c, true
				break
			}
		}
		if !checkFound || check.Scope != verification.ScopeRun {
			continue
		}
		resultFound := false
		observed, passed := false, false
		for _, result := range runManifest.Results {
			if result.ID != binding.CheckID {
				continue
			}
			resultFound = true
			if verification.CommandHash(check.Command) != result.CommandHash {
				input.InvalidBindings[binding.RequirementID] = true
				break
			}
			for _, ev := range result.FunctionalEvidence {
				if ev.RequirementID != binding.RequirementID || ev.TestFile != binding.TestFile || ev.TestName != binding.TestName {
					continue
				}
				observed = ev.Observed
				passed = ev.Passed && result.Passed
				break
			}
		}
		if !resultFound {
			input.InvalidBindings[binding.RequirementID] = true
			continue
		}
		for _, task := range input.Tasks {
			mapped := false
			for _, rid := range task.RequirementIDs {
				if rid == binding.RequirementID {
					mapped = true
					break
				}
			}
			if !mapped || task.AttemptID == "" {
				continue
			}
			artifact, ok := artifacts[binding.RequirementID+"\x00"+task.ID]
			if !ok {
				continue
			}
			input.Observations = append(input.Observations, traceability.Observation{
				RequirementID: binding.RequirementID, TestName: binding.TestName, TestFile: binding.TestFile,
				ImplementationDigest: artifact.ImplementationDigest, RunID: runID, TaskID: task.ID,
				AttemptID: task.AttemptID, CandidateCommit: runManifest.CandidateCommit,
				EvidenceRef: "manifest:" + runManifest.ID, EvidenceDigest: runManifest.ManifestHash,
				ManifestID: runManifest.ID, AdmissionID: runManifest.AdmissionID,
				ProofOrigin: "verification_manifest", Observed: observed, Passed: passed,
			})
		}
	}
	return nil
}

// FunctionalRequirementSummary is the serialized delivery view.
type FunctionalProofSummary struct {
	TestName        string `json:"test_name"`
	TestFile        string `json:"test_file"`
	EvidenceRef     string `json:"evidence_ref"`
	EvidenceDigest  string `json:"evidence_digest"`
	ManifestID      string `json:"manifest_id,omitempty"`
	RunID           string `json:"run_id,omitempty"`
	TaskID          string `json:"task_id,omitempty"`
	AttemptID       string `json:"attempt_id,omitempty"`
	AdmissionID     string `json:"admission_id,omitempty"`
	ProofOrigin     string `json:"proof_origin,omitempty"`
	CandidateCommit string `json:"candidate_commit,omitempty"`
	Status          string `json:"status"`
}

type FunctionalRequirementSummary struct {
	RequirementID   string                   `json:"requirement_id"`
	Status          string                   `json:"status"`
	PublicInterface []string                 `json:"public_interfaces"`
	Implementations []string                 `json:"implementations"`
	Proofs          []FunctionalProofSummary `json:"proofs"`
	Satisfied       bool                     `json:"satisfied"`
}

func summarizeFunctional(m *traceability.Matrix) []FunctionalRequirementSummary {
	if m == nil {
		return nil
	}
	out := make([]FunctionalRequirementSummary, 0, len(m.Rows))
	for _, row := range m.Rows {
		proofs := make([]FunctionalProofSummary, 0, len(row.Proofs))
		for _, p := range row.Proofs {
			proofs = append(proofs, FunctionalProofSummary{
				TestName: p.TestName, TestFile: p.TestFile, EvidenceRef: p.EvidenceRef,
				EvidenceDigest: p.EvidenceDigest, ManifestID: p.ManifestID,
				RunID: p.RunID, TaskID: p.TaskID, AttemptID: p.AttemptID,
				AdmissionID: p.AdmissionID, ProofOrigin: p.ProofOrigin,
				CandidateCommit: p.CandidateCommit, Status: string(p.Status),
			})
		}
		out = append(out, FunctionalRequirementSummary{
			RequirementID: row.RequirementID, Status: string(row.Status),
			PublicInterface: append([]string(nil), row.PublicInterface...),
			Implementations: append([]string(nil), row.Implementations...),
			Proofs:          proofs, Satisfied: row.Satisfied,
		})
	}
	return out
}

// validImplementationReference validates the claimed source symbol in the
// candidate blob. It never scans comments or test text.
func validImplementationReference(c functionalClaim, impl []byte) bool {
	if len(bytes.TrimSpace(impl)) == 0 {
		return false
	}
	ref, symbol, qualified := strings.Cut(c.ImplementationRef, "#")
	if ref != "ref:"+c.Implementation {
		return false
	}
	if strings.HasSuffix(c.Implementation, ".go") {
		if !qualified || symbol == "_" {
			return false
		}
		source, err := parser.ParseFile(token.NewFileSet(), c.Implementation, impl, parser.SkipObjectResolution)
		return err == nil && declaresSymbol(source, symbol)
	}
	return !qualified
}

// validFunctionalReference validates the named behavioral test declared by the
// explicit policy binding in the candidate's test file, together with the
// implementation symbol. The test function must have a real testing.T body.
func validFunctionalReference(c functionalClaim, testName string, impl, test []byte) bool {
	if c.TestFile == c.Implementation || len(bytes.TrimSpace(test)) == 0 || !validImplementationReference(c, impl) {
		return false
	}
	if !strings.HasSuffix(c.TestFile, "_test.go") {
		return false
	}
	tests, err := parser.ParseFile(token.NewFileSet(), c.TestFile, test, parser.SkipObjectResolution)
	if err != nil {
		return false
	}
	for _, decl := range tests.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Name.Name != testName || fn.Body == nil || len(fn.Body.List) == 0 || fn.Type.Params.NumFields() != 1 || fn.Type.Results.NumFields() != 0 {
			continue
		}
		ptr, ok := fn.Type.Params.List[0].Type.(*ast.StarExpr)
		if !ok {
			continue
		}
		sel, ok := ptr.X.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "T" {
			continue
		}
		return true
	}
	return false
}

// goReceiverName renders the declared receiver type without type parameters.
func goReceiverName(expr ast.Expr) string {
	switch v := expr.(type) {
	case *ast.Ident:
		return v.Name
	case *ast.StarExpr:
		name := goReceiverName(v.X)
		if name == "" {
			return ""
		}
		return "(*" + name + ")"
	case *ast.IndexExpr:
		return goReceiverName(v.X)
	case *ast.IndexListExpr:
		return goReceiverName(v.X)
	default:
		return ""
	}
}

func declaresSymbol(file *ast.File, symbol string) bool {
	if strings.Contains(symbol, ".") {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || len(fn.Recv.List) != 1 {
				continue
			}
			receiver := goReceiverName(fn.Recv.List[0].Type)
			if receiver != "" && receiver+"."+fn.Name.Name == symbol {
				return true
			}
		}
		return false
	}
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Name.Name == symbol {
				return true
			}
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch v := spec.(type) {
				case *ast.TypeSpec:
					if v.Name.Name == symbol {
						return true
					}
				case *ast.ValueSpec:
					for _, id := range v.Names {
						if id.Name == symbol {
							return true
						}
					}
				}
			}
		}
	}
	return false
}
