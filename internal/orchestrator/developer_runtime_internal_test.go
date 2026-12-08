package orchestrator

import (
	"context"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/admission"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

type devPipeline struct{}

func (devPipeline) Quiesce(context.Context) error { return nil }

func (devPipeline) RecoverResult(context.Context, string, string) (storage.ExecutionResult, error) {
	return storage.ExecutionResult{}, nil
}
func (devPipeline) Execute(context.Context, admission.Request, opencode.RunConfig, []workspace.CandidateChange, string) (opencode.Outcome, storage.ExecutionResult, error) {
	return opencode.Outcome{}, storage.ExecutionResult{}, nil
}

type devAuthority struct{}

func (devAuthority) ValidateGuest(runtimeauthority.Guest) error { return nil }

type devRuntime struct{ id string }

func (d devRuntime) Identity() string { return d.id }
func (d devRuntime) Run(context.Context, verification.RuntimeRequest) (verification.RuntimeOutcome, error) {
	return verification.RuntimeOutcome{}, nil
}

func TestHardenedDeveloperExecutionBindsPodmanPipeline(t *testing.T) {
	guest := runtimeauthority.Guest{InstanceID: "i", Token: "t"}
	exec, err := NewHardenedDeveloperExecution(devPipeline{}, opencode.RunConfig{Agent: "developer"}, devRuntime{id: "podman:sha256:" + "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}, t.TempDir(), []string{"go.mod"}, devAuthority{}, guest)
	if err != nil || exec.Runtime.Identity() != "podman:sha256:"+"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" {
		t.Fatalf("bind failed: %#v %v", exec, err)
	}
	if _, err := NewHardenedDeveloperExecution(devPipeline{}, opencode.RunConfig{}, devRuntime{id: "fake"}, t.TempDir(), []string{"go.mod"}, devAuthority{}, guest); err == nil {
		t.Fatal("non-Podman runtime accepted")
	}
	if _, err := NewHardenedDeveloperExecution(devPipeline{}, opencode.RunConfig{}, devRuntime{id: "podman:x"}, t.TempDir(), []string{"../escape"}, devAuthority{}, guest); err == nil {
		t.Fatal("unsafe dependency path accepted")
	}
}
