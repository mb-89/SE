package checks

import (
	"errors"
	"maps"
	"path"
	"slices"
	"strings"

	"se/internal/checks/errshape"
	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/items"
)

// ErrRule is the rule that each error of SE's own code has the one shape: an ID that a manifest declares, and a remedy.
const ErrRule = "err.shape"

// isGo: a Go file of a program, no test.
func isGo(p string) bool { return path.Ext(p) == ".go" && !strings.HasSuffix(p, "_test.go") }

// errShape is err.shape: a finding for each place of the Go file p that makes an error out of the shape. A place that was so
// at the last push is a warning (old).
func errShape(_ sio.IO, t *checkRun, p string, b []byte) []Finding {
	places := t.errPlaces(p, b)
	if len(places) == 0 {
		return nil
	}
	old := t.old(p, places)
	var out []Finding
	for i, x := range places {
		f := Finding{Line: x.Line, Cause: "the error has " + strings.Join(x.Misses, ", "),
			Remedy: "give it an ID that the errors: of its module.yaml declares, and a remedy, or none: <why> where there is none"}
		if old[i] {
			f.Severity = "warning"
		}
		out = append(out, f)
	}
	return out
}

// errPlaces gives the places of the Go file p, with the bytes b, that make an error out of the shape.
func (t *checkRun) errPlaces(p string, b []byte) []errshape.Place {
	declared := func(id string) bool {
		t.elements()
		return t.errs[id]
	}
	of := errshape.Project{Declared: declared, Constant: func(pkg, name string) (string, bool) { return t.constant(p, pkg, name) }}
	if t.elements(); len(t.errs) > 0 { // only SE's own code has errors that a manifest declares: nobody else pays for the look
		of.Doors = map[string]errshape.Door{}
		t.rests.consts = append(t.rests.consts, path.Dir(p))
		for _, f := range t.factsIn(path.Dir(p)) {
			maps.Copy(of.Doors, f.doors)
		}
	}
	return errshape.Find(p, b, of)
}

// old says of each of the places of the file p whether the project had it at the last push: the same code that lacked the
// same. Git tells it, so nobody keeps a list, and the number of the old places can only fall. A place that moved to
// another file is old while the changed files hold no more of its kind than they did.
//
// ER1.3 to ER1.5 (#2773, #2774, #2775) bring that number to zero. ER1.5 then takes old and before out: each place has the
// level of the rule.
func (t *checkRun) old(p string, places []errshape.Place) []bool {
	t.rests.git = true
	out := make([]bool, len(places))
	was, err := t.past()
	if err != nil {
		t.miss(ErrRule, err)
	}
	if was == nil {
		return out
	}
	kind := func(x errshape.Place) string { return x.Code + "\x00" + strings.Join(x.Misses, "\x00") }
	count := func(t *checkRun, p string, by int, n map[string]int) {
		if b, err := t.read(p); err == nil {
			for _, x := range t.errPlaces(p, b) {
				n[kind(x)] += by
			}
		}
	}
	here := map[string]int{}
	count(was, p, 1, here)
	var more map[string]int // what the changed files hold now and did not hold then
	for i, x := range places {
		k := kind(x)
		if here[k] > 0 {
			here[k]--
			out[i] = true
			continue
		}
		if more == nil {
			more = map[string]int{}
			for _, q := range slices.Compact(slices.Sorted(slices.Values(append(slices.Clone(was.x.Files.(before).changed), p)))) {
				if isGo(q) && !items.Planted(q) {
					count(t, q, 1, more)
					count(was, q, -1, more)
				}
			}
		}
		out[i] = more[k] <= 0
	}
	return out
}

// before gives the files of the project as they were at the commit rev.
type before struct {
	sio.Files
	git     sio.VersionControl
	rev     string
	changed []string // the files that differ from rev now
}

func (f before) Read(p string) ([]byte, error) {
	if slices.Contains(f.changed, p) {
		return f.git.Show(f.rev, p)
	}
	return f.Files.Read(p)
}

func (f before) List(dir string) ([]string, error) {
	names, _ := f.Files.List(dir) // a folder that is gone now can have been there
	names = slices.DeleteFunc(names, func(n string) bool { return slices.Contains(f.changed, path.Join(dir, n)) })
	for _, p := range f.changed {
		if path.Dir(p) == path.Clean(dir) {
			if _, err := f.Read(p); err == nil {
				names = append(names, path.Base(p))
			}
		}
	}
	return names, nil
}

// past gives a run on the project as it was at the last push, read once per run; nil with no commit.
func (t *checkRun) past() (*checkRun, error) {
	if t.pastRead {
		return t.was, nil
	}
	head, err := t.x.VCS.Head("HEAD")
	if errors.Is(err, sio.ErrNotFound) || errors.Is(err, vcs.ErrNoRepo) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if t.pushedAt != head.ID {
		if t.pushed, err = settledFor(t.x.VCS, ErrRule); err != nil {
			return nil, err
		}
		t.pushedAt = head.ID
	}
	f := before{Files: t.x.Files, git: t.x.VCS, rev: t.pushed}
	if f.changed, err = t.x.VCS.Changed(f.rev); err != nil {
		return nil, err
	}
	x := t.x
	x.Files = f
	was := newRun(x)
	was.built = true
	if slices.ContainsFunc(f.changed, func(p string) bool { return path.Base(p) == manifestName }) {
		for _, p := range append(t.tree(), f.changed...) {
			if path.Base(p) == manifestName && !items.Planted(p) {
				was.element(p)
			}
		}
	} else {
		t.elements()
		was.errs = t.errs
	}
	t.was, t.pastRead = was, true
	return was, nil
}

// constant gives the string constant name of the package with the import path pkg, as the Go file p sees it; "" is the
// package of p.
func (t *checkRun) constant(p, pkg, name string) (string, bool) {
	dir := path.Dir(p)
	if pkg != "" {
		dir = t.folder(dir, pkg)
	}
	t.rests.consts = append(t.rests.consts, dir)
	for _, f := range t.factsIn(dir) {
		if v, ok := f.consts[name]; ok {
			return v, true
		}
	}
	return "", false
}

// folder gives the folder of the package pkg of SE: below the nearest folder above dir that holds it.
func (t *checkRun) folder(dir, pkg string) string {
	_, rel, _ := strings.Cut(pkg, "/")
	for {
		at := path.Join(dir, rel)
		if len(t.factsIn(at)) > 0 || dir == "." || dir == "/" {
			return at
		}
		dir = path.Dir(dir)
	}
}

// facts are what a Go file gives to the places of other files: its string constants, and its doors.
type facts struct {
	consts map[string]string
	doors  map[string]errshape.Door
}

func factsOf(p string, b []byte) facts {
	return facts{consts: errshape.Consts(b), doors: errshape.Doors(p, b)}
}

// factsIn gives the facts of each Go file of the folder dir, read once per project.
func (t *checkRun) factsIn(dir string) map[string]facts {
	if fs, ok := t.facts[dir]; ok {
		return fs
	}
	fs := map[string]facts{}
	names, _ := t.x.Files.List(dir) // a folder that is not there holds none
	for _, n := range names {
		if p := path.Join(dir, n); isGo(p) {
			if b, err := t.read(p); err == nil {
				fs[p] = factsOf(p, b)
			}
		}
	}
	t.facts[dir] = fs
	return fs
}

// factsChanged takes the bytes of the Go file p in (nil: it is gone), and says whether findings can rest on a constant or a
// door of it that is another now.
func (p *project) factsChanged(file string, b []byte) bool {
	fs, held := p.facts[path.Dir(file)]
	if !held || !isGo(file) {
		return false
	}
	now := factsOf(file, b)
	if maps.Equal(fs[file].consts, now.consts) && maps.Equal(fs[file].doors, now.doors) {
		return false
	}
	fs[file] = now
	return true
}
