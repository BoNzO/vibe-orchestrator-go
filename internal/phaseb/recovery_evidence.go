package phaseb

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
)

// persistRecoveryEvidence keeps each host observation immutable. A failed
// journal transaction can be retried with a fresh observation and proof.
func persistRecoveryEvidence(stateRoot, kind, intentID string, raw []byte) (string, error) {
	dir := filepath.Join(stateRoot, "reconciliation")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	intentHash := sha256.Sum256([]byte(intentID))
	f, err := os.CreateTemp(dir, kind+"-"+hex.EncodeToString(intentHash[:])+"-*.json")
	if err != nil {
		return "", err
	}
	if _, err = f.Write(raw); err != nil {
		_ = f.Close()
		return "", err
	}
	if err = f.Sync(); err != nil {
		_ = f.Close()
		return "", err
	}
	if err = f.Close(); err != nil {
		return "", err
	}
	d, err := os.Open(dir)
	if err != nil {
		return "", err
	}
	if err = d.Sync(); err != nil {
		_ = d.Close()
		return "", err
	}
	if err = d.Close(); err != nil {
		return "", err
	}
	digest := sha256.Sum256(raw)
	return hex.EncodeToString(digest[:]), nil
}
