package phaseb

import (
	"fmt"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
	"os"
	"path/filepath"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
)

func newHostRuntime(c Config) (*podmanruntime.Runtime, error) {
	storage := podmanruntime.StorageConfig{Root: c.PodmanStorageRoot, RunRoot: c.PodmanRunRoot}
	if !storage.Empty() {
		return podmanruntime.NewMachine(c.Podman, c.Machine, storage, 45*time.Second)
	}
	return podmanruntime.New(c.Podman, c.Connection, 45*time.Second)
}

func hostVerification(c Config, rt *podmanruntime.Runtime, ledger verification.RuntimeEffectLedger) (verification.Runtime, error) {
	if c.PodmanStorageRoot == "" {
		return newPodmanVerification(c.Podman, c.VerifierImage, ledger)
	}
	scratch := filepath.Join(c.Root, "verification-scratch")
	if err := os.MkdirAll(scratch, 0700); err != nil {
		return nil, err
	}
	verify, err := verification.NewTransportPodmanRuntime(c.Podman, c.VerifierImage, ledger, rt.Command, scratch, func(path string) (string, error) {
		if !underRoot(c.Root, path) {
			return "", fmt.Errorf("phaseb: verification path outside fixture")
		}
		rel, err := filepath.Rel(c.Root, path)
		if err != nil {
			return "", err
		}
		return filepath.Join(GuestFenceRoot, rel), nil
	})
	if err != nil {
		return nil, err
	}
	modules := filepath.Join(c.Root, "verifier-modcache")
	if info, statErr := os.Stat(modules); statErr == nil && info.IsDir() {
		if err := verify.SetReadOnlyModules(modules); err != nil {
			return nil, err
		}
	}
	return verify, nil
}
