package opencode_test

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
)

const sessionFixture = `{"type":"step_start","timestamp":1767036059338,"sessionID":"ses_test1","part":{"id":"prt_1","sessionID":"ses_test1","messageID":"msg_1","type":"step-start","snapshot":"abc"}}
{"type":"tool_use","timestamp":1767036061199,"sessionID":"ses_test1","part":{"id":"prt_2","sessionID":"ses_test1","messageID":"msg_1","type":"tool","callID":"call_1","tool":"bash","state":{"status":"completed","input":{"command":"go test ./..."},"output":"ok\n","title":"Run tests","metadata":{"exit":0},"time":{"start":1,"end":2}}}}
{"type":"text","timestamp":1767036064268,"sessionID":"ses_test1","part":{"id":"prt_3","sessionID":"ses_test1","messageID":"msg_2","type":"text","text":"{\"schema_version\": 1}"}}
{"type":"step_finish","timestamp":1767036064273,"sessionID":"ses_test1","part":{"id":"prt_4","sessionID":"ses_test1","messageID":"msg_2","type":"step-finish","reason":"stop","snapshot":"def","cost":0.001,"tokens":{"input":671,"output":8,"reasoning":0,"cache":{"read":10,"write":0}}}}
`

func TestParseStreamSuccess(t *testing.T) {
	t.Parallel()
	res, err := opencode.ParseStream(strings.NewReader(sessionFixture), 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.SessionID != "ses_test1" {
		t.Fatalf("session: %q", res.SessionID)
	}
	if res.Text() != `{"schema_version": 1}` {
		t.Fatalf("text: %q", res.Text())
	}
	if len(res.Tools) != 1 || res.Tools[0].Tool != "bash" || res.Tools[0].Status != "completed" {
		t.Fatalf("tools: %+v", res.Tools)
	}
	if res.Tools[0].ExitCode == nil || *res.Tools[0].ExitCode != 0 {
		t.Fatalf("exit code: %+v", res.Tools[0])
	}
	if res.Steps != 1 || res.TerminalReason != "stop" {
		t.Fatalf("steps: %+v", res)
	}
	if res.Tokens.Input != 671 || res.Tokens.CacheRead != 10 || res.Cost != 0.001 {
		t.Fatalf("tokens: %+v cost=%v", res.Tokens, res.Cost)
	}
}

func TestParseStreamToleratesGarbage(t *testing.T) {
	t.Parallel()
	stream := "not json at all\n\n" + sessionFixture + "{\"type\":\"future_kind\",\"sessionID\":\"ses_test1\"}\n"
	res, err := opencode.ParseStream(strings.NewReader(stream), 0)
	if err != nil {
		t.Fatal(err)
	}
	if res.MalformedLines != 1 {
		t.Fatalf("malformed: %d", res.MalformedLines)
	}
	if res.UnknownTypes["future_kind"] != 1 {
		t.Fatalf("unknown: %v", res.UnknownTypes)
	}
	if res.SessionID != "ses_test1" {
		t.Fatalf("session lost: %+v", res)
	}
}

func TestParseStreamRejectsIncomplete(t *testing.T) {
	t.Parallel()
	// Text without a terminal step is never success.
	if _, err := opencode.ParseStream(strings.NewReader(
		`{"type":"text","sessionID":"ses_x","part":{"type":"text","text":"done"}}`+"\n"), 0); err == nil {
		t.Fatal("expected rejection of unterminated stream")
	}
	// Non-stop terminal reason is never success.
	toolCalls := strings.Replace(sessionFixture, `"reason":"stop"`, `"reason":"tool-calls"`, 1)
	if _, err := opencode.ParseStream(strings.NewReader(toolCalls), 0); err == nil {
		t.Fatal("expected rejection of tool-calls terminal")
	}
	// Error events fail the run.
	errStream := `{"type":"step_start","sessionID":"ses_e","part":{"type":"step-start"}}` + "\n" +
		`{"type":"error","sessionID":"ses_e","error":{"name":"ProviderError","data":{"message":"no auth"}}}` + "\n" +
		`{"type":"step_finish","sessionID":"ses_e","part":{"type":"step-finish","reason":"stop"}}` + "\n"
	res, err := opencode.ParseStream(strings.NewReader(errStream), 0)
	if err == nil {
		t.Fatal("expected session error")
	}
	if len(res.Errors) != 1 || res.Errors[0].Name != "ProviderError" {
		t.Fatalf("errors: %+v", res.Errors)
	}
	if res.Errors[0].Message != "no auth" {
		t.Fatalf("nested data.message lost: %+v", res.Errors[0])
	}
}

func TestParseStreamRejectsMalformedError(t *testing.T) {
	t.Parallel()
	// A malformed error event must fail closed, even with a later stop.
	stream := `{"type":"step_start","sessionID":"ses_x","part":{"type":"step-start"}}` + "\n" +
		`{"type":"error","sessionID":"ses_x","error":"boom"}` + "\n" +
		`{"type":"step_finish","sessionID":"ses_x","part":{"type":"step-finish","reason":"stop"}}` + "\n"
	res, err := opencode.ParseStream(strings.NewReader(stream), 0)
	if err == nil {
		t.Fatal("expected malformed error event to fail the run")
	}
	if len(res.Errors) != 1 {
		t.Fatalf("errors: %+v", res.Errors)
	}
}

func TestParseStreamOutputCap(t *testing.T) {
	t.Parallel()
	if _, err := opencode.ParseStream(strings.NewReader(sessionFixture), 10); err != opencode.ErrOutputCap {
		t.Fatalf("expected output cap, got %v", err)
	}
}
