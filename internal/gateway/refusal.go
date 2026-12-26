package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"regexp"
	"strings"
	"syscall"
)

// RefusalClass is a diagnostic classification of an explicit provider
// refusal or transport failure. It never changes accounting: every class
// remains billable-uncertain and non-replayable until authoritative provider
// reconciliation evidence is recorded through the explicit ledger transition.
type RefusalClass string

const (
	RefusalQuotaExhausted     RefusalClass = "provider_quota_exhausted"
	RefusalRateLimit          RefusalClass = "rate_limit"
	RefusalAuthentication     RefusalClass = "authentication"
	RefusalAuthorization      RefusalClass = "authorization"
	RefusalModelUnavailable   RefusalClass = "model_unavailable"
	RefusalTimeout            RefusalClass = "timeout"
	RefusalConnectionReset    RefusalClass = "connection_reset"
	RefusalRelayError         RefusalClass = "relay_error"
	RefusalIncompleteResponse RefusalClass = "incomplete_response"
	RefusalMissingUsage       RefusalClass = "missing_usage"
	RefusalUnknown            RefusalClass = "unknown"
)

type RefusalDiagnosis struct {
	Class                  RefusalClass `json:"class"`
	HTTPStatus             int          `json:"http_status,omitempty"`
	ProviderCode           string       `json:"provider_code,omitempty"`
	BillableUncertain      bool         `json:"billable_uncertain"`
	AuthoritativeNoBilling bool         `json:"authoritative_no_billing"`
	ReplayAllowed          bool         `json:"replay_allowed"`
}

var providerCodePattern = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,64}$`)

func diagnosticClass(class RefusalClass, status int, code string) RefusalDiagnosis {
	if !providerCodePattern.MatchString(code) {
		code = ""
	}
	return RefusalDiagnosis{
		Class: class, HTTPStatus: status, ProviderCode: code,
		BillableUncertain: true, AuthoritativeNoBilling: false, ReplayAllowed: false,
	}
}

func providerErrorCode(body []byte) (code, text string) {
	text = strings.ToLower(string(body))
	var envelope struct {
		Error json.RawMessage `json:"error"`
		Code  any             `json:"code"`
		Type  any             `json:"type"`
	}
	if json.Unmarshal(body, &envelope) != nil {
		return "", text
	}
	if len(envelope.Error) > 0 {
		var obj struct {
			Type    string `json:"type"`
			Code    any    `json:"code"`
			Message string `json:"message"`
		}
		if json.Unmarshal(envelope.Error, &obj) == nil {
			text += " " + strings.ToLower(obj.Type+" "+obj.Message)
			if c, ok := obj.Code.(string); ok {
				code = c
			}
			if code == "" {
				code = obj.Type
			}
		} else {
			var s string
			if json.Unmarshal(envelope.Error, &s) == nil {
				text += " " + strings.ToLower(s)
			}
		}
	}
	if code == "" {
		if c, ok := envelope.Code.(string); ok {
			code = c
		} else if c, ok := envelope.Type.(string); ok {
			code = c
		}
	}
	return code, text
}

// ClassifyProviderRefusal classifies an explicit non-200 provider response.
func ClassifyProviderRefusal(status int, body []byte) RefusalDiagnosis {
	code, text := providerErrorCode(body)
	switch status {
	case 401:
		return diagnosticClass(RefusalAuthentication, status, code)
	case 403:
		return diagnosticClass(RefusalAuthorization, status, code)
	case 429:
		for _, marker := range []string{"gousagelimiterror", "usage_limit", "usagelimit", "usage limit", "quota", "weekly", "plan limit"} {
			if strings.Contains(text, marker) || strings.Contains(strings.ToLower(code), marker) {
				return diagnosticClass(RefusalQuotaExhausted, status, code)
			}
		}
		return diagnosticClass(RefusalRateLimit, status, code)
	case 404:
		return diagnosticClass(RefusalModelUnavailable, status, code)
	}
	if status >= 500 {
		return diagnosticClass(RefusalRelayError, status, code)
	}
	if status == 400 {
		for _, marker := range []string{"model_not_found", "model not found", "unknown model", "model unavailable", "unsupported model"} {
			if strings.Contains(text, marker) || strings.Contains(strings.ToLower(code), marker) {
				return diagnosticClass(RefusalModelUnavailable, status, code)
			}
		}
	}
	return diagnosticClass(RefusalUnknown, status, code)
}

// ClassifyTransportFailure classifies a request that failed before a usable
// provider response. It never establishes non-billing.
func ClassifyTransportFailure(err error) RefusalDiagnosis {
	if err == nil {
		return diagnosticClass(RefusalUnknown, 0, "")
	}
	var netErr net.Error
	msg := strings.ToLower(err.Error())
	switch {
	case errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) || strings.Contains(msg, "timeout") || strings.Contains(msg, "deadline exceeded"):
		return diagnosticClass(RefusalTimeout, 0, "")
	case errors.Is(err, syscall.ECONNRESET) || strings.Contains(msg, "connection reset") || strings.Contains(msg, "broken pipe") || strings.Contains(msg, "unexpected eof"):
		return diagnosticClass(RefusalConnectionReset, 0, "")
	default:
		return diagnosticClass(RefusalRelayError, 0, "")
	}
}

// ClassifyStreamFailure classifies a failed or truncated streamed response.
func ClassifyStreamFailure(terminal bool, usageErr error) RefusalDiagnosis {
	if !terminal {
		return diagnosticClass(RefusalIncompleteResponse, 0, "")
	}
	if usageErr != nil {
		return diagnosticClass(RefusalMissingUsage, 0, "")
	}
	return diagnosticClass(RefusalUnknown, 0, "")
}

// HeadroomOK reports whether all provider usage windows are ready and keep at
// least minFreePercent of their window free. It is a conservative preflight:
// the usage endpoint is point-in-time and cannot atomically reserve quota.
func (s UsageStatus) HeadroomOK(minFreePercent int) bool {
	if minFreePercent < 0 || minFreePercent > 100 || !s.Ready() {
		return false
	}
	for _, m := range []UsageMeter{s.Rolling, s.Weekly, s.Monthly} {
		if 100-m.Percent < minFreePercent {
			return false
		}
	}
	return true
}
