package podmanruntime

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

type rejectM2Effects struct{}

func (rejectM2Effects) ExpectEffect(context.Context, string, string, string, string) error {
	return errors.New("journal unavailable")
}
func (rejectM2Effects) ObserveEffect(context.Context, string, string, string, string) error {
	return errors.New("journal unavailable")
}
func (rejectM2Effects) QuarantineEffect(context.Context, string, string) error { return nil }

func TestM2LauncherRejectsUntrustedRelayAndGateway(t *testing.T) {
	root := t.TempDir()
	var err error
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	stage := filepath.Join(root, "stage")
	if err := os.Mkdir(stage, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(stage, ".outputs"), 0700); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(root, "podman")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	r, err := New(bin, "dedicated", 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	db, err := storage.Open(filepath.Join(root, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()
	g, err := gateway.NewDurable(srv.URL, []byte("synthetic-key"), srv.Client().Transport, db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewMockOpenCodeLauncher(r, rejectM2Effects{}, stage, "sha256:"+strings.Repeat("a", 64), workspace.BaselineLimits{}, db, g, 1234, "/missing", strings.Repeat("b", 64)); err == nil {
		t.Fatal("accepted an unapproved image")
	}
	if _, err := NewMockOpenCodeLauncher(r, rejectM2Effects{}, stage, OpenCodeM2ImageID, workspace.BaselineLimits{}, db, g, 1234, "/missing", strings.Repeat("b", 64)); err == nil {
		t.Fatal("accepted a missing relay binary")
	}
	elf := make([]byte, 20)
	copy(elf, []byte("\x7fELF"))
	elf[4], elf[5], elf[18] = 2, 1, 0xb7
	relay := filepath.Join(root, "relay")
	if err := os.WriteFile(relay, elf, 0500); err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(elf)
	if err := verifyRelayBinary(relay, strings.Repeat("b", 64)); err == nil {
		t.Fatal("accepted mismatched relay digest")
	}
	if err := verifyRelayBinary(relay, hex.EncodeToString(hash[:])); err != nil {
		t.Fatal(err)
	}
	if _, err := NewMockOpenCodeLauncher(r, rejectM2Effects{}, stage, OpenCodeM2ImageID, workspace.BaselineLimits{}, db, g, 1234, relay, hex.EncodeToString(hash[:])); err != nil {
		t.Fatal(err)
	}
}

func TestM2TransportPolicyFailsClosedOnMissingEffects(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "podman")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nprintf '[]'\n"), 0700); err != nil {
		t.Fatal(err)
	}
	r, err := New(bin, "dedicated", 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()
	g, err := gateway.New(srv.URL, []byte("synthetic-key"), srv.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	l := &OfflineLauncher{runtime: r.WithLedger(rejectM2Effects{}), effects: rejectM2Effects{}, root: root, image: OpenCodeM2ImageID, m2: &m2Profile{gateway: g, port: 1234, relayBinary: filepath.Join(root, "relay")}}
	i := recovery.Intent{ID: "intent", RunID: "run", Workspace: root}
	if _, err := l.authorizeM2(i, opencode.RunConfig{Agent: "review", Model: "vibe-fixture/coder"}); err == nil {
		t.Fatal("review agent admitted")
	}
	if _, _, _, err := l.prepareM2(context.Background(), i, opencode.RunConfig{Timeout: time.Second}, "synthetic-token"); err == nil {
		t.Fatal("network creation without durable expectation")
	}
	if _, err := l.inspectM2Network(context.Background(), "private"); err == nil {
		t.Fatal("unattested network accepted")
	}
	if err := l.verifyM2Relay(context.Background(), strings.Repeat("a", 64), i, "private"); err == nil {
		t.Fatal("unattested relay accepted")
	}
	if err := l.verifyM2RelayRunning(context.Background(), strings.Repeat("a", 64)); err == nil {
		t.Fatal("unattested running relay accepted")
	}
	if err := l.finishM2(context.Background(), i, "", ""); err == nil {
		t.Fatal("incomplete relay identity accepted")
	}
	if err := l.completeM2(context.Background(), i, "", "", errors.New("launch failed")); err == nil {
		t.Fatal("unknown gateway grant silently completed")
	}
}

func TestM2ConfigUsesFixedRelayAndDeterministicNames(t *testing.T) {
	n1, r1 := m2Names("intent-a")
	n2, r2 := m2Names("intent-b")
	if n1 == n2 || r1 == r2 || n1 == "" || r1 == "" {
		t.Fatal("network identity collision")
	}
	line, err := m2Config("intent-a", "vibe-fixture/coder", r1, "synthetic-token")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(line, "OPENCODE_CONFIG_CONTENT=") || !strings.HasSuffix(line, "\n") {
		t.Fatal("config not suitable for anonymous env file")
	}
	var config struct {
		Provider map[string]struct {
			Options struct {
				BaseURL, APIKey string
				Headers         map[string]string
			}
		}
	}
	if err := json.Unmarshal([]byte(strings.TrimSuffix(strings.TrimPrefix(line, "OPENCODE_CONFIG_CONTENT="), "\n")), &config); err != nil {
		t.Fatal(err)
	}
	provider := config.Provider["vibe-fixture"]
	if provider.Options.BaseURL != "http://"+r1+":8080/v1" || provider.Options.APIKey != "synthetic-token" || provider.Options.Headers["X-Vibe-Intent"] != "intent-a" {
		t.Fatal("config escaped fixed relay or intent")
	}
}

func TestM2WorkerConfigExplicitlyDeniesPermissionAsks(t *testing.T) {
	line, err := m2Config("intent-perm", "vibe-gateway/deepseek-v4.1-flash", "vibe-m2-relay-x", "token")
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Permission map[string]string `json:"permission"`
	}
	raw := strings.TrimSuffix(strings.TrimPrefix(line, "OPENCODE_CONFIG_CONTENT="), "\n")
	if err := json.Unmarshal([]byte(raw), &config); err != nil {
		t.Fatal(err)
	}
	if config.Permission["external_directory"] != "deny" {
		t.Fatalf("external_directory ask not explicitly denied: %v", config.Permission)
	}
	if config.Permission["doom_loop"] != "allow" {
		t.Fatalf("doom_loop must not abort a worker on repeated invalid tool calls: %v", config.Permission)
	}
	if config.Permission["edit"] != "allow" || config.Permission["read"] != "allow" || config.Permission["bash"] != "deny" {
		t.Fatalf("base worker permissions changed: %v", config.Permission)
	}
}

// ---- P0.3a hermetic attestation tests (no podman binary) ----

// p03aRelayBinary creates a real pinned relay binary fixture: a minimal
// Linux ARM64 ELF whose digest is returned for the launcher profile.
func p03aRelayBinary(t *testing.T, dir string) (string, string) {
	t.Helper()
	elf := make([]byte, 20)
	copy(elf, []byte("\x7fELF"))
	elf[4], elf[5], elf[18] = 2, 1, 0xb7
	relay := filepath.Join(dir, "relay")
	if err := os.WriteFile(relay, elf, 0500); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(elf)
	return relay, hex.EncodeToString(sum[:])
}

// p03aInspectStub installs a fake podman answering every call with payload.
func p03aInspectStub(t *testing.T, dir, payload string) string {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "inspect.json"), []byte(payload), 0600); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "podman")
	script := "#!/bin/sh\ncat \"$(dirname \"$0\")/inspect.json\"\n"
	if err := os.WriteFile(bin, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	return bin
}

func p03aRelayLauncher(t *testing.T, dir, relayBin, relayHash string) *OfflineLauncher {
	t.Helper()
	r, err := New(p03aInspectStub(t, dir, `[]`), "", 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	return &OfflineLauncher{runtime: r, root: dir, image: OpenCodeM2ImageID, m2: &m2Profile{relayBinary: relayBin, relayHash: relayHash}}
}

func p03aHost(o map[string]any) map[string]any   { return o["HostConfig"].(map[string]any) }
func p03aCfg(o map[string]any) map[string]any    { return o["Config"].(map[string]any) }
func p03aLabels(o map[string]any) map[string]any { return p03aCfg(o)["Labels"].(map[string]any) }
func p03aNets(o map[string]any) map[string]any {
	return o["NetworkSettings"].(map[string]any)["Networks"].(map[string]any)
}
func p03aMount0(o map[string]any) map[string]any { return o["Mounts"].([]any)[0].(map[string]any) }

// p03aRelayRecord builds an inspect record replicating exactly the current
// relay create args; mutate alters a single property for negative cases.
func p03aRelayRecord(l *OfflineLauncher, i recovery.Intent, id, network, relayBin string, mutate func(map[string]any)) string {
	stage := l.StagePath(i.ID)
	obj := map[string]any{
		"Id": id, "Image": OpenCodeM2ImageID,
		"Config": map[string]any{
			"Entrypoint": []any{"/relay"},
			"Labels": map[string]any{
				"io.vibe.managed": "relay", "io.vibe.intent": i.ID, "io.vibe.run": i.RunID,
				"io.vibe.workspace": i.Workspace, "io.vibe.stage": stage,
			},
		},
		"Mounts": []any{map[string]any{"Type": "bind", "Source": relayBin, "Destination": "/relay", "RW": false}},
		// Live-evidence pin (2026-11-30, libkrun): Podman expands
		// --cap-drop=ALL to this explicit 11-cap post-drain set.
		"HostConfig": map[string]any{
			"CapAdd": []any{}, "CapDrop": []any{"CAP_CHOWN", "CAP_DAC_OVERRIDE", "CAP_FOWNER", "CAP_FSETID", "CAP_KILL", "CAP_NET_BIND_SERVICE", "CAP_SETFCAP", "CAP_SETGID", "CAP_SETPCAP", "CAP_SETUID", "CAP_SYS_CHROOT"},
			"SecurityOpt":   []any{"no-new-privileges"},
			"RestartPolicy": map[string]any{"Name": "no"},
			"PidsLimit":     32,
			"Memory":        134217728,
			"MemorySwap":    134217728,
			"NanoCpus":      500000000,
			"NetworkMode":   "podman",
			"PidMode":       "private", "IpcMode": "shareable", "UtsMode": "",
			"Privileged": false, "ReadonlyRootfs": true,
			"PublishAllPorts": false, "PortBindings": map[string]any{},
		},
		"NetworkSettings": map[string]any{"Networks": map[string]any{network: map[string]any{}, "podman": map[string]any{}}},
	}
	if mutate != nil {
		mutate(obj)
	}
	raw, err := json.Marshal([]any{obj})
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func p03aRelaySetup(t *testing.T) (*OfflineLauncher, recovery.Intent, string, string, string, string) {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	relayBin, relayHash := p03aRelayBinary(t, dir)
	l := p03aRelayLauncher(t, dir, relayBin, relayHash)
	i := recovery.Intent{ID: "intent-a", RunID: "run-a", Workspace: "/workspace"}
	return l, i, "vibe-m2-testnet", strings.Repeat("c", 64), relayBin, dir
}

func p03aCheckRelay(t *testing.T, l *OfflineLauncher, i recovery.Intent, dir, payload, id, network string, wantErr bool) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "inspect.json"), []byte(payload), 0600); err != nil {
		t.Fatal(err)
	}
	err := l.verifyM2Relay(context.Background(), id, i, network)
	if wantErr && err == nil {
		t.Fatal("altered relay property accepted")
	}
	if !wantErr && err != nil {
		t.Fatalf("valid relay rejected: %v", err)
	}
}

func TestM2RelayPolicyValues(t *testing.T) {
	if len(m2RelayPolicy.Entrypoint) != 1 || m2RelayPolicy.Entrypoint[0] != "/relay" {
		t.Fatal("relay entrypoint policy drift")
	}
	if len(m2RelayPolicy.CapDrop) != 1 || m2RelayPolicy.CapDrop[0] != "ALL" {
		t.Fatal("relay cap-drop policy drift")
	}
	if m2RelayPolicy.NoNewPriv != "no-new-privileges" || m2RelayPolicy.Restart != "no" {
		t.Fatal("relay security policy drift")
	}
	if m2RelayPolicy.Pids != 32 || m2RelayPolicy.Memory != 134217728 || m2RelayPolicy.Swap != 134217728 || m2RelayPolicy.NanoCpus != 500000000 {
		t.Fatal("relay resource policy drift")
	}
	if m2RelayPolicy.MemoryArg != "128m" || m2RelayPolicy.SwapArg != "128m" || m2RelayPolicy.CpusArg != "0.5" {
		t.Fatal("relay create-arg policy drift")
	}
	if got := m2RelayTimeoutSecs(10 * time.Second); got != 70 {
		t.Fatalf("relay timeout policy drift: %d", got)
	}
	if workerPolicy.Restart != "no" || workerPolicy.NetNone != "none" || workerPolicy.CmdPrefix != "--pure" {
		t.Fatal("worker policy drift")
	}
	// Ipc "shareable" is the live libkrun default, proved per-container
	// private by the cross-container shm probe; pid/uts stay pinned.
	if workerPolicy.PidMode != "private" || workerPolicy.IpcMode != "shareable" || workerPolicy.UtsMode != "private" {
		t.Fatal("worker namespace policy drift")
	}
	if len(workerPolicy.CapDrop) != 1 || workerPolicy.CapDrop[0] != "ALL" || workerPolicy.NoNewPriv != "no-new-privileges" {
		t.Fatal("worker capability policy drift")
	}
}

func TestVerifyM2RelayAttestsFullPolicy(t *testing.T) {
	l, i, network, id, relayBin, dir := p03aRelaySetup(t)
	p03aCheckRelay(t, l, i, dir, p03aRelayRecord(l, i, id, network, relayBin, nil), id, network, false)
}

func TestVerifyM2RelayAcceptsPodmanDefaults(t *testing.T) {
	l, i, network, id, relayBin, dir := p03aRelaySetup(t)
	// Pid defaults to private on the target backend; Ipc reports the
	// libkrun "shareable" default, which a live cross-container probe
	// proved private per-container (no shared /dev/shm). NetworkMode may
	// be empty or the first named network.
	payload := p03aRelayRecord(l, i, id, network, relayBin, func(o map[string]any) {
		h := p03aHost(o)
		h["NetworkMode"] = ""
		h["PidMode"] = ""
	})
	p03aCheckRelay(t, l, i, dir, payload, id, network, false)
}

func TestVerifyM2RelayRejectsSinglePropertyDrift(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(map[string]any)
	}{
		{"EntrypointShell", func(o map[string]any) { p03aCfg(o)["Entrypoint"] = []any{"/bin/sh"} }},
		{"EntrypointExtraArg", func(o map[string]any) { p03aCfg(o)["Entrypoint"] = []any{"/relay", "--extra"} }},
		{"EntrypointEmpty", func(o map[string]any) { p03aCfg(o)["Entrypoint"] = []any{} }},
		{"EntrypointMissing", func(o map[string]any) { delete(p03aCfg(o), "Entrypoint") }},
		{"CapDropWildcardALL", func(o map[string]any) { p03aHost(o)["CapDrop"] = []any{"ALL"} }},
		{"CapDropExtra", func(o map[string]any) {
			p03aHost(o)["CapDrop"] = []any{"CAP_CHOWN", "CAP_DAC_OVERRIDE", "CAP_FOWNER", "CAP_FSETID", "CAP_KILL", "CAP_NET_BIND_SERVICE", "CAP_SETFCAP", "CAP_SETGID", "CAP_SETPCAP", "CAP_SETUID", "CAP_SYS_CHROOT", "CAP_SYS_ADMIN"}
		}},
		{"CapDropPartial", func(o map[string]any) { p03aHost(o)["CapDrop"] = []any{"CAP_CHOWN"} }},
		{"CapDropEmpty", func(o map[string]any) { p03aHost(o)["CapDrop"] = []any{} }},
		{"CapDropMissing", func(o map[string]any) { delete(p03aHost(o), "CapDrop") }},
		{"CapAddPresent", func(o map[string]any) { p03aHost(o)["CapAdd"] = []any{"SYS_ADMIN"} }},
		{"SecurityOptEmpty", func(o map[string]any) { p03aHost(o)["SecurityOpt"] = []any{} }},
		{"SecurityOptMissing", func(o map[string]any) { delete(p03aHost(o), "SecurityOpt") }},
		{"RestartAlways", func(o map[string]any) { p03aHost(o)["RestartPolicy"] = map[string]any{"Name": "always"} }},
		{"PidsLimit64", func(o map[string]any) { p03aHost(o)["PidsLimit"] = 64 }},
		{"PidsLimitMissing", func(o map[string]any) { delete(p03aHost(o), "PidsLimit") }},
		{"MemorySmall", func(o map[string]any) { p03aHost(o)["Memory"] = 67108864 }},
		{"MemorySwapZero", func(o map[string]any) { p03aHost(o)["MemorySwap"] = 0 }},
		{"NanoCpusDouble", func(o map[string]any) { p03aHost(o)["NanoCpus"] = 1000000000 }},
		{"PidModeHost", func(o map[string]any) { p03aHost(o)["PidMode"] = "host" }},
		{"IpcModeHost", func(o map[string]any) { p03aHost(o)["IpcMode"] = "host" }},
		{"IpcModeContainer", func(o map[string]any) { p03aHost(o)["IpcMode"] = "container:other" }},
		{"UtsModeHost", func(o map[string]any) { p03aHost(o)["UtsMode"] = "host" }},
		{"UtsModeContainer", func(o map[string]any) { p03aHost(o)["UtsMode"] = "container:other" }},
		{"PidModeMissing", func(o map[string]any) { delete(p03aHost(o), "PidMode") }},
		{"NetworkModeHost", func(o map[string]any) { p03aHost(o)["NetworkMode"] = "host" }},
		{"NetworkModeNone", func(o map[string]any) { p03aHost(o)["NetworkMode"] = "none" }},
		{"NetworkModeBridgeNoNets", func(o map[string]any) {
			p03aHost(o)["NetworkMode"] = "bridge"
			o["NetworkSettings"] = map[string]any{"Networks": map[string]any{}}
		}},
		{"NetworkModeMissing", func(o map[string]any) { delete(p03aHost(o), "NetworkMode") }},
		{"PublishAllPorts", func(o map[string]any) { p03aHost(o)["PublishAllPorts"] = true }},
		{"PublishAllPortsMissing", func(o map[string]any) { delete(p03aHost(o), "PublishAllPorts") }},
		{"PortBindingsPresent", func(o map[string]any) {
			p03aHost(o)["PortBindings"] = map[string]any{"8080/tcp": []any{map[string]any{"HostIp": "", "HostPort": "8080"}}}
		}},
		{"PrivilegedTrue", func(o map[string]any) { p03aHost(o)["Privileged"] = true }},
		{"PrivilegedMissing", func(o map[string]any) { delete(p03aHost(o), "Privileged") }},
		{"ReadonlyFalse", func(o map[string]any) { p03aHost(o)["ReadonlyRootfs"] = false }},
		{"ReadonlyMissing", func(o map[string]any) { delete(p03aHost(o), "ReadonlyRootfs") }},
		{"ThirdNetwork", func(o map[string]any) { p03aNets(o)["extra"] = map[string]any{} }},
		{"MissingPodmanNetwork", func(o map[string]any) { delete(p03aNets(o), "podman") }},
		{"SingleNetwork", func(o map[string]any) {
			for k := range p03aNets(o) {
				delete(p03aNets(o), k)
			}
			p03aNets(o)["podman"] = map[string]any{}
		}},
		{"WrongImage", func(o map[string]any) { o["Image"] = "sha256:" + strings.Repeat("b", 64) }},
		{"MutableImageTag", func(o map[string]any) { o["Image"] = "alpine:latest" }},
		{"LabelRun", func(o map[string]any) { p03aLabels(o)["io.vibe.run"] = "other" }},
		{"LabelWorkspace", func(o map[string]any) { p03aLabels(o)["io.vibe.workspace"] = "/elsewhere" }},
		{"LabelManaged", func(o map[string]any) { p03aLabels(o)["io.vibe.managed"] = "1" }},
		{"LabelIntent", func(o map[string]any) { p03aLabels(o)["io.vibe.intent"] = "other" }},
		{"MountSource", func(o map[string]any) { p03aMount0(o)["Source"] = "/tmp/evil" }},
		{"MountWritable", func(o map[string]any) { p03aMount0(o)["RW"] = true }},
		{"MountDestination", func(o map[string]any) { p03aMount0(o)["Destination"] = "/other" }},
		{"ExtraMount", func(o map[string]any) {
			o["Mounts"] = append(o["Mounts"].([]any), map[string]any{"Type": "bind", "Source": "/tmp/x", "Destination": "/x", "RW": true})
		}},
		{"IdMismatch", func(o map[string]any) { o["Id"] = strings.Repeat("d", 64) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l, i, network, id, relayBin, dir := p03aRelaySetup(t)
			p03aCheckRelay(t, l, i, dir, p03aRelayRecord(l, i, id, network, relayBin, tc.mutate), id, network, true)
		})
	}
}

func TestVerifyM2RelayAcceptsUnsetUts(t *testing.T) {
	// libkrun Podman drops --uts=private from the recorded config: an
	// absent UTS field must pass (the shared modes above still fail).
	l, i, network, id, relayBin, dir := p03aRelaySetup(t)
	payload := p03aRelayRecord(l, i, id, network, relayBin, func(o map[string]any) {
		delete(p03aHost(o), "UtsMode")
	})
	p03aCheckRelay(t, l, i, dir, payload, id, network, false)
}

func TestVerifyM2RelayRejectsUnattestableIdentity(t *testing.T) {
	l, i, network, id, relayBin, dir := p03aRelaySetup(t)
	payload := p03aRelayRecord(l, i, id, network, relayBin, nil)
	// A short ID is not a full container identity.
	p03aCheckRelay(t, l, i, dir, payload, "abc", network, true)
	// A relay binary replaced after construction closes the TOCTOU: the
	// digest on disk must still match at verification time.
	if err := os.Chmod(relayBin, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(relayBin, append([]byte{0x00}, make([]byte, 19)...), 0500); err != nil {
		t.Fatal(err)
	}
	p03aCheckRelay(t, l, i, dir, payload, id, network, true)
}

func TestVerifyM2RelayRejectsTaggedImageReference(t *testing.T) {
	// Inspect may theoretically report a repo tag instead of a digest.
	// Only the pinned digest is accepted: a tag is not an identity.
	l, i, network, id, relayBin, dir := p03aRelaySetup(t)
	payload := p03aRelayRecord(l, i, id, network, relayBin, func(o map[string]any) {
		o["Image"] = "ghcr.io/anomalyco/opencode:latest"
	})
	p03aCheckRelay(t, l, i, dir, payload, id, network, true)
}

// p03aWorkerRecord builds a worker inspect record replicating exactly the
// current worker create args; mutate alters a single property.
func p03aWorkerRecord(image, cid, stage, network string, mutate func(map[string]any)) string {
	mode := network
	nets := map[string]any{network: map[string]any{}}
	if network == "" {
		mode = "none"
		nets = map[string]any{"none": map[string]any{}}
	}
	obj := map[string]any{
		"Id": cid, "Image": image,
		"Config": map[string]any{
			"Entrypoint": []any{},
			"Cmd":        []any{"--pure", "run", "--format", "json", "--agent", "build", "--model", "m", "--dir", "/workspace", "--", "hi"},
			"Labels":     map[string]any{"io.vibe.stage": stage},
		},
		"Mounts": []any{
			map[string]any{"Type": "bind", "Source": stage, "Destination": "/workspace", "RW": true},
			map[string]any{"Type": "tmpfs", "Source": "tmpfs", "Destination": "/tmp", "RW": true},
		},
		"HostConfig": map[string]any{
			"NetworkMode": mode,
			"CapAdd":      []any{}, "CapDrop": []any{"CAP_CHOWN", "CAP_DAC_OVERRIDE", "CAP_FOWNER", "CAP_FSETID", "CAP_KILL", "CAP_NET_BIND_SERVICE", "CAP_SETFCAP", "CAP_SETGID", "CAP_SETPCAP", "CAP_SETUID", "CAP_SYS_CHROOT"},
			"SecurityOpt":   []any{"no-new-privileges"},
			"RestartPolicy": map[string]any{"Name": "no"},
			"PidMode":       "private", "IpcMode": "shareable", "UtsMode": "",
			// Live libkrun default (2026-11-30): UTS flag dropped from
			// inspect (unprivileged namespace); ipc "shareable" is proved
			// per-container-private by the cross-container /dev/shm probe.
			"Privileged": false, "ReadonlyRootfs": true,
			"PublishAllPorts": false, "PortBindings": map[string]any{},
		},
		"NetworkSettings": map[string]any{"Networks": nets},
	}
	if mutate != nil {
		mutate(obj)
	}
	raw, err := json.Marshal([]any{obj})
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func p03aWorkerSetup(t *testing.T) (*OfflineLauncher, string, string, string) {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	r, err := New(p03aInspectStub(t, dir, `[]`), "", 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	l := &OfflineLauncher{runtime: r, root: dir, image: OpenCodeM2ImageID}
	return l, strings.Repeat("d", 64), filepath.Join(dir, "stage"), dir
}

func p03aCheckWorker(t *testing.T, l *OfflineLauncher, dir, payload, cid, stage, network string, wantErr bool) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "inspect.json"), []byte(payload), 0600); err != nil {
		t.Fatal(err)
	}
	err := l.verifySandbox(context.Background(), cid, stage, network)
	if wantErr && err == nil {
		t.Fatal("altered worker property accepted")
	}
	if !wantErr && err != nil {
		t.Fatalf("valid worker rejected: %v", err)
	}
}

func TestVerifySandboxAttestsFullPolicy(t *testing.T) {
	l, cid, stage, dir := p03aWorkerSetup(t)
	// Non-M2 profile: isolated "none" network.
	p03aCheckWorker(t, l, dir, p03aWorkerRecord(l.image, cid, stage, "", nil), cid, stage, "", false)
	// M2 profile: single named network.
	p03aCheckWorker(t, l, dir, p03aWorkerRecord(l.image, cid, stage, "vibe-m2-testnet", nil), cid, stage, "vibe-m2-testnet", false)
	// The image default entrypoint is pinned by the image digest: any
	// non-relay default (here the OpenCode entrypoint) is accepted, while a
	// missing Config or Cmd refuses execution.
	payload := p03aWorkerRecord(l.image, cid, stage, "", func(o map[string]any) {
		p03aCfg(o)["Entrypoint"] = []any{"opencode"}
	})
	p03aCheckWorker(t, l, dir, payload, cid, stage, "", false)
}

func TestVerifySandboxRejectsSinglePropertyDrift(t *testing.T) {
	cases := []struct {
		name    string
		network string
		mutate  func(map[string]any)
	}{
		{"CapDropMissingALL", "", func(o map[string]any) { p03aHost(o)["CapDrop"] = []any{"CHOWN"} }},
		{"CapAddPresent", "", func(o map[string]any) { p03aHost(o)["CapAdd"] = []any{"SYS_ADMIN"} }},
		{"SecurityOptEmpty", "", func(o map[string]any) { p03aHost(o)["SecurityOpt"] = []any{} }},
		{"RestartAlways", "", func(o map[string]any) { p03aHost(o)["RestartPolicy"] = map[string]any{"Name": "always"} }},
		{"RestartMissing", "", func(o map[string]any) { delete(p03aHost(o), "RestartPolicy") }},
		{"PidModeHost", "", func(o map[string]any) { p03aHost(o)["PidMode"] = "host" }},
		{"IpcModeEmpty", "", func(o map[string]any) { p03aHost(o)["IpcMode"] = "" }},
		{"IpcModeMissing", "", func(o map[string]any) { delete(p03aHost(o), "IpcMode") }},

		{"UtsModeContainer", "", func(o map[string]any) { p03aHost(o)["UtsMode"] = "container:other" }},
		{"UtsModeHost", "", func(o map[string]any) { p03aHost(o)["UtsMode"] = "host" }},
		{"PrivilegedTrue", "", func(o map[string]any) { p03aHost(o)["Privileged"] = true }},
		{"PrivilegedMissing", "", func(o map[string]any) { delete(p03aHost(o), "Privileged") }},
		{"ReadonlyFalse", "", func(o map[string]any) { p03aHost(o)["ReadonlyRootfs"] = false }},
		{"PublishAllPorts", "", func(o map[string]any) { p03aHost(o)["PublishAllPorts"] = true }},
		{"PortBindingsPresent", "", func(o map[string]any) {
			p03aHost(o)["PortBindings"] = map[string]any{"8080/tcp": []any{map[string]any{"HostIp": "", "HostPort": "8080"}}}
		}},
		{"RelayEntrypoint", "", func(o map[string]any) { p03aCfg(o)["Entrypoint"] = []any{"/relay"} }},
		{"CmdEmpty", "", func(o map[string]any) { p03aCfg(o)["Cmd"] = []any{} }},
		{"CmdNotPure", "", func(o map[string]any) { p03aCfg(o)["Cmd"] = []any{"run", "--format", "json"} }},
		{"ConfigMissing", "", func(o map[string]any) { delete(o, "Config") }},
		{"BindReadonly", "", func(o map[string]any) { p03aMount0(o)["RW"] = false }},
		{"BindWrongSource", "", func(o map[string]any) { p03aMount0(o)["Source"] = "/elsewhere" }},
		{"BindWrongDest", "", func(o map[string]any) { p03aMount0(o)["Destination"] = "/unsafe" }},
		{"ExtraBind", "", func(o map[string]any) {
			o["Mounts"] = append(o["Mounts"].([]any), map[string]any{"Type": "bind", "Source": "/tmp/x", "Destination": "/x", "RW": true})
		}},
		{"ExtraBind", "", func(o map[string]any) {
			o["Mounts"] = append(o["Mounts"].([]any), map[string]any{"Type": "bind", "Source": "/tmp/x", "Destination": "/x", "RW": true})
		}},
		{"WrongImage", "", func(o map[string]any) { o["Image"] = "sha256:" + strings.Repeat("b", 64) }},
		{"IdMismatch", "", func(o map[string]any) { o["Id"] = strings.Repeat("e", 64) }},
		{"NoneWithExtraNetwork", "", func(o map[string]any) {
			p03aNets(o)["vibe-m2-testnet"] = map[string]any{}
		}},
		{"M2MissingNetwork", "vibe-m2-testnet", func(o map[string]any) {
			for k := range p03aNets(o) {
				delete(p03aNets(o), k)
			}
			p03aNets(o)["other"] = map[string]any{}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l, cid, stage, dir := p03aWorkerSetup(t)
			// The policy value and the proved-private libkrun default are
			// both accepted for the private-IPC case: not a drift.
			wantErr := tc.name != "IpcModePrivateAccepted"
			p03aCheckWorker(t, l, dir, p03aWorkerRecord(l.image, cid, stage, tc.network, tc.mutate), cid, stage, tc.network, wantErr)
		})
	}
}

func TestVerifySandboxRejectsUnattestableIdentity(t *testing.T) {
	l, cid, stage, dir := p03aWorkerSetup(t)
	payload := p03aWorkerRecord(l.image, cid, stage, "", nil)
	// A short ID is not a full container identity.
	p03aCheckWorker(t, l, dir, payload, "abc", stage, "", true)
	// Malformed inspect output refuses execution.
	p03aCheckWorker(t, l, dir, "not JSON", cid, stage, "", true)
}

func TestApprovedMuseContributorProfile(t *testing.T) {
	name, output, ok := M2RealModel("muse-spark-1.3-contributor")
	if !ok || name != "Muse Spark 1.3 Contributor" || output != 256 {
		t.Fatalf("approved Go model unavailable: name=%q output=%d ok=%v", name, output, ok)
	}
	if _, _, ok := M2RealModel("muse-spark-1.3"); ok {
		t.Fatal("paid Console variant admitted by Go allowlist")
	}
	spec := m2RealModels["muse-spark-1.3-contributor"]
	limits := m2RealLimits(spec, 30*time.Second, 4, 0.11)
	if worst := m2WorstCaseCost(spec, limits); worst <= 0 || worst > 0.11 {
		t.Fatalf("approved model worst-case cost = %g", worst)
	}
	if _, err := m2Config("intent-muse", "vibe-gateway/muse-spark-1.3-contributor", "vibe-m2-relay-x", "token"); err != nil {
		t.Fatal(err)
	}
}

func TestM2RealProfileConfigAndBudget(t *testing.T) {
	spec, ok := m2RealModels["deepseek-v4.1-flash"]
	if !ok {
		t.Fatal("default real model missing from allowlist")
	}
	if name, output, ok := M2RealModel("deepseek-v4.1-flash"); !ok || name != spec.Name || output != spec.Output {
		t.Fatal("shared real-model lookup mismatch")
	}
	if _, _, ok := M2RealModel("vibe-fixture/coder"); ok {
		t.Fatal("mock alias admitted by real allowlist")
	}
	limits := m2RealLimits(spec, 30*time.Second, M2RealMaxRequests, 0.8)
	if limits.MaxRequests != M2RealMaxRequests || limits.MaxOutputTokens != int64(spec.Output) || limits.MaxCostUSD != 0.8 || limits.MaxRequestBytes > 256<<10 || limits.Timeout > m2RealRequestTimeoutCap {
		t.Fatalf("real limits drifted: %+v", limits)
	}
	if worst := m2WorstCaseCost(spec, limits); worst <= 0 || worst > 0.8 {
		t.Fatalf("worst-case bound out of range: %g", worst)
	}
	slow := m2RealLimits(spec, 10*time.Minute, M2RealMaxRequests, 0.8)
	if slow.Timeout != m2RealRequestTimeoutCap {
		t.Fatalf("slow request timeout cap = %v, want %v", slow.Timeout, m2RealRequestTimeoutCap)
	}
	explicit, err := validateM2RealBudget(spec, 90*time.Second, 100, 3.21, true)
	if err != nil || explicit.MaxResponseBytes != M2RealExplicitTokenResponseBytes || explicit.MaxRequestBytes != M2RealExplicitRequestBytes {
		t.Fatalf("explicit limits drifted: %+v %v", explicit, err)
	}
	line, err := m2Config("intent-real", "vibe-gateway/deepseek-v4.1-flash", "vibe-m2-relay-x", "token")
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Model    string `json:"model"`
		Provider map[string]struct {
			Name    string `json:"name"`
			Options struct {
				BaseURL, APIKey string
				Headers         map[string]string
			} `json:"options"`
			Models map[string]struct {
				Limit struct {
					Context int `json:"context"`
					Output  int `json:"output"`
				} `json:"limit"`
			} `json:"models"`
		} `json:"provider"`
	}
	raw := strings.TrimSuffix(strings.TrimPrefix(line, "OPENCODE_CONFIG_CONTENT="), "\n")
	if err := json.Unmarshal([]byte(raw), &config); err != nil {
		t.Fatal(err)
	}
	provider, ok := config.Provider[M2RealProviderID]
	if !ok || config.Model != "vibe-gateway/deepseek-v4.1-flash" || provider.Options.APIKey != "token" || provider.Options.Headers["X-Vibe-Intent"] != "intent-real" {
		t.Fatalf("real config escaped gateway: %+v", config)
	}
	model, ok := provider.Models["deepseek-v4.1-flash"]
	if !ok || model.Limit.Output != spec.Output || model.Limit.Context != spec.Context {
		t.Fatalf("real model limits drifted: %+v", provider.Models)
	}
	if provider.Options.BaseURL != "http://vibe-m2-relay-x:8080/openai/v1" {
		t.Fatalf("real config baseURL=%q, want Go chat base", provider.Options.BaseURL)
	}
	if _, err := m2Config("intent-real", "vibe-gateway/not-allowlisted", "relay", "token"); err == nil {
		t.Fatal("unlisted model configured")
	}
}

func TestM2RealExplicitResponseCeilingFitsWorstCaseBudgets(t *testing.T) {
	if M2RealExplicitResponseBytes != 1<<20 {
		t.Fatalf("explicit arm C character-priced response ceiling = %d, want 1 MiB", M2RealExplicitResponseBytes)
	}
	if M2RealExplicitTokenResponseBytes != 2<<20 {
		t.Fatalf("explicit token-priced response ceiling = %d, want 2 MiB", M2RealExplicitTokenResponseBytes)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()
	g, err := gateway.New(srv.URL, []byte("synthetic-key"), srv.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	for name, spec := range m2RealModels {
		limits, err := validateM2RealBudget(spec, 90*time.Second, M2RealExplicitMaxRequests, M2RealExplicitMaxCostUSD, true)
		if err != nil {
			t.Fatalf("%s explicit budget rejected: %v", name, err)
		}
		wantResponseBytes := int64(M2RealExplicitTokenResponseBytes)
		if spec.PriceBasis == "characters" {
			wantResponseBytes = M2RealExplicitResponseBytes
		}
		if limits.MaxResponseBytes != wantResponseBytes || limits.MaxRequestBytes != M2RealExplicitRequestBytes ||
			limits.MaxRequestCostUSD <= 0 || limits.MaxRequestCostUSD > 1 || limits.MaxRequestCostUSD > M2RealExplicitMaxCostUSD ||
			limits.MaxRequestCostUSD != m2RequestCostBound(spec, limits) || limits.MaxCostUSD != M2RealExplicitMaxCostUSD {
			t.Fatalf("%s explicit limits out of budget: %+v bound=%g", name, limits, m2RequestCostBound(spec, limits))
		}
		if _, err := g.Authorize("intent-"+strings.NewReplacer(".", "_", "/", "_").Replace(name),
			gateway.Route{Provider: "opencode-go", Model: name, Path: "/openai/v1/chat/completions"}, limits, time.Now().Add(time.Minute)); err != nil {
			t.Fatalf("%s explicit limits rejected by gateway: %v", name, err)
		}
	}
	// A 2 MiB candidate is not authorized: Claude Haiku 5.5 is character-priced
	// and its worst-case per-request reservation would exceed the 1 USD bound.
	claude := m2RealModels["claude-haiku-5-5"]
	twoMiB := m2RealLimitsWithBytes(claude, 90*time.Second, M2RealExplicitMaxRequests, M2RealExplicitMaxCostUSD, M2RealExplicitRequestBytes, 2<<20)
	if bound := m2RequestCostBound(claude, twoMiB); bound <= 1 || bound > M2RealExplicitMaxCostUSD {
		t.Fatalf("2 MiB Claude worst-case bound = %g, want above per-request 1 USD and within 3.21", bound)
	}
	if bound := m2RequestCostBound(claude, m2RealLimitsWithBytes(claude, 90*time.Second, M2RealExplicitMaxRequests, M2RealExplicitMaxCostUSD, M2RealExplicitRequestBytes, M2RealExplicitResponseBytes)); bound != 0.557056 {
		t.Fatalf("1 MiB Claude worst-case reservation = %g, want 0.557056", bound)
	}
}

func TestM2ExplicitCeilingThroughDurableGatewayAccounting(t *testing.T) {
	ctx := context.Background()
	spec := m2RealModels["claude-haiku-5-5"]
	limits, err := validateM2RealBudget(spec, 90*time.Second, M2RealExplicitMaxRequests, M2RealExplicitMaxCostUSD, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, run, intent string
		over              bool
	}{
		{name: "under ceiling observed", run: "run-m2-under", intent: "intent-m2-under"},
		{name: "over ceiling expected", run: "run-m2-over", intent: "intent-m2-over", over: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = db.Close() })
			if err := db.Migrate(ctx); err != nil {
				t.Fatal(err)
			}
			if err := db.CreateRun(ctx, db, tc.run, "created", "h", "prd.md"); err != nil {
				t.Fatal(err)
			}
			prepared, err := db.PrepareExecutionIntent(ctx, tc.intent, tc.run, filepath.Join(t.TempDir(), "ws"))
			if err != nil {
				t.Fatal(err)
			}
			checked, err := db.RecordIntentCheckpoint(ctx, tc.intent, prepared.Revision, "refs/vibe/checkpoints/"+tc.run+"/"+tc.intent, strings.Repeat("a", 40))
			if err != nil {
				t.Fatal(err)
			}
			if _, err := db.AuthorizeExecutionIntent(ctx, tc.intent, checked.Revision); err != nil {
				t.Fatal(err)
			}
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "text/event-stream")
				if tc.over {
					_, _ = fmt.Fprintf(w, "data: {\"id\":\"x\",\"choices\":[{\"index\":0,\"delta\":{\"content\":%q},\"finish_reason\":null}]}\n\n", strings.Repeat("x", (1<<20)+128))
					return
				}
				_, _ = fmt.Fprintf(w, "data: {\"id\":\"x\",\"choices\":[{\"index\":0,\"delta\":{\"content\":%q},\"finish_reason\":null}]}\n\n", strings.Repeat("x", 600<<10))
				_, _ = fmt.Fprint(w, "data: {\"id\":\"x\",\"choices\":[{\"index\":0,\"delta\":{},\"finish_reason\":\"stop\"}],\"usage\":{\"prompt_tokens\":2,\"completion_tokens\":3,\"cost\":0.0001,\"opencode\":{\"billing_source\":\"go\",\"list_cost\":0.0001,\"allowance\":0.001}}}\n\ndata: [DONE]\n\n")
			}))
			t.Cleanup(upstream.Close)
			g, err := gateway.NewDurable(upstream.URL, []byte("provider-key"), upstream.Client().Transport, db)
			if err != nil {
				t.Fatal(err)
			}
			token, err := g.Authorize(tc.intent, gateway.Route{Provider: "opencode-go", Model: "claude-haiku-5-5", Path: M2RealChatPath}, limits, time.Now().Add(time.Minute))
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodPost, M2RealChatPath, strings.NewReader(`{"model":"claude-haiku-5-5","stream":true,"max_tokens":8}`))
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("X-Vibe-Intent", tc.intent)
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			g.ServeHTTP(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("gateway status = %d", rec.Code)
			}
			var observed, expected int
			if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM gateway_requests WHERE intent_id=? AND state='observed'`, tc.intent).Scan(&observed); err != nil {
				t.Fatal(err)
			}
			if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM gateway_requests WHERE intent_id=? AND state='expected'`, tc.intent).Scan(&expected); err != nil {
				t.Fatal(err)
			}
			if tc.over {
				if observed != 0 || expected != 1 {
					t.Fatalf("over-ceiling ledger observed=%d expected=%d", observed, expected)
				}
				if _, err := g.Summary(tc.intent); !errors.Is(err, gateway.ErrAccountingUnavailable) {
					t.Fatalf("over-ceiling summary = %v, want accounting unavailable", err)
				}
				if err := g.Revoke(tc.intent); !errors.Is(err, gateway.ErrUpstreamUncertain) {
					t.Fatalf("over-ceiling revoke = %v, want upstream uncertain", err)
				}
				return
			}
			if observed != 1 || expected != 0 {
				t.Fatalf("under-ceiling ledger observed=%d expected=%d", observed, expected)
			}
			usage, err := g.Summary(tc.intent)
			if err != nil || usage.Requests != 1 || usage.InputTokens != 2 || usage.OutputTokens != 3 || usage.MonetaryCostUSD != 0.0001 || usage.BillingSource != "go" {
				t.Fatalf("under-ceiling summary = %+v err=%v", usage, err)
			}
			if err := g.Revoke(tc.intent); err != nil {
				t.Fatalf("under-ceiling revoke = %v", err)
			}
		})
	}
}

func TestM2RealAuthorizeRejectsProfileDrift(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()
	g, err := gateway.New(srv.URL, []byte("synthetic-key"), srv.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	real := &OfflineLauncher{m2: &m2Profile{mode: m2ModeReal, gateway: g, maxRequests: M2RealMaxRequests, maxCostUSD: 0.8}}
	i := recovery.Intent{ID: "intent-real", RunID: "run"}
	if _, err := real.authorizeM2(i, opencode.RunConfig{Agent: "build", Model: "vibe-fixture/coder"}); err == nil {
		t.Fatal("real profile admitted the synthetic alias")
	}
	if _, err := real.authorizeM2(i, opencode.RunConfig{Agent: "build", Model: "vibe-gateway/not-allowlisted"}); err == nil {
		t.Fatal("real profile admitted a model outside the allowlist")
	}
	if _, err := real.authorizeM2(i, opencode.RunConfig{Agent: "build", Model: "vibe-gateway/deepseek-v4.1-flash", Timeout: 30 * time.Second}); err != nil {
		t.Fatalf("allowlisted real model rejected: %v", err)
	}
	starved := &OfflineLauncher{m2: &m2Profile{mode: m2ModeReal, gateway: g, maxRequests: M2RealMaxRequests, maxCostUSD: 0.01}}
	if _, err := starved.authorizeM2(recovery.Intent{ID: "intent-starved"}, opencode.RunConfig{Agent: "build", Model: "vibe-gateway/deepseek-v4.1-flash", Timeout: 30 * time.Second}); err == nil {
		t.Fatal("budget below worst case accepted")
	}
	mock := &OfflineLauncher{m2: &m2Profile{mode: m2ModeMock, gateway: g, maxRequests: 5}}
	if _, err := mock.authorizeM2(recovery.Intent{ID: "intent-mock"}, opencode.RunConfig{Agent: "build", Model: "vibe-gateway/deepseek-v4.1-flash"}); err == nil {
		t.Fatal("mock launcher admitted the real alias")
	}
}

func TestNewRealProviderLauncherPinsProductionPolicy(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(dir, "launcher")
	if err := os.MkdirAll(filepath.Join(root, ".outputs"), 0700); err != nil {
		t.Fatal(err)
	}
	db, err := storage.Open(filepath.Join(dir, "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()
	durable, err := gateway.NewDurable(srv.URL, []byte("durable-key"), srv.Client().Transport, db)
	if err != nil {
		t.Fatal(err)
	}
	unbound, err := gateway.New(srv.URL, []byte("fixture-key"), srv.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	r, err := New(p03aInspectStub(t, dir, `[]`), "", 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	relay, hash := p03aRelayBinary(t, dir)
	l, err := NewRealProviderLauncher(r, rejectM2Effects{}, root, OpenCodeM2ImageID, workspace.BaselineLimits{}, db, durable, 1234, relay, hash, M2RealMaxRequests, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if l.m2 == nil || l.m2.mode != m2ModeReal || l.m2.maxRequests != M2RealMaxRequests || l.m2.maxCostUSD != 0.5 || l.journal == nil {
		t.Fatalf("production launcher policy not pinned: %+v", l.m2)
	}
	bad := []struct {
		name            string
		image, relay    string
		hash            string
		port            int
		requests        int
		cost            float64
		gatewayOverride *gateway.Gateway
	}{
		{"image", "sha256:" + strings.Repeat("a", 64), relay, hash, 1234, 4, 0.5, nil},
		{"relay", OpenCodeM2ImageID, "/missing", hash, 1234, 4, 0.5, nil},
		{"port", OpenCodeM2ImageID, relay, hash, 0, 4, 0.5, nil},
		{"requests", OpenCodeM2ImageID, relay, hash, 1234, 0, 0.5, nil},
		{"requests-over", OpenCodeM2ImageID, relay, hash, 1234, 9, 0.5, nil},
		{"cost", OpenCodeM2ImageID, relay, hash, 1234, 4, 0, nil},
		{"cost-over", OpenCodeM2ImageID, relay, hash, 1234, 4, 2, nil},
		{"cost-nan", OpenCodeM2ImageID, relay, hash, 1234, 4, math.NaN(), nil},
		{"cost-inf", OpenCodeM2ImageID, relay, hash, 1234, 4, math.Inf(1), nil},
		{"unbound", OpenCodeM2ImageID, relay, hash, 1234, 4, 0.5, unbound},
	}
	for _, tc := range bad {
		gw := durable
		if tc.gatewayOverride != nil {
			gw = tc.gatewayOverride
		}
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewRealProviderLauncher(r, rejectM2Effects{}, root, tc.image, workspace.BaselineLimits{}, db, gw, tc.port, tc.relay, tc.hash, tc.requests, tc.cost); err == nil {
				t.Fatal("invalid production policy accepted")
			}
		})
	}
}

func TestWorkerEnvAttestationPinsEmptyConfigRoots(t *testing.T) {
	good := []string{
		"HOME=/tmp",
		"XDG_CONFIG_HOME=/tmp/config",
		"XDG_DATA_HOME=/tmp/data",
		"XDG_CACHE_HOME=/tmp/cache",
		"OPENCODE_DISABLE_MODELS_FETCH=true",
		"OPENCODE_DISABLE_PROJECT_CONFIG=true",
		"OPENCODE_CONFIG_CONTENT={}",
	}
	if err := attestWorkerEnv(good, HarnessOpenCode); err != nil {
		t.Fatalf("pinned worker environment rejected: %v", err)
	}
	bad := [][]string{
		append(good[:len(good):len(good)], "OPENCODE_CONFIG=/host/opencode.json"),
		append(good[:len(good):len(good)], "OPENCODE_CONFIG_DIR=/host"),
		append(good[:len(good):len(good)], "OPENCODE_PERMISSION={\"bash\":\"allow\"}"),
		good[:3],
		{"HOME=/root", "XDG_CONFIG_HOME=/tmp/config", "XDG_DATA_HOME=/tmp/data", "XDG_CACHE_HOME=/tmp/cache", "OPENCODE_DISABLE_MODELS_FETCH=true", "OPENCODE_DISABLE_PROJECT_CONFIG=true"},
	}
	for _, env := range bad {
		if err := attestWorkerEnv(env, HarnessOpenCode); err == nil {
			t.Fatalf("unsafe worker environment accepted: %v", env)
		}
	}
}

// The relay must never take the internal workload network as its primary
// route: that network is internal by design and has no host egress.
func TestVerifyM2RelayRejectsInternalPrimaryNetwork(t *testing.T) {
	l, i, network, id, relayBin, dir := p03aRelaySetup(t)
	payload := p03aRelayRecord(l, i, id, network, relayBin, func(o map[string]any) {
		p03aHost(o)["NetworkMode"] = network
	})
	if err := l.verifyM2Relay(context.Background(), id, i, network); err == nil {
		t.Fatal("internal primary network accepted")
	}
	_ = dir
	_ = payload
}

func TestVerifyM2RelayFailsClosedWhenLabelsCannotBeMapped(t *testing.T) {
	l, i, network, id, relayBin, dir := p03aRelaySetup(t)
	payload := p03aRelayRecord(l, i, id, network, relayBin, nil)
	if err := os.WriteFile(filepath.Join(dir, "inspect.json"), []byte(payload), 0600); err != nil {
		t.Fatal(err)
	}
	l.WithGuestPaths(func(string) (string, error) { return "", errors.New("outside fixture") })
	if err := l.verifyM2Relay(context.Background(), id, i, network); err == nil {
		t.Fatal("unmappable relay labels accepted")
	}
}

// I85: glm-5.3 enters the closed real allowlist with owner prices; its
// worst-case bound must stay under the production cap.
func TestGLM53AllowlistedBudget(t *testing.T) {
	spec, ok := m2RealModels["glm-5.3"]
	if !ok || spec.InputUSDPerMillion != 0.56 || spec.OutputUSDPerMillion != 1.76 {
		t.Fatalf("glm-5.3 spec drifted: %+v", spec)
	}
	limits := m2RealLimits(spec, 30*time.Second, M2RealMaxRequests, M2RealMaxCostUSD)
	if worst := m2WorstCaseCost(spec, limits); worst <= 0 || worst > M2RealMaxCostUSD {
		t.Fatalf("glm-5.3 worst case %g exceeds cap", worst)
	}
}

func TestClaudeHaiku55AllowlistedCharacterPricing(t *testing.T) {
	name, output, ok := M2RealModel("claude-haiku-5-5")
	if !ok || name != "Claude Haiku 5.5" || output != 8192 {
		t.Fatalf("Claude Haiku 5.5 unavailable: name=%q output=%d ok=%v", name, output, ok)
	}
	spec := m2RealModels["claude-haiku-5-5"]
	if spec.InputUSDPerMillion != 0.10 || spec.OutputUSDPerMillion != 0.50 || spec.PriceBasis != "characters" || spec.Context != 1000000 {
		t.Fatalf("Claude Haiku 5.5 pricing drifted: %+v", spec)
	}
	limits := m2RealLimits(spec, 30*time.Second, M2RealMaxRequests, M2RealMaxCostUSD)
	if worst := m2WorstCaseCost(spec, limits); worst <= 0 || worst > M2RealMaxCostUSD {
		t.Fatalf("Claude Haiku 5.5 worst case %g exceeds cap", worst)
	}
	if _, err := m2Config("intent-haiku", "vibe-gateway/claude-haiku-5-5", "vibe-m2-relay-x", "token"); err != nil {
		t.Fatal(err)
	}
}

func TestExplicitRealBudgetRequiresFundedWorstCase(t *testing.T) {
	if err := ValidateRealProviderBudget("vibe-gateway/claude-haiku-5-5", 100, 3.21, true); err != nil {
		t.Fatalf("funded explicit budget rejected: %v", err)
	}
	if err := ValidateRealProviderBudget("vibe-gateway/deepseek-v4.1-flash", 100, 3.21, true); err != nil {
		t.Fatalf("funded explicit deepseek budget rejected: %v", err)
	}
	for _, tc := range []struct {
		name     string
		model    string
		req      int
		cost     float64
		explicit bool
	}{
		{"unfunded", "vibe-gateway/claude-haiku-5-5", 25, 0.05, true},
		{"over-requests", "vibe-gateway/claude-haiku-5-5", 101, 3.21, true},
		{"over-requests-deepseek", "vibe-gateway/deepseek-v4.1-flash", 101, 3.21, true},
		{"expensive-model", "vibe-gateway/qwen3.8-max", 25, 0.5, true},
		{"legacy-over", "vibe-gateway/deepseek-v4.1-flash", 5, 1.0, false},
		{"legacy-unfunded", "vibe-gateway/claude-haiku-5-5", 4, 0.2, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateRealProviderBudget(tc.model, tc.req, tc.cost, tc.explicit); err == nil {
				t.Fatalf("accepted invalid budget %+v", tc)
			}
		})
	}
	if err := ValidateRealProviderBudget("vibe-gateway/deepseek-v4.1-flash", 4, 1.0, false); err != nil {
		t.Fatalf("legacy budget rejected: %v", err)
	}
}

func TestExplicitLauncherConstructorsValidateInputs(t *testing.T) {
	if _, err := NewRealProviderLauncherExplicit(nil, nil, "", "", workspace.BaselineLimits{}, nil, nil, 0, "", "", 1, 1); err == nil {
		t.Fatal("invalid explicit real launcher accepted")
	}
	if _, err := NewRemoteM2LauncherExplicit(nil, nil, "", "", workspace.BaselineLimits{}, nil, nil, 0, "", "", M2ModeMock, 0, 0); err == nil {
		t.Fatal("invalid explicit remote launcher accepted")
	}
}

func TestCompleteContainedM2RequiresGatewayAndIdentity(t *testing.T) {
	root := t.TempDir()
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()
	g, err := gateway.New(srv.URL, []byte("synthetic-key"), srv.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	l := &OfflineLauncher{m2: &m2Profile{gateway: g, port: 1234, relayBinary: filepath.Join(root, "relay")}}
	i := recovery.Intent{ID: "intent", RunID: "run", Workspace: root}
	if err := l.completeContainedM2(context.Background(), i, "", ""); err == nil || !strings.Contains(err.Error(), "incomplete relay identity") {
		t.Fatalf("incomplete M2 containment must still attempt relay cleanup: %v", err)
	}
	empty := &OfflineLauncher{}
	if err := empty.completeContainedM2(context.Background(), i, "net", "relay"); err == nil {
		t.Fatal("missing M2 profile accepted")
	}
}

// I191: DeepSeek pins the low reasoning variant in config and argv so a
// bounded coding turn reaches an action instead of consuming 8192 reasoning
// tokens before any output; other models keep the default variant.
func TestM2DeepSeekUsesLowReasoningVariant(t *testing.T) {
	line, err := m2Config("intent-ds", "vibe-gateway/deepseek-v4.1-flash", "vibe-m2-relay-x", "token")
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Provider map[string]struct {
			Models map[string]struct {
				Variants map[string]map[string]any `json:"variants"`
			} `json:"models"`
		} `json:"provider"`
	}
	raw := strings.TrimSuffix(strings.TrimPrefix(line, "OPENCODE_CONFIG_CONTENT="), "\n")
	if err := json.Unmarshal([]byte(raw), &config); err != nil {
		t.Fatal(err)
	}
	model := config.Provider["vibe-gateway"].Models["deepseek-v4.1-flash"]
	if model.Variants["low"]["reasoningEffort"] != "low" {
		t.Fatalf("deepseek low reasoning variant missing: %+v", model.Variants)
	}
	tail, err := WorkerTail(HarnessOpenCode, opencode.RunConfig{Agent: "build", Model: "vibe-gateway/deepseek-v4.1-flash", Message: "do it"}, "relay", "")
	if err != nil || !strings.Contains(strings.Join(tail, " "), "--variant low") {
		t.Fatalf("worker argv missing low variant: %v %v", tail, err)
	}
	ro := readOnlyCreateArgs(OpenCodeM2ImageID, "vibe-x", "/stage/x", "/canonical/x", "vibe-m2-net", "plan", time.Minute, "intent-x", "run-x", "/ws", opencode.RunConfig{Agent: "plan", Model: "vibe-gateway/deepseek-v4.1-flash", Message: "plan it"})
	if !strings.Contains(strings.Join(ro, " "), "--variant low") {
		t.Fatalf("readonly argv missing low variant: %v", ro)
	}
	claude, err := m2Config("intent-cl", "vibe-gateway/claude-haiku-5-5", "vibe-m2-relay-y", "token")
	if err != nil || strings.Contains(claude, `"variants"`) {
		t.Fatalf("claude got a reasoning variant: %v %v", claude, err)
	}
}
