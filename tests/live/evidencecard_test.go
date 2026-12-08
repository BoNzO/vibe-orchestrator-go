package live_test

import "testing"

func TestParseEvidenceCardRequiresCompletePass(t *testing.T) {
	valid := `
case_id: FM-04
status: PASS
baseline_commit: b493e5ae
build_digest: sha256:abc
fixture_id: fx-1
run_id: run-1
injection_boundary: after.network.create
expected_outcome: incident durable
observed_outcome: incident durable
trusted_oracle: sqlite+podman inspect
artifact_hashes: ["sha256:1", "sha256:2"]
owner_authorization_ref: auth-1
`
	if _, err := ParseEvidenceCard([]byte(valid)); err != nil {
		t.Fatalf("valid card rejected: %v", err)
	}
	incomplete := `
case_id: FM-04
status: PASS
run_id: run-1
`
	if _, err := ParseEvidenceCard([]byte(incomplete)); err == nil {
		t.Fatal("incomplete PASS accepted")
	}
	if _, err := ParseEvidenceCard([]byte("case_id: FM-04\nstatus: pass\n")); err == nil {
		t.Fatal("lowercase status accepted")
	}
	// A non-PASS card may be sparse: it declares its own incompleteness.
	if _, err := ParseEvidenceCard([]byte("case_id: FM-05\nstatus: INCONCLUSIVE\nlimitations: [backend unavailable]\n")); err != nil {
		t.Fatalf("INCONCLUSIVE card rejected: %v", err)
	}
}
