package phaseb

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"

	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
)

func validateProviderKeyPath(path string, c Config) error {
	if path == "" || !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return errors.New("phaseb: real provider requires an absolute clean credential file")
	}
	for _, p := range []string{c.Root, c.Source, c.Control, c.Stages, c.Records, c.Proofs, c.Protected, c.RelayBinary, c.runDir()} {
		if p != "" && overlapPath(path, p) {
			return errors.New("phaseb: provider credential overlaps execution resources")
		}
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
		return errors.New("phaseb: credential must be a private regular file")
	}
	if err := privateProviderKeyMode(info); err != nil {
		return err
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil || resolved != path {
		return errors.New("phaseb: credential must be canonical")
	}
	return nil
}

func readProviderKeyFile(path string) ([]byte, error) {
	if _, err := os.Lstat(path); err != nil {
		return nil, err
	}
	before, err := os.Lstat(path)
	if err != nil || !before.Mode().IsRegular() || before.Mode()&os.ModeSymlink != 0 {
		return nil, errors.New("credential must be a private regular file")
	}
	if err := privateProviderKeyMode(before); err != nil {
		return nil, err
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil || resolved != path {
		return nil, errors.New("credential must be canonical")
	}
	f, err := os.OpenFile(path, os.O_RDONLY, 0)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	after, err := f.Stat()
	if err != nil || !os.SameFile(before, after) {
		return nil, errors.New("credential file changed between stat and open")
	}
	if err := privateProviderKeyMode(after); err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(io.LimitReader(f, 4097))
	if err != nil || len(raw) > 4096 {
		return nil, errors.New("credential must be 1..4096 bytes")
	}
	for len(raw) > 0 && (raw[len(raw)-1] == '\n' || raw[len(raw)-1] == '\r') {
		raw = raw[:len(raw)-1]
	}
	if len(raw) == 0 {
		return nil, errors.New("credential is empty")
	}
	for _, b := range raw {
		if b < '!' || b > '~' {
			return nil, errors.New("credential cannot be encoded as an HTTP bearer")
		}
	}
	return raw, nil
}

func privateProviderKeyMode(info os.FileInfo) error {
	if !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Mode().Perm()&0111 != 0 || info.Mode().Perm()&0400 == 0 {
		return errors.New("credential must be a private regular file")
	}
	if info.Size() < 1 || info.Size() > 4096 {
		return errors.New("credential must be 1..4096 bytes")
	}
	if !providerKeyOwnedByCurrentUser(info) {
		return errors.New("credential must be owned by the current account")
	}
	return nil
}

func validateProviderLimits(c Config) error {
	explicit := c.ProviderMaxRequests != 0 || c.ProviderMaxCostUSD != 0
	if c.ProviderMaxRequests < 0 || c.ProviderMaxRequests > podmanruntime.M2RealExplicitMaxRequests {
		return errors.New("phaseb: provider max requests outside the permitted range")
	}
	if math.IsNaN(c.ProviderMaxCostUSD) || math.IsInf(c.ProviderMaxCostUSD, 0) || c.ProviderMaxCostUSD < 0 || c.ProviderMaxCostUSD > podmanruntime.M2RealExplicitMaxCostUSD {
		return errors.New("phaseb: provider max cost outside the permitted range")
	}
	models := []string{c.Model, c.PlannerModel, c.ReviewerModel}
	seen := map[string]bool{}
	for _, model := range models {
		if model == "" || seen[model] {
			continue
		}
		seen[model] = true
		if err := podmanruntime.ValidateRealProviderBudget(model, c.providerRequests(), c.providerCost(), explicit); err != nil {
			return fmt.Errorf("phaseb: provider budget invalid for %q: %w", model, err)
		}
	}
	return nil
}
