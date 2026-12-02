package verification

import (
	"context"
	"fmt"

	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
)

// GuestValidator is the host-side authority check. In production it is backed by
// the host authority file; in tests it can be a real Store. A nil validator fails
// closed.
type GuestValidator interface {
	ValidateGuest(runtimeauthority.Guest) error
}

// AuthorityRuntime binds a Runtime to one guest authority generation. It
// revalidates before every check, so a fence/epoch change invalidates a running
// controller. It does not prove backend termination; that remains the separate
// fencing protocol.
type AuthorityRuntime struct {
	host  GuestValidator
	guest runtimeauthority.Guest
	inner Runtime
}

// NewAuthorityRuntime fails when the host authority is missing or the guest is
// not currently authorized. No host fallback exists.
func NewAuthorityRuntime(host GuestValidator, guest runtimeauthority.Guest, inner Runtime) (*AuthorityRuntime, error) {
	if host == nil || inner == nil {
		return nil, fmt.Errorf("verification: host authority and runtime are required")
	}
	if err := host.ValidateGuest(guest); err != nil {
		return nil, err
	}
	return &AuthorityRuntime{host: host, guest: guest, inner: inner}, nil
}

// Identity delegates to the admitted runtime; the authority does not invent one.
func (r *AuthorityRuntime) Identity() string { return r.inner.Identity() }

// Run revalidates the guest generation immediately before execution.
func (r *AuthorityRuntime) Run(ctx context.Context, req RuntimeRequest) (RuntimeOutcome, error) {
	if err := r.host.ValidateGuest(r.guest); err != nil {
		return RuntimeOutcome{}, fmt.Errorf("verification: guest authority rejected: %w", err)
	}
	return r.inner.Run(ctx, req)
}
