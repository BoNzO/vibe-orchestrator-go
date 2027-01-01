package cli

import (
	"flag"
	"os"

	"github.com/BoNzO/vibe-boilerplate-go/internal/phaseb"
)

// cmdLifecycle is the single product entry for the hardened agentic lifecycle.
// It reuses the Phase B composition (authority, remote journal, scheduler,
// isolation, gateway, verification, delivery) and keeps every legacy or guest
// entry fail-closed.
func (c *command) cmdLifecycle(args []string) int {
	var o globalOpts
	var check, plan, run, authorizeProvider bool
	if _, ok := c.parseFlags("lifecycle", "", args, func(fs *flag.FlagSet) {
		c.globals(fs, &o)
		fs.BoolVar(&authorizeProvider, "authorize-provider", false, "authorize bounded personal provider calls for this planning action")
		fs.BoolVar(&check, "check", false, "validate prerequisites without mutation")
		fs.BoolVar(&plan, "plan", false, "produce the agentic plan and stop awaiting owner approval")
		fs.BoolVar(&run, "run", false, "run the approved plan through the hardened scheduler")
	}); !ok {
		return ExitError
	}
	actions := 0
	for _, on := range []bool{check, plan, run} {
		if on {
			actions++
		}
	}
	if actions != 1 {
		return c.fail("lifecycle requires exactly one of --check, --plan, --run")
	}
	argv := []string{"--config", o.config}
	switch {
	case check:
		argv = append(argv, "--check")
	case plan:
		argv = append(argv, "--plan")
	case run:
		argv = append(argv, "--run")
	}
	if authorizeProvider {
		argv = append(argv, "--authorize-provider")
	}
	return phaseb.ProductMainWithIO(argv, os.Stdin, c.out, c.err)
}
