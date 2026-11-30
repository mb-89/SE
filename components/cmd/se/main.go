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
	if code, ok := delivery.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); ok {
		os.Exit(code)
	}
	os.Exit(cli.Run("se", os.Args[1:], os.Stdout, os.Stderr))
}
