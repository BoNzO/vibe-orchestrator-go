package runtimeauthority

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestGuestSessionRoundTrip(t *testing.T) {
	store, req, r, token := sessionStore(t)
	cmd := exec.Command(os.Args[0], "-test.run=TestGuestSessionHelper")
	cmd.Env = append(os.Environ(), "GO_WANT_GUEST_HELPER=1")
	session, err := StartHostSession(cmd, store)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = session.Close() }()
	guest := Guest{DomainRoot: req.DomainRoot, Journal: req.Journal, VMName: req.VMName, MachineID: req.MachineID, InstanceID: req.InstanceID, Epoch: r.Epoch, Token: token}
	if err := session.Check(context.Background(), guest); err != nil {
		t.Fatal(err)
	}
}

func TestGuestSessionHelper(t *testing.T) {
	if os.Getenv("GO_WANT_GUEST_HELPER") != "1" {
		return
	}
	if err := ServeGuestSession(os.Stdin, os.Stdout); err != nil {
		os.Exit(2)
	}
	os.Exit(0)
}

func TestGuestSessionRejectsMalformedRequest(t *testing.T) {
	var out bytes.Buffer
	if err := ServeGuestSession(strings.NewReader("{}\n"), &out); err == nil {
		t.Fatal("malformed check accepted")
	}
}

func TestSSHGuestCommandKeepsTokenOutOfArgv(t *testing.T) {
	cmd, err := SSHGuestCommand("/usr/bin/podman", "vibe-exp", "/usr/local/bin/vibe", "controller", "--plan", "/run/plan.json")
	if err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(cmd.Args, " ")
	if strings.Contains(joined, "token") || strings.Contains(joined, "secret") {
		t.Fatalf("token material in argv: %s", joined)
	}
	if !strings.Contains(joined, "machine ssh vibe-exp -- /usr/local/bin/vibe controller") {
		t.Fatalf("unexpected SSH argv: %s", joined)
	}
	for _, env := range cmd.Env {
		if strings.Contains(env, "TOKEN") || strings.Contains(env, "SECRET") {
			t.Fatalf("token material in environment: %s", env)
		}
	}
}

func TestServeGuestSessionAcknowledgesCorrelatedCheck(t *testing.T) {
	var out bytes.Buffer
	input := `{"op":"check","guest":{"Token":"t"}}` + "\n"
	if err := ServeGuestSession(strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	var msg sessionMessage
	if err := json.Unmarshal(out.Bytes(), &msg); err != nil || !msg.OK || msg.Op != "check" {
		t.Fatalf("reply: %s %v", out.String(), err)
	}
}

func TestSSHGuestCommandRejectsInjection(t *testing.T) {
	if _, err := SSHGuestCommand("/usr/bin/podman", "-oProxyCommand=x", "vibe"); err == nil {
		t.Fatal("option injection accepted")
	}
}

func TestRealObserverProbesFailClosedWithoutCommands(t *testing.T) {
	_ = NewRealPodmanObserver("/usr/bin/false")
	if _, err := realProcessProbe(context.Background(), "definitely-no-such-vm"); err != nil {
		t.Fatalf("process probe should read the host table: %v", err)
	}
	if _, err := realSocketProbe("/usr/bin/false")(context.Background(), "vm"); err == nil {
		t.Fatal("socket probe did not fail closed")
	}
	if _, err := realWorkerProbe("/usr/bin/false", "", "")(context.Background(), "vm"); err == nil {
		t.Fatal("worker probe did not fail closed")
	}
	if _, err := realRestartProbe("/usr/bin/false", "", "", func(context.Context, string) (bool, error) { return true, nil })(context.Background(), "vm"); err == nil {
		t.Fatal("restart probe did not fail closed")
	}
}
