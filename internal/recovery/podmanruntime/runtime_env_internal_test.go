package podmanruntime

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRuntimeEnvFileUsesAnonymousDescriptor(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "podman")
	script := `#!/bin/sh
set -eu
case "$*" in *synthetic-worker-token*) exit 13;; esac
case "$*" in *--env-file=/dev/fd/3*) ;; *) exit 14;; esac
read -r value </dev/fd/3
test "$value" = 'OPENCODE_CONFIG_CONTENT={"apiKey":"synthetic-worker-token"}'
printf '%s' ok
`
	if err := os.WriteFile(bin, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	r, err := New(bin, "dedicated", 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	out, err := r.commandWithEnvFile(context.Background(), "OPENCODE_CONFIG_CONTENT={\"apiKey\":\"synthetic-worker-token\"}\n", "create", "--env-file=/dev/fd/3", "fixture")
	if err != nil || strings.TrimSpace(string(out)) != "ok" {
		t.Fatalf("anonymous env-file failed: %q %v", out, err)
	}
}
