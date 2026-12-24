// Package checks is E6 Checks.
package checks

import (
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
	"se/internal/checks/issuerefs"
	"se/internal/checks/looks"
	"se/internal/checks/say"
	"se/internal/checks/store"
	"se/internal/checks/trace"
	"se/internal/checks/worktree"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/vcs/gitwords"
	"se/internal/items"
	"se/internal/keep"
	"se/internal/learn/retro/tracked"
	"se/internal/msg"
	"se/internal/resolve/spelling"
	"se/internal/state"
)

// Commands are the commands of se that this module answers.
func Commands() map[string]func(x sio.IO, words []string) cli.Answer {
	return map[string]func(x sio.IO, words []string) cli.Answer{"check": Check, "findings": Findings, "fits": looks.Fits}
}

// Check is `se check` (C17): `se check <path>...`, `se check --changed` (every file changed since the last
// checkpoint) or `se check --all` (every file of the tree: committed, and untracked but not ignored). With
// `--release` it reads the project settings and the defaults only, never a chat's (Q9: E8 at release). A relative
// path is the working folder's. A path outside the repository, or one that is not there, is refused (a file that is
// gone with open findings is checked: they close). A folder stands for the files below it, and the ID of a rule
// narrows the answer to its findings: of every file, or of the paths named with it. Many findings come as a count per rule
// (grouped). `se check --trace` tells what each requirement stands at (looks.Check), and `se check --cost` what each rule costs (Costs). One path that no check reads is not built yet.
func Check(x sio.IO, args []string) cli.Answer {
	const usage = "se check <path>, se check <rule> [<path>], se check --changed, se check --all [--release], se check --trace or se check --cost"
	if len(args) > 0 && args[0] == "--trace" {
		return looks.Check(x, args[1:])
	}
	if len(args) == 1 && args[0] == "--cost" {
		return Costs(x)
	}
	var paths, rules []string
	var changed, all, release, folder bool
	options := map[string]*bool{"--changed": &changed, "--all": &all, "--release": &release}
	for _, a := range args {
		switch option := options[a]; {
		case option != nil:
			*option = true
		case strings.HasPrefix(a, "-"):
			return cli.Refuse(errid.CliUsage, "unknown option "+a, usage)
		case store.Levels()[a] != "": // the ID of a rule: only its findings
			rules = append(rules, a)
		default:
			p, err := x.Files.Rel(x.Path(a))
			if err != nil {
				return cli.Refuse(errid.ChecksOutside, err.Error(), "check a file of the repository: "+usage)
			}
			paths = append(paths, p)
		}
	}
	all = all || len(rules) > 0 && !changed && len(paths) == 0
	if changed && all || (changed || all) == (len(paths) > 0) { // one of the three ways to name files
		return cli.Refuse(errid.CliUsage, "name the files to check once", usage)
	}
	for _, p := range slices.Clone(paths) {
		_, unread := x.Files.Read(p)
		if unread == nil {
			continue
		}
		if isDir(x.Files, p) {
			tree, err := worktree.Tree(x.VCS)
			if err != nil {
				return unlisted(err, "se check <path>")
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
		o, err := store.OpenAt(x, "", p)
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
		paths, err = worktree.Tree(x.VCS)
	}
	if err != nil {
		return unlisted(err, "se check <path>")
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
		var more []store.Finding
		more, err = onTrace(x, chat, paths)
		res.Found = append(slices.Clone(res.Found), more...)
	}
	var nw api.Newer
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
	if unread := slices.DeleteFunc(slices.Clone(rules), func(id string) bool { return all || !slices.Contains(trace.GraphIDs(), id) }); len(unread) > 0 {
		a.Result += "\nnot checked here, for it reads the whole project: " + strings.Join(unread, ", ") + "; se check " + strings.Join(unread, " ") + " does"
	}
	if all && len(rules) == 0 {
		fs, err := store.Beside(x)
		if err != nil {
			return cli.Fail(errid.ChecksFindings, "cannot read the open findings ("+err.Error()+")", "se check --all again")
		}
		if len(fs) > 0 {
			a.Result += fmt.Sprintf("\nand %d open in the project, which stop no push:\n", len(fs)) + strings.Join(lines(fs), "\n")
		}
	}
	return res.Tell(a)
}

// unlisted is the answer when Git does not give the files.
func unlisted(err error, remedy string) cli.Answer {
	return cli.Fail(errid.VcGit, "cannot list the files to check ("+gitwords.Line(err)+")", remedy)
}

// of gives the part of r that the rules made.
func (r Result) of(rules []string) Result {
	r.Found = slices.DeleteFunc(slices.Clone(r.Found), func(f store.Finding) bool { return !slices.Contains(rules, f.Rule) })
	r.Missed = slices.Clone(r.Missed)
	for i := range r.Missed {
		r.Missed[i].Rules = slices.DeleteFunc(slices.Clone(r.Missed[i].Rules), func(id string) bool { return !slices.Contains(rules, id) })
	}
	r.Missed = slices.DeleteFunc(r.Missed, func(m worktree.Missed) bool { return len(m.Rules) == 0 })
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

// gone gives the paths of the open findings that are not in paths and whose file is gone: a check of them closes
// the findings of its rules there (C05: a checker closes its own finding when the cause is gone). A whole-tree
// check (--all, the release) adds them.
func gone(x sio.IO, paths []string) ([]string, error) {
	open, err := store.Open(x)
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
	} else if base, _, err = worktree.LastPush(x); err != nil {
		return nil, err
	}
	if base == "" { // no commit yet
		return worktree.Tree(x.VCS)
	}
	return x.VCS.Changed(base)
}

// Result is what a run of the checks found: Read counts the paths a check read, and Missed names the rules that did not
// check because an input is missing.
type Result struct {
	Found      []store.Finding   `json:"found"`
	Read       int               `json:"read"`
	Missed     []worktree.Missed `json:"missed"`
	looks.Told                   // the trace of the project or its open looks, for an ask with trace or looks
}

// add adds what a run found on other files.
func (r *Result) add(more Result) {
	r.Found, r.Read = append(r.Found, more.Found...), r.Read+more.Read
	for _, m := range more.Missed {
		r.Missed = worktree.Missing(r.Missed, m.NotChecked, m.Rules...)
	}
}

// left gives the rules that a check of the whole tree left out, in place of those of the check before.
func (r Result) left() store.KeptFile {
	k := store.KeptFile{Path: store.TreePath}
	for _, m := range r.Missed {
		for _, id := range m.Rules {
			k.Shaped = append(k.Shaped, store.New(id, "info", store.TreePath, 0, "", m.Error(), "each rule checks the whole tree", m.Remedy))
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
		_, no := items.AskRecord[Result](x.Hub, cli.ModuleName, chat, worktree.RunName, map[string]any{"paths": ps, "kept": true})
		if errors.As(no, &r) && !(r.ID == errid.HubUnanswered && strings.HasPrefix(r.Cause, "no responder")) {
			res.Missed = append(res.Missed, worktree.Missed{NotChecked: sio.NotChecked{Input: "the word of the owner of the findings (" + r.Cause + ")", Remedy: "se check --all"}, Rules: []string{"the open findings"}})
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
	if whole = whole && err == nil && t.IsSE(); whole { // only an SE project keeps findings (C13)
		err = t.looked(chat, &res)
	}
	if err != nil {
		return Result{}, errors.Join(err, t.flush(false))
	}
	return res, t.flush(whole)
}

// looked adds the open looks and the findings of the rules of the graph to those of a check of the whole tree, and notes for the flush
// what is of the tree and not of one file: these, the finding of all code, and the rules that were left out.
func (t *checkRun) looked(chat string, res *Result) error {
	rules := append(trace.GraphIDs(), looks.LookRule)
	now, err := t.onTrace(chat, rules)
	if err != nil {
		return err
	}
	res.Found = append(res.Found, now...)
	fs, err := store.KeptGraph(t.X, rules, now)
	if err != nil {
		return err
	}
	code, err := res.folded()
	if err == nil {
		t.kept = append(append(t.kept, fs...), code, res.left())
	}
	return err
}

// onTrace gives the open looks and the findings of the rules of the graph, at the levels in force in the chat.
func (t *checkRun) onTrace(chat string, rules []string) ([]store.Finding, error) {
	in, now := t.layers(chat), []store.Finding{}
	if !slices.ContainsFunc(rules, func(id string) bool { _, on := store.Level(in, id, ""); return on }) {
		return now, nil
	}
	g := t.Graph()
	g.InModule = t.inModule
	if _, on := store.Level(in, looks.LookRule, ""); on {
		open, _, err := looks.LooksIn(t.Run, g)
		if err != nil {
			return nil, err
		}
		now = looks.LookFound(open)
	}
	return store.AtLevel(in, append(now, g.Judged()...)), nil
}

// onTrace gives what looked finds in the files ps, and keeps nothing: a check of these files alone does not see the whole trace.
func onTrace(x sio.IO, chat string, ps []string) ([]store.Finding, error) {
	t := newRun(x)
	if !t.IsSE() {
		return nil, nil
	}
	fs, err := t.onTrace(chat, append(trace.GraphIDs(), looks.LookRule))
	return slices.DeleteFunc(fs, func(f store.Finding) bool { return !slices.Contains(ps, f.Path) }), err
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

// check runs the rules that read p, and notes in t.Rests what their findings rest on.
func (t *checkRun) check(chat, p string, tree bool) (res Result, err error) {
	t.Missed, t.Rests = nil, worktree.Rests{}
	found, ok, err := t.checkFile(chat, p, tree)
	switch {
	case errors.Is(err, sio.ErrNotFound):
		return Result{}, nil
	case err != nil || t.Broken != nil:
		return Result{}, cmp.Or(err, t.Broken)
	case ok:
		res.Read = 1
	}
	res.Found, res.Missed = found, t.Missed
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
func After(x sio.IO, ev sio.Event, said *Said, more func(x sio.IO, chat, p string) ([]store.Finding, string)) cli.Answer {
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
		var fs []store.Finding
		fs, line = more(x, ev.Chat, p)
		err = store.ApplyIn(x, ev.Chat, fs)
		fs, line = short(fs, line)
		found = append(found, fs...)
	}
	if err != nil {
		return cli.Result("").Warn("cannot check "+p+" ("+err.Error()+")", "se check "+p)
	}
	fresh, open := said.sift(ev.Chat, p, found)
	told := ""
	if len(fresh) > 0 {
		told = summary(fresh)
	}
	return cli.Result(strings.Join(slices.DeleteFunc([]string{told, open, line}, func(s string) bool { return s == "" }), "\n"))
}

// short gives those of the findings fs that an answer names, and the line that counts the others, before line.
func short(fs []store.Finding, line string) ([]store.Finding, string) {
	n := len(fs) - maxMore
	if n <= 0 {
		return fs, line
	}
	return fs[:maxMore], strings.TrimSuffix(fmt.Sprintf("and %d more of %s; remedy: %s\n%s", n, fs[0].Rule, fs[maxMore].Remedy, line), "\n")
}

// Late keeps the findings fs of a check that ended after the answer to the change of the file p (After), and gives the text for the agent,
// which waits for it: so it speaks with no finding too. The text is made when it is told. The agent can have repaired what the check found
// meanwhile, so it names only what is open then.
func Late(x sio.IO, chat, p string, fs []store.Finding, line string) (tell func() string) {
	kept := store.ApplyIn(x, chat, fs)
	return func() string {
		now, line := fs, line
		if o, err := store.Open(x); err == nil && kept == nil {
			now = slices.DeleteFunc(slices.Clone(fs), func(f store.Finding) bool {
				return !slices.ContainsFunc(o.Findings, func(g store.Finding) bool { return g.Rule == f.Rule && g.Path == f.Path && g.Cause == f.Cause })
			})
			if len(now) < len(fs) { // it counts those of then
				line = ""
			}
		}
		now, line = short(now, line)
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

// rule is a check of one kind of file. Its level in force comes from C04. A tree rule asks about the project too:
// it does not run after a tool call (Q1: hook 0.2 s, trace check 2 s). checkFile sets the rule, the path and the severity
// of what find gives.
type rule struct {
	id    string // several with a space between them, for rules that read a text in one go: each finding says its own then
	reads func(p string) bool
	find  func(x sio.IO, t *checkRun, p string, b []byte) []store.Finding
	tree  bool // it asks the item index, or reads the tree
	// place says what the finding f of find in the text b is about: the place without its line. What stood in the project
	// at the last push is a warning then, and what is new or changed has the level of the rule (olds.go). A rule that comes
	// into a project with work in it has it: else its first push stops for what nobody touched. nil: each finding has the
	// level of the rule.
	place func(b []byte, f store.Finding) string
	late  bool // it needs another module, or looks at the commit: it cannot look before the write
}

// ids gives each ID of the rule.
func (r rule) ids() []string { return strings.Fields(r.id) }

// before says whether the rule can look at a text before it is written.
func (r rule) before() bool { return !r.tree && !r.late }

// fileRules are the rules that read one file: the checks built so far.
func fileRules(formats map[string]string) []rule {
	contracts := func(p string) bool { return path.Base(p) == "contracts.json" }
	md := func(p string) bool { return path.Ext(p) == ".md" }
	return []rule{
		{id: proseGroup(), reads: md, find: badProse},
		{id: string(errid.ContractUnused), reads: contracts, find: noUsers, place: byCause},
		{id: string(errid.FormatMissing), reads: func(p string) bool { return formatOf(formats, p) != "" },
			find: func(_ sio.IO, _ *checkRun, p string, b []byte) []store.Finding { return noFormat(formats, p, b) }, place: byCause},
		{id: string(errid.FileForm), reads: isText, find: otherForm, place: byFile},
		{id: string(errid.LanguageNew), reads: func(p string) bool { return len(languagesOf(p)) > 0 }, find: newLanguage, place: byFile},
		{id: string(errid.ReleaseRecordForm), reads: func(p string) bool { return strings.HasPrefix(p, ".se/releases/") },
			find: func(_ sio.IO, _ *checkRun, p string, b []byte) []store.Finding { return ReleaseProblems(p, b) }, place: byCause},
		{id: string(errid.StoredEntry), reads: isEntry, find: wrongEntry, place: byCause},
		{id: string(errid.LinkBroken), reads: md, find: brokenLinks},
		{id: string(errid.StepHeading), reads: md, find: templateGap},
		{id: string(errid.ProcessModel), reads: isModel, find: modelFault, place: byCause, late: true},
		{id: string(errid.ModuleBlock), reads: keep.IsCode, find: blockUse, place: byText},
		{id: string(errid.TestRealOld), reads: keep.IsCode, find: staleSuite, place: byFile, late: true},
		{id: string(errid.TraceNothing), reads: func(p string) bool { return md(p) || keep.IsCode(p) }, find: untraced, tree: true},
		{id: string(errid.TestMissing), reads: contracts, find: untested, tree: true, place: byCause},
		{id: string(errid.IdTwice), reads: md, find: duplicateID, tree: true, place: byItem},
		{id: string(errid.IdByHand), reads: md, find: notTaken, tree: true},
		{id: string(errid.RetroTracked), reads: tracked.IsFile, find: aRetro, place: byCause, late: true},
		{id: ExampleRule, reads: md, find: noExample},
		{id: issuerefs.Defers, reads: md, find: issueRefs(issuerefs.Defers)},
		{id: issuerefs.Bare, reads: md, find: issueRefs(issuerefs.Bare)},
		{id: ErrRule, reads: isGo, find: errShape, tree: true},
	}
}

// checkFile runs the rules that read p, at the levels in force in the chat, and keeps their findings in an SE
// project. ok is false when no rule reads p. A deleted file has no findings of these rules: they are removed, and the
// error is sio.ErrNotFound.
func (t *checkRun) checkFile(chat, p string, tree bool) (found []store.Finding, ok bool, err error) {
	var rules []rule
	var ids []string
	for _, r := range fileRules(t.formats) {
		if r.reads(p) && !items.Planted(p) && (tree || !r.tree) {
			rules, ids = append(rules, r), append(ids, r.ids()...)
		}
	}
	if len(rules) == 0 {
		return nil, false, nil
	}
	in := t.layers(chat)
	b, err := t.Read(p)
	if isProse(t.X, p) {
		if ids = append(ids, store.ToolRule); err != nil {
			ids = nil // a deleted page has no findings at all
		}
	}
	if errors.Is(err, sio.ErrNotFound) && t.IsSE() {
		err = cmp.Or(t.keep(p, ids, nil), err)
	}
	if err != nil {
		return nil, true, err
	}
	for _, r := range rules {
		levels := map[string]string{} // of those of its IDs that are on
		for _, id := range r.ids() {
			if severity, on := store.Level(in, id, ""); on {
				levels[id] = severity
			}
		}
		if len(levels) == 0 {
			continue
		}
		fs := t.costs.timed(r.id, func() []store.Finding { return r.find(t.X, t, p, b) })
		old := t.old(r, levels[r.id], p, b, fs)
		for i, f := range fs {
			f.Rule, f.Path = cmp.Or(f.Rule, r.id), p
			if f.Severity = levels[f.Rule]; f.Severity == "" {
				continue
			}
			if old != nil && old[i] {
				f.Severity, _ = store.Level(in, r.id, "warning") // a level that the person set stands
			}
			found = append(found, f)
		}
	}
	if t.IsSE() { // what a rule that did not check found before stays open
		err = t.keep(p, slices.DeleteFunc(ids, t.didNot), alone(found))
	}
	return found, true, err
}

// badProse are the prose rules on the person's Markdown file (E6, F32, CR-13 #829): each break is a finding of its rule. The check keeps
// them in place of those of chk-037 too (Vale's, CR-13 #829: no tool runs).
func badProse(x sio.IO, t *checkRun, p string, b []byte) []store.Finding {
	if !isProse(x, p) {
		return nil
	}
	return t.told(p, b).prose()
}

// issueRefs is the rule of the package issuerefs (VC3.3, IF6): the findings of one of its rules for the Markdown
// file p. The package reads no issue and no forge.
func issueRefs(rule string) func(x sio.IO, _ *checkRun, p string, b []byte) []store.Finding {
	return func(_ sio.IO, t *checkRun, p string, b []byte) (out []store.Finding) {
		for _, f := range t.told(p, b).refs() {
			if f.Rule == rule {
				out = append(out, store.Finding{Line: f.Line, Cause: f.Cause, Remedy: f.Remedy})
			}
		}
		return out
	}
}

// contract is what the rules read of an entry of contracts.json: how many of each, whatever each one holds.
type contract struct{ Users, Uses, Errors []any }

// contractsIn gives the contracts of the file b, by their ID; none for a file of another form.
func contractsIn(b []byte) map[string]contract {
	var doc struct{ Contracts map[string]contract }
	if json.Unmarshal(b, &doc) != nil {
		return nil
	}
	return doc.Contracts
}

// noUsers is chk-029: a contract that no element uses.
func noUsers(_ sio.IO, _ *checkRun, _ string, b []byte) []store.Finding {
	var out []store.Finding
	all := contractsIn(b)
	for _, id := range slices.Sorted(maps.Keys(all)) {
		if len(all[id].Users) == 0 {
			out = append(out, store.Finding{Line: trace.LineOf(b, `"`+id+`"`), Cause: id + " has no users",
				Remedy: "name the elements that use " + id + " in its users, or remove " + id})
		}
	}
	return out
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
	if n == 0 {
		return ""
	}
	return ", " + say.Counted(n, "rule", "rules") + " not checked"
}

// summary is the answer of a check (C17): the count, then one line per finding with its remedy.
func summary(found []store.Finding) string {
	return strings.Join(append([]string{say.Counted(len(found), "finding", "findings")}, lines(found)...), "\n")
}

// lines gives one line per finding with its remedy.
func lines(fs []store.Finding) []string {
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

// aRetro is the rule retro.tracked: a file that is a retro report is a finding.
func aRetro(sio.IO, *checkRun, string, []byte) []store.Finding {
	return []store.Finding{{Cause: "a retro report is in the repository", Remedy: tracked.Out}}
}

// Breaks gives the look before a write: it runs those of the rules that can (rule.before) on the bytes b of the file p, and keeps
// nothing.
func Breaks(x sio.IO) func(p string, b []byte, rules []string) []store.Finding {
	return newRun(x).breaks
}

func (t *checkRun) breaks(p string, b []byte, rules []string) (out []store.Finding) {
	for _, r := range fileRules(t.formats) {
		if !r.before() || !r.reads(p) || !slices.ContainsFunc(r.ids(), func(id string) bool { return slices.Contains(rules, id) }) {
			continue
		}
		for _, f := range r.find(t.X, t, p, b) {
			if f.Rule = cmp.Or(f.Rule, r.id); slices.Contains(rules, f.Rule) {
				out = append(out, f)
			}
		}
	}
	return out
}
