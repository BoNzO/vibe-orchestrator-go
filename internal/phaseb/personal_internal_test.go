package phaseb

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"encoding/json"
	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/discovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/offline"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
	"testing"
)

func TestPersonalProviderConfigRequiresExplicitMode(t *testing.T) {
	cfg := personalConfig(t)
	if err := cfg.Validate(); err != nil {
		t.Fatalf("explicit standalone real-provider config rejected: %v", err)
	}
	for name, invalidate := range map[string]func(*Config){
		"implicit mode":      func(c *Config) { c.ExecutionMode = "" },
		"campaign":           func(c *Config) { c.CampaignID = "m5" },
		"shared journal":     func(c *Config) { c.StateRoot = c.Root },
		"unbounded provider": func(c *Config) { c.ProviderMaxRequests = 0 },
	} {
		t.Run(name, func(t *testing.T) {
			bad := cfg
			invalidate(&bad)
			if err := bad.Validate(); err == nil {
				t.Fatal("incompatible personal config accepted")
			}
		})
	}
}

func personalConfig(t *testing.T) Config {
	t.Helper()
	c, _ := m5RealConfig(t)
	if err := os.Chmod(c.Root, 0o700); err != nil {
		t.Fatal(err)
	}
	state, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(state, 0o700); err != nil {
		t.Fatal(err)
	}
	c.StateRoot, c.Authority, c.Continuity = state, filepath.Join(state, "authority.json"), filepath.Join(state, "continuity.json")
	dbPath := filepath.Join(state, "state.db")
	if err := os.WriteFile(dbPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(c.Continuity, []byte(`{"version":1,"domains":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	store := runtimeauthority.NewStore(c.Authority)
	store.ContinuityPath = c.Continuity
	record, token, err := store.Create(runtimeauthority.CreateRequest{
		DomainRoot: c.Root, Journal: dbPath, VMName: c.VMName, MachineID: c.MachineID, InstanceID: c.InstanceID,
	})
	if err != nil {
		t.Fatal(err)
	}
	c.GuestToken, c.Epoch = token, record.Epoch

	c.ExecutionMode, c.CampaignID = personalMode, ""
	c.Model = c.PlannerModel
	c.MaxAttempts, c.MaxWallSeconds = 1, 300
	c.MaxInputTokens, c.MaxOutputTokens = 2000000, 100000
	c.ProviderMaxRequests, c.ProviderMaxCostUSD = 4, 3.21
	c.WallSemantics = storage.WallSemanticsActiveV2
	limits, err := personalTestLimits(c)
	if err != nil {
		t.Fatal(err)
	}
	c.MaxCostUSD = limits.MaxRequestCostUSD * 2.5
	return c
}

func personalTestLimits(c Config) (gateway.Limits, error) {
	return podmanruntime.RealProviderLimits(c.Model, c.attemptTimeout(), c.providerRequests(), c.providerCost(), c.providerExplicitBudget())
}

type personalRoundTrip func(*http.Request) (*http.Response, error)

func (f personalRoundTrip) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestPersonalLifecycleAuthorizesAndAccounts(t *testing.T) {
	t.Run("delivery", func(t *testing.T) { testPersonalLifecycle(t, true) })
	t.Run("cost limit", func(t *testing.T) { testPersonalLifecycle(t, false) })
}

func testPersonalLifecycle(t *testing.T, deliver bool) {
	t.Helper()
	cfg := personalConfig(t)
	if deliver {
		cfg.MaxCostUSD *= 2
		cfg.Policy.Checks = append(cfg.Policy.Checks, verification.Check{
			ID: "trusted-task", Command: []string{"trusted-task"}, Mandatory: true,
			Covers: []string{"FR-01"}, Scope: verification.ScopeTask,
		})
		cfg.Policy.FunctionalBindingVersion = verification.FunctionalBindingVersion
		cfg.Policy.FunctionalBindings = []verification.FunctionalBinding{{
			RequirementID: "FR-01", CheckID: "trusted-task", TestFile: "app_test.go", TestName: "TestMarker",
		}}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	configPath := filepath.Join(cfg.StateRoot, "personal.json")
	writeConfig := func(c Config) {
		t.Helper()
		raw, err := json.Marshal(c)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(configPath, raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	writeConfig(cfg)
	oldGateway, oldPlanner, oldRun := newPersonalProviderGateway, newPlannerRunner, runCompose
	t.Cleanup(func() {
		newPersonalProviderGateway, newPlannerRunner, runCompose = oldGateway, oldPlanner, oldRun
	})
	var provider *gateway.Gateway
	reply := syntheticPlanJSON
	probes, calls, headroom := 0, 0, 95
	newPersonalProviderGateway = func(_ string, key []byte, _ http.RoundTripper, db *storage.DB, policy gateway.PersonalPolicy) (*gateway.Gateway, error) {
		client := personalRoundTrip(func(r *http.Request) (*http.Response, error) {
			var body string
			switch {
			case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/v1/usage"):
				probes++
				body = fmt.Sprintf(`{"usage":{"rolling":{"status":"ok","percent":%d,"resetsAt":"x"},"weekly":{"status":"ok","percent":20,"resetsAt":"y"},"monthly":{"status":"ok","percent":30,"resetsAt":"z"}}}`, headroom)
			case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, podmanruntime.M2RealChatPath):
				calls++
				body = fmt.Sprintf(`{"object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":%q},"finish_reason":"stop"}],"usage":{"prompt_tokens":35,"completion_tokens":8,"cost":0,"opencode":{"billing_source":"go","list_cost":0.001,"allowance":0.001}}}`, reply)
			default:
				return nil, fmt.Errorf("unexpected provider path %q", r.URL.Path)
			}
			return jsonResponse(r, []byte(body)), nil
		})
		g, err := gateway.NewPersonalDurable("http://127.0.0.1:9", key, client, db, policy)
		provider = g
		return g, err
	}
	newPlannerRunner = func(c Config, _ *podmanruntime.OfflineLauncher, db *storage.DB, _ string) (orchestrator.AgentRunner, error) {
		return opencode.FuncRunner(func(ctx context.Context, _ opencode.RunConfig) (opencode.Outcome, error) {
			response := personalTestRequest(t, ctx, db, provider, c, "personal-plan", http.StatusOK)
			return personalTestOutcome(response)
		}), nil
	}
	invoke := func(args ...string) (int, string, string) {
		var out, diag bytes.Buffer
		code := ProductMainContext(ctx, append([]string{"--config", configPath}, args...), nil, &out, &diag)
		return code, out.String(), diag.String()
	}
	if code, out, diag := invoke("--check"); code != 0 || !strings.Contains(out, "not_probed") || probes != 0 {
		t.Fatalf("check: %d %s %s, probes=%d", code, out, diag, probes)
	}
	if code, _, diag := invoke("--plan"); code == 0 || !strings.Contains(diag, "--authorize-provider") || probes != 0 {
		t.Fatalf("plan without consent: %d %s, probes=%d", code, diag, probes)
	}
	if code, _, diag := invoke("--plan", "--authorize-provider"); code == 0 || !strings.Contains(diag, "usage preflight") || probes != 1 || calls != 0 {
		t.Fatalf("insufficient quota: %d %s, probes=%d, calls=%d", code, diag, probes, calls)
	}
	headroom = 10
	code, out, diag := invoke("--plan", "--authorize-provider")
	var planned struct {
		Status     string
		ApprovalID string `json:"approval_id"`
		Plan       json.RawMessage
	}
	if code != 0 || json.Unmarshal([]byte(out), &planned) != nil || planned.Status != "awaiting_plan_approval" ||
		planned.ApprovalID == "" || !strings.Contains(string(planned.Plan), "Controller marker") || probes != 2 || calls != 1 {
		t.Fatalf("plan: %d %s %s, probes=%d, calls=%d", code, out, diag, probes, calls)
	}
	if code, _, diag := invoke("--run"); code == 0 || !strings.Contains(diag, "requires approval by owner") || probes != 2 || calls != 1 {
		t.Fatalf("unapproved run: %d %s, probes=%d, calls=%d", code, diag, probes, calls)
	}
	db, err := storage.Open(filepath.Join(cfg.stateRoot(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := orchestrator.ApprovePlan(ctx, db, nil, cfg.RunID, planned.ApprovalID, "owner", true, "personal test approval", "test"); err != nil {
		t.Fatal(err)
	}
	changed := cfg
	changed.ProviderMaxRequests--
	writeConfig(changed)
	if code, _, diag := invoke("--run"); code == 0 || !strings.Contains(diag, "configuration changed") || probes != 2 || calls != 1 {
		t.Fatalf("changed grant budget: %d %s, probes=%d, calls=%d", code, diag, probes, calls)
	}
	writeConfig(cfg)
	headroom = 95
	if code, _, diag := invoke("--run"); code == 0 || !strings.Contains(diag, "usage preflight") || probes != 3 || calls != 1 {
		t.Fatalf("run with depleted quota: %d %s, probes=%d, calls=%d", code, diag, probes, calls)
	}

	// Run through product seeding/binding, then replace the VM boundary with
	// a scheduler start and the same provider grant and ledger calls it uses.
	headroom = 10
	if deliver {
		installPersonalGuestFixture(t, cfg, func(c Config, db *storage.DB) orchestrator.AgentRunner {
			return opencode.FuncRunner(func(ctx context.Context, _ opencode.RunConfig) (opencode.Outcome, error) {
				tasks, err := db.ListTasks(ctx, db, c.RunID)
				if err != nil || len(tasks) != 1 {
					return opencode.Outcome{}, fmt.Errorf("personal reviewer fixture: %v %v", tasks, err)
				}
				reply = syntheticReview(tasks[0].ID)
				response := personalTestRequest(t, ctx, db, provider, c, fmt.Sprintf("personal-review-%d", calls+1), http.StatusOK)
				return personalTestOutcome(response)
			})
		})
		code, out, diag := invoke("--run")
		if code != 0 || !strings.Contains(out, `"completed":true`) || probes != 4 || calls != 3 {
			t.Fatalf("completed run: %d %s %s, probes=%d, calls=%d", code, out, diag, probes, calls)
		}
		if _, err := os.Stat(filepath.Join(cfg.runDir(), "delivery-manifest.json")); err != nil {
			t.Fatalf("delivery manifest missing: %v", err)
		}
		assertPersonalLedger(t, ctx, db, 3)
		return
	}
	runCompose = func(ctx context.Context, c Config) (*Composition, error) {
		comp, err := Compose(ctx, c)
		if err != nil {
			return nil, err
		}
		comp.newGuest = func() (*exec.Cmd, error) {
			limits := orchestrator.Limits{MaxAttempts: c.MaxAttempts, MaxReplans: c.MaxReplans,
				MaxInputTokens: c.MaxInputTokens, MaxOutputTokens: c.MaxOutputTokens, MaxWallSeconds: c.MaxWallSeconds,
				MaxCostUSD: c.MaxCostUSD, WallSemantics: c.WallSemantics}
			if err := orchestrator.StartRun(ctx, comp.DB, c.RunID, limits, "personal-test", orchestrator.ActorOrchestrator, "test"); err != nil {
				return nil, err
			}
			personalTestRequest(t, ctx, comp.DB, provider, c, "personal-run", http.StatusOK)
			personalTestRequest(t, ctx, comp.DB, provider, c, "personal-over-cap", http.StatusForbidden)
			return nil, errors.New("hermetic guest boundary reached")
		}
		return comp, nil
	}
	if code, _, diag := invoke("--run"); code == 0 || !strings.Contains(diag, "hermetic guest boundary reached") || probes != 4 || calls != 2 {
		t.Fatalf("approved run: %d %s, probes=%d, calls=%d", code, diag, probes, calls)
	}
	assertPersonalLedger(t, ctx, db, 2)
}

func assertPersonalLedger(t *testing.T, ctx context.Context, db *storage.DB, want int) {
	t.Helper()
	var records int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM gateway_requests
		WHERE state='observed' AND reserved_cost_usd>0 AND reserved_input_tokens>0 AND billing_source='go'`).Scan(&records); err != nil || records != want {
		t.Fatalf("durable requests: %d %v", records, err)
	}
	var campaignCalls int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM campaign_calls").Scan(&campaignCalls); err != nil || campaignCalls != 0 {
		t.Fatalf("personal calls in campaign ledger: %d %v", campaignCalls, err)
	}
}

func personalTestOutcome(response string) (opencode.Outcome, error) {
	var result struct {
		Choices []struct {
			Message struct{ Content string }
		}
	}
	if err := json.Unmarshal([]byte(response), &result); err != nil || len(result.Choices) != 1 {
		return opencode.Outcome{}, fmt.Errorf("unexpected provider fixture response: %s (%v)", response, err)
	}
	return opencode.Outcome{Result: opencode.Result{TerminalReason: "stop", Texts: []string{result.Choices[0].Message.Content}}}, nil
}

// Read-only provider calls in this fixture have a checkpoint and ledger but
// no retained container. Only the guest worker has a staged container.
type personalRetainedFixture struct{ hermeticGuestLauncher }

func (f *personalRetainedFixture) ObserveRetainedAll(ctx context.Context, history []recovery.Intent) ([]podmanruntime.RetainedEffect, error) {
	var workers []recovery.Intent
	for _, intent := range history {
		if _, err := os.Stat(f.StagePath(intent.ID)); err == nil {
			workers = append(workers, intent)
		} else if !os.IsNotExist(err) {
			return nil, err
		}
	}
	return f.hermeticGuestLauncher.ObserveRetainedAll(ctx, workers)
}

func installPersonalGuestFixture(t *testing.T, cfg Config, reviewer func(Config, *storage.DB) orchestrator.AgentRunner) {
	t.Helper()
	oldReview, oldVerify, oldAudit := newReviewerRunner, newPodmanVerification, newHostAudit
	t.Cleanup(func() { newReviewerRunner, newPodmanVerification, newHostAudit = oldReview, oldVerify, oldAudit })
	newReviewerRunner = func(c Config, _ *podmanruntime.OfflineLauncher, db *storage.DB, _ string) (orchestrator.AgentRunner, error) {
		return reviewer(c, db), nil
	}
	newPodmanVerification = func(_ string, image string, ledger verification.RuntimeEffectLedger) (verification.Runtime, error) {
		return fixtureVerifyRuntime{image: image, ledger: ledger}, nil
	}
	newHostAudit = func(j discovery.Journal, _ offline.Launcher, records string) (func(context.Context, string) error, error) {
		d, err := discovery.New(j, &personalRetainedFixture{hermeticGuestLauncher{root: cfg.Stages}}, records)
		if err != nil {
			return nil, err
		}
		return d.AuditIdle, nil
	}
	runCompose = func(ctx context.Context, c Config) (*Composition, error) {
		comp, err := Compose(ctx, c)
		if err != nil {
			return nil, err
		}
		comp.RequireM2 = false // Podman worker/relay effects are replaced by the guest fixture.
		comp.newGuest = func() (*exec.Cmd, error) {
			guest := c
			guest.Authority, guest.Continuity, guest.ProviderKeyFile = "", "", ""
			guest.DomainRef, guest.JournalRef = comp.guestInfo.DomainRef, comp.guestInfo.JournalRef
			guest.GatewayPort = 8080
			raw, err := json.Marshal(guest)
			if err != nil {
				return nil, err
			}
			path := filepath.Join(c.Root, "personal-guest.json")
			if err := os.WriteFile(path, raw, 0o600); err != nil {
				return nil, err
			}
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestPhaseBGuestMainHelper$")
			cmd.Env = append(os.Environ(), "GO_WANT_PHASEB_GUESTMAIN=1", "PHASEB_GUEST_CONFIG="+path, "PHASEB_GUEST_ROOT="+c.Root, "PHASEB_GUEST_STAGES="+c.Stages)
			return cmd, nil
		}
		return comp, nil
	}
}

func personalTestRequest(t *testing.T, ctx context.Context, db *storage.DB, g *gateway.Gateway, c Config, intent string, want int) string {
	t.Helper()
	if _, err := db.PrepareExecutionIntent(ctx, intent, c.RunID, c.Source); err != nil {
		t.Fatal(err)
	}
	if _, _, err := recordIsolatedCheckpoint(ctx, db, c.Source, c.RunID, intent, c.Baseline); err != nil {
		t.Fatal(err)
	}
	if _, err := db.AuthorizeExecutionIntent(ctx, intent, 2); err != nil {
		t.Fatal(err)
	}
	limits, err := personalTestLimits(c)
	if err != nil {
		t.Fatal(err)
	}
	model := strings.TrimPrefix(c.Model, podmanruntime.M2RealProviderID+"/")
	route := gateway.Route{Provider: "opencode-go", Path: podmanruntime.M2RealChatPath, Model: model, Engine: string(podmanruntime.HarnessOpenCode)}
	bad := limits
	bad.MaxRequestCostUSD /= 2
	if _, err := g.Authorize(intent, route, bad, time.Now().Add(time.Minute)); err == nil {
		t.Fatal("guest lowered host-derived reservation")
	}
	token, err := g.Authorize(intent, route, limits, time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, route.Path, strings.NewReader(fmt.Sprintf(
		`{"model":%q,"stream":false,"max_tokens":128,"messages":[{"role":"user","content":"fixture"}]}`, model)))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Vibe-Intent", intent)
	resp := httptest.NewRecorder()
	g.ServeHTTP(resp, req)
	if resp.Code != want {
		t.Fatalf("provider request %s: HTTP %d want %d: %s", intent, resp.Code, want, resp.Body.String())
	}
	if err := g.Revoke(intent); err != nil {
		t.Fatal(err)
	}
	if _, err := db.SettleExecutionIntent(ctx, intent, 3, "authorized", "aborted", "hermetic"); err != nil {
		t.Fatal(err)
	}
	return resp.Body.String()
}

func TestPersonalLifecycleHonorsSuspendedAdmissions(t *testing.T) {
	cfg := personalConfig(t)
	raw, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(cfg.StateRoot, "pilot.json")
	if err := os.WriteFile(configPath, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg.StateRoot, workspace.AdmissionsMarker), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	oldPlan, oldRun := planCompose, runCompose
	t.Cleanup(func() { planCompose, runCompose = oldPlan, oldRun })
	refuse := func(context.Context, Config) (*Composition, error) {
		t.Error("composition entered despite suspended admissions")
		return nil, errors.New("unexpected composition")
	}
	planCompose, runCompose = refuse, refuse
	for _, action := range [][]string{{"--plan", "--authorize-provider"}, {"--run"}} {
		var diag bytes.Buffer
		if code := ProductMainWithIO(append([]string{"--config", configPath}, action...), nil, io.Discard, &diag); code == 0 || !strings.Contains(diag.String(), "admissions suspended") {
			t.Fatalf("lifecycle %v accepted suspended state: %d %s", action, code, diag.String())
		}
	}
	archive := t.TempDir()
	if err := os.WriteFile(filepath.Join(archive, workspace.RestoreMarker), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	archiveCfg := filepath.Join(archive, "pilot.json")
	if err := os.WriteFile(archiveCfg, raw, 0o600); err != nil {
		t.Fatal(err)
	}
	var diag bytes.Buffer
	if code := ProductMainWithIO([]string{"--config", archiveCfg, "--run"}, nil, io.Discard, &diag); code == 0 || !strings.Contains(diag.String(), "read-only archive") {
		t.Fatalf("lifecycle accepted archived config: %d %s", code, diag.String())
	}
}
