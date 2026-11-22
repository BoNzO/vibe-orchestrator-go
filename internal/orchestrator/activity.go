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

// activityWriter persists live agent activity as audit events. Hook
// events are queued and flushed as one transaction per step, so the
// parser goroutine never blocks on the single-connection database while
// it should be draining the agent's stdout. Text chunks are aggregated
// into one event per step; everything is redacted and truncated, and the
// queued plus written count is capped with a single truncation marker.
// All writes are best-effort with their own timeout: a failed audit
// write must never fail the agent run. Hook and flush run on the parser
// goroutine at step boundaries; finish runs on the caller after the
// parser drained, so the queue needs no lock.
type activityWriter struct {
	db      *storage.DB
	runID   string
	taskID  string
	corrID  string
	emitted int
	dropped int
	queue   []stagedEvent
	text    strings.Builder
	textLen int
	textCut bool
}

type stagedEvent struct {
	typ     string
	payload string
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

// hook implements opencode.RunConfig.OnActivity. Tool and error events
// join the step queue; text accumulates and flushes as one event.
func (w *activityWriter) hook(a opencode.Activity) {
	switch a.Kind {
	case "tool":
		w.flushText()
		w.stage(EventAgentTool, fmt.Sprintf(`{"tool":"%s","status":"%s","target":"%s","output":"%s","error":"%s"}`,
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
		w.flushText()
		w.stage(EventAgentError, fmt.Sprintf(`{"name":"%s","message":"%s"}`,
			jsonEscape(logging.Redact(a.Name)), jsonEscape(logging.Redact(truncateRunes(a.Error, maxActivityOutput)))))
	}
}

// stage queues one hook event; the cap counts queued plus written.
func (w *activityWriter) stage(typ, payload string) {
	if w.emitted+len(w.queue) >= maxActivityEvents {
		w.dropped++
		return
	}
	w.queue = append(w.queue, stagedEvent{typ, payload})
}

// flushText moves the buffered step text into the queue as one event,
// preserving order with the surrounding tool calls.
func (w *activityWriter) flushText() {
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
	payload := fmt.Sprintf(`{"text":"%s"}`, jsonEscape(logging.Redact(text+more)))
	if w.emitted+len(w.queue) >= maxActivityEvents {
		w.dropped++
		return
	}
	w.queue = append(w.queue, stagedEvent{EventAgentText, payload})
}

// flush writes the queued step in a single transaction.
func (w *activityWriter) flush() {
	w.flushText()
	if len(w.queue) == 0 {
		return
	}
	batch := w.queue
	w.queue = nil
	w.emitted += len(batch)
	ctx, cancel := context.WithTimeout(context.Background(), activityWriteTimeout)
	defer cancel()
	err := w.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		for _, e := range batch {
			if err := w.db.AppendEvent(ctx, conn, w.runID, w.taskID, e.typ, ActorOrchestrator, e.payload, w.corrID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		w.dropped += len(batch)
		w.emitted -= len(batch)
	}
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
	ctx, cancel := context.WithTimeout(context.Background(), activityWriteTimeout)
	defer cancel()
	_ = w.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		return w.db.AppendEvent(ctx, conn, w.runID, w.taskID, typ, ActorOrchestrator, payload, w.corrID)
	})
}
