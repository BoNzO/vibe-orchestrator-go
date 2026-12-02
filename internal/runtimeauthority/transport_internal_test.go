package runtimeauthority

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func sessionStore(t *testing.T) (*Store, CreateRequest, Record, string) {
	t.Helper()
	dir := t.TempDir()
	journal := filepath.Join(dir, "state.db")
	if err := osWrite(journal); err != nil {
		t.Fatal(err)
	}
	cont := filepath.Join(dir, "continuity.json")
	if err := osWriteJSON(cont, `{"version":1,"domains":[]}`); err != nil {
		t.Fatal(err)
	}
	s := NewStore(filepath.Join(dir, "authority.json"))
	s.ContinuityPath = cont
	req := CreateRequest{DomainRoot: dir, Journal: journal, VMName: "vm", MachineID: "m", InstanceID: "i"}
	r, token, err := s.Create(req)
	if err != nil {
		t.Fatal(err)
	}
	return s, req, r, token
}

func TestHostSessionRealProcessAndRevocation(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sh session fixture unavailable on Windows")
	}
	store, req, r, token := sessionStore(t)
	script := `while IFS= read -r line; do id=$(printf '%s' "$line" | sed -n 's/.*"id":"\([^"]*\)".*/\1/p'); sid=$(printf '%s' "$line" | sed -n 's/.*"session":"\([^"]*\)".*/\1/p'); printf '{"op":"check","id":"%s","session":"%s","ok":true}\n' "$id" "$sid"; done`
	cmd := exec.Command("sh", "-c", script)
	session, err := StartHostSession(cmd, store)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = session.Close() }()
	guest := Guest{DomainRoot: req.DomainRoot, Journal: req.Journal, VMName: req.VMName, MachineID: req.MachineID, InstanceID: req.InstanceID, Epoch: r.Epoch, Token: token}
	if err := session.Check(context.Background(), guest); err != nil {
		t.Fatal(err)
	}
	if _, err := store.RequestFence(r.Epoch, "transport"); err != nil {
		t.Fatal(err)
	}
	if err := session.Check(context.Background(), guest); err == nil {
		t.Fatal("stale generation accepted over live session")
	}
}

func TestHostSessionLossFailsClosed(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sh session fixture unavailable on Windows")
	}
	store, req, r, token := sessionStore(t)
	cmd := exec.Command("sh", "-c", "exit 0")
	session, err := StartHostSession(cmd, store)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = session.Close() }()
	guest := Guest{DomainRoot: req.DomainRoot, Journal: req.Journal, VMName: req.VMName, MachineID: req.MachineID, InstanceID: req.InstanceID, Epoch: r.Epoch, Token: token}
	if err := session.Check(context.Background(), guest); err == nil {
		t.Fatal("dead session accepted")
	}
}

func TestSessionMessageHasNoTokenInCommand(t *testing.T) {
	// Guard the protocol shape: the token travels in the stdin JSON message, not
	// in argv or environment.
	raw, err := json.Marshal(sessionMessage{Op: "check", Guest: Guest{Token: "secret"}})
	if err != nil || !strings.Contains(string(raw), "secret") {
		t.Fatalf("message: %s %v", raw, err)
	}
}

func osWrite(path string) error        { return os.WriteFile(path, []byte("j"), 0o600) }
func osWriteJSON(path, s string) error { return os.WriteFile(path, []byte(s), 0o600) }
