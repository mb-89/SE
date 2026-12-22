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
//
// ER1.3 to ER1.5 (#2773, #2774, #2775) bring the number of the old places to zero.
func errShape(_ sio.IO, t *checkRun, p string, b []byte) []Finding {
	var out []Finding
	for _, x := range t.errPlaces(p, b) {
		out = append(out, Finding{Line: x.Line, Cause: "the error has " + strings.Join(x.Misses, ", "),
			Remedy: "give it an ID that the errors: of its module.yaml declares, and a remedy, or none: <why> where there is none"})
	}
	return out
}

// errKinds are the places of err.shape: the code of each one in one line, and what it lacks.
func errKinds(t *checkRun, p string, b []byte, _ []Finding) []string {
	var out []string
	for _, x := range t.errPlaces(p, b) {
		out = append(out, x.Code+"\x00"+strings.Join(x.Misses, "\x00"))
	}
	return out
}

// errPlaces gives the places of the Go file p, with the bytes b, that make an error out of the shape.
func (t *checkRun) errPlaces(p string, b []byte) []errshape.Place {
	declared := func(id string) bool {
		t.elements()
		return t.errs[id]
	}
	return errshape.Find(p, b, declared, func(pkg, name string) (string, bool) { return t.constant(p, pkg, name) })
}

// constant gives the string constant name of the package with the import path pkg, as the Go file p sees it; "" is the
// package of p.
func (t *checkRun) constant(p, pkg, name string) (string, bool) {
	dir := path.Dir(p)
	if pkg != "" {
		dir = t.folder(dir, pkg)
	}
	t.rests.consts = append(t.rests.consts, dir)
	for _, cs := range t.constsIn(dir) {
		if v, ok := cs[name]; ok {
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
		if len(t.constsIn(at)) > 0 || dir == "." || dir == "/" {
			return at
		}
		dir = path.Dir(dir)
	}
}

// constsIn gives the string constants of each Go file of the folder dir, read once per project.
func (t *checkRun) constsIn(dir string) map[string]map[string]string {
	if cs, ok := t.consts[dir]; ok {
		return cs
	}
	cs := map[string]map[string]string{}
	names, _ := t.x.Files.List(dir) // a folder that is not there holds none
	for _, n := range names {
		if p := path.Join(dir, n); isGo(p) {
			if b, err := t.read(p); err == nil {
				cs[p] = errshape.Consts(b)
			}
		}
	}
	t.consts[dir] = cs
	return cs
}

// constsChanged takes the bytes of the Go file p in (nil: it is gone), and says whether findings can rest on a constant
// of it that is another now.
func (p *project) constsChanged(file string, b []byte) bool {
	cs, held := p.consts[path.Dir(file)]
	if !held || !isGo(file) {
		return false
	}
	now := errshape.Consts(b)
	if maps.Equal(cs[file], now) {
		return false
	}
	cs[file] = now
	return true
}
