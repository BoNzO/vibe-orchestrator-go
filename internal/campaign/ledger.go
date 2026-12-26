package campaign

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

type Ledger struct {
	db         *storage.DB
	reconciler ReconciliationVerifier
}

type campaignRow struct {
	id             string
	protocolSHA256 string
	globalCapUSD   float64
	perRunCapUSD   float64
	deadline       time.Time
	status         string
	minFreeBytes   uint64
}

func New(db *storage.DB) (*Ledger, error) {
	if db == nil {
		return nil, ErrInvalid
	}
	return &Ledger{db: db}, nil
}

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

func (l *Ledger) Start(ctx context.Context, cfg Config) error {
	if l == nil || l.db == nil || validateConfig(cfg) != nil || !cfg.Deadline.After(l.db.Now()) {
		return ErrInvalid
	}
	if cfg.MinFreeBytes > 0 {
		if _, err := CheckFreeSpace(filepath.Dir(l.db.Path()), cfg.MinFreeBytes); err != nil {
			return err
		}
	}
	return l.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		var count int
		if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaigns WHERE id=?`, cfg.ID).Scan(&count); err != nil {
			return err
		}
		if count != 0 {
			return ErrCampaignExists
		}
		now := formatTime(l.db.Now())
		if _, err := conn.ExecContext(ctx, `INSERT INTO campaigns(id,protocol_sha256,global_cap_usd,per_run_cap_usd,deadline_at,status,created_at) VALUES(?,?,?,?,?,'open',?)`,
			cfg.ID, cfg.ProtocolSHA256, cfg.GlobalCapUSD, cfg.PerRunCapUSD, formatTime(cfg.Deadline), now); err != nil {
			return err
		}
		if cfg.MinFreeBytes > 0 {
			if _, err := conn.ExecContext(ctx, `INSERT INTO campaign_disk_limits(campaign_id,min_free_bytes) VALUES(?,?)`, cfg.ID, cfg.MinFreeBytes); err != nil {
				return err
			}
		}
		if cfg.RequireProviderQuota {
			if _, err := conn.ExecContext(ctx, `INSERT INTO campaign_provider_quota_policy(campaign_id,ttl_seconds,min_free_percent) VALUES(?,?,?)`,
				cfg.ID, int64(cfg.QuotaTTL/time.Second), cfg.QuotaMinFreePercent); err != nil {
				return err
			}
		}
		for _, slot := range cfg.Slots {
			if _, err := conn.ExecContext(ctx, `INSERT INTO campaign_runs(campaign_id,slot,block,project,repetition,position,arm,status) VALUES(?,?,?,?,?,?,?,'pending')`,
				cfg.ID, slot.Slot, slot.Block, slot.Project, slot.Repetition, slot.Position, slot.Arm); err != nil {
				return err
			}
		}
		return nil
	})
}

func getCampaign(ctx context.Context, conn storage.Conn, id string) (campaignRow, error) {
	var c campaignRow
	var deadline string
	err := conn.QueryRowContext(ctx, `SELECT c.id,c.protocol_sha256,c.global_cap_usd,c.per_run_cap_usd,c.deadline_at,c.status,COALESCE(d.min_free_bytes,0) FROM campaigns c LEFT JOIN campaign_disk_limits d ON d.campaign_id=c.id WHERE c.id=?`, id).
		Scan(&c.id, &c.protocolSHA256, &c.globalCapUSD, &c.perRunCapUSD, &deadline, &c.status, &c.minFreeBytes)
	if errors.Is(err, sql.ErrNoRows) {
		return campaignRow{}, ErrCampaignNotFound
	}
	if err != nil {
		return campaignRow{}, err
	}
	parsed, err := time.Parse(time.RFC3339Nano, deadline)
	if err != nil {
		return campaignRow{}, fmt.Errorf("campaign: unreadable deadline: %w", err)
	}
	c.deadline = parsed
	return c, nil
}

func (l *Ledger) expireIfNeeded(ctx context.Context, conn storage.Conn, c campaignRow, now time.Time) (campaignRow, bool, error) {
	if c.status != "open" || now.Before(c.deadline) {
		return c, false, nil
	}
	nowText := formatTime(now)
	if _, err := conn.ExecContext(ctx, `UPDATE campaigns SET status='expired' WHERE id=? AND status='open'`, c.id); err != nil {
		return c, false, err
	}
	if _, err := conn.ExecContext(ctx, `UPDATE campaign_runs SET status=CASE status WHEN 'pending' THEN 'campaign_timeout' WHEN 'running' THEN 'timed_out' ELSE status END, stopped_at=CASE WHEN status IN ('pending','running') THEN ? ELSE stopped_at END WHERE campaign_id=? AND status IN ('pending','running')`, nowText, c.id); err != nil {
		return c, false, err
	}
	if _, err := conn.ExecContext(ctx, `UPDATE campaign_calls SET state='unknown',cost_provenance='unknown',updated_at=? WHERE campaign_id=? AND state='expected'`, nowText, c.id); err != nil {
		return c, false, err
	}
	c.status = "expired"
	return c, true, nil
}

func (l *Ledger) EnforceDeadline(ctx context.Context, campaignID string) (bool, error) {
	if l == nil || l.db == nil || !validID(campaignID) {
		return false, ErrInvalid
	}
	expired := false
	err := l.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		c, err := getCampaign(ctx, conn, campaignID)
		if err != nil {
			return err
		}
		if c.status == "expired" {
			expired = true
			return nil
		}
		_, expired, err = l.expireIfNeeded(ctx, conn, c, l.db.Now())
		return err
	})
	return expired, err
}

func committedUsage(ctx context.Context, conn storage.Conn, where string, args ...any) (float64, int, error) {
	query := `SELECT COALESCE(SUM(CASE WHEN state='observed' AND cost_usd IS NOT NULL THEN cost_usd ELSE reserved_cost_usd END),0),
		COALESCE(SUM(CASE WHEN state='unknown' OR (state='observed' AND cost_usd IS NULL) THEN 1 ELSE 0 END),0)
		FROM (
			SELECT campaign_id,run_id,state,cost_usd,reserved_cost_usd FROM campaign_calls
			UNION ALL
			SELECT e.campaign_id,e.run_id,c.state,c.cost_usd,c.reserved_cost_usd
			FROM campaign_execution_calls c JOIN campaign_executions e
			ON e.campaign_id=c.campaign_id AND e.execution_id=c.execution_id
		) WHERE ` + where
	var committed float64
	var unknown int
	if err := conn.QueryRowContext(ctx, query, args...).Scan(&committed, &unknown); err != nil {
		return 0, 0, err
	}
	return committed, unknown, nil
}

var fixtureIdentityPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,256}$`)

func validAuthorizedRoot(root string) bool {
	if root == "" || !filepath.IsAbs(root) || filepath.Clean(root) != root || root == string(filepath.Separator) {
		return false
	}
	info, err := os.Lstat(root)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm()&0077 != 0 {
		return false
	}
	resolved, err := filepath.EvalSymlinks(root)
	return err == nil && resolved == root
}

// AdmitRunWithRoot atomically admits one C slot and records its canonical
// fixture root and fixture identity before the arm can produce any effect.
// The registry row is immutable and scoped to the running slot.
func (l *Ledger) AdmitRunWithRoot(ctx context.Context, campaignID string, slot int, runID, root, fixtureIdentity string) error {
	if !validAuthorizedRoot(root) || !fixtureIdentityPattern.MatchString(fixtureIdentity) {
		return ErrInvalid
	}
	return l.admitRun(ctx, campaignID, slot, runID, root, fixtureIdentity)
}

func (l *Ledger) AdmitRun(ctx context.Context, campaignID string, slot int, runID string) error {
	return l.admitRun(ctx, campaignID, slot, runID, "", "")
}

func (l *Ledger) admitRun(ctx context.Context, campaignID string, slot int, runID, root, fixtureIdentity string) error {
	if l == nil || l.db == nil || !validID(campaignID) || !validID(runID) || slot < 1 {
		return ErrInvalid
	}
	return l.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		c, err := getCampaign(ctx, conn, campaignID)
		if err != nil {
			return err
		}
		now := l.db.Now()
		c, expired, err := l.expireIfNeeded(ctx, conn, c, now)
		if err != nil {
			return err
		}
		if expired {
			return ErrCampaignDeadline
		}
		if c.status != "open" {
			return ErrCampaignClosed
		}
		blocked, err := campaignBlocked(ctx, conn, campaignID)
		if err != nil {
			return err
		}
		if blocked {
			return ErrDomainQuarantined
		}
		if err := requireProviderQuota(ctx, conn, campaignID, l.db.Now()); err != nil {
			return err
		}
		var earlierPending int
		if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_runs WHERE campaign_id=? AND slot<? AND status='pending'`, campaignID, slot).Scan(&earlierPending); err != nil {
			return err
		}
		if earlierPending != 0 {
			return ErrRunOutOfOrder
		}
		var status, arm string
		err = conn.QueryRowContext(ctx, `SELECT status,arm FROM campaign_runs WHERE campaign_id=? AND slot=?`, campaignID, slot).Scan(&status, &arm)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrRunNotFound
		}
		if err != nil {
			return err
		}
		if status != "pending" {
			return ErrRunAlreadyStarted
		}
		if c.minFreeBytes > 0 {
			if _, err := CheckFreeSpace(filepath.Dir(l.db.Path()), c.minFreeBytes); err != nil {
				return err
			}
		}
		if root != "" && arm != "C" {
			return ErrInvalid
		}
		var duplicate int
		if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_runs WHERE campaign_id=? AND run_id=?`, campaignID, runID).Scan(&duplicate); err != nil {
			return err
		}
		if duplicate != 0 {
			return ErrRunAlreadyStarted
		}
		committed, unknown, err := committedUsage(ctx, conn, `campaign_id=?`, campaignID)
		if err != nil {
			return err
		}
		if unknown != 0 {
			return ErrCostUnknown
		}
		if pendingGateway, err := uncertainGatewayRequest(ctx, conn); err != nil {
			return err
		} else if pendingGateway {
			return ErrCostUnknown
		}
		if committed >= c.globalCapUSD-1e-9 {
			return ErrBudgetExhausted
		}
		if _, err := conn.ExecContext(ctx, `UPDATE campaign_runs SET run_id=?,status='running',started_at=? WHERE campaign_id=? AND slot=? AND status='pending'`, runID, formatTime(now), campaignID, slot); err != nil {
			return err
		}
		if root != "" {
			if _, err := conn.ExecContext(ctx, `INSERT INTO campaign_authorized_roots(campaign_id,run_id,slot,root,fixture_identity,created_at) VALUES(?,?,?,?,?,?)`,
				campaignID, runID, slot, root, fixtureIdentity, formatTime(now)); err != nil {
				return err
			}
		}
		return nil
	})
}

func (l *Ledger) ReserveCall(ctx context.Context, campaignID, runID, callID, model string, boundUSD float64) error {
	if l == nil || l.db == nil || !validID(campaignID) || !validID(runID) || !validID(callID) || strings.TrimSpace(model) != model || model == "" || !finitePositive(boundUSD) {
		return ErrInvalid
	}
	return l.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		c, err := getCampaign(ctx, conn, campaignID)
		if err != nil {
			return err
		}
		now := l.db.Now()
		c, expired, err := l.expireIfNeeded(ctx, conn, c, now)
		if err != nil {
			return err
		}
		if expired {
			return ErrCampaignDeadline
		}
		if c.status != "open" {
			return ErrCampaignClosed
		}
		blocked, err := campaignBlocked(ctx, conn, campaignID)
		if err != nil {
			return err
		}
		if blocked {
			return ErrDomainQuarantined
		}
		var arm, status string
		err = conn.QueryRowContext(ctx, `SELECT arm,status FROM campaign_runs WHERE campaign_id=? AND run_id=?`, campaignID, runID).Scan(&arm, &status)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrRunNotFound
		}
		if err != nil {
			return err
		}
		if status != "running" {
			return ErrRunNotRunning
		}
		var existing int
		if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_calls WHERE campaign_id=? AND run_id=? AND call_id=?`, campaignID, runID, callID).Scan(&existing); err != nil {
			return err
		}
		if existing != 0 {
			return ErrCallReserved
		}
		runCommitted, runUnknown, err := committedUsage(ctx, conn, `campaign_id=? AND run_id=?`, campaignID, runID)
		if err != nil {
			return err
		}
		if runUnknown != 0 {
			return ErrCostUnknown
		}
		globalCommitted, globalUnknown, err := committedUsage(ctx, conn, `campaign_id=?`, campaignID)
		if err != nil {
			return err
		}
		if globalUnknown != 0 {
			return ErrCostUnknown
		}
		if pendingGateway, err := uncertainGatewayRequest(ctx, conn); err != nil {
			return err
		} else if pendingGateway {
			return ErrCostUnknown
		}
		if exceeds(runCommitted, boundUSD, c.perRunCapUSD) || exceeds(globalCommitted, boundUSD, c.globalCapUSD) {
			return ErrBudgetExhausted
		}
		nowText := formatTime(now)
		if _, err := conn.ExecContext(ctx, `INSERT INTO campaign_calls(campaign_id,run_id,call_id,arm,model,state,reserved_cost_usd,created_at,updated_at) VALUES(?,?,?,?,?,'expected',?,?,?)`,
			campaignID, runID, callID, arm, model, boundUSD, nowText, nowText); err != nil {
			return err
		}
		return nil
	})
}

func (l *Ledger) ObserveCall(ctx context.Context, campaignID, runID, callID string, usage Usage) error {
	if l == nil || l.db == nil || !validID(campaignID) || !validID(runID) || !validID(callID) {
		return ErrInvalid
	}
	state, cost, provenance, err := normalizeUsage(usage)
	if err != nil {
		return err
	}
	return l.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		var current string
		err := conn.QueryRowContext(ctx, `SELECT state FROM campaign_calls WHERE campaign_id=? AND run_id=? AND call_id=?`, campaignID, runID, callID).Scan(&current)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrCallNotFound
		}
		if err != nil {
			return err
		}
		if current == string(CallObserved) {
			return ErrCallObserved
		}
		if current == string(CallUnknown) {
			return ErrCallReconciliationRequired
		}
		var costValue any
		if cost != nil {
			costValue = *cost
		}
		_, err = conn.ExecContext(ctx, `UPDATE campaign_calls SET state=?,cost_usd=?,cost_provenance=?,input_tokens=?,output_tokens=?,allowance_usd=?,billing_source=?,updated_at=? WHERE campaign_id=? AND run_id=? AND call_id=?`,
			string(state), costValue, string(provenance), usage.InputTokens, usage.OutputTokens, usage.AllowanceUSD, usage.BillingSource, formatTime(l.db.Now()), campaignID, runID, callID)
		return err
	})
}

func (l *Ledger) ReleaseCall(ctx context.Context, campaignID, runID, callID string) error {
	if l == nil || l.db == nil || !validID(campaignID) || !validID(runID) || !validID(callID) {
		return ErrInvalid
	}
	return l.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		var state string
		err := conn.QueryRowContext(ctx, `SELECT state FROM campaign_calls WHERE campaign_id=? AND run_id=? AND call_id=?`, campaignID, runID, callID).Scan(&state)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrCallNotFound
		}
		if err != nil {
			return err
		}
		if state != string(CallExpected) {
			return ErrCallNotExpected
		}
		_, err = conn.ExecContext(ctx, `DELETE FROM campaign_calls WHERE campaign_id=? AND run_id=? AND call_id=?`, campaignID, runID, callID)
		return err
	})
}

func (l *Ledger) CompleteRun(ctx context.Context, campaignID, runID string, status RunStatus) error {
	if l == nil || l.db == nil || !validID(campaignID) || !validID(runID) || !terminalStatus(status) {
		return ErrInvalid
	}
	return l.db.Transact(ctx, func(ctx context.Context, conn storage.Conn) error {
		var current string
		err := conn.QueryRowContext(ctx, `SELECT status FROM campaign_runs WHERE campaign_id=? AND run_id=?`, campaignID, runID).Scan(&current)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrRunNotFound
		}
		if err != nil {
			return err
		}
		if current != string(RunRunning) {
			return ErrRunNotRunning
		}
		var pending int
		if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM campaign_calls WHERE campaign_id=? AND run_id=? AND state='expected'`, campaignID, runID).Scan(&pending); err != nil {
			return err
		}
		if pending != 0 {
			return ErrCallPending
		}
		if status == RunCompleted {
			committed, unknown, err := committedUsage(ctx, conn, `campaign_id=? AND run_id=?`, campaignID, runID)
			if err != nil {
				return err
			}
			_ = committed
			if unknown != 0 {
				return ErrCostUnknown
			}
			// Replica execution calls for the same logical slot must also be
			// settled before completion: no false completion with unknown cost.
			var slotPending, slotUnknown int
			err = conn.QueryRowContext(ctx, `SELECT
				COALESCE(SUM(CASE WHEN c.state='expected' THEN 1 ELSE 0 END),0),
				COALESCE(SUM(CASE WHEN c.state='unknown' OR (c.state='observed' AND c.cost_usd IS NULL) THEN 1 ELSE 0 END),0)
				FROM campaign_execution_calls c JOIN campaign_executions e
				  ON e.campaign_id=c.campaign_id AND e.execution_id=c.execution_id
				WHERE e.campaign_id=? AND e.logical_slot=(SELECT slot FROM campaign_runs WHERE campaign_id=? AND run_id=?)`,
				campaignID, campaignID, runID).Scan(&slotPending, &slotUnknown)
			if err != nil {
				return err
			}
			if slotPending != 0 {
				return ErrCallPending
			}
			if slotUnknown != 0 {
				return ErrCostUnknown
			}
		}
		_, err = conn.ExecContext(ctx, `UPDATE campaign_runs SET status=?,stopped_at=? WHERE campaign_id=? AND run_id=?`, string(status), formatTime(l.db.Now()), campaignID, runID)
		return err
	})
}
