package opencode

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Bounds for the streaming parser.
const (
	// DefaultMaxOutputBytes caps one CLI run, mirroring max_output_bytes.
	DefaultMaxOutputBytes = 10 * 1024 * 1024
)

// Parser failures.
var (
	// ErrOutputCap means the run exceeded its output budget.
	ErrOutputCap = errors.New("opencode: output cap exceeded")
	// ErrNoTerminalStep means the stream never closed with step_finish.
	ErrNoTerminalStep = errors.New("opencode: no terminal step_finish")
)

// RunFailure carries recorded session errors. Partial JSON is never
// accepted as success: when the stream has no terminal step_finish with
// reason "stop", parsing fails even if text was collected.
type RunFailure struct {
	Errors         []SessionError
	TerminalReason string
	MalformedLines int
}

func (e *RunFailure) Error() string {
	if len(e.Errors) > 0 {
		return fmt.Sprintf("opencode: session error %s: %s", e.Errors[0].Name, e.Errors[0].Message)
	}
	return fmt.Sprintf("opencode: incomplete run (terminal=%q, malformed=%d)", e.TerminalReason, e.MalformedLines)
}

// errLineTooLong reports one stream line that outgrew the output cap
// before its newline arrived.
var errLineTooLong = errors.New("opencode: line exceeds output cap")

// readLineBounded reads one '\n'-terminated line and gives up as soon
// as it outgrows limit bytes (limit < 0 means unbounded). ReadBytes
// would buffer the whole line first, so a child could exhaust memory
// before the cap was ever checked.
func readLineBounded(r *bufio.Reader, limit int64) ([]byte, error) {
	var buf []byte
	for {
		chunk, err := r.ReadSlice('\n')
		buf = append(buf, chunk...)
		if limit >= 0 && int64(len(buf)) > limit {
			return buf, errLineTooLong
		}
		if err == bufio.ErrBufferFull {
			continue
		}
		return buf, err
	}
}

// ParseStream consumes the JSONL event stream. Unknown event types are
// ignored; malformed lines are counted and skipped; neither can produce
// a result. Success requires a terminal step_finish with reason "stop".
func ParseStream(r io.Reader, maxBytes int64) (Result, error) {
	return ParseStreamWith(r, maxBytes, nil)
}

// ParseStreamWith behaves like ParseStream and additionally reports
// every decoded tool call, text chunk, step boundary and session error
// to hook as it arrives, for live dashboards. The hook runs on the
// parser goroutine: it must be non-blocking and thread-safe, and the
// orchestrator caps and redacts before persisting anything.
func ParseStreamWith(r io.Reader, maxBytes int64, hook func(Activity)) (Result, error) {
	var res Result
	reader := bufio.NewReader(r)
	for {
		limit := int64(-1)
		if maxBytes > 0 {
			limit = maxBytes - res.BytesRead
		}
		line, err := readLineBounded(reader, limit)
		if len(line) > 0 {
			res.BytesRead += int64(len(line))
			if errors.Is(err, errLineTooLong) || (maxBytes > 0 && res.BytesRead > maxBytes) {
				// Drain the rest so the child never blocks on a full
				// pipe while the parent waits for it to exit.
				_, _ = io.Copy(io.Discard, reader)
				return res, ErrOutputCap
			}
			ingestLine(line, &res, hook)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return res, fmt.Errorf("opencode: read stream: %w", err)
		}
	}
	if res.TerminalReason != "stop" || len(res.Errors) > 0 {
		return res, &RunFailure{
			Errors:         res.Errors,
			TerminalReason: res.TerminalReason,
			MalformedLines: res.MalformedLines,
		}
	}
	return res, nil
}

func ingestLine(line []byte, res *Result, hook func(Activity)) {
	trimmed := bytes.TrimRight(line, "\r\n")
	if len(bytes.TrimSpace(trimmed)) == 0 {
		return
	}
	// The CLI mixes human diagnostics (ANSI-colored permission notices,
	// for example) with the JSONL event stream on stdout. A line that is
	// not a JSON object carries no event semantics and is ignored; a
	// JSON-shaped line that fails to decode is still a defect and counts
	// as malformed, so fail-closed behavior for real streams is
	// preserved.
	if bytes.TrimSpace(trimmed)[0] != '{' {
		return
	}
	var ev RunEvent
	if err := json.Unmarshal(trimmed, &ev); err != nil {
		res.MalformedLines++
		return
	}
	if ev.SessionID != "" && res.SessionID == "" {
		res.SessionID = ev.SessionID
	}
	emit := func(a Activity) {
		if hook != nil {
			hook(a)
		}
	}
	if res.TerminalReason == "stop" && (ev.Type == EventText || ev.Type == EventStepStart || ev.Type == EventStepFinish || ev.Type == EventToolUse) {
		res.invalidReviewSequence = true
	}
	switch ev.Type {
	case EventStepStart:
		// Boundary marker only; steps are counted on finish.
	case EventText:
		var p TextPart
		if err := json.Unmarshal(ev.Part, &p); err != nil {
			res.MalformedLines++
			return
		}
		res.Texts = append(res.Texts, p.Text)
		emit(Activity{Kind: "text", Text: p.Text})
	case EventToolUse:
		var p ToolPart
		if err := json.Unmarshal(ev.Part, &p); err != nil {
			res.MalformedLines++
			return
		}
		emit(Activity{
			Kind: "tool", Tool: p.Tool, Status: p.State.Status,
			Target: toolTarget(p.State.Input),
			Output: p.State.Output, Error: p.State.Error,
		})
	case EventStepFinish:
		var p StepFinishPart
		if err := json.Unmarshal(ev.Part, &p); err != nil {
			res.MalformedLines++
			return
		}
		switch p.Reason {
		case "tool-calls":
			res.reviewStart = len(res.Texts)
		case "stop":
		default:
			res.invalidReviewSequence = true
		}
		res.TerminalReason = p.Reason
		res.Tokens.Input += p.Tokens.Input
		res.Tokens.Output += p.Tokens.Output
		res.Tokens.Reasoning += p.Tokens.Reasoning
		res.Tokens.CacheRead += p.Tokens.Cache.Read
		res.Tokens.CacheWrite += p.Tokens.Cache.Write
		res.Cost += p.Cost
		emit(Activity{Kind: "step", Status: p.Reason})
	case EventError:
		var e ErrorEvent
		if err := json.Unmarshal(trimmed, &e); err != nil {
			// Fail closed: an unreadable error event must never be
			// mistaken for a clean stream that later terminates.
			res.Errors = append(res.Errors, SessionError{
				Name:    "UnknownError",
				Message: "unreadable error event: " + truncateBytes(trimmed, 200),
			})
			return
		}
		msg := e.Error.Message
		if e.Error.Data.Message != "" {
			msg = e.Error.Data.Message
		}
		if e.Message != "" {
			msg = e.Message
		}
		name := e.Error.Name
		if name == "" {
			name = "UnknownError"
		}
		res.Errors = append(res.Errors, SessionError{Name: name, Message: msg})
		emit(Activity{Kind: "error", Name: name, Error: msg})
	}
	// Unknown event kinds fall through with no action: forward
	// compatibility with newer CLIs must not break parsing.
}

// toolTarget summarizes a tool call input to one short human-readable
// target: the command for bash, the path for file tools, the pattern
// for searches. Anything else stays empty; the full input is never
// logged, since tool arguments can carry secrets.
func toolTarget(input map[string]any) string {
	for _, k := range []string{"command", "filePath", "path", "pattern", "query", "url"} {
		if v, ok := input[k]; ok {
			if s, ok := v.(string); ok && s != "" {
				return s
			}
		}
	}
	return ""
}

// truncateBytes caps raw payloads kept for diagnostics.
func truncateBytes(b []byte, n int) string {
	s := string(b)
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
