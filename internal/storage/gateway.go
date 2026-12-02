package storage

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"time"
)

// ErrGatewayConflict denies a stale, exhausted or incompatible authorization.
var ErrGatewayConflict = errors.New("storage: gateway authorization conflict")
var ErrGatewayUncertain = errors.New("storage: gateway request outcome uncertain")

// GatewayUsage is observed final provider accounting, never an estimate made
// from the prompt or from a locally successful HTTP write.
type GatewayUsage struct {
	Requests        int
	InputTokens     int64
	OutputTokens    int64
	MonetaryCostUSD float64
	AllowanceUSD    float64
	BillingSource   string
}

// GatewayAuthorization is trusted policy attached to one authorized M1 intent.
// TokenHash is SHA-256 of the worker's temporary token, never the token itself.
type GatewayAuthorization struct {
	IntentID, TokenHash, Provider, Model, Path string
	ExpiresAt                                  time.Time
	MaxRequests                                int
	MaxRequestBytes, MaxResponseBytes          int64
	MaxOutputTokens                            int64
	Timeout                                    time.Duration
}

// AuthorizeGateway records policy before any provider request. An existing
// grant cannot be replaced, including after controller restart.
func (db *DB) AuthorizeGateway(ctx context.Context, p GatewayAuthorization) error {
	decoded, _ := hex.DecodeString(p.TokenHash)
	if !validLedgerText(p.IntentID) || len(decoded) != 32 || hex.EncodeToString(decoded) != p.TokenHash || p.Provider != "opencode-go" || !validLedgerText(p.Model) || (p.Path != "/v1/chat/completions" && p.Path != "/openai/v1/chat/completions" && p.Path != "/openai/v1/responses") || p.MaxRequests < 1 || p.MaxRequests > 100 || p.MaxRequestBytes < 1 || p.MaxRequestBytes > 1<<20 || p.MaxResponseBytes < 1 || p.MaxResponseBytes > 8<<20 || p.MaxOutputTokens < 0 || p.MaxOutputTokens > 4096 || p.Timeout < time.Second || p.Timeout > 30*time.Minute || !p.ExpiresAt.After(db.Now()) {
		return ErrGatewayConflict
	}
	return db.Transact(ctx, func(ctx context.Context, c Conn) error {
		var runID, phase string
		if err := c.QueryRowContext(ctx, `SELECT run_id,phase FROM execution_intents WHERE id=?`, p.IntentID).Scan(&runID, &phase); err != nil || phase != "authorized" {
			return ErrGatewayConflict
		}
		var blocked int
		if err := c.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM execution_incidents WHERE status='open' UNION ALL SELECT 1 FROM execution_domain_incidents WHERE status='open' UNION ALL SELECT 1 FROM execution_effects WHERE kind='runtime' AND state='expected' UNION ALL SELECT 1 FROM gateway_requests WHERE state IN ('expected','uncertain') UNION ALL SELECT 1 FROM gateway_authorizations WHERE state='uncertain')`).Scan(&blocked); err != nil {
			return err
		}
		if blocked != 0 {
			return ErrExecutionQuarantined
		}
		result, err := c.ExecContext(ctx, `INSERT INTO gateway_authorizations(intent_id,token_hash,provider,model,path,expires_at,max_requests,max_request_bytes,max_response_bytes,max_output_tokens,timeout_ms,created_at,updated_at) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?) ON CONFLICT(intent_id) DO NOTHING`, p.IntentID, p.TokenHash, p.Provider, p.Model, p.Path, p.ExpiresAt.UTC().Format(timestampFormat), p.MaxRequests, p.MaxRequestBytes, p.MaxResponseBytes, p.MaxOutputTokens, p.Timeout.Milliseconds(), db.now(), db.now())
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrGatewayConflict
		}
		return db.auditGateway(ctx, c, runID, p.IntentID, "authorized", map[string]any{"provider": p.Provider, "model": p.Model, "path": p.Path, "max_requests": p.MaxRequests})
	})
}

// ReserveGatewayRequest commits a unique ordinal before submitting a remote
// request. An expected row survives SIGKILL and blocks subsequent admissions.
func (db *DB) ReserveGatewayRequest(ctx context.Context, intentID, tokenHash string) (int, error) {
	var ordinal int
	err := db.Transact(ctx, func(ctx context.Context, c Conn) error {
		result, err := c.ExecContext(ctx, `UPDATE gateway_authorizations SET reserved=reserved+1,updated_at=?
			WHERE intent_id=? AND token_hash=? AND state='active' AND expires_at>? AND reserved<max_requests
			AND EXISTS(SELECT 1 FROM execution_intents WHERE id=? AND phase='authorized')
			AND NOT EXISTS(SELECT 1 FROM gateway_requests WHERE state IN ('expected','uncertain'))
			AND NOT EXISTS(SELECT 1 FROM gateway_authorizations WHERE state='uncertain')
			AND NOT EXISTS(SELECT 1 FROM execution_effects e WHERE e.kind='runtime' AND e.state='expected'
				AND NOT (e.intent_id=? AND substr(e.resource,1,6)='start:'
					AND EXISTS(SELECT 1 FROM execution_effects worker WHERE worker.intent_id=e.intent_id
						AND worker.kind='container' AND worker.state='observed' AND worker.identity=substr(e.resource,7))))
			AND NOT EXISTS(SELECT 1 FROM execution_incidents WHERE status='open')
			AND NOT EXISTS(SELECT 1 FROM execution_domain_incidents WHERE status='open')`, db.now(), intentID, tokenHash, db.now(), intentID, intentID)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrGatewayConflict
		}
		var runID string
		if err := c.QueryRowContext(ctx, `SELECT a.reserved,i.run_id FROM gateway_authorizations a JOIN execution_intents i ON i.id=a.intent_id WHERE a.intent_id=?`, intentID).Scan(&ordinal, &runID); err != nil {
			return err
		}
		if _, err := c.ExecContext(ctx, `INSERT INTO gateway_requests(intent_id,ordinal,state,created_at,updated_at) VALUES(?,?,'expected',?,?)`, intentID, ordinal, db.now(), db.now()); err != nil {
			return err
		}
		return db.auditGateway(ctx, c, runID, intentID, "request.expected", map[string]any{"ordinal": ordinal})
	})
	return ordinal, err
}

// ObserveGatewayRequest atomically binds final usage and its audit event to a
// previously reserved request. A lost acknowledgment can be read back, not
// replayed upstream.
func (db *DB) ObserveGatewayRequest(ctx context.Context, intentID string, ordinal int, usage GatewayUsage) error {
	if ordinal < 1 || usage.InputTokens < 0 || usage.OutputTokens < 0 || usage.MonetaryCostUSD < 0 || usage.AllowanceUSD < 0 || math.IsNaN(usage.MonetaryCostUSD) || math.IsNaN(usage.AllowanceUSD) || math.IsInf(usage.MonetaryCostUSD, 0) || math.IsInf(usage.AllowanceUSD, 0) {
		return ErrGatewayConflict
	}
	switch usage.BillingSource {
	case "go", "go-plus", "free", "balance":
	default:
		return ErrGatewayConflict
	}
	return db.Transact(ctx, func(ctx context.Context, c Conn) error {
		result, err := c.ExecContext(ctx, `UPDATE gateway_requests SET state='observed',input_tokens=?,output_tokens=?,monetary_cost_usd=?,allowance_usd=?,billing_source=?,updated_at=? WHERE intent_id=? AND ordinal=? AND state='expected'`, usage.InputTokens, usage.OutputTokens, usage.MonetaryCostUSD, usage.AllowanceUSD, usage.BillingSource, db.now(), intentID, ordinal)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrGatewayConflict
		}
		var runID string
		if err := c.QueryRowContext(ctx, `SELECT run_id FROM execution_intents WHERE id=?`, intentID).Scan(&runID); err != nil {
			return err
		}
		return db.auditGateway(ctx, c, runID, intentID, "request.observed", map[string]any{"ordinal": ordinal, "input_tokens": usage.InputTokens, "output_tokens": usage.OutputTokens, "cost_usd": usage.MonetaryCostUSD, "allowance_usd": usage.AllowanceUSD, "billing_source": usage.BillingSource})
	})
}

// RevokeGateway closes the grant. Revoking with an expected request preserves
// that request and records uncertainty; it never proves remote quiescence.
func (db *DB) RevokeGateway(ctx context.Context, intentID string) error {
	return db.revokeGateway(ctx, intentID, false)
}

// RevokeGatewayActive conservatively quarantines an in-flight request even
// when its final usage raced with revocation before the handler returned.
func (db *DB) RevokeGatewayActive(ctx context.Context, intentID string) error {
	return db.revokeGateway(ctx, intentID, true)
}

func (db *DB) revokeGateway(ctx context.Context, intentID string, forceUncertain bool) error {
	uncertain := false
	err := db.Transact(ctx, func(ctx context.Context, c Conn) error {
		var pending int
		if err := c.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM gateway_requests WHERE intent_id=? AND state='expected')`, intentID).Scan(&pending); err != nil {
			return err
		}
		state := "revoked"
		if pending != 0 || forceUncertain {
			state, uncertain = "uncertain", true
		}
		result, err := c.ExecContext(ctx, `UPDATE gateway_authorizations SET state=?,updated_at=? WHERE intent_id=? AND state='active'`, state, db.now(), intentID)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrGatewayConflict
		}
		var runID string
		if err := c.QueryRowContext(ctx, `SELECT run_id FROM execution_intents WHERE id=?`, intentID).Scan(&runID); err != nil {
			return err
		}
		return db.auditGateway(ctx, c, runID, intentID, "revoked", map[string]any{"uncertain": uncertain})
	})
	if err != nil {
		return err
	}
	if uncertain {
		return ErrGatewayUncertain
	}
	return nil
}

// GatewayUsage reads only finalized request accounting; any expected request
// keeps the whole intent's accounting unavailable.
func (db *DB) GatewayUsage(ctx context.Context, intentID string) (GatewayUsage, error) {
	var pending int
	if err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM gateway_requests WHERE intent_id=? AND state<>'observed')`, intentID).Scan(&pending); err != nil {
		return GatewayUsage{}, err
	}
	if pending != 0 {
		return GatewayUsage{}, ErrGatewayUncertain
	}
	var u GatewayUsage
	err := db.QueryRowContext(ctx, `SELECT COUNT(*),COALESCE(SUM(input_tokens),0),COALESCE(SUM(output_tokens),0),COALESCE(SUM(monetary_cost_usd),0),COALESCE(SUM(allowance_usd),0) FROM gateway_requests WHERE intent_id=? AND state='observed'`, intentID).Scan(&u.Requests, &u.InputTokens, &u.OutputTokens, &u.MonetaryCostUSD, &u.AllowanceUSD)
	if err != nil {
		return GatewayUsage{}, err
	}
	if u.Requests == 0 {
		return GatewayUsage{}, ErrGatewayConflict
	}
	return u, nil
}

func (db *DB) auditGateway(ctx context.Context, c Conn, runID, intentID, kind string, detail map[string]any) error {
	payload, err := json.Marshal(detail)
	if err != nil {
		return fmt.Errorf("storage: gateway audit: %w", err)
	}
	return db.AppendEvent(ctx, c, runID, "", "gateway."+kind, "orchestrator", string(payload), intentID)
}

// RevokeAllGateway closes every active gateway authorization in the journal.
// Pending requests are preserved as uncertain by RevokeGateway.
func (db *DB) RevokeAllGateway(ctx context.Context) error {
	rows, err := db.QueryContext(ctx, `SELECT intent_id FROM gateway_authorizations WHERE state='active' ORDER BY intent_id`)
	if err != nil {
		return err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			_ = rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	var errs []error
	for _, id := range ids {
		errs = append(errs, db.RevokeGateway(ctx, id))
	}
	return errors.Join(errs...)
}
