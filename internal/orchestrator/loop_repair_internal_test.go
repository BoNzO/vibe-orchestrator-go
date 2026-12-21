package orchestrator

import (
	"strings"
	"testing"
)

func TestRepairTaskIDsAreNamespacedPerRun(t *testing.T) {
	first := runRepairTaskID("run-a", 1)
	second := runRepairTaskID("run-b", 1)
	if first == second {
		t.Fatalf("repair task IDs collide across runs sharing a campaign database: %q", first)
	}
	for _, id := range []string{first, second} {
		if !strings.HasPrefix(id, runRepairTaskPrefix) {
			t.Fatalf("repair task ID %q lost scheduler prefix %q", id, runRepairTaskPrefix)
		}
	}
	if !strings.Contains(first, "run-a") || !strings.Contains(second, "run-b") {
		t.Fatalf("repair task IDs are not run-namespaced: %q %q", first, second)
	}
}
