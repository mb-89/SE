package checks

import (
	"maps"
	"path"
	"strings"

	"se/internal/checks/errshape"
	"se/internal/checks/finds"
	"se/internal/errid"
	sio "se/internal/io"
)

// ErrRule is the rule that each error of SE's own code has the one shape: an ID that a manifest declares, and a remedy.
const ErrRule = string(errid.ErrShape)

// isGo: a Go file of a program, no test.
func isGo(p string) bool { return path.Ext(p) == ".go" && !strings.HasSuffix(p, "_test.go") }

// errShape is err.shape: a finding for each place of the Go file p that makes an error out of the shape.
func errShape(_ sio.IO, t *checkRun, p string, b []byte) []finds.Finding {
	if !strings.HasPrefix(p, "se/") { // SE's own code: no other project pays for a look at the files beside p
		return nil
	}
	of := errshape.Project{Doors: map[string]errshape.Door{}, Registered: func(name string) bool {
		t.elements()
		return t.errs[name]
	}}
	t.Rests.Doors = path.Dir(p)
	for _, f := range t.doorsIn(path.Dir(p)) {
		maps.Copy(of.Doors, f)
	}
	var out []finds.Finding
	for _, x := range errshape.Find(p, b, of) {
		out = append(out, finds.Finding{Line: x.Line, Cause: x.Cause, Remedy: x.Remedy})
	}
	return out
}

// doorsIn gives the doors of each Go file of the folder dir, read once per project.
func (t *checkRun) doorsIn(dir string) map[string]map[string]errshape.Door {
	if fs, ok := t.doors[dir]; ok {
		return fs
	}
	fs := map[string]map[string]errshape.Door{}
	names, _ := t.X.Files.List(dir) // a folder that is not there holds none
	for _, n := range names {
		if p := path.Join(dir, n); isGo(p) {
			if b, err := t.Read(p); err == nil {
				fs[p] = t.doorsOf(p, b)
			}
		}
	}
	t.doors[dir] = fs
	return fs
}

// doorsOf gives the doors that the Go file p with the text b declares.
func (t *checkRun) doorsOf(p string, b []byte) map[string]errshape.Door {
	if a := t.told(p, b); a != nil {
		return a.doors
	}
	return errshape.Doors(p, b)
}

// doorsChanged takes in the doors now of the Go file p (none: it is gone), and says whether findings can rest on a door of it that
// is another now.
func (p *project) doorsChanged(file string, now map[string]errshape.Door) bool {
	fs, held := p.doors[path.Dir(file)]
	if !held || !isGo(file) {
		return false
	}
	if maps.Equal(fs[file], now) {
		return false
	}
	fs[file] = now
	return true
}
