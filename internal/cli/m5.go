package cli

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/campaign"
	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/phaseb"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

func (c *command) cmdM5(args []string) int {
	if len(args) == 0 {
		return c.fail("m5 requires init, run or report")
	}
	switch args[0] {
	case "init":
		return c.cmdM5Init(args[1:])
	case "run":
		return c.cmdM5Run(args[1:])
	case "report":
		return c.cmdM5Report(args[1:])
	default:
		return c.fail("unknown m5 action %q (use init, run or report)", args[0])
	}
}

func openM5Ledger(path string) (*campaign.Ledger, *storage.DB, error) {
	if path == "" {
		return nil, nil, fmt.Errorf("campaign database path is required")
	}
	db, err := storage.Open(path, nil)
	if err != nil {
		return nil, nil, err
	}
	if err := db.Migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, nil, err
	}
	ledger, err := campaign.New(db)
	if err != nil {
		_ = db.Close()
		return nil, nil, err
	}
	return ledger, db, nil
}

func (c *command) cmdM5Init(args []string) int {
	var dbPath, campaignID, protocol, runOrder string
	var globalCap, runCap float64
	var minFreeBytes uint64
	var requireQuota bool
	var quotaTTL, timeout time.Duration
	var quotaMinFree int
	fs, ok := c.parseFlags("m5 init", "", args, func(fs *flag.FlagSet) {
		fs.StringVar(&dbPath, "db", "", "campaign SQLite state path (required)")
		fs.StringVar(&campaignID, "campaign", "", "campaign id (required)")
		fs.StringVar(&protocol, "protocol", "", "protocol SHA-256 digest (required)")
		fs.StringVar(&runOrder, "run-order", "", "immutable run-order CSV (required)")
		fs.Float64Var(&globalCap, "global-cap", 10.70, "campaign ceiling in USD")
		fs.Float64Var(&runCap, "run-cap", 3.21, "per-run ceiling in USD")
		fs.Uint64Var(&minFreeBytes, "min-free-bytes", 0, "minimum free bytes required at start and before each slot admission (0 disables)")
		fs.BoolVar(&requireQuota, "require-provider-quota", false, "require fresh provider quota headroom evidence before every slot/replica admission")
		fs.DurationVar(&quotaTTL, "provider-quota-ttl", 15*time.Minute, "maximum age of provider quota evidence")
		fs.IntVar(&quotaMinFree, "provider-quota-min-free", 10, "minimum free percentage required in every provider usage window")
		fs.DurationVar(&timeout, "timeout", time.Hour, "campaign timeout")
	})
	if !ok {
		return ExitError
	}
	if fs.NArg() != 0 {
		return c.fail("unexpected arguments: %v", fs.Args())
	}
	if dbPath == "" || campaignID == "" || protocol == "" || runOrder == "" {
		return c.fail("m5 init requires --db, --campaign, --protocol and --run-order")
	}
	if timeout <= 0 {
		return c.fail("m5 init requires a positive --timeout")
	}
	f, err := os.Open(runOrder)
	if err != nil {
		return c.fail("open run order: %v", err)
	}
	slots, err := campaign.LoadRunOrder(f)
	_ = f.Close()
	if err != nil {
		return c.fail("load run order: %v", err)
	}
	ledger, db, err := openM5Ledger(dbPath)
	if err != nil {
		return c.fail("%v", err)
	}
	defer func() { _ = db.Close() }()
	cfg := campaign.Config{
		ID: campaignID, ProtocolSHA256: protocol, GlobalCapUSD: globalCap, PerRunCapUSD: runCap,
		Deadline: db.Now().Add(timeout), Slots: slots, MinFreeBytes: minFreeBytes,
		RequireProviderQuota: requireQuota, QuotaTTL: quotaTTL, QuotaMinFreePercent: quotaMinFree,
	}
	if err := ledger.Start(context.Background(), cfg); err != nil {
		return c.fail("%v", err)
	}
	c.emitJSON(map[string]any{
		"campaign_id": campaignID, "status": "started", "slots": len(slots),
		"deadline": cfg.Deadline.UTC().Format(time.RFC3339Nano), "min_free_bytes": minFreeBytes,
	})
	return ExitOK
}

func (c *command) cmdM5Run(args []string) int {
	var dbPath, campaignID, runID string
	var arm, providerKeyFile, model, workspace, phasebConfig string
	var slot int
	var dryRun bool
	fs, ok := c.parseFlags("m5 run", "", args, func(fs *flag.FlagSet) {
		fs.StringVar(&dbPath, "db", "", "campaign SQLite state path (required)")
		fs.StringVar(&campaignID, "campaign", "", "campaign id (required)")
		fs.IntVar(&slot, "slot", 0, "run-order slot (required)")
		fs.StringVar(&runID, "run-id", "", "durable run id (required)")
		fs.BoolVar(&dryRun, "dry-run", false, "run the command without admitting or mutating the campaign")
		fs.StringVar(&arm, "arm", "", "run arm A, B or C")
		fs.StringVar(&providerKeyFile, "provider-key-file", "", "private owner-only provider key file for A/B")
		fs.StringVar(&model, "model", "deepseek-v4.1-flash", "developer model for A/B")
		fs.StringVar(&workspace, "workspace", "", "workspace directory for A/B")
		fs.StringVar(&phasebConfig, "phaseb-config", "", "Phase B config for arm C")
	})
	if !ok {
		return ExitError
	}
	if dbPath == "" || campaignID == "" || runID == "" || slot < 1 {
		return c.fail("m5 run requires --db, --campaign, --slot and --run-id")
	}
	if arm != "" && arm != "A" && arm != "B" && arm != "C" {
		return c.fail("m5 run --arm must be A, B or C")
	}
	if dryRun && arm != "" {
		return c.fail("m5 run --dry-run cannot be combined with --arm; use a separate campaign database")
	}
	if arm == "C" {
		if phasebConfig == "" || fs.NArg() != 0 {
			return c.fail("m5 run --arm C requires --phaseb-config and no command after --")
		}
	} else {
		if fs.NArg() == 0 {
			return c.fail("m5 run requires a command after --")
		}
		if arm == "A" || arm == "B" {
			if providerKeyFile == "" {
				return c.fail("m5 run --arm %s requires --provider-key-file", arm)
			}
		}
	}
	ledger, db, err := openM5Ledger(dbPath)
	if err != nil {
		return c.fail("%v", err)
	}
	defer func() { _ = db.Close() }()
	ctx := context.Background()
	snap, err := ledger.Snapshot(ctx, campaignID)
	if err != nil {
		return c.fail("%v", err)
	}
	var target *campaign.RunSummary
	for i := range snap.Runs {
		if snap.Runs[i].Slot == slot {
			target = &snap.Runs[i]
			break
		}
	}
	if target == nil {
		return c.fail("slot %d not found in campaign %s", slot, campaignID)
	}
	if arm != "" && target.Arm != arm {
		return c.fail("slot %d belongs to arm %s, not %s", slot, target.Arm, arm)
	}
	var cRoot, cFixtureIdentity string
	var cRegistrationErr error
	if !dryRun && arm == "C" {
		cRoot, cFixtureIdentity, cRegistrationErr = m5ArmCRegistration(phasebConfig)
	}
	if !dryRun {
		if arm == "C" {
			required, qerr := ledger.ProviderQuotaRequired(ctx, campaignID)
			if qerr != nil {
				return c.fail("provider quota policy: %v", qerr)
			}
			if required {
				if phasebConfig == "" {
					return c.fail("m5 arm C: provider quota required but no phaseb config supplied")
				}
				cfg, lerr := phaseb.Load(phasebConfig)
				if lerr != nil {
					return c.fail("provider quota config: %v", lerr)
				}
				decision, perr := phaseb.ProbeProviderQuota(ctx, cfg, ledger, campaignID)
				if perr != nil || decision.Status != gateway.QuotaAvailable {
					return c.fail("m5 arm C: provider quota unavailable: status=%s reason=%s err=%v", decision.Status, decision.Reason, perr)
				}
			}
		}
		var admitErr error
		if arm == "C" && cRegistrationErr == nil {
			admitErr = ledger.AdmitRunWithRoot(ctx, campaignID, slot, runID, cRoot, cFixtureIdentity)
		} else {
			admitErr = ledger.AdmitRun(ctx, campaignID, slot, runID)
		}
		if admitErr != nil {
			return c.fail("%v", admitErr)
		}
	}
	absDB, err := filepath.Abs(dbPath)
	if err != nil {
		return c.fail("resolve campaign database: %v", err)
	}
	env := append(os.Environ(),
		"VIBE_M5_DB="+absDB,
		"VIBE_M5_CAMPAIGN="+campaignID,
		"VIBE_M5_RUN_ID="+runID,
		"VIBE_M5_SLOT="+strconv.Itoa(slot),
		"VIBE_M5_ARM="+target.Arm,
		"VIBE_PROJECT="+target.Project,
	)
	if dryRun {
		env = append(env, "VIBE_M5_DRY_RUN=1")
	}
	runCtx := ctx
	if !dryRun {
		var cancel context.CancelFunc
		runCtx, cancel = context.WithDeadline(ctx, snap.Deadline)
		defer cancel()
	}
	var runErr error
	switch arm {
	case "A", "B":
		runErr = runM5ArmAB(runCtx, ledger, campaignID, runID, arm, model, providerKeyFile, workspace, fs.Args(), env, c.out, c.err)
	case "C":
		runErr = runM5ArmC(runCtx, db, absDB, campaignID, runID, phasebConfig, c.out, c.err)
	default:
		cmd := exec.CommandContext(runCtx, fs.Args()[0], fs.Args()[1:]...)
		cmd.Env = env
		cmd.Stdin = os.Stdin
		cmd.Stdout = c.out
		cmd.Stderr = c.err
		runErr = cmd.Run()
	}
	if dryRun {
		status := "dry_run_ok"
		if runErr != nil {
			status = "dry_run_failed"
		}
		c.emitJSON(map[string]any{
			"campaign_id": campaignID, "slot": slot, "run_id": runID, "arm": target.Arm, "status": status,
		})
		if runErr != nil {
			return c.fail("m5 dry-run command failed: %v", runErr)
		}
		return ExitOK
	}
	expired, err := ledger.EnforceDeadline(context.Background(), campaignID)
	if err != nil {
		return c.fail("%v", err)
	}
	status := campaign.RunCompleted
	if expired {
		status = campaign.RunTimedOut
	} else if runErr != nil {
		status = campaign.RunFailed
	}
	if !expired {
		if err := ledger.CompleteRun(context.Background(), campaignID, runID, status); err != nil {
			return c.fail("%v", err)
		}
	}
	c.emitJSON(map[string]any{
		"campaign_id": campaignID, "slot": slot, "run_id": runID, "arm": target.Arm, "status": status,
	})
	if runErr != nil {
		fmt.Fprintf(c.err, "vibe: m5 run failed: %v\n", runErr)
	}
	if expired || runErr != nil {
		return ExitError
	}
	return ExitOK
}

func (c *command) cmdM5Report(args []string) int {
	var dbPath, campaignID, outPath string
	fs, ok := c.parseFlags("m5 report", "", args, func(fs *flag.FlagSet) {
		fs.StringVar(&dbPath, "db", "", "campaign SQLite state path (required)")
		fs.StringVar(&campaignID, "campaign", "", "campaign id (required)")
		fs.StringVar(&outPath, "out", "", "write Markdown to a file instead of stdout")
	})
	if !ok {
		return ExitError
	}
	if fs.NArg() != 0 {
		return c.fail("unexpected arguments: %v", fs.Args())
	}
	if dbPath == "" || campaignID == "" {
		return c.fail("m5 report requires --db and --campaign")
	}
	ledger, db, err := openM5Ledger(dbPath)
	if err != nil {
		return c.fail("%v", err)
	}
	defer func() { _ = db.Close() }()
	snap, err := ledger.Snapshot(context.Background(), campaignID)
	if err != nil {
		return c.fail("%v", err)
	}
	report := campaign.Markdown(snap)
	if outPath != "" {
		if err := os.WriteFile(outPath, []byte(report), 0o600); err != nil {
			return c.fail("write report: %v", err)
		}
		return ExitOK
	}
	fmt.Fprint(c.out, report)
	return ExitOK
}
