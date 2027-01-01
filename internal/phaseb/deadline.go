package phaseb

import (
	"context"
	"errors"
	"time"
)

// defaultCommandTimeout is the explicit process bound used when no M5
// coordinator deadline is supplied. A campaign run inherits the coordinator's
// absolute deadline instead; the inherited deadline is never extended.
var defaultCommandTimeout = 15 * time.Minute

// commandContext derives a host or guest lifecycle context. An inherited
// deadline from the campaign coordinator is used verbatim (a shorter parent
// deadline still wins inside context), while callers outside M5 keep the
// explicit default limit.
func commandContext(parent context.Context) (context.Context, context.CancelFunc) {
	if parent == nil {
		parent = context.Background()
	}
	if _, ok := parent.Deadline(); ok {
		return context.WithCancel(parent)
	}
	return context.WithTimeout(parent, defaultCommandTimeout)
}

// guestDeadlineContext applies the absolute deadline the host received from
// the campaign coordinator. No deadline argument means a standalone guest run
// keeps the explicit default process limit.
func guestDeadlineContext(parent context.Context, raw string) (context.Context, context.CancelFunc, error) {
	if raw == "" {
		ctx, cancel := commandContext(parent)
		return ctx, cancel, nil
	}
	deadline, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return nil, nil, errors.New("phaseb guest: invalid execution deadline")
	}
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithDeadline(parent, deadline)
	return ctx, cancel, nil
}
