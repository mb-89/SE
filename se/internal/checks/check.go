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

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/git"
	"se/internal/state"
)

// Check is `se check` (C17): `se check <path>...`, `se check --changed` (every file changed since the last
// checkpoint) or `se check --all` (every file of the tree: committed, and untracked but not ignored). With
// `--release` it reads the project settings and the defaults only, never a chat's (Q9: E8 at release). A relative
// path is the working folder's. A path outside the repository, or one that is not there, is refused (a file that is
// gone with open findings is checked: they close). One path that no check reads is not built yet.
func Check(x sio.IO, args []string) cli.Answer {
	const usage = "se check <path>, se check --changed or se check --all [--release]"
	var paths []string
	var changed, all, release bool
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
				return cli.Refuse("unknown option "+a, usage)
			}
			p, err := x.Files.Rel(x.Path(a))
			if err != nil {
				return cli.Refuse(err.Error(), "check a file of the repository: "+usage)
			}
			paths = append(paths, p)
		}
	}
	if n := len(slices.DeleteFunc([]bool{changed, all, len(paths) > 0}, func(b bool) bool { return !b })); n != 1 {
		return cli.Refuse("name the files to check once", usage)
	}
	for _, p := range paths {
		if !exists(x.Files, p) && !slices.Contains(Gone(x, nil), p) {
			return cli.Refuse("no file "+p, nearest(x, p, usage))
		}
	}
	var err error
	switch {
	case changed:
		paths, err = sinceCheckpoint(x.Git)
	case all:
		paths, err = Tree(x.Git)
		paths = append(paths, Gone(x, paths)...)
	}
	if err != nil {
		return cli.Fail("cannot list the files to check ("+git.Line(err)+")", "se check <path>")
	}
	chat := x.Harness.Caller(x.Env).Chat
	if release {
		chat = ""
	}
	found, read, err := Paths(x, chat, paths)
	var nw state.Newer
	switch {
	case errors.Is(err, sio.ErrNotImplemented) || err == nil && len(args) == 1 && len(paths) == 1 && read == 0 && exists(x.Files, paths[0]):
		return cli.Stub()
	case errors.As(err, &nw):
		return cli.Refuse(nw.Refusal())
	case err != nil:
		return cli.Fail("cannot check ("+err.Error()+")", "se check "+strings.Join(args, " "))
	}
	if changed || all {
		return cli.Result(fmt.Sprintf("checked %d files: ", read) + summary(found))
	}
	return cli.Result(summary(found))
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
	near := cli.Near(path.Base(p), names)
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
func Tree(g sio.Git) ([]string, error) {
	committed, err := g.Files("HEAD")
	if err != nil {
		return nil, err
	}
	changed, err := g.Changed("HEAD")
	if err != nil {
		return nil, err
	}
	return slices.Compact(slices.Sorted(slices.Values(append(committed, changed...)))), nil
}

// Gone gives the paths of the open findings that are not in paths and whose file is gone: a check of them closes
// the findings of its rules there (C05: a checker closes its own finding when the cause is gone). A whole-tree
// check (--all, the release) adds them.
func Gone(x sio.IO, paths []string) []string {
	open, _ := Open(x) // no findings to read: none to close
	var out []string
	for _, f := range open {
		if _, err := x.Files.Read(f.Path); errors.Is(err, sio.ErrNotFound) && !slices.Contains(paths, f.Path) && !slices.Contains(out, f.Path) {
			out = append(out, f.Path)
		}
	}
	return out
}

// exists says whether the file p is there.
func exists(f sio.Files, p string) bool {
	_, err := f.Read(p)
	return !errors.Is(err, sio.ErrNotFound)
}

// sinceCheckpoint gives the files changed since the last checkpoint: the newest commit with an `SE-Step:` trailer
// (C02), else the first commit.
func sinceCheckpoint(g sio.Git) ([]string, error) {
	log, err := g.Log("HEAD")
	if err != nil {
		return nil, err
	}
	base := log[len(log)-1].ID
	if i := slices.IndexFunc(log, func(c sio.Commit) bool { return c.Trailers.Get("SE-Step") != "" }); i >= 0 {
		base = log[i].ID
	}
	return g.Changed(base)
}

// Paths runs the checks of each path at the levels in force in the chat ("" for a release: the project settings
// and the defaults only, Q9) and keeps their findings in an SE project (C05). read counts the paths a check read;
// a deleted path has no findings.
func Paths(x sio.IO, chat string, ps []string) (found []Finding, read int, err error) {
	return paths(x, chat, ps, true)
}

// paths is Paths; without tree, the rules that read the whole tree do not run (after a tool call, Q1).
func paths(x sio.IO, chat string, ps []string, tree bool) (found []Finding, read int, err error) {
	for _, p := range ps {
		var fs, more []Finding
		ok, prosed := false, isProse(p)
		if prosed {
			fs, err = prose(x, chat, p)
		}
		if err == nil {
			more, ok, err = checkFile(x, chat, p, tree)
		}
		switch {
		case errors.Is(err, sio.ErrNotFound):
			err = nil
			continue
		case err != nil:
			return nil, read, err
		case ok || prosed:
			read++
		}
		found = append(found, append(fs, more...)...)
	}
	return found, read, nil
}

// isProse: the person's Markdown files are prose (F32); a Markdown file an element owns is not.
func isProse(p string) bool { return path.Ext(p) == ".md" && files.Default().Owner(p) == "" }

// After answers a tool call after it ran (C29): the findings on the file that Write, Edit or MultiEdit changed go
// to the agent, Vale's on a prose file included (E6, F32); a relative path is the call's folder's. No check runs
// in a foreign project (C13), or on a file outside the repository. Nothing is logged: the guard logged the call
// before it ran (C31 counts each unguarded call once).
//
// more gives the findings other elements report on the changed file and a line to add (E7: the tests it affects
// with no pass, F27, and their background run, F30).
func After(x sio.IO, ev sio.Event, more func(x sio.IO, chat, p string) ([]Finding, string)) cli.Answer {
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
	found, _, err := paths(x, ev.Chat, []string{p}, false)
	line := ""
	if more != nil && err == nil {
		var fs []Finding
		fs, line = more(x, ev.Chat, p)
		found, err = append(found, fs...), apply(x, ev.Chat, fs)
	}
	if err != nil {
		return cli.Result("").Warn("cannot check "+p+" ("+err.Error()+")", "se check "+p)
	}
	if len(found) == 0 {
		return cli.Result(line)
	}
	return cli.Result(strings.TrimSuffix(summary(found)+"\n"+line, "\n"))
}

// prose runs Vale on the person's Markdown file in the chat: its alerts are findings of the prose rule at its
// level in force (warnings now, F32); when Vale does not run, the finding se-001 at the level of toolLevel (CR-6
// E3, CR-7 G7). They replace the file's earlier findings of these rules (when Vale did not run, its earlier
// findings stay); a deleted file's findings are removed, and the error is sio.ErrNotFound. Only an SE project keeps
// them (C13).
func prose(x sio.IO, chat, p string) ([]Finding, error) {
	if _, err := x.Files.Read(p); err != nil {
		if errors.Is(err, sio.ErrNotFound) && state.Mode(x) == "SE" {
			err = cmp.Or(keep(x.Files, p, nil, nil), err) // a deleted file has no findings
		}
		return nil, err
	}
	in := state.Read(x, Settings(), chat)
	alerts, err := Vale(x, p)
	found, ids := []Finding{}, []string{toolRule}
	if err != nil {
		if severity, on := toolLevel(in, "vale"); on {
			found = append(found, Finding{Rule: toolRule, Path: p, Severity: severity,
				Cause: valeCause(err), Remedy: valeRemedy(x, p, err)})
		}
	} else {
		ids = append(ids, served("vale")...)
		severity, on := level(in, proseRule, "")
		for _, f := range alerts {
			if on {
				f.Severity = severity
				found = append(found, f)
			}
		}
	}
	if state.Mode(x) == "SE" {
		if err := errors.Join(keep(x.Files, p, ids, found), apply(x, chat, in.Found())); err != nil {
			return nil, fmt.Errorf("cannot keep the findings of %s (%w)", p, err)
		}
	}
	return found, nil
}

// valeCause is the cause of a Vale that did not run: Vale's runtime error, or why it could not start, without the
// remedy the programs module adds (the finding has its own remedy).
func valeCause(err error) string {
	if errors.As(err, new(runError)) {
		return "Vale did not run (" + err.Error() + ")"
	}
	why, _, _ := strings.Cut(err.Error(), ";")
	if rest, ok := strings.CutPrefix(why, "vale "); ok {
		return "Vale " + rest
	}
	return "Vale did not run (" + why + ")"
}

// valeRemedy is the remedy of a Vale that did not run on p: Vale's runtime error is fixed in the project's Vale
// settings (se new writes a missing .vale.ini, CR-8 H2); a Vale that is missing or answers what SE cannot read is
// repaired by the installer (C38).
func valeRemedy(x sio.IO, p string, err error) string {
	if !errors.As(err, new(runError)) {
		return "RUNME setup install vale"
	}
	if !exists(x.Files, ValeConfig) {
		return "se new (it writes the missing " + ValeConfig + ")"
	}
	if b, _ := x.Files.Read(ValeConfig); strings.Contains(string(b), ".vale/styles") { // SE's settings name SE's style
		for p := range valeStyle() {
			if !exists(x.Files, p) {
				return "se new (it writes SE's missing Vale style)"
			}
		}
	}
	return "fix " + ValeConfig + " as Vale says, then se check " + p
}

// toolLevel gives the severity of se-001 for a check tool that did not run (C05, CR-6 E3): the level the person set
// for se-001, else the strictest level in force of the rules the tool serves; false when se-001 is off or the tool
// serves no rule that is on.
func toolLevel(in state.Layers, tool string) (string, bool) {
	severity, on := level(in, toolRule, "")
	if v, _ := in.Get("rule." + toolRule + ".level"); !on || v.Scope != "default" {
		return severity, on
	}
	strictest := len(severities())
	for _, id := range served(tool) {
		if s, on := level(in, id, ""); on && slices.Contains(severities(), s) {
			strictest = min(strictest, slices.Index(severities(), s))
		}
	}
	if strictest == len(severities()) {
		return "", false
	}
	return severities()[strictest], true
}

// rule is a check of one kind of file. Its level in force comes from C04. A tree rule reads the whole tree too:
// it does not run after a tool call (Q1: hook 0.2 s, trace check 2 s).
type rule struct {
	id    string
	reads func(p string) bool
	find  func(x sio.IO, p string, b []byte) []Finding // checkFile sets Rule, Path and Severity
	tree  bool
}

// fileRules are the rules that read one file: the checks built so far.
func fileRules() []rule {
	contracts := func(p string) bool { return path.Base(p) == "contracts.json" }
	md := func(p string) bool { return path.Ext(p) == ".md" }
	return []rule{
		{id: "des-004", reads: contracts, find: noUsers},
		{id: "se-002", reads: func(p string) bool { return formatOf(p) != "" }, find: noFormat},
		{id: "doc-001", reads: md, find: brokenLinks},
		{id: "tpl-001", reads: md, find: templateGap},
		{id: "mod-001", reads: isCode, find: blockUse},
		{id: "tst-003", reads: isCode, find: staleSuite},
		{id: "trc-001", reads: func(p string) bool { return md(p) || isCode(p) }, find: untraced, tree: true},
		{id: "tst-002", reads: contracts, find: untested, tree: true},
	}
}

// toolRule is SE's rule of a check tool that did not run (C05).
const toolRule = "se-001"

// FailRule is SE's rule of its own failure (C05, CR-7 G5; C43 use 4, F10): a command answered "se: critical". It is
// a warning (CR-11 K8), on the path "se <command>" ("se state"); the same command working again closes it (app.failed).
const FailRule = "se-006"

// levels gives the default levels of the rules (C04); fileRules holds the checks built so far. E6 declares SE's own
// rules too (C05, CR-6 E3): se-001 a check tool did not run (the strictest rule it serves: Vale serves the prose
// rules, warnings for now, F32: toolLevel); se-002 a stored file without its format line (C41); se-003 the op log not written
// (C06); se-005 a trailer names an unknown step (C42); se-006 SE failed (C43 use 4); se-007 tests did not run (C32
// error 2, E7 reports it); se-008 SE's own machinery not in force (C25); se-009 the OS door's suite (C44). No rule is
// locked (C04): each has rule.<id>.on and .level. A person's level replaces the reporter's severity.
func levels() map[string]string {
	return map[string]string{"des-004": "error", "doc-001": "warning", "doc-003": "warning", "tpl-001": "warning",
		"trc-001": "warning", "mod-001": "error", "tst-002": "error", "tst-003": "error",
		"se-001": "warning", "se-002": "error", "se-003": "warning", "se-005": "warning",
		"se-006": "warning", "se-007": "warning", "se-008": "critical", "se-009": "warning", "tst-001": "error"}
}

// level gives the severity of the rule id in force (C04), and false when the rule is off. reported is the
// severity its reporter gave, which stands unless the person set the rule's level; "" takes the level in force.
func level(in state.Layers, id, reported string) (string, bool) {
	for _, k := range []string{"rule.all.on", "rule." + id + ".on"} {
		if v, _ := in.Get(k); v.Value == false {
			return "", false
		}
	}
	v, _ := in.Get("rule." + id + ".level")
	if s, ok := v.Value.(string); ok && (reported == "" || v.Scope != "default") {
		return s, true
	}
	return reported, true
}

// Settings are the settings E6 reads, with their defaults (C04).
func Settings() map[string]any {
	m := map[string]any{"rule.all.on": true}
	for id, level := range levels() {
		m["rule."+id+".on"], m["rule."+id+".level"] = true, level
	}
	m[releaseBranch] = "release" // E8 declares it too (land.Settings): the guard reads it
	for _, s := range replaced() {
		m["step."+s.ID+".manual"] = cmp.Or(s.Manual, manualDefault)
	}
	return m
}

// checkFile runs the rules that read p, at the levels in force in the chat, and keeps their findings in an SE
// project, with the findings of its settings read. ok is false when no rule reads p. A deleted file has no
// findings of these rules: they are removed, and the error is sio.ErrNotFound.
func checkFile(x sio.IO, chat, p string, tree bool) (found []Finding, ok bool, err error) {
	var rules []rule
	var ids []string
	for _, r := range fileRules() {
		if r.reads(p) && (tree || !r.tree) {
			rules, ids = append(rules, r), append(ids, r.id)
		}
	}
	if len(rules) == 0 {
		return nil, false, nil
	}
	in := state.Read(x, Settings(), chat) // the settings, read once
	b, err := x.Files.Read(p)
	if errors.Is(err, sio.ErrNotFound) && state.Mode(x) == "SE" {
		err = cmp.Or(keep(x.Files, p, ids, nil), err)
	}
	if err != nil {
		return nil, true, err
	}
	for _, r := range rules {
		severity, on := level(in, r.id, "")
		if !on {
			continue
		}
		for _, f := range r.find(x, p, b) {
			f.Rule, f.Path, f.Severity = r.id, p, severity
			found = append(found, f)
		}
	}
	if state.Mode(x) == "SE" {
		err = errors.Join(keep(x.Files, p, ids, found), apply(x, chat, in.Found()))
	}
	return found, true, err
}

// noUsers is des-004: a contract that no element uses.
func noUsers(_ sio.IO, _ string, b []byte) []Finding {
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
