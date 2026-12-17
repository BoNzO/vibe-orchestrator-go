package phaseb

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

func m5KeyFile(t *testing.T, private bool) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "m5-provider-key-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	dir, err = filepath.EvalSymlinks(dir)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "provider.key")
	mode := os.FileMode(0o600)
	if !private {
		mode = 0o644
	}
	if err := os.WriteFile(path, []byte("sk-probe-key\n"), mode); err != nil {
		t.Fatal(err)
	}
	return path
}

func m5RealConfig(t *testing.T) (Config, string) {
	t.Helper()
	cfg, _ := fixture(t)
	key := m5KeyFile(t, true)
	cfg.SyntheticUpstream = ""
	cfg.ProviderMode = "real"
	cfg.ProviderKeyFile = key
	cfg.CampaignID = "m5"
	cfg.Model = "vibe-gateway/deepseek-v4.1-flash"
	cfg.PlannerAgent, cfg.PlannerModel = "plan", "vibe-gateway/claude-haiku-5-5"
	cfg.Plan = nil
	cfg.PlanSchema = filepath.Join(cfg.Root, "plan.schema.json")
	if err := os.WriteFile(cfg.PlanSchema, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg.ReviewerAgent, cfg.ReviewerModel = "plan", "vibe-gateway/claude-haiku-5-5"
	return cfg, key
}

func TestRealProviderConfigValidationAndSecretBoundary(t *testing.T) {
	cfg, key := m5RealConfig(t)
	if err := cfg.Validate(); err != nil {
		t.Fatalf("valid real config refused: %v", err)
	}
	if cfg.providerRequests() != podmanruntime.M2RealMaxRequests || cfg.providerCost() != podmanruntime.M2RealMaxCostUSD {
		t.Fatalf("default provider limits: %d %v", cfg.providerRequests(), cfg.providerCost())
	}
	guest := cfg.GuestSettings()
	if guest.ProviderKeyFile != "" || guest.ProviderMode != "real" || guest.ProviderMaxRequests != cfg.ProviderMaxRequests {
		t.Fatalf("guest settings leaked/wrong provider config: %+v", guest)
	}
	cfg.SyntheticUpstream = "http://127.0.0.1:9"
	if err := cfg.Validate(); err == nil {
		t.Fatal("real mode with synthetic upstream accepted")
	}
	cfg.SyntheticUpstream = ""
	cfg.CampaignID = ""
	if err := cfg.Validate(); err == nil {
		t.Fatal("real mode without campaign_id accepted")
	}
	cfg.CampaignID = "m5"
	cfg.ProviderMode = "other"
	if err := cfg.Validate(); err == nil {
		t.Fatal("unknown provider mode accepted")
	}
	cfg.ProviderMode = "real"
	cfg.ProviderKeyFile = m5KeyFile(t, false)
	if err := cfg.Validate(); err == nil {
		t.Fatal("public credential file accepted")
	}
	cfg.ProviderKeyFile = key
	cfg.ProviderMaxRequests = 101
	if err := cfg.Validate(); err == nil {
		t.Fatal("provider max requests outside range accepted")
	}
	cfg.ProviderMaxRequests = 0
	cfg.ProviderMaxCostUSD = 9
	if err := cfg.Validate(); err == nil {
		t.Fatal("provider max cost outside range accepted")
	}
	synth, _ := fixture(t)
	if synth.CampaignID != "" {
		t.Fatal("fixture unexpectedly has campaign")
	}
	synth.ProviderKeyFile = key
	if err := synth.Validate(); err == nil {
		t.Fatal("synthetic mode with provider key accepted")
	}
}

func TestReadProviderKeyFileValidatesPrivateCanonicalContent(t *testing.T) {
	path := m5KeyFile(t, true)
	raw, err := readProviderKeyFile(path)
	if err != nil || string(raw) != "sk-probe-key" {
		t.Fatalf("read key: %q %v", raw, err)
	}
	if err := os.WriteFile(path, []byte("bad key with space"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readProviderKeyFile(path); err == nil {
		t.Fatal("invalid bearer character accepted")
	}
	if err := os.WriteFile(path, []byte(""), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readProviderKeyFile(path); err == nil {
		t.Fatal("empty credential accepted")
	}
	if err := os.WriteFile(path, []byte(strings.Repeat("x", 4097)), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readProviderKeyFile(path); err == nil {
		t.Fatal("oversized credential accepted")
	}
	if _, err := readProviderKeyFile(path + ".missing"); err == nil {
		t.Fatal("missing credential accepted")
	}
}

func TestRealProviderCompositionWiresGatewayAndLauncher(t *testing.T) {
	cfg, _ := m5RealConfig(t)
	cfg.DomainRef = registerFixtureCampaignSlot(t, cfg, cfg.CampaignID, cfg.RunID, 1)
	oldPreflight, oldLauncher := providerPreflight, newRealWorkerLauncher
	defer func() {
		providerPreflight, newRealWorkerLauncher = oldPreflight, oldLauncher
	}()
	providerPreflight = func(context.Context, *gateway.Gateway) error { return nil }
	newRealWorkerLauncher = func(rt *podmanruntime.Runtime, journal podmanruntime.EffectLedger, root, image string, limits workspace.BaselineLimits, db *storage.DB, g *gateway.Gateway, port int, relayBinary, relayHash string, maxRequests int, maxCostUSD float64) (*podmanruntime.OfflineLauncher, error) {
		if maxRequests != podmanruntime.M2RealMaxRequests || maxCostUSD != podmanruntime.M2RealMaxCostUSD {
			t.Fatalf("wrong real limits: %d %v", maxRequests, maxCostUSD)
		}
		return podmanruntime.NewMockOpenCodeLauncher(rt, journal, root, image, limits, db, g, port, relayBinary, relayHash)
	}
	comp, err := ComposeWithCommand(context.Background(), cfg, nil)
	if err != nil {
		t.Fatalf("real composition: %v", err)
	}
	defer func() { _ = comp.Close() }()
	if comp.DB == nil {
		t.Fatal("real composition missing database")
	}
}

func TestPhaseBExplicitProviderBudgetValidation(t *testing.T) {
	cfg, _ := m5RealConfig(t)
	cfg.ProviderMaxRequests, cfg.ProviderMaxCostUSD = 100, 3.21
	if cfg.providerRequests() != 100 || cfg.providerCost() != 3.21 || !cfg.providerExplicitBudget() {
		t.Fatal("explicit provider budget not read back")
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("funded explicit budget rejected: %v", err)
	}
	cfg.ProviderMaxCostUSD = 0.05
	if err := cfg.Validate(); err == nil {
		t.Fatal("unfunded explicit budget accepted")
	}
	cfg.ProviderMaxCostUSD = 3.21
	cfg.ProviderMaxRequests = 101
	if err := cfg.Validate(); err == nil {
		t.Fatal("provider cap above ceiling accepted")
	}
	cfg.ProviderMaxRequests = 100
	cfg.PlannerModel = "vibe-gateway/qwen3.8-max"
	cfg.ProviderMaxCostUSD = 0.5
	if err := cfg.Validate(); err == nil {
		t.Fatal("expensive planner model accepted under insufficient budget")
	}
	cfg.PlannerModel = "vibe-gateway/claude-haiku-5-5"
	cfg.ProviderMaxRequests, cfg.ProviderMaxCostUSD = 0, 0
	if err := cfg.Validate(); err != nil {
		t.Fatalf("legacy defaults rejected: %v", err)
	}
	if cfg.providerRequests() != podmanruntime.M2RealMaxRequests || cfg.providerCost() != podmanruntime.M2RealMaxCostUSD || cfg.providerExplicitBudget() {
		t.Fatal("legacy provider defaults changed")
	}
}
