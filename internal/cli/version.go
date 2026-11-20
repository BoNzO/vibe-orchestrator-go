package cli

import (
	"flag"
	"fmt"
	"strings"
)

// buildVersion is the release version stamped at packaging time:
// go build -ldflags "-X github.com/BoNzO/vibe-boilerplate-go/internal/cli.buildVersion=$(cat CORE_VERSION)".
// Unstamped development builds report dev.
var buildVersion = "dev"

// cmdVersion prints the build version for release traceability.
func (c *command) cmdVersion(args []string) int {
	var o globalOpts
	if _, ok := c.parseFlags("version", "", args, func(fs *flag.FlagSet) { c.globals(fs, &o) }); !ok {
		return ExitError
	}
	v := strings.TrimSpace(buildVersion)
	if v == "" {
		v = "dev"
	}
	if o.json {
		return c.emitJSON(map[string]string{"version": v})
	}
	fmt.Fprintf(c.out, "vibe %s\n", v)
	return ExitOK
}
