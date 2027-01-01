package pilot

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/BoNzO/vibe-boilerplate-go/internal/phaseb"
	"github.com/BoNzO/vibe-boilerplate-go/internal/recovery/podmanruntime"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
)

// BinaryCheck requires a binary path to exist and optionally match a SHA-256.
type BinaryCheck struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	SHA256 string `json:"sha256,omitempty"`
}

// PreflightRequest is the input of the explicit local preflight. It is kept
// separate from the provider quota preflight, which remains mandatory for real
// --plan and --run actions.
type PreflightRequest struct {
	Config      phaseb.Config
	Binaries    []BinaryCheck
	Images      map[string]string
	MinFreeByte uint64
	// Hooks are injectable for hermetic tests. Production fills them with the
	// Podman-backed probes.
	InspectImage func(ctx context.Context, imageID string) (string, error)
	ProbeMount   func(ctx context.Context, c phaseb.Config) error
	DiskFree     func(path string) (uint64, error)
}

// PreflightResult is the explicit local preflight output. QuotaPreflight is
// deliberately false: local checks never authorize provider calls.
type PreflightResult struct {
	Status         string            `json:"status"`
	Scope          string            `json:"scope"`
	QuotaPreflight string            `json:"quota_preflight"`
	Checks         map[string]string `json:"checks"`
}

// RunPreflight checks binaries, image digests, the /fence mount, private
// directories, authority and free space without mutating anything.
func RunPreflight(ctx context.Context, req PreflightRequest) (PreflightResult, error) {
	res := PreflightResult{Status: "ok", Scope: "local", QuotaPreflight: "separate", Checks: map[string]string{}}
	fail := func(check string, err error) (PreflightResult, error) {
		res.Status = "failed"
		res.Checks[check] = "failed: " + err.Error()
		return res, fmt.Errorf("pilot local preflight: %s: %w", check, err)
	}
	for _, b := range req.Binaries {
		info, err := os.Stat(b.Path)
		if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
			return fail("binary:"+b.Name, fmt.Errorf("missing or not executable: %s", b.Path))
		}
		if b.SHA256 != "" {
			sum, err := fileSHA256(b.Path)
			if err != nil || sum != b.SHA256 {
				return fail("binary:"+b.Name, fmt.Errorf("digest mismatch: %s", b.Path))
			}
		}
		res.Checks["binary:"+b.Name] = "ok"
	}
	if req.InspectImage == nil || req.ProbeMount == nil || req.DiskFree == nil {
		return fail("hooks", errors.New("inspect-image, mount probe and disk probe are required"))
	}
	for image, want := range req.Images {
		got, err := req.InspectImage(ctx, image)
		if err != nil {
			return fail("image:"+image, err)
		}
		if got != want {
			return fail("image:"+image, fmt.Errorf("digest mismatch: got %s want %s", got, want))
		}
		res.Checks["image:"+image] = "ok"
	}
	if err := req.ProbeMount(ctx, req.Config); err != nil {
		return fail("mount:/fence", err)
	}
	res.Checks["mount:/fence"] = "ok"
	if err := checkRunTree(req.Config); err != nil {
		return fail("layout", err)
	}
	res.Checks["layout"] = "ok"
	free, err := req.DiskFree(req.Config.StateRoot)
	if err != nil {
		return fail("space", err)
	}
	if free < req.MinFreeByte {
		return fail("space", fmt.Errorf("free %d bytes below required %d", free, req.MinFreeByte))
	}
	res.Checks["space"] = "ok"
	return res, nil
}

func checkRunTree(c phaseb.Config) error {
	if err := phaseb.ValidateLocalEnvironment(c); err != nil {
		return err
	}
	store := runtimeauthority.NewStore(c.Authority)
	store.ContinuityPath = c.Continuity
	return store.ValidateGuest(runtimeauthority.Guest{
		DomainRoot: c.Root, DomainRef: c.DomainRef, Journal: filepath.Join(c.StateRoot, "state.db"),
		JournalRef: c.JournalRef, VMName: c.VMName, MachineID: c.MachineID, InstanceID: c.InstanceID,
		Epoch: c.Epoch, Token: c.GuestToken,
	})
}

// PodmanImageCommand uses the same dedicated guest store as lifecycle.
func PodmanImageCommand(ctx context.Context, c phaseb.Config, args ...string) ([]byte, error) {
	if c.Machine != c.VMName || c.PodmanStorageRoot == "" || c.PodmanRunRoot == "" {
		return nil, errors.New("pilot: dedicated Podman machine and store are required")
	}
	runtime, err := podmanruntime.NewMachine(c.Podman, c.Machine, podmanruntime.StorageConfig{
		Root: c.PodmanStorageRoot, RunRoot: c.PodmanRunRoot,
	}, 2*time.Minute)
	if err != nil {
		return nil, err
	}
	out, _, code, err := runtime.Command(ctx, nil, args...)
	if err != nil || code != 0 {
		return nil, fmt.Errorf("pilot: guest Podman image command failed (status %d): %w", code, err)
	}
	return out, nil
}

func ExecImageInspector(cfg phaseb.Config) func(ctx context.Context, image string) (string, error) {
	return func(ctx context.Context, image string) (string, error) {
		out, err := PodmanImageCommand(ctx, cfg, "image", "inspect", "--format", "{{.Id}}", image)
		if err != nil {
			return "", err
		}
		// Podman may report a bare image ID. Compare the full canonical
		// SHA-256 ID used by both the signed manifest and lifecycle config.
		id := "sha256:" + strings.TrimPrefix(strings.TrimSpace(string(out)), "sha256:")
		if !imageDigestPattern.MatchString(id) {
			return "", errors.New("pilot: Podman returned an invalid SHA-256 image ID")
		}
		return id, nil
	}
}

// ResolvePath resolves a possibly relative or not-yet-existing path to an
// absolute canonical path, following symlinks in its existing ancestors.
func ResolvePath(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	var tail []string
	cur := filepath.Clean(abs)
	for {
		if resolved, err := filepath.EvalSymlinks(cur); err == nil {
			for i := len(tail) - 1; i >= 0; i-- {
				resolved = filepath.Join(resolved, tail[i])
			}
			return resolved, nil
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return filepath.Clean(abs), nil
		}
		tail = append(tail, filepath.Base(cur))
		cur = parent
	}
}
