package orchestrator

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/logging"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// Live agent-log event types. run.agent_started/finished bracket one
// agent invocation; the rest stream from the runner while it works and
// let the dashboard show what the agent is doing in real time.
const (
	EventAgentPrompt    = "run.prompt"
	EventAgentTool      = "agent.tool"
	EventAgentText      = "agent.text"
	EventAgentError     = "agent.error"
	EventAgentTruncated = "agent.truncated"
)

// Activity caps bound the permanent, append-only audit trail. Model
// text is aggregated per step and truncated; the event count per agent
// invocation is capped with a single truncation marker.
const (
	maxActivityEvents    = 200
	maxActivityText      = 4000
	maxActivityOutput    = 1024
	maxActivityTarget    = 512
	activityWriteTimeout = 10 * time.Second
)

// activityWriter persists live agent activity as audit events. Text
// chunks are buffered and flushed as one event per step; tool calls and
// errors are emitted immediately; everything is redacted and truncated,
// and the count is capped. All writes are best-effort with their own
// timeout: a failed audit write must never fail the agent run. The hook
// runs on the parser goroutine while the caller blocks in runner.Run,
// so no two writers overlap; finish runs after the parser drained.
type activityWriter struct {
	db      *storage.DB
	runID   string
	taskID  string
	corrID  string
	emitted int
	dropped int
	text    strings.Builder
	textLen int
	textCut bool
}

func newActivityWriter(db *storage.DB, runID, taskID, corrID string) *activityWriter {
	return &activityWriter{db: db, runID: runID, taskID: taskID, corrID: corrID}
}

// prompt records what was sent to the agent: path, size and hash, never
// the content. The dashboard fetches the text on demand from the
// read-only artifact endpoint.
func (w *activityWriter) prompt(phase, path string, content []byte, hash string) {
	w.emit(EventAgentPrompt, fmt.Sprintf(`{"phase":"%s","path":"%s","bytes":%d,"sha256":"%s"}`,
		jsonEscape(phase), jsonEscape(path), len(content), jsonEscape(hash)))
}

// hook implements opencode.RunConfig.OnActivity.
func (w *activityWriter) hook(a opencode.Activity) {
	switch a.Kind {
	case "tool":
		w.emit(EventAgentTool, fmt.Sprintf(`{"tool":"%s","status":"%s","target":"%s","output":"%s","error":"%s"}`,
			jsonEscape(logging.Redact(a.Tool)), jsonEscape(logging.Redact(a.Status)),
			jsonEscape(logging.Redact(truncateRunes(a.Target, maxActivityTarget))),
			jsonEscape(logging.Redact(truncateRunes(a.Output, maxActivityOutput))),
			jsonEscape(logging.Redact(a.Error))))
	case "text":
		if w.textLen < maxActivityText {
			room := maxActivityText - w.textLen
			chunk := []rune(a.Text)
			if len(chunk) > room {
				chunk = chunk[:room]
				w.textCut = true
			}
			w.text.WriteString(string(chunk))
			w.textLen += len(chunk)
		} else {
			w.textCut = true
		}
	case "step":
		w.flush()
	case "error":
		w.emit(EventAgentError, fmt.Sprintf(`{"name":"%s","message":"%s"}`,
			jsonEscape(logging.Redact(a.Name)), jsonEscape(logging.Redact(truncateRunes(a.Error, maxActivityOutput)))))
	}
}

// flush emits the buffered step text as a single event.
func (w *activityWriter) flush() {
	if w.textLen == 0 {
		return
	}
	text := w.text.String()
	w.text.Reset()
	w.textLen = 0
	cut := w.textCut
	w.textCut = false
	more := ""
	if cut {
		more = "…(truncated)"
	}
	w.emit(EventAgentText, fmt.Sprintf(`{"text":"%s"}`, jsonEscape(logging.Redact(text+more))))
}

// finish flushes pending text and, when the cap dropped events, records
// exactly one truncation marker outside the cap.
func (w *activityWriter) finish() {
	w.flush()
	if w.dropped == 0 {
		return
	}
	payload := fmt.Sprintf(`{"dropped":%d}`, w.dropped)
	ctx, cancel := context.WithTimeout(context.Background(), activityWriteTimeout)
	defer cancel()
	_ = w.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return w.db.AppendEvent(ctx, conn, w.runID, w.taskID, EventAgentTruncated, ActorOrchestrator, payload, w.corrID)
	})
}

// started records the agent invocation start and returns its clock for
// finished. Payloads match the planner's established shape.
func (w *activityWriter) started(agent, model string) time.Time {
	start := time.Now()
	w.emit(EventAgentStarted, fmt.Sprintf(`{"agent":"%s","model":"%s"}`, jsonEscape(agent), jsonEscape(model)))
	return start
}

// finished records terminal reason, wall time and usage. Callers pass
// outcome.Result even on runner errors (zero value then).
func (w *activityWriter) finished(agent string, start time.Time, res opencode.Result) {
	w.emit(EventAgentFinished, fmt.Sprintf(`{"agent":"%s","terminal":"%s","duration_ms":%d,"input_tokens":%d,"output_tokens":%d,"cost":%g}`,
		jsonEscape(agent), jsonEscape(res.TerminalReason), time.Since(start).Milliseconds(),
		res.Tokens.Input, res.Tokens.Output, res.Cost))
}

func (w *activityWriter) emit(typ, payload string) {
	if w.emitted >= maxActivityEvents {
		w.dropped++
		return
	}
	w.emitted++
	ctx, cancel := context.WithTimeout(context.Background(), activityWriteTimeout)
	defer cancel()
	_ = w.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return w.db.AppendEvent(ctx, conn, w.runID, w.taskID, typ, ActorOrchestrator, payload, w.corrID)
	})
}
