// Package checks is E6 Checks.
package checks

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/checks/codefile"
	"se/internal/checks/issuerefs"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcs/gitwords"
	"se/internal/items"
	"se/internal/learn/retro"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/resolve/spelling"
	"se/internal/state"
)

// Check is `se check` (C17): `se check <path>...`, `se check --changed` (every file changed since the last
// checkpoint) or `se check --all` (every file of the tree: committed, and untracked but not ignored). With
// `--release` it reads the project settings and the defaults only, never a chat's (Q9: E8 at release). A relative
// path is the working folder's. A path outside the repository, or one that is not there, is refused (a file that is
// gone with open findings is checked: they close). A folder stands for the files below it, and the ID of a rule
// narrows the answer to its findings: of every file, or of the paths named with it. Many findings come as a count per rule
// (grouped). `se check --trace` tells what each requirement stands at (traceCheck), and `se check --cost` what each rule costs (Costs). One path that no check reads is not built yet.
func Check(x sio.IO, args []string) cli.Answer {
	const usage = "se check <path>, se check <rule> [<path>], se check --changed, se check --all [--release], se check --trace or se check --cost"
	if len(args) > 0 && args[0] == "--trace" {
		return traceCheck(x, args[1:])
	}
	if len(args) == 1 && args[0] == "--cost" {
		return Costs(x)
	}
	var paths, rules []string
	var changed, all, release, folder bool
	for _, a := range args {
		switch a {
		case "--changed":
			changed = true
		case "--all":
			all = true
		case "--release":
			release = true
		default:
			if strings.HasPrefix(a, "-") {
				return cli.Refuse(errid.CliUsage, "unknown option "+a, usage)
			}
			if levels()[a] != "" { // the ID of a rule: only its findings
				rules = append(rules, a)
				continue
			}
			p, err := x.Files.Rel(x.Path(a))
			if err != nil {
				return cli.Refuse(errid.ChecksOutside, err.Error(), "check a file of the repository: "+usage)
			}
			paths = append(paths, p)
		}
	}
	all = all || len(rules) > 0 && !changed && len(paths) == 0
	if n := len(slices.DeleteFunc([]bool{changed, all, len(paths) > 0}, func(b bool) bool { return !b })); n != 1 {
		return cli.Refuse(errid.CliUsage, "name the files to check once", usage)
	}
	for _, p := range slices.Clone(paths) {
		_, unread := x.Files.Read(p)
		if unread == nil {
			continue
		}
		if isDir(x.Files, p) {
			tree, err := Tree(x.VCS)
			if err != nil {
				return cli.Fail(errid.VcGit, "cannot list the files to check ("+gitwords.Line(err)+")", "se check <path>")
			}
			folder = true
			paths = slices.DeleteFunc(paths, func(q string) bool { return q == p })
			for _, q := range tree {
				if p == "." || strings.HasPrefix(q, p+"/") {
					paths = append(paths, q)
				}
			}
			continue
		}
		if !errors.Is(unread, sio.ErrNotFound) {
			continue
		}
		o, err := openAt(x, "", p)
		if err != nil {
			return cli.Fail(errid.ChecksFindings, "cannot read the open findings ("+err.Error()+")", "se check "+p+" again")
		}
		if len(o.Findings) == 0 {
			return cli.Refuse(errid.ChecksFileUnknown, "no file "+p, nearest(x, p, usage))
		}
	}
	var err error
	switch {
	case changed:
		paths, err = sinceCheckpoint(x)
	case all:
		paths, err = Tree(x.VCS)
	}
	if err != nil {
		return cli.Fail(errid.VcGit, "cannot list the files to check ("+gitwords.Line(err)+")", "se check <path>")
	}
	chat := x.Harness.Caller(x.Env).Chat
	if release {
		chat = ""
	}
	run := Paths
	if all {
		run = Whole
	}
	var res Result
	if len(paths) > 0 || all { // no path stands for every path
		res, err = run(x, chat, paths)
	}
	if err == nil && len(paths) > 0 && !all && !changed { // named files: what the rules of the whole trace find in them too
		var more []Finding
		more, err = onTrace(x, chat, paths)
		res.Found = append(slices.Clone(res.Found), more...)
	}
	var nw state.Newer
	switch {
	case errors.Is(err, sio.ErrNotImplemented) || err == nil && !all && !changed && len(args) == 1 && len(paths) == 1 && res.Read == 0 && exists(x.Files, paths[0]):
		return cli.Stub()
	case errors.As(err, &nw):
		id, cause, remedy := nw.Refusal()
		return cli.Refuse(id, cause, remedy)
	case err != nil:
		return cli.Fail(errid.ChecksFailed, "cannot check ("+err.Error()+")", "se check "+strings.Join(args, " "))
	}
	if len(rules) > 0 {
		res = res.of(rules)
	}
	a := cli.Result(res.summary())
	if changed || all || folder {
		a = cli.Result(fmt.Sprintf("checked %d files: ", res.Read) + res.summary())
	}
	if unread := slices.DeleteFunc(slices.Clone(rules), func(id string) bool { return all || !slices.Contains(graphIDs(), id) }); len(unread) > 0 {
		a.Result += "\nnot checked here, for it reads the whole project: " + strings.Join(unread, ", ") + "; se check " + strings.Join(unread, " ") + " does"
	}
	if all && len(rules) == 0 {
		fs, err := Beside(x)
		if err != nil {
			return cli.Fail(errid.ChecksFindings, "cannot read the open findings ("+err.Error()+")", "se check --all again")
		}
		if len(fs) > 0 {
			a.Result += fmt.Sprintf("\nand %d open in the project, which stop no push:\n", len(fs)) + strings.Join(lines(fs), "\n")
		}
	}
	return res.Tell(a)
}

// of gives the part of r that the rules made.
func (r Result) of(rules []string) Result {
	r.Found = slices.DeleteFunc(slices.Clone(r.Found), func(f Finding) bool { return !slices.Contains(rules, f.Rule) })
	r.Missed = slices.Clone(r.Missed)
	for i := range r.Missed {
		r.Missed[i].Rules = slices.DeleteFunc(slices.Clone(r.Missed[i].Rules), func(id string) bool { return !slices.Contains(rules, id) })
	}
	r.Missed = slices.DeleteFunc(r.Missed, func(m Missed) bool { return len(m.Rules) == 0 })
	return r
}

// nearest names the files of its folder that are close to the missing path p, as the working folder reaches them,
// or else the usage.
func nearest(x sio.IO, p, usage string) string {
	dir := path.Dir(p)
	names, err := x.Files.List(dir)
	if err != nil || len(names) == 0 {
		return usage
	}
	cwd, err := x.Files.Rel(x.Path("."))
	if err != nil {
		cwd = "."
	}
	near := spelling.Near(path.Base(p), names)
	if len(near) == 0 {
		return usage
	}
	for i, n := range near {
		if r, err := filepath.Rel(cwd, path.Join(dir, n)); err == nil {
			near[i] = filepath.ToSlash(r)
		}
	}
	return "se check " + strings.Join(near, " or se check ")
}

// Tree gives the files of the working tree that Git tracks or would track: the files of HEAD and the files changed
// since, the untracked ones that are not ignored included (a deleted file is in it: its check removes its findings).
func Tree(g sio.VersionControl) ([]string, error) {
	changed, first, err := sinceHead(g)
	if err != nil || first {
		return changed, err
	}
	committed, err := g.Files("HEAD")
	if err != nil {
		return nil, err
	}
	return slices.Compact(slices.Sorted(slices.Values(append(committed, changed...)))), nil
}

// sinceHead gives the files changed since HEAD. In a repository with no commit yet, first is true and they are every
// file Git would track. A folder with no repository gives sio.NotChecked.
func sinceHead(g sio.VersionControl) (changed []string, first bool, err error) {
	changed, err = g.Changed("HEAD")
	if err == nil {
		return changed, false, nil
	}
	_, none := g.Tip("HEAD")
	if errors.Is(none, sio.ErrNotFound) {
		first = true
		changed, none = g.Untracked()
		err = none
	}
	if errors.Is(none, gitwords.ErrNoRepo) {
		err = sio.NotChecked{Input: "the Git repository", Remedy: "git init makes this folder a repository"}
	}
	return changed, first, err
}

// gone gives the paths of the open findings that are not in paths and whose file is gone: a check of them closes
// the findings of its rules there (C05: a checker closes its own finding when the cause is gone). A whole-tree
// check (--all, the release) adds them.
func gone(x sio.IO, paths []string) ([]string, error) {
	open, err := Open(x)
	var out []string
	for _, f := range open.Findings {
		if _, err := x.Files.Read(f.Path); errors.Is(err, sio.ErrNotFound) && !slices.Contains(paths, f.Path) && !slices.Contains(out, f.Path) {
			out = append(out, f.Path)
		}
	}
	return out, err
}

// exists says whether the file p is there.
func exists(f sio.Files, p string) bool {
	_, err := f.Read(p)
	return !errors.Is(err, sio.ErrNotFound)
}

// sinceCheckpoint gives the files changed since the last checkpoint: the newest commit with an `SE-Step:` trailer (C02). With none,
// it gives those changed since the last push.
func sinceCheckpoint(x sio.IO) ([]string, error) {
	cs, err := sio.WithTrailer(x.VCS, "HEAD", "SE-Step", 1)
	if err != nil {
		return nil, err
	}
	base := ""
	if len(cs) > 0 {
		base = cs[0].ID
	} else if base, _, err = lastPush(x); err != nil {
		return nil, err
	}
	if base == "" { // no commit yet
		return Tree(x.VCS)
	}
	return x.VCS.Changed(base)
}

// Result is what a run of the checks found: Read counts the paths a check read, and Missed names the rules that did not
// check because an input is missing.
type Result struct {
	Found  []Finding `json:"found"`
	Read   int       `json:"read"`
	Missed []Missed  `json:"missed"`
	Due    int       `json:"due"`             // the files that the owner did not check yet: ask again
	Lost   string    `json:"lost,omitempty"`  // why the first look of the owner at the project failed, for an ask with looks
	Nodes  []Node    `json:"nodes,omitempty"` // the trace of the project, for an ask with trace
	Looks  []Look    `json:"looks,omitempty"` // its open looks, for an ask with looks
}

// add adds what a run found on other files.
func (r *Result) add(more Result) {
	r.Found, r.Read = append(r.Found, more.Found...), r.Read+more.Read
	for _, m := range more.Missed {
		i := slices.IndexFunc(r.Missed, func(o Missed) bool { return o.Input == m.Input })
		if i < 0 {
			r.Missed = append(r.Missed, Missed{NotChecked: m.NotChecked, Rules: slices.Clone(m.Rules)})
			continue
		}
		for _, id := range m.Rules {
			if !slices.Contains(r.Missed[i].Rules, id) {
				r.Missed[i].Rules = append(r.Missed[i].Rules, id)
			}
		}
	}
}

// TreePath is the path of the notes that a check of the whole tree leaves in the open findings: one per rule that it left
// out, with the reason. The status counts them (tally.Part).
const TreePath = "the whole tree"

// left gives the rules that a check of the whole tree left out, in place of those of the check before.
func (r Result) left() keptFile {
	k := keptFile{p: TreePath}
	for _, m := range r.Missed {
		for _, id := range m.Rules {
			k.shaped = append(k.shaped, New(id, "info", TreePath, 0, "", m.Error(), "each rule checks the whole tree", m.Remedy))
		}
	}
	return k
}

// Tell adds to the answer of a command one warning per missing input: a rule that did not run found nothing.
func (r Result) Tell(a cli.Answer) cli.Answer {
	for _, m := range r.Missed {
		a = a.Warn(strings.Join(m.Rules, ", ")+" "+m.Error(), m.Remedy)
	}
	return a
}

// Paths gives the findings of each path at the levels in force in the chat ("" for a release: the project settings
// and the defaults only, Q9), and they are kept in an SE project (C05). A deleted path has no findings. The owner of the
// findings answers (owner.go); while none does, this process runs the checks.
func Paths(x sio.IO, chat string, ps []string) (Result, error) {
	if res, ok := asked(x, chat, ps, false); ok {
		return res, nil
	}
	return paths(x, chat, ps, true, false)
}

// Edited is Paths of files that were just written, with the rules of a file alone, as after a tool call.
func Edited(x sio.IO, chat string, ps []string) (Result, error) {
	return paths(x, chat, ps, false, false)
}

// Whole is Paths of every file of the tree ps. It closes the findings of the files that are gone too, and after it the
// open findings are known, also when there are none.
func Whole(x sio.IO, chat string, ps []string) (Result, error) {
	if res, ok := asked(x, chat, nil, true); ok {
		return res, nil
	}
	return anew(x, chat, ps)
}

// anew is Whole by this process alone: it reads each file, and asks the owner for nothing.
func anew(x sio.IO, chat string, ps []string) (Result, error) {
	gone, err := gone(x, ps)
	if err != nil {
		return Result{}, err
	}
	return paths(x, chat, slices.Concat(ps, gone), true, true)
}

// paths runs the checks of ps in this process; without tree, the rules that read the whole tree do not run (after a tool
// call, Q1). whole says that ps is the whole tree. An owner can check the same files beside this run, as at the start of
// the hub, and the texts that this run read can be the older ones: so the owner checks after it what it kept.
func paths(x sio.IO, chat string, ps []string, tree, whole bool) (Result, error) {
	res, err := unfolded(x, chat, ps, tree, whole)
	if x.Hub != nil && len(ps) > 0 {
		// Without an answer there is no owner, and one that comes later reads each file after this run.
		var r *msg.Refusal
		_, no := items.AskRecord[Result](x.Hub, cli.ModuleName, chat, RunName, map[string]any{"paths": ps, "kept": true})
		if errors.As(no, &r) && !(r.ID == errid.HubUnanswered && strings.HasPrefix(r.Cause, "no responder")) {
			res.Missed = append(res.Missed, Missed{NotChecked: sio.NotChecked{Input: "the word of the owner of the findings (" + r.Cause + ")", Remedy: "se check --all"}, Rules: []string{"the open findings"}})
		}
	}
	res.fold()
	return res, err
}

// unfolded is paths with a finding for each code file of a project with no item: the caller folds them (fold).
func unfolded(x sio.IO, chat string, ps []string, tree, whole bool) (Result, error) {
	t := newRun(x)
	t.whole = whole
	res, err := t.checkAll(chat, ps, tree)
	if err != nil {
		return Result{}, errors.Join(err, t.flush(false))
	}
	if whole = whole && t.se(); whole { // only an SE project keeps findings (C13)
		fs, err := t.looked(chat, &res)
		if err != nil {
			return Result{}, errors.Join(err, t.flush(false))
		}
		code, err := res.folded()
		if err != nil {
			return Result{}, errors.Join(err, t.flush(false))
		}
		t.kept = append(append(t.kept, fs...), code, res.left())
	}
	return res, t.flush(whole)
}

// looked adds the open looks and the findings of the rules of the graph to those of a check of the whole tree, and gives
// what to keep of them: those of each file, and none of a file that had one.
func (t *checkRun) looked(chat string, res *Result) ([]keptFile, error) {
	rules := append(graphIDs(), lookRule)
	now, err := t.onTrace(chat, rules)
	if err != nil {
		return nil, err
	}
	fs, err := graphChanges(t.x, rules, now)
	if err != nil {
		return nil, err
	}
	res.Found = append(res.Found, now...)
	return keptGraph(rules, fs)
}

// onTrace gives the open looks and the findings of the rules of the graph, at the levels in force in the chat.
func (t *checkRun) onTrace(chat string, rules []string) ([]Finding, error) {
	in, now := t.layers(chat), []Finding{}
	if !slices.ContainsFunc(rules, func(id string) bool { _, on := level(in, id, ""); return on }) {
		return now, nil
	}
	g := t.graph()
	g.inModule = t.inModule
	if _, on := level(in, lookRule, ""); on {
		open, _, err := looks(t, g)
		if err != nil {
			return nil, err
		}
		now = lookFound(open)
	}
	return atLevel(in, append(now, g.judged()...)), nil
}

// onTrace gives what looked finds in the files ps, and keeps nothing: a check of these files alone does not see the whole trace.
func onTrace(x sio.IO, chat string, ps []string) ([]Finding, error) {
	t := newRun(x)
	if !t.se() {
		return nil, nil
	}
	fs, err := t.onTrace(chat, append(graphIDs(), lookRule))
	return slices.DeleteFunc(fs, func(f Finding) bool { return !slices.Contains(ps, f.Path) }), err
}

// checkAll runs the checks of ps, and keeps nothing before a flush.
func (t *checkRun) checkAll(chat string, ps []string, tree bool) (res Result, err error) {
	if tree {
		t.gather(ps)
	}
	for _, p := range ps {
		one, err := t.check(chat, p, tree)
		if err != nil {
			return Result{}, err
		}
		res.add(one)
	}
	return res, nil
}

// check runs the rules that read p, and notes in t.rests what their findings rest on.
func (t *checkRun) check(chat, p string, tree bool) (res Result, err error) {
	t.missed, t.rests = nil, rests{}
	prosed := isProse(t.x, p)
	if prosed {
		res.Found, err = t.prose(chat, p)
	}
	ok := false
	if err == nil {
		var more []Finding
		more, ok, err = t.checkFile(chat, p, tree)
		res.Found = append(res.Found, more...)
	}
	switch {
	case errors.Is(err, sio.ErrNotFound):
		return Result{}, nil
	case err != nil || t.broken != nil:
		return Result{}, cmp.Or(err, t.broken)
	case ok || prosed:
		res.Read = 1
	}
	res.Missed = t.missed
	return res, nil
}

// isProse: the person's Markdown files are prose (F32); a Markdown file an element owns, and test data, is not.
func isProse(x sio.IO, p string) bool {
	return path.Ext(p) == ".md" && x.Files.Owner(p) == "" && !items.Planted(p)
}

// maxMore is how many findings of other elements the answer to a tool call names: a change of a central file reaches
// hundreds of tests, and the remedy is one. All are kept.
const maxMore = 5

// After answers a tool call after it ran (C29): the findings on the file that Write, Edit or MultiEdit changed go
// to the agent, the prose rules' on a prose file included (E6, F32); a relative path is the call's folder's. No check runs
// in a foreign project (C13), or on a file outside the repository. Nothing is logged.
//
// more gives the findings other elements report on the changed file and a line to add (E7: the tests it affects
// with no pass, F27, and their background run, F30).
//
// said remembers what the chat heard: each finding is told whole once, and again when it was gone in between (nil: at each change).
func After(x sio.IO, ev sio.Event, said *Said, more func(x sio.IO, chat, p string) ([]Finding, string)) cli.Answer {
	var in struct {
		Path string `json:"file_path"`
	}
	if ev.Name != "Write" && ev.Name != "Edit" && ev.Name != "MultiEdit" || json.Unmarshal([]byte(ev.Args), &in) != nil || in.Path == "" {
		return cli.Result("")
	}
	p, err := x.Files.Rel(x.Path(in.Path))
	if err != nil || state.Mode(x) != "SE" {
		return cli.Result("")
	}
	res, ok := asked(x, ev.Chat, []string{p}, false)
	if !ok {
		res, err = paths(x, ev.Chat, []string{p}, false, false)
	}
	found, line := res.Found, ""
	if more != nil && err == nil {
		var fs []Finding
		fs, line = more(x, ev.Chat, p)
		fs, line, err = others(x, ev.Chat, fs, line)
		found = append(found, fs...)
	}
	if err != nil {
		return cli.Result("").Warn("cannot check "+p+" ("+err.Error()+")", "se check "+p)
	}
	fresh, open := said.sift(ev.Chat, p, found)
	var out []string
	if len(fresh) > 0 {
		out = append(out, summary(fresh))
	}
	if open != "" {
		out = append(out, open)
	}
	if line != "" {
		out = append(out, line)
	}
	return cli.Result(strings.Join(out, "\n"))
}

// others keeps the findings fs of another element, and gives those that the answer names, with the line that counts the rest.
func others(x sio.IO, chat string, fs []Finding, line string) ([]Finding, string, error) {
	if len(fs) > maxMore {
		line = more(fs, line)
	}
	return fs[:min(len(fs), maxMore)], line, apply(x, chat, fs)
}

// more gives the line that counts the findings fs beyond those that an answer names, before line.
func more(fs []Finding, line string) string {
	return strings.TrimSuffix(fmt.Sprintf("and %d more of %s; remedy: %s\n%s", len(fs)-maxMore, fs[0].Rule, fs[maxMore].Remedy, line), "\n")
}

// Late keeps the findings fs of a check that ended after the answer to the change of the file p (After), and gives the text for the agent,
// which waits for it: so it speaks with no finding too. The text is made when it is told. The agent can have repaired what the check found
// meanwhile, so it names only what is open then.
func Late(x sio.IO, chat, p string, fs []Finding, line string) (tell func() string) {
	kept := apply(x, chat, fs)
	return func() string {
		now, line := fs, line
		if o, err := Open(x); err == nil && kept == nil {
			now = slices.DeleteFunc(slices.Clone(fs), func(f Finding) bool {
				return !slices.ContainsFunc(o.Findings, func(g Finding) bool { return g.Rule == f.Rule && g.Path == f.Path && g.Cause == f.Cause })
			})
			if len(now) < len(fs) { // it counts those of then
				line = ""
			}
		}
		if n := len(now) - maxMore; n > 0 {
			line, now = more(now, line), now[:maxMore]
		}
		if kept != nil {
			line = strings.TrimSuffix("warning: the findings are not kept ("+kept.Error()+"); remedy: se check "+p+"\n"+line, "\n")
		}
		head := "[SE] checked now, after the change of " + p + ": "
		switch {
		case len(now) > 0:
			return head + strings.TrimSuffix(summary(now)+"\n"+line, "\n")
		case line != "":
			return head + line
		}
		return head + "no finding"
	}
}

// prose runs the prose rules on the person's Markdown file in the chat (E6, F32, CR-13 #829): each break is a
// finding of its rule at the level in force (warnings now). They replace the file's earlier findings of these rules, and
// of chk-037 (Vale's, CR-13 #829: no tool runs); a deleted file's findings are removed, and the error is
// sio.ErrNotFound. Only an SE project keeps them (C13).
func (t *checkRun) prose(chat, p string) ([]Finding, error) {
	b, err := t.read(p)
	if err != nil {
		if errors.Is(err, sio.ErrNotFound) && t.se() {
			err = cmp.Or(t.keep(p, nil, nil), err) // a deleted file has no findings
		}
		return nil, err
	}
	in := t.layers(chat)
	found := []Finding{}
	for _, f := range t.costs.timed(proseGroup(), func() []Finding {
		if a := t.told(p, b); a != nil {
			return a.prose
		}
		return Prose(b)
	}) {
		if severity, on := level(in, f.Rule, ""); on {
			f.Path, f.Severity = p, severity
			found = append(found, f)
		}
	}
	if t.se() {
		if err := t.keep(p, append(proseRules(), toolRule), found); err != nil {
			return nil, fmt.Errorf("cannot keep the findings of %s (%w)", p, err)
		}
	}
	return found, nil
}

// rule is a check of one kind of file. Its level in force comes from C04. A tree rule asks about the project too:
// it does not run after a tool call (Q1: hook 0.2 s, trace check 2 s). checkFile sets the rule, the path and the severity
// of what find gives.
type rule struct {
	id    string
	reads func(p string) bool
	find  func(x sio.IO, t *checkRun, p string, b []byte) []Finding
	tree  bool // it asks the item index, or reads the tree
	whole bool // it reads other files of the project too: it runs with a check of the whole tree only, and its findings stay else
	// places says what each finding of find is about, in the same order: the place without its line. What stood in the project
	// at the last push is a warning then, and what is new or changed has the level of the rule (olds.go). A rule that comes
	// into a project with work in it has it: else its first push stops for what nobody touched. nil: each finding has the
	// level of the rule.
	places func(t *checkRun, p string, b []byte, found []Finding) []string
	late   bool // it needs another module, or looks at the commit: it cannot look before the write
}

// before says whether the rule can look at a text before it is written.
func (r rule) before() bool { return !r.tree && !r.whole && !r.late }

// Breaks gives what runs those of the rules that can look before a write (rule.before) on a text of the file p. It keeps nothing.
func Breaks(x sio.IO, p string, rules []string) func(b []byte) []Finding {
	t := newRun(x)
	return func(b []byte) (out []Finding) {
		if isProse(x, p) {
			out = slices.DeleteFunc(Prose(b), func(f Finding) bool { return !slices.Contains(rules, f.Rule) })
		}
		for _, r := range fileRules(t.formats) {
			if !r.before() || !slices.Contains(rules, r.id) || !r.reads(p) {
				continue
			}
			for _, f := range r.find(t.x, t, p, b) {
				f.Rule = r.id
				out = append(out, f)
			}
		}
		return out
	}
}

// fileRules are the rules that read one file: the checks built so far.
func fileRules(formats map[string]string) []rule {
	contracts := func(p string) bool { return path.Base(p) == "contracts.json" }
	md := func(p string) bool { return path.Ext(p) == ".md" }
	return []rule{
		{id: string(errid.ContractUnused), reads: contracts, find: noUsers, places: byCause},
		{id: string(errid.FormatMissing), reads: func(p string) bool { return formatOf(formats, p) != "" },
			find: func(_ sio.IO, _ *checkRun, p string, b []byte) []Finding { return noFormat(formats, p, b) }, places: byCause},
		{id: string(errid.FileForm), reads: isText, find: otherForm, places: byFile},
		{id: string(errid.LanguageNew), reads: func(p string) bool { return len(languagesOf(p)) > 0 }, find: newLanguage, places: byFile},
		{id: string(errid.ReleaseRecordForm), reads: func(p string) bool { return strings.HasPrefix(p, ".se/releases/") },
			find: func(_ sio.IO, _ *checkRun, p string, b []byte) []Finding { return ReleaseProblems(p, b) }, places: byCause},
		{id: string(errid.StoredEntry), reads: isEntry, find: wrongEntry, places: byCause},
		{id: string(errid.LinkBroken), reads: md, find: brokenLinks},
		{id: string(errid.StepHeading), reads: md, find: templateGap},
		{id: string(errid.ProcessModel), reads: isModel, find: modelFault, places: byCause, late: true},
		{id: string(errid.ModuleBlock), reads: codefile.Is, find: blockUse, places: byText},
		{id: string(errid.TestRealOld), reads: codefile.Is, find: staleSuite, places: byFile, late: true},
		{id: string(errid.TraceNothing), reads: func(p string) bool { return md(p) || codefile.Is(p) }, find: untraced, tree: true},
		{id: string(errid.TestMissing), reads: contracts, find: untested, tree: true, places: byCause},
		{id: string(errid.IdTwice), reads: md, find: duplicateID, tree: true, places: byItem},
		{id: string(errid.IdByHand), reads: md, find: notTaken, tree: true},
		{id: string(errid.RetroTracked), reads: retro.IsFile, find: aRetro, places: byCause, late: true},
		{id: ExampleRule, reads: md, find: noExample},
		{id: issuerefs.Defers, reads: md, find: issueRefs(issuerefs.Defers)},
		{id: issuerefs.Bare, reads: md, find: issueRefs(issuerefs.Bare)},
		{id: ErrRule, reads: isGo, find: errShape, tree: true},
	}
}

// toolRule is SE's rule of a check tool that did not run (C05).
const toolRule = string(errid.ToolMissing)

// FailRule is SE's rule of its own failure (C05, CR-7 G5; C43 use 4, F10): a command answered "se: critical". It is
// a warning (CR-11 K8), on the path "se <command>" ("se state"); the same command working again closes it (app.failed).
const FailRule = string(errid.SeFailed)

// levels gives the default level of each rule, by its ID: each entry of the register that is not fixed (ER1.7). No rule is
// locked (C04): each has rule.<id>.level, for the person. A person's level replaces the reporter's severity.
func levels() map[string]string {
	out := map[string]string{}
	for _, e := range errid.Rules() {
		out[e.ID.String()] = e.Level
	}
	return out
}

// level gives the severity of the rule id in force (C04), and false when the rule is off. reported is the
// severity its reporter gave, which stands unless the person set the rule's level; "" takes the level in force.
func level(in state.Layers, id, reported string) (string, bool) {
	v, _ := in.Get(api.LevelKey(id))
	if v.Value == "off" {
		return "", false
	}
	if s, ok := v.Value.(string); ok && (reported == "" || v.Scope != "default") {
		if s == resolve.LevelBlock { // what it did not stop is a finding of the highest level
			s = "critical"
		}
		return s, true
	}
	return reported, true
}

// Settings are the settings E6 reads, with their defaults (C04).
func Settings() map[string]any {
	m := map[string]any{}
	for id, level := range levels() {
		m[api.LevelKey(id)] = level
	}
	return m
}

// checkFile runs the rules that read p, at the levels in force in the chat, and keeps their findings in an SE
// project. ok is false when no rule reads p. A deleted file has no findings of these rules: they are removed, and the
// error is sio.ErrNotFound.
func (t *checkRun) checkFile(chat, p string, tree bool) (found []Finding, ok bool, err error) {
	var rules []rule
	var ids []string
	for _, r := range fileRules(t.formats) {
		if r.reads(p) && !items.Planted(p) && (tree || !r.tree) {
			rules, ids = append(rules, r), append(ids, r.id)
		}
	}
	if len(rules) == 0 {
		return nil, false, nil
	}
	in := t.layers(chat)
	b, err := t.read(p)
	if errors.Is(err, sio.ErrNotFound) && t.se() {
		err = cmp.Or(t.keep(p, ids, nil), err)
	}
	if err != nil {
		return nil, true, err
	}
	for _, r := range rules {
		severity, on := level(in, r.id, "")
		if on && r.id == ExampleRule {
			severity, on = t.level(r.id, severity)
		}
		if !on {
			continue
		}
		fs := t.costs.timed(r.id, func() []Finding { return r.find(t.x, t, p, b) })
		old := t.old(r, severity, p, b, fs)
		for i, f := range fs {
			f.Rule, f.Path, f.Severity = r.id, p, severity
			if old != nil && old[i] {
				f.Severity, _ = level(in, r.id, "warning") // a level that the person set stands
			}
			found = append(found, f)
		}
	}
	if t.se() { // what a rule that did not check found before stays open
		err = t.keep(p, slices.DeleteFunc(ids, t.didNot), alone(found))
	}
	return found, true, err
}

// issueRefs is the rule of the package issuerefs (VC3.3, IF6): the findings of one of its rules for the Markdown
// file p. The package reads no issue and no forge.
func issueRefs(rule string) func(x sio.IO, _ *checkRun, p string, b []byte) []Finding {
	return func(_ sio.IO, t *checkRun, p string, b []byte) []Finding {
		if t.refs.path != p || !bytes.Equal(t.refs.text, b) { // the two rules read the file in one go
			t.refs.path, t.refs.text = p, b
			if a := t.told(p, b); a != nil {
				t.refs.found = a.refs
			} else {
				t.refs.found = issuerefs.Check(p, b)
			}
		}
		var out []Finding
		for _, f := range t.refs.found {
			if f.Rule == rule {
				out = append(out, Finding{Line: f.Line, Cause: f.Cause, Remedy: f.Remedy})
			}
		}
		return out
	}
}

// noUsers is chk-029: a contract that no element uses.
func noUsers(_ sio.IO, _ *checkRun, _ string, b []byte) []Finding {
	var doc struct {
		Contracts map[string]struct {
			Users []string `json:"users"`
		} `json:"contracts"`
	}
	if json.Unmarshal(b, &doc) != nil {
		return nil
	}
	var out []Finding
	for _, id := range slices.Sorted(maps.Keys(doc.Contracts)) {
		if len(doc.Contracts[id].Users) == 0 {
			out = append(out, Finding{Line: lineOf(b, `"`+id+`"`), Cause: id + " has no users",
				Remedy: "name the elements that use " + id + " in its users, or remove " + id})
		}
	}
	return out
}

// lineOf is the line of the first s in b, or 0.
func lineOf(b []byte, s string) int {
	i := strings.Index(string(b), s)
	if i < 0 {
		return 0
	}
	return strings.Count(string(b[:i]), "\n") + 1
}

// summary is the answer of a run: a count that lacks rules says so in the same line, for a caller may read no other.
// CI reads the count from this line (check.yml).
func (r Result) summary() string {
	n := 0
	for _, m := range r.Missed {
		n += len(m.Rules)
	}
	head, rest, more := strings.Cut(summary(r.Found), "\n")
	if short := grouped(r.Found); short != "" {
		rest = short
	}
	head += leftOut(n)
	if more {
		head += "\n" + rest
	}
	return head
}

// leftOut gives what a count of findings adds when n rules did not run; "" for none.
func leftOut(n int) string {
	switch n {
	case 0:
		return ""
	case 1:
		return ", 1 rule not checked"
	}
	return fmt.Sprintf(", %d rules not checked", n)
}

// summary is the answer of a check (C17): the count, then one line per finding with its remedy.
func summary(found []Finding) string {
	head := fmt.Sprintf("%d findings", len(found))
	if len(found) == 1 {
		head = "1 finding"
	}
	return strings.Join(append([]string{head}, lines(found)...), "\n")
}

// lines gives one line per finding with its remedy.
func lines(fs []Finding) []string {
	var out []string
	for _, f := range fs {
		cause := ""
		if f.Cause != "" {
			cause = " (" + f.Cause + ")"
		}
		out = append(out, fmt.Sprintf("%s:%d: %s %s%s; remedy: %s", f.Path, f.Line, f.Rule, f.Severity, cause, f.Remedy))
	}
	return out
}
