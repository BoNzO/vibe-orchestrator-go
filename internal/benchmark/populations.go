// Package benchmark validates offline benchmark population manifests.
//
// Development projects are frozen for regression; validation and blind
// populations use unseen repositories, carry no project-specific recipe or
// solution hints, and must remain disjoint by identity and domain.
package benchmark

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Population names one benchmark stage.
type Population string

const (
	PopulationDevelopment Population = "development"
	PopulationValidation  Population = "validation"
	PopulationBlind       Population = "blind"
)

// Project is one population case. Blind cases forbid recipe and hint fields.
type Project struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Language     string   `json:"language"`
	Domain       string   `json:"domain"`
	Frozen       bool     `json:"frozen,omitempty"`
	Recipe       string   `json:"recipe,omitempty"`
	Hints        []string `json:"hints,omitempty"`
	Capabilities []string `json:"capabilities,omitempty"`
}

// Manifest is the versioned benchmark population set.
type Manifest struct {
	SchemaVersion int `json:"schema_version"`
	Populations   struct {
		Development []Project `json:"development"`
		Validation  []Project `json:"validation"`
		Blind       []Project `json:"blind"`
	} `json:"populations"`
	Phases []Phase `json:"phases"`
}

// Phase records language rollout order.
type Phase struct {
	Language string `json:"language"`
	Status   string `json:"status"`
}

// Load reads and validates a population manifest.
func Load(path string) (Manifest, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Manifest{}, err
	}
	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return Manifest{}, fmt.Errorf("benchmark: decode manifest: %w", err)
	}
	if err := Validate(m); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

// Validate enforces population separation, blind isolation, frozen
// development cases and the declared language rollout.
func Validate(m Manifest) error {
	if m.SchemaVersion != 1 {
		return fmt.Errorf("benchmark: unsupported schema version %d", m.SchemaVersion)
	}
	seenID := map[string]string{}
	seenDomain := map[string]string{}
	check := func(pop Population, projects []Project, blind bool) error {
		if len(projects) == 0 {
			return fmt.Errorf("benchmark: population %s is empty", pop)
		}
		for _, p := range projects {
			id := strings.TrimSpace(p.ID)
			if id == "" || strings.TrimSpace(p.Name) == "" || strings.TrimSpace(p.Language) == "" || strings.TrimSpace(p.Domain) == "" {
				return fmt.Errorf("benchmark: population %s has incomplete project %+v", pop, p)
			}
			if prev, ok := seenID[id]; ok {
				return fmt.Errorf("benchmark: project %s appears in %s and %s", id, prev, pop)
			}
			seenID[id] = string(pop)
			domain := strings.ToLower(strings.TrimSpace(p.Domain))
			if prev, ok := seenDomain[domain]; ok {
				return fmt.Errorf("benchmark: domain %s appears in %s and %s", domain, prev, pop)
			}
			seenDomain[domain] = string(pop)
			if blind {
				if strings.TrimSpace(p.Recipe) != "" || len(p.Hints) > 0 || len(p.Capabilities) > 0 {
					return fmt.Errorf("benchmark: blind project %s must not carry recipes, hints or capabilities", id)
				}
			}
			if pop == PopulationDevelopment && !p.Frozen {
				return fmt.Errorf("benchmark: development project %s must be frozen", id)
			}
		}
		return nil
	}
	if err := check(PopulationDevelopment, m.Populations.Development, false); err != nil {
		return err
	}
	if err := check(PopulationValidation, m.Populations.Validation, false); err != nil {
		return err
	}
	if err := check(PopulationBlind, m.Populations.Blind, true); err != nil {
		return err
	}
	hasGo := false
	for _, ph := range m.Phases {
		if ph.Language == "go" {
			hasGo = ph.Status != "planned"
		}
	}
	if !hasGo {
		return fmt.Errorf("benchmark: go rollout phase must start before later languages")
	}
	return nil
}
