package runtimeauthority

import (
	"context"
	"fmt"
)

// VerifyRecoveryHold binds durable fencing evidence to the current backend
// incarnation before a host-side recovery operation can change the journal.
func (s *Store) VerifyRecoveryHold(ctx context.Context, observer HostObserver) (Record, error) {
	if s == nil || observer == nil {
		return Record{}, ErrUnauthorized
	}
	r, err := s.Load()
	if err != nil {
		return Record{}, err
	}
	if r.State != StateRecoveryHold || r.GrantRevocation != "revoked" || r.Termination == nil ||
		r.Termination.VMName != r.VMName || r.Termination.MachineID != r.MachineID ||
		r.Termination.InstanceID != r.InstanceID || r.Termination.MachineState != "stopped" ||
		r.Termination.ProcessAlive || r.Termination.SocketReachable || r.RecoveryInstanceID == "" ||
		r.RecoveryInstanceID == r.InstanceID {
		return Record{}, fmt.Errorf("%w: recovery hold lacks complete fencing evidence", ErrIncomplete)
	}
	dev, ino, err := journalIdentity(r.Journal)
	if err != nil || dev != r.JournalDev || ino != r.JournalIno {
		return Record{}, fmt.Errorf("%w: recovery journal identity changed", ErrUnauthorized)
	}
	o, err := observer.Observe(ctx, r.VMName)
	if err != nil {
		return Record{}, err
	}
	if o.VMName != r.VMName || o.MachineID != r.MachineID || o.InstanceID != r.RecoveryInstanceID ||
		o.MachineState != "running" || !o.ProcessAlive || !o.SocketReachable ||
		o.RunningWorkers != 0 || !o.RestartPoliciesVerified {
		return Record{}, fmt.Errorf("%w: current recovery incarnation is not isolated", ErrIncomplete)
	}
	return r, nil
}
