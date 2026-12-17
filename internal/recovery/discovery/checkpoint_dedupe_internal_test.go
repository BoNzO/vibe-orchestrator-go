package discovery

import (
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

func TestAddCheckpointDeduplicatesIdenticalAndRejectsConflictingCommit(t *testing.T) {
	checkpoints := map[string][]workspace.Checkpoint{}
	ref := "refs/vibe/checkpoints/run/candidate-intent"
	commit := strings.Repeat("a", 40)
	first := workspace.Checkpoint{Ref: ref, Commit: commit}
	if err := addCheckpoint(checkpoints, "/workspace", first); err != nil {
		t.Fatal(err)
	}
	if err := addCheckpoint(checkpoints, "/workspace", first); err != nil {
		t.Fatalf("identical shared checkpoint rejected: %v", err)
	}
	if got := checkpoints["/workspace"]; len(got) != 1 || got[0] != first {
		t.Fatalf("checkpoint audit list = %+v, want one entry", got)
	}
	conflict := workspace.Checkpoint{Ref: ref, Commit: strings.Repeat("b", 40)}
	if err := addCheckpoint(checkpoints, "/workspace", conflict); err == nil {
		t.Fatal("conflicting commit for the same checkpoint ref was accepted")
	}
	if got := checkpoints["/workspace"]; len(got) != 1 || got[0] != first {
		t.Fatalf("conflicting checkpoint mutated the audit list: %+v", got)
	}
}
