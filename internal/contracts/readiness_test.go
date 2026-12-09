package contracts_test

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
)

const readinessPRD = "| ID | priority | requirement | acceptance |\n" +
	"|---|---|---|---|\n" +
	"| FR-01 | P0 | Runs start | gate is green |\n" +
	"| FR-02 | P0 | Runs stop | stop is verified |\n"

// I103: an invalid contract always blocks, before any run starts.
func TestReadinessBlocksInvalidContract(t *testing.T) {
	v := contracts.CheckReadiness("# no ids here\n", false)
	if v.OK() {
		t.Fatalf("expected the verdict to block")
	}
	if got := strings.Join(v.Blocking, ","); got != contracts.ReadinessInvalidContract {
		t.Errorf("blocking = %q, want %q", got, contracts.ReadinessInvalidContract)
	}
	if len(v.IDs) != 0 {
		t.Errorf("IDs = %v, want empty", v.IDs)
	}
}

// I103: acceptance enforcement is opt-in, so legacy PRDs stay valid.
func TestReadinessAcceptanceIsOptIn(t *testing.T) {
	prd := "| ID | priority | requirement |\n|---|---|---|\n| FR-01 | P0 | Runs start |\n"
	legacy := contracts.CheckReadiness(prd, false)
	if !legacy.OK() {
		t.Fatalf("legacy PRD must pass by default: %v", legacy.Blocking)
	}
	strict := contracts.CheckReadiness(prd, true)
	if strict.OK() {
		t.Fatalf("strict readiness must block a row without acceptance")
	}
	if got := strings.Join(strict.Blocking, ","); got != contracts.ReadinessNoAcceptance {
		t.Errorf("blocking = %q, want %q", got, contracts.ReadinessNoAcceptance)
	}
}

// I103: a complete PRD passes both modes and returns its canonical IDs.
func TestReadinessAcceptsLegacyPRD(t *testing.T) {
	for _, strict := range []bool{false, true} {
		v := contracts.CheckReadiness(readinessPRD, strict)
		if !v.OK() {
			t.Fatalf("strict=%v: unexpected blocking %v", strict, v.Blocking)
		}
		if got := strings.Join(v.IDs, ","); got != "FR-01,FR-02" {
			t.Errorf("strict=%v: IDs = %q", strict, got)
		}
	}
}
