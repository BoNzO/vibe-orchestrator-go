package cli

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/BoNzO/vibe-boilerplate-go/internal/clock"
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/phaseb"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/offline"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/sqlitejournal"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

// M2RealAck is the literal owner acknowledgement that enables the production
// profile. It cannot be supplied implicitly by configuration or environment.
const M2RealAck = "owner-authorized-real-provider"

type offlineChanges []string

func (c *offlineChanges) String() string { return "candidate paths" }
func (c *offlineChanges) Set(s string) error {
	*c = append(*c, s)
	return nil
}

// cmdOffline exposes deterministic scheduling, isolated execution and result
// recovery. It never grants task approval or invokes M2 reviews and gates.
func (c *command) cmdOffline(args []string) (code int) {
	if len(args) == 0 || (args[0] != "execute" && args[0] != "recover-result" && args[0] != "run-plan" && args[0] != "resume" && args[0] != "contain") {
		return c.fail("offline: expected execute, recover-result, run-plan, resume or contain")
	}
	action := args[0]
	fs := flag.NewFlagSet("offline "+action, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var authorityStdio bool
	var authorityConfig string
	fs.BoolVar(&authorityStdio, "authority-stdio", false, "run the guest controller over exclusive stdin/stdout authority transport")
	fs.StringVar(&authorityConfig, "authority-config", "", "private guest configuration with logical journal_ref")
	var dbPath, control, stages, records, proofs, connection, podman, imageID string
	var mockProviderURL, relayBinary, relayHash, workerHarness string
	var realProvider bool
	var providerKeyFile, providerUpstream, realAck string
	var realMaxRequests int
	var realMaxCost float64
	var runID, intentID, attemptID, source, baseline, agent, model, message string
	var planPath, prdPath, runDir string
	var approvePlan bool
	var changes offlineChanges
	fs.StringVar(&planPath, "plan", "", "deterministic owner-provided plan JSON")
	fs.StringVar(&prdPath, "prd", "", "test PRD snapshot input")
	fs.StringVar(&runDir, "run-dir", "", "private run lifecycle directory")
	fs.BoolVar(&approvePlan, "approve-plan", false, "explicitly authorize the supplied deterministic plan; does not approve tasks")
	fs.StringVar(&dbPath, "db", "", "existing SQLite state file")
	fs.StringVar(&control, "control", "", "private execution control directory")
	fs.StringVar(&stages, "stages", "", "private staging directory")
	fs.StringVar(&records, "records", "", "private retained-effect records directory")
	fs.StringVar(&proofs, "proofs", "", "private preservation proofs directory")
	fs.StringVar(&connection, "connection", "", "dedicated rootless Podman connection")
	fs.StringVar(&podman, "podman", "", "absolute trusted Podman binary")
	fs.StringVar(&imageID, "image-id", "", "immutable locally available image ID")
	fs.StringVar(&mockProviderURL, "m2-mock-provider", "", "loopback synthetic provider for admitted M2 test runs")
	fs.BoolVar(&realProvider, "m2-real-provider", false, "enable the OpenCode Go production profile (disabled by default)")
	fs.StringVar(&providerKeyFile, "m2-provider-key-file", "", "owner-supplied provider credential file (0600, outside execution resources)")
	fs.StringVar(&providerUpstream, "m2-provider-upstream", "", "loopback synthetic upstream that exercises the production profile")
	fs.StringVar(&realAck, "m2-real-ack", "", "explicit owner acknowledgement required by the production profile")
	fs.IntVar(&realMaxRequests, "m2-max-requests", 0, "hard request cap for the production profile (1-4, default 4)")
	fs.Float64Var(&realMaxCost, "m2-max-cost-usd", 0, "local monetary stop for the production profile in USD (default 0.50, hard cap 1.00)")
	fs.StringVar(&relayBinary, "m2-relay-binary", "", "trusted prebuilt Linux ARM64 relay binary")
	fs.StringVar(&relayHash, "m2-relay-sha256", "", "immutable SHA-256 of trusted relay binary")
	fs.StringVar(&workerHarness, "worker-harness", "", "worker engine: opencode (default) or freehand (opt-in PoC)")
	fs.StringVar(&runID, "run", "", "existing run ID")
	fs.StringVar(&intentID, "intent", "", "new or settled intent ID")
	fs.StringVar(&attemptID, "attempt", "", "existing running attempt ID")
	fs.StringVar(&source, "workspace", "", "isolated clean run worktree")
	fs.StringVar(&baseline, "baseline", "", "authorized baseline Git commit")
	fs.StringVar(&agent, "agent", "", "offline image agent")
	fs.StringVar(&model, "model", "", "offline image model")
	fs.StringVar(&message, "message", "", "literal bounded invocation message")
	fs.Var(&changes, "change", "candidate path to import; repeat for each path")
	if err := fs.Parse(args[1:]); err != nil || len(fs.Args()) != 0 {
		return c.fail("offline: invalid arguments")
	}
	if authorityStdio || authorityConfig != "" {
		valid := authorityStdio && authorityConfig != "" && action == "run-plan"
		fs.Visit(func(f *flag.Flag) {
			if f.Name != "authority-stdio" && f.Name != "authority-config" {
				valid = false
			}
		})
		if !valid {
			return c.fail("offline: authority mode requires run-plan, --authority-stdio and --authority-config exclusively")
		}
		return phaseb.GuestMain(authorityConfig, os.Stdin, c.out, c.err)
	}
	if action == "contain" {
		root, rootErr := c.executionDomainRoot()
		if rootErr != nil {
			return c.fail("offline: %v", rootErr)
		}
		return c.runOfflineContain(dbPath, root)
	}
	harnessKind, hErr := podmanruntime.WorkerHarnessFrom(workerHarness)
	if hErr != nil {
		return c.fail("offline: %v", hErr)
	}
	if harnessKind == podmanruntime.HarnessFreeHand && !realProvider && mockProviderURL == "" {
		return c.fail("offline: freehand requires an admitted provider profile")
	}
	if dbPath == "" || control == "" || stages == "" || records == "" || proofs == "" || connection == "" || podman == "" || imageID == "" {
		return c.fail("offline: missing explicit trusted input")
	}
	if mockProviderURL == "" && !realProvider && (relayBinary != "" || relayHash != "") {
		return c.fail("offline: M2 relay requires an admitted provider profile")
	}
	if mockProviderURL != "" && realProvider {
		return c.fail("offline: mock and real provider profiles are mutually exclusive")
	}
	if !realProvider && (providerKeyFile != "" || providerUpstream != "" || realAck != "" || realMaxRequests != 0 || realMaxCost != 0) {
		return c.fail("offline: real-provider options require --m2-real-provider")
	}
	if mockProviderURL != "" {
		u, err := url.Parse(mockProviderURL)
		if err != nil || u.Scheme != "http" || (u.Hostname() != "localhost" && u.Hostname() != "127.0.0.1" && u.Hostname() != "::1") || u.Port() == "" || u.Path != "" || u.RawQuery != "" || u.User != nil || relayBinary == "" || relayHash == "" || imageID != podmanruntime.OpenCodeM2ImageID || (action != "run-plan" && action != "resume" && action != "recover-result") {
			return c.fail("offline: invalid M2 mock profile")
		}
		if !filepath.IsAbs(relayBinary) || filepath.Clean(relayBinary) != relayBinary {
			return c.fail("offline: M2 relay binary path must be absolute and clean")
		}
		for _, p := range []string{dbPath, control, stages, records, proofs, source, runDir} {
			if p != "" && offlinePathsOverlap(relayBinary, p) {
				return c.fail("offline: M2 relay binary overlaps execution resources")
			}
		}
	}
	if realProvider {
		if realAck != M2RealAck {
			return c.fail("offline: real provider requires the owner acknowledgement flag")
		}
		wantImage := podmanruntime.OpenCodeM2ImageID
		if harnessKind == podmanruntime.HarnessFreeHand {
			wantImage = podmanruntime.FreeHandWorkerImageID
		}
		if relayBinary == "" || relayHash == "" || imageID != wantImage {
			return c.fail("offline: real provider requires the pinned image and trusted relay")
		}
		if action == "run-plan" {
			if !strings.HasPrefix(model, podmanruntime.M2RealProviderID+"/") {
				return c.fail("offline: real provider requires a %s/<model> selection", podmanruntime.M2RealProviderID)
			}
			if _, _, ok := podmanruntime.M2RealModel(strings.TrimPrefix(model, podmanruntime.M2RealProviderID+"/")); !ok {
				return c.fail("offline: real provider model is not allowlisted")
			}
		}
		if !filepath.IsAbs(relayBinary) || filepath.Clean(relayBinary) != relayBinary {
			return c.fail("offline: M2 relay binary path must be absolute and clean")
		}
		for _, p := range []string{dbPath, control, stages, records, proofs, source, runDir} {
			if p != "" && offlinePathsOverlap(relayBinary, p) {
				return c.fail("offline: M2 relay binary overlaps execution resources")
			}
		}
		if realMaxRequests < 0 || realMaxRequests > podmanruntime.M2RealMaxRequests || math.IsNaN(realMaxCost) || math.IsInf(realMaxCost, 0) || realMaxCost < 0 || realMaxCost > podmanruntime.M2RealMaxCostUSD {
			return c.fail("offline: real-provider budget outside the permitted range")
		}
		if providerKeyFile == "" || !filepath.IsAbs(providerKeyFile) || filepath.Clean(providerKeyFile) != providerKeyFile {
			return c.fail("offline: real provider requires an absolute clean credential file")
		}
		for _, p := range []string{dbPath, control, stages, records, proofs, source, runDir, relayBinary} {
			if p != "" && offlinePathsOverlap(providerKeyFile, p) {
				return c.fail("offline: provider credential overlaps execution resources")
			}
		}
		if providerUpstream != "" {
			u, err := url.Parse(providerUpstream)
			if err != nil || u.Scheme != "http" || (u.Hostname() != "127.0.0.1" && u.Hostname() != "::1") || u.Port() == "" || u.Path != "" || u.RawQuery != "" || u.User != nil {
				return c.fail("offline: real-provider diagnostic upstream must be loopback")
			}
		}
	}
	if action != "run-plan" && action != "resume" && (intentID == "" || attemptID == "" || (action == "execute" && (runID == "" || source == "" || baseline == "" || agent == "" || model == "" || message == "" || len(changes) == 0))) {
		return c.fail("offline: missing execution identity or candidate paths")
	}
	if action == "run-plan" && (planPath == "" || prdPath == "" || runDir == "" || runID == "" || source == "" || baseline == "" || !approvePlan || agent == "" || model == "" || message == "" || attemptID != "" || intentID != "" || len(changes) != 0) {
		return c.fail("offline: run-plan requires explicit plan approval and scope; attempt, intent and changes are derived")
	}
	if action == "resume" && (runID == "" || source != "" || baseline != "" || runDir != "" || agent != "" || model != "" || message != "" || planPath != "" || prdPath != "" || approvePlan || intentID != "" || attemptID != "" || len(changes) != 0) {
		return c.fail("offline: resume derives scope and invocation from the authorized run")
	}
	for _, p := range []string{dbPath, control, stages, records, proofs, podman} {
		if !filepath.IsAbs(p) || filepath.Clean(p) != p {
			return c.fail("offline: trusted paths must be absolute and clean")
		}
	}
	if action != "recover-result" && action != "resume" && (!filepath.IsAbs(source) || filepath.Clean(source) != source) {
		return c.fail("offline: workspace must be absolute and clean")
	}
	for _, sensitive := range []string{dbPath, control, records, proofs} {
		if offlinePathsOverlap(stages, sensitive) || (source != "" && offlinePathsOverlap(source, sensitive)) {
			return c.fail("offline: sensitive state paths overlap an agent or source workspace")
		}
	}
	if source != "" && offlinePathsOverlap(stages, source) {
		return c.fail("offline: staging and source workspace overlap")
	}
	if action == "execute" {
		return c.fail("offline: direct attempt execution retired; use run-plan or resume")
	}
	for _, dir := range []string{control, stages, records, proofs, filepath.Dir(dbPath)} {
		resolved, err := filepath.EvalSymlinks(dir)
		if err != nil || resolved != dir {
			return c.fail("offline: trusted directory must exist without symbolic aliases: %s", dir)
		}
	}
	if source != "" {
		resolved, err := filepath.EvalSymlinks(source)
		if err != nil || resolved != source {
			return c.fail("offline: workspace must exist without symbolic aliases")
		}
	}
	if action == "run-plan" {
		for _, private := range []string{stages, source, control, records, proofs, dbPath} {
			if offlinePathsOverlap(runDir, private) {
				return c.fail("offline: run directory overlaps execution resources")
			}
		}
	}
	if info, err := os.Lstat(dbPath); err == nil && !info.Mode().IsRegular() {
		return c.fail("offline: database must be a regular file without aliases")
	} else if err != nil && !os.IsNotExist(err) {
		return c.fail("offline: database path: %v", err)
	}
	parent := c.offlineContext
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, 35*time.Minute)
	defer cancel()
	domainRoot, rootErr := c.executionDomainRoot()
	if rootErr != nil {
		return c.fail("offline: %v", rootErr)
	}
	regPath := continuityPath(domainRoot)
	for _, resource := range []string{source, stages, dbPath, control, records, proofs, runDir} {
		if resource != "" && offlinePathsOverlap(resource, domainRoot) {
			return c.fail("offline: execution resource overlaps domain authority")
		}
	}
	lockPath := continuityLockPath(domainRoot)
	for _, resource := range []string{source, stages, dbPath, control, records, proofs, runDir, relayBinary, providerKeyFile, domainRoot} {
		if resource != "" && (offlinePathsOverlap(resource, regPath) || offlinePathsOverlap(resource, lockPath)) {
			return c.fail("offline: execution resource overlaps continuity state")
		}
	}
	if action == "run-plan" {
		if regErr := precheckRunPlan(domainRoot); regErr != nil {
			return c.fail("offline: %v", regErr)
		}
	}
	domain, err := bindOfflineDomain(domainRoot, offlineDomainConfig{DB: dbPath, Control: control, Stages: stages, Records: records, Proofs: proofs, Binary: podman, Connection: connection, Image: imageID, MockProviderURL: mockProviderURL, RelayBinary: relayBinary, RelayHash: relayHash})
	if err != nil {
		return c.fail("offline: domain: %v", err)
	}
	defer func() { _ = domain.Release() }()
	db, err := storage.Open(dbPath, nil)
	if err != nil {
		return c.fail("offline: open state: %v", err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		return c.fail("offline: migrate state: %v", err)
	}
	if err := verifyJournalWatermark(ctx, db, domain.Root()); err != nil {
		return c.fail("offline: journal authority: %v", err)
	}
	// Mark the account domain active before any admission, under the continuity
	// lock and after the domain lease, so the check-and-update is atomic. A
	// crash leaves this state durable, so a reset is never fencing.
	var continuityToken string
	if action == "run-plan" {
		continuityToken, err = admitRunPlan(domainRoot, dbPath)
	} else {
		continuityToken, err = markActive(domainRoot, dbPath)
	}
	if err != nil {
		return c.fail("offline: continuity: %v", err)
	}
	defer func() {
		if werr := finalizeContinuity(domainRoot, dbPath, db, continuityToken); werr != nil {
			code = c.fail("offline: continuity registry: %v", werr)
		}
	}()
	defer func() {
		sealCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := sealJournalWatermark(sealCtx, db, domain.Root()); err != nil {
			code = c.fail("offline: seal journal authority: %v", err)
		}
	}()
	if action != "run-plan" && action != "resume" {
		if err := verifyOfflineAttempt(ctx, db, attemptID, runID, action == "execute"); err != nil {
			return c.fail("offline: attempt: %v", err)
		}
	}
	invocation := opencode.RunConfig{Agent: agent, Model: model, Message: message, Timeout: 30 * time.Second, MaxOutputBytes: 8 << 20}
	if action == "resume" {
		if err := db.QueryRowContext(ctx, `SELECT s.workspace,s.baseline,v.run_dir,v.agent,v.model,v.message,v.timeout_ns,v.output_limit FROM offline_run_scopes s JOIN offline_run_invocations v ON v.run_id=s.run_id WHERE s.run_id=?`, runID).Scan(&source, &baseline, &runDir, &invocation.Agent, &invocation.Model, &invocation.Message, &invocation.Timeout, &invocation.MaxOutputBytes); err != nil {
			return c.fail("offline: resume metadata: %v", err)
		}
		for _, private := range []string{dbPath, control, stages, records, proofs, domain.Root()} {
			if offlinePathsOverlap(source, private) || offlinePathsOverlap(runDir, private) {
				return c.fail("offline: resumed paths overlap trusted resources")
			}
		}
		resolved, err := filepath.EvalSymlinks(runDir)
		if err != nil || resolved != runDir {
			return c.fail("offline: resumed run directory changed")
		}
	}
	runtime, err := podmanruntime.New(podman, connection, 30*time.Second)
	if err != nil {
		return c.fail("offline: runtime: %v", err)
	}
	journal := sqlitejournal.Journal{DB: db}
	runtime = runtime.WithLedger(journal)
	var launcher offline.Launcher
	baselineLimits := workspace.BaselineLimits{MaxFiles: 1000, MaxFileBytes: 8 << 20, MaxTotalBytes: 128 << 20}
	if mockProviderURL != "" || realProvider {
		var providerKey []byte
		var upstream string
		var transport http.RoundTripper
		if realProvider {
			key, readErr := readProviderKeyFile(providerKeyFile)
			if readErr != nil {
				return c.fail("offline: provider credential: %v", readErr)
			}
			providerKey = key
			defer func() {
				for i := range providerKey {
					providerKey[i] = 0
				}
			}()
			upstream = "https://opencode.ai/inference/go"
			if providerUpstream != "" {
				// Diagnostic only: exercise the identical production profile
				// against a loopback synthetic upstream, never the real service.
				upstream = providerUpstream
				transport = &http.Transport{Proxy: nil}
			}
		} else {
			var syntheticKey [32]byte
			if _, err := rand.Read(syntheticKey[:]); err != nil {
				return c.fail("offline: M2 mock gateway key generation failed")
			}
			providerKey = []byte(hex.EncodeToString(syntheticKey[:]))
			upstream = mockProviderURL
			transport = &http.Transport{Proxy: nil}
		}
		g, err := gateway.NewDurable(upstream, providerKey, transport, db)
		if err != nil {
			return c.fail("offline: M2 gateway: %v", err)
		}
		if realProvider && action == "run-plan" {
			// Preventive allowance check against the official usage endpoint.
			// A rate-limited or unreadable meter refuses the run before any
			// prompt is submitted.
			status, probeErr := g.ProbeUsage(ctx)
			if probeErr != nil || !status.Ready() {
				return c.fail("offline: provider usage preflight refused the run")
			}
		}
		// The rootless VM reaches the controller through host.containers.internal,
		// proven to be a libkrun NAT alias for the controller's own loopback
		// interface. A listener bound only to 127.0.0.1 is reachable from the
		// VM/relay path and unreachable from every other host interface; the
		// foreign-container negative probe in the live suite asserts that the
		// restricted bind (not the bearer) is the isolation boundary. Both the
		// synthetic and real profiles use this bind. A host firewall is not
		// claimed and must not be assumed.
		server, listener, serveErr := serveM2Gateway(g, ctx)
		if serveErr != nil {
			return c.fail("offline: M2 gateway listener: %v", serveErr)
		}
		defer func() { _ = server.Close() }()
		if realProvider {
			defer g.Close()
		}
		port := listener.Addr().(*net.TCPAddr).Port
		if realProvider {
			requests := realMaxRequests
			if requests == 0 {
				requests = podmanruntime.M2RealMaxRequests
			}
			cost := realMaxCost
			if cost == 0 {
				cost = 0.50
			}
			realLauncher, buildErr := podmanruntime.NewRealProviderLauncherFor(runtime, journal, stages, imageID, baselineLimits, db, g, port, relayBinary, relayHash, requests, cost, harnessKind)
			if buildErr != nil {
				return c.fail("offline: M2 launcher: %v", buildErr)
			}
			launcher = realLauncher
		} else {
			mockLauncher, buildErr := podmanruntime.NewMockHarnessLauncher(runtime, journal, stages, imageID, baselineLimits, db, g, port, relayBinary, relayHash, harnessKind)
			if buildErr != nil {
				return c.fail("offline: M2 launcher: %v", buildErr)
			}
			launcher = mockLauncher
		}
	} else {
		launcher, err = podmanruntime.NewOfflineLauncher(runtime, journal, stages, imageID, baselineLimits)
	}
	if err != nil {
		return c.fail("offline: launcher: %v", err)
	}
	pipeline, err := offline.New(control, records, proofs, db, runtime, launcher, workspace.CandidateLimits{MaxChanges: 100, MaxFileBytes: 8 << 20, MaxTotalBytes: 128 << 20})
	if err != nil {
		return c.fail("offline: pipeline: %v", err)
	}
	if action == "resume" {
		return c.runOfflineLoop(ctx, db, pipeline, runID, runDir, invocation)
	}
	if action == "run-plan" {
		return c.runOfflinePlan(ctx, db, pipeline, runID, runDir, planPath, prdPath, source, baseline, opencode.RunConfig{Agent: agent, Model: model, Message: message, Timeout: 30 * time.Second, MaxOutputBytes: 8 << 20})
	}
	result, err := pipeline.RecoverResult(ctx, intentID, attemptID)
	if err != nil {
		return c.fail("offline: %s: %v", action, err)
	}
	if err := json.NewEncoder(c.out).Encode(result); err != nil {
		return c.fail("offline: write result: %v", err)
	}
	return ExitOK
}

// readProviderKeyFile loads the owner credential from a canonical, private,
// regular file. It checks the OS owner and permissions on both the path and
// the opened descriptor, refuses a replaced file (same-file identity), symlinks,
// executable bits, group/world access and non-printable bytes. The caller
// zeroes the returned slice; Go runtime copies cannot be zeroed absolutely.
func readProviderKeyFile(path string) ([]byte, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return nil, errors.New("credential path must be absolute and clean")
	}
	before, err := os.Lstat(path)
	if err != nil || !before.Mode().IsRegular() || before.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("credential must be a private regular file")
	}
	if err := privateCredentialMode(before); err != nil {
		return nil, err
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil || resolved != path {
		return nil, errors.New("credential must be canonical")
	}
	f, err := os.OpenFile(path, os.O_RDONLY, 0)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	after, err := f.Stat()
	if err != nil || !os.SameFile(before, after) {
		return nil, errors.New("credential file changed between stat and open")
	}
	if err := privateCredentialMode(after); err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(io.LimitReader(f, 4097))
	if err != nil || len(raw) > 4096 {
		return nil, errors.New("credential must be 1..4096 bytes")
	}
	for len(raw) > 0 && (raw[len(raw)-1] == '\n' || raw[len(raw)-1] == '\r') {
		raw = raw[:len(raw)-1]
	}
	if len(raw) == 0 {
		return nil, errors.New("credential is empty")
	}
	for _, b := range raw {
		if b < '!' || b > '~' {
			return nil, errors.New("credential cannot be encoded as an HTTP bearer")
		}
	}
	return raw, nil
}

// privateCredentialMode enforces a regular, owner-only, non-executable file
// owned by the current OS account.
func privateCredentialMode(info os.FileInfo) error {
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Mode().Perm()&0111 != 0 || info.Mode().Perm()&0400 == 0 {
		return errors.New("credential must be a private regular file")
	}
	if info.Size() < 1 || info.Size() > 4096 {
		return errors.New("credential must be 1..4096 bytes")
	}
	if !credentialOwnedByCurrentUser(info) {
		return errors.New("credential must be owned by the current account")
	}
	return nil
}

// serveM2Gateway binds the trusted gateway to host loopback and serves it with
// the cancellation-preserving handler. It is the single listener produced by
// the offline command, so tests exercise exactly this wiring.
func serveM2Gateway(g *gateway.Gateway, ctx context.Context) (*http.Server, net.Listener, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, nil, err
	}
	server := &http.Server{Handler: gatewayHandler(g, ctx), ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = server.Serve(listener) }()
	return server, listener, nil
}

// gatewayHandler is the only wiring between the trusted gateway and the
// loopback listener. It derives from the client request context so a worker or
// relay disconnect cancels the provider call, and copies the controller's
// transition observer without letting either side drop the other.
func gatewayHandler(g *gateway.Gateway, ctx context.Context) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rctx, cancel := recovery.RequestContext(r.Context(), ctx)
		defer cancel()
		g.ServeHTTP(w, r.WithContext(rctx))
	})
}

func offlinePathsOverlap(a, b string) bool {
	for _, pair := range [][2]string{{a, b}, {b, a}} {
		rel, err := filepath.Rel(pair[0], pair[1])
		if err == nil && (rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))) {
			return true
		}
	}
	return false
}

func verifyOfflineAttempt(ctx context.Context, db *storage.DB, attemptID, runID string, fresh bool) error {
	var gotRun, attemptStatus, taskStatus, runStatus string
	err := db.QueryRowContext(ctx, `SELECT a.run_id,a.status,t.status,r.status FROM attempts a JOIN tasks t ON t.id=a.task_id JOIN runs r ON r.id=a.run_id WHERE a.id=?`, attemptID).Scan(&gotRun, &attemptStatus, &taskStatus, &runStatus)
	if err != nil {
		return err
	}
	if fresh {
		// A running row alone is not owner authorization. The scheduler is now
		// connected: only run-plan/resume may derive scope and invoke a writer.
		return fmt.Errorf("offline: direct attempt execution retired; use run-plan or resume: %w", storage.ErrIntentConflict)
	}

	return nil
}

// runOfflinePlan enters the same planner lifecycle and serial scheduler as a normal run.
func (c *command) runOfflinePlan(ctx context.Context, db *storage.DB, pipeline *offline.Pipeline, runID, runDir, planPath, prdPath, source, baseline string, invocation opencode.RunConfig) int {
	if !filepath.IsAbs(runDir) || filepath.Clean(runDir) != runDir || offlinePathsOverlap(runDir, source) {
		return c.fail("offline: invalid private run directory")
	}
	resolved, err := filepath.EvalSymlinks(runDir)
	if err != nil || resolved != runDir {
		return c.fail("offline: run directory must exist without aliases")
	}
	raw, err := os.ReadFile(planPath)
	if err != nil {
		return c.fail("offline: read plan: %v", err)
	}
	plan, err := contracts.DecodePlan(raw)
	if err != nil {
		return c.fail("offline: decode plan: %v", err)
	}
	prd, err := os.ReadFile(prdPath)
	if err != nil {
		return c.fail("offline: read PRD: %v", err)
	}
	planned, err := orchestrator.PlanRun(ctx, db, nil, orchestrator.PlanRequest{RunID: runID, RunDir: runDir, PRDMarkdown: string(prd), DeterministicPlan: &plan, OfflineScope: &orchestrator.OfflineScope{Workspace: source, Baseline: baseline}, OfflineInvocation: &invocation, MaxAttempts: 1})
	if err != nil {
		return c.fail("offline: plan lifecycle: %v", err)
	}
	if err := orchestrator.ApprovePlan(ctx, db, clock.System{}, runID, planned.ApprovalID, "owner", true, "explicit --approve-plan", ""); err != nil {
		return c.fail("offline: authorize plan: %v", err)
	}
	return c.runOfflineLoop(ctx, db, pipeline, runID, runDir, invocation)
}

func (c *command) runOfflineLoop(ctx context.Context, db *storage.DB, pipeline *offline.Pipeline, runID, runDir string, invocation opencode.RunConfig) int {
	result, err := orchestrator.Loop(ctx, db, nil, orchestrator.LoopConfig{RunID: runID, RunDir: runDir, MaxAttempts: 1, MaxWallSeconds: 1800, Offline: &orchestrator.OfflineExecution{Pipeline: pipeline, Invocation: invocation}})
	if err != nil {
		return c.fail("offline: scheduler: %v", err)
	}
	if err := json.NewEncoder(c.out).Encode(result); err != nil {
		return c.fail("offline: write result: %v", err)
	}
	return ExitOK
}
