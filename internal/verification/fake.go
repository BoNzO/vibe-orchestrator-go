package verification

import "context"

// FakeRuntime replaces only the external execution boundary in hermetic
// tests. It never executes a host process: the handler observes the
// disposable directory and returns a synthetic outcome.
type FakeRuntime struct {
	Name    string
	Handler func(RuntimeRequest) (RuntimeOutcome, error)
}

// Identity reports the synthetic runtime identity recorded in manifests.
func (f FakeRuntime) Identity() string {
	if f.Name == "" {
		return "fake-runtime/v1"
	}
	return f.Name
}

// Run invokes the handler; with no handler it reports a passing empty run.
func (f FakeRuntime) Run(_ context.Context, req RuntimeRequest) (RuntimeOutcome, error) {
	if f.Handler != nil {
		return f.Handler(req)
	}
	return RuntimeOutcome{ExitCode: 0}, nil
}
