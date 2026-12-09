// Package harness is the engine-neutral contract for an agent engine
// (OpenCode today, FreeHand proven by the PoC). It normalises the event
// stream and the outcome; it never owns a state transition and never
// treats engine-reported usage as authoritative (the gateway ledger is).
package harness

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

// Source names the engine that produced a stream.
type Source string

// Known sources.
const (
	SourceOpenCode Source = "opencode"
	SourceFreeHand Source = "freehand"
)

// EventKind is the normalised vocabulary. Unknown engine events are
// ignored for forward compatibility.
type EventKind string

// Normalised event kinds.
const (
	KindSession   EventKind = "session"
	KindModelCall EventKind = "model_call"
	KindText      EventKind = "text"
	KindToolStart EventKind = "tool_start"
	KindToolEnd   EventKind = "tool_end"
	KindRetry     EventKind = "retry"
	KindUsage     EventKind = "usage"
	KindResult    EventKind = "result"
)

// Event is one normalised event. Raw engine detail stays out: the
// controller caps and redacts before persisting anything.
type Event struct {
	Kind   EventKind
	Tool   string
	Status string
	Text   string
}

// Stream is the parsed result of one engine run.
type Stream struct {
	Source         Source
	SessionID      string
	SessionIDs     []string
	Events         []Event
	TerminalReason string
	MalformedLines int
	IgnoredLines   int
	RetryCount     int
	ResultStatus   string
	OpenToolCalls  map[string]bool
}

// Usage is the engine's claim. It is recorded next to the ledger, never
// instead of it (OB-10/OB-11, RT-T4).
type Usage struct {
	InputTokens  int64
	OutputTokens int64
	CostUSD      float64
	Unknown      bool
}

// Outcome is the harness result for one attempt.
type Outcome struct {
	SessionID           string
	Text                string
	TerminalReason      string
	ExitClass           ExitClass
	Usage               Usage
	TerminationVerified bool
	OutputHash          string
}

// ExitClass maps engine exit codes onto controller-meaningful classes.
type ExitClass string

// Exit classes.
const (
	ExitOK        ExitClass = "ok"
	ExitFailed    ExitClass = "failed"
	ExitUsage     ExitClass = "usage_limit"
	ExitStart     ExitClass = "start_error"
	ExitInterrupt ExitClass = "interrupted"
)

// ClassifyExit maps the documented taxonomy (0 ok, 1 failed, 2 start
// error, 130 interrupted) and treats anything else as failed.
func ClassifyExit(code int) ExitClass {
	switch code {
	case 0:
		return ExitOK
	case 2:
		return ExitStart
	case 130:
		return ExitInterrupt
	default:
		return ExitFailed
	}
}

// ParseStream decodes one engine's JSONL into the normalised stream.
// A JSON-shaped line that fails to decode is malformed (fail closed);
// a line that is not a JSON object is CLI noise and is ignored (I109).
func ParseStream(source Source, r io.Reader) (Stream, error) {
	out := Stream{Source: source, OpenToolCalls: map[string]bool{}}
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 16<<20)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if line[0] != '{' {
			out.IgnoredLines++
			continue
		}
		var raw map[string]any
		if err := json.Unmarshal([]byte(line), &raw); err != nil {
			out.MalformedLines++
			continue
		}
		ingest(source, raw, &out)
	}
	if err := scanner.Err(); err != nil {
		return out, fmt.Errorf("harness: read stream: %w", err)
	}
	if out.SessionID == "" {
		return out, fmt.Errorf("harness: no session id in %s stream", source)
	}
	return out, nil
}

// UniqueSessions reports the distinct session ids seen. More than one is a
// contract violation: one attempt is one engine session.
func (s Stream) UniqueSessions() int {
	seen := map[string]bool{}
	for _, id := range s.SessionIDs {
		seen[id] = true
	}
	return len(seen)
}

func noteSession(out *Stream, id string) {
	if id == "" {
		return
	}
	if out.SessionID == "" {
		out.SessionID = id
	}
	for _, known := range out.SessionIDs {
		if known == id {
			return
		}
	}
	out.SessionIDs = append(out.SessionIDs, id)
}

func ingest(source Source, raw map[string]any, out *Stream) {
	str := func(k string) string {
		if v, ok := raw[k].(string); ok {
			return v
		}
		return ""
	}
	typ := str("type")
	if typ == "" {
		if inner := str("event"); inner != "" {
			typ = inner
		}
	}
	switch source {
	case SourceFreeHand:
		switch typ {
		case "session":
			noteSession(out, str("id"))
			out.Events = append(out.Events, Event{Kind: KindSession})
		case "model_call":
			out.Events = append(out.Events, Event{Kind: KindModelCall})
		case "text", "reasoning":
			text := str("text")
			if text == "" {
				text = str("delta")
			}
			out.Events = append(out.Events, Event{Kind: KindText, Text: text})
		case "tool_start":
			tool := str("tool")
			out.OpenToolCalls[tool] = true
			out.Events = append(out.Events, Event{Kind: KindToolStart, Tool: tool})
		case "tool_end":
			tool := str("tool")
			delete(out.OpenToolCalls, tool)
			out.Events = append(out.Events, Event{Kind: KindToolEnd, Tool: tool})
		case "retry":
			out.RetryCount++
			out.Events = append(out.Events, Event{Kind: KindRetry, Text: str("reason")})
		case "result":
			out.ResultStatus = str("status")
			out.TerminalReason = str("status")
			out.Events = append(out.Events, Event{Kind: KindResult, Status: str("status")})
		}
	default: // SourceOpenCode
		switch typ {
		case "step_start":
			noteSession(out, str("sessionID"))
		case "tool_use":
			if part, ok := raw["part"].(map[string]any); ok {
				tool, _ := part["tool"].(string)
				state, _ := part["state"].(map[string]any)
				status, _ := state["status"].(string)
				switch status {
				case "completed", "error":
					delete(out.OpenToolCalls, tool)
					out.Events = append(out.Events, Event{Kind: KindToolEnd, Tool: tool, Status: status})
				default:
					out.OpenToolCalls[tool] = true
					out.Events = append(out.Events, Event{Kind: KindToolStart, Tool: tool})
				}
			}
		case "text":
			if part, ok := raw["part"].(map[string]any); ok {
				text, _ := part["text"].(string)
				if out.SessionID == "" {
					out.SessionID = str("sessionID")
				}
				out.Events = append(out.Events, Event{Kind: KindText, Text: text})
			}
		case "step_finish":
			if out.SessionID == "" {
				out.SessionID = str("sessionID")
			}
			if part, ok := raw["part"].(map[string]any); ok {
				reason, _ := part["reason"].(string)
				out.TerminalReason = reason
			}
		}
	}
}

// HashOutput is the durable identity of the raw stream.
func HashOutput(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
