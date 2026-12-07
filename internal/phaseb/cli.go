package phaseb

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// Main is the test-only command surface. The production CLI never calls it.
func Main(args []string, stdout, stderr io.Writer) int {
	return MainWithIO(args, os.Stdin, stdout, stderr)
}

// MainWithIO is Main with an explicit stdin, used by the guest entry and tests.
func MainWithIO(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("vibe-phaseb", flag.ContinueOnError)
	fs.SetOutput(stderr)
	configPath := fs.String("config", "", "private phase-B JSON config")
	check := fs.Bool("check", false, "validate prerequisites without mutation")
	run := fs.Bool("run", false, "run the existing hardened scheduler once")
	reconcileNetwork := fs.Bool("reconcile-network", false, "attest and reconcile one interrupted private network creation in the host journal")
	reconcileAbsentNetwork := fs.Bool("reconcile-absent-network", false, "attest an absent private network after preserving its partial config")
	reconcileAbsentRelay := fs.Bool("reconcile-absent-relay", false, "attest an absent relay container in the dedicated runtime and reconcile its host journal effects")
	preservedConfig := fs.String("preserved-network-config", "", "guest path of the preserved zero-byte network config")
	guest := fs.Bool("guest", false, "run as the guest controller over stdin/stdout")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *configPath == "" {
		fmt.Fprintln(stderr, "vibe-phaseb: --config is required")
		return 2
	}
	if *guest {
		if *check || *run || *reconcileNetwork || *reconcileAbsentNetwork || *reconcileAbsentRelay {
			fmt.Fprintln(stderr, "vibe-phaseb: --guest is exclusive with host actions")
			return 2
		}
		return GuestMain(*configPath, stdin, stdout, stderr)
	}
	if (boolInt(*check) + boolInt(*run) + boolInt(*reconcileNetwork) + boolInt(*reconcileAbsentNetwork) + boolInt(*reconcileAbsentRelay)) != 1 {
		fmt.Fprintln(stderr, "vibe-phaseb: exactly one host action is required")
		return 2
	}
	cfg, err := Load(*configPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if *check {
		out, _ := json.Marshal(map[string]any{"status": "validated", "run_id": cfg.RunID, "vm": cfg.VMName, "images_pinned": true})
		fmt.Fprintln(stdout, string(out))
		return 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	var comp *Composition
	if *reconcileNetwork || *reconcileAbsentNetwork || *reconcileAbsentRelay {
		comp, err = ComposeRecovery(ctx, cfg)
	} else {
		comp, err = Compose(ctx, cfg)
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	defer func() { _ = comp.Close() }()
	if *reconcileAbsentRelay {
		proof, err := comp.ReconcileAbsentRelay(ctx)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		out, _ := json.Marshal(map[string]string{"intent_id": proof.IntentID, "evidence_sha256": proof.EvidenceSHA256, "status": "reconciled_absent_relay"})
		fmt.Fprintln(stdout, string(out))
		return 0
	}
	if *reconcileNetwork || *reconcileAbsentNetwork {
		var proof storage.NetworkRecoveryProof
		if *reconcileAbsentNetwork {
			proof, err = comp.ReconcileAbsentNetwork(ctx, *preservedConfig)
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
