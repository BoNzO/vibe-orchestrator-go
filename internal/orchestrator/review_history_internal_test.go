package orchestrator

import (
	"errors"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recipe"
)

func TestPriorGateHistoryNeverDisplacesProof(t *testing.T) {
	calls := 0
	prompt, err := withGateHistory("proof", "history", func(s string) (string, error) {
		calls++
		if s == "proofhistory" {
			return "", recipe.ErrContextBudget
		}
		return s, nil
	})
	if err != nil || calls != 2 || prompt != "proof" {
		t.Fatalf("calls=%d prompt=%q err=%v", calls, prompt, err)
	}
	other := errors.New("invalid contract")
	calls = 0
	_, err = withGateHistory("proof", "history", func(string) (string, error) { calls++; return "", other })
	if !errors.Is(err, other) || calls != 1 {
		t.Fatal("masked contract rejection")
	}
}
