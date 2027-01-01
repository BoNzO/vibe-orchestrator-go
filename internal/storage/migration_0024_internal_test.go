package storage

import (
	"context"
	"path/filepath"
	"testing"
)

func TestMigration0024OutputCap(t *testing.T) {
	ctx := context.Background()
	db, err := Open(filepath.Join(t.TempDir(), "state.db"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `PRAGMA foreign_keys=OFF`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO gateway_authorizations (intent_id,token_hash,provider,model,path,expires_at,max_requests,max_request_bytes,max_response_bytes,max_output_tokens,timeout_ms,created_at,updated_at) VALUES ('i',?,'p','m','/v1/chat/completions','2099-01-01T00:00:00Z',1,1,1,8192,1000,'now','now')`, "0123456789012345678901234567890123456789012345678901234567890123"); err != nil {
		t.Fatalf("8192 output cap rejected: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO gateway_authorizations (intent_id,token_hash,provider,model,path,expires_at,max_requests,max_request_bytes,max_response_bytes,max_output_tokens,timeout_ms,created_at,updated_at) VALUES ('j',?,'p','m','/v1/chat/completions','2099-01-01T00:00:00Z',1,1,1,8193,1000,'now','now')`, "0123456789012345678901234567890123456789012345678901234567890123"); err == nil {
		t.Fatal("8193 output cap accepted")
	}
}
