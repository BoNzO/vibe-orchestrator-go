package runtimeauthority

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type continuityEntry struct {
	DB      string `json:"db"`
	Dev     uint64 `json:"dev,omitempty"`
	Ino     uint64 `json:"ino,omitempty"`
	Status  string `json:"status"`
	Token   string `json:"token,omitempty"`
	Updated string `json:"updated"`
}

type continuityFile struct {
	Version int               `json:"version"`
	Domains []continuityEntry `json:"domains"`
}

func fileSHA256(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// checkContinuity validates the existing account registry with the same
// authoritative schema and identity rules used by the CLI: version, absolute
// clean DB paths, known states, bounded tokens, unique identities, safe file
// permissions. An active entry is accepted only when it is the current journal
// identity with the expected ownership token. Any unresolved entry, or any other
// active owner, blocks. Missing, corrupt or unsafe files fail closed. This
// function never writes the registry.
func checkContinuity(path, journal, ownershipToken string) error {
	if path == "" {
		return fmt.Errorf("%w: continuity path unavailable", ErrUnauthorized)
	}
	info, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("%w: continuity unavailable", ErrUnauthorized)
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm()&0077 != 0 || info.Size() > 64<<10 {
		return fmt.Errorf("%w: unsafe continuity file", ErrCorrupt)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var doc continuityFile
	if err := json.Unmarshal(raw, &doc); err != nil {
		return fmt.Errorf("%w: corrupt continuity: %v", ErrCorrupt, err)
	}
	if doc.Version != 1 {
		return fmt.Errorf("%w: unsupported continuity version", ErrCorrupt)
	}
	seen := map[string]bool{}
	for _, e := range doc.Domains {
		if e.DB == "" || !filepath.IsAbs(e.DB) || filepath.Clean(e.DB) != e.DB || strings.ContainsRune(e.DB, 0) {
			return fmt.Errorf("%w: invalid continuity journal path", ErrCorrupt)
		}
		if e.Status != "active" && e.Status != "unresolved" && e.Status != "clean" {
			return fmt.Errorf("%w: unknown continuity state %q", ErrCorrupt, e.Status)
		}
		if len(e.Token) > 64 || strings.ContainsAny(e.Token, "\x00\r\n") {
			return fmt.Errorf("%w: invalid continuity token", ErrCorrupt)
		}
		key := fmt.Sprintf("%s|%d|%d", e.DB, e.Dev, e.Ino)
		if seen[key] {
			return fmt.Errorf("%w: duplicate continuity entry", ErrCorrupt)
		}
		seen[key] = true
		if e.Status == "unresolved" {
			return ErrContained
		}
		if e.Status == "active" {
			if journal == "" || e.DB != journal || e.Token == "" || e.Token != ownershipToken {
				return ErrContained
			}
		}
	}
	return nil
}
