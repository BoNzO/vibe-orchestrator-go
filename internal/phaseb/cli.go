package phaseb

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/BoNzO/vibe-boilerplate-go/internal/orchestrator"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"github.com/BoNzO/vibe-boilerplate-go/internal/workspace"
)

// Main is the test-only command surface. The production CLI never calls it.
func Main(args []string, stdout, stderr io.Writer) int {
	return MainWithIO(args, os.Stdin, stdout, stderr)
}

// hostArgs is the typed host action selection. The product entry never
// receives guest or recovery flags: those are not part of the product boundary.
type hostArgs struct {
	config                                   string
	check, plan, run, authorizeProvider      bool
	reconcileNetwork, reconcileAbsentNetwork bool
	reconcileAbsentRelay                     bool
	preserved                                string
	guest                                    bool
	deadline                                 string
}

func parseHostArgs(name string, args []string, product bool) (hostArgs, error) {
	var o hostArgs
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&o.config, "config", "", "private phase-B JSON config")
	fs.BoolVar(&o.check, "check", false, "validate prerequisites without mutation")
	fs.BoolVar(&o.plan, "plan", false, "produce the agentic plan and stop awaiting owner approval")
	fs.BoolVar(&o.run, "run", false, "run the existing hardened scheduler once")
	if product {
		fs.BoolVar(&o.authorizeProvider, "authorize-provider", false, "authorize bounded personal provider calls for this planning action")
	}
	if !product {
		fs.BoolVar(&o.reconcileNetwork, "reconcile-network", false, "attest and reconcile one interrupted private network creation in the host journal")
		fs.BoolVar(&o.reconcileAbsentNetwork, "reconcile-absent-network", false, "attest an absent private network after preserving its partial config")
		fs.BoolVar(&o.reconcileAbsentRelay, "reconcile-absent-relay", false, "attest an absent relay container in the dedicated runtime and reconcile its host journal effects")
		fs.StringVar(&o.preserved, "preserved-network-config", "", "guest path of the preserved zero-byte network config")
		fs.BoolVar(&o.guest, "guest", false, "run as the guest controller over stdin/stdout")
		fs.StringVar(&o.deadline, "deadline", "", "absolute coordinator deadline for the guest controller (RFC3339Nano)")
	}
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if fs.NArg() != 0 {
		return o, fmt.Errorf("unexpected arguments: %v", fs.Args())
	}
	if o.config == "" {
		return o, errors.New("--config is required")
	}
	return o, nil
}

func hostActionCount(o hostArgs) int {
	return boolInt(o.check) + boolInt(o.plan) + boolInt(o.run) + boolInt(o.reconcileNetwork) + boolInt(o.reconcileAbsentNetwork) + boolInt(o.reconcileAbsentRelay)
}

// MainWithIO is Main with an explicit stdin, used by the internal guest entry
// and tests. It is not a product entry: the product boundary is
// ProductMainWithIO, which has no guest or recovery flags at all.
func MainWithIO(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	o, err := parseHostArgs("vibe-phaseb", args, false)
	if err != nil {
		fmt.Fprintln(stderr, "vibe-phaseb:", err)
		return 2
	}
	if o.deadline != "" && !o.guest {
		fmt.Fprintln(stderr, "vibe-phaseb: --deadline requires --guest")
		return 2
	}
	if o.guest {
		if hostActionCount(o) != 0 {
			fmt.Fprintln(stderr, "vibe-phaseb: --guest is exclusive with host actions")
			return 2
		}
		return guestMain(o.config, o.deadline, stdin, stdout, stderr)
	}
	if hostActionCount(o) != 1 {
		fmt.Fprintln(stderr, "vibe-phaseb: exactly one host action is required")
		return 2
	}
	cfg, err := Load(o.config)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if cfg.personal() {
		fmt.Fprintln(stderr, "phaseb: personal execution requires vibe lifecycle")
		return 1
	}
	return hostMain(context.Background(), cfg, o, stdout, stderr)
}

// hostMain executes one typed host action over the already loaded and validated
// configuration. Every caller must pass the same Config it validated.
// planCompose is the composition constructor for the plan action; tests inject
// a hermetic composition with the same Phase B code path.
var planCompose = Compose
var runCompose = Compose

func hostMain(parent context.Context, cfg Config, o hostArgs, stdout, stderr io.Writer) int {
	if o.check {
		response := map[string]any{"status": "validated", "run_id": cfg.RunID, "vm": cfg.VMName, "images_pinned": true}
		if cfg.personal() {
			response["execution_mode"] = personalMode
			response["environment"] = "not_probed"
		}
		out, _ := json.Marshal(response)
		fmt.Fprintln(stdout, string(out))
		return 0
	}
	if cfg.personal() {
		lease, err := workspace.Acquire(cfg.stateRoot())
		if err != nil {
			fmt.Fprintln(stderr, "vibe lifecycle: cannot acquire host state:", err)
			return 1
		}
		defer func() { _ = lease.Release() }()
		if err := workspace.CheckAdmissions(cfg.stateRoot()); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		action := personalRun
		if o.plan {
			action = personalPlan
		}
		parent = context.WithValue(parent, personalActionKey{}, action)
	}
	ctx, cancel := commandContext(parent)
	defer cancel()
	if o.plan {
		comp, err := planCompose(ctx, cfg)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		defer func() { _ = comp.Close() }()
		var existing int
		if err := comp.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM runs WHERE id=?`, cfg.RunID).Scan(&existing); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if existing != 0 {
			fmt.Fprintln(stderr, "vibe lifecycle: plan already recorded; refusing to reseed or overwrite it")
			return 1
		}
		if err := comp.Seed(ctx); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if err := pauseWallAfterPlan(ctx, comp.DB, cfg.RunID); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		// Report the durable state actually observed, never a status invented
		// by this process. The config binding must be the material one Seed
		// recorded; a missing binding is a refusal.
		run, err := comp.DB.GetRun(ctx, comp.DB, cfg.RunID)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fingerprint, err := orchestrator.RecordedRunConfig(ctx, comp.DB, cfg.RunID)
		if err != nil || fingerprint == "" {
			fmt.Fprintln(stderr, "vibe-phaseb: plan has no recorded configuration")
			return 1
		}
		_, material, err := LatestPlanMaterial(ctx, comp.DB, cfg.RunID)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		response := map[string]any{"run_id": cfg.RunID, "status": run.Status, "config_fingerprint": fingerprint, "plan_material_sha256": material}
		if cfg.personal() {
			approvalID, plan, err := personalPlanSummary(ctx, comp.DB, run)
			if err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
			response["approval_id"], response["plan"] = approvalID, plan
		}
		out, _ := json.Marshal(response)
		fmt.Fprintln(stdout, string(out))
		return 0
	}
	var comp *Composition
	var err error
	if o.reconcileNetwork || o.reconcileAbsentNetwork || o.reconcileAbsentRelay {
		comp, err = ComposeRecovery(ctx, cfg)
	} else {
		comp, err = runCompose(ctx, cfg)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	defer func() { _ = comp.Close() }()
	if o.reconcileAbsentRelay {
		proof, err := comp.ReconcileAbsentRelay(ctx)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		out, _ := json.Marshal(map[string]string{"intent_id": proof.IntentID, "evidence_sha256": proof.EvidenceSHA256, "status": "reconciled_absent_relay"})
		fmt.Fprintln(stdout, string(out))
		return 0
	}
	if o.reconcileNetwork || o.reconcileAbsentNetwork {
		var proof storage.NetworkRecoveryProof
		if o.reconcileAbsentNetwork {
			proof, err = comp.ReconcileAbsentNetwork(ctx, o.preserved)
		} else {
			proof, err = comp.ReconcileNetwork(ctx)
		}
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		out, _ := json.Marshal(map[string]string{"intent_id": proof.IntentID, "network_id": proof.NetworkID, "evidence_sha256": proof.EvidenceSHA256, "status": "reconciled"})
		fmt.Fprintln(stdout, string(out))
		return 0
	}
	res, err := comp.Run(ctx)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	out, _ := json.Marshal(map[string]any{"run_status": res.RunStatus, "completed": res.Completed, "run_id": cfg.RunID})
	fmt.Fprintln(stdout, string(out))
	return 0
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

// ProductMainWithIO is the single product entry for the hardened agentic
// lifecycle. It parses only product flags (no guest, no recovery), loads and
// validates the configuration exactly once, refuses fixture pre-authorization,
// and hands the same validated Config to the Phase B composition.
func ProductMainWithIO(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return ProductMainContext(context.Background(), args, stdin, stdout, stderr)
}

// ProductMainContext is ProductMainWithIO with the campaign coordinator's
// context. When the context carries the coordinator deadline, the host and its
// guest inherit it instead of the standalone default process limit.
func ProductMainContext(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if ctx == nil {
		ctx = context.Background()
	}
	o, err := parseHostArgs("vibe lifecycle", args, true)
	if err != nil {
		fmt.Fprintln(stderr, "vibe lifecycle:", err)
		return 2
	}
	if hostActionCount(o) != 1 {
		fmt.Fprintln(stderr, "vibe lifecycle: exactly one of --check, --plan, --run is required")
		return 2
	}
	raw, err := os.ReadFile(o.config)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	var cfg Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		fmt.Fprintln(stderr, "vibe lifecycle: invalid config")
		return 1
	}
	if cfg.FixturePreAuthorized {
		fmt.Fprintln(stderr, "vibe lifecycle: fixture pre-authorization is not a product decision")
		return 1
	}
	if cfg.GuestMode {
		fmt.Fprintln(stderr, "vibe lifecycle: guest configuration is not a product entry")
		return 1
	}
	if cfg.MaxInputTokens <= 0 || cfg.MaxOutputTokens <= 0 || cfg.MaxWallSeconds <= 0 || cfg.MaxCostUSD <= 0 || cfg.MaxAttempts < 1 || cfg.MaxReplans < 0 || cfg.RecoveryReserveUSD < 0 || cfg.RecoveryReserveUSD > cfg.MaxCostUSD || cfg.WallSemantics != storage.WallSemanticsActiveV2 {
		fmt.Fprintln(stderr, "vibe lifecycle: bounded budget limits and active wall semantics are required")
		return 1
	}
	if err := validateProductLayout(cfg); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if err := cfg.Validate(); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if o.authorizeProvider != (cfg.personal() && o.plan) {
		fmt.Fprintln(stderr, "vibe lifecycle: --authorize-provider is required for personal-v1 --plan only")
		return 1
	}
	if cfg.personal() && !o.check {
		path, err := filepath.EvalSymlinks(o.config)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		for dir := filepath.Dir(path); ; dir = filepath.Dir(dir) {
			if _, err := os.Lstat(filepath.Join(dir, workspace.RestoreMarker)); !errors.Is(err, os.ErrNotExist) {
				fmt.Fprintln(stderr, "vibe lifecycle: restored checkpoint is a read-only archive")
				return 1
			}
			if filepath.Dir(dir) == dir {
				break
			}
		}
	}
	return hostMain(ctx, cfg, o, stdout, stderr)
}
