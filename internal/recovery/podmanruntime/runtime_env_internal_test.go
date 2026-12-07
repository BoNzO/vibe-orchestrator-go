package podmanruntime

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRuntimeEnvFileUsesPrivateTempFile(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "podman")
	seen := filepath.Join(root, "seen")
	script := `#!/bin/sh
set -eu
case "$*" in *synthetic-worker-token*) exit 13;; esac
for a in "$@"; do
  case "$a" in
    --env-file=*)
      f="${a#--env-file=}"
      [ -f "$f" ] || exit 12
      grep -q 'OPENCODE_CONFIG_CONTENT={"apiKey":"synthetic-worker-token"}' "$f" || exit 13
      [ "$(stat -f %Lp "$f")" = "600" ] || exit 16
      printf '%s' "$f" > ` + seen + `
      printf '%s' ok
      exit 0;;
  esac
done
exit 14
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
		t.Fatalf("ephemeral env-file failed: %q %v", out, err)
	}
	used, err := os.ReadFile(seen)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(strings.TrimSpace(string(used))); !os.IsNotExist(err) {
		t.Fatal("ephemeral config file must be removed after create")
	}
}
