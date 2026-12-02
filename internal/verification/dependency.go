package verification

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// DependencyIdentity hashes the declared material dependency files from the
// authoritative source tree. No network resolution is performed and no file
// outside the trusted workspace may be read.
func DependencyIdentity(root string, paths []string) (string, error) {
	if root == "" || len(paths) == 0 {
		return "", fmt.Errorf("verification: dependency identity requires a root and paths")
	}
	clean := append([]string(nil), paths...)
	sort.Strings(clean)
	var parts []string
	for _, rel := range clean {
		if !SafeRelativePath(rel) {
			return "", fmt.Errorf("verification: unsafe dependency path %q", rel)
		}
		p := filepath.Join(root, filepath.FromSlash(rel))
		info, err := os.Lstat(p)
		if err != nil {
			return "", fmt.Errorf("verification: dependency %s: %w", rel, err)
		}
		if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("verification: dependency %s is not a regular file", rel)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return "", err
		}
		sum := sha256.Sum256(data)
		parts = append(parts, rel+"\x00"+hex.EncodeToString(sum[:]))
	}
	body := strings.Join(parts, "\n")
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:]), nil
}

// DependencyIdentityAtCommit hashes the declared dependency files as they exist
// in an exact Git commit. The checkout HEAD is never used as a proxy.
func DependencyIdentityAtCommit(root, commit string, paths []string) (string, error) {
	if root == "" || commit == "" || len(paths) == 0 {
		return "", fmt.Errorf("verification: dependency identity at commit requires root, commit and paths")
	}
	if !ValidCommit(commit) {
		return "", fmt.Errorf("verification: invalid dependency commit")
	}
	clean := append([]string(nil), paths...)
	sort.Strings(clean)
	var parts []string
	for _, rel := range clean {
		if !SafeRelativePath(rel) {
			return "", fmt.Errorf("verification: unsafe dependency path %q", rel)
		}
		cmd := exec.Command("git", "-C", root, "show", commit+":"+rel)
		data, err := cmd.Output()
		if err != nil {
			return "", fmt.Errorf("verification: dependency %s at %s: %w", rel, commit, err)
		}
		sum := sha256.Sum256(data)
		parts = append(parts, rel+"\x00"+hex.EncodeToString(sum[:]))
	}
	body := strings.Join(parts, "\n")
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:]), nil
}
