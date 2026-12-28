package verification

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestPodmanRuntimeUsesControlledParallelismAndProgressTelemetry pins the R4
// verification timeout remediation: verification containers use the VM's
// available CPUs in a bounded way instead of a single serialized CPU, and a
// sanitized per-check telemetry record is persisted even when the final
// manifest cannot be produced.
func TestPodmanRuntimeUsesControlledParallelismAndProgressTelemetry(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(root, 0o700); err != nil {
		t.Fatal(err)
	}
	work := t.TempDir()
	image := "sha256:" + strings.Repeat("a", 64)
	id := strings.Repeat("b", 64)
	ledger := &testLedger{}
	mounted := ""
	command := func(_ context.Context, _ []string, args ...string) ([]byte, []byte, int, error) {
		if args[0] == "rm" {
			return nil, nil, 0, nil
		}
		if args[0] == "container" {
			raw := fmt.Sprintf(`[{"Id":%q,"Image":%q,"State":{"Status":"exited","ExitCode":0},"HostConfig":{"NetworkMode":"none","ReadonlyRootfs":true,"Privileged":false,"SecurityOpt":["no-new-privileges"],"RestartPolicy":{"Name":"no"}},"Mounts":[{"Type":"bind","Source":%q,"Destination":"/work","RW":false}]}]`, id, image, mounted)
			return []byte(raw), nil, 0, nil
		}
		for i, a := range args {
			if a == "--cidfile" && i+1 < len(args) {
				if err := os.WriteFile(strings.Replace(args[i+1], "/fence", root, 1), []byte(id), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if a == "-v" && i+1 < len(args) && strings.HasSuffix(args[i+1], ":/work:ro") {
				mounted = strings.TrimSuffix(args[i+1], ":/work:ro")
			}
		}
		return []byte("ok\n"), nil, 0, nil
	}
	mapper := func(path string) (string, error) {
		rel, err := filepath.Rel(root, path)
		if err != nil || strings.HasPrefix(rel, "..") {
			return "", fmt.Errorf("outside root")
		}
		return filepath.Join("/fence", rel), nil
	}
	rt, err := NewTransportPodmanRuntime("/usr/bin/podman", image, ledger, command, root, mapper)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	origCommand := command
	rt.run = func(ctx context.Context, env []string, args ...string) ([]byte, []byte, int, error) {
		if args[0] != "rm" && args[0] != "container" {
			got = append([]string(nil), args...)
		}
		return origCommand(ctx, env, args...)
	}
	if _, err := rt.Run(context.Background(), RuntimeRequest{
		Command: []string{"go", "test", "./..."}, CheckID: "p1-task-test", WorkDir: work,
		Timeout: 10 * time.Second, MaxOutputBytes: 64, Binding: "vadm_bench",
	}); err != nil {
		t.Fatal(err)
	}
	joined := strings.Join(got, " ")
	for _, want := range []string{"--cpus=2", "--memory=3072m", "--tmpfs=/go-cache:rw,size=1536m,exec,nosuid,nodev", "--env=GOMAXPROCS=2", "--env=GOFLAGS=-p=2", "--network=none", "--read-only", "--cap-drop=ALL", "--security-opt=no-new-privileges"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing %q in verification container args: %s", want, joined)
		}
	}
	telemetry, err := os.ReadFile(filepath.Join(root, "verification-telemetry.jsonl"))
	if err != nil {
		t.Fatalf("verification telemetry missing: %v", err)
	}
	text := string(telemetry)
	for _, want := range []string{`"admission_id":"vadm_bench"`, `"check_id":"p1-task-test"`, `"phase":"completed"`, `"deadline_unix"`, `"duration_ms"`, `"exit_code":0`, `"classification":"passed"`, `"container_status":"exited"`, `"cleanup":"removed"`} {
		if !strings.Contains(text, want) {
			t.Fatalf("telemetry missing %s: %s", want, text)
		}
	}
}

func TestPodmanRuntimeTimeoutTelemetryPersistsWithoutManifest(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(root, 0o700); err != nil {
		t.Fatal(err)
	}
	work := t.TempDir()
	ledger := &testLedger{}
	rt, err := NewPodmanRuntime("/usr/bin/podman", "sha256:"+strings.Repeat("a", 64), ledger)
	if err != nil {
		t.Fatal(err)
	}
	// Use a private scratch root to capture telemetry without a transport mapper.
	rt.scratchRoot = root
	rt.setCommand(func(ctx context.Context, _ []string, _ ...string) ([]byte, []byte, int, error) {
		<-ctx.Done()
		return nil, nil, -1, ctx.Err()
	})
	_, err = rt.Run(context.Background(), RuntimeRequest{
		Command: []string{"go", "test", "./..."}, CheckID: "p1-task-test", WorkDir: work,
		Timeout: 30 * time.Millisecond, MaxOutputBytes: 64, Binding: "vadm_timeout",
	})
	if err == nil || !strings.Contains(err.Error(), "context deadline exceeded") || ledger.quarantines != 1 || ledger.observes != 0 {
		t.Fatalf("timeout did not fail closed: err=%v ledger=%+v", err, ledger)
	}
	raw, err := os.ReadFile(filepath.Join(root, "verification-telemetry.jsonl"))
	if err != nil {
		t.Fatalf("timeout telemetry missing: %v", err)
	}
	text := string(raw)
	for _, want := range []string{`"admission_id":"vadm_timeout"`, `"check_id":"p1-task-test"`, `"classification":"runtime_timeout"`, `"error_class":"context_deadline_exceeded"`, `"exit_code":-1`, `"deadline_unix"`} {
		if !strings.Contains(text, want) {
			t.Fatalf("timeout telemetry missing %s: %s", want, text)
		}
	}
}

// A timed-out check retains its uncertain ledger state even when a bounded
// post-deadline inspect finds a container or reports that it exited.
func TestPodmanRuntimeDeadlineDiagnosisDoesNotSettle(t *testing.T) {
	for _, tc := range []struct {
		name, status                string
		oom, writeCID, inspectFails bool
		want                        string
	}{
		{name: "running", status: "running", writeCID: true, want: "running"},
		{name: "exited", status: "exited", writeCID: true, want: "exited"},
		{name: "oom", status: "exited", oom: true, writeCID: true, want: "oom_killed"},
		{name: "missing_identity", want: "identity_unavailable"},
		{name: "inspect_failed", writeCID: true, inspectFails: true, want: "inspect_unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			ledger := &testLedger{}
			rt, err := NewPodmanRuntime("/usr/bin/podman", "sha256:"+strings.Repeat("a", 64), ledger)
			if err != nil {
				t.Fatal(err)
			}
			rt.scratchRoot = root
			id := strings.Repeat("b", 64)
			inspected := false
			rt.setCommand(func(ctx context.Context, _ []string, args ...string) ([]byte, []byte, int, error) {
				if args[0] == "container" {
					inspected = true
					if ctx.Err() != nil {
						t.Fatalf("inspect used cancelled check context: %v", ctx.Err())
					}
					if tc.inspectFails {
						return nil, nil, 1, fmt.Errorf("inspect failed")
					}
					raw := fmt.Sprintf(`[{"Id":%q,"State":{"Status":%q,"OOMKilled":%v}}]`, id, tc.status, tc.oom)
					return []byte(raw), nil, 0, nil
				}
				if args[0] != "run" {
					t.Fatalf("unexpected command %v", args)
				}
				if tc.writeCID {
					for i, v := range args {
						if v == "--cidfile" {
							if err := os.WriteFile(args[i+1], []byte(id), 0600); err != nil {
								t.Fatal(err)
							}
							break
						}
					}
				}
				<-ctx.Done()
				return nil, nil, -1, ctx.Err()
			})
			parent, cancel := context.WithTimeout(context.Background(), 35*time.Millisecond)
			defer cancel()
			_, err = rt.runCheck(parent, RuntimeRequest{Command: []string{"go", "test", "./..."}, CheckID: "p1-go-test", WorkDir: t.TempDir(), Timeout: time.Second, Binding: "vadm_r12"})
			if err == nil || ledger.quarantines != 1 || ledger.observes != 0 {
				t.Fatalf("must remain uncertain: err=%v ledger=%+v", err, ledger)
			}
			raw, err := os.ReadFile(filepath.Join(root, "verification-telemetry.jsonl"))
			if err != nil {
				t.Fatal(err)
			}
			var docs []runtimeTelemetry
			for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
				var d runtimeTelemetry
				if err := json.Unmarshal([]byte(line), &d); err != nil {
					t.Fatal(err)
				}
				docs = append(docs, d)
			}
			if len(docs) != 2 {
				t.Fatalf("telemetry entries=%d", len(docs))
			}
			got := docs[1]
			if got.Classification != "runtime_timeout" || got.DiagnosticStatus != tc.want || got.IdentityPresent != tc.writeCID || inspected != tc.writeCID {
				t.Fatalf("diagnosis: %+v inspected=%v", got, inspected)
			}
			effective, err := time.Parse(time.RFC3339Nano, got.EffectiveDeadlineUTC)
			if err != nil {
				t.Fatal(err)
			}
			parentDeadline, _ := parent.Deadline()
			if effective.After(parentDeadline.Add(time.Millisecond)) {
				t.Fatalf("effective deadline %v exceeds parent %v", effective, parentDeadline)
			}
		})
	}
}
