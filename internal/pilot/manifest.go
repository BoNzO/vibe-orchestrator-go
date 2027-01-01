// Package pilot implements the offline operations of the private mono-host
// personal-v1 pilot: bundle packaging and installation, reproducible run
// setup, local preflight, verified backup/restore and rollback.
package pilot

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const manifestFormat = 1

var releaseVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+([+-][A-Za-z0-9.-]+)*$`)
var releaseCommit = regexp.MustCompile(`^[a-f0-9]{40}$`)

func validBundlePath(path string) bool {
	return fs.ValidPath(path) && path != "." && !strings.ContainsAny(path, `\:`)
}

func ReadPublicKey(path string) (ed25519.PublicKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	key, err := hex.DecodeString(strings.TrimSpace(string(data)))
	if err != nil || len(key) != ed25519.PublicKeySize {
		return nil, errors.New("pilot: invalid trusted public key file")
	}
	return ed25519.PublicKey(key), nil
}

// FileEntry records one file shipped in a bundle.
type FileEntry struct {
	Path     string `json:"path"`
	SHA256   string `json:"sha256"`
	Size     int64  `json:"size"`
	Platform string `json:"platform"`
	Kind     string `json:"kind"`
}

// Manifest describes a pilot bundle. It is signed with Ed25519 over its
// canonical JSON (all fields except Signature and PublicKey).
type Manifest struct {
	Format        int               `json:"format"`
	Version       string            `json:"version"`
	Commit        string            `json:"commit"`
	SchemaVersion int               `json:"schema_version"`
	Platforms     map[string]string `json:"platforms"`
	ToolVersions  map[string]string `json:"tool_versions"`
	Images        map[string]string `json:"images"`
	ImageIDs      map[string]string `json:"image_ids"`
	Files         []FileEntry       `json:"files"`
	Signature     string            `json:"signature,omitempty"`
	PublicKey     string            `json:"public_key,omitempty"`
}

func (m Manifest) validateRuntime() error {
	for _, role := range []string{"developer", "verifier"} {
		if _, err := DigestImageReference(m.Images[role]); err != nil || !imageDigestPattern.MatchString(m.ImageIDs[role]) {
			return fmt.Errorf("pilot: %s requires a registry digest and a runtime image ID", role)
		}
	}
	if len(m.Images) != 2 || len(m.ImageIDs) != 2 {
		return errors.New("pilot: unexpected image role")
	}
	return nil
}

func (m Manifest) canonical() ([]byte, error) {
	c := m
	c.Signature, c.PublicKey = "", ""
	return json.Marshal(c)
}

// BuildBundle walks dir, hashes every regular file, builds the manifest and
// signs it with key. It writes manifest.json next to the files and returns
// the manifest.
func BuildBundle(dir string, m Manifest, key ed25519.PrivateKey) (Manifest, error) {
	if len(key) != ed25519.PrivateKeySize {
		return Manifest{}, errors.New("pilot: signing key must be ed25519")
	}
	if !releaseVersion.MatchString(m.Version) || !releaseCommit.MatchString(m.Commit) || m.SchemaVersion < 1 {
		return Manifest{}, errors.New("pilot: version and commit are required")
	}
	if err := m.validateRuntime(); err != nil {
		return Manifest{}, err
	}
	m.Format = manifestFormat
	m.Signature, m.PublicKey = "", ""
	var files []FileEntry
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		if rel == "manifest.json" || filepath.ToSlash(rel) == "manifest.json" {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("pilot: refusing non-regular file %s", rel)
		}
		sum, err := fileSHA256(path)
		if err != nil {
			return err
		}
		kind, platform := classify(rel)
		files = append(files, FileEntry{Path: filepath.ToSlash(rel), SHA256: sum, Size: info.Size(), Kind: kind, Platform: platform})
		return nil
	})
	if err != nil {
		return Manifest{}, err
	}
	if len(files) == 0 {
		return Manifest{}, errors.New("pilot: bundle is empty")
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	m.Files = files
	canonical, err := m.canonical()
	if err != nil {
		return Manifest{}, err
	}
	m.PublicKey = hex.EncodeToString(key.Public().(ed25519.PublicKey))
	m.Signature = hex.EncodeToString(ed25519.Sign(key, canonical))
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return Manifest{}, err
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), append(raw, '\n'), 0o600); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

func classify(rel string) (kind, platform string) {
	rel = filepath.ToSlash(rel)
	switch {
	case rel == "bin/vibe" || rel == "bin/vibe-pilot":
		return "host-binary", "darwin/arm64"
	case rel == "bin/m5-init-authority":
		return "host-binary", "darwin/arm64"
	case rel == "bin/vibe-phaseb":
		return "guest-controller", "linux/arm64"
	case rel == "bin/vibe-m2-relay":
		return "guest-relay", "linux/arm64"
	case strings.HasPrefix(rel, "schema/"):
		return "schema", "any"
	case strings.HasPrefix(rel, "templates/"):
		return "template", "any"
	case rel == "RUNBOOK.md":
		return "runbook", "any"
	default:
		return "other", "any"
	}
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// VerifyBundle verifies the signature and every file digest in dir.
func VerifyBundle(dir string, trusted ed25519.PublicKey) (Manifest, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return Manifest{}, fmt.Errorf("pilot: manifest: %w", err)
	}
	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return Manifest{}, fmt.Errorf("pilot: invalid manifest: %w", err)
	}
	if m.Format != manifestFormat || !releaseVersion.MatchString(m.Version) || !releaseCommit.MatchString(m.Commit) || m.SchemaVersion < 1 {
		return Manifest{}, errors.New("pilot: malformed manifest")
	}
	pub, err := hex.DecodeString(m.PublicKey)
	if err != nil || len(trusted) != ed25519.PublicKeySize || !bytes.Equal(pub, trusted) {
		return Manifest{}, errors.New("pilot: manifest issuer does not match the pinned public key")
	}
	sig, err := hex.DecodeString(m.Signature)
	if err != nil || len(sig) != ed25519.SignatureSize {
		return Manifest{}, errors.New("pilot: invalid manifest signature")
	}
	canonical, err := m.canonical()
	if err != nil {
		return Manifest{}, err
	}
	if !ed25519.Verify(ed25519.PublicKey(pub), canonical, sig) {
		return Manifest{}, errors.New("pilot: manifest signature mismatch")
	}
	if err := m.validateRuntime(); err != nil {
		return Manifest{}, err
	}
	entries := make(map[string]FileEntry, len(m.Files))
	for _, f := range m.Files {
		if !validBundlePath(f.Path) || entries[f.Path].Path != "" || f.Path == "manifest.json" {
			return Manifest{}, fmt.Errorf("pilot: unsafe or duplicate bundle path %q", f.Path)
		}
		entries[f.Path] = f
	}
	for _, required := range []string{"bin/vibe", "bin/vibe-pilot", "bin/m5-init-authority", "bin/vibe-phaseb", "bin/vibe-m2-relay", "schema/plan.schema.json", "schema/review.schema.json", "templates/vibe.yaml", "RUNBOOK.md"} {
		if _, ok := entries[required]; !ok {
			return Manifest{}, fmt.Errorf("pilot: bundle missing required file %s", required)
		}
	}
	err = filepath.WalkDir(dir, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() {
			return walkErr
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil || !info.Mode().IsRegular() {
			return fmt.Errorf("pilot: non-regular bundle file: %s", rel)
		}
		if rel == "manifest.json" {
			return nil
		}
		f, listed := entries[filepath.ToSlash(rel)]
		sum, err := fileSHA256(path)
		kind, platform := classify(rel)
		if !listed || err != nil || sum != f.SHA256 || info.Size() != f.Size || f.Kind != kind || f.Platform != platform {
			return fmt.Errorf("pilot: bundle file digest mismatch or unexpected file: %s", rel)
		}
		delete(entries, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return Manifest{}, err
	}
	if len(entries) != 0 {
		return Manifest{}, errors.New("pilot: bundle file missing")
	}
	return m, nil
}

// Install verifies a bundle and copies it into a versioned directory under
// prefix. Binaries live in <version>/bin; state is never placed inside the
// installation directory. An existing destination is refused.
func Install(bundleDir, prefix string, trusted ed25519.PublicKey) (string, Manifest, error) {
	m, err := VerifyBundle(bundleDir, trusted)
	if err != nil {
		return "", Manifest{}, err
	}
	if !filepath.IsAbs(prefix) || filepath.Clean(prefix) != prefix {
		return "", Manifest{}, errors.New("pilot: install prefix must be absolute and clean")
	}
	commit := m.Commit
	if len(commit) > 12 {
		commit = commit[:12]
	}
	dest := filepath.Join(prefix, "versions", m.Version+"-"+commit)
	if _, err := os.Lstat(dest); err == nil {
		return "", Manifest{}, fmt.Errorf("pilot: version already installed: %s", dest)
	} else if !os.IsNotExist(err) {
		return "", Manifest{}, err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		return "", Manifest{}, err
	}
	if err := os.Mkdir(dest, 0o700); err != nil {
		return "", Manifest{}, err
	}
	installed := false
	defer func() {
		if !installed {
			_ = os.RemoveAll(dest)
		}
	}()
	for _, f := range m.Files {
		src := filepath.Join(bundleDir, filepath.FromSlash(f.Path))
		dst := filepath.Join(dest, filepath.FromSlash(f.Path))
		if err := copyPrivate(src, dst, f.Kind == "host-binary" || f.Kind == "guest-controller" || f.Kind == "guest-relay"); err != nil {
			return "", Manifest{}, err
		}
	}
	raw, err := os.ReadFile(filepath.Join(bundleDir, "manifest.json"))
	if err != nil {
		return "", Manifest{}, err
	}
	if err := os.WriteFile(filepath.Join(dest, "manifest.json"), raw, 0o600); err != nil {
		return "", Manifest{}, err
	}
	if _, err := VerifyBundle(dest, trusted); err != nil {
		return "", Manifest{}, err
	}
	installed = true
	return dest, m, nil
}

func copyPrivate(src, dst string, executable bool) error {
	if info, err := os.Lstat(src); err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("pilot: expected a regular source file: %s", src)
	}
	mode := os.FileMode(0o600)
	if executable {
		mode = 0o700
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Chmod(dst, mode)
}
