package runtimeauthority_test

import (
	"errors"

	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"testing"
)

func TestM2ErrorUnwrap(t *testing.T) {
	base := errors.New("base")
	err := &runtimeauthority.M2Error{Code: "x", Err: base}
	if !errors.Is(err, base) {
		t.Fatal("runtimeauthority.M2Error does not unwrap its cause")
	}
	if err.Unwrap() != base {
		t.Fatal("unexpected unwrap")
	}
}
