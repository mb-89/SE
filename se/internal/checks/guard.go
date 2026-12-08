package checks

import (
	_ "embed"
	"encoding/json"
	"maps"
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
	Words    []string
	ID, Tool string
}

//go:embed replaced.json
var replacedData []byte

// replaced is the map of replaced commands (C29), data in replaced.json.
func replaced() []step {
	var m struct{ Steps []step }
	_ = json.Unmarshal(replacedData, &m) // the embedded file; TestReplaced reads it
	return m.Steps
}

// manualDefault is the default of every `step.<id>.manual` setting.
const manualDefault = "allow"

// readOnly are the programs that write nothing (but through a redirect, and the options that writes reads).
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
// Built so far: shell commands without write targets but the settings area, `se config set` (C04), and the
// Write and Edit tools on the settings area. Not built yet (answered as such): other write targets.
func Guard(x sio.IO, ev sio.Event) cli.Answer {
	var in struct {
		Command string `json:"command"`
		Path    string `json:"file_path"`
	}
	if json.Unmarshal([]byte(ev.Args), &in) != nil {
		return cli.Stub
	}
	op := ev.Name + ": " + in.Command + in.Path
	se := state.Mode(x.Files) == "SE"
	refuse := func(r refusal) cli.Answer {
		if se {
			_ = learn.Log(x, "hook", op, "refused", "rule="+r.rule)
		}
		return cli.Refuse(r.cause, r.remedy)
	}
	switch {
	case (ev.Name == "Write" || ev.Name == "Edit" || ev.Name == "MultiEdit") && in.Path != "":
		p, ok := inRepo(in.Path, ev.Cwd)
		if !ok {
			return refuse(refusal{"Q16", in.Path + " is outside the repository", "write inside the repository " + ev.Cwd})
		}
		if r := settingsWrite([]string{p}); r != nil {
			return refuse(*r)
		}
		return cli.Stub
	case ev.Name != "Bash":
		return cli.Stub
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
	var settings state.Layers
	if len(rd.steps) > 0 {
		settings = state.Read(x, Settings(), ev.Chat)
	}
	for _, s := range rd.steps {
		what := strings.Join(s.Words, " ") + " is a hand-started step that " + s.Tool + " replaces (F28)"
		key := "step." + s.ID + ".manual"
		if v, _ := settings.Get(key); v.Value == "refuse" {
			return refuse(refusal{key, what, s.Tool})
		}
		a = a.Warn(what, s.Tool)
	}
	for _, u := range rd.unguarded {
		_ = learn.Log(x, "hook", op, "allowed", "unguarded: "+u)
	}
	return a
}

// inRepo gives the path p of a tool call relative to the repository, the working folder cwd of the call (the
// folder se runs in). An absolute path with no cwd known is taken as inside. ok is false outside the repository.
func inRepo(p, cwd string) (string, bool) {
	if path.IsAbs(p) {
		if cwd == "" {
			return p, true
		}
		rel, ok := strings.CutPrefix(path.Clean(p), strings.TrimSuffix(path.Clean(cwd), "/")+"/")
		return rel, ok || path.Clean(p) == path.Clean(cwd)
	}
	q := path.Clean(p)
	return q, q != ".." && !strings.HasPrefix(q, "../")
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
	vars := maps.Clone(env)
	if vars == nil {
		vars = map[string]string{}
	}
	lookup := func(n string) (string, bool) {
		v, ok := vars[n]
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
		var targets []string
		for _, t := range c.redirects {
			v, ok := expand(t, lookup)
			switch {
			case !ok:
				rd.notBuilt = true
			case !quiet[v]:
				targets = append(targets, v)
			}
		}
		args = strip(args, vars)
		targets = append(targets, writes(args)...)
		if r := settingsWrite(targets); r != nil {
			rd.refuse = r
			return rd
		}
		if len(targets) > 0 {
			rd.notBuilt = true
		}
		if len(args) == 0 {
			continue
		}
		if args[0] == "export" {
			for _, a := range args[1:] {
				if n, v, ok := assignment(a); ok {
					vars[n] = v
				}
			}
			continue
		}
		if r := rules(args, vars); r != nil {
			rd.refuse = r
			return rd
		}
		if notBuilt[path.Base(args[0])] {
			rd.notBuilt = true
		}
		for _, s := range replaced() {
			n := len(s.Words)
			if len(args) >= n && path.Base(args[0]) == s.Words[0] && slices.Equal(args[1:n], s.Words[1:]) {
				rd.steps = append(rd.steps, s)
			}
		}
		if u := unguarded(args); u != "" {
			rd.unguarded = append(rd.unguarded, u)
		}
	}
	return rd
}

// strip removes the prefixes (env, timeout, nohup, nice) with their options, assignments and durations. The
// assignments go into vars.
func strip(args []string, vars map[string]string) []string {
	for len(args) > 0 && prefixes[path.Base(args[0])] {
		args = args[1:]
		for len(args) > 0 {
			n, v, isSet := assignment(args[0])
			if isSet {
				vars[n] = v
			}
			if !strings.HasPrefix(args[0], "-") && !isSet && strings.Trim(args[0], "0123456789.smhd") != "" {
				break
			}
			args = args[1:]
		}
	}
	return args
}

// writes gives the files that the read-only programs write through an option: `sort -o <file>` and the output
// file of `uniq <in> <out>`.
func writes(args []string) []string {
	if len(args) == 0 {
		return nil
	}
	prog := path.Base(args[0])
	if prog != "sort" && prog != "uniq" {
		return nil
	}
	var out, plain []string
	for i := 1; i < len(args); i++ {
		a := args[i]
		next := func() string {
			if i+1 < len(args) {
				i++
				return args[i]
			}
			return ""
		}
		switch {
		case a == "--":
			plain = append(plain, args[i+1:]...)
			i = len(args)
		case strings.HasPrefix(a, "--"):
			// a long option, or a unique start of one, with its value after "=" or in the next word
			name, v, inline := strings.Cut(a[2:], "=")
			takes := func(opts ...string) bool {
				return slices.ContainsFunc(opts, func(o string) bool { return strings.HasPrefix(o, name) })
			}
			switch {
			case prog == "sort" && takes("output") && inline:
				out = append(out, v)
			case prog == "sort" && takes("output"):
				out = append(out, next())
			case !inline && (prog == "uniq" && takes("skip-fields", "skip-chars", "check-chars") ||
				prog == "sort" && takes("key", "field-separator", "buffer-size", "temporary-directory")):
				next()
			}
		case prog == "sort" && strings.HasPrefix(a, "-"):
			// a cluster of short options: o takes the rest or the next word as the file; k, t, S, T take theirs
			if j := strings.IndexAny(a, "oktST"); j > 0 && a[j] == 'o' {
				if j+1 < len(a) {
					out = append(out, a[j+1:])
				} else {
					out = append(out, next())
				}
			} else if j > 0 && j+1 == len(a) {
				next()
			}
		case prog == "uniq" && (a == "-f" || a == "-s" || a == "-w"):
			next()
		case strings.HasPrefix(a, "-") && a != "-":
		default:
			plain = append(plain, a)
		}
	}
	if prog == "uniq" && len(plain) > 1 {
		out = append(out, plain[1])
	}
	return out
}

// settingsWrite refuses a write to a settings file, se.toml or a chat file in .se/sessions/ (C04 error 3): only
// se config writes them.
func settingsWrite(targets []string) *refusal {
	for _, t := range targets {
		c := path.Clean(t)
		if path.Base(c) == "se.toml" || strings.Contains("/"+c, "/.se/sessions/") {
			return &refusal{"C04", "a write to " + t + " changes the settings outside se config (C04)",
				"tell the person to type /se-config set <key> <value>"}
		}
	}
	return nil
}

// skipsHooks is the refusal of a way to skip the pre-push hook (A8).
func skipsHooks(how string) *refusal {
	return &refusal{"A8", how + " skips the landing checks (A8)", "se land"}
}

// hooksPath says whether a config key is core.hooksPath (git keys ignore letter case).
func hooksPath(key string) bool { return strings.EqualFold(key, "core.hooksPath") }

// rules gives the refusal of a simple command with the variables in force, or nil.
func rules(args []string, vars map[string]string) *refusal {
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
		if k, _, _ := strings.Cut(c, "="); hooksPath(k) {
			return skipsHooks("git -c core.hooksPath")
		}
	}
	for _, n := range slices.Sorted(maps.Keys(vars)) {
		v := vars[n]
		if strings.HasPrefix(n, "GIT_CONFIG_KEY_") && hooksPath(v) ||
			n == "GIT_CONFIG_PARAMETERS" && strings.Contains(strings.ToLower(v), "core.hookspath") {
			return skipsHooks(n + " with core.hooksPath")
		}
	}
	switch sub {
	case "push":
		// git takes a unique start of a long option (--no-verif); a start that is not unique fails in git
		for _, a := range rest {
			if len(a) > len("--no-") && strings.HasPrefix("--no-verify", a) {
				return skipsHooks("--no-verify")
			}
		}
	case "config":
		// a value after the key sets it; the key alone reads it
		for i, a := range rest {
			if hooksPath(a) && slices.ContainsFunc(rest[i+1:], func(w string) bool { return !strings.HasPrefix(w, "-") }) {
				return skipsHooks("git config core.hooksPath")
			}
		}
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
