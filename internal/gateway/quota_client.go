package gateway

import (
	"context"
	"errors"
	"net/http"
	"time"
)

// ProductionUsageUpstream is the trusted provider base URL used for the
// read-only usage endpoint. The client appends /v1/usage and never exposes
// inference operations.
const ProductionUsageUpstream = "https://opencode.ai/inference/go"

// UsageProbeTimeout bounds a read-only usage probe when the caller does not
// provide a shorter context deadline.
const UsageProbeTimeout = 30 * time.Second

// UsageClient is a read-only provider usage client. It deliberately exposes
// only the free GET /v1/usage probe and Close; it cannot authorize intents,
// accept inference requests, create grants, or mutate campaign accounting.
type UsageClient struct {
	g *Gateway
}

// NewUsageClient constructs a read-only usage client using the same upstream,
// credential and transport validation as the production gateway. A nil
// transport selects the restricted production transport; fixture loopback
// transports remain accepted only for loopback URLs.
func NewUsageClient(rawURL string, providerKey []byte, transport http.RoundTripper) (*UsageClient, error) {
	g, err := newGateway(rawURL, providerKey, transport, nil)
	if err != nil {
		return nil, err
	}
	g.client.Timeout = UsageProbeTimeout
	return &UsageClient{g: g}, nil
}

// ProbeUsage performs only the free read-only GET /v1/usage request through
// the production classifier and parsing path.
func (c *UsageClient) ProbeUsage(ctx context.Context) (UsageStatus, error) {
	if c == nil || c.g == nil {
		return UsageStatus{}, newProbeError(RefusalUnknown, "gateway: usage probe unavailable", false)
	}
	return c.g.ProbeUsage(ctx)
}

// Close zeroes credential material held by the read-only client.
func (c *UsageClient) Close() {
	if c != nil && c.g != nil {
		c.g.Close()
	}
}

// QuotaDiagnosticClass maps a decision and probe error to the sanitized
// diagnostic class used by operational quota probes. It never returns
// credential or provider payload content.
func QuotaDiagnosticClass(decision QuotaDecision, probeErr error) string {
	if decision.Status == QuotaAvailable {
		return ""
	}
	var pe *ProbeError
	if probeErr != nil && errors.As(probeErr, &pe) {
		if pe.Message == "gateway: usage probe invalid" {
			return "invalid_provider_response"
		}
		switch pe.Class {
		case RefusalQuotaExhausted:
			return "quota_insufficient"
		case RefusalRateLimit, RefusalAuthentication, RefusalAuthorization, RefusalModelUnavailable:
			return "provider_refusal"
		case RefusalTimeout, RefusalConnectionReset, RefusalRelayError:
			return "transport_failure"
		case RefusalUnknown:
			return "quota_unknown"
		}
	}
	switch decision.Status {
	case QuotaInsufficient:
		return "quota_insufficient"
	case QuotaRateLimited, QuotaAuthFailed:
		return "provider_refusal"
	case QuotaTimeout, QuotaConnectionReset, QuotaRefusedBeforeSend, QuotaPossiblyReceived:
		return "transport_failure"
	}
	return "quota_unknown"
}
