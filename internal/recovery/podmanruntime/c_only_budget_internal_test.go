package podmanruntime

import (
	"math"
	"testing"
	"time"
)

func TestCOnlyGlobalCapCoversPinnedModelReservations(t *testing.T) {
	const globalCapUSD = 1.00
	cases := []struct {
		model string
		want  float64
	}{
		{"claude-haiku-5-5", 0.557056},
		{"deepseek-v4.1-flash", 0.1081344},
	}
	maxBound := 0.0
	for _, tc := range cases {
		spec, ok := m2RealModels[tc.model]
		if !ok {
			t.Fatalf("configured model %s missing from allowlist", tc.model)
		}
		limits, err := validateM2RealBudget(spec, 90*time.Second, M2RealExplicitMaxRequests, M2RealExplicitMaxCostUSD, true)
		if err != nil {
			t.Fatalf("%s explicit budget rejected: %v", tc.model, err)
		}
		bound := m2RequestCostBound(spec, limits)
		if math.Abs(bound-tc.want) > 1e-12 || bound > globalCapUSD {
			t.Fatalf("%s reservation bound = %g, want %g within global cap %g", tc.model, bound, tc.want, globalCapUSD)
		}
		if bound > maxBound {
			maxBound = bound
		}
	}
	if maxBound <= 0 || maxBound >= globalCapUSD {
		t.Fatalf("max single reservation %g must leave headroom under %g", maxBound, globalCapUSD)
	}
	if 2*maxBound <= globalCapUSD {
		t.Fatalf("two concurrent Haiku reservations %g unexpectedly fit; serialization assumption changed", 2*maxBound)
	}
}
