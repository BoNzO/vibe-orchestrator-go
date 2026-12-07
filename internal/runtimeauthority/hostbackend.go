package runtimeauthority

import "context"

// HostObservation is produced by an injected trusted host command boundary. It
// separates the durable machine identity from the concrete backend incarnation.
type HostObservation struct {
	VMName                  string
	MachineID               string
	InstanceID              string
	MachineState            string
	ProcessAlive            bool
	SocketReachable         bool
	RunningWorkers          int
	RestartPoliciesVerified bool
}

// HostObserver is the only boundary the adapter uses. Tests inject a synthetic
// observer; the Phase B recovery composition binds read-only host probes.
type HostObserver interface {
	Observe(ctx context.Context, vmName string) (HostObservation, error)
}

// ObservedBackend maps a trusted observation to the authority's BackendState. It
// never infers termination from an exit code or elapsed time.
type ObservedBackend struct {
	Observer HostObserver
}

func (b ObservedBackend) Probe(ctx context.Context, vmName string) (BackendState, error) {
	if b.Observer == nil {
		return BackendState{}, ErrUnauthorized
	}
	o, err := b.Observer.Observe(ctx, vmName)
	if err != nil {
		return BackendState{}, err
	}
	return BackendState(o), nil
}
