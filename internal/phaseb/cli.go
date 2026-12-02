package phaseb

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"time"
)

// Main is the test-only command surface. The production CLI never calls it.
func Main(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("vibe-phaseb", flag.ContinueOnError)
	fs.SetOutput(stderr)
	configPath := fs.String("config", "", "private phase-B JSON config")
	check := fs.Bool("check", false, "validate prerequisites without mutation")
	run := fs.Bool("run", false, "run the existing hardened scheduler once")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *configPath == "" || (*check == *run) {
		fmt.Fprintln(stderr, "vibe-phaseb: exactly one of --check or --run and --config are required")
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
	comp, err := Compose(ctx, cfg)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	defer func() { _ = comp.Close() }()
	res, err := comp.Run(ctx)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	out, _ := json.Marshal(map[string]any{"run_status": res.RunStatus, "completed": res.Completed, "run_id": cfg.RunID})
	fmt.Fprintln(stdout, string(out))
	return 0
}
