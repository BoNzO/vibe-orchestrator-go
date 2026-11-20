package cli

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/fsx"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
)

// renderMarkdown formats the audit report for humans. Evidence gaps
// show explicitly: the report never invents coverage.
func renderMarkdown(rep orchestrator.Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Vibe report — run %s\n\n", rep.RunID)
	fmt.Fprintf(&b, "- Status: %s\n", rep.Status)
	fmt.Fprintf(&b, "- Plan: v%d (%s)\n", rep.PlanVersion, rep.PlanVersionID)
	fmt.Fprintf(&b, "- PRD snapshot: %s\n", rep.PRDHash)
	fmt.Fprintf(&b, "- Events: %d\n\n", rep.Events)
	b.WriteString("## Requirements\n\n")
	if len(rep.Requirements) == 0 {
		b.WriteString("No requirements recorded.\n\n")
	} else {
		for _, r := range rep.Requirements {
			cover := strings.Join(r.CoveredBy, ", ")
			if cover == "" {
				cover = "UNCOVERED"
			}
			fmt.Fprintf(&b, "- %s: %s\n", r.ID, cover)
		}
		b.WriteString("\n")
	}
	b.WriteString("## Tasks\n\n")
	if len(rep.Tasks) == 0 {
		b.WriteString("No tasks in the active plan.\n\n")
	} else {
		for _, t := range rep.Tasks {
			verdict := t.Verdict
			if verdict == "" {
				verdict = "—"
			}
			gates := "—"
			if t.GateGreen != nil {
				if *t.GateGreen {
					gates = "green"
				} else {
					gates = "red"
				}
			}
			fmt.Fprintf(&b, "### %s — %s\n\n- Attempts: %d\n- Verdict: %s\n- Gates: %s\n",
				t.ID, t.Status, t.Attempts, verdict, gates)
			if len(t.Evidence) > 0 {
				b.WriteString("- Evidence:\n")
				for _, ev := range t.Evidence {
					fmt.Fprintf(&b, "  - %s\n", ev)
				}
			}
			b.WriteString("\n")
		}
	}
	if len(rep.PendingApprovals) > 0 {
		b.WriteString("## Pending approvals\n\n")
		for _, a := range rep.PendingApprovals {
			fmt.Fprintf(&b, "- %s (%s, risk %s, expires %s)\n", a.ID, a.Kind, a.Risk, a.ExpiresAt)
		}
		b.WriteString("\n")
	}
	if rep.Budget != nil {
		b.WriteString("## Budget\n\n")
		fmt.Fprintf(&b, "- Attempts: %d/%d\n- Replans: %d/%d\n- Wall: %ds/%ds\n- Tokens: in %d out %d\n- Cost: %.4f\n",
			rep.Budget.UsedAttempts, rep.Budget.MaxAttempts,
			rep.Budget.UsedReplans, rep.Budget.MaxReplans,
			rep.Budget.WallSecs, rep.Budget.MaxWallSeconds,
			rep.Budget.InputTokens, rep.Budget.OutputTokens, rep.Budget.Cost)
	}
	return b.String()
}

func jsonMarshal(rep orchestrator.Report) (string, error) {
	raw, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return "", fmt.Errorf("encode report: %w", err)
	}
	return string(raw), nil
}

// writeReportFile stores a report with owner-only permissions. The path
// must stay inside the workspace so reports cannot be redirected to
// system locations.
func writeReportFile(outPath, data string) error {
	cwd, err := absWorkspace()
	if err != nil {
		return err
	}
	full := outPath
	if !filepath.IsAbs(full) {
		full = filepath.Join(cwd, full)
	}
	contained, err := fsx.Contain(cwd, full)
	if err != nil {
		return fmt.Errorf("report path escapes workspace: %q", outPath)
	}
	return fsx.WriteFileAtomic(contained, []byte(data), 0o600)
}
