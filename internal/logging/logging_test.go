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
		`token: "quoted-secret" here`,
		`{"api_key":"json-secret","ok":true}`,
		`{"Password":"caps-secret"}`,
		"OPENCODE_API_KEY=abc",
	} {
		got := logging.Redact(in)
		for _, leak := range []string{"abc123", "hunter2", "seekrit", "quoted-secret", "json-secret", "caps-secret", "abc"} {
			if strings.Contains(got, leak) {
				t.Fatalf("secret leaked in %q", got)
			}
		}
		if !strings.Contains(got, "[REDACTED]") {
			t.Fatalf("no redaction marker in %q", got)
		}
	}
}

func TestRedactValueNested(t *testing.T) {
	t.Parallel()
	in := map[string]any{
		"apiKey":  "shhh",
		"nested":  map[string]any{"password": "shhh", "safe": "visible"},
		"list":    []any{"token=shhh", "visible"},
		"message": `{"secret":"shhh"}`,
		"count":   3,
	}
	got, ok := logging.RedactValue(in).(map[string]any)
	if !ok {
		t.Fatalf("wrong type %T", logging.RedactValue(in))
	}
	if got["apiKey"] != "[REDACTED]" {
		t.Fatalf("top key: %v", got)
	}
	nested := got["nested"].(map[string]any)
	if nested["password"] != "[REDACTED]" || nested["safe"] != "visible" {
		t.Fatalf("nested: %v", nested)
	}
	list := got["list"].([]any)
	if list[0] != "token=[REDACTED]" || list[1] != "visible" {
		t.Fatalf("list: %v", list)
	}
	if got["message"] != `{"secret":"[REDACTED]"}` {
		t.Fatalf("message: %v", got["message"])
	}
	if got["count"] != 3 {
		t.Fatalf("count: %v", got["count"])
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

func TestRedactValueTyped(t *testing.T) {
	t.Parallel()
	in := map[string]string{"clientSecret": "shhh", "name": "visible"}
	got, ok := logging.RedactValue(in).(map[string]string)
	if !ok {
		t.Fatalf("wrong type %T", got)
	}
	if got["clientSecret"] != "[REDACTED]" || got["name"] != "visible" {
		t.Fatalf("typed map: %v", got)
	}
	inList := []string{"password=shhh", "visible"}
	gotList, ok := logging.RedactValue(inList).([]string)
	if !ok || gotList[0] != "password=[REDACTED]" || gotList[1] != "visible" {
		t.Fatalf("typed slice: %v", gotList)
	}
	if v := logging.RedactValue(map[string]any{"privateKey": "shhh"}).(map[string]any)["privateKey"]; v != "[REDACTED]" {
		t.Fatalf("suffix key missed: %v", v)
	}
}
