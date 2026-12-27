package recipe

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
)

// RecipeMeta is the deterministic trace of the recipe appended to a
// productive prompt. It records ids, versions, checksums and prompt digest.
type RecipeSectionSize struct {
	Name       string `json:"name"`
	Provenance string `json:"provenance"`
	Bytes      int    `json:"bytes"`
	Chars      int    `json:"chars"`
}

type RecipeMeta struct {
	Role              string              `json:"role"`
	ContextBudgetUnit string              `json:"context_budget_unit"`
	Sections          []RecipeSectionSize `json:"sections,omitempty"`
	Project           string              `json:"project"`
	RecipeIDs         []string            `json:"recipe_ids"`
	Versions          []string            `json:"recipe_versions"`
	Digests           []string            `json:"recipe_digests"`
	ConfigDigest      string              `json:"config_digest"`
	BaseChars         int                 `json:"base_chars"`
	AppendedChars     int                 `json:"appended_chars"`
	ContextChars      int                 `json:"context_chars"`
	ContextRunes      int                 `json:"context_runes,omitempty"`
	BudgetChars       int                 `json:"budget_chars"`
	PromptDigest      string              `json:"prompt_digest"`
	Checks            []CheckView         `json:"checks"`
}

func (m RecipeMeta) JSON() []byte {
	raw, _ := json.Marshal(m)
	return raw
}

func (m RecipeMeta) marker() string {
	return fmt.Sprintf("<!-- recipe %s role=%s config=%s -->", strings.Join(m.RecipeIDs, "+"), m.Role, m.ConfigDigest)
}

// selectForProject returns go-general plus the matching project recipe. A
// generic project not present in the library receives go-general only; an
// unknown M5 project (P1..P5) missing its recipe is an error.
func (l *Library) selectForProject(project string) ([]Recipe, error) {
	general, ok := l.recipes["go-general"]
	if !ok {
		return nil, ErrInvalid
	}
	if project == "" || project == "go-general" {
		return []Recipe{general}, nil
	}
	for _, id := range l.order {
		if r := l.recipes[id]; r.Project == project {
			return []Recipe{general, r}, nil
		}
	}
	up := strings.ToUpper(project)
	if strings.HasPrefix(up, "P") && len(up) == 2 && up[1] >= '1' && up[1] <= '5' {
		return nil, fmt.Errorf("%w: no recipe for project %q", ErrMissingData, project)
	}
	return []Recipe{general}, nil
}

// ExtendPrompt appends the deterministic recipe section to an already built
// global prompt while preserving existing role instructions, requirements,
// scope and feedback. It is idempotent: applying the same recipe to an already
// extended prompt returns the prompt unchanged instead of duplicating it.
func (l *Library) ExtendPrompt(base, role, project string) (string, RecipeMeta, error) {
	if l == nil || strings.TrimSpace(base) == "" {
		return "", RecipeMeta{}, ErrMissingData
	}
	roleAllowed := false
	for _, r := range l.Schema.Roles {
		if r == role {
			roleAllowed = true
		}
	}
	if !roleAllowed {
		return "", RecipeMeta{}, fmt.Errorf("%w: unknown role %q", ErrMissingData, role)
	}
	recipes, err := l.selectForProject(project)
	if err != nil {
		return "", RecipeMeta{}, err
	}
	meta := RecipeMeta{Role: role, Project: project, ContextBudgetUnit: l.Schema.ContextBudgetUnit, BaseChars: len(base), BudgetChars: recipes[len(recipes)-1].ContextBudgetChars}
	for _, r := range recipes {
		meta.RecipeIDs = append(meta.RecipeIDs, r.ID)
		meta.Versions = append(meta.Versions, r.Version)
		meta.Digests = append(meta.Digests, r.Digest)
	}
	cfgRaw, _ := json.Marshal(struct {
		Role, Project, Baseline string
		IDs, Versions, Digests  []string
		Budget                  int
	}{role, project, l.Manifest.Baseline, meta.RecipeIDs, meta.Versions, meta.Digests, meta.BudgetChars})
	cfgSum := sha256.Sum256(cfgRaw)
	meta.ConfigDigest = hex.EncodeToString(cfgSum[:])
	meta.marker()
	// Idempotence: same recipe already present -> never duplicate.
	if strings.Contains(base, meta.marker()) {
		meta.ContextChars = len(base)
		meta.ContextRunes = utf8.RuneCountInString(base)
		meta.PromptDigest = digestString(base)
		meta.Checks = l.checksFor(recipes)
		return base, meta, nil
	}
	if strings.Contains(base, "<!-- recipe ") && strings.Contains(base, "role="+role+" config=") {
		return "", RecipeMeta{}, fmt.Errorf("%w: prompt already carries a different recipe config", ErrInvalid)
	}
	var b strings.Builder
	b.WriteString(base)
	if !strings.HasSuffix(base, "\n") {
		b.WriteString("\n")
	}
	b.WriteString(meta.marker() + "\n")
	b.WriteString("## Project recipe constraints (" + role + ", " + project + ")\n")
	for _, r := range recipes {
		var section strings.Builder
		for _, line := range r.Roles[role] {
			section.WriteString("- " + line + "\n")
		}
		for _, pub := range r.PublicRequirements {
			section.WriteString("- [" + r.ID + "] " + pub + "\n")
		}
		chunk := section.String()
		b.WriteString(chunk)
		meta.Sections = append(meta.Sections, RecipeSectionSize{Name: "recipe_" + r.ID, Provenance: "verification-recipes/" + r.Path, Bytes: len(chunk), Chars: utf8.RuneCountInString(chunk)})
	}
	meta.Checks = l.checksFor(recipes)
	var checksBlock strings.Builder
	for _, c := range meta.Checks {
		checksBlock.WriteString("- check " + c.ID + " [" + c.Kind + "]: " + c.Command + "\n")
	}
	b.WriteString(checksBlock.String())
	if checksBlock.Len() > 0 {
		meta.Sections = append(meta.Sections, RecipeSectionSize{Name: "recipe_checks", Provenance: "verification-recipes/schema.json", Bytes: checksBlock.Len(), Chars: utf8.RuneCountInString(checksBlock.String())})
	}
	out := b.String()
	meta.ContextChars = len(out)
	meta.ContextRunes = utf8.RuneCountInString(out)
	meta.AppendedChars = len(out) - len(base)
	if len(out) > meta.BudgetChars {
		return "", meta, ErrContextBudget
	}
	meta.PromptDigest = digestString(out)
	return out, meta, nil
}

func (l *Library) checksFor(recipes []Recipe) []CheckView {
	seen := map[string]bool{}
	var out []CheckView
	for _, r := range recipes {
		for _, id := range r.Checks {
			if seen[id] {
				continue
			}
			seen[id] = true
			def := l.Schema.AllowedChecks[id]
			out = append(out, CheckView{ID: id, Kind: def.Kind, Command: def.Command})
		}
	}
	return out
}

func digestString(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
