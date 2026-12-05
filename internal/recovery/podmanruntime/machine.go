package podmanruntime

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"regexp"
	"time"
)

var machineName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]*$`)

// NewMachine inventories a dedicated storage domain through the trusted host
// Podman machine SSH transport. Paths are guest paths, so local filesystem
// validation is intentionally not used. The live preflight must attest the
// guest storage directories before composition.
func NewMachine(binary, machine string, storage StorageConfig, timeout time.Duration) (*Runtime, error) {
	if !machineName.MatchString(machine) || storage.Root == "" || storage.RunRoot == "" {
		return nil, errors.New("podman recovery: machine and dedicated storage required")
	}
	for _, path := range []string{storage.Root, storage.RunRoot} {
		if !filepath.IsAbs(path) || filepath.Clean(path) != path || path == "/" {
			return nil, errors.New("podman recovery: noncanonical guest storage")
		}
	}
	if within(storage.Root, storage.RunRoot) || within(storage.RunRoot, storage.Root) {
		return nil, errors.New("podman recovery: guest storage roots overlap")
	}
	r, err := New(binary, "", timeout)
	if err != nil {
		return nil, err
	}
	r.machine, r.storage = machine, storage
	return r, nil
}

// Command is the trusted host transport for isolated verification. Environment
// values belong to the check request and are not forwarded into the SSH shell.
// Podman/SSH infrastructure failures remain errors rather than check results.
func (r *Runtime) Command(ctx context.Context, _ []string, args ...string) ([]byte, []byte, int, error) {
	cmd := r.execCommand(ctx, args...)
	var out, diagnostic limitedBuffer
	cmd.Stdout, cmd.Stderr = &out, &diagnostic
	err := cmd.Run()
	if ctx.Err() != nil {
		return out.buf.Bytes(), diagnostic.buf.Bytes(), -1, ctx.Err()
	}
	if err != nil {
		var status *exec.ExitError
		if errors.As(err, &status) && status.ExitCode() > 0 && status.ExitCode() < 125 {
			return out.buf.Bytes(), diagnostic.buf.Bytes(), status.ExitCode(), nil
		}
		return out.buf.Bytes(), diagnostic.buf.Bytes(), -1, err
	}
	return out.buf.Bytes(), diagnostic.buf.Bytes(), 0, nil
}
