package live_test

import (
	"errors"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// EvidenceCard is the failure-matrix evidence record (roadmap input §5). It is
// a campaign tool, not production code: no behaviour may depend on it.
type EvidenceCard struct {
	CaseID                string   `yaml:"case_id"`
	Status                string   `yaml:"status"`
	BaselineCommit        string   `yaml:"baseline_commit"`
	BuildDigest           string   `yaml:"build_digest"`
	FixtureID             string   `yaml:"fixture_id"`
	RunID                 string   `yaml:"run_id"`
	DomainIdentity        string   `yaml:"domain_identity"`
	InjectionBoundary     string   `yaml:"injection_boundary"`
	ExpectedOutcome       string   `yaml:"expected_outcome"`
	ObservedOutcome       string   `yaml:"observed_outcome"`
	TrustedOracle         string   `yaml:"trusted_oracle"`
	ArtifactHashes        []string `yaml:"artifact_hashes"`
	RecoveryRepetition    string   `yaml:"recovery_repetition"`
	CleanupStatus         string   `yaml:"cleanup_status"`
	OwnerAuthorizationRef string   `yaml:"owner_authorization_ref"`
	Limitations           []string `yaml:"limitations"`
}

var evidenceStatuses = map[string]bool{"PASS": true, "FAIL": true, "BLOCKED": true, "INCONCLUSIVE": true, "PENDING": true}

// ParseEvidenceCard validates one card. A PASS must carry every field an
// independent reviewer needs; anything incomplete is an error, so a truncated
// card can never be counted as a pass.
func ParseEvidenceCard(raw []byte) (EvidenceCard, error) {
	var c EvidenceCard
	if err := yaml.Unmarshal(raw, &c); err != nil {
		return c, err
	}
	if strings.TrimSpace(c.CaseID) == "" {
		return c, errors.New("evidence: case_id is required")
	}
	if !evidenceStatuses[c.Status] {
		return c, fmt.Errorf("evidence: invalid status %q", c.Status)
	}
	if c.Status != "PASS" {
		return c, nil
	}
	for name, value := range map[string]string{
		"baseline_commit": c.BaselineCommit, "build_digest": c.BuildDigest,
		"fixture_id": c.FixtureID, "run_id": c.RunID, "trusted_oracle": c.TrustedOracle,
		"expected_outcome": c.ExpectedOutcome, "observed_outcome": c.ObservedOutcome,
		"injection_boundary": c.InjectionBoundary,
	} {
		if strings.TrimSpace(value) == "" {
			return c, fmt.Errorf("evidence: PASS requires %s", name)
		}
	}
	if len(c.ArtifactHashes) == 0 {
		return c, errors.New("evidence: PASS requires artifact_hashes")
	}
	return c, nil
}
