// Package recipe loads versioned, checksummed verification recipes and
// composes deterministic role prompts. Recipes never widen permissions: they
// only reference approved host check identifiers from schema.json.
package recipe

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	verificationrecipes "github.com/BoNzO/vibe-boilerplate-go/verification-recipes"
)

var (
	ErrInvalid       = errors.New("recipe: invalid recipe data")
	ErrDigest        = errors.New("recipe: digest mismatch")
	ErrBaseline      = errors.New("recipe: incompatible baseline")
	ErrUnknownCheck  = errors.New("recipe: unknown or disallowed check")
	ErrMissingData   = errors.New("recipe: mandatory composition data missing")
	ErrContextBudget = errors.New("recipe: mandatory prompt exceeds context budget")
)

type CheckDef struct {
	Kind    string `json:"kind"`
	Command string `json:"command"`
}

const ContextBudgetUnitUTF8Bytes = "utf8_bytes"

type Schema struct {
	SchemaVersion         int                 `json:"schema_version"`
	ContextBudgetUnit     string              `json:"context_budget_unit"`
	BaselineCurrent       string              `json:"baseline_current"`
	BaselineCompatible    []string            `json:"baseline_compatible"`
	Roles                 []string            `json:"roles"`
	MaxContextBudgetChars int                 `json:"max_context_budget_chars"`
	AllowedChecks         map[string]CheckDef `json:"allowed_checks"`
}

type ManifestEntry struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	Project string `json:"project"`
	Path    string `json:"path"`
	SHA256  string `json:"sha256"`
}

type Manifest struct {
	SchemaVersion int             `json:"schema_version"`
	Baseline      string          `json:"baseline"`
	Recipes       []ManifestEntry `json:"recipes"`
}

type Scope struct {
	Task []string `json:"task"`
	Run  []string `json:"run"`
}

type Recipe struct {
	ID                 string              `json:"id"`
	ContextBudgetUnit  string              `json:"context_budget_unit"`
	Version            string              `json:"version"`
	Project            string              `json:"project"`
	Baseline           string              `json:"baseline"`
	PublicRequirements []string            `json:"public_requirements"`
	Roles              map[string][]string `json:"roles"`
	Checks             []string            `json:"checks"`
	Scope              Scope               `json:"scope"`
	ContextBudgetChars int                 `json:"context_budget_chars"`
	Digest             string              `json:"-"`
	Path               string              `json:"-"`
}

type Library struct {
	Root     string
	Schema   Schema
	Manifest Manifest
	recipes  map[string]Recipe
	order    []string
}

func fileDigest(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func readStrictFS(fsys fs.FS, name string, v any) ([]byte, error) {
	raw, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, err
	}
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalid, err)
	}
	return raw, nil
}

func safeRelativePath(p string) bool {
	if p == "" || filepath.IsAbs(p) || filepath.Clean(p) != p || strings.HasPrefix(p, "..") {
		return false
	}
	parts := strings.Split(filepath.ToSlash(p), "/")
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
}

// Load validates schema, manifest, baseline compatibility, hashes, role
// sections and approved checks before exposing any recipe.
func Load(root string) (*Library, error) {
	if root == "" {
		return nil, ErrInvalid
	}
	lib, err := loadFS(os.DirFS(root), ".")
	if lib != nil {
		lib.Root = root
	}
	return lib, err
}

// Default loads the embedded, checksum-verified recipe library. Productive
// prompt composition uses this sealed copy, so working directory or a tampered
// external file cannot silently change prompts.
func Default() (*Library, error) {
	return loadFS(verificationrecipes.FS, ".")
}

func loadFS(fsys fs.FS, base string) (*Library, error) {
	var schema Schema
	if _, err := readStrictFS(fsys, filepath.ToSlash(filepath.Join(base, "schema.json")), &schema); err != nil {
		return nil, fmt.Errorf("%w: schema: %v", ErrInvalid, err)
	}
	if schema.SchemaVersion != 1 || schema.ContextBudgetUnit != ContextBudgetUnitUTF8Bytes || schema.BaselineCurrent == "" || schema.MaxContextBudgetChars <= 0 || len(schema.Roles) == 0 || len(schema.AllowedChecks) == 0 {
		return nil, ErrInvalid
	}
	for id, c := range schema.AllowedChecks {
		if id == "" || c.Command == "" || (c.Kind != "snapshot" && c.Kind != "run_only") {
			return nil, ErrInvalid
		}
		if strings.ContainsAny(c.Command, ";|&`$\n\r>\"'") {
			return nil, ErrUnknownCheck
		}
	}
	var manifest Manifest
	if _, err := readStrictFS(fsys, filepath.ToSlash(filepath.Join(base, "manifest.json")), &manifest); err != nil {
		return nil, fmt.Errorf("%w: manifest: %v", ErrInvalid, err)
	}
	if manifest.SchemaVersion != 1 || manifest.Baseline == "" || len(manifest.Recipes) == 0 {
		return nil, ErrInvalid
	}
	if !compatibleBaseline(schema, manifest.Baseline) {
		return nil, ErrBaseline
	}
	allowedRoles := map[string]bool{}
	for _, r := range schema.Roles {
		allowedRoles[r] = true
	}
	lib := &Library{Root: base, Schema: schema, Manifest: manifest, recipes: map[string]Recipe{}}
	for _, entry := range manifest.Recipes {
		if entry.ID == "" || entry.Version == "" || entry.Project == "" || !safeRelativePath(entry.Path) || len(entry.SHA256) != 64 {
			return nil, ErrInvalid
		}
		if _, dup := lib.recipes[entry.ID]; dup {
			return nil, ErrInvalid
		}
		path := filepath.ToSlash(filepath.Join(base, entry.Path))
		var r Recipe
		raw, err := readStrictFS(fsys, path, &r)
		if err != nil {
			return nil, fmt.Errorf("%w: recipe %s: %v", ErrInvalid, entry.ID, err)
		}
		digest := fileDigest(raw)
		if digest != entry.SHA256 {
			return nil, ErrDigest
		}
		if r.ID != entry.ID || r.Version != entry.Version || r.Project != entry.Project || r.Baseline != manifest.Baseline {
			return nil, ErrInvalid
		}
		if !compatibleBaseline(schema, r.Baseline) {
			return nil, ErrBaseline
		}
		if len(r.PublicRequirements) == 0 || len(r.Roles) == 0 || len(r.Checks) == 0 || r.ContextBudgetUnit != schema.ContextBudgetUnit || r.ContextBudgetChars <= 0 || r.ContextBudgetChars > schema.MaxContextBudgetChars || len(r.Scope.Task) == 0 {
			return nil, ErrInvalid
		}
		for role, lines := range r.Roles {
			if !allowedRoles[role] || len(lines) == 0 {
				return nil, ErrInvalid
			}
			for _, line := range lines {
				if strings.TrimSpace(line) == "" {
					return nil, ErrInvalid
				}
			}
		}
		for _, check := range r.Checks {
			if _, ok := schema.AllowedChecks[check]; !ok {
				return nil, ErrUnknownCheck
			}
		}
		r.Digest = digest
		r.Path = entry.Path
		lib.recipes[r.ID] = r
		lib.order = append(lib.order, r.ID)
	}
	if _, ok := lib.recipes["go-general"]; !ok {
		return nil, ErrInvalid
	}
	sort.Strings(lib.order)
	return lib, nil
}

func compatibleBaseline(schema Schema, baseline string) bool {
	if baseline == schema.BaselineCurrent {
		return true
	}
	for _, b := range schema.BaselineCompatible {
		if b == baseline {
			return true
		}
	}
	return false
}

// Recipe returns a loaded recipe by id.
func (l *Library) Recipe(id string) (Recipe, bool) {
	if l == nil {
		return Recipe{}, false
	}
	r, ok := l.recipes[id]
	return r, ok
}

// IDs returns loaded recipe ids in stable order.
func (l *Library) IDs() []string {
	if l == nil {
		return nil
	}
	return append([]string(nil), l.order...)
}

// RecipeForProject selects the general recipe plus the project recipe.
func (l *Library) RecipeForProject(project string) ([]Recipe, error) {
	if l == nil || project == "" {
		return nil, ErrMissingData
	}
	general, ok := l.recipes["go-general"]
	if !ok {
		return nil, ErrInvalid
	}
	if project == "go-general" {
		return []Recipe{general}, nil
	}
	for _, id := range l.order {
		if r := l.recipes[id]; r.Project == project {
			return []Recipe{general, r}, nil
		}
	}
	return nil, fmt.Errorf("%w: no recipe for project %q", ErrMissingData, project)
}

type Request struct {
	Role              string
	Project           string
	GlobalContract    string
	Requirements      []string
	Scope             []string
	Feedback          []string
	AvailableMaterial []string
	DeliveredMaterial []string
}

type Composition struct {
	Role               string      `json:"role"`
	Project            string      `json:"project"`
	Baseline           string      `json:"baseline"`
	RecipeIDs          []string    `json:"recipe_ids"`
	RecipeVersions     []string    `json:"recipe_versions"`
	RecipeDigests      []string    `json:"recipe_digests"`
	ConfigDigest       string      `json:"config_digest"`
	Prompt             string      `json:"prompt"`
	PromptDigest       string      `json:"prompt_digest"`
	Requirements       []string    `json:"requirements_provided"`
	ScopeProvided      []string    `json:"scope_provided"`
	FeedbackIncluded   int         `json:"feedback_included"`
	FeedbackTruncated  int         `json:"feedback_truncated"`
	ContextChars       int         `json:"context_chars"`
	ContextBudgetChars int         `json:"context_budget_chars"`
	Truncations        []string    `json:"truncations"`
	Checks             []CheckView `json:"checks"`
	AvailableMaterial  []string    `json:"available_material"`
	DeliveredMaterial  []string    `json:"delivered_material"`
}

type CheckView struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Command string `json:"command"`
}

// Trace returns the deterministic composition trace JSON without the prompt
// body, suitable for logs/audit.
func (c Composition) Trace() []byte {
	type trace struct {
		Role               string      `json:"role"`
		Project            string      `json:"project"`
		Baseline           string      `json:"baseline"`
		RecipeIDs          []string    `json:"recipe_ids"`
		RecipeVersions     []string    `json:"recipe_versions"`
		RecipeDigests      []string    `json:"recipe_digests"`
		ConfigDigest       string      `json:"config_digest"`
		PromptDigest       string      `json:"prompt_digest"`
		Requirements       []string    `json:"requirements_provided"`
		ScopeProvided      []string    `json:"scope_provided"`
		FeedbackIncluded   int         `json:"feedback_included"`
		FeedbackTruncated  int         `json:"feedback_truncated"`
		ContextChars       int         `json:"context_chars"`
		ContextBudgetChars int         `json:"context_budget_chars"`
		Truncations        []string    `json:"truncations"`
		Checks             []CheckView `json:"checks"`
		AvailableMaterial  []string    `json:"available_material"`
		DeliveredMaterial  []string    `json:"delivered_material"`
	}
	raw, _ := json.Marshal(trace{c.Role, c.Project, c.Baseline, c.RecipeIDs, c.RecipeVersions, c.RecipeDigests, c.ConfigDigest, c.PromptDigest, c.Requirements, c.ScopeProvided, c.FeedbackIncluded, c.FeedbackTruncated, c.ContextChars, c.ContextBudgetChars, c.Truncations, c.Checks, c.AvailableMaterial, c.DeliveredMaterial})
	return raw
}

// Compose builds the stable prompt order: global contract, role
// instructions, mapped requirements, pertinent recipe context, scope, verified
// feedback. Mandatory data is never truncated; optional feedback is bounded
// and every truncation is recorded.
func (l *Library) Compose(req Request) (Composition, error) {
	if l == nil || strings.TrimSpace(req.GlobalContract) == "" || len(req.Requirements) == 0 {
		return Composition{}, ErrMissingData
	}
	roleAllowed := false
	for _, r := range l.Schema.Roles {
		if r == req.Role {
			roleAllowed = true
		}
	}
	if !roleAllowed {
		return Composition{}, fmt.Errorf("%w: unknown role %q", ErrMissingData, req.Role)
	}
	if (req.Role == "developer" || req.Role == "reviewer") && len(req.Scope) == 0 {
		return Composition{}, ErrMissingData
	}
	recipes, err := l.RecipeForProject(req.Project)
	if err != nil {
		return Composition{}, err
	}
	var b strings.Builder
	write := func(line string) {
		b.WriteString(strings.TrimRight(line, "\n"))
		b.WriteString("\n")
	}
	write(req.GlobalContract)
	write("")
	write("## Role instructions (" + req.Role + ")")
	write("You are the " + req.Role + " for project " + req.Project + ".")
	for _, r := range recipes {
		for _, line := range r.Roles[req.Role] {
			write("- " + line)
		}
	}
	write("")
	write("## Mapped requirements (authoritative)")
	for _, reqItem := range req.Requirements {
		write("- " + reqItem)
	}
	write("")
	comp := Composition{
		Role: req.Role, Project: req.Project, Baseline: l.Manifest.Baseline,
		Requirements:      append([]string{}, req.Requirements...),
		ScopeProvided:     append([]string{}, req.Scope...),
		AvailableMaterial: append([]string{}, req.AvailableMaterial...),
		DeliveredMaterial: append([]string{}, req.DeliveredMaterial...),
		Truncations:       []string{},
	}
	for _, r := range recipes {
		comp.RecipeIDs = append(comp.RecipeIDs, r.ID)
		comp.RecipeVersions = append(comp.RecipeVersions, r.Version)
		comp.RecipeDigests = append(comp.RecipeDigests, r.Digest)
	}
	configRaw, _ := json.Marshal(struct {
		Role, Project, Baseline string
		IDs, Versions, Digests  []string
		Budget                  int
	}{req.Role, req.Project, l.Manifest.Baseline, comp.RecipeIDs, comp.RecipeVersions, comp.RecipeDigests, recipes[len(recipes)-1].ContextBudgetChars})
	comp.ConfigDigest = fileDigest(configRaw)
	write("## Pertinent recipe constraints")
	for _, r := range recipes {
		for _, pub := range r.PublicRequirements {
			write("- [" + r.ID + "] " + pub)
		}
	}
	write("")
	write("## Scope")
	for _, s := range req.Scope {
		write("- " + s)
	}
	if len(req.Scope) == 0 {
		write("- no explicit scope beyond task contract")
	}
	write("")
	write("## Approved checks (host executes run-only checks)")
	seen := map[string]bool{}
	for _, r := range recipes {
		for _, check := range r.Checks {
			if seen[check] {
				continue
			}
			seen[check] = true
			def := l.Schema.AllowedChecks[check]
			view := CheckView{ID: check, Kind: def.Kind, Command: def.Command}
			comp.Checks = append(comp.Checks, view)
			write("- " + view.ID + " [" + view.Kind + "]: " + view.Command)
		}
	}
	mandatory := b.String()
	budget := recipes[len(recipes)-1].ContextBudgetChars
	if len(mandatory) > budget {
		return Composition{}, ErrContextBudget
	}
	if len(req.Feedback) > 0 {
		write("## Verified feedback (bounded)")
		for i, fb := range req.Feedback {
			line := "- " + fb + "\n"
			if len(b.String())+len(line) > budget {
				comp.FeedbackTruncated = len(req.Feedback) - i
				comp.Truncations = append(comp.Truncations, fmt.Sprintf("feedback:truncated:%d", comp.FeedbackTruncated))
				break
			}
			b.WriteString(line)
			comp.FeedbackIncluded++
		}
	}
	comp.Prompt = b.String()
	comp.PromptDigest = fileDigest([]byte(comp.Prompt))
	comp.ContextChars = len(comp.Prompt)
	comp.ContextBudgetChars = budget
	return comp, nil
}
