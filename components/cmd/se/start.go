package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"strings"

	"kern/v4/cli"
	sestart "se/components/start"
)

// SE's session start in Go (package start, docs/start.md "Start and refresh"): the verbs that
// bootstrap.sh, setup.sh and setup.ps1 call, the update check the greeting starts, and the
// refresh, the boot and the update a person or SE runs.

// startHooksVerb is the start's hooks step, bootstrap.sh at the session's start.
var startHooksVerb = cli.Verb{
	Name:  "start-hooks",
	Args:  "--se DIR [--root DIR]",
	Hosts: true,
	Doc:   "point an unset core.hooksPath of the project at se's hooks and set a missing merge driver of generated files, as setup.sh does; a set one stays",
	Flags: func(fs *flag.FlagSet) {
		fs.String("se", "", "SE's checkout whose hooks a project that pins no se gets")
		fs.String("root", "", "the project; default: $CLAUDE_PROJECT_DIR or the nearest ancestor with se.toml")
	},
	Run: func(c *cli.Call) int {
		if c.String("se") == "" {
			fmt.Fprintln(c.Stderr, "se start-hooks: --se names SE's checkout")
			return 2
		}
		root := sestart.Project(c.String("root"))
		if line := sestart.SetHooks(context.Background(), c.String("se"), root); line != "" {
			fmt.Fprintln(c.Stdout, line)
		}
		if line := sestart.SetMergeDriver(context.Background(), root); line != "" {
			fmt.Fprintln(c.Stdout, line)
		}
		return 0
	},
}

// stoppedHooksVerb names a checkout's own hooks before setup.sh and setup.ps1 set core.hooksPath.
var stoppedHooksVerb = cli.Verb{
	Name: "stopped-hooks",
	Args: "--repo DIR --hooks DIR",
	Doc:  "setup.sh and setup.ps1, before they set core.hooksPath: name the checkout's own hooks that stop running",
	Flags: func(fs *flag.FlagSet) {
		fs.String("repo", "", "the checkout")
		fs.String("hooks", "", "the folder core.hooksPath will name")
	},
	Run: func(c *cli.Call) int {
		repo, hooks := c.String("repo"), c.String("hooks")
		if repo == "" || hooks == "" {
			fmt.Fprintln(c.Stderr, "se stopped-hooks: --repo and --hooks are required")
			return 2
		}
		if line := sestart.StoppedHooks(context.Background(), repo, hooks); line != "" {
			fmt.Fprintln(c.Stdout, line)
		}
		return 0
	},
}

// startComponentsVerb is the start's components step, bootstrap.sh at the session's start before
// the core: exit code 1 where the start stops.
var startComponentsVerb = cli.Verb{
	Name:  "start-components",
	Args:  "--se DIR [--root DIR]",
	Hosts: true,
	Doc:   "resolve the project's components from what is placed, the rest found and placed at its pins; exit code 1 where the start stops",
	Flags: func(fs *flag.FlagSet) {
		fs.String("se", "", "SE's checkout, whose finder places what is missing")
		fs.String("root", "", "the project; default: $CLAUDE_PROJECT_DIR or the nearest ancestor with se.toml")
	},
	Run: func(c *cli.Call) int {
		if c.String("se") == "" {
			fmt.Fprintln(c.Stderr, "se start-components: --se names SE's checkout")
			return 2
		}
		said, stopped := sestart.Components(context.Background(), c.String("se"), sestart.Project(c.String("root")), sestart.Program)
		if len(said) > 0 {
			fmt.Fprintln(c.Stdout, strings.Join(said, "\n"))
		}
		if stopped {
			return 1
		}
		return 0
	},
}

// startUpdateVerb is the update at the session's start, bootstrap.sh's first step for every
// session (docs/start.md "Start and refresh"): the update's lines for the session; exit code 0
// where SE moved, and the start runs again from the moved tree.
var startUpdateVerb = cli.Verb{
	Name:  "start-update",
	Args:  checkArgs,
	Hosts: true,
	Doc:   "the update at the session's start, before the agent gets control: the update's lines for the session, the guide's sections in " + sestart.StartUpdateFile + "; exit code 0 where SE moved",
	Flags: checkFlags,
	Run: func(c *cli.Call) int {
		req, ok := checkRequest(c, "start-update")
		if !ok {
			return 2
		}
		lines, moved := sestart.StartUpdate(context.Background(), sestart.Real(), req)
		if len(lines) > 0 {
			fmt.Fprintln(c.Stdout, strings.Join(lines, "\n"))
		}
		if moved {
			return 0
		}
		return 1
	},
}

// startStatusVerb is the start's greeting (docs/start.md "Start and refresh"): bootstrap.sh's
// last step with --hook, a session's first with --greeting, and the refresh's trial start; kern's
// own `status` is the core's, so the greeting is start-status.
var startStatusVerb = cli.Verb{
	Name:  "start-status",
	Args:  "--se DIR [--root DIR] [--local FILE] [--cache FILE] [--greeting | --hook [--host claude|copilot]] [--full] [--note LINE]... [--offline] [--kern-bin FILE | --kern-failed WHY | --kern-off WHY]",
	Hosts: true,
	Doc:   "SE's version, what it loaded, each component and the documentation, from the cached update check; --greeting the start report, --hook the SessionStart hook JSON",
	Flags: func(fs *flag.FlagSet) {
		fs.String("se", "", "SE's root, whose start this is")
		fs.String("root", "", "the project; default: $CLAUDE_PROJECT_DIR or the nearest ancestor with se.toml")
		fs.String("local", "", "machine-local configuration; default: ~/.se/local.toml")
		fs.String("cache", "", "the update check's cache; default: $"+sestart.CacheEnv+" or ~/.se/start-check.json")
		fs.Bool("greeting", false, "only the greeting: the start report and what the start found for the session")
		fs.Bool("hook", false, "the greeting as the SessionStart hook JSON")
		fs.Bool("full", false, "with --greeting or --hook: the details below the report's header, each component, the versions and the self-tests")
		fs.String("host", "claude", "with --hook: the host whose payload started the session (scripts/hosts.sh), claude or copilot")
		fs.Var(&notes{}, "note", "a line to show above the greeting; repeated")
		fs.Bool("offline", false, "never start the update check")
		fs.String("kern-bin", "", "bootstrap.sh: the kern binary it started for the project")
		fs.String("kern-failed", "", "bootstrap.sh: why kern failed to start")
		fs.String("kern-off", "", "bootstrap.sh: why the machine switched the core off")
	},
	Run: func(c *cli.Call) int {
		if c.String("se") == "" {
			fmt.Fprintln(c.Stderr, "se start-status: --se names SE's checkout")
			return 2
		}
		host := c.String("host")
		if host != "claude" && host != "copilot" {
			fmt.Fprintf(c.Stderr, "se start-status: --host %q is neither claude nor copilot\n", host)
			return 2
		}
		req := sestart.StatusRequest{SE: c.String("se"), Root: sestart.Project(c.String("root")),
			Local: c.String("local"), Cache: c.String("cache"), Greeting: c.Bool("greeting"), Hook: c.Bool("hook"), Full: c.Bool("full"),
			Host: host, Notes: c.Flags.Lookup("note").Value.(*notes).lines, Offline: c.Bool("offline"),
			KernBin: c.String("kern-bin"), KernFailed: c.String("kern-failed"), KernOff: c.String("kern-off")}
		out, code := sestart.Status(context.Background(), sestart.Real(), req)
		if code != 0 {
			fmt.Fprintln(c.Stderr, out)
			return code
		}
		fmt.Fprintln(c.Stdout, out)
		return 0
	},
}

// startCapabilityVerb is the reader of the start's battery (docs/boot.md "The battery"): a
// command asks the record the session's start kept for a capability instead of probing again.
var startCapabilityVerb = cli.Verb{
	Name: "start-capability",
	Args: "--se DIR [--root DIR] [--name PROBE]",
	Doc:  "what the session's start found of each capability, or of the probe --name: its state, evidence, fallback and fix, as JSON; exit code 1 where the start kept no record of it",
	Flags: func(fs *flag.FlagSet) {
		fs.String("se", "", "SE's root, whose start kept the record")
		fs.String("root", "", "the project; default: $CLAUDE_PROJECT_DIR or the nearest ancestor with se.toml")
		fs.String("name", "", "the probe whose capability to answer; default: every one")
	},
	Run: func(c *cli.Call) int {
		if c.String("se") == "" {
			fmt.Fprintln(c.Stderr, "se start-capability: --se names SE's checkout")
			return 2
		}
		path := sestart.RecordPath(c.String("se"), sestart.Project(c.String("root")))
		var answer any = sestart.ReadRecord(path)
		if name := c.String("name"); name != "" {
			found, ok := sestart.CapabilityOf(path, name)
			if !ok {
				fmt.Fprintf(c.Stderr, "se start-capability: the start kept no record of %s in %s\n", name, path)
				return 1
			}
			answer = found
		} else if answer.([]sestart.Capability) == nil {
			fmt.Fprintf(c.Stderr, "se start-capability: the start kept no record in %s\n", path)
			return 1
		}
		data, _ := json.MarshalIndent(answer, "", "  ")
		fmt.Fprintln(c.Stdout, string(data))
		return 0
	},
}

// checkFlags are the options of the start's checks and moves: SE's root, the project, the
// machine-local configuration and the cache.
func checkFlags(fs *flag.FlagSet) {
	fs.String("se", "", "SE's root, whose check or move this is")
	fs.String("root", "", "the project; default: $CLAUDE_PROJECT_DIR or the nearest ancestor with se.toml")
	fs.String("local", "", "machine-local configuration; default: ~/.se/local.toml")
	fs.String("cache", "", "the update check's cache; default: $"+sestart.CacheEnv+" or ~/.se/start-check.json")
}

// checkRequest is the request of a check or a move; ok false where --se is missing.
func checkRequest(c *cli.Call, verb string) (sestart.Request, bool) {
	if c.String("se") == "" {
		fmt.Fprintln(c.Stderr, "se "+verb+": --se names SE's checkout")
		return sestart.Request{}, false
	}
	return sestart.Request{SE: c.String("se"), Root: sestart.Project(c.String("root")), Local: c.String("local"),
		Cache: c.String("cache")}, true
}

// said prints the lines and answers the exit code: 0 where ok, else 1.
func said(c *cli.Call, lines []string, ok bool) int {
	fmt.Fprintln(c.Stdout, strings.Join(lines, "\n"))
	if ok {
		return 0
	}
	return 1
}

const checkArgs = "--se DIR [--root DIR] [--local FILE] [--cache FILE]"

// startCheckVerb is the update check (docs/start.md "Start and refresh"), which start-status
// starts in the background where the cache is stale.
var startCheckVerb = cli.Verb{
	Name:  "start-check",
	Args:  checkArgs,
	Hosts: true,
	Doc:   "read every remote now, in parallel, and, where gh reaches GitHub, what is due in the work; cache the result for the greeting; exit code 1 where a read failed",
	Flags: checkFlags,
	Run: func(c *cli.Call) int {
		req, ok := checkRequest(c, "start-check")
		if !ok {
			return 2
		}
		lines, ok, err := sestart.Check(context.Background(), sestart.Real(), req)
		if err != nil {
			fmt.Fprintln(c.Stderr, "se start-check: "+err.Error())
			return 2
		}
		return said(c, lines, ok)
	},
}

// refreshVerb moves every component due within its range, and SE itself, into place.
var refreshVerb = cli.Verb{
	Name:  "refresh",
	Args:  checkArgs,
	Doc:   "move every component due within its range, and SE itself, into place, each after its trial; exit code 1 where a move or a read failed",
	Flags: checkFlags,
	Run: func(c *cli.Call) int {
		req, ok := checkRequest(c, "refresh")
		if !ok {
			return 2
		}
		lines, ok := sestart.Refresh(context.Background(), sestart.Real(), req)
		return said(c, lines, ok)
	},
}

// bootVerb is SE's boot (docs/boot.md "The boot").
var bootVerb = cli.Verb{
	Name: "boot",
	Args: checkArgs + " [--upgrade]",
	Doc:  "SE's boot: bring the checkout to the newest tip of its branch, then list SE and every pin of the component tree with its pinned, locked and newest version; exit code 1 where it stopped or a step failed",
	Flags: func(fs *flag.FlagSet) {
		checkFlags(fs)
		fs.Bool("upgrade", false, "also move SE to its newest release and every lock to the newest release its pin admits; a release beyond a pin is never taken")
	},
	Run: func(c *cli.Call) int {
		req, ok := checkRequest(c, "boot")
		if !ok {
			return 2
		}
		req.Upgrade = c.Bool("upgrade")
		lines, ok := sestart.Boot(context.Background(), sestart.Real(), req)
		return said(c, lines, ok)
	},
}

// landingsSEVerb compares the SE a session runs with the newest release, the one every landing
// checks with (docs/start.md "The SE landings check with"); deliver, field-report --check and push
// ask it first.
var landingsSEVerb = cli.Verb{
	Name:  "landings-se",
	Args:  "--se DIR [--root DIR] [--local FILE]",
	Doc:   "the SE at --se against the newest SE release, which every landing checks with: one line, and the one line that brings it current where it is older; exit code 1 where it is older",
	Flags: checkFlags,
	Run: func(c *cli.Call) int {
		req, ok := checkRequest(c, "landings-se")
		if !ok {
			return 2
		}
		landing := sestart.LandingOf(context.Background(), sestart.Real(), req.SE, req.Root, req.Local)
		fmt.Fprintln(c.Stdout, landing.Line())
		if landing.Older() {
			return 1
		}
		return 0
	},
}

// updateVerb is the update the start report names, /se:update (docs/boot.md "The update").
var updateVerb = cli.Verb{
	Name: "update",
	Args: checkArgs + " [--pins]",
	Doc:  "the update the start report names (/se:update): the checkout current, SE to its newest release across a major too, the session's components placed at their locks, every tracked file left as it is, then the upgrade guide's sections between the versions; --pins also moves every pin and lock to the newest release; exit code 1 where a step failed",
	Flags: func(fs *flag.FlagSet) {
		checkFlags(fs)
		fs.Bool("pins", false, "the issue that owns a pin: also move each own pin and every lock to the newest release, in se.toml, a go.mod and se.lock")
	},
	Run: func(c *cli.Call) int {
		req, ok := checkRequest(c, "update")
		if !ok {
			return 2
		}
		req.Pins = c.Bool("pins")
		lines, ok := sestart.Update(context.Background(), sestart.Real(), req)
		return said(c, lines, ok)
	},
}

// notes is a repeated flag: each --note one line, in order.
type notes struct{ lines []string }

func (n *notes) String() string     { return strings.Join(n.lines, "\n") }
func (n *notes) Set(v string) error { n.lines = append(n.lines, v); return nil }
func (n *notes) Get() any           { return n.lines }
