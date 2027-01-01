package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/campaign"
	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/phaseb"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func normalizeM5Model(model string) string {
	for _, prefix := range []string{"opencode-go/", "vibe-gateway/"} {
		if strings.HasPrefix(model, prefix) {
			return strings.TrimPrefix(model, prefix)
		}
	}
	return model
}

func m5OpenCodeConfig(baseURL, token, intent, modelID, display string, output int) ([]byte, error) {
	config := map[string]any{
		"model":      podmanruntime.M2RealProviderID + "/" + modelID,
		"autoupdate": false,
		"share":      "disabled",
		"plugin":     []string{},
		"agent": map[string]any{
			"build": map[string]any{"model": podmanruntime.M2RealProviderID + "/" + modelID},
		},
		"permission": map[string]string{
			"bash": "allow", "edit": "allow", "read": "allow",
			"webfetch": "deny", "task": "deny", "skill": "deny",
		},
		"provider": map[string]any{
			podmanruntime.M2RealProviderID: map[string]any{
				"npm":  "@ai-sdk/openai-compatible",
				"name": "OpenCode Go",
				"options": map[string]any{
					"baseURL": baseURL,
					"apiKey":  token,
					"headers": map[string]string{"X-Vibe-Intent": intent},
				},
				"models": map[string]any{
					modelID: map[string]any{
						"name":  display,
						"limit": map[string]int{"context": 65536, "output": output},
					},
				},
			},
		},
	}
	return json.Marshal(config)
}

var m5NewProviderGateway = func(providerKey []byte, guard gateway.CampaignGuard) (*gateway.Gateway, error) {
	return gateway.NewCampaign("https://opencode.ai/inference/go", providerKey, guard)
}

const (
	m5ArmMaxRequestBytes = 1 << 20
	// R2 slot 11 arm B produced a legitimate normalized chat stream of
	// 1,048,643 bytes, 67 bytes over the prior 1 MiB cap. The normalized
	// ceiling is raised prospectively to 2 MiB while the gateway raw 64 MiB
	// ceiling and preventive per-call cost reservation remain unchanged.
	m5ArmMaxResponseBytes  = 2 << 20
	m5ArmMaxRequestCostUSD = 0.25
)

func m5ArmLimits(output int) gateway.Limits {
	return gateway.Limits{
		MaxRequests: 100, MaxRequestBytes: m5ArmMaxRequestBytes, MaxResponseBytes: m5ArmMaxResponseBytes,
		MaxOutputTokens: int64(output), MaxRequestCostUSD: m5ArmMaxRequestCostUSD, MaxCostUSD: 0,
		Timeout: 2 * time.Minute, StrictRequest: true, RequireIncludedAllowance: true, RequireSession: true,
	}
}

func runM5ArmAB(ctx context.Context, ledger *campaign.Ledger, campaignID, runID, arm, model, keyFile, workspace string, args, baseEnv []string, stdout, stderr io.Writer) error {
	modelID := normalizeM5Model(model)
	display, output, ok := podmanruntime.M2RealModel(modelID)
	if !ok {
		return fmt.Errorf("m5 arm %s: model %q is not allowlisted", arm, model)
	}
	if workspace != "" {
		info, err := os.Stat(workspace)
		if err != nil || !info.IsDir() {
			return fmt.Errorf("m5 arm %s: workspace unavailable: %s", arm, workspace)
		}
		if arm == "B" {
			script := filepath.Join(workspace, "scripts", "m5", "arm-b-visible-check.sh")
			info, err := os.Stat(script)
			if err != nil || info.IsDir() {
				return fmt.Errorf("m5 arm B: visible check script missing")
			}
		}
	}
	key, err := readProviderKeyFile(keyFile)
	if err != nil {
		return fmt.Errorf("m5 arm %s: provider credential: %w", arm, err)
	}
	defer func() {
		for i := range key {
			key[i] = 0
		}
	}()
	guard, err := ledger.RunGuard(campaignID, runID, arm)
	if err != nil {
		return err
	}
	g, err := m5NewProviderGateway(key, guard)
	if err != nil {
		return err
	}
	defer g.Close()
	server, listener, err := serveM2Gateway(g, ctx)
	if err != nil {
		return err
	}
	defer func() { _ = server.Close() }()
	port := listener.Addr().(*net.TCPAddr).Port
	intent := runID
	limits := m5ArmLimits(output)
	token, err := g.Authorize(intent, gateway.Route{Provider: "opencode-go", Model: modelID, Path: "/openai/v1/chat/completions"}, limits, time.Now().Add(2*time.Hour))
	if err != nil {
		return err
	}
	config, err := m5OpenCodeConfig(fmt.Sprintf("http://127.0.0.1:%d/openai/v1", port), token, intent, modelID, display, output)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Dir = workspace
	cmd.Env = append(baseEnv, "PWD="+workspace, "OPENCODE_CONFIG_CONTENT="+string(config))
	cmd.Stdin = os.Stdin
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	return cmd.Run()
}

func m5ArmCRegistration(configPath string) (root, fixtureIdentity string, err error) {
	cfg, err := phaseb.Load(configPath)
	if err != nil {
		return "", "", err
	}
	root = cfg.Root
	fixtureIdentity = cfg.DomainRef
	if fixtureIdentity == "" {
		store := runtimeauthority.NewStore(cfg.Authority)
		store.ContinuityPath = cfg.Continuity
		record, err := store.Load()
		if err != nil {
			return "", "", err
		}
		if record.DomainRoot != root || record.DomainRef == "" {
			return "", "", fmt.Errorf("m5 arm C: fixture root identity mismatch")
		}
		fixtureIdentity = record.DomainRef
	}
	return root, fixtureIdentity, nil
}

var m5ProductMainContext = phaseb.ProductMainContext

func runM5ArmC(ctx context.Context, db *storage.DB, dbPath, campaignID, runID, configPath string, stdout, stderr io.Writer) error {
	cfg, err := phaseb.Load(configPath)
	if err != nil {
		return err
	}
	if cfg.RunID != runID {
		return fmt.Errorf("m5 arm C: phase B run_id %q does not match --run-id %q", cfg.RunID, runID)
	}
	if cfg.CampaignID != campaignID {
		return fmt.Errorf("m5 arm C: phase B campaign_id %q does not match --campaign %q", cfg.CampaignID, campaignID)
	}
	stateRoot := cfg.StateRoot
	if stateRoot == "" {
		stateRoot = cfg.Root
	}
	stateDB := filepath.Clean(filepath.Join(stateRoot, "state.db"))
	if filepath.Clean(dbPath) != stateDB {
		return fmt.Errorf("m5 arm C: campaign database must be the Phase B state database %s", stateDB)
	}
	runAction := func(action string) error {
		code := m5ProductMainContext(ctx, []string{"--config", configPath, action}, os.Stdin, stdout, stderr)
		if code != 0 {
			return fmt.Errorf("m5 arm C: lifecycle %s failed with exit %d", action, code)
		}
		return nil
	}
	if err := runAction("--check"); err != nil {
		return err
	}
	if err := runAction("--plan"); err != nil {
		return err
	}
	var approvalID string
	if err := db.QueryRowContext(ctx, `SELECT id FROM approvals WHERE run_id=? AND kind=? AND status='pending' ORDER BY requested_at DESC LIMIT 1`, runID, orchestrator.ApprovalKindPlan).Scan(&approvalID); err != nil {
		return fmt.Errorf("m5 arm C: pending plan approval unavailable: %w", err)
	}
	if err := orchestrator.ApprovePlan(ctx, db, clock.System{}, runID, approvalID, "owner", true, "M5 dry-run automated owner approval", "m5-auto-approval"); err != nil {
		return fmt.Errorf("m5 arm C: owner approval failed: %w", err)
	}
	return runAction("--run")
}
