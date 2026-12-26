package campaign

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// RecordProviderQuotaCheck persists a point-in-time provider quota observation
// and its explicit decision. A failed probe is recorded as its classified
// blocking status rather than discarded.
func (l *Ledger) RecordProviderQuotaCheck(ctx context.Context, campaignID string, status gateway.UsageStatus, probeErr error, observedAt time.Time) (gateway.QuotaDecision, error) {
	if l == nil || l.db == nil || !validID(campaignID) || observedAt.IsZero() {
		return gateway.QuotaDecision{}, ErrInvalid
	}
	var decision gateway.QuotaDecision
	err := l.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if _, err := getCampaign(ctx, conn, campaignID); err != nil {
			return err
		}
		ttlSeconds, minFree := int64(15*60), gateway.DefaultQuotaMinFreePercent
		err := conn.QueryRowContext(ctx, `SELECT ttl_seconds,min_free_percent FROM campaign_provider_quota_policy WHERE campaign_id=?`, campaignID).Scan(&ttlSeconds, &minFree)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		decision = gateway.EvaluateQuota(status, probeErr, observedAt, l.db.Now(), time.Duration(ttlSeconds)*time.Second, minFree)
		meters, _ := json.Marshal(status)
		_, err = conn.ExecContext(ctx, `INSERT INTO campaign_provider_quota_checks(campaign_id,observed_at,status,refusal_class,reason,min_free_percent,ttl_seconds,meters_json,created_at) VALUES(?,?,?,?,?,?,?,?,?)`,
			campaignID, formatTime(observedAt), string(decision.Status), string(decision.Class), decision.Reason, minFree, ttlSeconds, string(meters), formatTime(l.db.Now()))
		return err
	})
	return decision, err
}

// ProviderQuotaRequired reports whether the campaign froze a quota policy.
func (l *Ledger) ProviderQuotaRequired(ctx context.Context, campaignID string) (bool, error) {
	if l == nil || l.db == nil || !validID(campaignID) {
		return false, ErrInvalid
	}
	var count int
	err := l.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		if _, err := getCampaign(ctx, conn, campaignID); err != nil {
			return err
		}
		return conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_provider_quota_policy WHERE campaign_id=?`, campaignID).Scan(&count)
	})
	return count == 1, err
}

// LatestProviderQuotaDecision returns the current admission decision derived
// from the latest persisted observation and its TTL/headroom policy.
func (l *Ledger) LatestProviderQuotaDecision(ctx context.Context, campaignID string) (gateway.QuotaDecision, error) {
	if l == nil || l.db == nil || !validID(campaignID) {
		return gateway.QuotaDecision{}, ErrInvalid
	}
	var out gateway.QuotaDecision
	err := l.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		var err error
		out, err = currentQuotaDecision(ctx, conn, campaignID, l.db.Now())
		return err
	})
	return out, err
}

func requireProviderQuota(ctx context.Context, conn storage.Conn, campaignID string, now time.Time) error {
	var count int
	if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_provider_quota_policy WHERE campaign_id=?`, campaignID).Scan(&count); err != nil {
		return err
	}
	if count == 0 {
		return nil
	}
	decision, err := currentQuotaDecision(ctx, conn, campaignID, now)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: no provider quota evidence recorded", ErrQuotaBlocked)
		}
		return err
	}
	if decision.Status != gateway.QuotaAvailable {
		return fmt.Errorf("%w: status=%s reason=%s", ErrQuotaBlocked, decision.Status, decision.Reason)
	}
	return nil
}

func currentQuotaDecision(ctx context.Context, conn storage.Conn, campaignID string, now time.Time) (gateway.QuotaDecision, error) {
	var observedText, status, class, reason, meters string
	var minFree int
	var ttl int64
	err := conn.QueryRowContext(ctx, `SELECT q.observed_at,q.status,q.refusal_class,q.reason,q.min_free_percent,q.ttl_seconds,q.meters_json FROM campaign_provider_quota_checks q WHERE q.campaign_id=? ORDER BY q.id DESC LIMIT 1`, campaignID).
		Scan(&observedText, &status, &class, &reason, &minFree, &ttl, &meters)
	if err != nil {
		return gateway.QuotaDecision{}, err
	}
	observedAt, err := time.Parse(time.RFC3339Nano, observedText)
	if err != nil {
		return gateway.QuotaDecision{}, fmt.Errorf("%w: unreadable quota observation", ErrQuotaBlocked)
	}
	var usage gateway.UsageStatus
	_ = json.Unmarshal([]byte(meters), &usage)
	// Re-evaluate availability freshness/headroom; non-available stored
	// observations stay blocked with their classified status.
	if status == string(gateway.QuotaAvailable) {
		d := gateway.EvaluateQuota(usage, nil, observedAt, now, time.Duration(ttl)*time.Second, minFree)
		if d.Status != gateway.QuotaAvailable {
			d.Class = gateway.RefusalClass(class)
		}
		return d, nil
	}
	return gateway.QuotaDecision{Status: gateway.QuotaStatus(status), Class: gateway.RefusalClass(class), Reason: reason, ObservedAt: observedAt, MinFreePercent: minFree, TTLSeconds: ttl, ProviderStatus: usage}, nil
}
