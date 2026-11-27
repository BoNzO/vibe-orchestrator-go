package podmanruntime_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
)

const id = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func fixture(t *testing.T, connection string) (*podmanruntime.Runtime, string) {
	t.Helper()
	d := t.TempDir()
	bin := filepath.Join(d, "podman")
	script := `#!/bin/sh
set -eu
cd "$(dirname "$0")"
if [ "$1" = --connection ]; then
  test "$2" = dedicated
  shift 2
else
  test "$1" = --remote=false
  shift
fi
printf '%s\n' "$*" >> calls
case "$1" in
 info) if [ -e rootful ]; then echo false; elif [ -e diagnostic ]; then echo true; echo partial >&2; else echo true; fi ;;
 ps) if [ -e slow ]; then exec sleep 10; fi; test "$*" = 'ps --all --quiet --no-trunc --sync'; cat ids ;;
 container) test "$2" = inspect; cat state ;;
 update) test "$2" = --restart=no; test ! -e failupdate; cp updated state ;;
 unpause) test ! -e failunpause; cp updated state ;;
 stop) test "$2" = --time; test "$3" = 2; test ! -e failstop; if [ ! -e sticky ]; then cp stopped state; fi ;;
 *) exit 9 ;;
esac
`
	write(t, bin, script)
	if err := os.Chmod(bin, 0700); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(d, "ids"), id+"\n")
	state(t, d, "state", "running", "no", true, false, 42, true)
	state(t, d, "updated", "running", "no", true, false, 42, true)
	state(t, d, "stopped", "exited", "no", false, false, 0, true)
	r, err := podmanruntime.New(bin, connection, 15*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	return r.WithLedger(&testLedger{}), d
}
func write(t *testing.T, p, s string) {
	t.Helper()
	if err := os.WriteFile(p, []byte(s), 0600); err != nil {
		t.Fatal(err)
	}
}
func state(t *testing.T, d, file, status, policy string, running, paused bool, pid int, managed bool) {
	t.Helper()
	label := "1"
	if !managed {
		label = "0"
	}
	obj := []any{map[string]any{"Id": id, "Pod": "", "State": map[string]any{"Status": status, "Running": running, "Paused": paused, "Restarting": false, "Pid": pid}, "Config": map[string]any{"Labels": map[string]string{"io.vibe.managed": label, "io.vibe.intent": "intent", "io.vibe.run": "run", "io.vibe.workspace": "/workspace"}}, "HostConfig": map[string]any{"RestartPolicy": map[string]string{"Name": policy}}}}
	data, err := json.Marshal(obj)
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(d, file), string(data))
}
func workers(t *testing.T, r *podmanruntime.Runtime, n int) []recovery.Worker {
	t.Helper()
	w, err := r.Inventory(context.Background())
	if err != nil || len(w) != n {
		t.Fatalf("workers=%v error=%v", w, err)
	}
	return w
}
func TestStopAndInventory(t *testing.T) {
	r, d := fixture(t, "dedicated")
	state(t, d, "state", "running", "always", true, false, 42, true)
	w := workers(t, r, 1)[0]
	if w != (recovery.Worker{ID: id, IntentID: "intent", RunID: "run", Workspace: "/workspace"}) {
		t.Fatal(w)
	}
	if err := r.Stop(context.Background(), w); err != nil {
		t.Fatal(err)
	}
	workers(t, r, 0)
	if err := r.Stop(context.Background(), w); err != nil {
		t.Fatal(err)
	}
	calls, err := os.ReadFile(filepath.Join(d, "calls"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(calls), "update --restart=no "+id) || strings.Count(string(calls), "stop --time 2 ") != 1 {
		t.Fatal(string(calls))
	}
}
func TestPausedAndRestartable(t *testing.T) {
	r, d := fixture(t, "")
	state(t, d, "state", "paused", "no", true, true, 42, true)
	w := workers(t, r, 1)[0]
	if err := r.Stop(context.Background(), w); err != nil {
		t.Fatal(err)
	}
	workers(t, r, 0)
	state(t, d, "state", "exited", "always", false, false, 0, true)
	state(t, d, "updated", "exited", "no", false, false, 0, true)
	w = workers(t, r, 1)[0]
	if err := r.Stop(context.Background(), w); err != nil {
		t.Fatal(err)
	}
	workers(t, r, 0)
	write(t, filepath.Join(d, "ids"), "")
	workers(t, r, 0)
}
func TestRejectInventory(t *testing.T) {
	for _, scenario := range []string{"unknown", "duplicate", "short", "malformed", "missing", "transitional", "inconsistent", "policy", "pod", "command", "large", "rootful", "diagnostic"} {
		t.Run(scenario, func(t *testing.T) {
			r, d := fixture(t, "")
			p := filepath.Join(d, "state")
			switch scenario {
			case "unknown":
				state(t, d, "state", "exited", "no", false, false, 0, false)
			case "duplicate":
				write(t, filepath.Join(d, "ids"), id+"\n"+id)
			case "short":
				write(t, filepath.Join(d, "ids"), "aaaa")
			case "malformed":
				write(t, p, "not JSON")
			case "missing":
				write(t, p, `[{"Id":"`+id+`"}]`)
			case "transitional":
				state(t, d, "state", "stopping", "no", true, false, 42, true)
			case "inconsistent":
				state(t, d, "state", "exited", "no", false, false, 42, true)
			case "policy":
				state(t, d, "state", "running", "weird", true, false, 42, true)
			case "pod":
				data, err := os.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				write(t, p, strings.Replace(string(data), `"Pod":""`, `"Pod":"abc"`, 1))
			case "command":
				if err := os.Remove(p); err != nil {
					t.Fatal(err)
				}
			case "rootful", "diagnostic":
				write(t, filepath.Join(d, scenario), "")
			case "large":
				write(t, p, strings.Repeat("x", (8<<20)+1))
			}
			if w, err := r.Inventory(context.Background()); err == nil || w != nil {
				t.Fatalf("expected fail closed: %v %v", w, err)
			}
		})
	}
}
func TestStopRejectsUncertainty(t *testing.T) {
	for _, scenario := range []string{"identity", "unknown", "state", "update", "unpause", "stop", "sticky", "changed", "inspect", "cancel"} {
		t.Run(scenario, func(t *testing.T) {
			r, d := fixture(t, "")
			w := workers(t, r, 1)[0]
			ctx := context.Background()
			switch scenario {
			case "identity":
				w.RunID = "wrong"
			case "unknown":
				state(t, d, "state", "running", "no", true, false, 42, false)
			case "state":
				state(t, d, "state", "unknown", "no", true, false, 42, true)
			case "update":
				state(t, d, "state", "running", "always", true, false, 42, true)
				write(t, filepath.Join(d, "failupdate"), "")
			case "unpause":
				state(t, d, "state", "paused", "no", true, true, 42, true)
				write(t, filepath.Join(d, "failunpause"), "")
			case "stop", "sticky":
				file := "failstop"
				if scenario == "sticky" {
					file = "sticky"
				}
				write(t, filepath.Join(d, file), "")
			case "changed":
				p := filepath.Join(d, "stopped")
				b, err := os.ReadFile(p)
				if err != nil {
					t.Fatal(err)
				}
				write(t, p, strings.Replace(string(b), `"io.vibe.run":"run"`, `"io.vibe.run":"wrong"`, 1))
			case "inspect":
				write(t, filepath.Join(d, "stopped"), "bad")
			case "cancel":
				c, cancel := context.WithCancel(ctx)
				cancel()
				ctx = c
			}
			if err := r.Stop(ctx, w); err == nil {
				t.Fatal("expected stop failure")
			}
		})
	}
}
func TestConfig(t *testing.T) {
	for _, v := range []struct {
		binary, connection string
		timeout            time.Duration
	}{{"podman", "", time.Minute}, {"/usr/bin/podman", "-bad", time.Minute}, {"/usr/bin/podman", "", time.Second}, {"/usr/bin/podman", "", 6 * time.Minute}} {
		if _, err := podmanruntime.New(v.binary, v.connection, v.timeout); err == nil {
			t.Fatal("accepted invalid config")
		}
	}
}

func TestInventoryDeadline(t *testing.T) {
	r, d := fixture(t, "")
	write(t, filepath.Join(d, "slow"), "")
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if w, err := r.Inventory(ctx); err == nil || w != nil {
		t.Fatalf("expected deadline failure: %v %v", w, err)
	}
}
