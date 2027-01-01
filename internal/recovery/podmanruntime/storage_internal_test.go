package podmanruntime

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// storageDirs returns canonical private root/runroot directories inside a
// fresh temporary base.
func storageDirs(t *testing.T) (base, root, runroot string) {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root = filepath.Join(base, "graphroot")
	runroot = filepath.Join(base, "runroot")
	for _, dir := range []string{root, runroot} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return base, root, runroot
}

func fakePodman(t *testing.T, body string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "podman")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nset -eu\n"+body+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return bin
}

// The dedicated storage flags must be global: present on every command,
// including the launcher's `start --attach`.
func TestStorageFlagsPrefixAllCommands(t *testing.T) {
	base, root, runroot := storageDirs(t)
	calls := filepath.Join(base, "calls")
	bin := fakePodman(t, "printf '%s\\n' \"$*\" >> '"+calls+"'")
	r, err := NewWithStorage(bin, "", StorageConfig{Root: root, RunRoot: runroot}, 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.command(context.Background(), "version"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	want := "--remote=false --root " + root + " --runroot " + runroot + " version"
	if strings.TrimSpace(string(got)) != want {
		t.Fatalf("command prefix = %q, want %q", strings.TrimSpace(string(got)), want)
	}

	// The attach path is built from the same prefix helper, not a private copy.
	cmd := r.execCommand(context.Background(), "start", "--attach", "container")
	wantArgs := []string{bin, "--remote=false", "--root", root, "--runroot", runroot, "start", "--attach", "container"}
	if !reflect.DeepEqual(cmd.Args, wantArgs) {
		t.Fatalf("attach args = %v, want %v", cmd.Args, wantArgs)
	}
}

func TestStorageConfigRejectsPartialAndInvalid(t *testing.T) {
	base, root, runroot := storageDirs(t)
	other := filepath.Join(base, "other")
	if err := os.Mkdir(other, 0o700); err != nil {
		t.Fatal(err)
	}
	overlap := filepath.Join(root, "run")
	if err := os.Mkdir(overlap, 0o700); err != nil {
		t.Fatal(err)
	}
	public := filepath.Join(base, "public")
	if err := os.Mkdir(public, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(public, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "link")
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	bin := fakePodman(t, "exit 0")

	for name, tc := range map[string]struct {
		storage    StorageConfig
		connection string
	}{
		"partial root":   {StorageConfig{Root: root}, ""},
		"partial run":    {StorageConfig{RunRoot: runroot}, ""},
		"relative":       {StorageConfig{Root: "root", RunRoot: "run"}, ""},
		"noncanonical":   {StorageConfig{Root: link, RunRoot: runroot}, ""},
		"public":         {StorageConfig{Root: public, RunRoot: runroot}, ""},
		"overlap":        {StorageConfig{Root: root, RunRoot: overlap}, ""},
		"same":           {StorageConfig{Root: root, RunRoot: root}, ""},
		"remote storage": {StorageConfig{Root: root, RunRoot: runroot}, "dedicated"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := NewWithStorage(bin, tc.connection, tc.storage, 30*time.Second); err == nil {
				t.Fatalf("accepted invalid storage: %+v connection=%q", tc.storage, tc.connection)
			}
		})
	}

	if _, err := NewWithStorage(bin, "", StorageConfig{}, 30*time.Second); err != nil {
		t.Fatalf("empty storage rejected: %v", err)
	}
	if _, err := NewWithStorage(bin, "", StorageConfig{Root: root, RunRoot: other}, 30*time.Second); err != nil {
		t.Fatalf("valid dedicated storage rejected: %v", err)
	}
}

func TestRequireStorageAttestsGraphRootRunRootAndRootless(t *testing.T) {
	_, root, runroot := storageDirs(t)
	cases := map[string]struct {
		output string
		ok     bool
	}{
		"match":      {root + "|" + runroot + "|true", true},
		"graphroot":  {"/wrong|" + runroot + "|true", false},
		"runroot":    {root + "|/wrong|true", false},
		"rootful":    {root + "|" + runroot + "|false", false},
		"malformed":  {"only-one-field", false},
		"rootless-0": {root + "|" + runroot + "|0", false},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			bin := fakePodman(t, "printf '%s\\n' '"+tc.output+"'")
			r, err := NewWithStorage(bin, "", StorageConfig{Root: root, RunRoot: runroot}, 30*time.Second)
			if err != nil {
				t.Fatal(err)
			}
			err = r.requireStorage(context.Background())
			if tc.ok && err != nil {
				t.Fatalf("valid attestation rejected: %v", err)
			}
			if !tc.ok && err == nil {
				t.Fatal("invalid attestation accepted")
			}
		})
	}
}
