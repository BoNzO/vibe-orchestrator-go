package podmanruntime

import (
	"strings"
	"testing"
)

func TestDiagnosticIsBoundedAndSecretFree(t *testing.T) {
	if got := diagnostic("  unknown   flag: --dir \n"); got != ": unknown flag: --dir" {
		t.Fatalf("got %q", got)
	}
	long := diagnostic(strings.Repeat("x", 500))
	if len(long) != 202 {
		t.Fatalf("len=%d", len(long))
	}
	leak := diagnostic("boom OPENCODE_CONFIG_CONTENT={\"key\":\"s\"}")
	if strings.Contains(leak, "key") {
		t.Fatalf("leak: %q", leak)
	}
	if diagnostic("") != "" {
		t.Fatal("empty stderr must stay empty")
	}
}
