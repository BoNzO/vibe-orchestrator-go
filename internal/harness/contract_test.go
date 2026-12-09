package harness_test

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/harness"
)

const freehandStream = `{"type":"session","schema":1,"id":"fh-1","resumed":false}
{"type":"model_call","n":1}
{"type":"text","text":"working"}
{"type":"tool_start","tool":"bash"}
{"type":"tool_end","tool":"bash"}
{"type":"retry","reason":"rate_limit","attempt":1}
{"type":"text","text":"done"}
{"type":"result","status":"ok","usage":{"input_tokens":10,"output_tokens":5,"cost_usd":0.0}}
`

const opencodeStream = `{"type":"step_start","sessionID":"oc-1","part":{"type":"step-start"}}
{"type":"tool_use","sessionID":"oc-1","part":{"type":"tool","tool":"bash","state":{"status":"running"}}}
{"type":"tool_use","sessionID":"oc-1","part":{"type":"tool","tool":"bash","state":{"status":"completed"}}}
{"type":"text","sessionID":"oc-1","part":{"type":"text","text":"done"}}
{"type":"step_finish","sessionID":"oc-1","part":{"type":"step-finish","reason":"stop"}}
`

// I110: both engines normalise to one vocabulary; usage is a claim and
// retries stay countable; noise is ignored while JSON garbage is fatal.
func TestHarnessContractNormalisesBothEngines(t *testing.T) {
	t.Parallel()
	cases := map[harness.Source]struct {
		raw, session, terminal string
	}{
		harness.SourceFreeHand: {freehandStream, "fh-1", "ok"},
		harness.SourceOpenCode: {opencodeStream, "oc-1", "stop"},
	}
	for source, want := range cases {
		stream, err := harness.ParseStream(source, strings.NewReader("\x1b[93mnotice\x1b[0m\n"+want.raw))
		if err != nil {
			t.Fatalf("%s: %v", source, err)
		}
		if stream.SessionID != want.session || stream.UniqueSessions() != 1 {
			t.Fatalf("%s: session %q unique=%d", source, stream.SessionID, stream.UniqueSessions())
		}
		if stream.TerminalReason != want.terminal {
			t.Fatalf("%s: terminal %q", source, stream.TerminalReason)
		}
		if stream.IgnoredLines != 1 || stream.MalformedLines != 0 {
			t.Fatalf("%s: noise=%d malformed=%d", source, stream.IgnoredLines, stream.MalformedLines)
		}
		if len(stream.OpenToolCalls) != 0 {
			t.Fatalf("%s: unpaired tools %v", source, stream.OpenToolCalls)
		}
		texts := ""
		for _, e := range stream.Events {
			texts += e.Text
		}
		if !strings.Contains(texts, "done") {
			t.Fatalf("%s: text lost: %q", source, texts)
		}
	}
	fh, err := harness.ParseStream(harness.SourceFreeHand, strings.NewReader(freehandStream))
	if err != nil {
		t.Fatal(err)
	}
	if fh.RetryCount != 1 {
		t.Fatalf("retries not counted: %d", fh.RetryCount)
	}
	if fh.ResultStatus != "ok" {
		t.Fatalf("result status: %q", fh.ResultStatus)
	}
}

// I110: a JSON-shaped line that fails to decode is never silent.
func TestHarnessContractMalformedJSONFailsClosed(t *testing.T) {
	t.Parallel()
	stream, err := harness.ParseStream(harness.SourceFreeHand, strings.NewReader(freehandStream+`{"type":"text"`+"\n"))
	if err != nil {
		t.Fatal(err)
	}
	if stream.MalformedLines != 1 {
		t.Fatalf("malformed=%d", stream.MalformedLines)
	}
}

// I110: one attempt is one session.
func TestHarnessContractRejectsMultipleSessions(t *testing.T) {
	t.Parallel()
	two := freehandStream + `{"type":"session","schema":1,"id":"fh-2"}` + "\n"
	stream, err := harness.ParseStream(harness.SourceFreeHand, strings.NewReader(two))
	if err != nil {
		t.Fatal(err)
	}
	if stream.UniqueSessions() != 2 {
		t.Fatalf("unique sessions=%d", stream.UniqueSessions())
	}
}

// I110: exit taxonomy 0/1/2/130; anything else is a failure.
func TestHarnessContractExitTaxonomy(t *testing.T) {
	t.Parallel()
	for code, want := range map[int]harness.ExitClass{
		0: harness.ExitOK, 1: harness.ExitFailed, 2: harness.ExitStart, 130: harness.ExitInterrupt, 7: harness.ExitFailed,
	} {
		if got := harness.ClassifyExit(code); got != want {
			t.Fatalf("exit %d = %q, want %q", code, got, want)
		}
	}
}
