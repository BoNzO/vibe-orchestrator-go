// Package web runs PRD conversions as background jobs with a live
// activity log. A conversion spends minutes of model time, so holding
// one HTTP request open for the whole run turns every client
// disconnect into a silent "Failed to fetch": POST returns 202 with a
// job id immediately, the work continues detached from the request,
// and the dashboard tails the log over SSE. Jobs are ephemeral — the
// manager keeps the last maxPRDJobs in memory and a restart drops them.
package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/ids"
	"github.com/BoNzO/vibe-boilerplate-go/internal/logging"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
)

// Conversion job statuses: running, then done or failed.
const (
	prdJobRunning = "running"
	prdJobDone    = "done"
	prdJobFailed  = "failed"
)

// maxPRDJobs caps the in-memory conversion history; finished jobs evict
// oldest-first.
const maxPRDJobs = 20

// Activity caps mirror orchestrator/activity.go as a display-only copy:
// model text is aggregated per step and truncated, the event count is
// capped with a single truncation marker.
const (
	maxPRDJobEvents = 200
	maxPRDJobText   = 4000
	maxPRDJobOutput = 1024
	maxPRDJobTarget = 512
)

// prdJobEvent is one live-log row. The JSON shape matches the run event
// response the dashboard renderer consumes (id, type, payload_json),
// so the Adapt panel reuses the same logLine formatter as run logs.
type prdJobEvent struct {
	ID      int64  `json:"id"`
	Type    string `json:"type"`
	Payload string `json:"payload_json"`
}

// prdJob is one conversion from the validator's verdict to the adapted
// document or the failure. The mutex guards every field: the converter
// goroutine appends activity from the runner's parser goroutine while
// HTTP handlers read snapshots and streams.
type prdJob struct {
	mu           sync.Mutex
	id           string
	status       string
	agent        string
	model        string
	cliVersion   string
	fallback     bool
	promptBytes  int
	session      string
	markdown     string
	requirements []string
	errMsg       string
	events       []prdJobEvent
	nextID       int64
	startedAt    time.Time
	finishedAt   time.Time
	text         strings.Builder
	textLen      int
	textCut      bool
	dropped      int
}

// converterSelection resolves the effective converter agent and model:
// an explicit agents.converter wins, otherwise the architect model runs
// with the converter instructions and the fallback flag says so.
func converterSelection(cfg contracts.Config) (agent, model string, fallback bool) {
	agent, model = cfg.Agents.Converter.Name, cfg.Agents.Converter.Model
	if agent == "" {
		agent = "prd-converter"
	}
	if model == "" {
		model, fallback = cfg.Agents.Architect.Model, true
	}
	return agent, model, fallback
}

// payloadJSON encodes one log payload. Redact first, encode second:
// hand-built JSON with string interpolation is how secrets leak.
func payloadJSON(redacted map[string]string) string {
	raw, err := json.Marshal(redacted)
	if err != nil {
		return "{}"
	}
	return string(raw)
}

func truncatePRDRunes(s string, max int) string {
	if r := []rune(s); len(r) > max {
		return string(r[:max]) + "…(truncated)"
	}
	return s
}

// appendLocked records one event; past the cap only the dropped count
// grows and a single truncation marker is emitted on flush.
func (j *prdJob) appendLocked(typ, payload string) {
	if len(j.events) >= maxPRDJobEvents {
		j.dropped++
		return
	}
	j.nextID++
	j.events = append(j.events, prdJobEvent{ID: j.nextID, Type: typ, Payload: payload})
}

func (j *prdJob) flushTextLocked() {
	if j.textLen == 0 {
		return
	}
	text := j.text.String()
	j.text.Reset()
	j.textLen = 0
	cut := j.textCut
	j.textCut = false
	if cut {
		text += "…(truncated)"
	}
	if j.dropped > 0 {
		j.appendLocked(orchestrator.EventAgentTruncated, fmt.Sprintf(`{"dropped":%d}`, j.dropped))
		j.dropped = 0
	}
	j.appendLocked(orchestrator.EventAgentText,
		payloadJSON(map[string]string{"text": logging.Redact(text)}))
}

// activity implements opencode.RunConfig.OnActivity: tool calls and
// errors stream as single events, text accumulates and flushes as one
// event per step boundary.
func (j *prdJob) activity(a opencode.Activity) {
	j.mu.Lock()
	defer j.mu.Unlock()
	switch a.Kind {
	case "tool":
		j.flushTextLocked()
		j.appendLocked(orchestrator.EventAgentTool, payloadJSON(map[string]string{
			"tool":   logging.Redact(a.Tool),
			"status": logging.Redact(a.Status),
			"target": logging.Redact(truncatePRDRunes(a.Target, maxPRDJobTarget)),
			"output": logging.Redact(truncatePRDRunes(a.Output, maxPRDJobOutput)),
			"error":  logging.Redact(a.Error),
		}))
	case "text":
		if j.textLen < maxPRDJobText {
			room := maxPRDJobText - j.textLen
			chunk := []rune(a.Text)
			if len(chunk) > room {
				chunk = chunk[:room]
				j.textCut = true
			}
			j.text.WriteString(string(chunk))
			j.textLen += len(chunk)
		} else {
			j.textCut = true
		}
	case "step":
		j.flushTextLocked()
	case "error":
		j.flushTextLocked()
		j.appendLocked(orchestrator.EventAgentError, payloadJSON(map[string]string{
			"name":    logging.Redact(a.Name),
			"message": logging.Redact(truncatePRDRunes(a.Error, maxPRDJobOutput)),
		}))
	}
}

// complete records a validated conversion.
func (j *prdJob) complete(res orchestrator.ConvertPRDResult) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.flushTextLocked()
	j.markdown = res.Markdown
	j.requirements = res.Requirements
	j.session = res.SessionID
	j.status = prdJobDone
	j.finishedAt = time.Now()
}

// fail records a refusal or crash. raw carries the rejected document for
// inspection when there is one; it is never presented as a valid PRD.
func (j *prdJob) fail(errMsg, raw string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.flushTextLocked()
	j.errMsg = errMsg
	j.markdown = raw
	j.status = prdJobFailed
	j.finishedAt = time.Now()
}

func (j *prdJob) snapshot() map[string]any {
	j.mu.Lock()
	defer j.mu.Unlock()
	var duration int64
	if !j.finishedAt.IsZero() {
		duration = j.finishedAt.Sub(j.startedAt).Milliseconds()
	} else {
		duration = time.Since(j.startedAt).Milliseconds()
	}
	return map[string]any{
		"id": j.id, "status": j.status, "agent": j.agent, "model": j.model,
		"fallback": j.fallback, "prompt_bytes": j.promptBytes, "session": j.session,
		"markdown": j.markdown, "requirements": j.requirements, "error": j.errMsg,
		"duration_ms": duration, "events": len(j.events),
	}
}

func (j *prdJob) after(after int64, limit int) []prdJobEvent {
	j.mu.Lock()
	defer j.mu.Unlock()
	out := make([]prdJobEvent, 0, limit)
	for _, e := range j.events {
		if e.ID > after {
			out = append(out, e)
			if len(out) >= limit {
				break
			}
		}
	}
	return out
}

// prdJobs owns the in-memory conversion history plus the conversion
// seam. convert defaults to the real orchestrator; tests substitute a
// stub (a panicking one proves a crashed conversion becomes a failed
// job, never a dead connection).
type prdJobs struct {
	mu      sync.Mutex
	jobs    map[string]*prdJob
	order   []string
	convert func(context.Context, orchestrator.ConvertPRDRequest) (orchestrator.ConvertPRDResult, error)
}

func newPRDJobs() *prdJobs {
	return &prdJobs{jobs: map[string]*prdJob{}, convert: defaultPRDConvert}
}

func defaultPRDConvert(ctx context.Context, req orchestrator.ConvertPRDRequest) (orchestrator.ConvertPRDResult, error) {
	return orchestrator.ConvertPRD(ctx, opencode.FuncRunner(opencode.Run), req)
}

func (m *prdJobs) start(agent, model string, fallback bool, promptBytes int) *prdJob {
	id, err := ids.New("conv")
	if err != nil {
		id = fmt.Sprintf("conv-fallback-%d", time.Now().UnixNano())
	}
	job := &prdJob{
		id: id, status: prdJobRunning, agent: agent, model: model,
		fallback: fallback, promptBytes: promptBytes, startedAt: time.Now(),
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.jobs[id] = job
	m.order = append(m.order, id)
	for len(m.order) > maxPRDJobs {
		oldest := m.order[0]
		m.order = m.order[1:]
		if j := m.jobs[oldest]; j != nil {
			j.mu.Lock()
			running := j.status == prdJobRunning
			j.mu.Unlock()
			if running {
				m.order = append(m.order, oldest)
				break
			}
		}
		delete(m.jobs, oldest)
	}
	return job
}

func (m *prdJobs) get(id string) *prdJob {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.jobs[id]
}

// runConvertJob executes one conversion detached from the HTTP request:
// a disconnected browser must not kill the model call, and a panic must
// become a failed job with a stack instead of a severed connection.
func (s *Server) runConvertJob(job *prdJob, markdown string) {
	defer func() {
		if rec := recover(); rec != nil {
			job.fail(fmt.Sprintf("panic: %v\n%s", rec, debug.Stack()), "")
		}
	}()
	res, err := s.jobs.convert(context.Background(), orchestrator.ConvertPRDRequest{
		Markdown:       markdown,
		Executable:     s.cfg.OpenCode.Executable,
		Agent:          job.agent,
		Model:          job.model,
		CLIVersion:     job.cliVersion,
		Timeout:        time.Duration(s.cfg.OpenCode.Timeout),
		MaxOutputBytes: s.cfg.OpenCode.MaxOutputBytes,
		Env:            s.env,
		OnActivity:     job.activity,
	})
	if err != nil {
		job.fail(logging.Redact(err.Error()), res.Markdown)
		return
	}
	job.complete(res)
}

// convertPRDRequest carries the raw PRD to adapt.
type convertPRDRequest struct {
	PRDMarkdown string `json:"prd_markdown"`
}

// handleConvertPRD validates the request synchronously — auth, body,
// probe, agent definition — and starts the conversion as a background
// job. The 202 carries the id; the log and the verdict follow over the
// job endpoints, so no HTTP request is ever held for model minutes.
func (s *Server) handleConvertPRD(w http.ResponseWriter, r *http.Request) {
	if !s.legacyTest {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "isolation unavailable: PRD conversion requires admitted container execution"})
		return
	}
	var req convertPRDRequest
	if !decodeBody(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.PRDMarkdown) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "prd_markdown is required"})
		return
	}
	version, err := opencode.ProbeVersion(r.Context(), s.cfg.OpenCode.Executable)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "opencode probe: " + logging.Redact(err.Error())})
		return
	}
	agent, model, fallback := converterSelection(s.cfg)
	if _, err := statAgent(s.workspace, agent); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{"error": err.Error()})
		return
	}
	job := s.jobs.start(agent, model, fallback, len(req.PRDMarkdown))
	job.cliVersion = version
	go s.runConvertJob(job, req.PRDMarkdown)
	writeJSON(w, http.StatusAccepted, map[string]any{"id": job.id, "status": prdJobRunning})
}

func statAgent(workspace, agent string) (string, error) {
	path := workspace + "/.opencode/agents/" + agent + ".md"
	if _, err := os.Stat(path); err != nil {
		return "", fmt.Errorf("missing agent definition .opencode/agents/%s.md: run `vibe init --agents`", agent)
	}
	return path, nil
}

// handleConvertJob returns the snapshot of one conversion: status,
// model, log size, verdict or error. A read, like every other GET.
func (s *Server) handleConvertJob(w http.ResponseWriter, r *http.Request) {
	job := s.jobs.get(r.PathValue("id"))
	if job == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "conversion not found"})
		return
	}
	writeJSON(w, http.StatusOK, job.snapshot())
}

func convertCursor(r *http.Request) (int64, int, bool) {
	after := int64(0)
	if q := r.URL.Query().Get("after"); q != "" {
		n, err := strconv.ParseInt(q, 10, 64)
		if err != nil || n < 0 {
			return 0, 0, false
		}
		after = n
	} else if h := r.Header.Get("Last-Event-ID"); h != "" {
		if n, err := strconv.ParseInt(h, 10, 64); err == nil && n >= 0 {
			after = n
		}
	}
	limit := 200
	if q := r.URL.Query().Get("limit"); q != "" {
		n, err := strconv.Atoi(q)
		if err != nil || n < 1 || n > 1000 {
			return 0, 0, false
		}
		limit = n
	}
	return after, limit, true
}

// handleConvertEvents returns the buffered job log after a cursor.
func (s *Server) handleConvertEvents(w http.ResponseWriter, r *http.Request) {
	job := s.jobs.get(r.PathValue("id"))
	if job == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "conversion not found"})
		return
	}
	after, limit, ok := convertCursor(r)
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad after cursor or limit"})
		return
	}
	writeJSON(w, http.StatusOK, job.after(after, limit))
}

// handleConvertStream tails the job log over SSE with the same wire
// shape as run streams (id + JSON data), so the dashboard reuses the
// same renderer. Conversion events carry no run id: data holds the
// id, type and payload_json triple.
func (s *Server) handleConvertStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("streaming unsupported"))
		return
	}
	job := s.jobs.get(r.PathValue("id"))
	if job == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "conversion not found"})
		return
	}
	after, _, ok := convertCursor(r)
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad after cursor"})
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	ctx := r.Context()
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	idle := 0
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			fresh := job.after(after, 1000)
			if len(fresh) == 0 {
				if jobStatus(job) != prdJobRunning {
					raw, _ := json.Marshal(map[string]any{"status": jobStatus(job)})
					_, _ = fmt.Fprintf(w, "event: status\ndata: %s\n\n", raw)
					flusher.Flush()
					return
				}
				idle++
				if idle%60 == 0 {
					_, _ = fmt.Fprint(w, ": keep-alive\n\n")
					flusher.Flush()
				}
				continue
			}
			idle = 0
			for _, e := range fresh {
				raw, _ := json.Marshal(e)
				_, _ = fmt.Fprintf(w, "id: %d\ndata: %s\n\n", e.ID, raw)
				after = e.ID
			}
			flusher.Flush()
		}
	}
}

func jobStatus(j *prdJob) string {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.status
}
