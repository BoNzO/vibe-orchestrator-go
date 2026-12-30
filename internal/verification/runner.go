package verification

import (
	"archive/tar"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/ids"
	"github.com/BoNzO/vibe-boilerplate-go/internal/logging"
)

// Runtime replaces only the external execution boundary. Production M3 has no
// real runtime: the Podman boundary is blocked by M2. A future Podman runtime
// implements this interface without changing the runner, admission or
// manifest protocol.
type Runtime interface {
	Identity() string
	Run(ctx context.Context, req RuntimeRequest) (RuntimeOutcome, error)
}

// RuntimeRequest is one bounded check invocation.
type RuntimeRequest struct {
	Command        []string
	CheckID        string
	WorkDir        string
	Env            []string
	Timeout        time.Duration
	MaxOutputBytes int64
	Binding        string
}

// RuntimeOutcome is the observed exit and bounded output.
type RuntimeOutcome struct {
	ExitCode     int
	Stdout       string
	Stderr       string
	TimedOut     bool
	OutputCapped bool
}

// VerifyRequest is one disposable candidate verification.
type VerifyRequest struct {
	RunID           string
	TaskID          string
	AttemptID       string
	Workspace       string
	ProtectedRoot   string
	CandidateRef    string
	CandidateCommit string
	BaselineCommit  string
	Criteria        CriteriaVersion
	Policy          PolicyVersion
	ChangedFiles    []string
	Admission       Admission
	MaxArchiveBytes int64
}

// Runner extracts a candidate into a disposable directory, restores the
// owner-protected tests over it and executes the trusted policy checks through
// the supplied Runtime. It never executes on the host and never writes to the
// authoritative workspace.
// runCrashHook is nil in production; crash tests kill a child in-flight.
var runCrashHook func(string)

type Runner struct {
	Runtime Runtime
	// Admit is the real admission gate for the run. It is mandatory: a nil
	// gate fails closed instead of bypassing quarantine.
	Admit func(ctx context.Context) error
	Now   func() time.Time
}

const defaultMaxArchive = 64 << 20

func (r Runner) now() time.Time {
	if r.Now != nil {
		return r.Now()
	}
	return time.Now()
}

// Run verifies the candidate and returns an unsaved manifest. The caller must
// persist it with SaveManifest; an error means no valid evidence exists.
func (r Runner) Run(ctx context.Context, req VerifyRequest) (Manifest, error) {
	if r.Runtime == nil {
		return Manifest{}, fmt.Errorf("verification: an isolated runtime is required; no host fallback exists")
	}
	if r.Admit == nil {
		return Manifest{}, fmt.Errorf("verification: an admission gate is required; no bypass exists")
	}
	if err := r.Admit(ctx); err != nil {
		return Manifest{}, err
	}
	if req.RunID == "" || req.Workspace == "" || req.ProtectedRoot == "" {
		return Manifest{}, fmt.Errorf("verification: run, workspace and protected root are required")
	}
	if !ValidCommit(req.CandidateCommit) || !ValidCommit(req.BaselineCommit) {
		return Manifest{}, fmt.Errorf("verification: invalid candidate or baseline commit")
	}
	if strings.TrimSpace(req.CandidateRef) == "" {
		return Manifest{}, fmt.Errorf("verification: candidate ref is required")
	}
	if req.Admission.ID == "" || validateAdmit(AdmitRequest{
		RunID: req.RunID, Scope: req.Admission.Scope, TaskID: req.Admission.TaskID, AttemptID: req.Admission.AttemptID,
		CandidateCommit: req.Admission.CandidateCommit, BaselineCommit: req.Admission.BaselineCommit,
		RuntimeIdentity: req.Admission.RuntimeIdentity, DependencyIdentity: req.Admission.DependencyIdentity,
		ProtectedTestsHash: req.Admission.ProtectedTestsHash,
	}) != nil {
		return Manifest{}, fmt.Errorf("verification: a valid admitted verification is required")
	}
	if req.RunID != req.Admission.RunID || req.TaskID != req.Admission.TaskID || req.AttemptID != req.Admission.AttemptID ||
		req.CandidateCommit != req.Admission.CandidateCommit || req.BaselineCommit != req.Admission.BaselineCommit {
		return Manifest{}, fmt.Errorf("verification: request does not match the admitted verification")
	}
	if CriteriaHash(req.Criteria.Criteria) != req.Criteria.Hash {
		return Manifest{}, fmt.Errorf("%w: criteria hash mismatch", ErrCorrupt)
	}
	if PolicyHash(req.Policy.Policy) != req.Policy.Hash {
		return Manifest{}, fmt.Errorf("%w: policy hash mismatch", ErrCorrupt)
	}
	if err := ValidatePolicy(req.Policy.Policy, &req.Criteria.Criteria); err != nil {
		return Manifest{}, err
	}
	runtimeID := r.Runtime.Identity()
	if strings.TrimSpace(runtimeID) == "" || runtimeID != req.Admission.RuntimeIdentity {
		return Manifest{}, fmt.Errorf("verification: runtime identity does not match the admitted runtime")
	}
	before, err := TreeHash(req.Workspace)
	if err != nil {
		return Manifest{}, err
	}
	tmp, err := os.MkdirTemp("", "vibe-verify-*")
	if err != nil {
		return Manifest{}, fmt.Errorf("verification: scratch: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	root := filepath.Join(tmp, "candidate")
	if err := os.MkdirAll(root, 0o700); err != nil {
		return Manifest{}, err
	}
	maxArchive := req.MaxArchiveBytes
	if maxArchive <= 0 {
		maxArchive = defaultMaxArchive
	}
	if err := extractCandidate(ctx, req.Workspace, req.CandidateCommit, root, maxArchive); err != nil {
		return Manifest{}, err
	}
	protectedHash, err := restoreProtectedForScope(req.ProtectedRoot, root, req.Policy.Policy.ProtectedPaths, req.Policy.Policy.RunOnlyProtectedPaths, req.Admission.Scope)
	if err != nil {
		return Manifest{}, err
	}
	if protectedHash != req.Admission.ProtectedTestsHash {
		return Manifest{}, fmt.Errorf("verification: protected tests do not match the admitted identity")
	}
	env := []string{"PATH=/usr/local/bin:/usr/bin:/bin"}
	checks := ChecksForScope(req.Policy.Policy, req.Admission.Scope)
	results := make([]CheckResult, 0, len(checks))
	failedMandatory := false
	for _, check := range checks {
		timeout := time.Duration(check.TimeoutSeconds) * time.Second
		if timeout <= 0 {
			timeout = 60 * time.Second
		}
		maxOut := check.MaxOutputBytes
		if maxOut <= 0 {
			maxOut = 1 << 20
		}
		callCtx, cancel := context.WithTimeout(ctx, timeout)
		started := r.now()
		if runCrashHook != nil {
			runCrashHook("runtime_inflight")
		}
		outcome, err := r.Runtime.Run(callCtx, RuntimeRequest{
			Command: append([]string(nil), check.Command...), CheckID: check.ID, WorkDir: root,
			Env: env, Timeout: timeout, MaxOutputBytes: maxOut, Binding: req.Admission.ID,
		})
		cancel()
		if err != nil {
			return Manifest{}, fmt.Errorf("verification: check %s runtime failure: %w", check.ID, err)
		}
		stdout := outcome.Stdout
		capped := outcome.OutputCapped
		if int64(len(stdout)) > maxOut {
			stdout = stdout[:maxOut]
			capped = true
		}
		passed := outcome.ExitCode == 0 && !outcome.TimedOut
		if check.Mandatory && !passed {
			failedMandatory = true
		}
		var functional []FunctionalEvidence
		for _, binding := range FunctionalBindingsForCheck(req.Policy.Policy, check.ID) {
			observed, passMarker, failMarker := observeGoTestOutput(stdout, binding.TestName)
			functional = append(functional, FunctionalEvidence{
				RequirementID: binding.RequirementID,
				TestFile:      binding.TestFile,
				TestName:      binding.TestName,
				Observed:      observed,
				Passed:        passed && passMarker && !failMarker,
			})
		}
		results = append(results, CheckResult{
			ID: check.ID, CommandHash: commandHash(check.Command),
			ExitCode: outcome.ExitCode, Passed: passed, TimedOut: outcome.TimedOut,
			OutputCapped: capped, OutputHash: sha256Hex([]byte(stdout)),
			OutputExcerpt:      checkOutputExcerpt(stdout, outcome.Stderr),
			DurationMS:         r.now().Sub(started).Milliseconds(),
			FunctionalEvidence: functional,
		})
	}
	after, err := TreeHash(req.Workspace)
	if err != nil {
		return Manifest{}, err
	}
	if before != after {
		return Manifest{}, fmt.Errorf("verification: authoritative source changed during verification")
	}
	id, err := ids.New("vman")
	if err != nil {
		return Manifest{}, err
	}
	status := StatusPassed
	if failedMandatory {
		status = StatusFailed
	}
	m := Manifest{
		RunID: req.RunID, Workspace: req.Workspace, TaskID: req.TaskID, AttemptID: req.AttemptID,
		Scope: req.Admission.Scope, AdmissionID: req.Admission.ID,
		ID: id, CandidateRef: req.CandidateRef, CandidateCommit: req.CandidateCommit,
		BaselineCommit: req.BaselineCommit, CriteriaVersion: req.Criteria.Criteria.Version,
		CriteriaHash: req.Criteria.Hash, PolicyVersion: req.Policy.Policy.Version,
		PolicyHash: req.Policy.Hash, ProtectedTestsHash: protectedHash,
		RuntimeIdentity: runtimeID, DependencyIdentity: req.Admission.DependencyIdentity,
		ChangedFiles: req.ChangedFiles, Results: results, Status: status,
		CreatedAt: r.now().UTC().Format(time.RFC3339Nano),
	}
	return m.WithHashes()
}

// observeGoTestOutput derives actual execution evidence for one named Go test
// from verbose (`go test -v`) output. A generic green test run that never
// prints the named test's run and terminal markers is not proof.
func observeGoTestOutput(output, name string) (observed, pass, fail bool) {
	run := false
	for _, raw := range strings.Split(output, "\n") {
		line := strings.TrimSpace(raw)
		switch {
		case line == "=== RUN   "+name:
			run = true
		case line == "--- PASS: "+name || strings.HasPrefix(line, "--- PASS: "+name+" ("):
			pass = true
		case line == "--- FAIL: "+name || strings.HasPrefix(line, "--- FAIL: "+name+" ("):
			fail = true
		}
	}
	return run && (pass || fail), pass, fail
}

const maxCheckOutputExcerpt = 2048

// checkOutputExcerpt keeps a bounded, redacted finding from a trusted check so
// the next developer attempt can see the concrete failure without storing raw
// output or credentials. The evidence hash still covers the complete bounded
// stdout; the excerpt is a prompt aid only. When output is longer than the
// bound, the excerpt prefers failure-bearing lines and the tail instead of
// drowning them under early successful package lines.
func checkOutputExcerpt(stdout, stderr string) string {
	text := strings.TrimSpace(stdout)
	if extra := strings.TrimSpace(stderr); extra != "" {
		if text != "" {
			text += "\n--- stderr ---\n"
		}
		text += extra
	}
	text = logging.Redact(text)
	lines := strings.Split(text, "\n")
	marker := -1
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "--- FAIL") || strings.HasPrefix(trimmed, "FAIL") ||
			strings.HasPrefix(trimmed, "panic:") || strings.Contains(trimmed, ": error") ||
			strings.HasPrefix(trimmed, "# ") || strings.Contains(trimmed, "build failed") {
			marker = i
			break
		}
	}
	if marker >= 0 {
		selected := strings.Join(lines[marker:], "\n")
		if runes := []rune(selected); len(runes) > maxCheckOutputExcerpt {
			return string(runes[:maxCheckOutputExcerpt]) + "…"
		}
		return selected
	}
	runes := []rune(text)
	if len(runes) <= maxCheckOutputExcerpt {
		return text
	}
	const separator = "\n…\n"
	budget := maxCheckOutputExcerpt - len([]rune(separator))
	if budget < 2 {
		return string(runes[len(runes)-maxCheckOutputExcerpt:])
	}
	head := budget / 2
	tail := budget - head
	return string(runes[:head]) + separator + string(runes[len(runes)-tail:])
}

func commandHash(cmd []string) string {
	body, _ := jsonMarshal(cmd)
	return sha256Hex(body)
}

// jsonMarshal avoids importing encoding/json twice in this file's API surface.
func jsonMarshal(v any) ([]byte, error) {
	return json.Marshal(v)
}

func extractCandidate(ctx context.Context, workspace, commit, dest string, max int64) error {
	cmd := exec.CommandContext(ctx, "git", "-C", workspace, "archive", "--format=tar", commit)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	limited := &limitedBuffer{max: max}
	cmd.Stdout = limited
	if err := cmd.Run(); err != nil {
		if limited.overflow {
			return fmt.Errorf("verification: candidate archive exceeds %d bytes", max)
		}
		return fmt.Errorf("verification: git archive: %v: %s", err, strings.TrimSpace(stderr.String()))
	}
	tr := tar.NewReader(bytes.NewReader(limited.buf.Bytes()))
	type archiveLink struct{ name, target string }
	var links []archiveLink
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("verification: read candidate archive: %w", err)
		}
		name := strings.TrimSuffix(hdr.Name, "/")
		if !SafeRelativePath(name) || strings.Contains(name, "\\") || name == ".git" || strings.HasPrefix(name, ".git/") {
			return fmt.Errorf("verification: unsafe candidate path %q", hdr.Name)
		}
		target := filepath.Join(dest, filepath.FromSlash(name))
		switch hdr.Typeflag {
		case tar.TypeXGlobalHeader, tar.TypeXHeader:
			continue
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o700); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
				return err
			}
			f, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
			if err != nil {
				return fmt.Errorf("verification: extract %s: %w", name, err)
			}
			if _, err := io.Copy(f, tr); err != nil {
				_ = f.Close()
				return fmt.Errorf("verification: extract %s: %w", name, err)
			}
			if err := f.Close(); err != nil {
				return err
			}
		case tar.TypeSymlink:
			if err := validateCandidateSymlink(name, hdr.Linkname); err != nil {
				return err
			}
			links = append(links, archiveLink{name: name, target: hdr.Linkname})
		default:
			return fmt.Errorf("verification: candidate contains unsupported entry %q", name)
		}
	}
	for _, link := range links {
		target := filepath.Join(dest, filepath.FromSlash(link.name))
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return err
		}
		resolved := filepath.Join(dest, filepath.FromSlash(path.Clean(path.Join(path.Dir(link.name), link.target))))
		info, err := os.Lstat(resolved)
		if err != nil {
			return fmt.Errorf("verification: candidate symlink %q has unresolved target: %w", link.name, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("verification: candidate symlink %q targets another symlink", link.name)
		}
		if err := os.Symlink(link.target, target); err != nil {
			return fmt.Errorf("verification: extract symlink %s: %w", link.name, err)
		}
	}
	return nil
}

func validateCandidateSymlink(name, target string) error {
	if target == "" || len(target) > 4096 || strings.ContainsAny(target, "\\\x00\n\r") || path.IsAbs(target) {
		return fmt.Errorf("verification: unsafe candidate symlink %q target", name)
	}
	resolved := path.Clean(path.Join(path.Dir(name), target))
	if resolved == "." || resolved == ".." || strings.HasPrefix(resolved, "../") || resolved == ".git" || strings.HasPrefix(resolved, ".git/") || strings.HasPrefix(target, "/") {
		return fmt.Errorf("verification: unsafe candidate symlink %q target", name)
	}
	return nil
}

type limitedBuffer struct {
	buf      bytes.Buffer
	max      int64
	overflow bool
}

func (l *limitedBuffer) Write(p []byte) (int, error) {
	if int64(l.buf.Len()+len(p)) > l.max {
		l.overflow = true
		return 0, fmt.Errorf("archive too large")
	}
	return l.buf.Write(p)
}

// ProtectedIdentity hashes the owner-protected test files without copying
// them. The trusted caller attests this value when admitting a verification.
func ProtectedIdentity(protectedRoot string, paths []string) (string, error) {
	if len(paths) == 0 {
		return sha256Hex(nil), nil
	}
	var parts []string
	for _, rel := range paths {
		if !SafeRelativePath(rel) {
			return "", fmt.Errorf("verification: unsafe protected path %q", rel)
		}
		src := filepath.Join(protectedRoot, filepath.FromSlash(rel))
		info, err := os.Lstat(src)
		if err != nil {
			return "", fmt.Errorf("verification: protected path %s: %w", rel, err)
		}
		if !info.Mode().IsRegular() {
			return "", fmt.Errorf("verification: protected path %s is not a regular file", rel)
		}
		data, err := os.ReadFile(src)
		if err != nil {
			return "", err
		}
		parts = append(parts, rel+"\x00"+sha256Hex(data))
	}
	sort.Strings(parts)
	return sha256Hex([]byte(strings.Join(parts, "\n"))), nil
}

func restoreProtected(protectedRoot, dest string, paths []string) (string, error) {
	return restoreProtectedForScope(protectedRoot, dest, paths, nil, "")
}

// restoreProtectedForScope hashes every protected path (the admitted identity)
// while copying run-only protected files only for run-scope verification.
// Task-scope verification therefore sees task-local repository files and tests
// without the public PRD acceptance file that belongs to the integrated run.
func restoreProtectedForScope(protectedRoot, dest string, paths, runOnly []string, scope string) (string, error) {
	if len(paths) == 0 {
		return sha256Hex(nil), nil
	}
	skip := map[string]bool{}
	if scope != ScopeRun {
		for _, rel := range runOnly {
			skip[rel] = true
		}
	}
	var parts []string
	for _, rel := range paths {
		if !SafeRelativePath(rel) {
			return "", fmt.Errorf("verification: unsafe protected path %q", rel)
		}
		if rel == ".git" || strings.HasPrefix(rel, ".git/") {
			return "", fmt.Errorf("verification: protected path %q targets Git metadata", rel)
		}
		src := filepath.Join(protectedRoot, filepath.FromSlash(rel))
		info, err := os.Lstat(src)
		if err != nil {
			return "", fmt.Errorf("verification: protected path %s: %w", rel, err)
		}
		if !info.Mode().IsRegular() {
			return "", fmt.Errorf("verification: protected path %s is not a regular file", rel)
		}
		data, err := os.ReadFile(src)
		if err != nil {
			return "", err
		}
		parts = append(parts, rel+"\x00"+sha256Hex(data))
		target := filepath.Join(dest, filepath.FromSlash(rel))
		if skip[rel] {
			// A tracked copy may already exist in the disposable Git snapshot.
			if err := os.Remove(target); err != nil && !os.IsNotExist(err) {
				return "", fmt.Errorf("verification: exclude run-only path %s: %w", rel, err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return "", err
		}
		if err := os.WriteFile(target, data, 0o600); err != nil {
			return "", err
		}
		// Keep owner execute permission for trusted checks while never
		// granting access to other users in the verification snapshot.
		if err := os.Chmod(target, info.Mode().Perm()&0o700); err != nil {
			return "", err
		}
	}
	sort.Strings(parts)
	return sha256Hex([]byte(strings.Join(parts, "\n"))), nil
}

// TreeHash hashes the authoritative workspace tree, excluding Git metadata,
// so the runner can prove the source was not modified.
func TreeHash(root string) (string, error) {
	var entries []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		if d.IsDir() {
			if rel == ".git" {
				return fs.SkipDir
			}
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			target, err := os.Readlink(p)
			if err != nil {
				return err
			}
			entries = append(entries, rel+"|link|"+target)
		case info.Mode().IsRegular():
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			entries = append(entries, rel+"|"+info.Mode().Perm().String()+"|"+sha256Hex(data))
		default:
			entries = append(entries, rel+"|other|"+info.Mode().String())
		}
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("verification: tree hash: %w", err)
	}
	sort.Strings(entries)
	sum := sha256.Sum256([]byte(strings.Join(entries, "\n")))
	return hex.EncodeToString(sum[:]), nil
}

// HashBytes exposes the canonical hash for tests and callers building evidence.
func HashBytes(data []byte) string { return sha256Hex(data) }
