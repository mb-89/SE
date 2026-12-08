package checks

import (
	"encoding/json"
	"path"
	"slices"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/learn"
	"se/internal/state"
)

// refusal is a rule of the guard that refuses a tool call. rule names the RAID entry, the contract or the setting
// it comes from; the op log keeps it, so the retro can count the false refusals (C31).
type refusal struct{ rule, cause, remedy string }

// step is a hand-started step that a tool replaces (F28): a command that starts with words is the step id.
type step struct {
	words    []string
	id, tool string
}

// replaced is the map of replaced commands (C29). `step.<id>.manual` sets allow (with a warning) or refuse.
// Not built yet: `git push` to the default branch -> `se land`.
var replaced = []step{
	{[]string{"go", "test"}, "test", "se test"},
	{[]string{"pytest"}, "test", "se test"},
	{[]string{"npx", "jest"}, "test", "se test"},
}

// manualDefault is the default of every `step.<id>.manual` setting.
const manualDefault = "allow"

// readOnly are the programs that write nothing (but through a redirect).
var readOnly = set("ls cat grep rg head tail wc echo printf pwd true false test [ diff sort uniq cut tr stat file " +
	"which date jq sleep basename dirname cd")

// gitKnown are the git subcommands the guard reads.
var gitKnown = set("status log diff show branch rev-parse ls-files blame grep remote config add commit checkout " +
	"switch restore merge stash reset rm mv tag fetch pull init apply push")

// notBuilt are the programs whose reading is not built yet: the writing programs with their target forms, and
// SE's own CLI but `se config set`.
var notBuilt = set("cp mv ln install rsync touch mkdir rm rmdir tee truncate chmod chown shred sed dd find tar unzip " +
	"curl wget se")

// quiet are the redirect targets that write no file.
var quiet = set("/dev/null /dev/stdout /dev/stderr /dev/tty")

// prefixes are programs that run the rest of the line; the guard strips them and reads the rest.
var prefixes = set("env timeout nohup nice")

func set(words string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(words) {
		m[w] = true
	}
	return m
}

// reading is what the guard reads in one shell line.
type reading struct {
	refuse    *refusal
	notBuilt  bool // a write target or a program the guard cannot read yet
	steps     []step
	unguarded []string // "python, the guard cannot see what it writes"
}

// Guard answers a tool call before it runs (C29): it refuses a call that breaks a rule and logs the refusal
// (C06); it allows a command it cannot read and logs it as unguarded, but refuses it in a foreign project (C13).
// Built so far: shell commands without write targets, and `se config set` (C04). Not built yet (answered as such):
// write targets (outside the repository, the settings area), and the Write and Edit tools.
func Guard(x sio.IO, ev sio.Event) cli.Answer {
	var in struct {
		Command string `json:"command"`
	}
	if ev.Name != "Bash" || json.Unmarshal([]byte(ev.Args), &in) != nil {
		return cli.Stub
	}
	op := "Bash: " + in.Command
	se := state.Mode(x.Files) == "SE"
	refuse := func(r refusal) cli.Answer {
		if se {
			_ = learn.Log(x, "hook", op, "refused", "rule="+r.rule)
		}
		return cli.Refuse(r.cause, r.remedy)
	}
	rd := read(in.Command, x.Env)
	switch {
	case rd.refuse != nil:
		return refuse(*rd.refuse)
	case rd.notBuilt:
		return cli.Stub
	}
	if len(rd.unguarded) > 0 && !se {
		return refuse(refusal{"C13", "foreign project: " + rd.unguarded[0], "run it yourself, outside the agent"})
	}
	a := cli.Result("")
	for _, s := range rd.steps {
		what := strings.Join(s.words, " ") + " is a hand-started step that " + s.tool + " replaces (F28)"
		key := "step." + s.id + ".manual"
		if v, _ := state.Setting(x, ev.Chat, key); v.Value == "refuse" {
			return refuse(refusal{key, what, s.tool})
		}
		a = a.Warn(what, s.tool)
	}
	for _, u := range rd.unguarded {
		_ = learn.Log(x, "hook", op, "allowed", "unguarded: "+u)
	}
	return a
}

// read reads a shell line, each simple command with the variables set before it in the line and the known
// environment. A command the guard cannot read is unguarded.
func read(line string, env map[string]string) reading {
	var rd reading
	cmds, err := split(line)
	if err != nil {
		rd.unguarded = append(rd.unguarded, err.Error())
		return rd
	}
	vars := map[string]string{}
	lookup := func(n string) (string, bool) {
		if v, ok := vars[n]; ok {
			return v, true
		}
		v, ok := env[n]
		return v, ok
	}
	for _, c := range cmds {
		words := c.words
		for len(words) > 0 {
			n, raw, ok := assignment(words[0])
			if !ok {
				break
			}
			if v, ok := expand(raw, lookup); ok {
				vars[n] = v
			} else {
				delete(vars, n)
			}
			words = words[1:]
		}
		var args []string
		for _, w := range words {
			v, ok := expand(w, lookup)
			if !ok {
				rd.unguarded = append(rd.unguarded, "an unknown variable or substitution in "+w)
				args = nil
				break
			}
			args = append(args, v)
		}
		for _, t := range c.redirects {
			if v, ok := expand(t, lookup); !ok || !quiet[v] {
				rd.notBuilt = true
			}
		}
		args = strip(args)
		if len(args) == 0 {
			continue
		}
		if r := rules(args); r != nil {
			rd.refuse = r
			return rd
		}
		if notBuilt[path.Base(args[0])] {
			rd.notBuilt = true
		}
		for _, s := range replaced {
			n := len(s.words)
			if len(args) >= n && path.Base(args[0]) == s.words[0] && slices.Equal(args[1:n], s.words[1:]) {
				rd.steps = append(rd.steps, s)
			}
		}
		if u := unguarded(args); u != "" {
			rd.unguarded = append(rd.unguarded, u)
		}
	}
	return rd
}

// strip removes the prefixes (env, timeout, nohup, nice) with their options, assignments and durations.
func strip(args []string) []string {
	for len(args) > 0 && prefixes[path.Base(args[0])] {
		args = args[1:]
		for len(args) > 0 {
			_, _, isSet := assignment(args[0])
			if !strings.HasPrefix(args[0], "-") && !isSet && strings.Trim(args[0], "0123456789.smhd") != "" {
				break
			}
			args = args[1:]
		}
	}
	return args
}

// rules gives the refusal of a simple command, or nil.
func rules(args []string) *refusal {
	prog := path.Base(args[0])
	if prog == "se" && len(args) > 2 && args[1] == "config" && args[2] == "set" {
		cause, remedy := state.PersonOnly(args[3:])
		return &refusal{"C04", cause, remedy}
	}
	if prog != "git" {
		return nil
	}
	sub, rest, configs := gitSub(args[1:])
	for _, c := range configs {
		if strings.HasPrefix(strings.ToLower(c), "core.hookspath") {
			return &refusal{"A8", "git -c core.hooksPath skips the landing checks (A8)", "se land"}
		}
	}
	if sub == "push" && slices.Contains(rest, "--no-verify") {
		return &refusal{"A8", "--no-verify skips the landing checks (A8)", "se land"}
	}
	return nil
}

// gitSub finds the subcommand of git after its global options, the arguments after it, and the settings that
// -c and --config-env give.
func gitSub(args []string) (sub string, rest, configs []string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case (a == "-c" || a == "-C") && i+1 < len(args):
			if a == "-c" {
				configs = append(configs, args[i+1])
			}
			i++
		case strings.HasPrefix(a, "-c"):
			configs = append(configs, a[2:])
		case strings.HasPrefix(a, "--config-env="):
			configs = append(configs, strings.TrimPrefix(a, "--config-env="))
		case !strings.HasPrefix(a, "-"):
			return a, args[i+1:], configs
		}
	}
	return "", nil, configs
}

// unguarded says why the guard cannot read a simple command, or "" when it can.
func unguarded(args []string) string {
	prog := path.Base(args[0])
	switch {
	case readOnly[prog]:
		return ""
	case prog == "git":
		if sub, _, _ := gitSub(args[1:]); !gitKnown[sub] {
			return "git " + sub + ", the guard does not know this git command"
		}
		return ""
	}
	return prog + ", the guard cannot see what it writes"
}
