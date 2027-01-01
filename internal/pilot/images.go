package pilot

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

var imageDigestPattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
var registryImagePattern = regexp.MustCompile(`^([A-Za-z0-9][A-Za-z0-9.-]*(?::[0-9]+)?(?:/[A-Za-z0-9][A-Za-z0-9._-]*)+)(?::[A-Za-z0-9_][A-Za-z0-9_.-]{0,127})?$`)

// DigestImageReference validates an inventory reference and returns the
// repository plus digest used for Podman pulls and inspection.
func DigestImageReference(ref string) (string, error) {
	name, digest, ok := strings.Cut(ref, "@")
	parts := registryImagePattern.FindStringSubmatch(name)
	if !ok || parts == nil || !imageDigestPattern.MatchString(digest) {
		return "", errors.New("expected a registry repository pinned to sha256")
	}
	return parts[1] + "@" + digest, nil
}

// ImagePuller pulls one image reference pinned to a digest.
type ImagePuller func(ctx context.Context, ref string) error

// ProvisionImages validates the complete set before contacting a registry.
func ProvisionImages(ctx context.Context, images map[string]string, pull ImagePuller) error {
	if len(images) == 0 || pull == nil {
		return errors.New("pilot: images and puller are required")
	}
	pinned := make(map[string]string, len(images))
	for role, ref := range images {
		digestRef, err := DigestImageReference(ref)
		if err != nil {
			return fmt.Errorf("pilot: image %q: %w", role, err)
		}
		pinned[role] = digestRef
	}
	for _, role := range slices.Sorted(maps.Keys(pinned)) {
		if err := pull(ctx, pinned[role]); err != nil {
			return fmt.Errorf("pilot: provision %s: %w", role, err)
		}
	}
	return nil
}
