package orchestrator

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func activityTestDB(t *testing.T) *storage.DB {
	t.Helper()
	db, err := storage.Open(t.TempDir()+"/state.db",
		clock.Fixed{T: time.Date(2026, 11, 19, 12, 0, 0, 0, time.UTC)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestActivityWriterRedactsAndTruncates(t *testing.T) {
	t.Parallel()
	db := activityTestDB(t)
	w := newActivityWriter(db, "run-1", "t1", "corr-1")
	w.hook(opencode.Activity{Kind: "tool", Tool: "bash", Status: "completed",
		Target: "go test ./...", Output: "Authorization: Bearer supersecret123", Error: ""})
	w.hook(opencode.Activity{Kind: "tool", Tool: "read", Status: "completed",
		Target: strings.Repeat("x", 1000), Output: "", Error: ""})
	w.finish()
	events, err := db.ListEvents(context.Background(), db, "run-1", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 tool events, got %d", len(events))
	}
	if strings.Contains(events[0].Payload, "supersecret123") {
		t.Fatalf("tool output must be redacted: %s", events[0].Payload)
	}
	if !strings.Contains(events[0].Payload, "[REDACTED]") {
		t.Fatalf("redaction marker missing: %s", events[0].Payload)
	}
	if len(events[1].Payload) > 700 {
		t.Fatalf("tool target must be truncated, got %d bytes", len(events[1].Payload))
	}
}

func TestActivityWriterEmitsValidJSON(t *testing.T) {
	t.Parallel()
	db := activityTestDB(t)
	w := newActivityWriter(db, "run-1", "", "corr-1")
	// Control characters (ANSI escapes, raw newlines) must not break
	// the JSON contract of payload_json.
	w.hook(opencode.Activity{Kind: "tool", Tool: "bash", Status: "completed", Target: "go test", Output: "ok\x1b[0m\nline2"})
	w.hook(opencode.Activity{Kind: "text", Text: "hello\x1b[31mworld"})
	w.hook(opencode.Activity{Kind: "step", Status: "stop"})
	w.finish()
	events, err := db.ListEvents(context.Background(), db, "run-1", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) == 0 {
		t.Fatal("expected activity events")
	}
	for _, e := range events {
		var v any
		if err := json.Unmarshal([]byte(e.Payload), &v); err != nil {
			t.Fatalf("event %s payload is not valid JSON: %v\n%s", e.Type, err, e.Payload)
		}
	}
}

func TestActivityWriterAggregatesTextPerStep(t *testing.T) {
	t.Parallel()
	db := activityTestDB(t)
	w := newActivityWriter(db, "run-1", "", "corr-1")
	w.hook(opencode.Activity{Kind: "text", Text: "first "})
	w.hook(opencode.Activity{Kind: "text", Text: "second"})
	w.hook(opencode.Activity{Kind: "step", Status: "stop"})
	w.hook(opencode.Activity{Kind: "text", Text: "third"})
	w.hook(opencode.Activity{Kind: "step", Status: "stop"})
	w.finish()
	events, err := db.ListEvents(context.Background(), db, "run-1", 10)
	if err != nil {
		t.Fatal(err)
	}
	var texts []string
	for _, e := range events {
		if e.Type == EventAgentText {
			texts = append(texts, e.Payload)
		}
	}
	if len(texts) != 2 {
		t.Fatalf("expected one text event per step, got %d", len(texts))
	}
	if !strings.Contains(texts[0], "first second") || !strings.Contains(texts[1], "third") {
		t.Fatalf("text must aggregate per step: %q", texts)
	}
}

func TestActivityWriterKeepsStepOrder(t *testing.T) {
	t.Parallel()
	db := activityTestDB(t)
	w := newActivityWriter(db, "run-1", "", "corr-1")
	w.hook(opencode.Activity{Kind: "tool", Tool: "read", Status: "completed", Target: "a.md"})
	w.hook(opencode.Activity{Kind: "text", Text: "reading done"})
	w.hook(opencode.Activity{Kind: "tool", Tool: "edit", Status: "completed", Target: "b.md"})
	w.hook(opencode.Activity{Kind: "step", Status: "stop"})
	w.finish()
	events, err := db.ListEvents(context.Background(), db, "run-1", 10)
	if err != nil {
		t.Fatal(err)
	}
	var kinds []string
	for _, e := range events {
		kinds = append(kinds, e.Type)
	}
	want := []string{"agent.tool", "agent.text", "agent.tool"}
	if len(kinds) != len(want) {
		t.Fatalf("expected %v, got %v", want, kinds)
	}
	for i := range want {
		if kinds[i] != want[i] {
			t.Fatalf("expected %v, got %v", want, kinds)
		}
	}
}

func TestActivityWriterCapsEvents(t *testing.T) {
	t.Parallel()
	db := activityTestDB(t)
	w := newActivityWriter(db, "run-1", "", "corr-1")
	for i := 0; i < maxActivityEvents+50; i++ {
		w.hook(opencode.Activity{Kind: "tool", Tool: "bash", Status: "completed", Target: "x"})
	}
	w.finish()
	events, err := db.ListEvents(context.Background(), db, "run-1", maxActivityEvents+10)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != maxActivityEvents+1 {
		t.Fatalf("expected %d events plus one truncation marker, got %d", maxActivityEvents, len(events))
	}
	last := events[len(events)-1]
	if last.Type != EventAgentTruncated || !strings.Contains(last.Payload, `"dropped":50`) {
		t.Fatalf("truncation marker must report the dropped count: %+v", last)
	}
}
