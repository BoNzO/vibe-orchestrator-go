package campaign

import (
	"fmt"
	"strings"
)

func Markdown(s Snapshot) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# M5 campaign %s\n\n", s.CampaignID)
	fmt.Fprintf(&b, "- Status: `%s`\n", s.Status)
	fmt.Fprintf(&b, "- Protocol SHA-256: `%s`\n", s.ProtocolSHA256)
	fmt.Fprintf(&b, "- Campaign cap USD: %.2f\n", s.GlobalCapUSD)
	fmt.Fprintf(&b, "- Per-run cap USD: %.2f\n", s.PerRunCapUSD)
	fmt.Fprintf(&b, "- Deadline: %s\n", s.Deadline.UTC().Format("2006-01-02T15:04:05Z07:00"))
	fmt.Fprintf(&b, "- Cost provenance: `%s`\n\n", s.Usage.Provenance)
	fmt.Fprintf(&b, "## Summary\n\n")
	fmt.Fprintf(&b, "- Calls: %d\n", s.Usage.Calls)
	fmt.Fprintf(&b, "- Expected: %d\n", s.Usage.Expected)
	fmt.Fprintf(&b, "- Observed: %d\n", s.Usage.Observed)
	fmt.Fprintf(&b, "- Unknown: %d\n", s.Usage.Unknown)
	fmt.Fprintf(&b, "- Cost USD: %.6f\n", s.Usage.CostUSD)
	fmt.Fprintf(&b, "- Reserved USD: %.6f\n", s.Usage.ReservedUSD)
	fmt.Fprintf(&b, "- Allowance USD: %.6f\n", s.Usage.AllowanceUSD)
	fmt.Fprintf(&b, "- Input tokens: %d\n", s.Usage.InputTokens)
	fmt.Fprintf(&b, "- Output tokens: %d\n\n", s.Usage.OutputTokens)
	fmt.Fprintf(&b, "## Arms\n\n| Arm | Calls | Observed | Unknown | Cost USD | Reserved USD | Provenance |\n|---|---:|---:|---:|---:|---:|---|\n")
	for _, arm := range s.Arms {
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %.6f | %.6f | `%s` |\n", arm.Arm, arm.Usage.Calls, arm.Usage.Observed, arm.Usage.Unknown, arm.Usage.CostUSD, arm.Usage.ReservedUSD, arm.Usage.Provenance)
	}
	fmt.Fprintf(&b, "\n## Runs\n\n| Slot | Block | Project | Rep | Arm | Run ID | Status | Calls | Observed | Unknown | Cost USD | Reserved USD | Provenance |\n|---:|---|---|---:|---|---|---|---:|---:|---:|---:|---:|---|\n")
	for _, run := range s.Runs {
		fmt.Fprintf(&b, "| %d | %s | %s | %d | %s | %s | `%s` | %d | %d | %d | %.6f | %.6f | `%s` |\n", run.Slot, run.Block, run.Project, run.Repetition, run.Arm, run.RunID, run.Status, run.Usage.Calls, run.Usage.Observed, run.Usage.Unknown, run.Usage.CostUSD, run.Usage.ReservedUSD, run.Usage.Provenance)
	}
	fmt.Fprintf(&b, "\n## Calls\n\n| Run | Call | Arm | Model | State | Cost USD | Reserved USD | Provenance | Allowance USD | Billing source |\n|---|---|---|---|---|---:|---:|---|---:|---|\n")
	for _, call := range s.Calls {
		cost := "unknown"
		if call.CostUSD != nil {
			cost = fmt.Sprintf("%.6f", *call.CostUSD)
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | `%s` | %s | %.6f | `%s` | %.6f | %s |\n", call.RunID, call.CallID, call.Arm, call.Model, call.State, cost, call.ReservedUSD, call.Provenance, call.AllowanceUSD, call.BillingSource)
	}
	return b.String()
}
