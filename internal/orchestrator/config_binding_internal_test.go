package orchestrator

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
)

func TestEnsureRunConfigIsImmutable(t *testing.T) {
	ctx := context.Background()
	db, _ := deliveryFixture(t)
	if err := EnsureRunConfig(ctx, db, "run-m", strings.Repeat("a", 64), ActorOrchestrator, "c"); err != nil {
		t.Fatal(err)
	}
	if err := EnsureRunConfig(ctx, db, "run-m", strings.Repeat("a", 64), ActorOrchestrator, "c"); err != nil {
		t.Fatalf("same configuration refused: %v", err)
	}
	if err := EnsureRunConfig(ctx, db, "run-m", strings.Repeat("b", 64), ActorOrchestrator, "c"); !errors.Is(err, ErrConfigDrift) {
		t.Fatalf("changed configuration accepted: %v", err)
	}
	if err := EnsureRunConfig(ctx, nil, "run-m", strings.Repeat("a", 64), ActorOrchestrator, "c"); err == nil {
		t.Fatal("missing durable store accepted")
	}
}

func TestEnsureRunConfigConcurrentFirstWins(t *testing.T) {
	ctx := context.Background()
	db, _ := deliveryFixture(t)
	fps := []string{strings.Repeat("a", 64), strings.Repeat("b", 64)}
	var wg sync.WaitGroup
	errs := make(chan error, 16)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(fp string) {
			defer wg.Done()
			errs <- EnsureRunConfig(ctx, db, "run-m", fp, ActorOrchestrator, "c")
		}(fps[i%2])
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil && !errors.Is(err, ErrConfigDrift) {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	stored, err := RecordedRunConfig(ctx, db, "run-m")
	if err != nil || (stored != fps[0] && stored != fps[1]) {
		t.Fatalf("stored=%q err=%v", stored, err)
	}
	if err := EnsureRunConfig(ctx, db, "run-m", stored, ActorOrchestrator, "c"); err != nil {
		t.Fatalf("winning fingerprint refused: %v", err)
	}
	for _, fp := range fps {
		if fp != stored {
			if err := EnsureRunConfig(ctx, db, "run-m", fp, ActorOrchestrator, "c"); !errors.Is(err, ErrConfigDrift) {
				t.Fatalf("losing fingerprint accepted: %v", err)
			}
		}
	}
}

func TestEnsureRunConfigPreservesLegacyBinding(t *testing.T) {
	ctx := context.Background()
	db, _ := deliveryFixture(t)
	legacy := strings.Repeat("1", 64)
	if err := RecordRunConfig(ctx, db, "run-m", legacy, ActorOrchestrator, "c"); err != nil {
		t.Fatal(err)
	}
	if err := EnsureRunConfig(ctx, db, "run-m", strings.Repeat("2", 64), ActorOrchestrator, "c"); !errors.Is(err, ErrConfigDrift) {
		t.Fatalf("legacy fingerprint replaced: %v", err)
	}
	if err := EnsureRunConfig(ctx, db, "run-m", legacy, ActorOrchestrator, "c"); err != nil {
		t.Fatalf("legacy fingerprint refused: %v", err)
	}
}
