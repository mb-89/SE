package testsel

import (
	"cmp"
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/checks/finds"
	"se/internal/checks/trace"
	"se/internal/checks/worktree"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/releases"
	"se/internal/items"
	"se/internal/msg"
	"se/internal/state"
	wstate "se/internal/work/state"
)

// This file compares the code of a project with its elements at a green point: a push in which an integration test
// passes. The step that lists the elements says where the code of each one is and which others it may use.

// GreenRule is the rule of code that differs from the elements.
const GreenRule = string(errid.BuildDeparts)

// greenSaid holds the version of SE that told that only Go is compared for its uses.
const greenSaid = resultsDir + "green.said.txt"

// Element is one element of the project: its id, the paths of its code that are there, and the elements that it may use.
type Element struct {
	ID          string
	Paths, Uses []string
}

// Use says that the code in the folder From imports the code in the folder To.
type Use struct{ From, To string }

// Departures gives what differs from the elements els of the step (its id) whose output is in the folder in: a use that
// no element allows, and a code file that belongs to no element. files are the code files, uses the uses of the code.
func Departures(step, in string, els []Element, files []string, uses []Use) []finds.Finding {
	found := func(p, cause, remedy string) finds.Finding {
		return finds.Finding{Rule: GreenRule, Path: p, Severity: "error", Cause: cause, Remedy: remedy + in + " and run se " + step}
	}
	var out []finds.Finding
	said := map[Use]bool{}
	uses = slices.Clone(uses)
	slices.SortFunc(uses, func(a, b Use) int { return cmp.Or(cmp.Compare(a.From, b.From), cmp.Compare(a.To, b.To)) })
	for _, u := range uses {
		from, to := ofFolder(els, files, u.From), ofFolder(els, files, u.To)
		if from == nil || to == nil || from.ID == to.ID || slices.Contains(from.Uses, to.ID) || said[u] {
			continue
		}
		said[u] = true
		out = append(out, found(u.From, fmt.Sprintf("forbidden dependency: %s imports %s (%s may not use %s)", u.From, u.To, from.ID, to.ID),
			"change the code, or change "+from.ID+" in "))
	}
	lost := lostFiles(els, files)
	for _, p := range lost {
		out = append(out, found(p, p+" belongs to no element of "+step, "move it, or name it in the Files of an element in "))
	}
	for _, e := range els {
		if len(lost) > 0 && len(e.Paths) == 0 {
			out = append(out, found(in, e.ID+" names no code that is there", "correct the Files of "+e.ID+" in "))
		}
	}
	slices.SortStableFunc(out, func(a, b finds.Finding) int { return cmp.Compare(a.Path, b.Path) })
	return out
}

// holds gives the length of the path of the element that holds the file or folder p, the longest one; -1 for none.
func (e Element) holds(p string) int {
	n := -1
	for _, o := range e.Paths {
		switch {
		case o == ".":
			n = max(n, 0)
		case p == o || strings.HasPrefix(p, o+"/"):
			n = max(n, len(o))
		}
	}
	return n
}

// ofPath gives the element with the longest path that holds p; nil for none.
func ofPath(els []Element, p string) *Element {
	var best *Element
	n := -1
	for i, e := range els {
		if l := e.holds(p); l > n {
			best, n = &els[i], l
		}
	}
	return best
}

// ofFolder gives the element of the Go package in the folder dir: the one that all its files belong to, else the one that
// holds the folder.
func ofFolder(els []Element, files []string, dir string) *Element {
	var of *Element
	for _, f := range files {
		if path.Dir(f) != dir || path.Ext(f) != ".go" {
			continue
		}
		e := ofPath(els, f)
		if e == nil || of != nil && of != e {
			return ofPath(els, dir)
		}
		of = e
	}
	return cmp.Or(of, ofPath(els, dir))
}

// lostFiles gives the files that no element holds, in order. A folder with two or more code files, all of them such ones,
// stands for them, with a "/" at its end.
func lostFiles(els []Element, files []string) []string {
	all, none := map[string]int{}, map[string]int{} // per folder: its code files, and those of no element
	var lost []string
	for _, f := range files {
		no := ofPath(els, f) == nil
		if no {
			lost = append(lost, f)
		}
		for d := path.Dir(f); d != "."; d = path.Dir(d) {
			all[d]++
			if no {
				none[d]++
			}
		}
	}
	for i, f := range lost {
		for d := path.Dir(f); d != "." && none[d] == all[d]; d = path.Dir(d) {
			if all[d] > 1 {
				lost[i] = d + "/"
			}
		}
	}
	slices.Sort(lost)
	return slices.Compact(lost)
}

// GreenPoint compares the code of the project with its elements when the push with the changed files is a green point:
// the test of an integration test passes on it. run is what the tests of the push gave, and own says that the test command of the project
// passed. It gives nothing for a project that lists no elements, or for a push that is no green point.
func GreenPoint(x sio.IO, run Outcome, changed []string, own bool) (found []finds.Finding, notes []cli.Note, err error) {
	steps, err := state.Model(x.Files, x.VCS)
	if err != nil {
		return nil, nil, err
	}
	at, arch := holdWith(steps, "Files", "Uses")
	_, tests := holdWith(steps, "Test", "Needs")
	if arch.Items == nil || tests.Items == nil {
		return nil, nil, nil
	}
	list, err := wstate.Items(tests, x.Files)
	if err != nil {
		return nil, nil, err
	}
	var points []string
	for _, i := range list {
		if id := testID(i.Labels["Test"]); id != "" && (run.passes(id) || own && slices.ContainsFunc(changed, isCode) && there(x, id)) {
			points = append(points, i.ID)
		}
	}
	if len(points) == 0 {
		return nil, nil, nil
	}
	list, err = wstate.Items(arch, x.Files)
	if err != nil || len(list) == 0 {
		return nil, nil, err
	}
	tree, err := x.VCS.Files("HEAD")
	if err != nil {
		return nil, nil, err
	}
	var els []Element
	for _, i := range list {
		els = append(els, Element{ID: i.ID, Paths: paths(i.Labels["Files"], tree), Uses: usesOf(i.Labels["Uses"], arch.Items.Prefix)})
	}
	files := slices.DeleteFunc(slices.Clone(tree), func(p string) bool {
		return !isCode(p) || trace.IsTest(p) || besides(steps, p) || ofPath(els, p) == nil && generated(x, p)
	})
	uses, err := goUses(x, run.listed, files)
	if err != nil {
		return nil, nil, err
	}
	found = Departures(at.ID, arch.In, els, files, uses)
	for i := range found {
		found[i].Cause += ", at green point " + Brief(points)
	}
	if slices.ContainsFunc(files, func(p string) bool { return language(p) != "go" }) {
		now, err := tellNow(x)
		if err != nil {
			return nil, nil, err
		}
		if now {
			notes = append(notes, cli.Note{Cause: "which element uses which is compared for Go only", Remedy: "read the imports of the other code by hand"})
		}
	}
	return finds.InForce(x, found), notes, nil
}

// tellNow says whether SE tells now that only Go is compared for its uses: once per version of SE, on each machine.
func tellNow(x sio.IO) (bool, error) {
	if was, err := x.Files.Read(greenSaid); err == nil && string(was) == releases.This()+"\n" {
		return false, nil
	}
	return true, x.Files.Write(greenSaid, []byte(releases.This()+"\n"), owner)
}

// holdWith gives the step whose output has items with these labels, and what it must hold.
func holdWith(steps []state.Step, labels ...string) (state.Step, msg.Hold) {
	for _, s := range steps {
		for _, h := range s.Holds {
			if h.Items != nil && !slices.ContainsFunc(labels, func(l string) bool {
				return !slices.ContainsFunc(h.Items.Labels, func(n msg.Named) bool { return n.Name == l })
			}) {
				return s, h
			}
		}
	}
	return state.Step{}, msg.Hold{}
}

// passes says whether the test id passed in the run, or was needed and its pass was kept. The cases of a test with
// parameters ("<id>[1]") stand for it.
func (o Outcome) passes(id string) bool {
	is := func(t string) bool { return t == id || strings.HasPrefix(t, id+"[") }
	ok := false
	for _, t := range o.Tests {
		if is(t.ID) {
			if t.Result != "pass" {
				return false
			}
			ok = true
		}
	}
	return ok || o.Left[id] == ReasonPassed || o.Left[id] == ReasonContract || slices.ContainsFunc(o.Held, is)
}

// tokens gives the parts of a value that a person wrote: "`src/a/`, src/b.go and src/c.".
func tokens(v string) []string {
	var out []string
	for _, t := range strings.FieldsFunc(v, func(r rune) bool { return strings.ContainsRune(" \t\n,;()`*\"'|", r) }) {
		if t = strings.TrimRight(t, "."); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// testID gives the id of the test in a value; its file alone when the value names no test.
func testID(v string) string {
	ts := tokens(v)
	for _, has := range []string{"::", "/", "."} {
		if i := slices.IndexFunc(ts, func(t string) bool { return strings.Contains(t, has) }); i >= 0 {
			return ts[i]
		}
	}
	return ""
}

// there says whether the file of the test id is there, also when it does not read.
func there(x sio.IO, id string) bool {
	file, _, _ := strings.Cut(id, "::")
	_, err := x.Files.Read(file)
	return !errors.Is(err, sio.ErrNotFound)
}

// paths gives the files and folders of the tree that a value names. "./" is the whole tree.
func paths(v string, tree []string) []string {
	var out []string
	for _, t := range tokens(strings.ReplaceAll(v, "*", "")) { // src/a/** is src/a
		p := path.Clean(t)
		if p == "." || slices.ContainsFunc(tree, func(f string) bool { return f == p || strings.HasPrefix(f, p+"/") }) {
			out = append(out, p)
		}
	}
	return out
}

// usesOf gives the ids of the elements that the first sentence of a value names.
func usesOf(v, prefix string) []string {
	v, _, _ = strings.Cut(v, "\n\n")
	v, _, _ = strings.Cut(v, ". ")
	var out []string
	for _, m := range regexp.MustCompile(`\b`+prefix+`0*([0-9]+)\b`).FindAllStringSubmatch(v, -1) {
		out = append(out, prefix+m[1])
	}
	return out
}

// isCode says whether p is a file in a language that SE knows.
func isCode(p string) bool {
	return language(p) != "" && path.Ext(p) != ".mod" && path.Ext(p) != ".sum"
}

// besides says whether p is no code of the program: test data, a library that was copied in, a hidden folder of a tool, or
// the output of a step that does not build.
func besides(steps []state.Step, p string) bool {
	if items.Planted(p) || slices.ContainsFunc(strings.Split(p, "/"), func(d string) bool {
		return strings.HasPrefix(d, ".") || d == "vendor" || slices.Contains(wstate.Junk(), d)
	}) {
		return true
	}
	return slices.ContainsFunc(steps, func(s state.Step) bool {
		return wstate.OwnerOf(s.Owns, p) != "" && !slices.ContainsFunc(s.Holds, func(h msg.Hold) bool { return h.Tests == "pass" })
	})
}

// generated says whether a program wrote the file p.
func generated(x sio.IO, p string) bool {
	b, err := x.Files.Read(p)
	return err == nil && worktree.Made(b[:min(len(b), 1000)])
}

// goUses gives which folder of Go code imports which, over all modules of the project. listed is what the tests of the
// push learned from go list; with none, it asks go.
func goUses(x sio.IO, listed []listing, files []string) ([]Use, error) {
	if !slices.ContainsFunc(files, func(p string) bool { return language(p) == "go" }) {
		return nil, nil
	}
	if len(listed) == 0 {
		mods, err := goModules(x, nil)
		if err != nil {
			return nil, err
		}
		for _, m := range mods {
			plain, _, dirs, err := goPackages(x, m)
			if err != nil {
				return nil, err
			}
			listed = append(listed, listing{plain: plain, dirs: dirs})
		}
	}
	dirs := map[string]string{}
	for _, l := range listed {
		for ip, d := range l.dirs {
			dirs[ip] = d
		}
	}
	code := map[string]bool{} // the folders with code to compare
	for _, f := range files {
		code[path.Dir(f)] = true
	}
	var out []Use
	for _, l := range listed {
		for ip, p := range l.plain {
			for _, to := range p.Imports {
				if d, ok := dirs[to]; ok && code[dirs[ip]] && code[d] {
					out = append(out, Use{dirs[ip], d})
				}
			}
		}
	}
	return out, nil
}
