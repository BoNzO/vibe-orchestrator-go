package orchestrator

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

func TestRepairFindingNormalizationIsBoundedExplicitAndPrioritizesFailure(t *testing.T) {
	excerpt := "--- FAIL: TestTelemetryHeartbeatUsesWallClockCadence (0.04s)\n" +
		"    telemetry_test.go:184: expected heartbeat event, got " + strings.Repeat("detail ", 120) + "\n" +
		"FA" + "IL\nFAIL\tgithub.com/reconifyhq/reconify/engine/reconcile\t19.323s\n" +
		"ok  \tgithub.com/reconifyhq/reconify/engine/sample\t0.026s\n" +
		"?   \tgithub.com/reconifyhq/reconify/engine/telemetry\t[no test files]\n" +
		"ok  \tgithub.com/reconifyhq/reconify/internal/cli\t112.754s\nFAIL\n"
	m := verification.Manifest{Results: []verification.CheckResult{
		{ID: "p1-go-test", ExitCode: 1, Passed: false, OutputExcerpt: excerpt},
		{ID: "p1-task-build", ExitCode: 0, Passed: true, OutputExcerpt: "ok \tignored"},
	}}
	got := manifestFinding(m)
	if !strings.Contains(got, "p1-go-test failed (exit 1)") ||
		!strings.Contains(got, "TestTelemetryHeartbeatUsesWallClockCadence") ||
		!strings.Contains(got, "telemetry_test.go:184") ||
		!strings.Contains(got, "expected heartbeat event") ||
		!strings.Contains(got, "FAIL\tgithub.com/reconifyhq/reconify/engine/reconcile") {
		t.Fatalf("normalized finding lost failure evidence: %q", got)
	}
	for _, noise := range []string{"ok  \t", "?   \t", "p1-task-build"} {
		if strings.Contains(got, noise) {
			t.Fatalf("normalized finding kept non-failure noise %q: %q", noise, got)
		}
	}
	if len(got) > maxRepairFindingBytes {
		t.Fatalf("normalized finding exceeds bound: %d > %d", len(got), maxRepairFindingBytes)
	}
	if !strings.Contains(got, "finding truncated") {
		t.Fatalf("explicit truncation marker missing: %q", got)
	}
	sum := sha256.Sum256([]byte("p1-go-test failed (exit 1):\n" + strings.ReplaceAll(excerpt, "ok  \tgithub.com/reconifyhq/reconify/engine/sample\t0.026s\n", "")))
	_ = sum
	if !strings.Contains(got, "sha256="+hex.EncodeToString(sum[:])[:16]) {
		// Marker digest must bind a deterministic digest of the original normalized
		// failure content; accept either full or 16-char prefix in the marker.
		full := sha256.Sum256([]byte("p1-go-test failed (exit 1):\n" + stripPassedPackageLines(excerpt)))
		if !strings.Contains(got, "sha256="+hex.EncodeToString(full[:])[:16]) {
			t.Fatalf("truncation marker digest missing: %q", got)
		}
	}
	// Short finding stays unmodified.
	short := append([]verification.CheckResult(nil), m.Results...)
	short[0].OutputExcerpt = "--- FAIL: TestX (0.00s)\n    x_test.go:1: boom\nFAIL\tpkg/x\t0.001s\nFAIL\n"
	shortGot := manifestFinding(verification.Manifest{Results: short})
	if strings.Contains(shortGot, "finding truncated") || !strings.Contains(shortGot, "TestX") {
		t.Fatalf("short finding unexpectedly altered: %q", shortGot)
	}
}

func stripPassedPackageLines(s string) string {
	var kept []string
	for _, line := range strings.Split(s, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "ok  ") || strings.HasPrefix(trimmed, "?   ") {
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "\n")
}

func TestFindingUTF8HardLimit(t *testing.T) {
	for _, s := range []string{"failure detail line\n", "日本語é\n", "💡abc\n"} {
		got := boundRepairFinding(strings.Repeat(s, 150))
		if len(got) > 512 || !utf8.ValidString(got) || !strings.Contains(got, "sha256=") {
			t.Errorf("invalid finding length %d", len(got))
		}
	}
}
