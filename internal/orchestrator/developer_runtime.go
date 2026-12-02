package orchestrator

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/BoNzO/vibe-boilerplate-go/internal/opencode"
	"github.com/BoNzO/vibe-boilerplate-go/internal/runtimeauthority"
	"github.com/BoNzO/vibe-boilerplate-go/internal/verification"
)

// NewHardenedDeveloperExecution binds an already-constructed real offline
// pipeline (whose launcher is the Podman M2 launcher from
// internal/recovery/podmanruntime) to the hardened scheduler lifecycle. It does
// not construct an alternate developer framework and does not run on the host:
// the pipeline owns the isolated container launch and candidate import.
func NewHardenedDeveloperExecution(pipeline OfflinePipeline, invocation opencode.RunConfig, runtime verification.Runtime, protectedRoot string, dependencyPaths []string, authority interface {
	ValidateGuest(runtimeauthority.Guest) error
}, guest runtimeauthority.Guest) (*OfflineExecution, error) {
	if pipeline == nil || runtime == nil || authority == nil || strings.TrimSpace(guest.InstanceID) == "" || strings.TrimSpace(guest.Token) == "" {
		return nil, fmt.Errorf("orchestrator: incomplete hardened developer runtime")
	}
	if !strings.HasPrefix(runtime.Identity(), "podman:") {
		return nil, fmt.Errorf("orchestrator: hardened developer runtime must be Podman")
	}
	if !filepath.IsAbs(protectedRoot) || filepath.Clean(protectedRoot) != protectedRoot || len(dependencyPaths) == 0 {
		return nil, fmt.Errorf("orchestrator: unprotected developer inputs")
	}
	for _, p := range dependencyPaths {
		if p == "" || filepath.IsAbs(p) || strings.Contains(p, "..") {
			return nil, fmt.Errorf("orchestrator: invalid dependency path")
		}
	}
	return &OfflineExecution{Pipeline: pipeline, Invocation: invocation, Runtime: runtime, ProtectedRoot: protectedRoot, DependencyPaths: append([]string(nil), dependencyPaths...), Authority: authority, Guest: guest}, nil
}
