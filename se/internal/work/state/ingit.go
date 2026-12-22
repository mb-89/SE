package state

import (
	"path"
	"strings"
	"sync"

	sio "se/internal/io"
)

// Tree is what InGit needs of version control: the files of a commit and the paths changed since.
type Tree interface {
	Files(ref string) ([]string, error)
	Changed(base string) ([]string, error)
}

// InGit gives the files f as Git has them: Read and List know no file that Git ignores, so what a test run or a build
// leaves behind (tests/__pycache__) is no input of a step. A new file that is not ignored is there, committed or not. A
// folder with ignored files only is not there. g is asked once, at the first read. In a repository with no commit, and
// where g does not answer, every file is there.
func InGit(g Tree, f sio.Files) sio.Files { return &inGit{Files: f, g: g} }

type inGit struct {
	sio.Files
	g    Tree
	once sync.Once
	all  bool
	file map[string]bool // the files of the tree; a submodule is one
	dir  map[string]bool // each folder that holds one
}

func (t *inGit) load() {
	committed, err := t.g.Files("HEAD")
	changed, cerr := t.g.Changed("HEAD")
	if err != nil || cerr != nil {
		t.all = true
		return
	}
	t.file, t.dir = map[string]bool{}, map[string]bool{".": true}
	for _, p := range append(committed, changed...) {
		t.file[p] = true
		for d := path.Dir(p); !t.dir[d]; d = path.Dir(d) {
			t.dir[d] = true
		}
	}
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

func (t *inGit) Read(p string) ([]byte, error) {
	if !t.has(p) {
		return nil, sio.ErrNotFound
	}
	return t.Files.Read(p)
}

func (t *inGit) List(p string) ([]string, error) {
	if !t.has(p) {
		return nil, sio.ErrNotFound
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
