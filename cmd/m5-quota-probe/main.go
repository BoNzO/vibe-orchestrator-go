// Command m5-quota-probe performs the free read-only provider /v1/usage probe
// through the shared read-only usage client and prints an explicit sanitized
// decision. It never sends an inference request or mutates a campaign ledger.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
)

const probeSchemaVersion = 1

type quotaUsageClient interface {
	ProbeUsage(context.Context) (gateway.UsageStatus, error)
	Close()
}

var newQuotaUsageClient = func(key []byte) (quotaUsageClient, error) {
	return gateway.NewUsageClient(gateway.ProductionUsageUpstream, key, nil)
}

type probeOutput struct {
	SchemaVersion int                   `json:"schema_version"`
	ErrorClass    string                `json:"error_class,omitempty"`
	Error         string                `json:"error,omitempty"`
	Decision      gateway.QuotaDecision `json:"decision"`
	ObservedAt    string                `json:"observed_at"`
	Meters        json.RawMessage       `json:"meters"`
}

func writeProbeJSON(stdout io.Writer, doc probeOutput) error {
	encoded, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(stdout, string(encoded))
	return err
}

func emitProbeError(stdout io.Writer, class, message string, minFree, ttlSeconds int, exit int) int {
	now := time.Now().UTC()
	decision := gateway.QuotaDecision{
		Status:                 gateway.QuotaUnknown,
		Class:                  gateway.RefusalUnknown,
		Reason:                 message,
		ObservedAt:             now,
		MinFreePercent:         minFree,
		TTLSeconds:             int64(ttlSeconds),
		ProviderStatus:         gateway.UsageStatus{},
		PotentiallyReceived:    false,
		AuthoritativeAvailable: false,
	}
	doc := probeOutput{
		SchemaVersion: probeSchemaVersion, ErrorClass: class, Error: message,
		Decision: decision, ObservedAt: now.Format(time.RFC3339Nano), Meters: json.RawMessage("{}"),
	}
	if err := writeProbeJSON(stdout, doc); err != nil {
		fmt.Fprintln(stdout, `{"schema_version":1,"error_class":"internal_error","error":"probe output encoding failed","decision":{"status":"quota_unknown","refusal_class":"unknown","reason":"probe output encoding failed","min_free_percent":10,"ttl_seconds":900,"provider_status":{},"potentially_received":false,"authoritative_available":false},"observed_at":"1970-01-01T00:00:00Z","meters":{}}`)
		return 1
	}
	return exit
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("m5-quota-probe", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	keyPath := fs.String("provider-key-file", "", "private provider credential file")
	minFree := fs.Int("min-free-percent", gateway.DefaultQuotaMinFreePercent, "minimum free margin percent")
	ttlSeconds := fs.Int("ttl-seconds", 900, "observation ttl seconds")
	if err := fs.Parse(args); err != nil {
		return emitProbeError(stdout, "invalid_probe_output", "invalid probe arguments", gateway.DefaultQuotaMinFreePercent, 900, 2)
	}
	if *keyPath == "" {
		return emitProbeError(stdout, "credential_unavailable", "provider credential path required", *minFree, *ttlSeconds, 2)
	}
	if *minFree < 0 || *minFree > 100 || *ttlSeconds <= 0 {
		return emitProbeError(stdout, "invalid_probe_output", "invalid quota probe policy", *minFree, *ttlSeconds, 2)
	}
	raw, err := gateway.LoadProviderKeyFile(*keyPath)
	if err != nil {
		class := gateway.CredentialErrorClass(err)
		if class == "" {
			class = gateway.CredentialInvalid
		}
		return emitProbeError(stdout, class, err.Error(), *minFree, *ttlSeconds, 1)
	}
	defer func() {
		for i := range raw {
			raw[i] = 0
		}
	}()
	client, err := newQuotaUsageClient(raw)
	if err != nil {
		return emitProbeError(stdout, "client_initialization_failed", "quota client initialization failed", *minFree, *ttlSeconds, 1)
	}
	if client == nil {
		return emitProbeError(stdout, "internal_error", "quota client unavailable", *minFree, *ttlSeconds, 1)
	}
	defer client.Close()
	status, probeErr := client.ProbeUsage(context.Background())
	observedAt := time.Now().UTC()
	decision := gateway.EvaluateQuota(status, probeErr, observedAt, observedAt, time.Duration(*ttlSeconds)*time.Second, *minFree)
	class := gateway.QuotaDiagnosticClass(decision, probeErr)
	message := decision.Reason
	if probeErr != nil {
		message = probeErr.Error()
	}
	meters, err := json.Marshal(status)
	if err != nil || !json.Valid(meters) {
		return emitProbeError(stdout, "internal_error", "quota meter encoding failed", *minFree, *ttlSeconds, 1)
	}
	doc := probeOutput{
		SchemaVersion: probeSchemaVersion, ErrorClass: class, Error: message,
		Decision: decision, ObservedAt: observedAt.Format(time.RFC3339Nano), Meters: meters,
	}
	if err := writeProbeJSON(stdout, doc); err != nil {
		return emitProbeError(stdout, "internal_error", "probe output encoding failed", *minFree, *ttlSeconds, 1)
	}
	if decision.Status != gateway.QuotaAvailable {
		return 3
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
