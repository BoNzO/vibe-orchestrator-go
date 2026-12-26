package storage

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestMigration0027CampaignExecutionDomains(t *testing.T) {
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
	// Immutable identity and delete are rejected by triggers.
	if _, err := db.ExecContext(ctx, `UPDATE campaign_executions SET root='root-b' WHERE campaign_id='c' AND execution_id='e1'`); err == nil {
		t.Fatal("execution root update accepted")
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM campaign_executions WHERE campaign_id='c'`); err == nil {
		t.Fatal("execution delete accepted")
	}
	if _, err := db.ExecContext(ctx, `UPDATE campaign_executions SET status='infrastructure_invalid',invalid_evidence_digest='`+digest+`' WHERE campaign_id='c' AND execution_id='e1'`); err != nil {
		t.Fatal(err)
	}
	// A replica proof with a false condition is rejected by the schema CHECK.
	if _, err := db.ExecContext(ctx, `INSERT INTO campaign_replica_proofs(campaign_id,replica_execution_id,original_execution_id,no_provider_request_sent,no_uncertain_effects,no_productive_work,no_unknown_cost,reservation_released,evidence_digest,created_at) VALUES('c','e2','e1',0,1,1,1,1,'`+digest+`','now')`); err == nil {
		t.Fatal("false replica proof accepted")
	}
}
