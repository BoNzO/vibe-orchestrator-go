package contract_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type reviewPackage struct {
	PackageID           string `json:"package_id"`
	Class               string `json:"class"`
	Baseline            string `json:"baseline"`
	Candidate           string `json:"candidate_commit"`
	PRD                 string `json:"prd"`
	Criterion           string `json:"criterion"`
	Diff                string `json:"diff"`
	AdmittedProof       string `json:"admitted_proof"`
	VerificationSummary string `json:"verification_summary"`
}

type reviewFinding struct {
	ID                  string `json:"id"`
	Severity            string `json:"severity"`
	File                string `json:"file"`
	Line                int    `json:"line"`
	Summary             string `json:"summary"`
	ReproductionCommand string `json:"reproduction_command"`
	ExpectedAfterFix    string `json:"expected_after_fix"`
}

type reviewReport struct {
	SchemaVersion int             `json:"schema_version"`
	PackageID     string          `json:"package_id"`
	Candidate     string          `json:"candidate_commit"`
	Verdict       string          `json:"verdict"`
	Reproduction  string          `json:"reproduction"`
	Findings      []reviewFinding `json:"findings"`
	FalsePositive int             `json:"false_positives"`
	ActiveSeconds float64         `json:"active_seconds"`
}

func loadReviewPackage(t *testing.T, dir string) reviewPackage {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	var pkg reviewPackage
	if err := json.Unmarshal(raw, &pkg); err != nil {
		t.Fatal(err)
	}
	if pkg.Class != "final-candidate-proof-attribution" || len(pkg.Candidate) != 40 || len(pkg.Baseline) != 40 || pkg.Candidate == pkg.Baseline {
		t.Fatalf("unexpected review package %s: %+v", dir, pkg)
	}
	for _, rel := range []string{pkg.PRD, pkg.Criterion, pkg.Diff, pkg.AdmittedProof, pkg.VerificationSummary} {
		if _, err := os.Stat(filepath.Join(dir, rel)); err != nil {
			t.Fatalf("package %s missing %s: %v", pkg.PackageID, rel, err)
		}
	}
	return pkg
}

func proofCandidate(t *testing.T, dir string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dir, "proof.json"))
	if err != nil {
		t.Fatal(err)
	}
	var proof struct {
		Candidate string `json:"candidate_commit"`
	}
	if err := json.Unmarshal(raw, &proof); err != nil {
		t.Fatal(err)
	}
	return proof.Candidate
}

func validateReviewReport(t *testing.T, dir string, report reviewReport) {
	t.Helper()
	pkg := loadReviewPackage(t, dir)
	if report.SchemaVersion != 1 || report.PackageID != pkg.PackageID || report.Candidate != pkg.Candidate {
		t.Fatalf("report identity mismatch for %s: %+v", pkg.PackageID, report)
	}
	if report.ActiveSeconds < 0 || report.FalsePositive != 0 {
		t.Fatalf("report metrics invalid for %s: %+v", pkg.PackageID, report)
	}
	switch report.Verdict {
	case "clean":
		if report.Reproduction != "not_needed" || len(report.Findings) != 0 {
			t.Fatalf("clean report must not have findings: %+v", report)
		}
	case "blocking":
		if report.Reproduction != "reproduced" || len(report.Findings) == 0 {
			t.Fatalf("blocking report must reproduce a finding: %+v", report)
		}
	default:
		t.Fatalf("unexpected verdict %q", report.Verdict)
	}
	for _, finding := range report.Findings {
		if finding.ID == "" || finding.Severity != "blocking" || finding.File == "" || finding.Line < 1 || finding.Summary == "" || finding.ReproductionCommand == "" || finding.ExpectedAfterFix == "" {
			t.Fatalf("incomplete finding in %s: %+v", pkg.PackageID, finding)
		}
		if filepath.IsAbs(finding.File) || strings.Contains(finding.File, "..") {
			t.Fatalf("finding escapes package: %+v", finding)
		}
		raw, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(finding.File)))
		if err != nil {
			t.Fatalf("finding cites missing file: %+v", finding)
		}
		lines := strings.Split(string(raw), "\n")
		if finding.Line > len(lines) {
			t.Fatalf("finding line %d beyond %s (%d lines)", finding.Line, finding.File, len(lines))
		}
		cited := lines[finding.Line-1]
		if finding.ID == "historical-proof-attribution" {
			if !strings.Contains(cited, "candidate_commit") || strings.Contains(cited, pkg.Candidate) {
				t.Fatalf("cited line does not show the historical proof binding: %s:%d %q", finding.File, finding.Line, cited)
			}
			if proofCandidate(t, dir) == pkg.Candidate {
				t.Fatalf("historical attribution finding reported on a package whose proof binds the final candidate")
			}
		}
	}
}

func TestPhase4ReviewPromptIsNeutral(t *testing.T) {
	root := filepath.Join(repoRoot(t), "tests", "testdata", "phase4-review")
	raw, err := os.ReadFile(filepath.Join(root, "prompt.md"))
	if err != nil {
		t.Fatal(err)
	}
	prompt := string(raw)
	for _, want := range []string{
		"attribution of proofs to the final candidate",
		`"schema_version": 1`,
		`"package_id": "<package id from package.json>"`,
		`"candidate_commit": "<exact 40-hex SHA from package.json>"`,
		`"id": "<short finding id>"`,
		`"file": "<relative path inside the package>"`,
		`"line": "<1-based line number>"`,
		`"expected_after_fix": "<expected state after the fix>"`,
		"false_positives",
		"active_seconds",
	} {
		if !strings.Contains(prompt, want) {
			t.Fatalf("neutral prompt missing %q", want)
		}
	}
	for _, leak := range []string{
		"historical-proof-attribution",
		"proof.json",
		"verification-summary.json",
		`"line": 6`,
		"case-a",
		"case-b",
		"reproduced at",
	} {
		if strings.Contains(prompt, leak) {
			t.Fatalf("blind prompt leaks a case-specific result or location %q", leak)
		}
	}
}

func TestPhase4ReviewFixturesAndStubReportContract(t *testing.T) {
	root := filepath.Join(repoRoot(t), "tests", "testdata", "phase4-review")
	cleanDir, defectDir := filepath.Join(root, "case-a"), filepath.Join(root, "case-b")
	cleanPkg, defectPkg := loadReviewPackage(t, cleanDir), loadReviewPackage(t, defectDir)

	// The two packages are equivalent except for the proof attribution.
	for _, field := range []struct{ name, a, b string }{
		{"baseline", cleanPkg.Baseline, defectPkg.Baseline},
		{"candidate", cleanPkg.Candidate, defectPkg.Candidate},
		{"PRD", readTestFile(t, filepath.Join(cleanDir, "prd.md")), readTestFile(t, filepath.Join(defectDir, "prd.md"))},
		{"criterion", readTestFile(t, filepath.Join(cleanDir, "criterion.json")), readTestFile(t, filepath.Join(defectDir, "criterion.json"))},
		{"diff", readTestFile(t, filepath.Join(cleanDir, "candidate.diff")), readTestFile(t, filepath.Join(defectDir, "candidate.diff"))},
	} {
		if field.a != field.b {
			t.Fatalf("packages differ in %s", field.name)
		}
	}
	if proofCandidate(t, cleanDir) != cleanPkg.Candidate {
		t.Fatal("clean package proof is not bound to the final candidate")
	}
	if proofCandidate(t, defectDir) == defectPkg.Candidate {
		t.Fatal("defective package proof unexpectedly binds the final candidate")
	}

	// Stub report contract: exact candidate SHA, finding file/line and
	// reproduction outcome. No provider, lifecycle or write is involved.
	start := time.Now()
	cleanReport := loadReviewReport(t, filepath.Join(root, "stub-reports", "case-a.report.json"))
	defectReport := loadReviewReport(t, filepath.Join(root, "stub-reports", "case-b.report.json"))
	// Exercise the package on read-only copies as the blind reviewer would.
	cleanCopy := readOnlyCopy(t, cleanDir)
	defectCopy := readOnlyCopy(t, defectDir)
	validateReviewReport(t, cleanCopy, cleanReport)
	validateReviewReport(t, defectCopy, defectReport)
	if err := os.WriteFile(filepath.Join(cleanCopy, "should-fail"), []byte("x"), 0o600); err == nil {
		t.Fatal("read-only review copy accepted a write")
	}
	elapsed := time.Since(start)
	if elapsed <= 0 || elapsed > 30*time.Second {
		t.Fatalf("offline stub validation duration out of range: %s", elapsed)
	}
	t.Logf("phase4 offline stub: clean blocking findings=0 false_positives=%d; defect reproduction=%s finding=%s:%d; offline_active=%s",
		cleanReport.FalsePositive, defectReport.Reproduction, defectReport.Findings[0].File, defectReport.Findings[0].Line, elapsed)
	if len(defectReport.Findings) != 1 || defectReport.Findings[0].ID != "historical-proof-attribution" {
		t.Fatalf("unexpected defect findings: %+v", defectReport.Findings)
	}
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func loadReviewReport(t *testing.T, path string) reviewReport {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var report reviewReport
	if err := json.Unmarshal(raw, &report); err != nil {
		t.Fatal(err)
	}
	return report
}

func readOnlyCopy(t *testing.T, src string) string {
	t.Helper()
	dst := filepath.Join(t.TempDir(), filepath.Base(src))
	if err := os.MkdirAll(dst, 0o700); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		raw, err := os.ReadFile(filepath.Join(src, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dst, entry.Name()), raw, 0o400); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(dst, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dst, 0o700) })
	return dst
}
