package recovery

import "context"

type transitionObserverKey struct{}

// ObserveTransitions attaches a trusted controller observer. It is never
// populated from product flags, environment or worker output. Tests use it to
// stop an OS process at real protocol boundaries, without changing transitions.
func ObserveTransitions(ctx context.Context, observer func(string)) context.Context {
	return context.WithValue(ctx, transitionObserverKey{}, observer)
}

// Transition reports a boundary synchronously; absent observers cost no I/O.
func Transition(ctx context.Context, name string) {
	if observer, ok := ctx.Value(transitionObserverKey{}).(func(string)); ok && observer != nil {
		observer(name)
	}
}
