package contracts

import "strings"

// Readiness reason codes are stable, machine-readable verdicts. Callers
// persist or display them verbatim; never reword an existing code.
const (
	// ReadinessInvalidContract marks a PRD that cannot be planned: no
	// canonical FR-##/NFR-## requirement IDs, or mixed ID schemes.
	ReadinessInvalidContract = "readiness:invalid-contract"
	// ReadinessNoAcceptance marks requirement rows without acceptance
	// criteria. It blocks only when acceptance is explicitly required,
	// so legacy PRDs keep working unchanged.
	ReadinessNoAcceptance = "readiness:no-acceptance"
)

// Readiness is the deterministic admission verdict for a PRD. It never
// calls a model and never writes: the same function answers the CLI and
// the planner, so the rule cannot drift between entry points.
type Readiness struct {
	// IDs are the canonical requirement IDs on success.
	IDs []string
	// Reasons lists every readiness finding, blocking or not.
	Reasons []string
	// Blocking lists the subset that must refuse the run.
	Blocking []string
}

// OK reports whether the run may start.
func (r Readiness) OK() bool { return len(r.Blocking) == 0 }

// CheckReadiness validates a PRD before any run starts. R1 (requirement
// IDs) always blocks; R2 (acceptance criteria on every requirement row)
// blocks only when requireAcceptance is enabled, which keeps existing
// PRDs valid by default.
func CheckReadiness(markdown string, requireAcceptance bool) Readiness {
	var out Readiness
	ids, err := CheckRequirementIDs(markdown)
	if err != nil {
		out.Reasons = append(out.Reasons, ReadinessInvalidContract)
		out.Blocking = append(out.Blocking, ReadinessInvalidContract)
		return out
	}
	out.IDs = ids
	if !requireAcceptance {
		return out
	}
	for _, req := range ExtractRequirements(markdown) {
		if strings.TrimSpace(req.AcceptanceCriteria) == "" {
			out.Reasons = append(out.Reasons, ReadinessNoAcceptance)
			out.Blocking = append(out.Blocking, ReadinessNoAcceptance)
			return out
		}
	}
	return out
}
