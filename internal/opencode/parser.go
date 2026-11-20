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

// ParseStream consumes the JSONL event stream. Unknown event types are
// ignored; malformed lines are counted and skipped; neither can produce
// a result. Success requires a terminal step_finish with reason "stop".
func ParseStream(r io.Reader, maxBytes int64) (Result, error) {
	var res Result
	reader := bufio.NewReader(r)
	for {
		line, err := reader.ReadBytes('\n')
		if len(line) > 0 {
			res.BytesRead += int64(len(line))
			if maxBytes > 0 && res.BytesRead > maxBytes {
				// Drain the rest so the child never blocks on a full
				// pipe while the parent waits for it to exit.
				_, _ = io.Copy(io.Discard, reader)
				return res, ErrOutputCap
			}
			ingestLine(line, &res)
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

func ingestLine(line []byte, res *Result) {
	trimmed := bytes.TrimRight(line, "\r\n")
	if len(bytes.TrimSpace(trimmed)) == 0 {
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
	case EventReasoning:
		var p ReasoningPart
		if err := json.Unmarshal(ev.Part, &p); err != nil {
			res.MalformedLines++
			return
		}
		res.Reasonings = append(res.Reasonings, p.Text)
	case EventToolUse:
		use, ok := parseToolPart(ev.Part)
		if !ok {
			res.MalformedLines++
			return
		}
		res.Tools = append(res.Tools, use)
	case EventStepFinish:
		var p StepFinishPart
		if err := json.Unmarshal(ev.Part, &p); err != nil {
			res.MalformedLines++
			return
		}
		res.Steps++
		res.TerminalReason = p.Reason
		res.Tokens.Input += p.Tokens.Input
		res.Tokens.Output += p.Tokens.Output
		res.Tokens.Reasoning += p.Tokens.Reasoning
		res.Tokens.CacheRead += p.Tokens.Cache.Read
		res.Tokens.CacheWrite += p.Tokens.Cache.Write
		res.Cost += p.Cost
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
	}
	// Unknown event kinds fall through with no action: forward
	// compatibility with newer CLIs must not break parsing.
}

// truncateBytes caps raw payloads kept for diagnostics.
func truncateBytes(b []byte, n int) string {
	s := string(b)
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func parseToolPart(raw json.RawMessage) (ToolUse, bool) {
	var p ToolPart
	if err := json.Unmarshal(raw, &p); err != nil {
		return ToolUse{}, false
	}
	use := ToolUse{
		CallID: p.CallID,
		Tool:   p.Tool,
		Status: p.State.Status,
		Input:  p.State.Input,
		Output: p.State.Output,
		Title:  p.State.Title,
	}
	if v, ok := p.State.Metadata["exit"]; ok {
		if f, ok := v.(float64); ok {
			code := int(f)
			use.ExitCode = &code
		}
	}
	return use, true
}
