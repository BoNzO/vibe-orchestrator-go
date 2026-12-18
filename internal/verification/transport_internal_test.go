package verification

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTransportVerifierUsesMappedSnapshot(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(root, 0700); err != nil {
		t.Fatal(err)
	}
	work := t.TempDir()
	if err := os.WriteFile(filepath.Join(work, "app.txt"), []byte("marker\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(work, "scripts"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(work, "scripts", "check"), []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("app.txt", filepath.Join(work, "link")); err != nil {
		t.Fatal(err)
	}
	image, id := "sha256:"+strings.Repeat("a", 64), strings.Repeat("b", 64)
	ledger := &testLedger{}
	var mounted string
	tamper := false
	command := func(_ context.Context, _ []string, args ...string) ([]byte, []byte, int, error) {
		if args[0] == "rm" {
			return nil, nil, 0, nil
		}
		if args[0] == "container" {
			raw := fmt.Sprintf(`[{"Id":%q,"Image":%q,"State":{"Status":"exited","ExitCode":0},"HostConfig":{"NetworkMode":"none","ReadonlyRootfs":true,"Privileged":false,"SecurityOpt":["no-new-privileges"],"RestartPolicy":{"Name":"no"}},"Mounts":[{"Type":"bind","Source":%q,"Destination":"/work","RW":false}]}]`, id, image, mounted)
			return []byte(raw), nil, 0, nil
		}
		if !contains(args, "--entrypoint=") {
			t.Fatal("image entrypoint can replace trusted command")
		}
		for n, a := range args {
			if a == "--cidfile" {
				if err := os.WriteFile(strings.Replace(args[n+1], "/fence", root, 1), []byte(id), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if a == "-v" {
				mounted = strings.TrimSuffix(args[n+1], ":/work:ro")
			}
		}
		raw, err := os.ReadFile(filepath.Join(strings.Replace(mounted, "/fence", root, 1), "app.txt"))
		if err != nil || string(raw) != "marker\n" {
			t.Fatalf("snapshot unavailable: %q %v", raw, err)
		}
		linkTarget, err := os.Readlink(filepath.Join(strings.Replace(mounted, "/fence", root, 1), "link"))
		if err != nil || linkTarget != "app.txt" {
			t.Fatalf("snapshot symlink changed: %q %v", linkTarget, err)
		}
		check := filepath.Join(strings.Replace(mounted, "/fence", root, 1), "scripts", "check")
		if info, err := os.Stat(check); err != nil || info.Mode().Perm() != 0755 {
			t.Fatalf("container check must be executable: %v %v", info, err)
		}
		if tamper {
			if err := os.WriteFile(filepath.Join(strings.Replace(mounted, "/fence", root, 1), "app.txt"), []byte("altered"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		return []byte("checked"), nil, 0, nil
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
	out, err := rt.Run(context.Background(), RuntimeRequest{Command: []string{"./scripts/check"}, WorkDir: work, Binding: "vadm_test"})
	if err != nil || out.Stdout != "checked" || ledger.observes != 1 {
		t.Fatalf("verification: %+v %v %+v", out, err, ledger)
	}
	if !strings.HasPrefix(mounted, "/fence/") {
		t.Fatalf("host path exposed to runtime: %s", mounted)
	}
	tamper = true
	if _, err := rt.Run(context.Background(), RuntimeRequest{Command: []string{"./scripts/check"}, WorkDir: work, Binding: "vadm_tampered"}); err == nil || ledger.quarantines != 1 {
		t.Fatal("altered input did not quarantine verification")
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) == 0 {
		t.Fatal("altered verification inputs were not preserved")
	}
}
