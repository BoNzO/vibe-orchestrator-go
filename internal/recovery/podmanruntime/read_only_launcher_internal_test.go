package podmanruntime

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
)

func TestReadOnlyPermissionDeniesEdits(t *testing.T) {
	line, err := m2ConfigFor("intent-x", "vibe-fixture/coder", "vibe-m2-relay-x", "token", "deny")
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Permission map[string]string
	}
	if err := json.Unmarshal([]byte(strings.TrimSuffix(strings.TrimPrefix(line, "OPENCODE_CONFIG_CONTENT="), "\n")), &config); err != nil {
		t.Fatal(err)
	}
	if config.Permission["edit"] != "deny" || config.Permission["read"] != "allow" {
		t.Fatalf("permission=%v", config.Permission)
	}
	writer, err := m2Config("intent-y", "vibe-fixture/coder", "vibe-m2-relay-y", "token")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(writer, `"edit":"allow"`) {
		t.Fatal("writer profile no longer allows edits")
	}
}

func TestReadOnlyCreateArgsUsesReadOnlyBindAndRole(t *testing.T) {
	cfg := opencode.RunConfig{Agent: "plan", Model: "vibe-fixture/coder", Message: "plan it"}
	args := readOnlyCreateArgs(OpenCodeM2ImageID, "vibe-x", "/stage/x", "/canonical/x", "vibe-m2-net", "plan", time.Minute, "intent-x", "run-x", "/ws", cfg)
	joined := strings.Join(args, "\n")
	for _, want := range []string{"--volume=/stage/x:/workspace:ro", "--label=io.vibe.stage=/canonical/x", "--label=io.vibe.role=plan", "--network=vibe-m2-net", "--env-file=", "--agent\nplan"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %q in %v", want, args)
		}
	}
	if strings.Contains(joined, "/workspace:rw") {
		t.Fatal("read-only args request a writable bind")
	}
}

func TestReadOnlySandboxAttestsReadOnlyBind(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	l := &OfflineLauncher{runtime: nil, root: dir, image: OpenCodeM2ImageID}
	stub := p03aInspectStub(t, dir, p03aWorkerRecord(l.image, strings.Repeat("e", 64), filepath.Join(dir, "stage"), "vibe-m2-net", func(o map[string]any) {
		p03aLabels(o)["io.vibe.role"] = "plan"
		o["Mounts"].([]any)[0].(map[string]any)["RW"] = false
	}))
	r, err := New(stub, "", 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	l.runtime = r
	stage := filepath.Join(dir, "stage")
	if err := l.verifySandboxMode(context.Background(), strings.Repeat("e", 64), stage, stage, "vibe-m2-net", false, "plan"); err != nil {
		t.Fatalf("valid read-only sandbox rejected: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "inspect.json"), []byte(p03aWorkerRecord(l.image, strings.Repeat("e", 64), stage, "vibe-m2-net", func(o map[string]any) {
		p03aLabels(o)["io.vibe.role"] = "plan"
	})), 0600); err != nil {
		t.Fatal(err)
	}
	if err := l.verifySandboxMode(context.Background(), strings.Repeat("e", 64), stage, stage, "vibe-m2-net", false, "plan"); err == nil {
		t.Fatal("writable bind accepted for read-only profile")
	}
}

type allowEffects struct{}

func (allowEffects) ExpectEffect(context.Context, string, string, string, string) error { return nil }
func (allowEffects) ObserveEffect(context.Context, string, string, string, string) error {
	return nil
}
func (allowEffects) QuarantineEffect(context.Context, string, string) error { return nil }

// A valid invocation reaches the M2 preparation and fails closed when the
// runtime cannot attest the network and relay. This exercises the launch path
// without a live Podman.
func TestLaunchReadOnlyFailsClosedOnUntrustedRuntime(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "podman")
	script := `#!/bin/sh
d=$(dirname "$0")
[ "$1" = "--remote=false" ] && shift
case "$1 $2" in
  "network create") exit 0 ;;
  "network inspect") printf '[{"Name":"%s","ID":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","Driver":"bridge","Internal":true}]' "$3" ;;
  "create "*)
    if [ -f "$d/relay-created" ]; then cat "$d/workerid"
    else : > "$d/relay-created"; printf 'not-an-id'; fi ;;
  *) printf '[]' ;;
esac
`
	if err := os.WriteFile(bin, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	r, err := New(bin, "", 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()
	db, err := storage.Open(filepath.Join(dir, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	g, err := gateway.NewDurable(srv.URL, []byte("0123456789abcdef0123456789abcdef"), srv.Client().Transport, db)
	if err != nil {
		t.Fatal(err)
	}
	relay := filepath.Join(dir, "relay")
	elf := make([]byte, 20)
	copy(elf, []byte("\x7fELF"))
	elf[4], elf[5], elf[18] = 2, 1, 0xb7
	if err := os.WriteFile(relay, elf, 0500); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(elf)
	l := &OfflineLauncher{runtime: r.WithLedger(allowEffects{}), effects: allowEffects{}, root: dir, image: OpenCodeM2ImageID, m2: &m2Profile{gateway: g, port: 1234, relayBinary: relay, relayHash: hex.EncodeToString(sum[:])}}
	stage := filepath.Join(dir, "stage")
	if err := os.Mkdir(stage, 0700); err != nil {
		t.Fatal(err)
	}
	i := recovery.Intent{ID: "intent-ro", RunID: "run-ro", Workspace: "/ws"}
	if err := db.Transact(context.Background(), func(ctx context.Context, c storage.Conn) error {
		return db.CreateRun(ctx, c, i.RunID, "created", "hash", "prd.md")
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PrepareExecutionIntent(context.Background(), i.ID, i.RunID, i.Workspace); err != nil {
		t.Fatal(err)
	}
	if _, err := db.RecordIntentCheckpoint(context.Background(), i.ID, 1, "refs/vibe/checkpoints/ro", strings.Repeat("b", 40)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(context.Background(), i.ID, 2); err != nil {
		t.Fatal(err)
	}
	cfg := opencode.RunConfig{Agent: "plan", Model: "vibe-fixture/coder", Message: "plan", Timeout: 5 * time.Second, MaxOutputBytes: 1 << 20}
	if _, err := l.LaunchReadOnly(context.Background(), i, ReadOnlyPlanner, stage, cfg); err == nil {
		t.Fatal("untrusted relay identity accepted")
	}
}

// Happy path through the M2 relay with a stateful fake runtime: read-only
// bind, role label, grant revocation and captured stream.
func TestLaunchReadOnlyCompletesWithMockRelay(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, ".outputs"), 0700); err != nil {
		t.Fatal(err)
	}
	relayBin, relayHash := p03aRelayBinary(t, dir)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"x","choices":[{"message":{"content":"{}"}}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`))
	}))
	defer srv.Close()
	db, err := storage.Open(filepath.Join(dir, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	g, err := gateway.NewDurable(srv.URL, []byte("0123456789abcdef0123456789abcdef"), srv.Client().Transport, db)
	if err != nil {
		t.Fatal(err)
	}
	l := &OfflineLauncher{root: dir, image: OpenCodeM2ImageID, m2: &m2Profile{gateway: g, port: 1234, relayBinary: relayBin, relayHash: relayHash, mode: m2ModeMock}}
	i := recovery.Intent{ID: "intent-ro", RunID: "run-ro", Workspace: "/ws"}
	stage := filepath.Join(dir, "stage")
	if err := os.Mkdir(stage, 0700); err != nil {
		t.Fatal(err)
	}
	relayID := strings.Repeat("c", 64)
	workerID := strings.Repeat("d", 64)
	netName, _ := m2Names(i.ID)
	files := map[string]string{
		"relayid": relayID, "workerid": workerID,
		"relay.json": p03aRelayRecord(l, i, relayID, netName, relayBin, func(o map[string]any) {
			o["Pod"] = ""
			o["State"] = map[string]any{"Status": "running", "Pid": 1, "Running": true, "Paused": false, "Restarting": false}
		}),
		"worker-created.json": p03aWorkerRecord(l.image, workerID, stage, netName, func(o map[string]any) {
			o["Pod"] = ""
			p03aLabels(o)["io.vibe.stage"] = l.StagePath(i.ID)
			o["State"] = map[string]any{"Status": "created", "Pid": 0, "Running": false, "Paused": false, "Restarting": false}
			p03aCfg(o)["Env"] = []any{"HOME=/tmp", "XDG_CONFIG_HOME=/tmp/config", "XDG_DATA_HOME=/tmp/data", "XDG_CACHE_HOME=/tmp/cache", "OPENCODE_DISABLE_MODELS_FETCH=true", "OPENCODE_DISABLE_PROJECT_CONFIG=true"}
			p03aLabels(o)["io.vibe.role"] = "plan"
			o["Mounts"].([]any)[0].(map[string]any)["RW"] = false
		}),
		"worker-exited.json": p03aWorkerRecord(l.image, workerID, stage, netName, func(o map[string]any) {
			p03aLabels(o)["io.vibe.stage"] = l.StagePath(i.ID)
			o["Pod"] = ""
			o["State"] = map[string]any{"Status": "exited", "Pid": 0, "Running": false, "Paused": false, "Restarting": false}
			p03aCfg(o)["Env"] = []any{"HOME=/tmp", "XDG_CONFIG_HOME=/tmp/config", "XDG_DATA_HOME=/tmp/data", "XDG_CACHE_HOME=/tmp/cache", "OPENCODE_DISABLE_MODELS_FETCH=true", "OPENCODE_DISABLE_PROJECT_CONFIG=true"}
			p03aLabels(o)["io.vibe.role"] = "plan"
			o["Mounts"].([]any)[0].(map[string]any)["RW"] = false
		}),
		"stream.jsonl": "{\"type\":\"step_start\",\"sessionID\":\"ses_r\",\"part\":{\"type\":\"step-start\"}}\n{\"type\":\"text\",\"sessionID\":\"ses_r\",\"part\":{\"type\":\"text\",\"text\":\"{}\"}}\n{\"type\":\"step_finish\",\"sessionID\":\"ses_r\",\"part\":{\"type\":\"step-finish\",\"reason\":\"stop\"}}\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	script := `#!/bin/sh
d=$(dirname "$0")
[ "$1" = "--remote=false" ] && shift
case "$1 $2" in
  "network create") exit 0 ;;
  "network inspect") printf '[{"Name":"%s","ID":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","Driver":"bridge","Internal":true}]' "$3" ;;
  "start --attach") : > "$d/attached"; cat "$d/stream.jsonl" ;;
  "start "*) exit 0 ;;
  "container inspect")
    if [ "$3" = "$(cat "$d/relayid")" ]; then cat "$d/relay.json"
    elif [ -f "$d/attached" ]; then cat "$d/worker-exited.json"
    else cat "$d/worker-created.json"; fi ;;
  "inspect --format") echo 0 ;;
  "create "*)
    if [ -f "$d/relay-created" ]; then cat "$d/workerid"
    else : > "$d/relay-created"; cat "$d/relayid"; fi ;;
  *) exit 0 ;;
esac
`
	bin := filepath.Join(dir, "podman")
	if err := os.WriteFile(bin, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	r, err := New(bin, "", 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	l.runtime = r.WithLedger(allowEffects{})
	l.effects = allowEffects{}
	if err := db.Transact(context.Background(), func(ctx context.Context, c storage.Conn) error {
		return db.CreateRun(ctx, c, i.RunID, "created", "hash", "prd.md")
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PrepareExecutionIntent(context.Background(), i.ID, i.RunID, i.Workspace); err != nil {
		t.Fatal(err)
	}
	if _, err := db.RecordIntentCheckpoint(context.Background(), i.ID, 1, "refs/vibe/checkpoints/ro", strings.Repeat("b", 40)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(context.Background(), i.ID, 2); err != nil {
		t.Fatal(err)
	}
	cfg := opencode.RunConfig{Agent: "plan", Model: "vibe-fixture/coder", Message: "plan", Timeout: 5 * time.Second, MaxOutputBytes: 1 << 20}
	// The fake worker never calls the provider, so the durable accounting is
	// empty: M2 must refuse to declare success and revoke the grant instead.
	if _, err := l.LaunchReadOnly(context.Background(), i, ReadOnlyPlanner, stage, cfg); err == nil || !strings.Contains(err.Error(), "accounting unavailable") {
		t.Fatalf("missing accounting not refused: %v", err)
	}
}

func TestLaunchReadOnlyRejectsUnsupportedInputs(t *testing.T) {
	l := &OfflineLauncher{m2: &m2Profile{}}
	i := recovery.Intent{ID: "intent", RunID: "run", Workspace: "/ws"}
	stage := t.TempDir()
	cfg := opencode.RunConfig{Agent: "plan", Model: "vibe-fixture/coder", Message: "m", Timeout: time.Minute}
	if _, err := l.LaunchReadOnly(context.Background(), i, "other", stage, cfg); err == nil {
		t.Fatal("unknown role accepted")
	}
	cfg.Agent = "build"
	if _, err := l.LaunchReadOnly(context.Background(), i, ReadOnlyPlanner, stage, cfg); err == nil {
		t.Fatal("writer agent accepted for read-only role")
	}
	cfg.Agent = "plan"
	if _, err := l.LaunchReadOnly(context.Background(), i, ReadOnlyPlanner, "relative", cfg); err == nil {
		t.Fatal("noncanonical stage accepted")
	}
	bad := []func(*opencode.RunConfig){
		func(c *opencode.RunConfig) { c.Message = "" },
		func(c *opencode.RunConfig) { c.Message = strings.Repeat("x", 32769) },
		func(c *opencode.RunConfig) { c.Timeout = 0 },
		func(c *opencode.RunConfig) { c.MaxOutputBytes = 9 << 20 },
		func(c *opencode.RunConfig) { c.SessionID = "ses" },
		func(c *opencode.RunConfig) { c.Env = []string{"A=B"} },
		func(c *opencode.RunConfig) { c.Model = "" },
	}
	for _, mutate := range bad {
		c := cfg
		mutate(&c)
		if _, err := l.LaunchReadOnly(context.Background(), i, ReadOnlyPlanner, stage, c); err == nil {
			t.Fatal("invalid invocation accepted")
		}
	}
	empty := i
	empty.ID = ""
	if _, err := l.LaunchReadOnly(context.Background(), empty, ReadOnlyPlanner, stage, cfg); err == nil {
		t.Fatal("empty intent accepted")
	}
	missing := filepath.Join(stage, "absent")
	if _, err := l.LaunchReadOnly(context.Background(), i, ReadOnlyPlanner, missing, cfg); err == nil {
		t.Fatal("missing stage accepted")
	}
}

// A deterministic malformed planner stream is a contained post-termination
// failure: the read-only relay must be stopped and removed on that path too.
// Leaving the managed=relay container behind makes the next preflight
// inventory fail closed as "unknown container in dedicated domain".
func TestLaunchReadOnlyInvalidStreamRemovesRelay(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, ".outputs"), 0700); err != nil {
		t.Fatal(err)
	}
	relayBin, relayHash := p03aRelayBinary(t, dir)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"x","choices":[{"message":{"content":"{}"}}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`))
	}))
	defer srv.Close()
	db, err := storage.Open(filepath.Join(dir, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	g, err := gateway.NewDurable(srv.URL, []byte("0123456789abcdef0123456789abcdef"), srv.Client().Transport, db)
	if err != nil {
		t.Fatal(err)
	}
	l := &OfflineLauncher{root: dir, image: OpenCodeM2ImageID, m2: &m2Profile{gateway: g, port: 1234, relayBinary: relayBin, relayHash: relayHash, mode: m2ModeMock}}
	i := recovery.Intent{ID: "intent-ro-bad", RunID: "run-ro-bad", Workspace: "/ws"}
	stage := filepath.Join(dir, "stage")
	if err := os.Mkdir(stage, 0700); err != nil {
		t.Fatal(err)
	}
	relayID := strings.Repeat("c", 64)
	workerID := strings.Repeat("d", 64)
	netName, _ := m2Names(i.ID)
	files := map[string]string{
		"relayid": relayID, "workerid": workerID,
		"relay.json": p03aRelayRecord(l, i, relayID, netName, relayBin, func(o map[string]any) {
			o["Pod"] = ""
			o["State"] = map[string]any{"Status": "running", "Pid": 1, "Running": true, "Paused": false, "Restarting": false}
		}),
		"relay-exited.json": p03aRelayRecord(l, i, relayID, netName, relayBin, func(o map[string]any) {
			o["Pod"] = ""
			o["State"] = map[string]any{"Status": "exited", "Pid": 0, "Running": false, "Paused": false, "Restarting": false}
		}),
		"worker-exited.json": p03aWorkerRecord(l.image, workerID, stage, netName, func(o map[string]any) {
			p03aLabels(o)["io.vibe.stage"] = l.StagePath(i.ID)
			o["Pod"] = ""
			o["State"] = map[string]any{"Status": "exited", "Pid": 0, "Running": false, "Paused": false, "Restarting": false}
			p03aCfg(o)["Env"] = []any{"HOME=/tmp", "XDG_CONFIG_HOME=/tmp/config", "XDG_DATA_HOME=/tmp/data", "XDG_CACHE_HOME=/tmp/cache", "OPENCODE_DISABLE_MODELS_FETCH=true", "OPENCODE_DISABLE_PROJECT_CONFIG=true"}
			p03aLabels(o)["io.vibe.role"] = "plan"
			o["Mounts"].([]any)[0].(map[string]any)["RW"] = false
		}),
		// No terminal step-finish: ParseStream rejects it as invalid.
		"stream.jsonl": "{\"type\":\"step_start\",\"sessionID\":\"ses_r\",\"part\":{\"type\":\"step-start\"}}\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	script := `#!/bin/sh
d=$(dirname "$0")
[ "$1" = "--remote=false" ] && shift
printf '%s\n' "$*" >> "$d/cmd.log"
case "$1 $2" in
  "network create") exit 0 ;;
  "network inspect") printf '[{"Name":"%s","ID":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","Driver":"bridge","Internal":true}]' "$3" ;;
  "start --attach") : > "$d/attached"; cat "$d/stream.jsonl" ;;
  "start "*) exit 0 ;;
  "stop --time=3") : > "$d/relay-stopped" ;;
  "container inspect")
    if [ "$3" = "$(cat "$d/relayid")" ]; then
      if [ -f "$d/relay-stopped" ]; then cat "$d/relay-exited.json"; else cat "$d/relay.json"; fi
    elif [ -f "$d/attached" ]; then cat "$d/worker-exited.json"
    else cat "$d/worker-exited.json"; fi ;;
  "inspect --format") echo 0 ;;
  "create "*)
    if [ -f "$d/relay-created" ]; then cat "$d/workerid"
    else : > "$d/relay-created"; cat "$d/relayid"; fi ;;
  *) exit 0 ;;
esac
`
	bin := filepath.Join(dir, "podman")
	if err := os.WriteFile(bin, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	r, err := New(bin, "", 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	l.runtime = r.WithLedger(allowEffects{})
	l.effects = allowEffects{}
	if err := db.Transact(context.Background(), func(ctx context.Context, c storage.Conn) error {
		return db.CreateRun(ctx, c, i.RunID, "created", "hash", "prd.md")
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.PrepareExecutionIntent(context.Background(), i.ID, i.RunID, i.Workspace); err != nil {
		t.Fatal(err)
	}
	if _, err := db.RecordIntentCheckpoint(context.Background(), i.ID, 1, "refs/vibe/checkpoints/ro-bad", strings.Repeat("b", 40)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(context.Background(), i.ID, 2); err != nil {
		t.Fatal(err)
	}
	cfg := opencode.RunConfig{Agent: "plan", Model: "vibe-fixture/coder", Message: "plan", Timeout: 5 * time.Second, MaxOutputBytes: 1 << 20}
	if _, err := l.LaunchReadOnly(context.Background(), i, ReadOnlyPlanner, stage, cfg); err == nil || !strings.Contains(err.Error(), "invalid event stream: incomplete") {
		t.Fatalf("malformed read-only stream not refused: %v", err)
	}
	logged, err := os.ReadFile(filepath.Join(dir, "cmd.log"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(logged), "stop --time=3 "+relayID) || !strings.Contains(string(logged), "rm "+relayID) {
		t.Fatalf("contained read-only failure left relay behind:\n%s", logged)
	}
}

func TestReadOnlyStreamCauseR20(t *testing.T) {
	const event = `{"type":"step_finish","sessionID":"s","part":{"type":"step-finish","reason":"length"}}`
	for raw, want := range map[string]string{
		event: "length",
		strings.Replace(event, "length", "stop", 1):                "",
		strings.Replace(event, "length", "UNTRUSTED", 1):           "incomplete",
		event + "\n" + strings.Replace(event, `"s"`, `"other"`, 1): "invalid framing or session",
		event + "\n{": "invalid framing or session",
	} {
		result, err := opencode.ParseStream(bytes.NewReader([]byte(raw)), 4096)
		if got := readOnlyStreamCause([]byte(raw), result, err); got != want {
			t.Errorf("got %q want %q", got, want)
		}
	}
}
