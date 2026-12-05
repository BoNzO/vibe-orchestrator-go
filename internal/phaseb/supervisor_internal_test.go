package phaseb

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func TestSyntheticSupervisorRefusesMissingVerification(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	runner := syntheticSupervisor{db: db, request: orchestrator.ReviewRequest{RunID: "run", TaskID: "task", AttemptID: "attempt"}, workspace: func(path string) (string, error) { return path, nil }}
	if _, err := runner.Run(context.Background(), opencode.RunConfig{}); err == nil {
		t.Fatal("unverified task approved")
	}
}
