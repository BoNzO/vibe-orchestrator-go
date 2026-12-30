package opencode_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
)

func reviewStreamLines(t *testing.T, events ...string) opencode.Result {
	t.Helper()
	r, err := opencode.ParseStream(strings.NewReader(strings.Join(events, "\n")+"\n"), 1<<20)
	if err != nil {
		t.Fatalf("parse stream: %v", err)
	}
	return r
}

func textEvent(s string) string {
	raw, _ := json.Marshal(s)
	return `{"type":"text","part":{"text":` + string(raw) + "}}"
}

func TestReviewTerminalStepWithToolExamples(t *testing.T) {
	r := reviewStreamLines(t,
		`{"type":"step_start"}`,
		textEvent(`example {"task_id":"other","verdict":"REWORK"}`),
		`{"type":"step_finish","part":{"reason":"tool-calls"}}`,
		`{"type":"step_start"}`,
		textEvent(`{"schema_version":1,"task_id":"t1",`),
		textEvent(`"verdict":"APPROVE","findings":[],"requirement_evidence":{},"rationale":"ok"}`),
		`{"type":"step_finish","part":{"reason":"stop"}}`,
	)
	got, err := r.ReviewText()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got, `{"schema_version":1`) || strings.Contains(got, "REWORK") {
		t.Fatalf("ReviewText leaked tool step or missed final step: %q", got)
	}
	if !strings.Contains(r.Text(), "REWORK") {
		t.Fatal("full transcript must retain tool-step commentary")
	}
}

func TestReviewRejectsAfterTerminalStop(t *testing.T) {
	r, err := opencode.ParseStream(strings.NewReader(strings.Join([]string{
		`{"type":"step_start"}`,
		textEvent(`{"schema_version":1,"task_id":"t1","verdict":"APPROVE","findings":[],"requirement_evidence":{},"rationale":"ok"}`),
		`{"type":"step_finish","part":{"reason":"stop"}}`,
		textEvent(" trailing approval"),
	}, "\n")+"\n"), 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.ReviewText(); err == nil {
		t.Fatal("significative text after terminal stop must be rejected")
	}
}
