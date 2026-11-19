package opencode

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"

	"github.com/BoNzO/vibe-boilerplate-go/internal/fsx"
)

// WritePromptFile stores an agent prompt under dir with restrictive
// permissions and returns its path plus SHA-256 hex. Prompts travel as
// files (not argv) so long plans never hit OS argument limits, and the
// hash is persisted for audit.
func WritePromptFile(dir, name string, content []byte) (string, string, error) {
	contained, err := fsx.Contain(dir, name)
	if err != nil {
		return "", "", err
	}
	if err := fsx.WriteFileAtomic(contained, content, 0o600); err != nil {
		return "", "", err
	}
	sum := sha256.Sum256(bytes.TrimSpace(content))
	return contained, hex.EncodeToString(sum[:]), nil
}
