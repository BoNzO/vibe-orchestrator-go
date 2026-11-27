package cli

import (
	"context"
	"io"
	"path/filepath"
)

// RunOfflineFixture is compiled only into tests. Product binaries cannot
// override the OS-account authority through flags, environment or this helper.
func RunOfflineFixture(root string, args []string, out, errOut io.Writer) int {
	return RunOfflineFixtureContext(context.Background(), root, args, out, errOut)
}

func RunOfflineFixtureContext(ctx context.Context, root string, args []string, out, errOut io.Writer) int {
	c := &command{offlineContext: ctx, out: out, err: errOut, offlineDomainRoot: filepath.Join(root, "authority")}
	if len(args) == 0 || args[0] != "offline" {
		return ExitError
	}
	return c.cmdOffline(args[1:])
}
