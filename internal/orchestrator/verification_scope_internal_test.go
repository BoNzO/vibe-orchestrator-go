package orchestrator

import (
	"errors"
	"testing"
)

func TestVerificationUsesTrustedHostWorkspaceMapping(t *testing.T) {
	cfg := LoopConfig{Offline: &OfflineExecution{WorkspacePath: func(path string) (string, error) {
		if path != "/fence/run/execution-repo" {
			return "", errors.New("outside fixture")
		}
		return "/host/fixture/run/execution-repo", nil
	}}}
	got, err := verificationWorkspace(cfg, "/fence/run/execution-repo")
	if err != nil || got != "/host/fixture/run/execution-repo" {
		t.Fatalf("mapped workspace: %q %v", got, err)
	}
	if _, err := verificationWorkspace(cfg, "/foreign"); err == nil {
		t.Fatal("foreign workspace accepted")
	}
	if got, err := verificationWorkspace(LoopConfig{}, "/local/repo"); err != nil || got != "/local/repo" {
		t.Fatal("local workspace changed")
	}
}
