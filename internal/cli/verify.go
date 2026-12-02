package cli

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/BoNzO/vibe-boilerplate-go/internal/fsx"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

// verificationRuntimeFactory is the only injection point for the isolated
// runtime. Production has no authorized runtime (the Podman boundary is
// blocked by M2), so the default fails closed. Tests may replace it; no flag,
// environment variable or configuration can select the synthetic runtime.
var verificationRuntimeFactory = func() (verification.Runtime, error) {
	return nil, fmt.Errorf("vibe: no authorized verification runtime; live gate execution is blocked by M2")
}

// verifyCreateHardenedRun is overridable only by internal tests to exercise the
// post-directory failure path. Production always uses the real database.
var verifyCreateHardenedRun = func(ctx context.Context, db *storage.DB, runID, status, hash, snapshot string) error {
	return db.CreateHardenedRun(ctx, db, runID, status, hash, snapshot)
}

func (c *command) cmdVerify(args []string) int {
	if len(args) == 0 {
		return c.fail("verify requires a subcommand: init, criteria, policy, task, final, status")
	}
	sub, rest := args[0], args[1:]
	switch sub {
	case "init":
		return c.cmdVerifyInit(rest)
	case "criteria":
		return c.cmdVerifyCriteria(rest)
	case "policy":
		return c.cmdVerifyPolicy(rest)
	case "task", "final":
		return c.cmdVerifyRun(rest, sub)
	case "status":
		return c.cmdVerifyStatus(rest)
	case "attest":
		return c.cmdVerifyAttest(rest)
	default:
		return c.fail("unknown verify subcommand %q", sub)
	}
}

func (c *command) cmdVerifyInit(args []string) int {
	var o globalOpts
	var runID, prdPath string
	if _, ok := c.parseFlags("verify init", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.StringVar(&runID, "run", "", "run id (required)")
		fs.StringVar(&prdPath, "prd", "", "PRD markdown file (required)")
	}); !ok {
		return ExitError
	}
	if runID == "" || prdPath == "" {
		return c.fail("verify init requires --run and --prd")
	}
	if err := fsx.ValidateRunID(runID); err != nil {
		return c.fail("%v", err)
	}
	db, s, err := c.setup(o.config)
	if err != nil {
		return c.fail("%v", err)
	}
	defer func() { _ = db.Close() }()
	ctx := context.Background()
	if _, err := db.GetRun(ctx, db, runID); err == nil {
		return c.fail("run %s already exists: no in-place hardening", runID)
	} else if err != storage.ErrNotFound {
		return c.fail("%v", err)
	}
	data, err := os.ReadFile(prdPath)
	if err != nil {
		return c.fail("read PRD: %v", err)
	}
	runDir, err := fsx.RunDir(s.workspace, runID)
	if err != nil {
		return c.fail("%v", err)
	}
	if info, err := os.Lstat(runDir); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return c.fail("run directory %q is a symlink: refusing", runDir)
		}
		return c.fail("run directory %q already exists: uncertain artifacts are preserved, not overwritten", runDir)
	} else if !os.IsNotExist(err) {
		return c.fail("run dir: %v", err)
	}
	if err := os.Mkdir(runDir, 0o700); err != nil {
		return c.fail("run dir: %v", err)
	}
	f, err := os.OpenFile(filepath.Join(runDir, "prd.md"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return c.fail("snapshot PRD: %v", err)
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return c.fail("snapshot PRD: %v", err)
	}
	if err := f.Close(); err != nil {
		return c.fail("snapshot PRD: %v", err)
	}
	sum := sha256.Sum256(data)
	if err := verifyCreateHardenedRun(ctx, db, runID, "created", hex.EncodeToString(sum[:]), "prd.md"); err != nil {
		return c.fail("%v (uncertain artifacts preserved under %s)", err, runDir)
	}
	fmt.Fprintf(c.out, "hardened run %s created (classification is immutable)\n", runID)
	return ExitOK
}

func (c *command) cmdVerifyCriteria(args []string) int {
	var o globalOpts
	var runID, file, authorization string
	if _, ok := c.parseFlags("verify criteria", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.StringVar(&runID, "run", "", "run id (required)")
		fs.StringVar(&file, "file", "", "criteria JSON file (required)")
		fs.StringVar(&authorization, "authorization", "", "owner authorization for a material change")
	}); !ok {
		return ExitError
	}
	if runID == "" || file == "" {
		return c.fail("verify criteria requires --run and --file")
	}
	var criteria verification.Criteria
	if err := decodeJSONFile(file, &criteria); err != nil {
		return c.fail("%v", err)
	}
	db, _, err := c.setup(o.config)
	if err != nil {
		return c.fail("%v", err)
	}
	defer func() { _ = db.Close() }()
	version, err := verification.SaveCriteria(context.Background(), db, runID, authorization, criteria)
	if err != nil {
		return c.fail("%v", err)
	}
	return c.emitVerify(o.json, map[string]any{"run_id": runID, "criteria_version": version.Criteria.Version, "criteria_hash": version.Hash})
}

func (c *command) cmdVerifyPolicy(args []string) int {
	var o globalOpts
	var runID, file, protectedRoot, dependency string
	if _, ok := c.parseFlags("verify policy", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.StringVar(&runID, "run", "", "run id (required)")
		fs.StringVar(&file, "file", "", "policy JSON file (required)")
		fs.StringVar(&protectedRoot, "protected-root", "", "trusted protected-tests root (required)")
		fs.StringVar(&dependency, "dependency", "", "trusted dependency identity (required)")
	}); !ok {
		return ExitError
	}
	if runID == "" || file == "" || protectedRoot == "" || dependency == "" {
		return c.fail("verify policy requires --run, --file, --protected-root and --dependency")
	}
	var policy verification.Policy
	if err := decodeJSONFile(file, &policy); err != nil {
		return c.fail("%v", err)
	}
	runtime, err := verificationRuntimeFactory()
	if err != nil {
		return c.fail("%v", err)
	}
	policy.ProtectedTestsHash, err = verification.ProtectedIdentity(protectedRoot, policy.ProtectedPaths)
	if err != nil {
		return c.fail("%v", err)
	}
	policy.RuntimeIdentity = runtime.Identity()
	policy.DependencyIdentity = dependency
	db, _, err := c.setup(o.config)
	if err != nil {
		return c.fail("%v", err)
	}
	defer func() { _ = db.Close() }()
	version, err := verification.SavePolicy(context.Background(), db, runID, policy)
	if err != nil {
		return c.fail("%v", err)
	}
	return c.emitVerify(o.json, map[string]any{"run_id": runID, "policy_version": version.Policy.Version, "policy_hash": version.Hash})
}

func (c *command) cmdVerifyRun(args []string, scope string) int {
	var o globalOpts
	var runID, taskID, attemptID, protectedRoot, dependency string
	if _, ok := c.parseFlags("verify "+scope, "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.StringVar(&runID, "run", "", "run id (required)")
		fs.StringVar(&taskID, "task", "", "task id (task scope)")
		fs.StringVar(&attemptID, "attempt", "", "attempt id (task scope)")
		fs.StringVar(&protectedRoot, "protected-root", "", "trusted protected-tests root (required)")
		fs.StringVar(&dependency, "dependency", "", "trusted dependency identity (required)")
	}); !ok {
		return ExitError
	}
	if runID == "" || protectedRoot == "" || dependency == "" {
		return c.fail("verify %s requires --run, --protected-root and --dependency", scope)
	}
	runtime, err := verificationRuntimeFactory()
	if err != nil {
		return c.fail("%v", err)
	}
	if runtime == nil {
		return c.fail("no authorized verification runtime")
	}
	db, s, err := c.setup(o.config)
	if err != nil {
		return c.fail("%v", err)
	}
	defer func() { _ = db.Close() }()
	ctx := context.Background()
	criteria, err := verification.LatestCriteria(ctx, db, runID)
	if err != nil {
		return c.fail("%v", err)
	}
	policy, err := verification.LatestPolicy(ctx, db, runID)
	if err != nil {
		return c.fail("%v", err)
	}
	candidate, err := verification.LatestCandidate(ctx, db, runID)
	if err != nil {
		return c.fail("%v", err)
	}
	protectedHash, err := verification.ProtectedIdentity(protectedRoot, policy.Policy.ProtectedPaths)
	if err != nil {
		return c.fail("%v", err)
	}
	admScope := verification.ScopeRun
	if scope == "task" {
		if taskID == "" || attemptID == "" {
			return c.fail("verify task requires --task and --attempt")
		}
		admScope = verification.ScopeTask
	}
	adm, err := verification.AdmitVerification(ctx, db, verification.AdmitRequest{
		RunID: runID, Scope: admScope, TaskID: taskID, AttemptID: attemptID,
		CandidateCommit: candidate.Commit, BaselineCommit: candidate.Baseline,
		RuntimeIdentity: runtime.Identity(), DependencyIdentity: dependency, ProtectedTestsHash: protectedHash,
	})
	if err != nil {
		return c.fail("%v", err)
	}
	runner := verification.Runner{Runtime: runtime, Admit: func(ctx context.Context) error {
		return verification.AdmitDomain(ctx, db, runID)
	}}
	manifest, err := runner.Run(ctx, verification.VerifyRequest{
		RunID: runID, TaskID: taskID, AttemptID: attemptID,
		Workspace: s.workspace, ProtectedRoot: protectedRoot,
		CandidateRef: candidate.Ref, CandidateCommit: candidate.Commit, BaselineCommit: candidate.Baseline,
		Criteria: criteria, Policy: policy, ChangedFiles: nil, Admission: adm,
	})
	if err != nil {
		return c.fail("%v", err)
	}
	saved, err := verification.SaveManifest(ctx, db, manifest)
	if err != nil {
		return c.fail("%v", err)
	}
	return c.emitVerify(o.json, map[string]any{"run_id": runID, "manifest_id": saved.ID, "manifest_hash": saved.ManifestHash, "status": saved.Status})
}

func (c *command) cmdVerifyAttest(args []string) int {
	var o globalOpts
	var runID, protectedRoot, dependency string
	if _, ok := c.parseFlags("verify attest", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.StringVar(&runID, "run", "", "run id (required)")
		fs.StringVar(&protectedRoot, "protected-root", "", "trusted protected-tests root (required)")
		fs.StringVar(&dependency, "dependency", "", "trusted dependency identity (required)")
	}); !ok {
		return ExitError
	}
	if runID == "" || protectedRoot == "" || dependency == "" {
		return c.fail("verify attest requires --run, --protected-root and --dependency")
	}
	runtime, err := verificationRuntimeFactory()
	if err != nil {
		return c.fail("%v", err)
	}
	db, _, err := c.setup(o.config)
	if err != nil {
		return c.fail("%v", err)
	}
	defer func() { _ = db.Close() }()
	policy, err := verification.LatestPolicy(context.Background(), db, runID)
	if err != nil {
		return c.fail("%v", err)
	}
	hash, err := verification.ProtectedIdentity(protectedRoot, policy.Policy.ProtectedPaths)
	if err != nil {
		return c.fail("%v", err)
	}
	att, err := verification.RecordAttestation(context.Background(), db, runID, hash, dependency, runtime.Identity())
	if err != nil {
		return c.fail("%v", err)
	}
	return c.emitVerify(o.json, map[string]any{"run_id": runID, "attestation_id": att.ID, "created_at": att.CreatedAt})
}

func (c *command) cmdVerifyStatus(args []string) int {
	var o globalOpts
	var runID string
	if _, ok := c.parseFlags("verify status", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.StringVar(&runID, "run", "", "run id (required)")
	}); !ok {
		return ExitError
	}
	if runID == "" {
		return c.fail("verify status requires --run")
	}
	db, _, err := c.setup(o.config)
	if err != nil {
		return c.fail("%v", err)
	}
	defer func() { _ = db.Close() }()
	summary, err := verification.SummaryForRun(context.Background(), db, runID)
	if err != nil {
		return c.fail("%v", err)
	}
	if o.json {
		body, _ := json.Marshal(summary)
		fmt.Fprintln(c.out, string(body))
		return ExitOK
	}
	fmt.Fprintf(c.out, "verification available=%v status=%s applicable=%v level=%s historical=%v\n",
		summary.Available, summary.Status, summary.Applicable, summary.ApplicabilityLevel, summary.Historical)
	if summary.Reason != "" {
		fmt.Fprintf(c.out, "reason: %s\n", summary.Reason)
	}
	if summary.Invalidation != "" {
		fmt.Fprintf(c.out, "invalidation: %s\n", summary.Invalidation)
	}
	fmt.Fprintf(c.out, "fulfilled: %v\nunfulfilled: %v\nwaived: %v\n", summary.Fulfilled, summary.Unfulfilled, summary.Waived)
	return ExitOK
}

func (c *command) emitVerify(asJSON bool, payload map[string]any) int {
	if asJSON {
		body, _ := json.Marshal(payload)
		fmt.Fprintln(c.out, string(body))
		return ExitOK
	}
	keys := make([]string, 0, len(payload))
	for k := range payload {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(c.out, "%s: %v\n", k, payload[k])
	}
	return ExitOK
}

func decodeJSONFile(path string, out any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if err := json.Unmarshal(data, out); err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}
	return nil
}
