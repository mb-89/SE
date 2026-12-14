package checks

import (
	"cmp"
	"encoding/json"
	"errors"
	"maps"
	"path"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/learn"
	"se/internal/state"
)

// refusal is an answer of the door that refuses a tool call: the module and the entry of the list it comes from
// (or the rule of the door's code: "outside the repository"); the op log keeps them, so the retro can count the
// false refusals (C29 use 8, C31).
type refusal struct{ module, entry, cause, remedy string }

// tools gives the hand commands the project's tools replace (C28 use 6, E4.replaced), as entries of the list
// "tools": each follows step.<id>.manual and names its tool.
func tools(x sio.IO) []entry {
	r, err := api.Call(x, "E4.replaced", nil)
	if err != nil {
		return nil
	}
	b, _ := json.Marshal(r)
	var steps []struct {
		Words    []string
		ID, Tool string
	}
	_ = json.Unmarshal(b, &steps)
	var out []entry
	for _, s := range steps {
		w := strings.Join(s.Words, " ")
		out = append(out, entry{Match: w, Do: "step." + s.ID + ".manual", Remedy: s.Tool,
			Cause: w + " is a hand-started step that " + s.Tool + " replaces", module: "tools"})
	}
	return out
}

// manualDefault is the default of a `step.<id>.manual` setting that stepDefaults does not name.
const manualDefault = "allow"

// stepDefaults are the defaults of the step settings the lists name (C04): a hand push of the release branch is
// refused unless the person allows it (F28); a test run outside se test is refused (F29.a, CK3.1).
func stepDefaults() map[string]string {
	return map[string]string{"step.test.manual": "refuse", "step.push-dev.manual": "allow",
		"step.push-release.manual": "refuse"}
}

// releaseBranch is the key of E8's release branch (C04, C32); the guard reads it to find a hand push of it.
const releaseBranch = "release.branch"

// readOnly are the programs that write nothing (but through a redirect, and the options that writes reads).
func readOnly(w string) bool {
	return oneOf("ls cat grep rg head tail wc echo printf pwd true false test [ diff sort uniq cut tr stat file "+
		"which date jq sleep basename dirname cd", w)
}

// reserved are the words of the shell's grammar before a command (if, then, a group's braces); the guard reads the
// command after them.
func reserved(w string) bool {
	return oneOf("! { } if then else elif fi do done while until", w)
}

// quiet are the redirect targets that write no file.
func quiet(w string) bool {
	return oneOf("/dev/null /dev/stdout /dev/stderr /dev/tty", w)
}

// prefixes are programs that run the rest of the line, each with the letters of its short options that take a
// value; the guard strips them and reads the rest.
func prefixes() map[string]string {
	return map[string]string{"env": "uCS", "timeout": "sk", "nohup": "", "nice": "n", "exec": "a",
		"command": "", "builtin": "", "time": "fo", "sudo": "ugCDhprtU", "doas": "uC", "xargs": "IndLPsaE", "stdbuf": "ioe"}
}

// longValue are the long options of the prefixes that take a value in the next word.
func longValue(w string) bool {
	return oneOf("unset chdir split-string signal kill-after adjustment user group max-args max-lines max-procs "+
		"delimiter arg-file eof replace output", w)
}

// shells run the line after their option -c.
func shells(w string) bool {
	return oneOf("sh bash zsh dash ksh ash mksh", w)
}

// maxDepth bounds the shells within shells the guard reads (sh -c "sh -c '...'").
const maxDepth = 8

// oneOf says whether w is one of the words.
func oneOf(words, w string) bool { return slices.Contains(strings.Fields(words), w) }

// reading is what the guard reads in one shell line.
type reading struct {
	refuse    *refusal
	targets   []string    // the files the line writes: absolute, or relative to the call's folder
	folders   []string    // the folders git works in (-C, --work-tree, --git-dir), as targets are given: a write when outside the repository
	links     [][2]string // each link ln, cp or rsync makes and the file it leads to, as targets are given
	paths     []entry     // the files list: the paths it refuses or warns of
	commands  []entry     // the other lists and the project's tools: the commands
	hits      []hit       // the entries the line matched that do not refuse by themselves
	chats     []int       // where each se of the line ends (in runes): the door puts the chat ID after it
	branch    string      // the branch the line switched to (moved), for the git commands after it
	moved     bool
	unguarded []string // "python, the guard cannot see what it writes"
	// rel gives the path in the repository of a path as targets are given; false outside the repository
	rel func(t string) (string, bool)
}

// writeTools are the harness tools that write the file their input names, with the field that names it.
func writeTools() map[string]string {
	return map[string]string{"Write": "file_path", "Edit": "file_path", "MultiEdit": "file_path",
		"NotebookEdit": "notebook_path"}
}

// Guard answers a tool call before it runs (C29): it applies the shell block lists of the installed I/O modules
// (C36 to C39) and logs each refusal and warning with its module and entry (C06, C29 use 8). It reads shell lines (Bash) and the tools that write a file: a write must be in the repository,
// the temp folder or the harness's own folders (Q16, CR-7 G3), and not in the settings area (C04). A shell target
// is taken in its real folder: `~`, `$HOME`, cd, `env -C`, `sudo -D` and `git -C` lead it there. A command it
// cannot read is unguarded: allowed and logged. Any other tool is unguarded: allowed and logged (CR-7 G2). In a
// foreign project, and with no repository, the guard does not fire: it allows every call and writes nothing (C13;
// UC6, Q3).
func Guard(x sio.IO, ev sio.Event) cli.Answer {
	if state.Mode(x) != "SE" {
		return cli.Result("")
	}
	var in map[string]any
	_ = json.Unmarshal([]byte(ev.Args), &in) // an input the guard cannot read: the tool is unguarded
	text := func(k string) string { s, _ := in[k].(string); return s }
	command, file := text("command"), text(writeTools()[ev.Name])
	op := strings.TrimSuffix(ev.Name+": "+command+cmp.Or(file, text("file_path")), ": ")
	var settings state.Layers
	paths, commands, broken := lists(x)
	refuse := func(r refusal) cli.Answer {
		found, _ := learn.Log(x, "hook", op, "refused", "module="+r.module, "entry="+r.entry)
		a := cli.Refuse(r.cause, r.remedy).Report(broken...).Report(found...).Report(settings.Found()...)
		a.Logged = true
		return a
	}
	rel := func(t string) (string, bool) {
		p, err := x.Files.Rel(x.Path(t))
		return p, err == nil
	}
	rd := reading{rel: rel, paths: paths}
	switch {
	case writeTools()[ev.Name] != "" && file != "":
		rd.targets = []string{file}
	case ev.Name == "Bash" && in != nil:
		rd = readIn(command, x.Env, rel, paths, append(commands, tools(x)...))
	default:
		rd.unguarded = []string{ev.Name}
	}
	if rd.refuse != nil {
		return refuse(*rd.refuse)
	}
	for _, t := range rd.targets {
		if r := write(x, paths, t); r != nil {
			return refuse(*r)
		}
	}
	for _, d := range rd.folders { // git's own changes in the repository stay allowed, as without -C
		if _, err := x.Files.Rel(x.Path(d)); err != nil {
			if r := write(x, paths, d); r != nil {
				return refuse(*r)
			}
		}
	}
	for _, l := range rd.links { // E6: a link in the repository to outside it
		_, in := rd.rel(l[0])
		if _, to := rd.rel(l[1]); in && !to {
			return refuse(refusal{"files", "a link to outside the repository", l[0] + " would be a link to " +
				x.Path(l[1]) + ", outside the repository", "copy the file into the repository, or leave it where it is"})
		}
	}
	a := cli.Result("")
	if len(rd.hits) > 0 {
		schema := Settings()
		for _, h := range rd.hits {
			if _, ok := schema[h.Do]; !ok && strings.HasPrefix(h.Do, "step.") {
				schema[h.Do] = manualDefault
			}
		}
		settings = state.Read(x, schema, ev.Chat)
		v, _ := settings.Get(releaseBranch)
		release, _ := v.Value.(string)
		for _, h := range onBranch(x.Git, rd.hits, release) {
			do := h.Do
			if strings.HasPrefix(do, "step.") {
				v, _ := settings.Get(do)
				do, _ = v.Value.(string)
			}
			if do == "refuse" {
				return refuse(refusal{h.module, h.Match, h.Cause, h.Remedy})
			}
			found, _ := learn.Log(x, "hook", op, "warned", "module="+h.module, "entry="+h.Match)
			a = a.Warn(h.Cause, h.Remedy).Report(found...)
		}
	}
	rewrite, err := x.Harness.Door(ev, withChat(command, rd.chats, ev.Chat)) // C29 use 1, C39 door
	if errors.Is(err, sio.ErrNoRewrite) {
		// the door's own answer (C29 use 11): no list can say what a harness cannot do
		return refuse(refusal{"harness", "no rewrite", "this harness cannot give the chat ID to a shell call",
			"run SE's commands through the tools of se mcp"})
	}
	a = settings.Tell(a.Report(broken...).Report(unguardedLog(x, op, rd.unguarded)...))
	a.Input = rewrite
	return a
}

// onBranch gives the hits that stand: an entry with no branch, and an entry with {dev} or {release} whose git
// command writes that branch: the default branch, found as se push dev finds it (C29 use 10), or the release branch
// rel. The cause of such a hit names the command and the branch. With no default branch known, no {dev} entry
// stands: se push dev refuses then.
func onBranch(g sio.VersionControl, hits []hit, rel string) []hit {
	var out []hit
	def, cur, read := "", "", false
	for _, h := range hits {
		if h.branch == "" {
			out = append(out, h)
			continue
		}
		if !read {
			if d, _, err := g.DefaultBranch(); err == nil {
				def = d
			}
			cur, _ = g.Branch()
			read = true
		}
		on := cur
		if h.moved {
			on = h.on
		}
		cmd := strings.Join(h.words, " ")
		switch {
		case h.branch == relBranch && slices.ContainsFunc(h.names, func(n string) bool {
			// a pattern (--all, --mirror, a glob) writes the release branch only when it is there
			return writesBranch(n, rel, on) && (!strings.ContainsAny(n, "*?[") || hasBranch(g, rel))
		}):
			h.Cause += ": " + cmd + " writes " + rel + ", the release branch"
			out = append(out, h)
		case h.branch == devBranch && def != "" && slices.ContainsFunc(h.names, func(n string) bool { return writesBranch(n, def, on) }):
			h.Cause += ": " + cmd + " writes " + def + ", the default branch"
			out = append(out, h)
		}
	}
	return out
}

// hasBranch says whether the branch b is there.
func hasBranch(g sio.VersionControl, b string) bool {
	_, err := g.Log("refs/heads/" + b)
	return err == nil
}

// unguardedLog logs each part of the call op that the guard could not read (C29) and gives the findings of the log.
func unguardedLog(x sio.IO, op string, unguarded []string) []api.Finding {
	var out []api.Finding
	for _, u := range unguarded {
		found, _ := learn.Log(x, "hook", op, "allowed", "unguarded: "+u)
		out = append(out, found...)
	}
	return out
}

// write checks a write of the file t, absolute or relative to the call's folder: in the repository, against the
// files list paths; outside it, only in the temp folder or the harness's own folders. The rule outside the
// repository is the door's code (Q16, CR-7 G3): no path of the list can say it.
func write(x sio.IO, paths []entry, t string) *refusal {
	abs := x.Path(t)
	p, err := x.Files.Rel(abs)
	switch {
	case err == nil:
		if e := pathEntry(paths, p); e != nil {
			return pathRefusal(*e, p)
		}
		return nil
	case x.Files.Within(abs, x.Harness.Folders(x.Env)):
		return nil
	}
	return &refusal{"files", "outside the repository", abs + " is outside the repository",
		"write inside the repository or the temp folder"}
}

// readIn reads a shell line against the files list paths and the command entries, each simple command with the
// variables set before it in the line and the known environment; rel places a path in the repository. A command the
// guard cannot read is unguarded.
func readIn(line string, env map[string]string, rel func(string) (string, bool), paths, commands []entry) reading {
	rd := reading{rel: rel, paths: paths, commands: commands}
	vars := maps.Clone(env)
	if vars == nil {
		vars = map[string]string{}
	}
	rd.line(line, vars, "", 0)
	return rd
}

// line reads a shell line into rd. dir is the folder the line runs in, relative to the call's folder ("" for that
// folder, unknownDir after a cd the guard cannot follow); depth counts the shells (-c) and evals around it. It
// answers false when a refusal ends the reading.
func (rd *reading) line(line string, vars map[string]string, dir string, depth int) bool {
	cmds, err := split(line)
	if err != nil {
		rd.unguarded = append(rd.unguarded, err.Error())
		return true
	}
	lookup := func(n string) (string, bool) {
		v, ok := vars[n]
		return v, ok
	}
	type frame struct {
		dir  string
		vars map[string]string
	}
	var subshells []frame // the folder and the variables before each open subshell: they come back at its end
	for _, c := range cmds {
		if n := len(subshells); c.sub > 0 {
			subshells = append(subshells, frame{dir, maps.Clone(vars)})
			continue
		} else if c.sub < 0 {
			if n > 0 {
				dir, vars, subshells = subshells[n-1].dir, subshells[n-1].vars, subshells[:n-1]
			}
			continue
		}
		words := c.words
		for len(words) > 0 {
			n, _, ok := assignment(words[0])
			if !ok {
				break
			}
			if v, ok := expand(words[0], lookup); ok {
				vars[n] = v[len(n)+1:]
			} else {
				delete(vars, n)
			}
			words = words[1:]
		}
		var args []string
		lost := false // a cd to a folder the guard cannot read
		for _, w := range words {
			v, ok := expand(w, lookup)
			if !ok {
				rd.unguarded = append(rd.unguarded, "an unknown variable or substitution in "+w)
				args, lost = nil, words[0] == "cd"
				break
			}
			args = append(args, v)
		}
		var targets []string
		for _, t := range c.redirects {
			v, ok := expand(t, lookup)
			switch {
			case !ok:
				rd.unguarded = append(rd.unguarded, "a write to "+t+", the guard cannot read the target")
			case !quiet(v):
				targets = append(targets, v)
			}
		}
		for len(args) > 0 && reserved(args[0]) {
			args = args[1:]
		}
		args, chdirs, outs, xargs := strip(args, vars)
		at := dir // the folder the command runs in: env -C and sudo -D move it for the command alone
		for _, d := range chdirs {
			at = cd(at, []string{d}, "")
		}
		if xargs && len(args) > 0 && !readOnly(path.Base(args[0])) {
			rd.unguarded = append(rd.unguarded, "xargs "+path.Base(args[0])+", the guard cannot see the arguments xargs adds")
		}
		var written, astray []string // the files the command writes; those after a cd the guard cannot follow
		add := func(base string, ts []string) {
			for _, t := range ts {
				switch {
				case path.IsAbs(t):
					t = path.Clean(t)
				case base == unknownDir:
					rd.unguarded = append(rd.unguarded, "a write to "+t+" after a cd the guard cannot follow")
					astray = append(astray, t)
					continue
				default:
					t = path.Join(base, t)
				}
				rd.targets = append(rd.targets, t)
				written = append(written, t)
			}
		}
		add(dir, targets) // the shell opens a redirect in its own folder
		add(at, outs)     // time -o
		add(at, writes(args))
		for _, l := range linked(args) {
			if at != unknownDir {
				rd.links = append(rd.links, [2]string{join(at, l[0]), join(at, l[1])})
			}
		}
		gitAt, moved := gitFolder(at, args)
		if len(args) > 0 && path.Base(args[0]) == "git" {
			writesIn := gitWritesIn(args)
			switch {
			case moved && gitAt == unknownDir:
				rd.unguarded = append(rd.unguarded, "git -C, the guard cannot follow the folder")
			case moved && writesIn:
				rd.folders = append(rd.folders, gitAt)
			}
			for _, p := range gitPlaces(args, vars) {
				if writesIn && (path.IsAbs(p) || gitAt != unknownDir) {
					rd.folders = append(rd.folders, join(gitAt, p))
				}
			}
			ts, why := gitTargets(args, vars)
			add(gitAt, ts)
			if why != "" {
				rd.unguarded = append(rd.unguarded, why)
			}
			if _, in := rd.rel(gitAt); in { // a git command in this repository
				rd.git(args, vars)
			}
		}
		for _, t := range gitWrites(args) { // the settings check only: git's own changes elsewhere stay allowed
			if gitAt != unknownDir {
				written = append(written, join(gitAt, t))
			}
		}
		if r := rd.settings(written, astray, trees(at, args)); r != nil {
			rd.refuse = r
			return false
		}
		for _, f := range fills(args) {
			if at == unknownDir && !path.IsAbs(f) {
				continue // a write the guard cannot place: unguarded already
			}
			if p, ok := rd.rel(join(at, f)); ok && slices.ContainsFunc(rd.paths, func(e entry) bool {
				return reaches(p, inside(e))
			}) && rd.named(p) == nil {
				rd.unguarded = append(rd.unguarded, path.Base(args[0])+" into "+p+", the guard cannot see which files it writes")
			}
		}
		if k := len(c.words) - len(args); depth == 0 && len(args) > 0 && path.Base(args[0]) == "se" && k >= 0 {
			if v, ok := expand(c.words[k], lookup); ok && v == args[0] {
				rd.chats = append(rd.chats, c.ends[k])
			}
		}
		if len(args) == 0 {
			if lost {
				dir = unknownDir
			}
			continue
		}
		if args[0] == "cd" {
			dir = cd(dir, args[1:], vars["HOME"])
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
		if inner, ok := wrapped(args); ok {
			if depth == maxDepth {
				rd.unguarded = append(rd.unguarded, args[0]+", nested too deep for the guard")
			} else if !rd.line(inner, maps.Clone(vars), at, depth+1) {
				return false
			}
			continue
		}
		for _, e := range rd.commands {
			ok, branch, rest := match(e.Match, args, vars)
			e = told(e, rest)
			switch {
			case !ok || branch != "": // a branch entry: git reads it
			case e.Do == "refuse":
				rd.refuse = &refusal{e.module, e.Match, e.Cause, e.Remedy}
				return false
			default:
				rd.hits = append(rd.hits, hit{entry: e, words: args})
			}
		}
		if u := unguarded(args); u != "" {
			rd.unguarded = append(rd.unguarded, u)
		}
	}
	return true
}

// withChat gives the shell line with ` --chat <chat>` after each se that ends at one of the places (CR-13 #815): se
// reads it as the agent's chat; every other command stays as it was typed, so the person's permission rules of the
// harness still read it. Inside sh -c or eval the door cannot place it: such an se runs as the person's.
func withChat(line string, at []int, chat string) string {
	if chat == "" {
		return line
	}
	rs := []rune(line)
	for i := len(at) - 1; i >= 0; i-- {
		rs = slices.Insert(rs, at[i], []rune(" --chat "+shellWord(chat))...)
	}
	return string(rs)
}

// shellWord gives s as one shell word: as it is when it has only safe characters, else in single quotes.
func shellWord(s string) string {
	if strings.Trim(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_.") == "" {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// git reads a git command in the repository: the entries with {dev} or {release} it matches, with the branches it
// writes, and the branch it switches to.
func (rd *reading) git(args []string, vars map[string]string) {
	sub, rest, _ := gitSub(args[1:])
	names := landed(sub, rest)
	for _, e := range rd.commands {
		if ok, branch, _ := match(e.Match, args, vars); ok && branch != "" && len(names) > 0 {
			rd.hits = append(rd.hits, hit{entry: e, words: args, branch: branch, names: names, on: rd.branch, moved: rd.moved})
		}
	}
	if b, ok := switched(sub, rest); ok {
		rd.branch, rd.moved = b, true
	}
}

// wrapped gives the line that a shell runs with -c, or that eval runs.
func wrapped(args []string) (string, bool) {
	prog := path.Base(args[0])
	if prog == "eval" {
		return strings.Join(args[1:], " "), true
	}
	if !shells(prog) {
		return "", false
	}
	c := false
	for i := 1; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-o" || a == "+o" || a == "-O" || a == "+O" || a == "--rcfile" || a == "--init-file":
			i++
		case strings.HasPrefix(a, "--"):
		case len(a) > 1 && (a[0] == '-' || a[0] == '+'):
			c = c || a[0] == '-' && strings.ContainsRune(a, 'c')
		default:
			return a, c // a script file without -c: the guard cannot read it
		}
	}
	return "", false
}

// strip removes the prefixes (env, timeout, xargs, exec, sudo and the like) with their options,
// assignments and the duration of timeout. The assignments go into vars; `env -u` removes one; `env -S` splits
// its string into the words of the command. chdirs are the folders `env -C` and `sudo -D` (--chdir) move the
// command to, in their order; outs are the files `time -o` (--output) writes; xargs says xargs runs the command,
// with more arguments.
func strip(args []string, vars map[string]string) (rest, chdirs, outs []string, xargs bool) {
	for len(args) > 0 {
		prog := path.Base(args[0])
		takes, ok := prefixes()[prog]
		if !ok {
			break
		}
		xargs = xargs || prog == "xargs"
		args = args[1:]
		duration := prog == "timeout"
	options:
		for len(args) > 0 {
			name, value, n := option(args, takes)
			if n > 0 {
				args = args[n:]
				switch {
				case name == "u" || name == "unset":
					delete(vars, value)
				case name == "S" || name == "split-string":
					args = append(strings.Fields(value), args...)
				case name == "chdir" || prog == "env" && name == "C" || prog == "sudo" && name == "D":
					chdirs = append(chdirs, value)
				case prog == "time" && (name == "o" || name == "output"):
					outs = append(outs, value)
				}
				continue
			}
			k, v, isSet := assignment(args[0])
			switch {
			case isSet:
				vars[k] = v
			case duration:
				duration = false
			default:
				break options // the program
			}
			args = args[1:]
		}
	}
	return args, chdirs, outs, xargs
}

// option reads the option at the start of args: its name, its value when it takes one (a short option letter in
// takes, a long option in longValue or with "="), and the number of words it fills; 0 when args[0] is no option.
func option(args []string, takes string) (name, value string, n int) {
	a := args[0]
	next := func() (string, int) {
		if len(args) > 1 {
			return args[1], 2
		}
		return "", 1
	}
	switch {
	case a == "-" || a == "--":
		return "", "", 1
	case strings.HasPrefix(a, "--"):
		name, v, inline := strings.Cut(a[2:], "=")
		if inline {
			return name, v, 1
		}
		if longValue(name) {
			v, n = next()
			return name, v, n
		}
		return name, "", 1
	case strings.HasPrefix(a, "-"):
		for i := 1; i < len(a); i++ {
			if strings.IndexByte(takes, a[i]) >= 0 {
				if i+1 < len(a) {
					return a[i : i+1], a[i+1:], 1
				}
				v, n := next()
				return a[i : i+1], v, n
			}
		}
		return a[1:], "", 1
	}
	return "", "", 0
}

// unknownDir is the folder of a line after a cd the guard cannot follow (cd -, cd with no HOME known).
const unknownDir = "?"

// cd gives the folder after `cd args` from dir; home is HOME, where cd with no folder goes ("" unknown).
func cd(dir string, args []string, home string) string {
	for len(args) > 0 && (args[0] == "-P" || args[0] == "-L" || args[0] == "-e" || args[0] == "--") {
		args = args[1:]
	}
	if len(args) == 0 {
		args = []string{cmp.Or(home, "-")}
	}
	switch {
	case args[0] == "-" || dir == unknownDir && !path.IsAbs(args[0]):
		return unknownDir
	case path.IsAbs(args[0]):
		return path.Clean(args[0])
	}
	return path.Join(dir, args[0])
}

// writers are the programs that write the files they name, each with the letters of its short options that take a
// value (C04 error 3; E6: the last argument, -t, sed -i).
func writers() map[string]string {
	return map[string]string{"cp": "St", "mv": "St", "ln": "St", "install": "gmoSt", "rsync": "efBMT",
		"tee": "", "sed": "efl", "dd": "", "truncate": "sr", "rm": "", "shred": "ns", "touch": "drt", "mkdir": "m",
		"rmdir": "", "chmod": "", "chown": "", "chgrp": ""}
}

// writerLong are the long options of the writers that take a value in the next word.
func writerLong(w string) bool {
	return oneOf("suffix target-directory group mode owner rsh filter exclude include temp-dir expression file "+
		"line-length size reference iterations random-source", w)
}

// writes gives the files a command writes or removes: the destination of cp, mv, ln, install and rsync (the last
// argument, a file of the same name in a folder destination, or the files in the -t folder), the sources mv
// removes, the files of tee, sed -i, truncate, rm, shred, touch, mkdir, rmdir, chmod, chown and chgrp, the of=
// file of dd, `sort -o <file>` and the output file of `uniq <in> <out>`.
func writes(args []string) []string {
	if len(args) == 0 {
		return nil
	}
	prog := path.Base(args[0])
	if takes, ok := writers()[prog]; ok {
		out := written(prog, takes, args[1:])
		if prog == "sed" {
			files, _ := sed(args[1:])
			out = append(out, files...)
		}
		return out
	}
	switch prog {
	case "curl":
		return curl(args[1:])
	case "wget":
		files, into := wget(args[1:])
		return appendSome(files, into)
	case "tar":
		files, into := tar(args[1:])
		return appendSome(files, into)
	case "unzip":
		return appendSome(nil, unzip(args[1:]))
	case "find":
		f := found(args)
		if f.del {
			return append(f.starts, f.files...)
		}
		return f.files
	case "sort", "uniq":
	default:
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

// appendSome appends to list each word that is not "".
func appendSome(list []string, words ...string) []string {
	for _, w := range words {
		if w != "" {
			list = append(list, w)
		}
	}
	return list
}

// written gives the files the writer prog writes with the arguments args; takes are its short options with a value.
func written(prog, takes string, args []string) []string {
	var plain []string
	folder, inPlace, script, dirs := "", false, false, false
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			plain = append(plain, args[i+1:]...)
			i = len(args)
		case prog == "dd":
			if f, ok := strings.CutPrefix(a, "of="); ok {
				return []string{f}
			}
		case prog == "sed" && (a == "--in-place" || strings.HasPrefix(a, "--in-place=")):
			inPlace = true
		case prog == "sed" && len(a) > 1 && a[0] == '-' && a[1] != '-':
			// a cluster of short options: i takes the rest as a suffix; e, f, l take the rest or the next word
			for j := 1; j < len(a); j++ {
				if a[j] == 'i' {
					inPlace = true
					break
				}
				if strings.IndexByte(takes, a[j]) >= 0 {
					script = script || a[j] != 'l'
					if j+1 == len(a) {
						i++
					}
					break
				}
			}
		case strings.HasPrefix(a, "-") && a != "-":
			name, value, n := writerOption(args[i:], takes)
			i += n - 1
			switch name {
			case "t", "target-directory":
				folder = value
			case "expression", "file":
				script = true
			case "d", "directory":
				dirs = prog == "install"
			}
		default:
			plain = append(plain, a)
		}
	}
	switch {
	case dirs || oneOf("tee truncate rm shred touch mkdir rmdir", prog):
		return plain
	case oneOf("chmod chown chgrp", prog):
		if len(plain) > 0 {
			plain = plain[1:] // the mode or the owner
		}
		return plain
	case prog == "sed":
		if !inPlace {
			return nil
		}
		if !script && len(plain) > 0 {
			plain = plain[1:] // the script
		}
		return plain
	case prog == "dd":
		return nil
	}
	sources, dest := plain, folder
	if folder == "" {
		if len(plain) == 0 {
			return nil
		}
		sources, dest = plain[:len(plain)-1], plain[len(plain)-1]
		if prog == "ln" && len(plain) == 1 {
			sources, dest = plain, "."
		}
	}
	out := []string{dest}
	c := path.Clean(dest)
	if folder != "" || c == "." || c == ".." || strings.HasSuffix(dest, "/") || strings.HasSuffix("/"+c, "/.se/sessions") {
		for _, s := range sources {
			out = append(out, path.Join(dest, path.Base(s)))
		}
	}
	if prog == "mv" {
		out = append(out, sources...)
	}
	return out
}

// writerOption reads the option at the start of args as option does, with the long options of the writers.
func writerOption(args []string, takes string) (name, value string, n int) {
	if a := args[0]; strings.HasPrefix(a, "--") && !strings.Contains(a, "=") && writerLong(a[2:]) {
		if len(args) > 1 {
			return a[2:], args[1], 2
		}
		return a[2:], "", 1
	}
	return option(args, takes)
}

// pathEntry gives the entry of the files list that names the path p of the repository: the file, or a path in the
// folder (a match that ends in "/"); nil for none.
func pathEntry(paths []entry, p string) *entry {
	p = path.Clean(p)
	for i, e := range paths {
		m := path.Clean(e.Match)
		if p == m || strings.HasSuffix(e.Match, "/") && strings.HasPrefix(p, m+"/") {
			return &paths[i]
		}
	}
	return nil
}

// pathRefusal refuses a write to the path p that the entry e names.
func pathRefusal(e entry, p string) *refusal {
	return &refusal{e.module, e.Match, "a write to " + p + ": " + e.Cause, e.Remedy}
}

// inside gives a file the entry e names: its file, or a file in its folder. A file in a folder entry stands as
// chat.toml, as the chat layers in .se/sessions/ are named (C04).
func inside(e entry) string {
	if strings.HasSuffix(e.Match, "/") {
		return path.Clean(e.Match) + "/chat.toml"
	}
	return path.Clean(e.Match)
}

// matches says whether the path p, which may hold the patterns of the shell (* ? [ ]), names the path q.
func matches(p, q string) bool {
	if p == q {
		return true
	}
	ok, _ := path.Match(p, q)
	return ok && strings.ContainsAny(p, "*?[")
}

// named gives the entry of the files list that the path p of the repository, with its patterns, names; nil for
// none.
func (rd *reading) named(p string) *entry {
	parts := strings.Split(p, "/")
	for i, e := range rd.paths {
		m := path.Clean(e.Match)
		k := len(strings.Split(m, "/"))
		if matches(p, m) || strings.HasSuffix(e.Match, "/") && len(parts) >= k && matches(path.Join(parts[:k]...), m) {
			return &rd.paths[i]
		}
	}
	return nil
}

// reaches says whether the path p, with its patterns, names the path q of the repository or a folder above it.
func reaches(p, q string) bool {
	parts := strings.Split(q, "/")
	for k := 0; k <= len(parts); k++ {
		if matches(p, cmp.Or(path.Join(parts[:k]...), ".")) {
			return true
		}
	}
	return false
}

// settings refuses a write to a path of the files list (C04 error 3): of the files written (as targets are given,
// with the shell's patterns); of the files written after a cd the guard cannot follow, whose folder may be the root
// (any such path there); of the files a removal of whole folders may take (rm, mv, find -delete and the like: the
// folders that hold the paths, and their name tests). A file entry is a tracked file: a removal of untracked files
// leaves it; a folder entry holds local files (C41).
func (rd *reading) settings(written, astray []string, trees []tree) *refusal {
	for _, t := range written {
		if p, ok := rd.rel(t); ok {
			if e := rd.named(p); e != nil {
				return pathRefusal(*e, p)
			}
		}
	}
	for _, t := range astray {
		c := path.Clean(t)
		for _, e := range rd.paths {
			m := path.Clean(e.Match)
			if !strings.HasSuffix(e.Match, "/") && path.Base(c) == path.Base(m) ||
				strings.HasSuffix(e.Match, "/") && strings.Contains("/"+c+"/", "/"+m+"/") {
				return pathRefusal(e, t)
			}
		}
	}
	for _, tr := range trees {
		p, ok := rd.rel(tr.dir)
		if !ok {
			continue
		}
		for _, e := range rd.paths {
			in := inside(e)
			folder := strings.HasSuffix(e.Match, "/")
			if reaches(p, in) && tr.takes(path.Base(in)) && (folder || !tr.untracked) {
				return pathRefusal(e, e.Match)
			}
		}
	}
	return nil
}

// unguarded says why the guard cannot read a simple command, or "" when it can.
func unguarded(args []string) string {
	prog := path.Base(args[0])
	_, writer := writers()[prog]
	switch {
	case prog == "find":
		return found(args).unread
	case prog == "sed":
		_, why := sed(args[1:])
		return why
	case runs(args) != "":
		return runs(args)
	case readOnly(prog) || writer || fetchers(prog) || prog == "se": // se checks its own writes
		return ""
	case prog == "git":
		if sub, _, _ := gitSub(args[1:]); !gitKnown(sub) {
			return "git " + sub + ", the guard does not know this git command"
		}
		return ""
	}
	return prog + ", the guard cannot see what it writes"
}
