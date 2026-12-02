package web

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

const changesDiffCap = 256 << 10

// ChangeFile is one authorized candidate path change.
type ChangeFile struct {
	Status string `json:"status"`
	Path   string `json:"path"`
}

// ChangesView is the bounded, read-only candidate diff projection.
type ChangesView struct {
	RunID              string       `json:"run_id"`
	Available          bool         `json:"available"`
	Reason             string       `json:"reason,omitempty"`
	ManifestID         string       `json:"manifest_id,omitempty"`
	BaselineCommit     string       `json:"baseline_commit,omitempty"`
	CandidateCommit    string       `json:"candidate_commit,omitempty"`
	EvidenceApplicable bool         `json:"evidence_applicable"`
	InvalidationReason string       `json:"invalidation_reason,omitempty"`
	AuthorizedFiles    []string     `json:"authorized_files"`
	Files              []ChangeFile `json:"files"`
	Diff               string       `json:"diff"`
	DiffTruncated      bool         `json:"diff_truncated"`
}

// buildChanges derives the diff only from commits already bound to the run.
// No path or commit comes from the request; the worktree is never read and the
// diff is restricted to the manifest's changed files or the plan's expected
// files.
func buildChanges(ctx context.Context, db *storage.DB, runID string) (ChangesView, error) {
	out := ChangesView{RunID: runID, AuthorizedFiles: []string{}, Files: []ChangeFile{}}
	if _, err := db.GetRun(ctx, db, runID); err != nil {
		return out, err
	}
	var baseline, candidate, manifestID string
	var authorized []string
	m, err := verification.LatestManifestForRun(ctx, db, runID)
	switch {
	case err == nil:
		manifestID = m.ID
		baseline, candidate = m.BaselineCommit, m.CandidateCommit
		authorized = append(authorized, m.ChangedFiles...)
		exp, expErr := verification.CurrentExpectation(ctx, db, runID)
		if expErr == nil {
			out.EvidenceApplicable, out.InvalidationReason = m.Applicability(exp)
		} else if errors.Is(expErr, verification.ErrNoCriteria) || errors.Is(expErr, verification.ErrNoPolicy) {
			out.InvalidationReason = "no_current_expectation"
		} else if !errors.Is(expErr, verification.ErrNoCandidate) {
			return out, expErr
		}
	case errors.Is(err, verification.ErrNoManifest):
		cand, candErr := verification.LatestCandidate(ctx, db, runID)
		if candErr != nil {
			out.Reason = "no candidate commit"
			return out, nil
		}
		baseline, candidate = cand.Baseline, cand.Commit
		out.InvalidationReason = "no_manifest"
		tasks, taskErr := db.ListTasks(ctx, db, runID)
		if taskErr != nil {
			return out, taskErr
		}
		for _, task := range tasks {
			authorized = append(authorized, task.ExpectedFiles...)
		}
	default:
		return out, err
	}
	out.ManifestID = manifestID
	out.BaselineCommit = baseline
	out.CandidateCommit = candidate
	if !verification.ValidCommit(baseline) || !verification.ValidCommit(candidate) {
		out.Reason = "invalid commit binding"
		return out, nil
	}
	authorized = safeUniquePaths(authorized)
	out.AuthorizedFiles = authorized
	intents, err := db.ExecutionIntentsForRun(ctx, runID)
	if err != nil {
		return out, err
	}
	workspace := ""
	for _, i := range intents {
		if i.Workspace != "" {
			workspace = i.Workspace
		}
	}
	if workspace == "" || !filepath.IsAbs(workspace) {
		out.Reason = "no trusted workspace bound to the run"
		return out, nil
	}
	if info, statErr := os.Stat(workspace); statErr != nil || !info.IsDir() {
		out.Reason = "trusted workspace is not readable"
		return out, nil
	}
	if len(authorized) == 0 {
		out.Reason = "no authorized files"
		return out, nil
	}
	nameStatus, _, err := runGit(ctx, workspace, append([]string{"diff", "--name-status", "--no-renames", "--no-ext-diff", "--no-textconv", baseline, candidate, "--"}, authorized...)...)
	if err != nil {
		out.Reason = "candidate diff unavailable"
		return out, nil
	}
	for _, line := range strings.Split(strings.TrimSpace(string(nameStatus)), "\n") {
		fields := strings.SplitN(line, "\t", 2)
		if len(fields) != 2 || !verification.SafeRelativePath(fields[1]) {
			continue
		}
		out.Files = append(out.Files, ChangeFile{Status: fields[0], Path: fields[1]})
	}
	diff, truncated, err := runGit(ctx, workspace, append([]string{"diff", "--no-color", "--no-ext-diff", "--no-textconv", "--unified=3", baseline, candidate, "--"}, authorized...)...)
	if err != nil {
		out.Reason = "candidate diff unavailable"
		return out, nil
	}
	if len(diff) > changesDiffCap {
		diff = diff[:changesDiffCap]
		truncated = true
	}
	out.Available = true
	out.Diff = string(diff)
	out.DiffTruncated = truncated
	return out, nil
}

func safeUniquePaths(paths []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range paths {
		if !verification.SafeRelativePath(p) || seen[p] {
			continue
		}
		seen[p] = true
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

type capBuffer struct {
	buf       bytes.Buffer
	max       int
	truncated bool
}

func (c *capBuffer) Write(p []byte) (int, error) {
	remaining := c.max - c.buf.Len()
	if remaining <= 0 {
		c.truncated = true
		return len(p), nil
	}
	if len(p) > remaining {
		_, _ = c.buf.Write(p[:remaining])
		c.truncated = true
		return len(p), nil
	}
	return c.buf.Write(p)
}

func runGit(ctx context.Context, workspace string, args ...string) ([]byte, bool, error) {
	callCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(callCtx, "git", append([]string{"-C", workspace, "-c", "core.quotepath=false", "--no-pager"}, args...)...)
	cmd.Env = []string{"PATH=/usr/local/bin:/usr/bin:/bin", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null", "HOME=" + os.TempDir()}
	out := &capBuffer{max: changesDiffCap}
	cmd.Stdout = out
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, false, fmt.Errorf("web: git diff: %v: %s", err, strings.TrimSpace(stderr.String()))
	}
	return out.buf.Bytes(), out.truncated, nil
}

func (s *Server) handleChanges(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "run id is required"})
		return
	}
	view, err := buildChanges(r.Context(), s.db, id)
	if errors.Is(err, storage.ErrNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}
