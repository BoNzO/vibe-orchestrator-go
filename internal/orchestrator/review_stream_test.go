package orchestrator_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
)

func reviewStream(t *testing.T, parts ...string) opencode.Outcome {
	t.Helper()
	var b strings.Builder
	b.WriteString("{\"type\":\"step_start\"}\n")
	text := func(s string) {
		raw, _ := json.Marshal(s)
		b.WriteString(`{"type":"text","part":{"text":` + string(raw) + "}}\n")
	}
	text(`Checking an example: {"id":"example"}`)
	b.WriteString(`{"type":"step_finish","part":{"reason":"tool-calls"}}
{"type":"step_start"}
`)
	for _, s := range parts {
		text(s)
	}
	b.WriteString(`{"type":"step_finish","part":{"reason":"stop"}}`)
	r, err := opencode.ParseStream(strings.NewReader(b.String()), 1<<20)
	if err != nil || !strings.Contains(r.Text(), "example") {
		t.Fatal("missing full transcript", err)
	}
	return opencode.Outcome{Result: r}
}

func TestReviewUsesTerminalStepOnly(t *testing.T) {
	db := plannerDB(t)
	work := initTaskRepo(t)
	setupReviewRun(t, db, work, "verifying")
	doc := persistedDocApprove
	good := reviewStream(t, "\x60\x60\x60json\n"+doc[:40], doc[40:]+"\n\x60\x60\x60")
	stub := &queueStub{outcomes: []opencode.Outcome{good, good}}
	res, err := orchestrator.RunTaskReviews(context.Background(), db, stub, reviewReq(t.TempDir(), work))
	if err != nil || res.Action != orchestrator.ReviewActionApprove || stub.calls != 2 || reviewCount(t, db) != 2 {
		t.Fatalf("%+v %v calls=%d", res, err, stub.calls)
	}
}

func TestReviewCorrectionBounded(t *testing.T) {
	for _, tc := range []struct {
		name          string
		replies       []string
		calls, stored int
		approved      bool
	}{
		{"contradictory", []string{persistedDocRework + persistedDocApprove, persistedDocApprove, persistedDocApprove}, 1, 0, false},
		{"ambiguous", []string{persistedDocApprove + persistedDocRework, persistedDocApprove + persistedDocApprove}, 1, 0, false},
		{"supervisor", []string{persistedDocApprove, "{", persistedDocApprove}, 3, 2, true},
		{"wrong-target", []string{strings.Replace(persistedDocApprove, "t1", "t2", 1)}, 1, 0, false},
		{"missing", []string{"", ""}, 2, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := plannerDB(t)
			work := initTaskRepo(t)
			setupReviewRun(t, db, work, "verifying")
			calls := 0
			stub := opencode.FuncRunner(func(_ context.Context, c opencode.RunConfig) (opencode.Outcome, error) {
				calls++
				if calls > len(tc.replies) {
					t.Fatal("unbounded retry")
				}
				correcting := strings.Contains(c.Message, "Format correction")
				if correcting != (calls == 2 && tc.name != "supervisor" || calls == 3 && tc.name == "supervisor") || strings.Contains(c.Message, "already judged") {
					t.Fatalf("incorrect correction on call %d", calls)
				}
				return reviewStream(t, tc.replies[calls-1]), nil
			})
			out, err := orchestrator.RunTaskReviews(context.Background(), db, stub, reviewReq(t.TempDir(), work))
			if err != nil || calls != tc.calls || reviewCount(t, db) != tc.stored || (out.Action == orchestrator.ReviewActionApprove) != tc.approved {
				t.Fatalf("%+v %v calls=%d", out, err, calls)
			}
		})
	}
}
