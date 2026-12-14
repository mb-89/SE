// Package checks is E6 Checks.
package checks

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/git"
	"se/internal/msg"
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
func Tree(g sio.VersionControl) ([]string, error) {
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
func sinceCheckpoint(g sio.VersionControl) ([]string, error) {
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

// Paths runs the rule list (Rules, CK1.3 M8) over each path of the working tree at the levels in force in the chat
// ("" for a release: the project settings and the defaults only, Q9), and keeps their findings in an SE project
// (C05). read counts the paths a rule read; a deleted path has no findings. The rules that read the whole tree at
// once (the Git boundary) run in the monitors only.
func Paths(x sio.IO, chat string, ps []string) (found []Finding, read int, err error) {
	in := state.Read(x, Settings(), chat) // the settings, read once
	set := personSettings(in)
	c := Ctx{View: workView{x}, Stale: ioStale(x)}
	se := state.Mode(x) == "SE"
	for _, p := range ps {
		var rs []Rule
		var owned []string
		for _, r := range Rules() {
			if r.Reads != nil && r.Reads(p) {
				rs, owned = append(rs, r), append(owned, r.reports()...)
			}
		}
		if len(rs) == 0 {
			continue
		}
		b, err := x.Files.Read(p)
		switch {
		case errors.Is(err, sio.ErrNotFound):
			if se {
				if err := keep(x.Files, p, owned, nil); err != nil {
					return nil, read, err
				}
			}
			continue
		case err != nil:
			return nil, read, err
		}
		read++
		var fs []Finding
		for _, r := range rs {
			got, err := r.run(c, Doc{Path: p, Data: b})
			if err != nil {
				return nil, read, fmt.Errorf("the rule %s on %s: %w", r.ID, p, err)
			}
			for _, f := range leveled(set, got) {
				fs = append(fs, Finding{Rule: f.Rule, Path: f.Path, Line: f.Line, Severity: f.Severity,
					Cause: f.Cause, Remedy: f.Remedy})
			}
		}
		if se {
			if err := keep(x.Files, p, owned, fs); err != nil {
				return nil, read, err
			}
		}
		found = append(found, fs...)
	}
	if se {
		err = apply(x, chat, in.Found())
	}
	return found, read, err
}

// personSettings gives the settings finding.<rule> that a person set, as settings/effective holds them.
func personSettings(in state.Layers) []msg.Settings {
	var out []msg.Settings
	for _, r := range Rules() {
		for _, id := range r.reports() {
			if v, _ := in.Get("finding." + id); v.Scope != "default" && v.Value != nil {
				out = append(out, msg.Settings{Key: "finding." + id, Value: v.Value, Origin: v.Scope})
			}
		}
	}
	return out
}

// ioStale asks the test selection whether the suite of an I/O module is stale (F39). Its results are in the
// project's store until results/tests has a writer (CK3.4).
func ioStale(x sio.IO) func(m Module) (bool, bool) {
	return func(m Module) (bool, bool) {
		args, _ := json.Marshal(map[string]string{"module": m.Name, "folder": m.Folder})
		stale, err := api.Call(x, "E7.io_stale", args)
		return stale == true, err == nil
	}
}

// workView is the working tree as a View.
type workView struct{ x sio.IO }

func (v workView) Read(p string) ([]byte, error) { return v.x.Files.Read(p) }
func (v workView) Paths() ([]string, error)      { return Tree(v.x.Git) }

// isProse: the person's Markdown files are prose (F32); a Markdown file an element owns is not.
func isProse(p string) bool { return path.Ext(p) == ".md" && files.Default().Owner(p) == "" }

// FailRule is SE's rule of its own failure (C05, CR-7 G5; C43 use 4, F10): a command answered "se: critical". It is
// a warning (CR-11 K8), on the path "se <command>" ("se state"); the same command working again closes it (app.failed).
const FailRule = "se-006"

// levels gives the default levels of SE's rules that other code raises (C04, C05, CR-6 E3); the rules of the rule
// list have theirs in Rules() and their settings finding.<rule> (CK1.3). se-001 a check tool did not run; se-003
// the op log not written (C06); se-005 a trailer names an unknown step (C42); se-006 SE failed (C43 use 4); se-007
// tests did not run (C32 error 2, E7 reports it); se-008 SE's own machinery not in force (C25); se-009 the OS
// door's suite (C44); tst-001 a test fails. No rule is locked (C04): each has rule.<id>.on and .level. A person's
// level replaces the reporter's severity.
func levels() map[string]string {
	return map[string]string{"se-001": "warning", "se-003": "warning", "se-005": "warning", "se-006": "warning",
		"se-007": "warning", "se-008": "critical", "se-009": "warning", "tst-001": "error"}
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
	for _, r := range Rules() {
		for _, id := range r.reports() {
			m["finding."+id] = r.Severity
		}
	}
	m[releaseBranch] = "release" // E8 declares it too (land.Settings): the guard reads it
	for k, v := range stepDefaults() {
		m[k] = v
	}
	return m
}

// noUsers is des-004: a contract that no element uses.
func noUsers(_ Ctx, d Doc) []Hit {
	b := d.Data
	var doc struct {
		Contracts map[string]struct {
			Users []string `json:"users"`
		} `json:"contracts"`
	}
	if json.Unmarshal(b, &doc) != nil {
		return nil
	}
	var out []Hit
	for _, id := range slices.Sorted(maps.Keys(doc.Contracts)) {
		if len(doc.Contracts[id].Users) == 0 {
			out = append(out, Hit{Line: lineOf(b, `"`+id+`"`), Cause: id + " has no users",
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

// Summary is the answer of a check: the count, then one line per finding with its remedy.
func Summary(found []Finding) string { return summary(found) }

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
