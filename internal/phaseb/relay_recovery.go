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

type relayRecoveryEvidence struct {
	Version           int               `json:"version"`
	ObservedAt        string            `json:"observed_at"`
	IntentID          string            `json:"intent_id"`
	RunID             string            `json:"run_id"`
	VMName            string            `json:"vm_name"`
	StorageRoot       string            `json:"storage_root"`
	RunRoot           string            `json:"run_root"`
	NetworkName       string            `json:"network_name"`
	NetworkID         string            `json:"network_id"`
	RelayName         string            `json:"relay_name"`
	ImageID           string            `json:"image_id"`
	KnownNetworks     map[string]string `json:"known_networks"`
	Rootless          bool              `json:"rootless"`
	EmptyContainerSet bool              `json:"empty_container_set"`
}

// ReconcileAbsentRelay proves that the interrupted relay creation left no
// container in the dedicated runtime, while the journaled network still has
// its immutable ID. It preserves the host proof before changing the journal.
func (c *Composition) ReconcileAbsentRelay(ctx context.Context) (storage.RelayRecoveryProof, error) {
	intents, err := c.DB.ExecutionIntentsForRun(ctx, c.Config.RunID)
	if err != nil {
		return storage.RelayRecoveryProof{}, err
	}
	if len(intents) != 1 || intents[0].Phase != "authorized" {
		return storage.RelayRecoveryProof{}, errors.New("phaseb: one authorized intent required for relay recovery")
	}
	i := intents[0]
	h := sha256.Sum256([]byte(i.ID))
	suffix := hex.EncodeToString(h[:12])
	network, relay := "vibe-m2-"+suffix, "vibe-m2-relay-"+suffix
	effects, err := c.DB.ListExecutionEffects(ctx, i.ID)
	if err != nil {
		return storage.RelayRecoveryProof{}, err
	}
	var journalID string
	for _, effect := range effects {
		if effect.Kind == "runtime" && effect.Resource == "network:"+network && effect.State == "observed" {
			journalID = effect.Identity
		}
	}
	if journalID == "" {
		return storage.RelayRecoveryProof{}, errors.New("phaseb: observed network required for relay recovery")
	}
	known := make(map[string]string)
	history, err := c.DB.ExecutionIntentHistory(ctx)
	if err != nil {
		return storage.RelayRecoveryProof{}, err
	}
	for _, past := range history {
		if past.Phase != "settled" {
			continue
		}
		pastHash := sha256.Sum256([]byte(past.ID))
		pastName := "vibe-m2-" + hex.EncodeToString(pastHash[:12])
		pastEffects, err := c.DB.ListExecutionEffects(ctx, past.ID)
		if err != nil {
			return storage.RelayRecoveryProof{}, err
		}
		for _, effect := range pastEffects {
			if effect.Kind == "runtime" && effect.Resource == "network:"+pastName && effect.State == "observed" {
				known[pastName] = effect.Identity
			}
		}
	}
	liveID, err := c.Runtime.AttestNetworkRecovery(ctx, network, known)
	if err != nil || liveID != journalID {
		return storage.RelayRecoveryProof{}, errors.New("phaseb: network or empty container inventory not attested")
	}
	incidents, err := c.DB.UnresolvedExecutionIncidents(ctx)
	if err != nil {
		return storage.RelayRecoveryProof{}, err
	}
	if len(incidents) != 1 || incidents[0].IntentID != i.ID || incidents[0].Code != "runtime_uncertain" {
		return storage.RelayRecoveryProof{}, errors.New("phaseb: unexpected relay recovery incident")
	}
	e := relayRecoveryEvidence{Version: 1, ObservedAt: time.Now().UTC().Format(time.RFC3339Nano), IntentID: i.ID, RunID: i.RunID, VMName: c.Config.VMName, StorageRoot: c.Config.PodmanStorageRoot, RunRoot: c.Config.PodmanRunRoot, NetworkName: network, NetworkID: liveID, RelayName: relay, ImageID: c.Config.DeveloperImage, KnownNetworks: known, Rootless: true, EmptyContainerSet: true}
	raw, err := json.MarshalIndent(e, "", "  ")
	if err != nil {
		return storage.RelayRecoveryProof{}, err
	}
	raw = append(raw, '\n')
	dir := filepath.Join(c.Config.stateRoot(), "reconciliation")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return storage.RelayRecoveryProof{}, err
	}
	path := filepath.Join(dir, "relay-"+hex.EncodeToString(h[:])+".json")
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return storage.RelayRecoveryProof{}, err
	}
	if _, err = f.Write(raw); err != nil {
		_ = f.Close()
		return storage.RelayRecoveryProof{}, err
	}
	if err = f.Sync(); err != nil {
		_ = f.Close()
		return storage.RelayRecoveryProof{}, err
	}
	if err = f.Close(); err != nil {
		return storage.RelayRecoveryProof{}, err
	}
	digest := sha256.Sum256(raw)
	proof := storage.RelayRecoveryProof{IntentID: i.ID, NetworkID: liveID, RelayName: relay, ImageID: c.Config.DeveloperImage, IncidentRevision: incidents[0].Revision, EvidenceSHA256: hex.EncodeToString(digest[:])}
	if err := c.DB.ReconcileAbsentRelay(ctx, proof); err != nil {
		return storage.RelayRecoveryProof{}, err
	}
	return proof, nil
}
