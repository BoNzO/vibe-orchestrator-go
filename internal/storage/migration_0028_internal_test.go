package storage

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestMigration0028ExecutionCallsImmutableAndReconciliation(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	digest := strings.Repeat("a", 64)
	if _, err := db.ExecContext(ctx, `INSERT INTO campaigns(id,protocol_sha256,global_cap_usd,per_run_cap_usd,deadline_at,status,created_at) VALUES('c','`+digest+`',10,3,'2030-01-01T00:00:00Z','open','now')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO campaign_runs(campaign_id,slot,block,project,repetition,position,arm,run_id,status,started_at) VALUES('c',1,'P1-R1','P1',1,1,'C','run-1','running','now')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO campaign_executions(campaign_id,execution_id,logical_slot,run_id,kind,original_execution_id,root,fixture_identity,candidate_digest,config_digest,project,repetition,status,invalid_evidence_digest,created_at) VALUES('c','e1',1,'run-1','original','','root-a','fix-a','`+digest+`','`+digest+`','P1',1,'active','','now')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO campaign_execution_calls(campaign_id,execution_id,call_id,model,state,reserved_cost_usd,cost_usd,cost_provenance,created_at,updated_at) VALUES('c','e1','call-1','m','expected',0.5,NULL,'','now','now')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO campaign_call_reconciliations(campaign_id,run_id,execution_id,call_id,evidence_digest,created_at) VALUES('c','','e1','call-1','`+digest+`','now')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE campaign_execution_calls SET state='observed',cost_usd=0.4,cost_provenance='measured' WHERE campaign_id='c'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE campaign_execution_calls SET cost_usd=9 WHERE campaign_id='c'`); err == nil {
		t.Fatal("observed execution call mutation accepted")
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM campaign_execution_calls WHERE campaign_id='c'`); err == nil {
		t.Fatal("observed execution call delete accepted")
	}
	// Reconciliation digest is unique across evidence and immutable.
	if _, err := db.ExecContext(ctx, `INSERT INTO campaign_call_reconciliations(campaign_id,run_id,execution_id,call_id,evidence_digest,created_at) VALUES('c','run-1','','call-2','`+digest+`','now')`); err == nil {
		t.Fatal("duplicate reconciliation digest accepted")
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM campaign_call_reconciliations WHERE campaign_id='c'`); err == nil {
		t.Fatal("reconciliation evidence delete accepted")
	}
}
