//nolint:testpackage // command entry regression
package cli

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuthorityStdioRoutesToGuest(t *testing.T) {
	var out, stderr bytes.Buffer
	missing := filepath.Join(t.TempDir(), "guest.json")
	code := Run([]string{"offline", "run-plan", "--authority-stdio", "--authority-config", missing}, &out, &stderr)
	if code == 0 || !strings.Contains(stderr.String(), missing) || out.Len() != 0 {
		t.Fatalf("guest route not reached: %d %q %q", code, out.String(), stderr.String())
	}
}

func TestAuthorityStdioRejectsMixedLocalOptions(t *testing.T) {
	for _, args := range [][]string{
		{"run-plan", "--authority-stdio"},
		{"run-plan", "--authority-config", "missing"},
		{"execute", "--authority-stdio", "--authority-config", "missing"},
		{"run-plan", "--authority-stdio", "--authority-config", "missing", "--db", "local.db"},
	} {
		var out, stderr bytes.Buffer
		if code := Run(append([]string{"offline"}, args...), &out, &stderr); code == 0 || !strings.Contains(stderr.String(), "exclusively") || out.Len() != 0 {
			t.Fatalf("mixed mode accepted: %v", args)
		}
	}
}
