// Command se is SE's core: kern's index, bus and host carrying kern's GitHub
// component and SE's own components (components/README.md), and SE's start:
// its commands are kern's (kern/cli) and se agent, which starts the SE agent
// with SE loaded from its clone (agent.go); a bare se is se agent at a
// terminal and the help elsewhere. `se help` lists every verb.
package main

import (
	"os"

	"kern/v4/cli"
	"se/components/checks"
	"se/components/delegation"
	"se/components/fleet"
	"se/components/overhaul"
	publiccheck "se/components/public-check"
	"se/components/queue"
	"se/components/render"
	"se/components/template"
	"se/components/wrapup"
	// kern's shared components and SE's own, one blank import each.
	_ "kern/v4/components/clock"
	_ "kern/v4/components/github"
	_ "kern/v4/components/session"
	_ "se/components/origin"
	_ "se/components/retro-due"
)

// Greeting is what the MCP door's greeting tool reads, the live part of SE's
// start greeting (docs/start.md "Start and refresh"): what is due, the retro and the
// fleet's findings. What is queued, `work_tickets.py queue`, syncs the
// checkout, so it is not read-only and stays out (the greeting only reads).
var Greeting = []string{"retro-due/due", "fleet/findings"}

// The hygiene's code check is the overhaul's, which reads the checks' facts and so is set here,
// in the binary that links both (checks.CodeCheck).
func init() { checks.CodeCheck = overhaul.CodeCheck }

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
	cli.Add(stoppedHooksVerb)
	cli.Add(mcpLaunchVerb)
	cli.Add(sessionHookVerb)
	cli.Add(template.Verb)
	cli.Add(template.Commands)
	cli.Add(reviewDueVerb)
	cli.Add(reviewFilingVerb)
	cli.Add(fleet.Verb)
	cli.Add(queue.Verb)
	cli.Add(overhaul.Verb)
	cli.Add(render.Verb)
	cli.Add(checks.HygieneVerb)
	cli.Add(checks.DoorsVerb)
	cli.Add(checks.WindowsParityVerb)
	cli.Add(checks.LongFilesVerb)
	cli.Add(componentVerb)
	cli.Add(delegation.Verb)
	cli.Add(delegation.StartsVerb)
	for _, verb := range wrapup.Verbs {
		cli.Add(verb)
	}
	cli.Add(publiccheck.Verb)
	cli.Bare = bareVerb
	os.Exit(cli.Run("se", os.Args[1:], os.Stdout, os.Stderr))
}
