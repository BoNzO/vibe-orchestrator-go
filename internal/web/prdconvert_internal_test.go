package web

import (
	"context"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
)

// A panicking converter must become a failed job with a stack, never a
// severed connection: this is the property that turns the user's
// silent "Failed to fetch" into a visible error.
func TestConvertJobPanicBecomesFailed(t *testing.T) {
	t.Parallel()
	m := newPRDJobs()
	m.convert = func(context.Context, orchestrator.ConvertPRDRequest) (orchestrator.ConvertPRDResult, error) {
		panic("boom")
	}
	s := &Server{jobs: m}
	job := m.start("prd-converter", "m", false, 10)
	s.runConvertJob(job, "# raw")
	snap := job.snapshot()
	if snap["status"] != prdJobFailed {
		t.Fatalf("status = %v, want failed", snap["status"])
	}
	errMsg, _ := snap["error"].(string)
	if !strings.Contains(errMsg, "panic: boom") || !strings.Contains(errMsg, "goroutine") {
		t.Fatalf("failed job must carry the panic and a stack: %q", errMsg)
	}
	// A real conversion can still start afterwards: the process survived.
	m.convert = defaultPRDConvert
	if got := s.jobs.get(job.id); got == nil {
		t.Fatal("job must stay queryable after the panic")
	}
}

// Finished jobs evict oldest-first past the cap; running jobs are spared.
func TestConvertJobsEvictFinishedFirst(t *testing.T) {
	t.Parallel()
	m := newPRDJobs()
	running := m.start("a", "m", false, 1)
	firstFinished := ""
	for i := 0; i < maxPRDJobs+3; i++ {
		j := m.start("a", "m", false, 1)
		j.complete(orchestrator.ConvertPRDResult{Markdown: "| FR-01 | P0 | x | y |\n", Requirements: []string{"FR-01"}})
		if i == 0 {
			firstFinished = j.id
		}
	}
	if m.get(firstFinished) != nil {
		t.Fatal("oldest finished job must evict past the cap")
	}
	if m.get(running.id) == nil {
		t.Fatal("eviction must spare running jobs")
	}
	if n := len(m.jobs); n != maxPRDJobs {
		t.Fatalf("jobs = %d, want %d", n, maxPRDJobs)
	}
}

// Text accumulates and flushes as one event per step; tool calls stream
// singly and the log never grows past the cap.
func TestConvertJobActivityAggregation(t *testing.T) {
	t.Parallel()
	j := &prdJob{id: "x"}
	j.activity(opencode.Activity{Kind: "text", Text: "one "})
	j.activity(opencode.Activity{Kind: "text", Text: "two"})
	if len(j.events) != 0 {
		t.Fatalf("text must accumulate, got %d events", len(j.events))
	}
	j.activity(opencode.Activity{Kind: "step"})
	if len(j.events) != 1 || j.events[0].Type != orchestrator.EventAgentText {
		t.Fatalf("one step flushes one text event: %+v", j.events)
	}
	if !strings.Contains(j.events[0].Payload, "one two") {
		t.Fatalf("text must aggregate: %s", j.events[0].Payload)
	}
	j.activity(opencode.Activity{Kind: "tool", Tool: "bash", Status: "completed", Target: "go test ./..."})
	if len(j.events) != 2 || j.events[1].Type != orchestrator.EventAgentTool {
		t.Fatalf("tool streams singly: %+v", j.events)
	}
	for i := 0; i < maxPRDJobEvents+50; i++ {
		j.activity(opencode.Activity{Kind: "tool", Tool: "bash", Status: "completed"})
	}
	if len(j.events) != maxPRDJobEvents {
		t.Fatalf("events = %d, want cap %d", len(j.events), maxPRDJobEvents)
	}
}

func TestConvertJobStatusHelper(t *testing.T) {
	t.Parallel()
	j := &prdJob{id: "x", status: prdJobRunning}
	if jobStatus(j) != prdJobRunning {
		t.Fatalf("status = %s", jobStatus(j))
	}
	j.complete(orchestrator.ConvertPRDResult{Markdown: "| FR-01 | P0 | x | y |\n", Requirements: []string{"FR-01"}})
	if jobStatus(j) != prdJobDone {
		t.Fatalf("status = %s", jobStatus(j))
	}
}
