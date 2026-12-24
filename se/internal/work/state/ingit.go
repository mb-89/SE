package state

import (
	"errors"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	sio "se/internal/io/port"
)

// Tree is what InGit needs of version control: the files of a commit and the paths changed since.
type Tree interface {
	Files(ref string) ([]string, error)
	Changed(base string) ([]string, error)
}

// InGit gives the files f as Git has them: List knows no file that Git ignores, so what a test run or a build
// leaves behind (tests/__pycache__) is no input of a step. A new file that is not ignored is there, committed or not. A
// folder with ignored files only is not there. g is asked once, at the first folder. It knows every folder in which nothing changed, so only one
// with a change below it is opened: a project can have thousands. In a repository with no commit, and where g does not
// answer, every file is there.
func InGit(g Tree, f sio.Files) sio.Files { return inGitAt(g, f, "HEAD", nil) }

// inGitAt is InGit for the commit ref, with the paths changed since when they are known already.
func inGitAt(g Tree, f sio.Files, ref string, changed []string) *inGit {
	return &inGit{Files: f, g: g, ref: ref, changed: changed}
}

type inGit struct {
	sio.Files
	g       Tree
	ref     string
	changed []string // nil: not asked yet
	once    sync.Once
	loaded  atomic.Bool // what follows is set
	all     bool
	file    map[string]bool            // the files of the tree; a submodule is one
	dir     map[string]bool            // each folder that holds one
	moved   map[string]bool            // each folder with a change below it: a file that is gone is in file, too
	in      map[string]map[string]bool // what each folder holds, by name
}

func (t *inGit) load() {
	defer t.loaded.Store(true)
	committed, err := t.g.Files(t.ref)
	changed, cerr := t.changed, error(nil)
	if changed == nil {
		changed, cerr = t.g.Changed(t.ref)
	}
	if err != nil || cerr != nil {
		t.all = true
		return
	}
	t.file, t.dir = map[string]bool{}, map[string]bool{".": true}
	t.moved, t.in = map[string]bool{".": len(changed) > 0}, map[string]map[string]bool{}
	for _, p := range slices.Concat(committed, changed) {
		t.file[p] = true
		for d := path.Dir(p); !t.dir[d]; d = path.Dir(d) {
			t.dir[d] = true
			t.holds(d)
		}
		t.holds(p)
	}
	for _, p := range changed {
		for d := path.Dir(p); !t.moved[d]; d = path.Dir(d) {
			t.moved[d] = true
		}
	}
}

// errFolder is the error of a read of a folder.
var errFolder = errors.New("it is a folder")

// still says whether p is a folder with no change below it, so that Git knows all of it. t is loaded.
func (t *inGit) still(p string) bool {
	d := path.Clean(p)
	return !t.all && t.dir[d] && !t.moved[d] && !t.file[d]
}

// holds notes p in its folder.
func (t *inGit) holds(p string) {
	d := path.Dir(p)
	if t.in[d] == nil {
		t.in[d] = map[string]bool{}
	}
	t.in[d][path.Base(p)] = true
}

// has says whether Git has p: a file, a folder that holds one, or a path in a submodule.
func (t *inGit) has(p string) bool {
	t.once.Do(t.load)
	p = path.Clean(p)
	if t.all || t.file[p] || t.dir[p] {
		return true
	}
	for d := path.Dir(p); d != "." && d != "/"; d = path.Dir(d) {
		if t.file[d] {
			return true
		}
	}
	return false
}

// Read reads a file by its name as it is: only what a folder holds is asked of Git, so a step that owns files alone costs
// no question. Once Git was asked, a folder that it knows is not opened to see that it is no file.
func (t *inGit) Read(p string) ([]byte, error) {
	if t.loaded.Load() && t.still(p) {
		return nil, errFolder
	}
	b, err := t.Files.Read(p)
	if err != nil && !errors.Is(err, sio.ErrNotFound) && !t.has(p) { // a folder
		return nil, sio.ErrNotFound
	}
	return b, err
}

func (t *inGit) List(p string) ([]string, error) {
	if !t.has(p) {
		return nil, sio.ErrNotFound
	}
	if t.still(p) {
		return slices.Sorted(maps.Keys(t.in[path.Clean(p)])), nil
	}
	names, err := t.Files.List(p)
	var out []string
	for _, n := range names {
		if t.has(strings.TrimSuffix(p, "/") + "/" + n) {
			out = append(out, n)
		}
	}
	return out, err
}
