package logging_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
	"github.com/BoNzO/vibe-boilerplate-go/internal/logging"
)

func TestRedactSecrets(t *testing.T) {
	t.Parallel()
	for _, in := range []string{
		"token=abc123 failed",
		"password: hunter2 rejected",
		"api_key xyz denied",
		"Authorization: Bearer seekrit",
		"OPENCODE_API_KEY=abc",
	} {
		got := logging.Redact(in)
		if strings.Contains(got, "abc123") || strings.Contains(got, "hunter2") ||
			strings.Contains(got, "xyz") || strings.Contains(got, "seekrit") ||
			strings.Contains(got, "abc") {
			t.Fatalf("secret leaked in %q", got)
		}
		if !strings.Contains(got, "[REDACTED]") {
			t.Fatalf("no redaction marker in %q", got)
		}
	}
}

func TestLoggerJSONAndCorrelation(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	fixed := time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)
	log := logging.New(&buf, clock.Fixed{T: fixed}).WithCorrelation("corr-1")
	log.Info("token=abc123 hello", map[string]any{"detail": "password: x"})

	var entry map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &entry); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, buf.String())
	}
	if entry["correlation_id"] != "corr-1" {
		t.Fatalf("missing correlation: %v", entry)
	}
	out := buf.String()
	if strings.Contains(out, "abc123") || strings.Contains(out, "password: x") {
		t.Fatalf("secret leaked: %s", out)
	}
}
