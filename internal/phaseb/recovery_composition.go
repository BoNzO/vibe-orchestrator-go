package phaseb

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// ComposeRecovery opens only the host boundaries required to reconcile an
// interrupted runtime effect. It checks fencing before opening the journal.
func ComposeRecovery(ctx context.Context, cfg Config) (*Composition, error) {
	observer, err := runtimeauthority.NewRealPodmanObserverWithStorage(cfg.Podman, cfg.PodmanStorageRoot, cfg.PodmanRunRoot)
	if err != nil {
		return nil, err
	}
	return composeRecovery(ctx, cfg, observer)
}

func composeRecovery(ctx context.Context, cfg Config, observer runtimeauthority.HostObserver) (*Composition, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	store := runtimeauthority.NewStore(cfg.Authority)
	store.ContinuityPath = cfg.Continuity
	comp := &Composition{Config: cfg, Store: store, recoveryObserver: observer}
	if err := comp.requireRecoveryHold(ctx); err != nil {
		return nil, err
	}
	db, err := storage.Open(filepath.Join(cfg.stateRoot(), "state.db"), nil)
	if err != nil {
		return nil, err
	}
	if err := comp.requireRecoveryHold(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := db.Migrate(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	runtime, err := newHostRuntime(cfg)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	comp.DB, comp.Runtime = db, runtime
	return comp, nil
}

func (c *Composition) requireRecoveryHold(ctx context.Context) error {
	if c == nil || c.Store == nil || c.recoveryObserver == nil {
		return fmt.Errorf("phaseb: recovery authority unavailable")
	}
	r, err := c.Store.VerifyRecoveryHold(ctx, c.recoveryObserver)
	if err != nil {
		return err
	}
	if r.VMName != c.Config.VMName || r.MachineID != c.Config.MachineID || r.InstanceID != c.Config.InstanceID || r.Epoch != c.Config.Epoch ||
		r.DomainRoot != c.Config.stateRoot() || r.Journal != filepath.Join(c.Config.stateRoot(), "state.db") {
		return fmt.Errorf("phaseb: recovery authority differs from fixture binding")
	}
	return nil
}
