// Package configsnapshot freezes the effective configuration of an active run
// and enforces precedence, revocation and secret-safe receipts.
package configsnapshot

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
)

const SchemaVersion = 1

var (
	ErrRawSecret     = errors.New("configsnapshot: raw secret material is not allowed")
	ErrPolicyRevoked = errors.New("configsnapshot: security policy revoked")
	ErrNotOwner      = errors.New("configsnapshot: only the owner may authorize material changes")
	ErrInvalidConfig = errors.New("configsnapshot: invalid configuration")
)

// Config is the material effective configuration. CredentialRefs are safe
// references/names only, never values.
type Config struct {
	Policy           string            `json:"policy"`
	TaskPlan         string            `json:"task_plan"`
	AgentProfiles    map[string]string `json:"agent_profiles"`
	ProviderTarget   string            `json:"provider_target"`
	SandboxImage     string            `json:"sandbox_image"`
	Runtime          string            `json:"runtime"`
	Verification     string            `json:"verification"`
	ContextRules     string            `json:"context_rules"`
	BudgetRules      string            `json:"budget_rules"`
	OwnerHardLimits  map[string]string `json:"owner_hard_limits"`
	CredentialRefs   []string          `json:"credential_refs"`
	SecurityPolicies []string          `json:"security_policies"`
}

// Snapshot is an immutable versioned effective configuration.
type Snapshot struct {
	SchemaVersion int    `json:"schema_version"`
	Version       int    `json:"version"`
	Identity      string `json:"identity"`
	Config        Config `json:"config"`
}

// Defaults are lower-precedence defaults; owner hard limits and current safety
// restrictions always dominate defaults and agent/global values.
type Defaults struct {
	Policy          string
	Verification    string
	BudgetRules     string
	OwnerHardLimits map[string]string
}

func looksSecretValue(s string) bool {
	lower := strings.ToLower(s)
	if strings.Contains(lower, "raw_secret_sentinel") || strings.HasPrefix(lower, "sk-") || strings.HasPrefix(lower, "bearer ") {
		return true
	}
	return strings.Contains(lower, "api_key=") || strings.Contains(lower, "token=") || strings.Contains(lower, "secret=")
}

func containsRawSecret(c Config) bool {
	if looksSecretValue(c.Policy) || looksSecretValue(c.Verification) || looksSecretValue(c.ProviderTarget) ||
		looksSecretValue(c.SandboxImage) || looksSecretValue(c.Runtime) || looksSecretValue(c.TaskPlan) {
		return true
	}
	for _, v := range c.AgentProfiles {
		if looksSecretValue(v) {
			return true
		}
	}
	for _, v := range c.OwnerHardLimits {
		if looksSecretValue(v) {
			return true
		}
	}
	// CredentialRefs must be names/references, never key=value or key-like values.
	for _, ref := range c.CredentialRefs {
		if ref == "" || strings.ContainsAny(ref, "=: \t\n") || looksSecretValue(ref) {
			return true
		}
	}
	return false
}

// ResolvePrecedence applies defaults only where the global config leaves a
// field empty; owner hard limits and safety restrictions always win.
func ResolvePrecedence(defaults Defaults, global, owner Config) Config {
	out := global
	if out.Policy == "" {
		out.Policy = defaults.Policy
	}
	if out.Verification == "" {
		out.Verification = defaults.Verification
	}
	if out.BudgetRules == "" {
		out.BudgetRules = defaults.BudgetRules
	}
	limits := map[string]string{}
	for k, v := range defaults.OwnerHardLimits {
		limits[k] = v
	}
	for k, v := range global.OwnerHardLimits {
		limits[k] = v
	}
	for k, v := range out.OwnerHardLimits {
		limits[k] = v
	}
	for k, v := range owner.OwnerHardLimits {
		limits[k] = v
	}
	out.OwnerHardLimits = limits
	if owner.Policy != "" {
		out.Policy = owner.Policy
	}
	if owner.Verification != "" {
		out.Verification = owner.Verification
	}
	if owner.SandboxImage != "" {
		out.SandboxImage = owner.SandboxImage
	}
	if len(owner.SecurityPolicies) > 0 {
		out.SecurityPolicies = append([]string(nil), owner.SecurityPolicies...)
	}
	return out
}

func canonicalDigest(c Config) string {
	// Map fields are already canonicalised by encoding/json sorting map keys.
	body, _ := json.Marshal(c)
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// Freeze validates and freezes a versioned effective snapshot. Raw secret
// sentinels/values are refused.
func Freeze(version int, c Config) (Snapshot, error) {
	if version <= 0 {
		return Snapshot{}, fmt.Errorf("%w: version must be positive", ErrInvalidConfig)
	}
	if strings.TrimSpace(c.Policy) == "" || strings.TrimSpace(c.Verification) == "" || strings.TrimSpace(c.ProviderTarget) == "" || strings.TrimSpace(c.SandboxImage) == "" || strings.TrimSpace(c.Runtime) == "" {
		return Snapshot{}, fmt.Errorf("%w: policy, verification, provider, sandbox and runtime required", ErrInvalidConfig)
	}
	if containsRawSecret(c) {
		return Snapshot{}, ErrRawSecret
	}
	cp := c
	cp.AgentProfiles = map[string]string{}
	for k, v := range c.AgentProfiles {
		cp.AgentProfiles[k] = v
	}
	cp.OwnerHardLimits = map[string]string{}
	for k, v := range c.OwnerHardLimits {
		cp.OwnerHardLimits[k] = v
	}
	cp.CredentialRefs = append([]string(nil), c.CredentialRefs...)
	sort.Strings(cp.CredentialRefs)
	cp.SecurityPolicies = append([]string(nil), c.SecurityPolicies...)
	sort.Strings(cp.SecurityPolicies)
	return Snapshot{SchemaVersion: SchemaVersion, Version: version, Identity: canonicalDigest(cp), Config: cp}, nil
}

// ResolveActive keeps the pinned snapshot for an active run despite global
// edits. A revoked security policy blocks execution even when pinned.
func ResolveActive(pinned Snapshot, currentGlobal Config, revokedPolicies []string) (Snapshot, bool, error) {
	if pinned.SchemaVersion != SchemaVersion || pinned.Identity == "" || pinned.Identity != canonicalDigest(pinned.Config) {
		return Snapshot{}, false, fmt.Errorf("%w: corrupt snapshot", ErrInvalidConfig)
	}
	revoked := map[string]bool{}
	for _, p := range revokedPolicies {
		revoked[p] = true
	}
	for _, p := range pinned.Config.SecurityPolicies {
		if revoked[p] {
			return Snapshot{}, false, fmt.Errorf("%w: %s", ErrPolicyRevoked, p)
		}
	}
	drift := canonicalDigest(currentGlobal) != pinned.Identity
	return pinned, drift, nil
}

// AuthorizeChange creates a new linked snapshot only on owner authorization,
// returning its identity and whether prior evidence is invalidated.
func AuthorizeChange(actor string, current Snapshot, next Config) (Snapshot, bool, error) {
	if actor != "owner" {
		return Snapshot{}, false, fmt.Errorf("%w: actor %q", ErrNotOwner, actor)
	}
	nextSnap, err := Freeze(current.Version+1, next)
	if err != nil {
		return Snapshot{}, false, err
	}
	if nextSnap.Identity == current.Identity {
		return Snapshot{}, false, fmt.Errorf("%w: no material change", ErrInvalidConfig)
	}
	return nextSnap, true, nil
}

// Receipt is a secret-free projection of an active snapshot.
type Receipt struct {
	Version  int    `json:"version"`
	Identity string `json:"identity"`
	Policy   string `json:"policy"`
	Provider string `json:"provider_target"`
	Sandbox  string `json:"sandbox_image"`
	Runtime  string `json:"runtime"`
	Checks   string `json:"verification"`
}

func ReceiptOf(s Snapshot) Receipt {
	return Receipt{Version: s.Version, Identity: s.Identity, Policy: s.Config.Policy, Provider: s.Config.ProviderTarget, Sandbox: s.Config.SandboxImage, Runtime: s.Config.Runtime, Checks: s.Config.Verification}
}
