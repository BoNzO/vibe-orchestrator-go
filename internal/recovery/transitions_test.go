package recovery_test

import (
	"context"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"testing"
)

func TestTransitionObserverIsContextScoped(t *testing.T) {
	var observed []string
	ctx := recovery.ObserveTransitions(context.Background(), func(name string) { observed = append(observed, name) })
	recovery.Transition(context.Background(), "unrelated-controller")
	recovery.Transition(ctx, "before.intent")
	recovery.Transition(recovery.ObserveTransitions(ctx, nil), "disabled-child-observer")
	recovery.Transition(ctx, "after.intent")
	if len(observed) != 2 || observed[0] != "before.intent" || observed[1] != "after.intent" {
		t.Fatalf("observer escaped context: %v", observed)
	}
}
