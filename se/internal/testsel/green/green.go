// Package green compares the code of a project with its elements at a green point: a push in which an integration test
// passes. The step that lists the elements says where the code of each one is and which others it may use.
package green

import (
	"errors"
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/checks/store"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/releases"
	"se/internal/items"
	"se/internal/keep"
	"se/internal/msg"
	"se/internal/sentinel/sentinelname"
	"se/internal/state"
	"se/internal/testsel"
	"se/internal/testsel/elements"
	"se/internal/testsel/words"
	"se/internal/work/output"
	wstate "se/internal/work/state"
)

// greenSaid holds the version of SE that told that only Go is compared for its uses.
const greenSaid = ".se/results/green.said.txt"

// Point compares the code of the project with its elements when the push with the changed files is a green point:
// the test of an integration test passes on it. run is what the tests of the push gave, and own says that the test command of the project
// passed. It gives nothing for a project that lists no elements, or for a push that is no green point.
func Point(x sio.IO, run testsel.Outcome, changed []string, own bool) (found []api.Finding, notes []cli.Note, err error) {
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
		if id := testID(i.Labels["Test"]); id != "" && (run.Passes(id) || own && slices.ContainsFunc(changed, isCode) && there(x, id)) {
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
	var els []elements.Element
	for _, i := range list {
		els = append(els, elements.Element{ID: i.ID, Paths: paths(i.Labels["Files"], tree), Uses: usesOf(i.Labels["Uses"], arch.Items.Prefix)})
	}
	files := slices.DeleteFunc(slices.Clone(tree), func(p string) bool {
		return !isCode(p) || keep.IsTest(p) || besides(steps, p) || elements.Of(els, p) == nil && generated(x, p)
	})
	uses, err := usesIn(x, run, files)
	if err != nil {
		return nil, nil, err
	}
	found = elements.Departures(at.ID, arch.In, els, files, uses)
	for i := range found {
		found[i].Cause += ", at green point " + words.Brief(points)
	}
	if slices.ContainsFunc(files, func(p string) bool { return testsel.Language(p) != "go" }) {
		now, err := tellNow(x)
		if err != nil {
			return nil, nil, err
		}
		if now {
			notes = append(notes, cli.Note{Cause: "which element uses which is compared for Go only", Remedy: "read the imports of the other code by hand"})
		}
	}
	return store.InForce(x, found), notes, nil
}

// tellNow says whether SE tells now that only Go is compared for its uses: once per version of SE, on each machine.
func tellNow(x sio.IO) (bool, error) {
	if was, err := x.Files.Read(greenSaid); err == nil && string(was) == releases.This()+"\n" {
		return false, nil
	}
	return true, x.Files.Write(greenSaid, []byte(releases.This()+"\n"), sentinelname.ModuleName)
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
	return testsel.Language(p) != "" && path.Ext(p) != ".mod" && path.Ext(p) != ".sum"
}

// besides says whether p is no code of the program: test data, a library that was copied in, a hidden folder of a tool, or
// the output of a step that does not build.
func besides(steps []state.Step, p string) bool {
	if items.Planted(p) || slices.ContainsFunc(strings.Split(p, "/"), func(d string) bool {
		return strings.HasPrefix(d, ".") || d == "vendor" || slices.Contains(output.Junk(), d)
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
	return err == nil && keep.Made(b[:min(len(b), 1000)])
}

// usesIn gives which folder of the Go code in files imports which. run knows what go list said to the tests of the push.
func usesIn(x sio.IO, run testsel.Outcome, files []string) ([]elements.Use, error) {
	if !slices.ContainsFunc(files, func(p string) bool { return testsel.Language(p) == "go" }) {
		return nil, nil
	}
	imports, err := run.Imports(x)
	if err != nil {
		return nil, err
	}
	code := map[string]bool{} // the folders with code to compare
	for _, f := range files {
		code[path.Dir(f)] = true
	}
	var out []elements.Use
	for from, tos := range imports {
		for _, to := range tos {
			if code[from] && code[to] {
				out = append(out, elements.Use{From: from, To: to})
			}
		}
	}
	return out, nil
}
