package phaseb

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestHostLoopSeparatesAgenticRoles(t *testing.T) {
	c, helper := fixture(t)
	c.Plan = nil
	c.PlannerAgent, c.PlannerModel = "plan", "opencode-go/claude-haiku-5-5"
	c.PlanSchema = filepath.Join(c.Root, "plan.schema.json")
	if err := os.WriteFile(c.PlanSchema, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	c.Agent, c.Model = "build", "opencode-go/deepseek-v4.1-flash"
	c.ReviewerAgent, c.ReviewerModel = "plan", "opencode-go/claude-haiku-5-5"
	comp, err := ComposeWithCommand(context.Background(), c, helper)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = comp.Close() }()
	got := comp.Loop
	if got.ArchitectAgent != c.Agent || got.ArchitectModel != c.PlannerModel || got.DeveloperAgent != c.Agent || got.DeveloperModel != c.Model || got.ReviewerAgent != c.ReviewerAgent || got.ReviewerModel != c.ReviewerModel {
		t.Fatalf("host role routing differs from configured models: %+v", got)
	}
}

func TestGuestLoopSeparatesAgenticRoles(t *testing.T) {
	c := Config{PlannerAgent: "plan", PlannerModel: "opencode-go/claude-haiku-5-5", Agent: "build", Model: "opencode-go/deepseek-v4.1-flash", ReviewerAgent: "plan", ReviewerModel: "opencode-go/claude-haiku-5-5"}
	got := guestLoopConfig(c)
	if got.ArchitectAgent != c.Agent || got.ArchitectModel != c.PlannerModel || got.DeveloperAgent != c.Agent || got.DeveloperModel != c.Model || got.ReviewerEnabled {
		t.Fatalf("guest role routing differs from configured models: %+v", got)
	}
}

func TestGuestLoopDeterministicRoleFallback(t *testing.T) {
	c := Config{Agent: "build", Model: "vibe-fixture/developer"}
	got := guestLoopConfig(c)
	if got.ArchitectAgent != c.Agent || got.ArchitectModel != c.Model {
		t.Fatalf("deterministic role fallback differs from developer config: %+v", got)
	}
}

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

func TestCampaignIDValidationAndGuardComposition(t *testing.T) {
	c, _ := fixture(t)
	c.CampaignID = "bad id"
	if err := c.Validate(); err == nil {
		t.Fatal("invalid campaign id accepted")
	}
	c, helper := fixture(t)
	c.CampaignID = "m5"
	c.DomainRef = registerFixtureCampaignSlot(t, c, "m5", c.RunID, 1)
	comp, err := ComposeWithCommand(context.Background(), c, helper)
	if err != nil {
		t.Fatal(err)
	}
	_ = comp.Close()
}
