package phaseb

import (
	"errors"
	"fmt"
	"math"
	"path/filepath"

	"github.com/BoNzO/vibe-boilerplate-go/internal/gateway"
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
	return gateway.ValidateProviderKeyFile(path)
}

func readProviderKeyFile(path string) ([]byte, error) {
	return gateway.LoadProviderKeyFile(path)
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
