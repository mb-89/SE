// Command se is SE's core: kern's index, bus and host carrying kern's GitHub
// component and SE's own components (components/README.md), and SE's start:
// its commands are kern's (kern/cli) and se agent, which starts the SE agent
// with SE loaded from its clone (agent.go); a bare se is se agent at a
// terminal and the help elsewhere. `se help` lists every verb.
package main

import (
	"os"
	"path/filepath"
	"strings"

	"kern/v4/cli"
	"se/components/checks"
	"se/components/delegation"
	"se/components/delivery"
	"se/components/fleet"
	"se/components/origin"
	publiccheck "se/components/public-check"
	"se/components/render"
	"se/components/template"
	workqueue "se/components/work-queue"
	"se/components/wrapup"
	// kern's shared components and SE's own, one blank import each.
	_ "kern/v4/components/clock"
	_ "kern/v4/components/github"
	_ "kern/v4/components/session"
	_ "se/components/retro-due"
)

// Greeting is what the MCP door's greeting tool reads, the live part of SE's
// start greeting (docs/start.md "Start and refresh"): what is due, the retro and the
// fleet's findings. What is queued, `work_tickets.py queue`, syncs the
// checkout, so it is not read-only and stays out (the greeting only reads).
var Greeting = []string{"retro-due/due", "fleet/findings"}

func main() {
	cli.Greeting = Greeting
	cli.About = "se: SE's command line: the SE agent's start, and the core its hosts and hooks run"
	cli.Add(agentVerb)
	cli.Add(startUpdateVerb)
	cli.Add(startHooksVerb)
	cli.Add(startComponentsVerb)
	cli.Add(startStatusVerb)
	cli.Add(startCapabilityVerb)
	cli.Add(startCheckVerb)
	cli.Add(refreshVerb)
	cli.Add(bootVerb)
	cli.Add(updateVerb)
	cli.Add(landingsSEVerb)
	cli.Add(stoppedHooksVerb)
	cli.Add(mcpLaunchVerb)
	cli.Add(sessionHookVerb)
	cli.Add(template.Verb)
	cli.Add(template.Commands)
	cli.Add(reviewDueVerb)
	cli.Add(reviewFilingVerb)
	cli.Add(fleet.Verb)
	cli.Add(origin.Verb)
	workqueue.Page = queuePage
	cli.Add(workqueue.Verb)
	cli.Add(delegation.QueueVerb)
	cli.Add(render.Verb)
	cli.Add(checks.HygieneVerb)
	cli.Add(checks.DoorsVerb)
	cli.Add(checks.WindowsParityVerb)
	cli.Add(checks.IssueNumbersVerb)
	cli.Add(checks.LongFilesVerb)
	cli.Add(componentVerb)
	cli.Add(delivery.Verb)
	cli.Add(delegation.Verb)
	cli.Add(delegation.StartsVerb)
	cli.Add(delegation.BoxVerb)
	for _, verb := range wrapup.Verbs {
		cli.Add(verb)
	}
	cli.Add(publiccheck.Verb)
	cli.Bare = bareVerb
	template.ServedHome = servedHome(os.Args[1:])
	if code, ok := delivery.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); ok {
		os.Exit(code)
	}
	os.Exit(cli.Run("se", os.Args[1:], os.Stdout, os.Stderr))
}

// servedHome is the folder a core's `serve --home` (or the door's `mcp --home`) names, SE's own
// folder that the launcher ran from, absolute; "" where args name none. kern reads the flag for the
// wiring alone, so the components that read SE's templates learn it here.
func servedHome(args []string) string {
	if len(args) == 0 || args[0] != "serve" && args[0] != "mcp" {
		return ""
	}
	for i, arg := range args[1:] {
		value, found := "", false
		switch {
		case arg == "--home" || arg == "-home":
			if i+2 < len(args) {
				value, found = args[i+2], true
			}
		case strings.HasPrefix(arg, "--home="):
			value, found = strings.TrimPrefix(arg, "--home="), true
		case strings.HasPrefix(arg, "-home="):
			value, found = strings.TrimPrefix(arg, "-home="), true
		}
		if found && value != "" {
			absolute, err := filepath.Abs(value)
			if err != nil {
				return value
			}
			return absolute
		}
	}
	return ""
}
