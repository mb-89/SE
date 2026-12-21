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

// outside is the sentinel rule of a write outside the repository (#2943): the checks manifest declares it, so its
// level is the setting guard.files.outside, default block.
const outside = "files.outside"

// outsideEntry is the entry the op log names for a refusal of the rule outside.
const outsideEntry = "outside the repository"

// rule gives the sentinel rule whose level guard.<name> decides the refusal r (off, warn or block); "" for an entry
// of the lists, which always refuses.
func (r refusal) rule() string {
	if r.module == "files" && r.entry == outsideEntry {
		return outside
	}
	return ""
}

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

// shells run the line after their option -c.
func shells(w string) bool {
	return oneOf("sh bash zsh dash ksh ash mksh", w)
}

// maxDepth bounds the shells within shells the guard reads (sh -c "sh -c '...'").
const maxDepth = 8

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
	commits   bool     // the line runs git commit in this repository: it may add a handover (HND1)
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
	var warned []refusal // the rules at warn the call meets
	// judge refuses r unless its rule is off or warns (#2943); a rule that is off or warns lets the call through
	judge := func(r *refusal) (cli.Answer, bool) {
		if r == nil {
			return cli.Answer{}, false
		}
		switch guardLevel(x, r.rule(), ev.Chat) {
		case "off":
			_, _ = learn.Log(x, "hook", op, "allowed", "guard."+r.rule()+" off: "+r.cause)
			return cli.Answer{}, false
		case "warn":
			warned = append(warned, *r)
			return cli.Answer{}, false
		}
		return refuse(*r), true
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
	if rd.commits { // HND1: a commit adds no handover file
		if ps, err := Handovers(x, "", "HEAD"); err == nil && len(ps) > 0 {
			cause, remedy := HandoverRefusal(ps)
			return refuse(refusal{"git", "git commit", cause, remedy})
		}
	}
	for _, t := range rd.targets {
		if a, ok := judge(write(x, paths, t)); ok {
			return a
		}
	}
	for _, d := range rd.folders { // git's own changes in the repository stay allowed, as without -C
		if _, err := x.Files.Rel(x.Path(d)); err != nil {
			if a, ok := judge(write(x, paths, d)); ok {
				return a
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
	for _, w := range warned {
		found, _ := learn.Log(x, "hook", op, "warned", "module="+w.module, "entry="+w.entry)
		a = a.Warn("guard."+w.rule()+" warns and lets the call through: "+w.cause, w.remedy).Report(found...)
	}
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
		for _, h := range onBranch(x.VCS, rd.hits, release) {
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
// files list paths. Outside it, the repository that holds t judges it (#2943): an SE project by the same files list,
// as its own guard does; any other repository lets it through, as a foreign project does (C13). A folder in no
// repository is allowed in the temp folder, the harness's own folders and the session's working folders. Any other
// write breaks the sentinel rule files.outside (Q16, CR-7 G3), whose level the caller reads.
func write(x sio.IO, paths []entry, t string) *refusal {
	abs := x.Path(t)
	p, err := x.Files.Rel(abs)
	switch {
	case err == nil:
		if e := named(paths, path.Clean(p)); e != nil {
			return pathRefusal(*e, p)
		}
		return nil
	case x.Files.Within(abs, x.Harness.Folders(x.Env)):
		return nil
	}
	if h, ok := x.Files.Holder(abs); ok {
		if e := named(paths, path.Clean(h.Path)); h.SE && e != nil {
			r := pathRefusal(*e, path.Join(h.Top, h.Path))
			r.cause += " (in the SE project " + h.Top + ")"
			return r
		}
		return nil
	}
	if x.Files.Within(abs, x.Harness.WorkFolders(x.Env)) {
		return nil
	}
	return &refusal{"files", outsideEntry, abs + " is outside the repository",
		"write inside the repository or the temp folder, or add the folder to the session as a working folder; " +
			"guard." + outside + " switches the rule to warn or off"}
}

// guardLevel gives the level of the sentinel rule name in the chat (off, warn or block): the setting guard.<name> of
// the chat layer, then of se.yaml, else block. A value that is no level is block (fail closed, DEC-7d). A refusal
// of the lists, with no rule (""), is block.
func guardLevel(x sio.IO, name, chat string) string {
	if name == "" {
		return "block"
	}
	v, _ := state.Read(x, Settings(), chat).Get("guard." + name)
	if s, _ := v.Value.(string); s == "off" || s == "warn" {
		return s
	}
	return "block"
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
		ef := effects(args)
		add(dir, targets) // the shell opens a redirect in its own folder
		add(at, outs)     // time -o
		add(at, ef.writes)
		var trees []tree
		if at != unknownDir {
			for _, l := range ef.links {
				rd.links = append(rd.links, [2]string{join(at, l[0]), join(at, l[1])})
			}
			for _, t := range ef.trees {
				trees = append(trees, tree{join(at, t.dir), t.names, t.untracked})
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
			if at != unknownDir && gitEmpties(args) { // the untracked files git stash --all and git clean -dx take
				trees = append(trees, tree{dir: gitAt, untracked: true})
			}
		}
		for _, t := range gitWrites(args) { // the settings check only: git's own changes elsewhere stay allowed
			if gitAt != unknownDir {
				written = append(written, join(gitAt, t))
			}
		}
		if r := rd.settings(written, astray, trees); r != nil {
			rd.refuse = r
			return false
		}
		for _, f := range ef.fills {
			if at == unknownDir && !path.IsAbs(f) {
				continue // a write the guard cannot place: unguarded already
			}
			if p, ok := rd.rel(join(at, f)); ok && slices.ContainsFunc(rd.paths, func(e entry) bool {
				return reaches(p, inside(e))
			}) && named(rd.paths, p) == nil {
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
		if u := unguarded(args, ef); u != "" {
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
	if sub == "commit" {
		rd.commits = true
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
		g := grammars()[prog]
		if !g.prefix {
			break
		}
		xargs = xargs || prog == "xargs"
		args = args[1:]
		duration := prog == "timeout"
	options:
		for len(args) > 0 {
			opts, n := g.option(args)
			if args[0] == "-" || args[0] == "--" {
				n = 1
			}
			if n > 0 {
				args = args[n:]
				for _, o := range opts {
					switch {
					case o.name == "u" || o.name == "unset":
						delete(vars, o.value)
					case o.name == "S" || o.name == "split-string":
						args = append(strings.Fields(o.value), args...)
					case o.name == "chdir" || prog == "env" && o.name == "C" || prog == "sudo" && o.name == "D":
						chdirs = append(chdirs, o.value)
					case prog == "time" && (o.name == "o" || o.name == "output"):
						outs = append(outs, o.value)
					}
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

// pathRefusal refuses a write to the path p that the entry e names.
func pathRefusal(e entry, p string) *refusal {
	return &refusal{e.module, e.Match, "a write to " + p + ": " + e.Cause, e.Remedy}
}

// inside gives a file the entry e names: its file, or a file in its folder. A file in a folder entry stands as
// chat.yaml, as the chat layers in .se/sessions/ are named (C04).
func inside(e entry) string {
	if strings.HasSuffix(e.Match, "/") {
		return path.Clean(e.Match) + "/chat.yaml"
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

// named gives the entry of the files list paths that the path p of the repository, with its patterns, names: the
// file, or a path in the folder (a match that ends in "/"); nil for none.
func named(paths []entry, p string) *entry {
	parts := strings.Split(p, "/")
	for i, e := range paths {
		m := path.Clean(e.Match)
		k := len(strings.Split(m, "/"))
		if matches(p, m) || strings.HasSuffix(e.Match, "/") && len(parts) >= k && matches(path.Join(parts[:k]...), m) {
			return &paths[i]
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
			if e := named(rd.paths, p); e != nil {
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

// unguarded says why the guard cannot read the simple command args, with what it does ef, or "" when it can.
func unguarded(args []string, ef effect) string {
	prog := path.Base(args[0])
	_, known := grammars()[prog]
	switch {
	case ef.unread != "":
		return ef.unread
	case readOnly(prog) || known || prog == "find" || prog == "se": // se checks its own writes
		return ""
	case prog == "git":
		if sub, _, _ := gitSub(args[1:]); !gitKnown(sub) {
			return "git " + sub + ", the guard does not know this git command"
		}
		return ""
	}
	return prog + ", the guard cannot see what it writes"
}
