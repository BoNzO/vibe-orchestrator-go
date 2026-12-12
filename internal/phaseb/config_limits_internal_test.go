package phaseb

import (
	"context"
	"testing"
)

func TestHostLoopUsesConfiguredLimits(t *testing.T) {
	c, helper := fixture(t)
	c.MaxAttempts, c.MaxReplans, c.MaxWallSeconds = 3, 2, 91
	c.MaxInputTokens, c.MaxOutputTokens = 123, 45
	c.MaxCostUSD, c.RecoveryReserveUSD = 1.25, 0.2
	comp, err := ComposeWithCommand(context.Background(), c, helper)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = comp.Close() }()
	got := comp.Loop
	if got.MaxAttempts != c.MaxAttempts || got.MaxReplans != c.MaxReplans || got.MaxWallSeconds != c.MaxWallSeconds || got.MaxInputTokens != c.MaxInputTokens || got.MaxOutputTokens != c.MaxOutputTokens || got.MaxCostUSD != c.MaxCostUSD || got.RecoveryReserveUSD != c.RecoveryReserveUSD {
		t.Fatalf("host limits differ from authorized config: %+v", got)
	}
}

func TestGuestLoopUsesConfiguredLimits(t *testing.T) {
	c := Config{MaxAttempts: 3, MaxReplans: 2, MaxWallSeconds: 91, MaxInputTokens: 123, MaxOutputTokens: 45, MaxCostUSD: 1.25, RecoveryReserveUSD: 0.2}
	got := guestLoopConfig(c)
	if got.MaxAttempts != c.MaxAttempts || got.MaxReplans != c.MaxReplans || got.MaxWallSeconds != c.MaxWallSeconds || got.MaxInputTokens != c.MaxInputTokens || got.MaxOutputTokens != c.MaxOutputTokens || got.MaxCostUSD != c.MaxCostUSD || got.RecoveryReserveUSD != c.RecoveryReserveUSD {
		t.Fatalf("guest limits differ from authorized config: %+v", got)
	}
}
