package main

import (
	"bytes"
	"flag"
	"io"
	"strconv"
	"strings"

	"kern/v4/cli"
	"se/components/hook"
)

// sessionHookVerb is SE's session hook (components/hook): scripts/se_hook.sh, the launcher,
// finds this binary and execs it with the event and its own folder, the host's payload on stdin.
var sessionHookVerb = cli.Verb{
	Name:     "session-hook",
	Args:     "<event> --scripts DIR",
	Hosts:    true,
	Lead:     true,
	FailOpen: true,
	Doc:      "one host hook event, its JSON on stdin: the late checkout's start, the claim's beat, the template gate and kern's answer, else stop-check's",
	Exit:     "kern's answer's, stop-check's, or 2 where Copilot shows a stop's advice; 0 where nothing answers",
	Flags: func(fs *flag.FlagSet) {
		fs.String("scripts", "", "SE's scripts folder, the launcher's: hosts.sh and the Python the hook runs")
	},
	Run: func(c *cli.Call) int {
		payload, err := io.ReadAll(c.Stdin)
		if err != nil {
			return 0
		}
		event := c.Lead
		if event == "" && c.Flags.NArg() > 0 {
			event = c.Flags.Arg(0)
		}
		r := hook.Request{Event: event, Scripts: c.String("scripts"), Payload: payload}
		return hook.Serve(hook.Real(kernHook(c.Name)), r, c.Stdout, c.Stderr)
	},
}

// kernHook is kern's own `hook` verb run in this process, its stderr dropped: the core's answer
// to the event for root, and its exit code.
func kernHook(name string) func(root, event string, payload []byte, stop bool) (string, int) {
	return func(root, event string, payload []byte, stop bool) (string, int) {
		var verb cli.Verb
		for _, v := range cli.Verbs() {
			if v.Name == "hook" {
				verb = v
			}
		}
		if verb.Run == nil {
			return "", 0
		}
		fs := flag.NewFlagSet(strings.TrimSpace(name+" hook"), flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		verb.Flags(fs)
		args := []string{"--root", root}
		if stop {
			args = append(args, "--wait", hook.StopWait.String(), "--unanswered", strconv.Itoa(hook.Unanswered))
		}
		if fs.Parse(args) != nil {
			return "", 0
		}
		var out bytes.Buffer
		code := verb.Run(&cli.Call{Name: name, Verb: "hook", Lead: event, Flags: fs,
			Stdin: bytes.NewReader(payload), Stdout: &out, Stderr: io.Discard})
		return out.String(), code
	}
}
