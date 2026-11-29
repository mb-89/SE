package wrapup

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"kern/v4/cli"
)

func envFlags(fs *flag.FlagSet) {
	fs.String("root", "", "the session's checkout; default: the one the working directory is in")
	fs.String("session", "", "the host's session id; default: CLAUDE_CODE_SESSION_ID")
	fs.String("kind", "", "the session's kind: "+strings.Join(Kinds, ", ")+"; default: the one it gave before, worker in a checkout with a work issue, else se")
	fs.String("se", "", "SE's checkout; default: CLAUDE_PLUGIN_ROOT, else ~/.claude/skills/se")
}

// envOf is the Env a call names, its root the checkout the working directory is in where
// --root names none.
func envOf(c *cli.Call, session, cwd string) (Env, error) {
	e := Env{Root: c.String("root"), Session: c.String("session"), Kind: c.String("kind"),
		SE: c.String("se"), Out: c.Stdout}
	if e.Session == "" {
		e.Session = session
	}
	e = e.Defaults()
	if e.Root == "" {
		if cwd == "" {
			cwd, _ = os.Getwd()
		}
		top, err := e.Git(context.Background(), cwd, "rev-parse", "--show-toplevel")
		if err != nil {
			return e, fmt.Errorf("%s is in no git checkout; pass --root", cwd)
		}
		e.Root = strings.TrimSpace(top)
	}
	abs, err := filepath.Abs(e.Root)
	if err != nil {
		return e, err
	}
	e.Root = abs
	return e, nil
}

func refuse(c *cli.Call, err error) int {
	fmt.Fprintf(c.Stderr, "%s %s: %v\n", c.Name, c.Verb, err)
	return 1
}

// NoteVerb is `se note`: add a note to the session's local notes, or list them.
var NoteVerb = cli.Verb{
	Name: "note",
	Args: "<text> | --list [--root DIR] [--session ID] [--kind KIND] [--se DIR]",
	Doc:  "add a note to the session's local notes, never committed, which its field report carries to the retro; --list prints them",
	Exit: "1 where the note cannot be written",
	Flags: func(fs *flag.FlagSet) {
		envFlags(fs)
		fs.Bool("list", false, "print the session's notes, oldest first")
	},
	Run: func(c *cli.Call) int {
		e, err := envOf(c, "", "")
		if err != nil {
			return refuse(c, err)
		}
		if c.Bool("list") {
			notes, err := e.Notes()
			if err != nil {
				return refuse(c, err)
			}
			for _, note := range notes {
				fmt.Fprintln(c.Stdout, "- "+note)
			}
			return 0
		}
		if err := e.Note(strings.Join(c.Args(), " ")); err != nil {
			return refuse(c, err)
		}
		fmt.Fprintln(c.Stdout, "Noted; se report carries it to the retro")
		return 0
	},
}

// ReportVerb is `se report`: write the session's field report; `se report request` writes the
// retro's requests for one.
var ReportVerb = cli.Verb{
	Name: "report",
	Args: "[--issue N] [--repo OWNER/REPO] [--root DIR] [--session ID] [--kind KIND] [--se DIR] | request --sessions FILE --retro ISSUE",
	Doc:  "write the session's field report: a worker's through deliver, any other's as a comment on the last issue it closed (else filed or commented on), after the public check; request prints a retro's send_message steps asking each live SE and integrator session for one",
	Lead: true,
	Exit: "1 where the report is refused or has nowhere to go",
	Flags: func(fs *flag.FlagSet) {
		envFlags(fs)
		fs.Int("issue", 0, "the issue the report goes on, in place of the one the session's record names")
		fs.String("repo", "", "the issue's repository; default: origin's")
		fs.String("sessions", "", "request: the host's list_sessions answer, saved as JSON")
		fs.String("retro", "", "request: the retro's issue, its URL or #<n>")
	},
	Run: func(c *cli.Call) int {
		e, err := envOf(c, "", "")
		if err != nil {
			return refuse(c, err)
		}
		switch c.Lead {
		case "":
			said, err := e.Report(context.Background(), c.Int("issue"), c.String("repo"))
			if err != nil {
				return refuse(c, err)
			}
			fmt.Fprintln(c.Stdout, said)
			return 0
		case "request":
			data, err := os.ReadFile(c.String("sessions"))
			if err != nil || c.String("retro") == "" {
				return refuse(c, fmt.Errorf("request reads --sessions FILE, the list_sessions answer, and --retro names the retro (%v)", err))
			}
			sessions, err := Sessions(data)
			if err != nil {
				return refuse(c, err)
			}
			steps, err := e.Requests(sessions, c.String("retro"))
			if err != nil {
				return refuse(c, err)
			}
			for _, step := range steps {
				line, _ := json.Marshal(step)
				fmt.Fprintln(c.Stdout, string(line))
			}
			fmt.Fprintf(c.Stdout, "%d session(s) asked for a field report; send each step above\n", len(steps))
			return 0
		}
		return refuse(c, fmt.Errorf("the lead is request or none, not %q", c.Lead))
	},
}

// hookPayload reads a hook's JSON on stdin; an empty or broken one is none.
func hookPayload(in io.Reader) Payload {
	var p Payload
	if in != nil {
		data, _ := io.ReadAll(in)
		_ = json.Unmarshal(data, &p)
	}
	return p
}

// CleanupVerb is `se cleanup`, the session's destructor; the plugin's SessionEnd hook runs it
// with --hook.
var CleanupVerb = cli.Verb{
	Name:     "cleanup",
	Args:     "[--hook] [--issue N] [--repo OWNER/REPO] [--root DIR] [--session ID] [--kind KIND] [--se DIR]",
	Doc:      "end the session cleanly: write its field report, then remove the merged branches and clean merged worktrees it left and its notes, naming each session it created to archive; --hook reads the SessionEnd hook's JSON on stdin and fails open",
	FailOpen: true,
	Exit:     "1 where the report is refused by hand, and nothing was removed",
	Flags: func(fs *flag.FlagSet) {
		envFlags(fs)
		fs.Bool("hook", false, "run as the SessionEnd hook: the session and checkout from its JSON on stdin; a refused report keeps the notes, and it exits 0")
		fs.Int("issue", 0, "the issue the report goes on, in place of the one the session's record names")
		fs.String("repo", "", "the issue's repository; default: origin's")
	},
	Run: func(c *cli.Call) int {
		hook := c.Bool("hook")
		p := Payload{}
		if hook {
			p = hookPayload(c.Stdin)
		}
		e, err := envOf(c, p.Session, p.Cwd)
		if err == nil {
			var done Cleaned
			done, err = e.Cleanup(context.Background(), c.Int("issue"), c.String("repo"), hook)
			for _, line := range done.Lines() {
				if line != "" {
					fmt.Fprintln(c.Stdout, line)
				}
			}
		}
		if err != nil && !hook {
			return refuse(c, err)
		}
		if err != nil {
			fmt.Fprintf(c.Stderr, "%s cleanup: %v\n", c.Name, err)
		}
		return 0
	},
}

// HookVerb is `se wrapup-hook`, the plugin's PostToolUse hook: it records in the session's
// record what the call did that the report and the cleanup read. It fails open and prints
// nothing.
var HookVerb = cli.Verb{
	Name:     "wrapup-hook",
	Args:     "[--root DIR]",
	Doc:      "record what a tool call did that the session's report and cleanup read: the issues it closed, filed and commented on, the sessions it created (PostToolUse's JSON on stdin)",
	Hosts:    true,
	FailOpen: true,
	Flags:    func(fs *flag.FlagSet) { fs.String("root", "", "the session's checkout") },
	Run: func(c *cli.Call) int {
		p := hookPayload(c.Stdin)
		if p.Session == "" {
			return 0
		}
		e := Env{Root: c.String("root"), Session: p.Session}.Defaults()
		if e.Root == "" {
			return 0
		}
		if err := Hear(e, p); err != nil {
			fmt.Fprintf(c.Stderr, "%s wrapup-hook: %v\n", c.Name, err)
		}
		return 0
	},
}

// Verbs are the package's verbs, each added to the se binary.
var Verbs = []cli.Verb{NoteVerb, ReportVerb, CleanupVerb, HookVerb}
