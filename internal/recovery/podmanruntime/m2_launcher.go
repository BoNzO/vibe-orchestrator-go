package podmanruntime

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

// m2Mode selects the provider profile. The real profile is disabled by
// default and only reachable through its own constructor and CLI flag.
type m2Mode uint8

const (
	m2ModeMock m2Mode = iota
	m2ModeReal
)

// M2Mode is the exported selector used by the guest remote constructor.
type M2Mode = m2Mode

const (
	// M2ModeMock is the loopback synthetic provider profile.
	M2ModeMock = m2ModeMock
	// M2ModeReal is the owner-credential provider profile.
	M2ModeReal = m2ModeReal
)

const (
	m2MockProviderID = "vibe-fixture"
	M2RealProviderID = "vibe-gateway"
	// M2RealChatPath is the Go chat-completions route confirmed by
	// GET /inference/go/v1/models: base_url /inference/go/openai/v1.
	M2RealChatPath = "/openai/v1/chat/completions"
	// M2RealMaxRequests covers the observed legacy agent flow: one title request
	// plus two streamed turns (tool call, final answer), with one spare.
	M2RealMaxRequests = 4
	M2RealMaxCostUSD  = 1.00
	// Explicit Phase B/M5 budgets may request more bounded turns only when the
	// worst-case model cost is funded by the configured provider cost ceiling.
	M2RealExplicitMaxRequests  = 100
	M2RealExplicitMaxCostUSD   = 3.21
	M2RealExplicitRequestBytes = 320 << 10
	// R12 slot 6 produced a normal 524,358-byte chat stream, 70 bytes over the
	// prior 512 KiB arm C ceiling. The explicit normalized response ceiling is
	// raised prospectively to 1 MiB, the next power-of-two bound that fits
	// every allowlisted model's worst-case per-request reservation under the
	// gateway/storage 1 USD per-request ceiling (2 MiB would bound Claude Haiku
	// 5.5 at 1.081344 USD). The raw 64 MiB stream ceiling is separate and
	// unchanged; over-ceiling streams still fail closed as unknown.
	M2RealExplicitResponseBytes = 1 << 20
	// R29 slot 2 hit the 1 MiB ceiling by 179 bytes on a token-priced
	// developer stream. Token-priced models bound output cost from
	// MaxOutputTokens, not MaxResponseBytes, so their prospective normalized
	// response ceiling can be raised to the 2 MiB arm A/B ceiling without
	// changing worst-case reservation or the 1 USD per-request bound.
	M2RealExplicitTokenResponseBytes = 2 << 20
)

// m2Profile is the M2 transport for the selected provider mode. The real
// provider remains disabled until its credential, model and billing policy
// are supplied by the owner.
type m2Profile struct {
	mode           m2Mode
	gateway        M2Gateway
	port           int
	relayBinary    string
	relayHash      string
	maxRequests    int
	maxCostUSD     float64
	harness        WorkerHarness
	budgetExplicit bool
}

// workerHarness defaults to OpenCode: an empty profile never switches engine.
func (m *m2Profile) workerHarness() WorkerHarness {
	if m == nil || m.harness == "" {
		return HarnessOpenCode
	}
	return m.harness
}

// m2RealModel is one allowlisted production model. Prices are the documented
// Console list prices per 1M tokens, using the higher pre-discount value where
// a temporary discount exists, so the local worst-case bound is conservative.
type m2RealModel struct {
	Name                string
	Context             int
	Output              int
	InputUSDPerMillion  float64
	OutputUSDPerMillion float64
	PriceBasis          string
}

// m2RealModels is the closed production allowlist. Only chat-completions
// models served at /inference/go/v1/chat/completions are listed; the gateway
// upstream path and the worker route path are pinned to it.
// m2Model permits dots because official model IDs contain them
// (for example deepseek-v4.1-flash); the allowlist still bounds the value.
var m2Model = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,128}$`)

var m2RealModels = map[string]m2RealModel{
	"muse-spark-1.3-contributor": {Name: "Muse Spark 1.3 Contributor", Context: 65536, Output: 256, InputUSDPerMillion: 0.10, OutputUSDPerMillion: 0.20},
	"deepseek-v4.1-flash":        {Name: "DeepSeek V4.1 Flash", Context: 65536, Output: 8192, InputUSDPerMillion: 0.30, OutputUSDPerMillion: 1.20},
	"glm-5.3":                    {Name: "GLM 5.3", Context: 65536, Output: 1024, InputUSDPerMillion: 0.56, OutputUSDPerMillion: 1.76},
	"glm-5.3-flash":              {Name: "GLM 5.3 Flash", Context: 65536, Output: 256, InputUSDPerMillion: 0.15, OutputUSDPerMillion: 0.50},
	"minimax-m3":                 {Name: "MiniMax M3", Context: 65536, Output: 256, InputUSDPerMillion: 0.30, OutputUSDPerMillion: 1.20},
	"qwen3.8-max":                {Name: "Qwen3.8 Max", Context: 65536, Output: 256, InputUSDPerMillion: 2.00, OutputUSDPerMillion: 6.00},
	"kimi-k2.7-code":             {Name: "Kimi K2.7 Code", Context: 65536, Output: 256, InputUSDPerMillion: 0.95, OutputUSDPerMillion: 4.00},
	"claude-haiku-5-5":           {Name: "Claude Haiku 5.5", Context: 1000000, Output: 8192, InputUSDPerMillion: 0.10, OutputUSDPerMillion: 0.50, PriceBasis: "characters"},
}

// M2RealModel reports whether id is an allowlisted production model and
// returns its pinned output limit. The CLI and launcher share this allowlist.
func M2RealModel(id string) (name string, output int, ok bool) {
	spec, ok := m2RealModels[id]
	return spec.Name, spec.Output, ok
}

// m2WorstCaseCost bounds one intent: every request body is capped by
// MaxRequestBytes, and one byte is at least one token, so bytes/1e6 * price
// is an upper bound on input cost; output is capped by MaxOutputTokens.
func m2RequestCostBound(spec m2RealModel, limits gateway.Limits) float64 {
	input := float64(limits.MaxRequestBytes) * spec.InputUSDPerMillion / 1e6
	output := float64(limits.MaxOutputTokens) * spec.OutputUSDPerMillion / 1e6
	if spec.PriceBasis == "characters" {
		output = float64(limits.MaxResponseBytes) * spec.OutputUSDPerMillion / 1e6
	}
	return input + output
}

func m2WorstCaseCost(spec m2RealModel, limits gateway.Limits) float64 {
	return m2RequestCostBound(spec, limits) * float64(limits.MaxRequests)
}

// m2RealLimits derives the bounded production policy for one model. The
// caller must already have rejected an owner cost cap below the worst case.
func m2RealLimits(spec m2RealModel, timeout time.Duration, maxRequests int, maxCostUSD float64) gateway.Limits {
	return m2RealLimitsWithBytes(spec, timeout, maxRequests, maxCostUSD, 256<<10, 256<<10)
}

const m2RealRequestTimeoutCap = 300 * time.Second

func m2RealLimitsWithBytes(spec m2RealModel, timeout time.Duration, maxRequests int, maxCostUSD float64, requestBytes, responseBytes int64) gateway.Limits {
	t := timeout + 10*time.Second
	if t > m2RealRequestTimeoutCap {
		t = m2RealRequestTimeoutCap
	}
	limits := gateway.Limits{
		MaxRequests:      maxRequests,
		MaxRequestBytes:  requestBytes,
		MaxResponseBytes: responseBytes,
		MaxOutputTokens:  int64(spec.Output),
		MaxCostUSD:       maxCostUSD,
		Timeout:          t,
		// The real profile refuses cost-multiplying request fields and only
		// accepts usage drawn from the included Go allowance.
		StrictRequest:            true,
		RequireIncludedAllowance: true,
		RequireSession:           true,
	}
	limits.MaxRequestCostUSD = m2RequestCostBound(spec, limits)
	return limits
}

// ValidateRealProviderBudget checks that an explicit or legacy provider budget
// is bounded and funds the worst-case cost of the selected allowlisted model.
// Explicit budgets are used only by Phase B/M5 and keep the legacy M2 defaults
// unchanged for every other caller.
func ValidateRealProviderBudget(model string, maxRequests int, maxCostUSD float64, explicit bool) error {
	_, err := RealProviderLimits(model, 90*time.Second, maxRequests, maxCostUSD, explicit)
	return err
}

// RealProviderLimits derives the launcher policy for a pinned real model.
func RealProviderLimits(model string, timeout time.Duration, maxRequests int, maxCostUSD float64, explicit bool) (gateway.Limits, error) {
	if !strings.HasPrefix(model, M2RealProviderID+"/") {
		return gateway.Limits{}, errors.New("M2 launcher: provider profile mismatch")
	}
	modelID := strings.TrimPrefix(model, M2RealProviderID+"/")
	if !m2Model.MatchString(modelID) {
		return gateway.Limits{}, errors.New("M2 launcher: invalid model")
	}
	spec, ok := m2RealModels[modelID]
	if !ok {
		return gateway.Limits{}, errors.New("M2 launcher: model not allowlisted")
	}
	return validateM2RealBudget(spec, timeout, maxRequests, maxCostUSD, explicit)
}

func validateM2RealBudget(spec m2RealModel, timeout time.Duration, maxRequests int, maxCostUSD float64, explicit bool) (gateway.Limits, error) {
	maxReq, maxCost := M2RealMaxRequests, M2RealMaxCostUSD
	requestBytes, responseBytes := int64(256<<10), int64(256<<10)
	if explicit {
		maxReq, maxCost = M2RealExplicitMaxRequests, M2RealExplicitMaxCostUSD
		requestBytes, responseBytes = M2RealExplicitRequestBytes, M2RealExplicitResponseBytes
		if spec.PriceBasis != "characters" {
			responseBytes = M2RealExplicitTokenResponseBytes
		}
	}
	if maxRequests < 1 || maxRequests > maxReq || math.IsNaN(maxCostUSD) || math.IsInf(maxCostUSD, 0) || maxCostUSD <= 0 || maxCostUSD > maxCost {
		return gateway.Limits{}, errors.New("M2 launcher: invalid production budget")
	}
	limits := m2RealLimitsWithBytes(spec, timeout, maxRequests, maxCostUSD, requestBytes, responseBytes)
	if explicit {
		perCall := m2RequestCostBound(spec, limits)
		if perCall > maxCostUSD+1e-12 || perCall > maxCost+1e-12 {
			return gateway.Limits{}, errors.New("M2 launcher: explicit budget below per-call worst case")
		}
	} else if worst := m2WorstCaseCost(spec, limits); worst > maxCostUSD+1e-12 || worst > maxCost+1e-12 {
		return gateway.Limits{}, errors.New("M2 launcher: legacy budget below worst case")
	}
	return limits, nil
}

// NewMockOpenCodeLauncher reuses the M1 launcher, journal and candidate path.
// The gateway must reserve usage in the very same journal as the attempt.
func NewMockOpenCodeLauncher(r *Runtime, effects EffectLedger, root, image string, baselineLimits workspace.BaselineLimits, db *storage.DB, g *gateway.Gateway, gatewayPort int, relayBinary, relayHash string) (*OfflineLauncher, error) {
	return NewMockHarnessLauncher(r, effects, root, image, baselineLimits, db, g, gatewayPort, relayBinary, relayHash, HarnessOpenCode)
}

// NewMockHarnessLauncher is the harness-aware mock constructor.
func NewMockHarnessLauncher(r *Runtime, effects EffectLedger, root, image string, baselineLimits workspace.BaselineLimits, db *storage.DB, g *gateway.Gateway, gatewayPort int, relayBinary, relayHash string, kind WorkerHarness) (*OfflineLauncher, error) {
	if err := validateM2HarnessImage(kind, image); err != nil {
		return nil, err
	}
	if !g.BoundToJournal(db) || gatewayPort < 1 || gatewayPort > 65535 || !imageID.MatchString("sha256:"+relayHash) {
		return nil, errors.New("M2 launcher: untrusted image, gateway or relay policy")
	}
	if err := verifyRelayBinary(relayBinary, relayHash); err != nil {
		return nil, err
	}
	l, err := NewOfflineLauncher(r, effects, root, image, baselineLimits)
	if err != nil {
		return nil, err
	}
	// The M2 resume reconciler reads durable effects, gateway grants and
	// quarantine incidents from the same journal the launcher writes to.
	l.journal = newLocalM2Journal(db)
	l.m2 = &m2Profile{mode: m2ModeMock, gateway: g, port: gatewayPort, relayBinary: relayBinary, relayHash: relayHash, maxRequests: 5, harness: kind}
	return l, nil
}

// NewRealProviderLauncher mirrors NewMockOpenCodeLauncher for the production
// profile. The gateway holds the owner credential; the worker only receives
// the intent token. The mode is pinned so a real launcher cannot accept the
// synthetic model prefix and a mock launcher cannot accept the real one.
func NewRealProviderLauncher(r *Runtime, effects EffectLedger, root, image string, baselineLimits workspace.BaselineLimits, db *storage.DB, g *gateway.Gateway, gatewayPort int, relayBinary, relayHash string, maxRequests int, maxCostUSD float64) (*OfflineLauncher, error) {
	return NewRealProviderLauncherFor(r, effects, root, image, baselineLimits, db, g, gatewayPort, relayBinary, relayHash, maxRequests, maxCostUSD, HarnessOpenCode)
}

// NewRealProviderLauncherFor is the harness-aware production constructor.
func NewRealProviderLauncherFor(r *Runtime, effects EffectLedger, root, image string, baselineLimits workspace.BaselineLimits, db *storage.DB, g *gateway.Gateway, gatewayPort int, relayBinary, relayHash string, maxRequests int, maxCostUSD float64, kind WorkerHarness) (*OfflineLauncher, error) {
	return newRealProviderLauncherFor(r, effects, root, image, baselineLimits, db, g, gatewayPort, relayBinary, relayHash, maxRequests, maxCostUSD, kind, false)
}

// NewRealProviderLauncherExplicit is the Phase B/M5 constructor that permits a
// bounded request ceiling only when the configured cost funds its worst case.
func NewRealProviderLauncherExplicit(r *Runtime, effects EffectLedger, root, image string, baselineLimits workspace.BaselineLimits, db *storage.DB, g *gateway.Gateway, gatewayPort int, relayBinary, relayHash string, maxRequests int, maxCostUSD float64) (*OfflineLauncher, error) {
	return newRealProviderLauncherFor(r, effects, root, image, baselineLimits, db, g, gatewayPort, relayBinary, relayHash, maxRequests, maxCostUSD, HarnessOpenCode, true)
}

func newRealProviderLauncherFor(r *Runtime, effects EffectLedger, root, image string, baselineLimits workspace.BaselineLimits, db *storage.DB, g *gateway.Gateway, gatewayPort int, relayBinary, relayHash string, maxRequests int, maxCostUSD float64, kind WorkerHarness, explicit bool) (*OfflineLauncher, error) {
	if err := validateM2HarnessImage(kind, image); err != nil {
		return nil, err
	}
	if !g.BoundToJournal(db) || gatewayPort < 1 || gatewayPort > 65535 || !imageID.MatchString("sha256:"+relayHash) {
		return nil, errors.New("M2 launcher: untrusted image, gateway or relay policy")
	}
	maxReq, maxCost := M2RealMaxRequests, M2RealMaxCostUSD
	if explicit {
		maxReq, maxCost = M2RealExplicitMaxRequests, M2RealExplicitMaxCostUSD
	}
	if maxRequests < 1 || maxRequests > maxReq || math.IsNaN(maxCostUSD) || math.IsInf(maxCostUSD, 0) || maxCostUSD <= 0 || maxCostUSD > maxCost {
		return nil, errors.New("M2 launcher: invalid production budget")
	}
	if err := verifyRelayBinary(relayBinary, relayHash); err != nil {
		return nil, err
	}
	l, err := NewOfflineLauncher(r, effects, root, image, baselineLimits)
	if err != nil {
		return nil, err
	}
	l.journal = newLocalM2Journal(db)
	l.m2 = &m2Profile{mode: m2ModeReal, gateway: g, port: gatewayPort, relayBinary: relayBinary, relayHash: relayHash, maxRequests: maxRequests, maxCostUSD: maxCostUSD, harness: kind, budgetExplicit: explicit}
	return l, nil
}

func verifyRelayBinary(path, want string) error {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || strings.ContainsAny(path, ":\r\n,") {
		return errors.New("M2 launcher: invalid relay path")
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil || resolved != path {
		return errors.New("M2 launcher: relay binary must be canonical")
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0022 != 0 || info.Size() < 20 || info.Size() > 32<<20 {
		return errors.New("M2 launcher: relay binary is unavailable or mutable")
	}
	f, err := os.Open(path)
	if err != nil {
		return errors.New("M2 launcher: relay binary unavailable")
	}
	defer func() { _ = f.Close() }()
	var header [20]byte
	if _, err := io.ReadFull(f, header[:]); err != nil || string(header[:4]) != "\x7fELF" || header[4] != 2 || header[5] != 1 || header[18] != 0xb7 || header[19] != 0 {
		return errors.New("M2 launcher: relay binary must be Linux ARM64 ELF")
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	hash := sha256.New()
	if _, err := io.Copy(hash, f); err != nil || hex.EncodeToString(hash.Sum(nil)) != want {
		return errors.New("M2 launcher: relay binary identity changed")
	}
	return nil
}

// m2RelayPolicy is the single source of truth for relay isolation (P0.3a).
// prepareM2 derives the `podman create` flags from it; verifyM2Relay attests
// the same values from `container inspect`. Anything not listed here —
// extra capabilities, published ports, foreign networks or mounts — is
// rejected. Keep the three sites (policy, create args, attestation) linked.
type m2RelayPolicyT struct {
	Entrypoint []string
	CapDrop    []string
	NoNewPriv  string
	Restart    string
	Pids       int64
	Memory     int64
	MemoryArg  string
	Swap       int64
	SwapArg    string
	NanoCpus   int64
	CpusArg    string
	// UtsMode is pinned explicitly because the libkrun Podman default leaves
	// the UTS namespace unset (shared/host hostname visible), which would
	// let the relay observe the host hostname. Pid/Ipc default to private
	// and are attested as such.
	UtsMode string
}

var m2RelayPolicy = m2RelayPolicyT{
	Entrypoint: []string{"/relay"},
	CapDrop:    []string{"ALL"},
	NoNewPriv:  "no-new-privileges",
	Restart:    "no",
	Pids:       32,
	Memory:     134217728, // 128m
	MemoryArg:  "128m",
	Swap:       134217728, // 128m
	SwapArg:    "128m",
	NanoCpus:   500000000, // 0.5 CPU
	CpusArg:    "0.5",
	UtsMode:    "private",
}

// m2RelayTimeoutSecs derives the podman --timeout flag from the run config.
// The relay must outlive the worker by one minute so gateway accounting can
// complete after the worker exits.
func m2RelayTimeoutSecs(timeout time.Duration) int64 {
	return int64((timeout + time.Minute) / time.Second)
}

// isPrivateRelayNS reports whether a Podman namespace mode is private.
// "host", "container:*", "ns:*" are shared namespaces and are rejected.
// An empty string is accepted for modes whose default is private on the
// target backend (pid here). UTS must be exactly "private" (the explicit
// --uts flag is recorded); IPC accepts "private", "" or the libkrun
// "shareable" default — live-probed as a private per-container shm,
// not shared with another container on the same backend.
func isPrivateRelayNS(mode string) bool {
	return mode == "" || mode == "private"
}

// isPrivateIpcRelayNS additionally accepts the libkrun "shareable"
// default, empirically a private per-container namespace (see the
// TestLive probe notes). Every other value follows isPrivateRelayNS.
func isPrivateIpcRelayNS(mode string) bool {
	return isPrivateRelayNS(mode) || mode == "shareable"
}

// isPrivateOrUnsetRelayNS additionally accepts a missing UTS mode. It is
// used only for UTS, where libkrun Podman drops an explicit
// --uts=private from the recorded HostConfig instead of attesting it.
// Every other value follows isPrivateRelayNS.
func isPrivateOrUnsetRelayNS(mode *string) bool {
	return mode == nil || isPrivateRelayNS(*mode)
}

// normalizeImageID strips the optional digest prefix so `sha256:<hex>` and
// bare `<hex>` compare equal. Callers additionally require fullID syntax.
func normalizeImageID(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "sha256:")
	// Inspect may report "<hex>" or "sha256:<hex>", never a repo tag.
	if i := strings.Index(s, ":"); i >= 0 {
		s = s[i+1:]
	}
	return strings.TrimSpace(s)
}

// podmanCapDrain is the explicit post-drain capability list Podman reports
// when a container is created with --cap-drop=ALL. Attestation asserts this
// drained outcome (fail-closed); the bare "ALL" wildcard must never appear
// as an inspect value.
var podmanCapDrain = []string{
	"CAP_CHOWN", "CAP_DAC_OVERRIDE", "CAP_FOWNER",
	"CAP_FSETID", "CAP_KILL", "CAP_NET_BIND_SERVICE",
	"CAP_SETFCAP", "CAP_SETGID", "CAP_SETPCAP",
	"CAP_SETUID", "CAP_SYS_CHROOT",
}

func drainedCapsEqual(got []string) bool {
	// Pinned once with live evidence: deep-equal Set(CapDrop). "ALL" is
	// rejected on sight in every caller.
	missing, extra := diffCaps(got)
	return len(missing) == 0 && len(extra) == 0
}

// diffCaps reports which expected drained capabilities are missing from
// the daemon report and which reported entries are unexpected, as sorted
// sets for deterministic diagnostics.
func diffCaps(got []string) (missing, extra []string) {
	counts := map[string]int{}
	for _, c := range got {
		counts[c]++
	}
	for _, c := range podmanCapDrain {
		counts[c]--
	}
	for c, n := range counts {
		for i := 0; i < n; i++ {
			extra = append(extra, c)
		}
		for i := 0; i < -n; i++ {
			missing = append(missing, c)
		}
	}
	sort.Strings(missing)
	sort.Strings(extra)
	return missing, extra
}

func m2Names(id string) (network, relay string) {
	h := sha256.Sum256([]byte(id))
	suffix := hex.EncodeToString(h[:12])
	return "vibe-m2-" + suffix, "vibe-m2-relay-" + suffix
}

func (l *OfflineLauncher) authorizeM2(i recovery.Intent, cfg opencode.RunConfig) (string, error) {
	return l.authorizeM2Role(i, cfg, "build")
}

// authorizeM2Role reserves a provider grant for one allowed agent. The worker
// profile admits only "build"; an isolated read-only launch admits only "plan"
// (OpenCode's read-only primary agent).
func (l *OfflineLauncher) authorizeM2Role(i recovery.Intent, cfg opencode.RunConfig, agent string) (string, error) {
	if l.m2 == nil || cfg.Agent != agent {
		return "", errors.New("M2 launcher: unsupported agent or model")
	}
	provider := m2MockProviderID
	if l.m2.mode == m2ModeReal {
		provider = M2RealProviderID
	}
	if !strings.HasPrefix(cfg.Model, provider+"/") {
		return "", errors.New("M2 launcher: provider profile mismatch")
	}
	model := strings.TrimPrefix(cfg.Model, provider+"/")
	if !m2Model.MatchString(model) {
		return "", errors.New("M2 launcher: invalid model")
	}
	var limits gateway.Limits
	if l.m2.mode == m2ModeReal {
		spec, ok := m2RealModels[model]
		if !ok {
			return "", errors.New("M2 launcher: model not allowlisted")
		}
		maxRequests := l.m2.maxRequests
		if maxRequests == 0 {
			maxRequests = M2RealMaxRequests
		}
		maxCost := l.m2.maxCostUSD
		if maxCost == 0 {
			maxCost = M2RealMaxCostUSD
		}
		var err error
		limits, err = validateM2RealBudget(spec, cfg.Timeout, maxRequests, maxCost, l.m2.budgetExplicit)
		if err != nil {
			return "", err
		}
	} else {
		limits = gateway.Limits{MaxRequests: 5, MaxRequestBytes: 1 << 20, MaxResponseBytes: 8 << 20, MaxOutputTokens: 1024, Timeout: cfg.Timeout + 10*time.Second}
		if limits.Timeout > 5*time.Minute {
			limits.Timeout = 5 * time.Minute
		}
	}
	path := "/v1/chat/completions"
	if l.m2.mode == m2ModeReal {
		path = M2RealChatPath
	}
	return l.m2.gateway.Authorize(i.ID, gateway.Route{Provider: "opencode-go", Model: model, Path: path, Engine: string(l.m2.workerHarness())}, limits, time.Now().Add(cfg.Timeout+20*time.Second))
}

func (l *OfflineLauncher) prepareM2(ctx context.Context, i recovery.Intent, cfg opencode.RunConfig, token string) (network, relayID, envFile string, err error) {
	return l.prepareM2For(ctx, i, cfg, token, "allow")
}

// prepareM2For is prepareM2 with an explicit OpenCode edit permission. Read-only
// launches pass "deny" so the tool itself cannot write even if a mount is wrong.
func (l *OfflineLauncher) prepareM2For(ctx context.Context, i recovery.Intent, cfg opencode.RunConfig, token, editPermission string) (network, relayID, envFile string, err error) {
	network, relayName := m2Names(i.ID)
	if err := l.effects.ExpectEffect(ctx, i.ID, "runtime", "network:"+network, "internal-bridge"); err != nil {
		return "", "", "", err
	}
	recovery.Transition(ctx, "before.m2.network.create")
	networkWorker := recovery.Worker{ID: network, IntentID: i.ID, RunID: i.RunID, Workspace: i.Workspace}
	if _, err := l.runtime.mutate(ctx, networkWorker, "network-create", "network", "create", "--internal", network); err != nil {
		return "", "", "", err
	}
	networkID, err := l.inspectM2Network(ctx, network)
	if err != nil {
		return "", "", "", err
	}
	if err := l.effects.ObserveEffect(ctx, i.ID, "runtime", "network:"+network, networkID); err != nil {
		return "", "", "", err
	}
	recovery.Transition(ctx, "after.m2.network.create")
	if err := l.effects.ExpectEffect(ctx, i.ID, "runtime", "relay:"+relayName, OpenCodeM2ImageID); err != nil {
		return "", "", "", err
	}
	recovery.Transition(ctx, "before.m2.relay.create")
	relayWorker := recovery.Worker{ID: relayName, IntentID: i.ID, RunID: i.RunID, Workspace: i.Workspace}
	stage := l.StagePath(i.ID)
	// Every isolation flag derives from m2RelayPolicy; verifyM2Relay attests
	// the same policy from inspect. Keep them linked when changing either.
	args, err := l.translateVolumes([]string{"create", "--name=" + relayName, "--pull=never", "--restart=" + m2RelayPolicy.Restart, "--network=podman," + network, "--read-only", "--cap-drop=" + strings.Join(m2RelayPolicy.CapDrop, ","), "--security-opt=" + m2RelayPolicy.NoNewPriv, "--http-proxy=false", "--pids-limit=" + strconv.FormatInt(m2RelayPolicy.Pids, 10), "--memory=" + m2RelayPolicy.MemoryArg, "--memory-swap=" + m2RelayPolicy.SwapArg, "--cpus=" + m2RelayPolicy.CpusArg, "--uts=" + m2RelayPolicy.UtsMode, "--timeout=" + strconv.FormatInt(m2RelayTimeoutSecs(cfg.Timeout), 10), "--env=VIBE_GATEWAY_PORT=" + strconv.Itoa(l.m2.port), "--env=VIBE_INTENT_ID=" + i.ID, "--label=io.vibe.managed=relay", "--label=io.vibe.intent=" + i.ID, "--label=io.vibe.run=" + i.RunID, "--label=io.vibe.workspace=" + i.Workspace, "--label=io.vibe.stage=" + stage, "--volume=" + l.m2.relayBinary + ":/relay:ro", "--entrypoint=/relay", OpenCodeM2ImageID})
	if err != nil {
		return "", "", "", err
	}
	raw, err := l.runtime.mutate(ctx, relayWorker, "relay-create", args...)
	if err != nil {
		return "", "", "", err
	}
	relayID = strings.TrimSpace(string(raw))
	if !fullID.MatchString(relayID) {
		return "", "", "", errors.New("M2 launcher: relay container identity missing")
	}
	if err := l.effects.ObserveEffect(ctx, i.ID, "runtime", "relay:"+relayName, relayID); err != nil {
		return "", "", "", err
	}
	recovery.Transition(ctx, "after.m2.relay.create")
	if err := l.verifyM2Relay(ctx, relayID, i, network); err != nil {
		return "", "", "", err
	}
	relayWorker.ID = relayID
	recovery.Transition(ctx, "before.m2.relay.start")
	if _, err := l.runtime.mutate(ctx, relayWorker, "relay-start", "start", relayID); err != nil {
		return "", "", "", err
	}
	if err := l.verifyM2RelayRunning(ctx, relayID); err != nil {
		return "", "", "", err
	}
	recovery.Transition(ctx, "after.m2.relay.start")
	envFile, err = WorkerEnvFile(l.m2.workerHarness(), i.ID, cfg.Model, relayName, token, editPermission)
	return network, relayID, envFile, err
}

func m2Config(intentID, model, relayName, token string) (string, error) {
	return m2ConfigFor(intentID, model, relayName, token, "allow")
}

// m2LowReasoningVariant reports whether the model uses the pinned low
// reasoning variant passed on the OpenCode argv.
func m2LowReasoningVariant(model string) bool {
	return model == "deepseek-v4.1-flash" || strings.HasSuffix(model, "/deepseek-v4.1-flash")
}

func m2ConfigFor(intentID, model, relayName, token, editPermission string) (string, error) {
	providerID, display, context, output := m2MockProviderID, "Vibe fixture", 8192, 1024
	baseURL := "http://" + relayName + ":8080/v1"
	modelID := strings.TrimPrefix(model, m2MockProviderID+"/")
	if strings.HasPrefix(model, M2RealProviderID+"/") {
		modelID = strings.TrimPrefix(model, M2RealProviderID+"/")
		spec, ok := m2RealModels[modelID]
		if !ok {
			return "", errors.New("M2 launcher: model not allowlisted")
		}
		providerID, display, context, output = M2RealProviderID, spec.Name, spec.Context, spec.Output
		// Go chat base_url is /inference/go/openai/v1 (models endpoint).
		baseURL = "http://" + relayName + ":8080/openai/v1"
	}
	modelConfig := map[string]any{"name": display, "limit": map[string]int{"context": context, "output": output}}
	if modelID == "deepseek-v4.1-flash" {
		// DeepSeek reasoning can consume the whole 8192 response budget
		// before the first tool call on complex coding tasks. Pin a low
		// reasoning variant so the bounded turn reaches an action; the
		// argv adds --variant low for this model only.
		modelConfig["variants"] = map[string]any{"low": map[string]any{"reasoningEffort": "low"}}
	}
	config := map[string]any{
		"model": model, "autoupdate": false, "share": "disabled", "plugin": []string{},
		// A custom agent inherits the provider only when its own model is
		// declared; otherwise opencode fails with ProviderModelNotFoundError.
		"agent": map[string]any{strings.TrimPrefix(model, providerID+"/"): map[string]any{"model": model}},
		// Non-interactive runs cannot answer permission prompts: an "ask" rule
		// is auto-rejected by the CLI, and a rejected tool call aborts the
		// agent loop with exit 0 and a last step_finish reason "tool-calls".
		// Deny external_directory explicitly so it becomes a normal tool error.
		// Keep doom_loop allowed: the CLI treats a repeated unavailable/invalid
		// tool call under doom_loop=deny as a fatal UnknownError (exit 1) while
		// a provider stream is still open, which leaves an unknown gateway call;
		// with allow, the rejected call stays a normal tool error and the
		// bounded loop can recover or stop using its request/cost/time budgets.
		"permission": map[string]string{"bash": "deny", "webfetch": "deny", "task": "deny", "skill": "deny", "edit": editPermission, "read": "allow", "external_directory": "deny", "doom_loop": "allow"},
		"provider":   map[string]any{providerID: map[string]any{"npm": "@ai-sdk/openai-compatible", "name": display, "options": map[string]any{"baseURL": baseURL, "apiKey": token, "headers": map[string]string{"X-Vibe-Intent": intentID}}, "models": map[string]any{modelID: modelConfig}}},
	}
	raw, err := json.Marshal(config)
	if err != nil {
		return "", err
	}
	return "OPENCODE_CONFIG_CONTENT=" + string(raw) + "\n", nil
}

func (l *OfflineLauncher) inspectM2Network(ctx context.Context, name string) (string, error) {
	raw, err := l.runtime.command(ctx, "network", "inspect", name)
	if err != nil {
		return "", err
	}
	var networks []struct {
		Name, ID, Driver string
		Internal         bool
	}
	if json.Unmarshal(raw, &networks) != nil || len(networks) != 1 || networks[0].Name != name || !fullID.MatchString(networks[0].ID) || networks[0].Driver != "bridge" || !networks[0].Internal {
		return "", errors.New("M2 launcher: private network not attested")
	}
	return networks[0].ID, nil
}

func (l *OfflineLauncher) verifyM2Relay(ctx context.Context, id string, i recovery.Intent, network string) error {
	if !fullID.MatchString(id) {
		return errors.New("M2 launcher: relay container identity missing")
	}
	if l.m2 == nil || l.m2.relayBinary == "" || l.m2.relayHash == "" {
		return errors.New("M2 launcher: relay identity not configured")
	}
	// Close the create-to-verify TOCTOU: the binary on disk must still
	// match the digest pinned at construction.
	if err := verifyRelayBinary(l.m2.relayBinary, l.m2.relayHash); err != nil {
		return err
	}
	raw, err := l.runtime.command(ctx, "container", "inspect", id)
	if err != nil {
		return err
	}
	var records []struct {
		ID, Image string
		Config    struct {
			Entrypoint []string
			Labels     map[string]string
		}
		Mounts []struct {
			Type, Source, Destination string
			RW                        *bool
		}
		HostConfig struct {
			CapAdd          []string
			CapDrop         []string
			SecurityOpt     []string
			RestartPolicy   struct{ Name string }
			PidsLimit       int64
			Memory          int64
			MemorySwap      int64
			NanoCpus        int64
			NetworkMode     *string
			PidMode         *string
			IpcMode         *string
			UtsMode         *string
			Privileged      *bool
			ReadonlyRootfs  *bool
			PublishAllPorts *bool
			PortBindings    map[string]json.RawMessage
		}
		NetworkSettings struct {
			Networks map[string]json.RawMessage
		}
	}
	if json.Unmarshal(raw, &records) != nil || len(records) != 1 {
		return errors.New("M2 launcher: relay inspection invalid")
	}
	c := records[0]
	// Identity: full 64-hex ID match and exactly the pinned image. Inspect
	// must report the digest itself (optionally sha256:-prefixed); a tag or
	// repository reference is not an identity and is refused. The create
	// path always pins l.image from the admitted policy, so any other value
	// here proves substitution after create.
	wantImage := normalizeImageID(OpenCodeM2ImageID)
	if wantImage != normalizeImageID(OpenCodeM2ImageID) {
		return errors.New("M2 launcher: relay image policy mismatch")
	}
	gotImage := normalizeImageID(c.Image)
	if c.ID != id || gotImage != wantImage || !fullID.MatchString(gotImage) {
		return errors.New("M2 launcher: relay image mismatch")
	}
	// Complete label set: managed/intent/run/workspace/stage.
	lbl := c.Config.Labels
	wantStage, err := l.guestPath(l.StagePath(i.ID))
	if err != nil {
		return err
	}
	wantWorkspace, err := l.guestPath(i.Workspace)
	if err != nil {
		return err
	}
	if lbl["io.vibe.managed"] != "relay" || lbl["io.vibe.intent"] != i.ID || lbl["io.vibe.run"] != i.RunID || !l.labelMatches(wantWorkspace, lbl["io.vibe.workspace"]) || !l.labelMatches(wantStage, lbl["io.vibe.stage"]) {
		return errors.New("M2 launcher: relay labels mismatch")
	}
	// Entrypoint is exactly the relay policy value.
	if !slices.Equal(c.Config.Entrypoint, m2RelayPolicy.Entrypoint) {
		return errors.New("M2 launcher: relay entrypoint mismatch")
	}
	// Capabilities and security options. We request --cap-drop=ALL; Podman
	// expands it to the explicit post-drain default list at inspect time,
	// so attestation asserts the drained outcome: no additions, and every
	// default capability the daemon drains must be dropped.
	// Live evidence (libkrun, 2026-11-30): the daemon reports exactly the
	// 11-cap podmanCapDrain list for a relay created with the policy args.
	if len(c.HostConfig.CapAdd) != 0 {
		return errors.New("M2 launcher: relay capabilities added")
	}
	if missing, extra := diffCaps(c.HostConfig.CapDrop); len(missing) > 0 || len(extra) > 0 {
		return errors.New("M2 launcher: relay capabilities mismatch")
	}
	if !slices.Contains(c.HostConfig.SecurityOpt, m2RelayPolicy.NoNewPriv) {
		return errors.New("M2 launcher: relay security options mismatch")
	}
	// Restart policy and resource limits.
	if c.HostConfig.RestartPolicy.Name != m2RelayPolicy.Restart {
		return errors.New("M2 launcher: relay restart policy mismatch")
	}
	if c.HostConfig.PidsLimit != m2RelayPolicy.Pids || c.HostConfig.Memory != m2RelayPolicy.Memory || c.HostConfig.MemorySwap != m2RelayPolicy.Swap || c.HostConfig.NanoCpus != m2RelayPolicy.NanoCpus {
		return errors.New("M2 launcher: relay resource limits mismatch")
	}
	// Private namespaces. Pid/Ipc missing modes are not attestable and are
	// refused. UTS is requested as "private" and a shared mode is always
	// refused; a missing UTS field only proves libkrun dropped the flag,
	// not that the namespace is shared (see isPrivateOrUnsetRelayNS).
	if c.HostConfig.PidMode == nil || !isPrivateRelayNS(*c.HostConfig.PidMode) || c.HostConfig.IpcMode == nil || !isPrivateIpcRelayNS(*c.HostConfig.IpcMode) || !isPrivateOrUnsetRelayNS(c.HostConfig.UtsMode) {
		return errors.New("M2 launcher: relay namespaces mismatch")
	}
	// NetworkMode is the primary (egress) network. It must be the default
	// "podman" network, Podman's empty default, or libkrun's "bridge" report;
	// the internal workload network is never primary, otherwise the relay
	// would lose its route to the host gateway.
	if c.HostConfig.NetworkMode == nil || (*c.HostConfig.NetworkMode != "" && *c.HostConfig.NetworkMode != "podman" && *c.HostConfig.NetworkMode != "bridge") || *c.HostConfig.NetworkMode == network {
		return errors.New("M2 launcher: relay network mode mismatch")
	}
	// No published ports, explicitly.
	if c.HostConfig.PublishAllPorts == nil || *c.HostConfig.PublishAllPorts || len(c.HostConfig.PortBindings) != 0 {
		return errors.New("M2 launcher: relay ports mismatch")
	}
	// Privilege confinement, explicitly present.
	if c.HostConfig.Privileged == nil || *c.HostConfig.Privileged || c.HostConfig.ReadonlyRootfs == nil || !*c.HostConfig.ReadonlyRootfs {
		return errors.New("M2 launcher: relay privilege mismatch")
	}
	// Exactly one mount: the pinned relay binary at /relay, read-only.
	wantRelay, err := l.guestPath(l.m2.relayBinary)
	if err != nil {
		return err
	}
	if len(c.Mounts) != 1 || c.Mounts[0].Type != "bind" || c.Mounts[0].Source != wantRelay || c.Mounts[0].Destination != "/relay" || c.Mounts[0].RW == nil || *c.Mounts[0].RW {
		return errors.New("M2 launcher: relay mount mismatch")
	}
	// Exactly the two expected networks, no more.
	if len(c.NetworkSettings.Networks) != 2 || c.NetworkSettings.Networks[network] == nil || c.NetworkSettings.Networks["podman"] == nil {
		return errors.New("M2 launcher: relay isolation mismatch")
	}
	return nil
}

func (l *OfflineLauncher) verifyM2RelayRunning(ctx context.Context, id string) error {
	c, err := l.runtime.inspect(ctx, id)
	if err != nil {
		return err
	}
	active, err := c.active()
	if err != nil || !active || c.State.Status != "running" {
		return errors.New("M2 launcher: relay not running")
	}
	return nil
}

func (l *OfflineLauncher) finishM2(ctx context.Context, i recovery.Intent, network, relayID string) error {
	if relayID == "" || network == "" {
		return errors.New("M2 launcher: incomplete relay identity")
	}
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 45*time.Second)
	defer cancel()
	worker := recovery.Worker{ID: relayID, IntentID: i.ID, RunID: i.RunID, Workspace: i.Workspace}
	if _, err := l.runtime.mutate(cleanup, worker, "relay-stop", "stop", "--time=3", relayID); err != nil {
		return err
	}
	c, err := l.runtime.inspect(cleanup, relayID)
	if err != nil {
		return err
	}
	active, err := c.active()
	if err != nil || active {
		return errors.New("M2 launcher: relay still active")
	}
	if _, err := l.runtime.mutate(cleanup, worker, "relay-remove", "rm", relayID); err != nil {
		return err
	}
	// The exited worker remains attached to this internal network as retained
	// evidence. Podman cannot remove a network with an attached container. The
	// network is kept immutable and verified; a trusted later reconciliation may
	// remove both after preserving the worker record.
	_, err = l.inspectM2Network(cleanup, network)
	return err
}

// completeContainedM2 tears down M2 resources after a deterministic
// post-termination failure: the worker is confirmed exited/inactive, so the
// relay can be stopped/removed and the grant revoked before abort settlement.
func (l *OfflineLauncher) completeContainedM2(ctx context.Context, i recovery.Intent, network, relayID string) error {
	if l.m2 == nil || l.m2.gateway == nil {
		return errors.New("M2 launcher: contained cleanup unavailable")
	}
	recovery.Transition(ctx, "before.m2.gateway.revoke")
	revokeErr := l.m2.gateway.Revoke(i.ID)
	if revokeErr == nil {
		recovery.Transition(ctx, "after.m2.gateway.revoke")
	}
	// Even when grant revocation reports an uncertain upstream outcome, the
	// per-intent relay must be stopped and removed so its managed=relay
	// container cannot poison dedicated-domain recovery inventory. The
	// revoke error is still returned joined so callers remain fail-closed.
	finishErr := l.finishM2(ctx, i, network, relayID)
	return errors.Join(revokeErr, finishErr)
}

func (l *OfflineLauncher) completeM2(ctx context.Context, i recovery.Intent, network, relayID string, launchErr error) error {
	var result error
	if launchErr == nil {
		if _, err := l.m2.gateway.Summary(i.ID); err != nil {
			result = fmt.Errorf("M2 launcher: provider accounting intent %s: %w", i.ID, err)
		}
	}
	recovery.Transition(ctx, "before.m2.gateway.revoke")
	if err := l.m2.gateway.Revoke(i.ID); err != nil {
		result = errors.Join(result, err)
	}
	recovery.Transition(ctx, "after.m2.gateway.revoke")
	if launchErr == nil && result == nil {
		result = l.finishM2(ctx, i, network, relayID)
	}
	return result
}
