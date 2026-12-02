package web

import (
	"context"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

func TestEvidenceAndChronologyExposeVerification(t *testing.T) {
	db, _, base, cand := changesFixture(t)
	ctx := context.Background()
	criteria, err := verification.SaveCriteria(ctx, db, "run-1", "", verification.Criteria{
		Requirements: []verification.Criterion{{ID: "C1", Text: "must pass", Mandatory: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	policy, err := verification.SavePolicy(ctx, db, "run-1", verification.Policy{
		CriteriaVersion:    criteria.Criteria.Version,
		Checks:             []verification.Check{{ID: "trusted", Command: []string{"trusted-check"}, Mandatory: true, Covers: []string{"C1"}}},
		ProtectedTestsHash: verification.HashBytes([]byte("p")), RuntimeIdentity: "fake/v1", DependencyIdentity: "deps/v1",
	})
	if err != nil {
		t.Fatal(err)
	}
	adm, err := verification.AdmitVerification(ctx, db, verification.AdmitRequest{
		RunID: "run-1", Scope: verification.ScopeRun, CandidateCommit: cand, BaselineCommit: base,
		RuntimeIdentity: "fake/v1", DependencyIdentity: "deps/v1", ProtectedTestsHash: verification.HashBytes([]byte("p")),
	})
	if err != nil {
		t.Fatal(err)
	}
	m := verification.Manifest{
		AdmissionID: adm.ID, Scope: verification.ScopeRun, RunID: "run-1",
		CandidateRef: "refs/vibe/checkpoints/run-1/candidate", CandidateCommit: cand, BaselineCommit: base,
		CriteriaVersion: criteria.Criteria.Version, CriteriaHash: criteria.Hash,
		PolicyVersion: policy.Policy.Version, PolicyHash: policy.Hash,
		ProtectedTestsHash: adm.ProtectedTestsHash, RuntimeIdentity: adm.RuntimeIdentity, DependencyIdentity: adm.DependencyIdentity,
		ChangedFiles: []string{"app.txt"}, Results: []verification.CheckResult{{ID: "trusted", CommandHash: verification.CommandHash(policy.Policy.Checks[0].Command), Passed: true}},
		Status: verification.StatusPassed,
	}
	if _, err := verification.SaveManifest(ctx, db, m); err != nil {
		t.Fatal(err)
	}
	if _, err := verification.RecordAttestation(ctx, db, "run-1", adm.ProtectedTestsHash, adm.DependencyIdentity, adm.RuntimeIdentity); err != nil {
		t.Fatal(err)
	}
	ev, err := buildEvidence(ctx, db, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	if !ev.Verification.Available || !ev.Verification.Applicable || ev.Verification.Status != verification.StatusPassed {
		t.Fatalf("verification summary: %+v", ev.Verification)
	}
	if len(ev.Verification.Fulfilled) != 1 || ev.Verification.Fulfilled[0] != "C1" {
		t.Fatalf("fulfillment: %+v", ev.Verification)
	}
	ch, err := buildChronology(ctx, db, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	if !hasKind(ch, "verification") {
		t.Fatalf("chronology lacks verification: %+v", ch.Entries)
	}
	changed := criteria.Criteria
	changed.Requirements = append(changed.Requirements, verification.Criterion{ID: "C2", Text: "extra", Mandatory: false})
	if _, err := verification.SaveCriteria(ctx, db, "run-1", "owner change", changed); err != nil {
		t.Fatal(err)
	}
	ev, err = buildEvidence(ctx, db, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	if ev.Verification.Applicable || ev.Verification.Invalidation != "criteria_changed" {
		t.Fatalf("criteria change must invalidate: %+v", ev.Verification)
	}
	ch, err = buildChronology(ctx, db, "run-1")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, e := range ch.Entries {
		if e.Kind == "decision" && e.Title == "criteria_change" && e.Provenance == ProvenanceOwnerDecision {
			found = true
		}
	}
	if !found {
		t.Fatalf("owner decision missing from chronology: %+v", ch.Entries)
	}
}

func hasKind(c Chronicle, kind string) bool {
	for _, e := range c.Entries {
		if e.Kind == kind {
			return true
		}
	}
	return false
}
