package checks

import (
	"maps"
	"path"
	"strings"

	"se/internal/checks/errshape"
	sio "se/internal/io"
)

// ErrRule is the rule that each error of SE's own code has the one shape: an ID that a manifest declares, and a remedy.
const ErrRule = "err.shape"

// isGo: a Go file of a program, no test.
func isGo(p string) bool { return path.Ext(p) == ".go" && !strings.HasSuffix(p, "_test.go") }

// errShape is err.shape: a finding for each place of the Go file p that makes an error out of the shape.
func errShape(_ sio.IO, t *checkRun, p string, b []byte) []Finding {
	declared := func(id string) bool {
		t.elements()
		return t.errs[id]
	}
	of := errshape.Project{Declared: declared, Constant: func(pkg, name string) (string, bool) { return t.constant(p, pkg, name) }}
	if strings.HasPrefix(p, "se/") { // SE's own code: no other project pays for a look at the files beside p
		of.Doors = map[string]errshape.Door{}
		t.rests.consts = append(t.rests.consts, path.Dir(p))
		for _, f := range t.factsIn(path.Dir(p)) {
			maps.Copy(of.Doors, f.doors)
		}
	}
	var out []Finding
	for _, x := range errshape.Find(p, b, of) {
		out = append(out, Finding{Line: x.Line, Cause: "the error has " + strings.Join(x.Misses, ", "),
			Remedy: "give it an ID that the errors: of its module.yaml declares, and a remedy, or none: <why> where there is none"})
	}
	return out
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
