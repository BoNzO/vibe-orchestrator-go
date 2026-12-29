package benchmark_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/benchmark"
)

func TestBenchmarkPopulationsAreSeparatedAndBlindIsolationHolds(t *testing.T) {
	path := filepath.Join("..", "..", "tests", "benchmark", "m5", "populations.json")
	m, err := benchmark.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Populations.Development) != 5 || len(m.Populations.Validation) < 5 || len(m.Populations.Blind) < 5 {
		t.Fatalf("unexpected population sizes: dev=%d val=%d blind=%d",
			len(m.Populations.Development), len(m.Populations.Validation), len(m.Populations.Blind))
	}
	for _, p := range m.Populations.Development {
		if !p.Frozen || p.Recipe == "" {
			t.Fatalf("development case not frozen with its recipe: %+v", p)
		}
	}
	for _, p := range m.Populations.Validation {
		if p.Recipe != "" {
			t.Fatalf("validation case carries a preventive project recipe: %+v", p)
		}
	}
	for _, p := range m.Populations.Blind {
		if p.Recipe != "" || len(p.Hints) != 0 {
			t.Fatalf("blind case leaks preparation: %+v", p)
		}
	}
	// A blind project may not carry preparation hints or capabilities.
	m.Populations.Blind[0].Hints = []string{"preventive recipe"}
	if err := benchmark.Validate(m); err == nil {
		t.Fatal("blind project with hint accepted")
	}
	// Populations must not reuse an identity across stages.
	m2, err := benchmark.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	m2.Populations.Blind[0].ID = m2.Populations.Development[0].ID
	if err := benchmark.Validate(m2); err == nil {
		t.Fatal("duplicate project identity across populations accepted")
	}
}

func TestOwnerApprovalStrategyDraftIsNotAcceptedAndRequiresT22(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "docs", "en", "adr", "0053-t20-t21-t22-generalization-qualification.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	for _, want := range []string{"PROPOSED", "NOT ACCEPTED", "T20", "T21", "T22", "135/150", "insufficient", "unseen"} {
		if !strings.Contains(text, want) {
			t.Fatalf("ADR 0053 missing %q", want)
		}
	}
	owner, err := os.ReadFile(filepath.Join("..", "..", "docs", "en", "M5-OWNER-APPROVAL-T20-T21-T22-STRATEGY.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(owner), "NOT APPROVED") || !strings.Contains(string(owner), "separate explicit") {
		t.Fatal("owner approval request does not remain pending separate owner GO")
	}
}
