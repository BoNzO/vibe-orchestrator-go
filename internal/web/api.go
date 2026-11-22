package web

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
	"github.com/BoNzO/vibe-boilerplate-go/internal/fsx"
	"github.com/BoNzO/vibe-boilerplate-go/internal/gates"
	"github.com/BoNzO/vibe-boilerplate-go/internal/ids"
	"github.com/BoNzO/vibe-boilerplate-go/internal/logging"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func (s *Server) routes() {
	m := http.NewServeMux()
	m.HandleFunc("GET /healthz", s.handleHealth)
	m.HandleFunc("GET /api/v1/doctor", s.handleDoctor)
	m.HandleFunc("GET /api/v1/auth", s.handleAuth)
	m.HandleFunc("GET /api/v1/runs", s.handleRuns)
	m.HandleFunc("POST /api/v1/runs", s.mutate(s.handleCreateRun))
	m.HandleFunc("GET /api/v1/runs/{id}", s.handleRun)
	m.HandleFunc("GET /api/v1/runs/{id}/tasks", s.handleTasks)
	m.HandleFunc("GET /api/v1/runs/{id}/events", s.handleEvents)
	m.HandleFunc("GET /api/v1/runs/{id}/events/stream", s.handleStream)
	m.HandleFunc("GET /api/v1/runs/{id}/artifact", s.handleArtifact)
	m.HandleFunc("GET /api/v1/runs/{id}/report", s.handleReport)
	m.HandleFunc("POST /api/v1/runs/{id}/pause", s.mutate(s.handlePause))
	m.HandleFunc("POST /api/v1/runs/{id}/hold", s.mutate(s.handleHold))
	m.HandleFunc("POST /api/v1/runs/{id}/resume", s.mutate(s.handleResume))
	m.HandleFunc("POST /api/v1/runs/{id}/skip", s.mutate(s.handleSkip))
	m.HandleFunc("POST /api/v1/approvals/{id}/decision", s.mutate(s.handleDecision))
	m.HandleFunc("GET /", s.handleIndex)
	m.HandleFunc("GET /app.js", s.handleJS)
	m.HandleFunc("GET /style.css", s.handleCSS)
	s.mux = m
}

func (s *Server) corrID() string {
	id, err := ids.New("corr")
	if err != nil {
		return "corr-fallback"
	}
	return id
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// handleAuth probes the dashboard token without side effects: the UI
// calls it before storing a freshly pasted token, so a typo surfaces
// as "token non valido" instead of silently breaking every mutation.
// It is a read, but gated on the bearer like mutations (no same-origin
// requirement: it changes nothing).
func (s *Server) handleAuth(w http.ResponseWriter, r *http.Request) {
	if !s.authorized(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// doctorCheck is one pre-flight probe for the dashboard. Names mirror
// the CLI doctor checks: same names, same meaning.
type doctorCheck struct {
	Name string `json:"name"`
	OK   bool   `json:"ok"`
	Info string `json:"info"`
}

// handleDoctor is the read-only pre-flight panel: config validity,
// OpenCode reachability, repo readability and state-database liveness.
// It runs no agents and changes nothing, so like all reads it needs no
// auth on loopback.
func (s *Server) handleDoctor(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	checks := []doctorCheck{
		// The server only starts on a validated config (the CLI owns
		// loading), so reaching this handler proves that check.
		{Name: "config", OK: true, Info: "validated at startup"},
	}
	if version, err := opencode.ProbeVersion(ctx, s.cfg.OpenCode.Executable); err != nil {
		checks = append(checks, doctorCheck{Name: "opencode", Info: "probe: " + logging.Redact(err.Error())})
	} else if err := opencode.CheckSupported(version); err != nil {
		checks = append(checks, doctorCheck{Name: "opencode", Info: err.Error()})
	} else {
		checks = append(checks, doctorCheck{Name: "opencode", OK: true, Info: "version " + version})
	}
	if _, err := gates.CollectChanges(s.workspace); err != nil {
		checks = append(checks, doctorCheck{Name: "repo", Info: "not a git workspace: " + logging.Redact(err.Error())})
	} else {
		checks = append(checks, doctorCheck{Name: "repo", OK: true, Info: "git worktree readable"})
	}
	if err := s.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return conn.QueryRowContext(ctx, "SELECT 1").Scan(new(int))
	}); err != nil {
		checks = append(checks, doctorCheck{Name: "state", Info: "database unreachable: " + logging.Redact(err.Error())})
	} else {
		checks = append(checks, doctorCheck{Name: "state", OK: true, Info: s.db.Path()})
	}
	writeJSON(w, http.StatusOK, checks)
}

type runSummary struct {
	ID          string `json:"id"`
	Status      string `json:"status"`
	PlanVersion string `json:"plan_version_id"`
	UpdatedAt   string `json:"updated_at"`
}

// eventResponse is the web API shape consumed by the dashboard. The
// storage Event keeps its existing JSON shape for CLI --json callers.
type eventResponse struct {
	ID            int64  `json:"id"`
	RunID         string `json:"run_id"`
	TaskID        string `json:"task_id"`
	Type          string `json:"type"`
	Actor         string `json:"actor"`
	Payload       string `json:"payload_json"`
	CorrelationID string `json:"correlation_id"`
	CreatedAt     string `json:"created_at"`
}

func toEventResponse(e storage.Event) eventResponse {
	return eventResponse{
		ID: e.ID, RunID: e.RunID, TaskID: e.TaskID, Type: e.Type,
		Actor: e.Actor, Payload: e.Payload, CorrelationID: e.CorrelationID,
		CreatedAt: e.CreatedAt,
	}
}

func (s *Server) handleRuns(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var out []runSummary
	err := s.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		runs, err := s.db.ListRuns(ctx, conn)
		if err != nil {
			return err
		}
		for _, ru := range runs {
			out = append(out, runSummary{ID: ru.ID, Status: ru.Status, PlanVersion: ru.PlanVersionID, UpdatedAt: ru.UpdatedAt})
		}
		return nil
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if out == nil {
		out = []runSummary{}
	}
	writeJSON(w, http.StatusOK, out)
}

type createRunRequest struct {
	RunID       string `json:"run_id"`
	PRDMarkdown string `json:"prd_markdown"`
}

func (s *Server) handleCreateRun(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req createRunRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if req.PRDMarkdown == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "prd_markdown is required"})
		return
	}
	runID := req.RunID
	if runID == "" {
		id, err := ids.New("run")
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		runID = id
	}
	runDir, err := fsx.RunDir(s.workspace, runID)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	version, err := opencode.ProbeVersion(ctx, s.cfg.OpenCode.Executable)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "opencode probe: " + logging.Redact(err.Error())})
		return
	}
	// Planning is detached from the request: a browser refresh or
	// disconnect must not cancel a multi-minute architect run and
	// strand the run in planning. The pipeline's own timeouts still
	// bound the work; a server shutdown during planning leaves a
	// recoverable planning run instead of a blocked one.
	planCtx := context.WithoutCancel(ctx)
	res, err := orchestrator.PlanRun(planCtx, s.db, opencode.FuncRunner(opencode.Run), orchestrator.PlanRequest{
		RunID: runID, PRDMarkdown: req.PRDMarkdown, RunDir: runDir,
		WorkspaceRoot: s.workspace, Agent: s.cfg.Agents.Architect.Name,
		Model: s.cfg.Agents.Architect.Model, Executable: s.cfg.OpenCode.Executable,
		CLIVersion: version, SchemaRef: s.schemas["plan"],
		Timeout:        orchestrator.DefaultPlannerTimeout,
		MaxOutputBytes: s.cfg.OpenCode.MaxOutputBytes, MaxAttempts: s.cfg.Execution.MaxAttemptsPerTask, Env: s.env,
		RequireApproval: s.cfg.Execution.RequirePlanApproval, CorrelationID: s.corrID(),
	})
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err)
		return
	}
	code := http.StatusCreated
	if res.ApprovalID != "" {
		code = http.StatusAccepted
	}
	writeJSON(w, code, map[string]any{
		"run": runID, "plan_version": res.Version,
		"plan_version_id": res.PlanVersionID, "approval": res.ApprovalID,
		"tasks": res.Order,
	})
}

func (s *Server) handleRun(w http.ResponseWriter, r *http.Request) {
	rep, ok := s.reportFor(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

func (s *Server) handleTasks(w http.ResponseWriter, r *http.Request) {
	rep, ok := s.reportFor(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, rep.Tasks)
}

func (s *Server) handleReport(w http.ResponseWriter, r *http.Request) {
	rep, ok := s.reportFor(w, r)
	if !ok {
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

func (s *Server) reportFor(w http.ResponseWriter, r *http.Request) (orchestrator.Report, bool) {
	id := r.PathValue("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "run id is required"})
		return orchestrator.Report{}, false
	}
	rep, err := orchestrator.BuildReport(r.Context(), s.db, id)
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return orchestrator.Report{}, false
	}
	return rep, true
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "run id is required"})
		return
	}
	after := 0
	if q := r.URL.Query().Get("after"); q != "" {
		n, err := strconv.Atoi(q)
		if err != nil || n < 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad after cursor"})
			return
		}
		after = n
	} else if h := r.Header.Get("Last-Event-ID"); h != "" {
		if n, err := strconv.Atoi(h); err == nil && n >= 0 {
			after = n
		}
	}
	limit := 200
	if q := r.URL.Query().Get("limit"); q != "" {
		n, err := strconv.Atoi(q)
		if err != nil || n < 1 || n > 1000 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad limit"})
			return
		}
		limit = n
	}
	var out []eventResponse
	err := s.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if _, err := s.db.GetRun(ctx, conn, id); err != nil {
			return err
		}
		events, err := s.db.ListEventsAfter(ctx, conn, id, int64(after), limit)
		if err != nil {
			return err
		}
		for _, e := range events {
			out = append(out, toEventResponse(e))
		}
		return nil
	})
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if out == nil {
		out = []eventResponse{}
	}
	writeJSON(w, http.StatusOK, out)
}

// handleStream tails the audit trail over server-sent events. Clients
// resume with Last-Event-ID (or ?after=); when EventSource is
// unavailable the UI falls back to polling the events endpoint.
// maxArtifactBytes bounds one artifact read: prompts are small by
// construction, and the UI must never pull an unbounded file.
const maxArtifactBytes = 256 << 10

// artifactFiles maps the artifact endpoint enum to a fixed path inside
// the run dir. Developer and reviewer prompts are per attempt, so they
// resolve to the newest matching file instead.
var artifactFiles = map[string]string{
	"plan":   "prompts/plan.md",
	"prd":    "prd.md",
	"result": "prompts/plan.result.txt",
}

func (s *Server) handleArtifact(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "run id is required"})
		return
	}
	name := r.URL.Query().Get("name")
	rel, ok := artifactFiles[name]
	prefix := ""
	switch {
	case ok:
	case name == "developer":
		prefix = "prompts/task-"
	case name == "review":
		prefix = "prompts/review-"
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown artifact"})
		return
	}
	var out []byte
	var display string
	err := s.db.Transact(r.Context(), func(ctx context.Context, conn storage.Conn) error {
		if _, err := s.db.GetRun(ctx, conn, id); err != nil {
			return err
		}
		runDir, err := fsx.ResolveRunDir(s.workspace, id)
		if err != nil {
			return err
		}
		if prefix != "" {
			rel, err = newestPrompt(runDir, prefix)
			if err != nil {
				return err
			}
		}
		path, err := fsx.Contain(runDir, rel)
		if err != nil {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		display, out = rel, raw
		return nil
	})
	if err != nil {
		// Absent run or artifact is a normal state (e.g. no rejected
		// output yet), not an error: answer 404 with a stable message
		// and never leak the filesystem path into the UI.
		if errors.Is(err, storage.ErrNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "run not found"})
			return
		}
		if errors.Is(err, os.ErrNotExist) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "artifact not available"})
			return
		}
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	truncated := false
	if len(out) > maxArtifactBytes {
		out = out[:maxArtifactBytes]
		truncated = true
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"name": name, "path": display, "bytes": len(out), "truncated": truncated, "content": string(out),
	})
}

// newestPrompt returns the newest prompts/<prefix>*.md file relative to
// the run dir, so the artifact endpoint can serve per-attempt prompts
// without accepting client paths.
func newestPrompt(runDir, prefix string) (string, error) {
	entries, err := os.ReadDir(filepath.Join(runDir, "prompts"))
	if err != nil {
		return "", fmt.Errorf("web: no prompts: %w", err)
	}
	var best string
	var bestTime time.Time
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), strings.TrimPrefix(prefix, "prompts/")) || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if best == "" || info.ModTime().After(bestTime) {
			best, bestTime = e.Name(), info.ModTime()
		}
	}
	if best == "" {
		return "", fmt.Errorf("web: no %s prompt yet: %w", prefix, os.ErrNotExist)
	}
	return filepath.Join("prompts", best), nil
}

func (s *Server) handleStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("streaming unsupported"))
		return
	}
	id := r.PathValue("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "run id is required"})
		return
	}
	after := 0
	if q := r.URL.Query().Get("after"); q != "" {
		if n, err := strconv.Atoi(q); err == nil && n >= 0 {
			after = n
		}
	} else if h := r.Header.Get("Last-Event-ID"); h != "" {
		if n, err := strconv.Atoi(h); err == nil && n >= 0 {
			after = n
		}
	}
	ctx := r.Context()
	if _, err := s.db.GetRun(ctx, s.db, id); err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	idle := 0
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			var fresh []storage.Event
			err := s.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
				events, err := s.db.ListEventsAfter(ctx, conn, id, int64(after), 1000)
				if err != nil {
					return err
				}
				fresh = events
				return nil
			})
			if err != nil {
				return
			}
			if len(fresh) == 0 {
				idle++
				if idle%60 == 0 {
					_, _ = fmt.Fprint(w, ": keep-alive\n\n")
					flusher.Flush()
				}
				continue
			}
			idle = 0
			for _, e := range fresh {
				raw, _ := json.Marshal(toEventResponse(e))
				_, _ = fmt.Fprintf(w, "id: %d\ndata: %s\n\n", e.ID, raw)
				after = int(e.ID)
			}
			flusher.Flush()
		}
	}
}

type actorReason struct {
	Actor  string `json:"actor"`
	Reason string `json:"reason"`
}

func (a actorReason) who() string {
	if a.Actor != "" {
		return a.Actor
	}
	return "web"
}

func (s *Server) handlePause(w http.ResponseWriter, r *http.Request) {
	var req actorReason
	if r.ContentLength != 0 && !decodeBody(w, r, &req) {
		return
	}
	id := r.PathValue("id")
	if err := orchestrator.PauseRun(r.Context(), s.db, id, req.who(), req.Reason, s.corrID()); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"run": id, "status": "paused"})
}

func (s *Server) handleHold(w http.ResponseWriter, r *http.Request) {
	var req actorReason
	if r.ContentLength != 0 && !decodeBody(w, r, &req) {
		return
	}
	id := r.PathValue("id")
	if err := orchestrator.RequestHuman(r.Context(), s.db, id, req.who(), req.Reason, s.corrID()); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"run": id, "status": "awaiting_human"})
}

func (s *Server) handleResume(w http.ResponseWriter, r *http.Request) {
	var req actorReason
	if r.ContentLength != 0 && !decodeBody(w, r, &req) {
		return
	}
	id := r.PathValue("id")
	if err := orchestrator.ResumeRun(r.Context(), s.db, id, req.who(), s.corrID()); err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"run": id, "status": "running"})
}

type skipRequest struct {
	TaskID string `json:"task_id"`
	Risk   string `json:"risk"`
	Reason string `json:"reason"`
	Actor  string `json:"actor"`
}

func (s *Server) handleSkip(w http.ResponseWriter, r *http.Request) {
	var req skipRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if req.TaskID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "task_id is required"})
		return
	}
	id := r.PathValue("id")
	actor := req.Actor
	if actor == "" {
		actor = "web"
	}
	appr, err := orchestrator.RequestSkipApproval(r.Context(), s.db, id, req.TaskID, req.Risk, req.Reason, 0, actor, s.corrID())
	if err != nil {
		writeError(w, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"approval": appr})
}

type decisionRequest struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
	Actor    string `json:"actor"`
}

func (s *Server) handleDecision(w http.ResponseWriter, r *http.Request) {
	var req decisionRequest
	if !decodeBody(w, r, &req) {
		return
	}
	var approve bool
	switch req.Decision {
	case "approve":
		approve = true
	case "reject":
		approve = false
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "decision must be approve or reject"})
		return
	}
	id := r.PathValue("id")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "approval id is required"})
		return
	}
	actor := req.Actor
	if actor == "" {
		actor = "web"
	}
	ctx := r.Context()
	var appr storage.Approval
	err := s.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		var err error
		appr, err = s.db.GetApproval(ctx, conn, id)
		return err
	})
	if err != nil {
		writeError(w, http.StatusNotFound, err)
		return
	}
	switch appr.Kind {
	case orchestrator.ApprovalKindPlan:
		if err := orchestrator.ApprovePlan(ctx, s.db, clock.System{}, appr.RunID, id, actor, approve, req.Reason, s.corrID()); err != nil {
			writeError(w, http.StatusConflict, err)
			return
		}
	case orchestrator.ApprovalKindSkip:
		if err := orchestrator.DecideSkipApproval(ctx, s.db, id, actor, approve, req.Reason, s.corrID()); err != nil {
			writeError(w, http.StatusConflict, err)
			return
		}
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown approval kind " + appr.Kind})
		return
	}
	status := "approved"
	if !approve {
		status = "rejected"
	}
	writeJSON(w, http.StatusOK, map[string]string{"approval": id, "status": status})
}
