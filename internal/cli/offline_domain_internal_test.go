package cli

import (
	"context"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
	"os"
	"path/filepath"
	"testing"
)

func TestOfflineDomainRejectsAlternativeConfigurationAcrossRestart(t *testing.T) {
	root := filepath.Join(t.TempDir(), "authority")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	original := offlineDomainConfig{DB: "/fixture/state.db", Control: "/fixture/control", Stages: "/fixture/stages", Records: "/fixture/records", Proofs: "/fixture/proofs", Binary: "/fixture/podman", Connection: "dedicated", Image: "immutable"}
	original.DB = filepath.Join(t.TempDir(), "state.db")
	lease, err := bindOfflineDomain(root, original)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := bindOfflineDomain(root, original); err == nil {
		t.Fatal("concurrent controller admitted")
	}
	if err := lease.Release(); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"db", "control", "stages", "records", "proofs", "connection", "binary", "image"} {
		t.Run(field, func(t *testing.T) {
			changed := original
			switch field {
			case "db":
				changed.DB += "-other"
			case "control":
				changed.Control += "-other"
			case "stages":
				changed.Stages += "-other"
			case "records":
				changed.Records += "-other"
			case "proofs":
				changed.Proofs += "-other"
			case "connection":
				changed.Connection = "equivalent-alias"
			case "binary":
				changed.Binary += "-other"
			case "image":
				changed.Image += "-other"
			}
			if _, err := bindOfflineDomain(root, changed); err == nil {
				t.Fatal("alternative configuration bypassed persistent domain binding")
			}
		})
	}
	lease, err = bindOfflineDomain(root, original)
	if err != nil {
		t.Fatal(err)
	}
	if err := lease.Release(); err != nil {
		t.Fatal(err)
	}
}

func TestOfflineDomainPartialManifestFailsClosed(t *testing.T) {
	root := filepath.Join(t.TempDir(), "authority")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "domain.json"), []byte(`{"DB":`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := bindOfflineDomain(root, offlineDomainConfig{}); err == nil {
		t.Fatal("partial manifest replaced")
	}
}

func TestOfflineDomainMissingJournalMustNotRebootstrap(t *testing.T) {
	root := filepath.Join(t.TempDir(), "authority")
	cfg := offlineDomainConfig{DB: filepath.Join(t.TempDir(), "state.db")}
	lease, err := bindOfflineDomain(root, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := lease.Release(); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(cfg.DB, cfg.DB+".retained"); err != nil {
		t.Fatal(err)
	}
	lease, err = bindOfflineDomain(root, cfg)
	if err == nil {
		_ = lease.Release()
		t.Fatal("initialized authority admitted a missing journal")
	}
}

func TestOfflineDomainRejectsReplacedJournal(t *testing.T) {
	root := filepath.Join(t.TempDir(), "authority")
	cfg := offlineDomainConfig{DB: filepath.Join(t.TempDir(), "state.db")}
	lease, err := bindOfflineDomain(root, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := lease.Release(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg.DB, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(cfg.DB, cfg.DB+".retained"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg.DB, []byte("replacement"), 0600); err != nil {
		t.Fatal(err)
	}
	lease, err = bindOfflineDomain(root, cfg)
	if err == nil {
		_ = lease.Release()
		t.Fatal("replacement journal accepted")
	}
}

func TestOfflineDomainRejectsLostManifest(t *testing.T) {
	root := filepath.Join(t.TempDir(), "authority")
	cfg := offlineDomainConfig{DB: filepath.Join(t.TempDir(), "state.db")}
	lease, err := bindOfflineDomain(root, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := lease.Release(); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(root, "domain.json"), filepath.Join(root, "retained.json")); err != nil {
		t.Fatal(err)
	}
	lease, err = bindOfflineDomain(root, cfg)
	if err == nil {
		_ = lease.Release()
		t.Fatal("lost manifest reinitialized")
	}
}

func TestOfflineDomainRejectsLegacyJournalBootstrap(t *testing.T) {
	root := filepath.Join(t.TempDir(), "authority")
	cfg := offlineDomainConfig{DB: filepath.Join(t.TempDir(), "state.db")}
	if err := os.WriteFile(cfg.DB, []byte("retained journal"), 0600); err != nil {
		t.Fatal(err)
	}
	lease, err := bindOfflineDomain(root, cfg)
	if err == nil {
		_ = lease.Release()
		t.Fatal("legacy journal adopted")
	}
	raw, err := os.ReadFile(cfg.DB)
	if err != nil || string(raw) != "retained journal" {
		t.Fatal("legacy journal changed")
	}
}

func TestOfflineDomainDetectsInPlaceJournalRollback(t *testing.T) {
	ctx := context.Background()
	root := filepath.Join(t.TempDir(), "authority")
	cfg := offlineDomainConfig{DB: filepath.Join(t.TempDir(), "state.db")}
	lease, err := bindOfflineDomain(root, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lease.Release() }()
	db, err := storage.Open(cfg.DB, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := verifyJournalWatermark(ctx, db, root); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`); err != nil {
		t.Fatal(err)
	}
	previous, err := os.ReadFile(cfg.DB)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.CreateRun(ctx, db, "run", "created", "hash", "prd.md"); err != nil {
		t.Fatal(err)
	}
	if err := db.AppendEvent(ctx, db, "run", "", "audit.fixture", "orchestrator", `{}`, ""); err != nil {
		t.Fatal(err)
	}
	if err := sealJournalWatermark(ctx, db, root); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg.DB, previous, 0600); err != nil {
		t.Fatal(err)
	}
	db, err = storage.Open(cfg.DB, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if err := verifyJournalWatermark(ctx, db, root); err == nil {
		t.Fatal("in-place rollback accepted")
	}
}
