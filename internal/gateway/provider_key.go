package gateway

import (
	"errors"
	"io"
	"os"
	"path/filepath"
)

// CredentialError classes are sanitized project-wide classifications for
// provider credential loading. They never include credential content.
const (
	CredentialUnavailable = "credential_unavailable"
	CredentialInvalid     = "credential_invalid"
)

type CredentialError struct {
	Class   string
	Message string
}

func (e *CredentialError) Error() string { return e.Message }

func credentialError(class, message string) error {
	return &CredentialError{Class: class, Message: message}
}

// CredentialErrorClass returns the sanitized class of a credential error, or
// credential_invalid for an unexpected validation failure.
func CredentialErrorClass(err error) string {
	var ce *CredentialError
	if errors.As(err, &ce) {
		return ce.Class
	}
	if err != nil {
		return CredentialInvalid
	}
	return ""
}

// ValidateProviderKeyFile checks that path is a canonical, private regular
// file owned by the current account with a bounded non-empty content size.
func ValidateProviderKeyFile(path string) error {
	if path == "" || !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return credentialError(CredentialInvalid, "credential path must be absolute and clean")
	}
	info, err := os.Lstat(path)
	if err != nil {
		return credentialError(CredentialUnavailable, "credential unavailable")
	}
	if err := validatePrivateProviderKeyInfo(info); err != nil {
		return err
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil || resolved != path {
		return credentialError(CredentialInvalid, "credential must be canonical")
	}
	return nil
}

// LoadProviderKeyFile reads a validated private provider credential without
// crossing symlinks or accepting unsafe file types/permissions.
func LoadProviderKeyFile(path string) ([]byte, error) {
	if err := ValidateProviderKeyFile(path); err != nil {
		return nil, err
	}
	before, err := os.Lstat(path)
	if err != nil {
		return nil, credentialError(CredentialUnavailable, "credential unavailable")
	}
	f, err := os.OpenFile(path, os.O_RDONLY, 0)
	if err != nil {
		return nil, credentialError(CredentialUnavailable, "credential unavailable")
	}
	defer func() { _ = f.Close() }()
	after, err := f.Stat()
	if err != nil || !os.SameFile(before, after) {
		return nil, credentialError(CredentialInvalid, "credential file changed between stat and open")
	}
	if err := validatePrivateProviderKeyInfo(after); err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(io.LimitReader(f, 4097))
	if err != nil {
		return nil, credentialError(CredentialUnavailable, "credential unavailable")
	}
	if len(raw) > 4096 {
		return nil, credentialError(CredentialInvalid, "credential must be 1..4096 bytes")
	}
	for len(raw) > 0 && (raw[len(raw)-1] == '\n' || raw[len(raw)-1] == '\r') {
		raw = raw[:len(raw)-1]
	}
	if len(raw) == 0 {
		return nil, credentialError(CredentialInvalid, "credential is empty")
	}
	for _, b := range raw {
		if b < '!' || b > '~' {
			return nil, credentialError(CredentialInvalid, "credential cannot be encoded as an HTTP bearer")
		}
	}
	return raw, nil
}

func validatePrivateProviderKeyInfo(info os.FileInfo) error {
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm()&0o077 != 0 || info.Mode().Perm()&0o111 != 0 || info.Mode().Perm()&0o400 == 0 {
		return credentialError(CredentialInvalid, "credential must be a private regular file")
	}
	if info.Size() < 1 || info.Size() > 4096 {
		return credentialError(CredentialInvalid, "credential must be 1..4096 bytes")
	}
	if !providerKeyOwnedByCurrentUser(info) {
		return credentialError(CredentialInvalid, "credential must be owned by the current account")
	}
	return nil
}
