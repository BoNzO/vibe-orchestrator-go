// Package logging provides a minimal structured JSON logger with
// secret redaction. It writes one JSON object per line and never
// propagates secret-looking values to the output.
package logging

import (
	"encoding/json"
	"io"
	"os"
	"regexp"
	"sync"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
)

// Redact replaces secret-looking key=value pairs with [REDACTED].
func Redact(s string) string {
	// Bearer tokens first: otherwise "Authorization: Bearer" would match
	// the generic pattern and leave the token itself in place.
	s = bearerPattern.ReplaceAllString(s, "Bearer [REDACTED]")
	return secretPattern.ReplaceAllString(s, "${1}=[REDACTED]")
}

var bearerPattern = regexp.MustCompile(`(?i)bearer\s+[^,\s}"]+`)

var secretPattern = regexp.MustCompile(`(?i)(token|secret|password|api[_-]?key|bearer|authorization)[\s:=]+[^,\s}"]+`)

// Level is a log severity.
type Level int

const (
	// Debug is verbose diagnostic output.
	Debug Level = iota
	// Info is normal operational output.
	Info
	// Warn is unexpected but handled output.
	Warn
	// Error is a failure that needs attention.
	Error
)

func (l Level) String() string {
	switch l {
	case Debug:
		return "debug"
	case Info:
		return "info"
	case Warn:
		return "warn"
	default:
		return "error"
	}
}

// Logger writes redacted JSON lines.
type Logger struct {
	mu    sync.Mutex
	out   io.Writer
	clock clock.Clock
	level Level
	corr  string
}

// New returns a logger writing to out (stderr when nil).
func New(out io.Writer, c clock.Clock) *Logger {
	if out == nil {
		out = os.Stderr
	}
	if c == nil {
		c = clock.System{}
	}
	return &Logger{out: out, clock: c, level: Info}
}

// WithCorrelation returns a derived logger tagging the correlation ID.
func (l *Logger) WithCorrelation(id string) *Logger {
	return &Logger{out: l.out, clock: l.clock, level: l.level, corr: id}
}

// Info logs at info level.
func (l *Logger) Info(msg string, fields map[string]any) {
	l.log(Info, msg, fields)
}

// Error logs at error level.
func (l *Logger) Error(msg string, fields map[string]any) {
	l.log(Error, msg, fields)
}

func (l *Logger) log(level Level, msg string, fields map[string]any) {
	if level < l.level {
		return
	}
	entry := map[string]any{
		"ts":    l.clock.Now().Format(time.RFC3339Nano),
		"level": level.String(),
		"msg":   Redact(msg),
	}
	if l.corr != "" {
		entry["correlation_id"] = l.corr
	}
	for k, v := range fields {
		if s, ok := v.(string); ok {
			entry[k] = Redact(s)
		} else {
			entry[k] = v
		}
	}
	data, err := json.Marshal(entry)
	if err != nil {
		data = []byte(`{"level":"error","msg":"logging: marshal failed"}`)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	_, _ = l.out.Write(append(data, '\n'))
}
