package phaseb

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

type networkRecoveryEvidence struct {
	Version                                                                    int    `json:"version"`
	ObservedAt                                                                 string `json:"observed_at"`
	IntentID, RunID, VMName, StorageRoot, RunRoot, NetworkName, NetworkID      string
	Classification, PreservedConfigPath                                        string
	Rootless, EmptyContainerSet, PrivateBridge, Internal, NetworksJournalBound bool
	KnownNetworks                                                              map[string]string `json:"known_networks"`
}

// ReconcileNetwork attests a single lost network-create response in the host
// runtime, stores its proof outside the guest, and atomically resolves the
// matching host journal rows. It never removes or starts a network/container.
func (c *Composition) ReconcileNetwork(ctx context.Context) (storage.NetworkRecoveryProof, error) {
	return c.reconcileNetwork(ctx, false, "")
}

func (c *Composition) ReconcileAbsentNetwork(ctx context.Context, preserved string) (storage.NetworkRecoveryProof, error) {
	return c.reconcileNetwork(ctx, true, preserved)
}

func (c *Composition) reconcileNetwork(ctx context.Context, absent bool, preserved string) (storage.NetworkRecoveryProof, error) {
	intents, err := c.DB.ExecutionIntentsForRun(ctx, c.Config.RunID)
	if err != nil {
		return storage.NetworkRecoveryProof{}, err
	}
	if len(intents) != 1 || intents[0].Phase != "authorized" {
		return storage.NetworkRecoveryProof{}, errors.New("phaseb: one authorized intent required for network recovery")
	}
	i := intents[0]
	h := sha256.Sum256([]byte(i.ID))
	name := "vibe-m2-" + hex.EncodeToString(h[:12])
	known := make(map[string]string)
	history, err := c.DB.ExecutionIntentHistory(ctx)
	if err != nil {
		return storage.NetworkRecoveryProof{}, err
	}
	for _, past := range history {
		if past.Phase != "settled" {
			continue
		}
		pastHash := sha256.Sum256([]byte(past.ID))
		pastName := "vibe-m2-" + hex.EncodeToString(pastHash[:12])
		effects, err := c.DB.ListExecutionEffects(ctx, past.ID)
		if err != nil {
			return storage.NetworkRecoveryProof{}, err
		}
		for _, effect := range effects {
			if effect.Kind == "runtime" && effect.Resource == "network:"+pastName && effect.State == "observed" {
				known[pastName] = effect.Identity
			}
		}
	}
	var id string
	if absent {
		want := filepath.Join(c.Config.PodmanStorageRoot, "recovery-artifacts", name+".json")
		if preserved != want {
			return storage.NetworkRecoveryProof{}, errors.New("phaseb: invalid preserved network config path")
		}
		err = c.Runtime.AttestAbsentNetworkRecovery(ctx, name, known, preserved)
	} else {
		id, err = c.Runtime.AttestNetworkRecovery(ctx, name, known)
	}
	if err != nil {
		return storage.NetworkRecoveryProof{}, err
	}
	incidents, err := c.DB.UnresolvedExecutionIncidents(ctx)
	if err != nil {
		return storage.NetworkRecoveryProof{}, err
	}
	if len(incidents) != 1 || incidents[0].IntentID != i.ID || incidents[0].Code != "runtime_uncertain" {
		return storage.NetworkRecoveryProof{}, errors.New("phaseb: unexpected recovery incident")
	}
	classification := "observed"
	if absent {
		classification = "absent"
	}
	e := networkRecoveryEvidence{Version: 1, ObservedAt: time.Now().UTC().Format(time.RFC3339Nano), IntentID: i.ID, RunID: i.RunID, VMName: c.Config.VMName, StorageRoot: c.Config.PodmanStorageRoot, RunRoot: c.Config.PodmanRunRoot, NetworkName: name, NetworkID: id, Classification: classification, PreservedConfigPath: preserved, Rootless: true, EmptyContainerSet: true, PrivateBridge: !absent, Internal: !absent, NetworksJournalBound: true, KnownNetworks: known}
	raw, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return storage.NetworkRecoveryProof{}, err
	}
	raw = append(raw, '\n')
	dir := filepath.Join(c.Config.stateRoot(), "reconciliation")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return storage.NetworkRecoveryProof{}, err
	}
	path := filepath.Join(dir, "network-"+hex.EncodeToString(h[:])+".json")
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return storage.NetworkRecoveryProof{}, err
	}
	if _, err = f.Write(raw); err != nil {
		_ = f.Close()
		return storage.NetworkRecoveryProof{}, err
	}
	if err = f.Sync(); err != nil {
		_ = f.Close()
		return storage.NetworkRecoveryProof{}, err
	}
	if err = f.Close(); err != nil {
		return storage.NetworkRecoveryProof{}, err
	}
	digest := sha256.Sum256(raw)
	proof := storage.NetworkRecoveryProof{IntentID: i.ID, NetworkName: name, NetworkID: id, IncidentRevision: incidents[0].Revision, EvidenceSHA256: hex.EncodeToString(digest[:])}
	if absent {
		err = c.DB.ReconcileAbsentNetwork(ctx, proof)
	} else {
		err = c.DB.ReconcileCreatedNetwork(ctx, proof)
	}
	if err != nil {
		return storage.NetworkRecoveryProof{}, err
	}
	return proof, nil
}
