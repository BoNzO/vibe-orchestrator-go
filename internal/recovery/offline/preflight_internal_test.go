package offline

import (
	"context"
	"errors"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
)

type preflightRuntime struct {
	recovery.Runtime
	workers []recovery.Worker
	err     error
}

func (r preflightRuntime) Inventory(context.Context) ([]recovery.Worker, error) {
	return r.workers, r.err
}

func TestPreflightRejectsUnknownOrActiveContainers(t *testing.T) {
	if err := (&Pipeline{runtime: preflightRuntime{err: errors.New("unknown container")}}).Preflight(context.Background()); err == nil {
		t.Fatal("unknown container accepted by preflight")
	}
	if err := (&Pipeline{runtime: preflightRuntime{workers: []recovery.Worker{{ID: "c"}}}}).Preflight(context.Background()); err == nil {
		t.Fatal("active worker accepted by preflight")
	}
	if err := (&Pipeline{runtime: preflightRuntime{}}).Preflight(context.Background()); err != nil {
		t.Fatalf("clean domain refused: %v", err)
	}
}
