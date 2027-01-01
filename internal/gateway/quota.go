package gateway

import (
	"errors"
	"strings"
	"time"
)

// DefaultQuotaMinFreePercent is the conservative default free margin required
// in every provider usage window before admission.
const DefaultQuotaMinFreePercent = 10

type QuotaStatus string

const (
	QuotaAvailable         QuotaStatus = "quota_available"
	QuotaInsufficient      QuotaStatus = "quota_insufficient"
	QuotaUnknown           QuotaStatus = "quota_unknown"
	QuotaStale             QuotaStatus = "quota_stale"
	QuotaRateLimited       QuotaStatus = "rate_limited"
	QuotaAuthFailed        QuotaStatus = "auth_failed"
	QuotaTimeout           QuotaStatus = "timeout"
	QuotaConnectionReset   QuotaStatus = "connection_reset"
	QuotaRefusedBeforeSend QuotaStatus = "refused_before_send"
	QuotaPossiblyReceived  QuotaStatus = "potentially_received"
)

// QuotaDecision is the explicit outcome of evaluating provider quota evidence.
// Availability is never inferred from the monetary ledger and an unknown or
// stale probe never authorizes sending a provider request.
type QuotaDecision struct {
	Status                 QuotaStatus  `json:"status"`
	Class                  RefusalClass `json:"refusal_class,omitempty"`
	Reason                 string       `json:"reason"`
	ObservedAt             time.Time    `json:"observed_at,omitempty"`
	MinFreePercent         int          `json:"min_free_percent"`
	TTLSeconds             int64        `json:"ttl_seconds"`
	ProviderStatus         UsageStatus  `json:"provider_status"`
	PotentiallyReceived    bool         `json:"potentially_received"`
	AuthoritativeAvailable bool         `json:"authoritative_available"`
}

// ProbeError carries the diagnostic class of a failed usage probe.
type ProbeError struct {
	Class               RefusalClass
	Message             string
	PotentiallyReceived bool
}

func (e *ProbeError) Error() string { return e.Message }

// EvaluateQuota classifies quota availability from a point-in-time usage
// probe. The provider exposes no atomic quota reservation API, so this is a
// conservative preflight gate, never a certified reservation.
func EvaluateQuota(status UsageStatus, probeErr error, observedAt, now time.Time, ttl time.Duration, minFree int) QuotaDecision {
	d := QuotaDecision{ObservedAt: observedAt, MinFreePercent: minFree, TTLSeconds: int64(ttl / time.Second), ProviderStatus: status}
	if minFree < 0 || minFree > 100 || ttl <= 0 {
		d.Status = QuotaUnknown
		d.Reason = "invalid quota policy"
		return d
	}
	if probeErr != nil {
		var pe *ProbeError
		if errors.As(probeErr, &pe) {
			d.Class = pe.Class
			d.PotentiallyReceived = pe.PotentiallyReceived
			d.Reason = pe.Message
			switch {
			case !pe.PotentiallyReceived:
				d.Status = QuotaRefusedBeforeSend
			case pe.Class == RefusalQuotaExhausted:
				d.Status = QuotaInsufficient
			case pe.Class == RefusalRateLimit:
				d.Status = QuotaRateLimited
			case pe.Class == RefusalAuthentication || pe.Class == RefusalAuthorization:
				d.Status = QuotaAuthFailed
			case pe.Class == RefusalTimeout:
				d.Status = QuotaTimeout
			case pe.Class == RefusalConnectionReset:
				d.Status = QuotaConnectionReset
			case pe.Class == RefusalIncompleteResponse || pe.Class == RefusalMissingUsage || pe.Class == RefusalUnknown:
				d.Status = QuotaUnknown
			default:
				d.Status = QuotaPossiblyReceived
			}
			return d
		}
		// Unexpected error type: fail closed as unknown/possibly received.
		d.Class = RefusalUnknown
		d.Reason = probeErr.Error()
		d.PotentiallyReceived = true
		d.Status = QuotaUnknown
		return d
	}
	if observedAt.IsZero() {
		d.Status = QuotaUnknown
		d.Reason = "quota observation timestamp missing"
		return d
	}
	if now.Before(observedAt) {
		d.Status = QuotaUnknown
		d.Reason = "quota observation timestamp in the future"
		return d
	}
	if now.Sub(observedAt) > ttl {
		d.Status = QuotaStale
		d.Reason = "quota observation older than ttl"
		return d
	}
	// Distinguish rate-limit/auth/invalid from insufficient margin.
	invalid := false
	for _, m := range []UsageMeter{status.Rolling, status.Weekly, status.Monthly} {
		if (m.Status != "ok" && m.Status != "rate-limited") || m.Percent < 0 || m.Percent > 100 || m.ResetsAt == "" {
			invalid = true
			break
		}
		if m.Status == "rate-limited" || m.Percent >= 100 {
			d.Status = QuotaRateLimited
			d.Reason = "provider window rate-limited or exhausted"
			return d
		}
	}
	if invalid {
		d.Status = QuotaUnknown
		d.Reason = "provider usage meters invalid"
		return d
	}
	for _, m := range []UsageMeter{status.Rolling, status.Weekly, status.Monthly} {
		if 100-m.Percent < minFree {
			d.Status = QuotaInsufficient
			d.Reason = "free quota margin below required headroom"
			return d
		}
	}
	if !status.HeadroomOK(minFree) {
		d.Status = QuotaUnknown
		d.Reason = "provider headroom check failed"
		return d
	}
	d.Status = QuotaAvailable
	d.Reason = "all provider windows ready with required headroom"
	d.AuthoritativeAvailable = true
	return d
}

func quotaProbeMessage(class RefusalClass) string {
	switch class {
	case RefusalAuthentication, RefusalAuthorization:
		return "gateway: usage probe authentication failed"
	case RefusalRateLimit, RefusalQuotaExhausted:
		return "gateway: usage probe refused: " + strings.ToLower(string(class))
	case RefusalTimeout:
		return "gateway: usage probe timeout"
	case RefusalConnectionReset:
		return "gateway: usage probe connection reset"
	default:
		return "gateway: usage probe unavailable"
	}
}

func newProbeError(class RefusalClass, message string, possiblyReceived bool) *ProbeError {
	if message == "" {
		message = quotaProbeMessage(class)
	}
	return &ProbeError{Class: class, Message: message, PotentiallyReceived: possiblyReceived}
}
