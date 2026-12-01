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

// RequestContext derives a request context that keeps the client lifecycle
// (cancellation, deadline and values) while carrying the trusted transition
// observer from controller. A controller shutdown also cancels the request, so
// in-flight provider calls stop when the offline run ends. The returned cancel
// function must be called by the HTTP handler.
func RequestContext(client, controller context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(client)
	if observer, ok := controller.Value(transitionObserverKey{}).(func(string)); ok && observer != nil {
		ctx = context.WithValue(ctx, transitionObserverKey{}, observer)
	}
	stop := context.AfterFunc(controller, cancel)
	return ctx, func() {
		stop()
		cancel()
	}
}
