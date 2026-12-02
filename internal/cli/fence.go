package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"path/filepath"
)

// Test-only overrides; production always derives canonical paths from the OS
// account and never accepts a flag, HOME or arbitrary configuration.
var fenceAuthorityOverride string
var fenceContinuityOverride string
var fenceBackendOverride runtimeauthority.HostObserver

func fenceStore() (*runtimeauthority.Store, error) {
	if fenceAuthorityOverride != "" || fenceContinuityOverride != "" {
		return &runtimeauthority.Store{Path: fenceAuthorityOverride, LockPath: fenceAuthorityOverride + ".lock", ContinuityPath: fenceContinuityOverride}, nil
	}
	return runtimeauthority.DefaultStore()
}

func (c *command) cmdFence(args []string) int {
	if len(args) == 0 {
		return c.fail("fence requires a subcommand: status, request")
	}
	sub, rest := args[0], args[1:]
	switch sub {
	case "status":
		return c.cmdFenceStatus(rest)
	case "request":
		return c.cmdFenceRequest(rest)
	case "terminate":
		return c.cmdFenceTerminate(rest)
	case "recover":
		return c.cmdFenceRecover(rest)
	default:
		return c.fail("unknown fence subcommand %q", sub)
	}
}

func (c *command) cmdFenceStatus(args []string) int {
	var o globalOpts
	if _, ok := c.parseFlags("fence status", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
	}); !ok {
		return ExitError
	}
	store, err := fenceStore()
	if err != nil {
		return c.fail("%v", err)
	}
	r, err := store.Load()
	if err != nil {
		return c.fail("%v", err)
	}
	if o.json {
		body, _ := json.Marshal(r)
		fmt.Fprintln(c.out, string(body))
		return ExitOK
	}
	fmt.Fprintf(c.out, "state=%s epoch=%d vm=%s instance=%s domain=%s\n", r.State, r.Epoch, r.VMName, r.InstanceID, r.DomainRoot)
	if r.FenceReason != "" {
		fmt.Fprintf(c.out, "fence_reason=%s requested=%s\n", r.FenceReason, r.FenceRequested)
	}
	if r.Termination != nil {
		fmt.Fprintf(c.out, "termination=%s/%s\n", r.Termination.MachineState, r.Termination.ProbedAt)
	}
	return ExitOK
}

func (c *command) cmdFenceRequest(args []string) int {
	var o globalOpts
	var reason string
	var epoch uint64
	dbPath := ""
	if _, ok := c.parseFlags("fence request", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.Uint64Var(&epoch, "epoch", 0, "current authority epoch (required)")
		fs.StringVar(&reason, "reason", "", "fence reason (required)")
		fs.StringVar(&dbPath, "db", "", "journal for gateway grant revocation")
	}); !ok {
		return ExitError
	}
	if epoch == 0 || reason == "" || dbPath == "" {
		return c.fail("fence request requires --epoch, --reason and --db")
	}
	if !filepath.IsAbs(dbPath) || filepath.Clean(dbPath) != dbPath {
		return c.fail("fence: journal path must be absolute and clean")
	}
	store, err := fenceStore()
	if err != nil {
		return c.fail("%v", err)
	}
	db, err := storage.Open(dbPath, nil)
	if err != nil {
		return c.fail("fence: revoke grants: %v", err)
	}
	defer func() { _ = db.Close() }()
	journal, err := runtimeauthority.NewStorageJournal(db, dbPath)
	if err != nil {
		return c.fail("fence: bind journal: %v", err)
	}
	r, err := runtimeauthority.FenceWithRevocation(context.Background(), store, journal, epoch, reason, db.RevokeAllGateway)
	if err != nil {
		return c.fail("%v", err)
	}
	if o.json {
		body, _ := json.Marshal(r)
		fmt.Fprintln(c.out, string(body))
		return ExitOK
	}
	fmt.Fprintf(c.out, "fence requested: state=%s new_epoch=%d grant_revocation=%s\n", r.State, r.Epoch, r.GrantRevocation)
	return ExitOK
}

func (c *command) fenceBackend(podman string) (runtimeauthority.Backend, error) {
	if fenceBackendOverride != nil {
		return runtimeauthority.ObservedBackend{Observer: fenceBackendOverride}, nil
	}
	if podman == "" {
		return nil, fmt.Errorf("fence: --podman is required for a live backend probe")
	}
	return runtimeauthority.ObservedBackend{Observer: runtimeauthority.NewRealPodmanObserver(podman)}, nil
}

func (c *command) cmdFenceTerminate(args []string) int {
	var o globalOpts
	var epoch uint64
	podman := "podman"
	if _, ok := c.parseFlags("fence terminate", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.Uint64Var(&epoch, "epoch", 0, "current authority epoch (required)")
		fs.StringVar(&podman, "podman", "podman", "trusted Podman binary")
	}); !ok {
		return ExitError
	}
	if epoch == 0 {
		return c.fail("fence terminate requires --epoch")
	}
	store, err := fenceStore()
	if err != nil {
		return c.fail("%v", err)
	}
	backend, err := c.fenceBackend(podman)
	if err != nil {
		return c.fail("%v", err)
	}
	r, err := store.RecordTermination(context.Background(), epoch, backend)
	if err != nil {
		return c.fail("%v", err)
	}
	if o.json {
		body, _ := json.Marshal(r)
		fmt.Fprintln(c.out, string(body))
		return ExitOK
	}
	fmt.Fprintf(c.out, "fence terminated: state=%s epoch=%d instance=%s\n", r.State, r.Epoch, r.InstanceID)
	return ExitOK
}

func (c *command) cmdFenceRecover(args []string) int {
	var o globalOpts
	var epoch uint64
	podman := "podman"
	if _, ok := c.parseFlags("fence recover", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.Uint64Var(&epoch, "epoch", 0, "current authority epoch (required)")
		fs.StringVar(&podman, "podman", "podman", "trusted Podman binary")
	}); !ok {
		return ExitError
	}
	if epoch == 0 {
		return c.fail("fence recover requires --epoch")
	}
	store, err := fenceStore()
	if err != nil {
		return c.fail("%v", err)
	}
	backend, err := c.fenceBackend(podman)
	if err != nil {
		return c.fail("%v", err)
	}
	r, err := store.BeginRecovery(epoch, backend)
	if err != nil {
		return c.fail("%v", err)
	}
	if o.json {
		body, _ := json.Marshal(r)
		fmt.Fprintln(c.out, string(body))
		return ExitOK
	}
	fmt.Fprintf(c.out, "fence recovery: state=%s epoch=%d recovery_instance=%s\n", r.State, r.Epoch, r.RecoveryInstanceID)
	return ExitOK
}
