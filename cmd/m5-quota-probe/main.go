// Command m5-quota-probe performs the free read-only provider /v1/usage probe
// through the production gateway classifier and prints an explicit decision.
// It never sends an inference request and never mutates a campaign ledger.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
)

func main() {
	keyPath := flag.String("provider-key-file", "", "private provider credential file")
	minFree := flag.Int("min-free-percent", gateway.DefaultQuotaMinFreePercent, "minimum free margin percent")
	ttlSeconds := flag.Int("ttl-seconds", 900, "observation ttl seconds")
	flag.Parse()
	if *keyPath == "" {
		fmt.Fprintln(os.Stderr, "m5-quota-probe: --provider-key-file required")
		os.Exit(2)
	}
	raw, err := os.ReadFile(*keyPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "m5-quota-probe: credential unavailable")
		os.Exit(1)
	}
	for len(raw) > 0 && (raw[len(raw)-1] == '\n' || raw[len(raw)-1] == '\r') {
		raw = raw[:len(raw)-1]
	}
	info, err := os.Lstat(*keyPath)
	if err != nil || info.Mode().Perm()&0o077 != 0 || info.Mode()&os.ModeSymlink != 0 {
		fmt.Fprintln(os.Stderr, "m5-quota-probe: credential must be private regular file")
		os.Exit(1)
	}
	gw, err := gateway.New("https://opencode.ai/inference/go", raw, nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, "m5-quota-probe: gateway initialization failed")
		os.Exit(1)
	}
	defer gw.Close()
	status, probeErr := gw.ProbeUsage(context.Background())
	observedAt := time.Now().UTC()
	decision := gateway.EvaluateQuota(status, probeErr, observedAt, observedAt, time.Duration(*ttlSeconds)*time.Second, *minFree)
	out := struct {
		Decision   gateway.QuotaDecision `json:"decision"`
		ObservedAt string                `json:"observed_at"`
		Meters     json.RawMessage       `json:"meters"`
	}{Decision: decision, ObservedAt: observedAt.Format(time.RFC3339Nano)}
	meters, _ := json.Marshal(status)
	out.Meters = meters
	encoded, err := json.Marshal(out)
	if err != nil {
		fmt.Fprintln(os.Stderr, "m5-quota-probe: encoding failed")
		os.Exit(1)
	}
	fmt.Println(string(encoded))
	if decision.Status != gateway.QuotaAvailable {
		os.Exit(3)
	}
}
