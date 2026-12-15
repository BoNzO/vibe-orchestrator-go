package campaign

import (
	"strings"
	"testing"
)

func TestCampaignMarkdownReport(t *testing.T) {
	cost := 1.25
	out := Markdown(Snapshot{
		CampaignID: "m5", ProtocolSHA256: strings.Repeat("a", 64), Status: "open",
		GlobalCapUSD: 10.70, PerRunCapUSD: 3.21, Deadline: date(2026, 12, 15, 13, 0, 0),
		Usage: UsageSummary{Calls: 2, Observed: 1, Unknown: 1, CostUSD: 1.25, ReservedUSD: 0.5, AllowanceUSD: 0.1, InputTokens: 3, OutputTokens: 4, Provenance: ProvenanceUnknown},
		Arms:  []ArmSummary{{Arm: "A", Usage: UsageSummary{Calls: 2, Observed: 1, Unknown: 1, CostUSD: 1.25, ReservedUSD: 0.5, Provenance: ProvenanceUnknown}}},
		Runs:  []RunSummary{{Slot: 1, Block: "P1-R1", Project: "P1", Repetition: 1, Arm: "A", RunID: "run-a", Status: RunRunning, Usage: UsageSummary{Calls: 2, Observed: 1, Unknown: 1, CostUSD: 1.25, ReservedUSD: 0.5, Provenance: ProvenanceUnknown}}},
		Calls: []Call{
			{RunID: "run-a", CallID: "call-1", Arm: "A", Model: "deepseek", State: CallObserved, CostUSD: &cost, Provenance: ProvenanceMeasured, AllowanceUSD: 0.1, BillingSource: "go"},
			{RunID: "run-a", CallID: "call-2", Arm: "A", Model: "deepseek", State: CallUnknown, ReservedUSD: 0.5, Provenance: ProvenanceUnknown},
		},
	})
	for _, want := range []string{"# M5 campaign m5", "## Summary", "## Arms", "## Runs", "## Calls", "Unknown: 1", "| run-a | call-1 | A | deepseek | `observed` | 1.250000 |", "| run-a | call-2 | A | deepseek | `unknown` | unknown | 0.500000 |"} {
		if !strings.Contains(out, want) {
			t.Fatalf("report missing %q:\n%s", want, out)
		}
	}
}
