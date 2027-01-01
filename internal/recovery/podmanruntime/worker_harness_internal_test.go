package podmanruntime

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
)

// I111: the OpenCode tail is byte-identical to the historical argv, and
// FreeHand can only speak to the governed relay with the token by env name.
func TestWorkerTailKeepsOpenCodeAndConstrainsFreeHand(t *testing.T) {
	cfg := opencode.RunConfig{Agent: "build", Model: "vibe-gateway/deepseek-v4.1-flash", Message: "do it"}
	tail, err := WorkerTail(HarnessOpenCode, cfg, "relay", "VIBE_RELAY_TOKEN")
	if err != nil {
		t.Fatal(err)
	}
	want := "--pure run --format json --agent build --model vibe-gateway/deepseek-v4.1-flash --variant low --dir /workspace --title vibe -- do it"
	if got := strings.Join(tail, " "); got != want {
		t.Fatalf("opencode tail changed:\n got %q\nwant %q", got, want)
	}
	claudeTail, err := WorkerTail(HarnessOpenCode, opencode.RunConfig{Agent: "build", Model: "vibe-gateway/claude-haiku-5-5", Message: "do it"}, "relay", "")
	if err != nil || strings.Contains(strings.Join(claudeTail, " "), "--variant") {
		t.Fatalf("non-deepseek model got reasoning variant: %v %v", claudeTail, err)
	}
	fh, err := WorkerTail(HarnessFreeHand, cfg, "relay", "VIBE_RELAY_TOKEN")
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(fh, " ")
	for _, want := range []string{"-p do it", "--json", "--provider openai-chat", "--api-base http://relay:8080/openai/v1", "--api-key-env VIBE_RELAY_TOKEN", "--model deepseek-v4.1-flash"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("freehand tail missing %q: %v", want, fh)
		}
	}
	if strings.Contains(joined, "sk-") {
		t.Fatal("credential leaked into argv")
	}
	if _, err := WorkerTail(HarnessFreeHand, cfg, "", ""); err == nil {
		t.Fatal("freehand without relay/token env accepted")
	}
}

// I111: the env file carries the token for FreeHand and the OpenCode
// config for the default engine; the worker stream parses per engine.
func TestWorkerEnvAndStreamStayPerHarness(t *testing.T) {
	env, err := WorkerEnvFile(HarnessFreeHand, "intent", "m", "relay", "tok", "")
	if err != nil || env != "VIBE_RELAY_TOKEN=tok\n" {
		t.Fatalf("freehand env: %q %v", env, err)
	}
	oc, err := WorkerEnvFile(HarnessOpenCode, "intent", "vibe-gateway/deepseek-v4.1-flash", "relay", "tok", "allow")
	if err != nil || !strings.Contains(oc, "OPENCODE_CONFIG_CONTENT=") {
		t.Fatalf("opencode env: %q %v", oc, err)
	}
	fhRaw := `{"type":"session","schema":1,"id":"fh-1"}` + "\n" +
		`{"type":"text","text":"hello"}` + "\n" +
		`{"type":"result","status":"ok"}` + "\n"
	res, err := ParseWorkerStream(HarnessFreeHand, []byte(fhRaw), 1<<20)
	if err != nil || res.SessionID != "fh-1" || res.Text() != "hello" || res.TerminalReason != "stop" {
		t.Fatalf("freehand parse: %+v %v", res, err)
	}
}

// I111: an image from the wrong engine is refused before any container work.
func TestRemoteConstructorsRefuseWrongImage(t *testing.T) {
	if err := validateM2HarnessImage(HarnessFreeHand, OpenCodeM2ImageID); err == nil {
		t.Fatal("freehand accepted the OpenCode image")
	}
	if err := validateM2HarnessImage(HarnessOpenCode, FreeHandWorkerImageID); err == nil {
		t.Fatal("opencode accepted the FreeHand image")
	}
	if err := validateM2HarnessImage(HarnessFreeHand, FreeHandWorkerImageID); err != nil {
		t.Fatal(err)
	}
	if err := validateM2HarnessImage(HarnessOpenCode, OpenCodeM2ImageID); err != nil {
		t.Fatal(err)
	}
}
