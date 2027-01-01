// Package capability maintains the minimal versioned execution capability
// inventory with provenance and explicit unknown state.
package capability

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
)

const SchemaVersion = 1

var (
	ErrRequiredCapability = errors.New("capability: required capability unavailable or unknown")
	ErrUnsupported        = errors.New("capability: capability unsupported")
)

// Names of the minimal relevant capability set.
const (
	StructuredOutput  = "structured_output"
	UsageReporting    = "usage"
	Cancellation      = "cancellation"
	ContextSize       = "context_size"
	ToolMediation     = "tool_mediation"
	RoleFilesystem    = "role_filesystem"
	IsolationControls = "isolation_controls"
)

var knownCapabilities = map[string]bool{
	StructuredOutput: true, UsageReporting: true, Cancellation: true, ContextSize: true,
	ToolMediation: true, RoleFilesystem: true, IsolationControls: true,
}

// Status is the established state of one capability.
type Status string

const (
	Supported   Status = "SUPPORTED"
	Unsupported Status = "UNSUPPORTED"
	Unknown     Status = "UNKNOWN"
)

// Provenance distinguishes declarations from tested or observed evidence.
type Provenance string

const (
	Declared Provenance = "declared"
	Tested   Provenance = "tested"
	Observed Provenance = "observed"
)

// Key identifies one configured OpenCode version/profile, gateway/provider
// target and sandbox environment. Any material field change requires re-probe.
type Key struct {
	OpenCodeVersion string `json:"opencode_version"`
	Profile         string `json:"profile"`
	GatewayTarget   string `json:"gateway_target"`
	SandboxEnv      string `json:"sandbox_env"`
	ConfigDigest    string `json:"config_digest"`
}

// Entry is one capability record with provenance, version and limitations.
type Entry struct {
	Capability  string     `json:"capability"`
	Status      Status     `json:"status"`
	Provenance  Provenance `json:"provenance"`
	Version     string     `json:"version"`
	Limitations []string   `json:"limitations,omitempty"`
}

// Requirement asks for a capability as required or optional.
type Requirement struct {
	Capability string `json:"capability"`
	Required   bool   `json:"required"`
}

// Registry is a versioned inventory keyed by Key.
type Registry struct {
	SchemaVersion int                         `json:"schema_version"`
	Version       int                         `json:"version"`
	Entries       map[string]map[string]Entry `json:"entries"`
}

func keyID(k Key) string {
	body, _ := json.Marshal(k)
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// New creates an empty versioned registry.
func New(version int) (*Registry, error) {
	if version <= 0 {
		return nil, errors.New("capability: positive registry version required")
	}
	return &Registry{SchemaVersion: SchemaVersion, Version: version, Entries: map[string]map[string]Entry{}}, nil
}

// Record stores one entry for one key. Unknown capability names are refused.
func (r *Registry) Record(key Key, entry Entry) error {
	if r == nil || r.SchemaVersion != SchemaVersion || r.Version <= 0 {
		return errors.New("capability: invalid registry")
	}
	if !knownCapabilities[entry.Capability] {
		return fmt.Errorf("capability: unknown capability %q", entry.Capability)
	}
	if key.OpenCodeVersion == "" || key.Profile == "" || key.GatewayTarget == "" || key.SandboxEnv == "" || key.ConfigDigest == "" {
		return errors.New("capability: incomplete registry key")
	}
	if entry.Status != Supported && entry.Status != Unsupported && entry.Status != Unknown {
		return fmt.Errorf("capability: invalid status %q", entry.Status)
	}
	if entry.Provenance != Declared && entry.Provenance != Tested && entry.Provenance != Observed {
		return fmt.Errorf("capability: invalid provenance %q", entry.Provenance)
	}
	if entry.Version == "" {
		return errors.New("capability: entry version required")
	}
	if r.Entries == nil {
		r.Entries = map[string]map[string]Entry{}
	}
	id := keyID(key)
	if r.Entries[id] == nil {
		r.Entries[id] = map[string]Entry{}
	}
	cp := entry
	cp.Limitations = append([]string(nil), entry.Limitations...)
	r.Entries[id][entry.Capability] = cp
	return nil
}

// Evaluation reports resolved statuses and whether execution is allowed.
type Evaluation struct {
	Allowed     bool     `json:"allowed"`
	Denied      []string `json:"denied,omitempty"`
	Disabled    []string `json:"disabled,omitempty"`
	Unknown     []string `json:"unknown,omitempty"`
	Limitations []string `json:"limitations,omitempty"`
}

// Evaluate applies required/optional semantics. Required capabilities fail
// closed when unknown, unsupported, or when isolation control is only
// declared (provider declarations are not proof of sandbox enforcement).
// Optional unavailable features remain disabled and reported.
func (r *Registry) Evaluate(key Key, reqs []Requirement) Evaluation {
	out := Evaluation{Allowed: true}
	id := keyID(key)
	entries := r.Entries[id]
	for _, req := range reqs {
		entry, ok := entries[req.Capability]
		established := ok && entry.Status == Supported && entry.Provenance != Declared
		if req.Capability == IsolationControls && ok && entry.Status == Supported && entry.Provenance == Declared {
			established = false
		}
		if !established {
			reason := req.Capability
			if !ok || entry.Status == Unknown {
				out.Unknown = append(out.Unknown, req.Capability)
				reason += ":UNKNOWN"
			} else if entry.Status == Unsupported {
				reason += ":UNSUPPORTED"
			} else {
				reason += ":DECLARED_ONLY"
			}
			if req.Required {
				out.Allowed = false
				out.Denied = append(out.Denied, reason)
			} else {
				out.Disabled = append(out.Disabled, reason)
			}
			continue
		}
		out.Limitations = append(out.Limitations, entry.Limitations...)
	}
	out.Denied = uniqueSorted(out.Denied)
	out.Disabled = uniqueSorted(out.Disabled)
	out.Unknown = uniqueSorted(out.Unknown)
	out.Limitations = uniqueSorted(out.Limitations)
	return out
}

// NeedsReprobe reports whether a material configuration change requires
// re-probing the inventory.
func NeedsReprobe(oldKey, newKey Key) bool {
	return oldKey != newKey
}

// VersionedCopy returns a new registry version carrying existing entries for
// re-probe; changed keys have no inherited capability entries.
func (r *Registry) VersionedCopy(nextVersion int, oldKey, newKey Key) (*Registry, error) {
	if nextVersion <= r.Version {
		return nil, errors.New("capability: registry version must increase")
	}
	next, err := New(nextVersion)
	if err != nil {
		return nil, err
	}
	oldID, newID := keyID(oldKey), keyID(newKey)
	for id, caps := range r.Entries {
		if id == oldID && id != newID {
			continue
		}
		next.Entries[id] = map[string]Entry{}
		for name, e := range caps {
			next.Entries[id][name] = e
		}
	}
	return next, nil
}

// RecordedKeys returns sorted keys recorded in the registry (for audit).
func (r *Registry) RecordedKeys() []string {
	keys := make([]string, 0, len(r.Entries))
	for id := range r.Entries {
		keys = append(keys, id)
	}
	sort.Strings(keys)
	return keys
}

func uniqueSorted(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	sort.Strings(in)
	out := in[:0]
	for _, s := range in {
		if len(out) == 0 || out[len(out)-1] != s {
			out = append(out, s)
		}
	}
	return out
}
