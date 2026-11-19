// Package ids mints prefixed unique identifiers for runs, tasks,
// attempts and approvals. Uniqueness comes from crypto/rand; callers
// that need determinism in tests pass literal IDs instead.
package ids

import (
	"crypto/rand"
	"encoding/base32"
	"fmt"
)

var encoding = base32.NewEncoding("0123456789abcdefghjkmnpqrstvwxyz").WithPadding(base32.NoPadding)

// New returns prefix + "_" + 20 base32 characters from crypto/rand.
func New(prefix string) (string, error) {
	var buf [12]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", fmt.Errorf("ids: rand: %w", err)
	}
	return prefix + "_" + encoding.EncodeToString(buf[:]), nil
}
