//go:build !darwin

package runtimeauthority

import "context"

// realHostAutoStartProbe fails closed on platforms whose host auto-start
// mechanism has no positive observation here.
func realHostAutoStartProbe() func(context.Context, string) (bool, error) {
	return func(context.Context, string) (bool, error) { return false, nil }
}
