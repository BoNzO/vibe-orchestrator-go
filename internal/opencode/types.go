// Package opencode adapts the OpenCode CLI for non-interactive agent
// runs. It spawns `opencode run --format json` with explicit argv, a
// filtered environment and a working directory, then reconstructs a
// typed result from the JSONL event stream. No line of model output is
// ever trusted as a state transition: the orchestrator decides.
package opencode

import "encoding/json"

// Event types observed on `opencode run --format json` stdout.
const (
	EventStepStart  = "step_start"
	EventText       = "text"
	EventReasoning  = "reasoning"
	EventToolUse    = "tool_use"
	EventStepFinish = "step_finish"
	EventError      = "error"
)

// RunEvent is one JSONL record: {type, timestamp, sessionID, part}.
type RunEvent struct {
	Type      string          `json:"type"`
	Timestamp int64           `json:"timestamp"`
	SessionID string          `json:"sessionID"`
	Part      json.RawMessage `json:"part"`
}

// TextPart carries one model text chunk.
type TextPart struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// ReasoningPart carries one reasoning chunk.
type ReasoningPart struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// ToolState is the terminal state of one tool call.
type ToolState struct {
	Status   string         `json:"status"`
	Input    map[string]any `json:"input"`
	Output   string         `json:"output"`
	Title    string         `json:"title"`
	Metadata map[string]any `json:"metadata"`
	Error    string         `json:"error"`
}

// ToolPart is one self-contained tool invocation record.
type ToolPart struct {
	Type   string    `json:"type"`
	CallID string    `json:"callID"`
	Tool   string    `json:"tool"`
	State  ToolState `json:"state"`
}

// StepFinishPart closes one model/tool step with usage accounting.
type StepFinishPart struct {
	Type     string  `json:"type"`
	Reason   string  `json:"reason"`
	Snapshot string  `json:"snapshot"`
	Cost     float64 `json:"cost"`
	Tokens   Tokens  `json:"tokens"`
}

// Tokens mirrors the usage block of a step_finish event.
type Tokens struct {
	Input     int64 `json:"input"`
	Output    int64 `json:"output"`
	Reasoning int64 `json:"reasoning"`
	Cache     struct {
		Read  int64 `json:"read"`
		Write int64 `json:"write"`
	} `json:"cache"`
}

// ErrorData carries the session error payload. Providers nest the
// message under data.message; some CLIs also repeat it top-level.
type ErrorData struct {
	Name    string `json:"name"`
	Message string `json:"message"`
	Data    struct {
		Message string `json:"message"`
	} `json:"data"`
}

// ErrorEvent is a top-level session error record.
type ErrorEvent struct {
	Type      string    `json:"type"`
	Timestamp int64     `json:"timestamp"`
	SessionID string    `json:"sessionID"`
	Error     ErrorData `json:"error"`
	Message   string    `json:"message"`
}

// ToolUse is the normalized record of one tool invocation.
type ToolUse struct {
	CallID   string
	Tool     string
	Status   string
	Input    map[string]any
	Output   string
	ExitCode *int
	Title    string
}

// Totals accumulates token usage across steps.
type Totals struct {
	Input      int64
	Output     int64
	Reasoning  int64
	CacheRead  int64
	CacheWrite int64
}

// SessionError is one recorded session error event.
type SessionError struct {
	Name    string
	Message string
}

// Result is the reconstructed outcome of one CLI run.
type Result struct {
	SessionID      string
	Texts          []string
	Reasonings     []string
	Tools          []ToolUse
	Steps          int
	TerminalReason string
	Tokens         Totals
	Cost           float64
	Errors         []SessionError
	MalformedLines int
	UnknownTypes   map[string]int
	BytesRead      int64
}

// Text joins the model text chunks in stream order.
func (r Result) Text() string {
	out := ""
	for _, t := range r.Texts {
		out += t
	}
	return out
}
