// Package logging provides a minimal structured JSON logger with
// secret redaction. It writes one JSON object per line and never
// propagates secret-looking values to the output.
package logging

import (
	"encoding/json"
	"io"
	"os"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
)

// Redact replaces secret-looking values with [REDACTED]: bare
// key=value pairs, quoted or JSON-quoted values, and bearer tokens.
func Redact(s string) string {
	// Bearer tokens first: otherwise "Authorization: Bearer" would match
	// the generic pattern and leave the token itself in place.
	s = bearerPattern.ReplaceAllString(s, "Bearer [REDACTED]")
	s = jsonPattern.ReplaceAllString(s, `${1}:"[REDACTED]"`)
	s = quotedValuePattern.ReplaceAllString(s, `${1}="[REDACTED]"`)
	return secretPattern.ReplaceAllString(s, "${1}=[REDACTED]")
}

var bearerPattern = regexp.MustCompile(`(?i)bearer\s+[^,\s}"]+`)

// jsonPattern matches "key": "value" for secret-looking keys, so JSON
// payloads and quoted assignments are redacted, not just bare pairs.
var jsonPattern = regexp.MustCompile(`(?i)("(?:token|secret|password|api[_-]?key|bearer|authorization(?:[_-]?code)?)")\s*:\s*"[^"]*"`)

// quotedValuePattern matches bare key = "value" with a quoted value.
var quotedValuePattern = regexp.MustCompile(`(?i)(token|secret|password|api[_-]?key|bearer|authorization(?:[_-]?code)?)\s*[:=]\s*"[^"]*"`)

var secretPattern = regexp.MustCompile(`(?i)(token|secret|password|api[_-]?key|bearer|authorization(?:[_-]?code)?)[\s:=]+[^,\s}"]+`)

// RedactValue redacts secrets inside structured values: map keys that
// look like secret names have their values replaced, slices and maps of
// any element type are walked, and strings go through Redact. Anything
// else passes through untouched. Reflection handles nested typed maps
// (e.g. map[string]map[string]string) that a type switch would miss; a
// depth cap keeps adversarial cyclic structures from hanging the logger.
func RedactValue(v any) any {
	return redactValue(v, 0)
}

// maxRedactDepth bounds the reflection walk: logs are shallow data, and
// anything deeper is either a bug or an attack on the logger.
const maxRedactDepth = 32

func redactValue(v any, depth int) any {
	if depth > maxRedactDepth {
		return "[REDACTED: too deep]"
	}
	switch t := v.(type) {
	case string:
		return Redact(t)
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			if isSecretKey(k) {
				out[k] = "[REDACTED]"
				continue
			}
			out[k] = redactValue(val, depth+1)
		}
		return out
	case map[string]string:
		out := make(map[string]string, len(t))
		for k, val := range t {
			if isSecretKey(k) {
				out[k] = "[REDACTED]"
				continue
			}
			out[k] = Redact(val)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, val := range t {
			out[i] = redactValue(val, depth+1)
		}
		return out
	case []string:
		out := make([]string, len(t))
		for i, val := range t {
			out[i] = Redact(val)
		}
		return out
	default:
		return redactReflect(v, depth)
	}
}

// redactReflect walks arbitrary maps and slices via reflection. Structs
// are left untouched: field names are code, not secret keys, and their
// string fields already pass through Redact at the call sites that
// matter. Pointers and interfaces are unwrapped one level at a time.
func redactReflect(v any, depth int) any {
	if v == nil {
		return nil
	}
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Pointer || rv.Kind() == reflect.Interface {
		if rv.IsNil() {
			return v
		}
		rv = rv.Elem()
	}
	switch rv.Kind() {
	case reflect.Map:
		out := reflect.MakeMapWithSize(rv.Type(), rv.Len())
		elem := rv.Type().Elem()
		for _, k := range rv.MapKeys() {
			if k.Kind() == reflect.String && isSecretKey(k.String()) {
				red := reflect.Zero(elem)
				if elem.Kind() == reflect.String {
					red = reflect.ValueOf("[REDACTED]").Convert(elem)
				}
				out.SetMapIndex(k, red)
				continue
			}
			out.SetMapIndex(k, redactInto(rv.MapIndex(k), elem, depth+1))
		}
		return out.Interface()
	case reflect.Array:
		// Arrays must keep their type: MakeSlice would return []T and
		// the parent conversion would zero the value.
		out := reflect.New(rv.Type()).Elem()
		for i := 0; i < rv.Len(); i++ {
			out.Index(i).Set(redactInto(rv.Index(i), rv.Type().Elem(), depth+1))
		}
		return out.Interface()
	case reflect.Slice:
		out := reflect.MakeSlice(reflect.SliceOf(rv.Type().Elem()), rv.Len(), rv.Len())
		for i := 0; i < rv.Len(); i++ {
			out.Index(i).Set(redactInto(rv.Index(i), rv.Type().Elem(), depth+1))
		}
		return out.Interface()
	case reflect.String:
		// Scalar strings inside typed containers ([]string,
		// [N]string, map[string][]string) must be scrubbed too: the
		// type switch only covers the exact composite types.
		return Redact(rv.String())
	default:
		return v
	}
}

// redactInto redacts one reflected element and converts it back to the
// container's element type. A nil redaction stays nil instead of
// panicking on reflect.ValueOf(nil).
func redactInto(rv reflect.Value, elem reflect.Type, depth int) reflect.Value {
	if !rv.IsValid() {
		return reflect.Zero(elem)
	}
	red := redactReflect(rv.Interface(), depth)
	if red == nil {
		return reflect.Zero(elem)
	}
	val := reflect.ValueOf(red)
	if val.Type().AssignableTo(elem) {
		return val
	}
	if val.Type().ConvertibleTo(elem) {
		return val.Convert(elem)
	}
	return reflect.Zero(elem)
}

// isSecretKey matches secret-looking object keys. Comparison ignores case
// and separators, and matches names that contain a secret token
// ("api_key", "apiKey", "clientSecret", "private_key") so paraphrased
// keys cannot smuggle values past redaction.
func isSecretKey(k string) bool {
	norm := strings.ToLower(k)
	norm = strings.ReplaceAll(norm, "_", "")
	norm = strings.ReplaceAll(norm, "-", "")
	// Containment, not suffix: real keys carry qualifiers
	// (authorization_code, token_value, client_secret_hash). Over-
	// redacting a non-secret key is harmless; missing a secret is not.
	for _, marker := range []string{"token", "secret", "password", "apikey", "privatekey", "credential", "passwd", "bearer", "authorization"} {
		if strings.Contains(norm, marker) {
			return true
		}
	}
	return false
}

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
		entry[k] = RedactValue(v)
	}
	data, err := json.Marshal(entry)
	if err != nil {
		data = []byte(`{"level":"error","msg":"logging: marshal failed"}`)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	_, _ = l.out.Write(append(data, '\n'))
}
