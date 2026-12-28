// Package statedir is the door of SE's state folder: the user's folder for machine state, outside the repository
// (LOG1 D1, IT1.1). Root gives the folder of a workspace; Outside refuses a folder in the repository. Real reads and
// writes whole files in one folder on disk; Fake keeps them in memory. One door suite runs on both (C9).
//
// The rule of the folder was LOG1.1's (logfile.StateDir); IT1.1 lifted it here, so the Log and the Items element
// share it.
package statedir

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	sio "se/internal/io"
	"se/internal/io/files"
)

// Root gives the state folder of a workspace: $XDG_STATE_HOME/se/<workspace>, else $HOME/.local/state/se/<workspace>;
// on Windows %LOCALAPPDATA%\se\<workspace>.
func Root(o sio.OS, workspace string) (string, error) {
	if workspace == "" || workspace == "." || workspace == ".." || strings.ContainsAny(workspace, `/\:`) {
		return "", fmt.Errorf("the workspace %q is no folder name", workspace)
	}
	name, _, err := o.Name()
	if err != nil {
		return "", err
	}
	env := func(k string) string {
		v, ok, _ := o.Env(k)
		if !ok {
			return ""
		}
		return v
	}
	var base []string
	switch {
	case name == "windows" && env("LOCALAPPDATA") != "":
		base = []string{env("LOCALAPPDATA")}
	case name == "windows":
		return "", errors.New("LOCALAPPDATA is not set: SE finds no state folder")
	case env("XDG_STATE_HOME") != "":
		base = []string{env("XDG_STATE_HOME")}
	case env("HOME") != "":
		base = []string{env("HOME"), ".local", "state"}
	default:
		return "", errors.New("neither XDG_STATE_HOME nor HOME is set: SE finds no state folder")
	}
	return o.Join(append(base, "se", workspace)...)
}

// Outside refuses dir when it is repo or lies below it, also through a link. what names the folder in the refusal.
func Outside(dir, repo, what string) error {
	return outsideBy(dir, repo, what, filepath.EvalSymlinks)
}

// outsideBy is Outside with eval, which says where an existing path leads: a test gives its own, for it makes no link
// (test.link).
func outsideBy(dir, repo, what string, eval func(string) (string, error)) error {
	if err := outside(filepath.Clean(dir), filepath.Clean(repo), what); err != nil {
		return err
	}
	return outside(resolved(dir, eval), resolved(repo, eval), what)
}

// resolved gives p with the links of its deepest existing folder resolved, so a link into the repository is seen
// before any folder is made.
func resolved(p string, eval func(string) (string, error)) string {
	p = filepath.Clean(p)
	var rest []string
	for {
		if r, err := eval(p); err == nil {
			return filepath.Join(append([]string{r}, rest...)...)
		}
		parent := filepath.Dir(p)
		if parent == p {
			return filepath.Join(append([]string{p}, rest...)...)
		}
		rest = append([]string{filepath.Base(p)}, rest...)
		p = parent
	}
}

func outside(dir, repo, what string) error {
	if repo == "" || repo == "." {
		return nil
	}
	rel, err := filepath.Rel(repo, dir)
	if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("%s %s is in the repository %s; SE's state never enters the repository", what, dir, repo)
	}
	return nil
}

// name refuses a file name that is not one plain name.
func name(n string) error { return FileName("the state file", n) }

// FileName refuses a name that is no plain file name: empty, ".", "..", or with a path separator. what names the
// name in the refusal.
func FileName(what, n string) error {
	if n == "" || n == "." || n == ".." || strings.ContainsAny(n, `/\:`) {
		return fmt.Errorf("%s %q is no file name", what, n)
	}
	return nil
}

// Real is the door on disk: whole files in one folder.
type Real struct {
	dir string
	mu  sync.Mutex
}

// Open gives the door of the folder dir and makes the folder. It refuses a folder that is not absolute, or that
// lies in the repository repo.
func Open(dir, repo string) (*Real, error) {
	if !filepath.IsAbs(dir) {
		return nil, fmt.Errorf("the state folder %q is not an absolute path", dir)
	}
	if err := Outside(dir, repo, "the state folder"); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &Real{dir: dir}, nil
}

// Read gives the bytes of the file name, or sio.ErrNotFound.
func (r *Real) Read(n string) ([]byte, error) {
	if err := name(n); err != nil {
		return nil, err
	}
	b, err := files.ReadWhole(filepath.Join(r.dir, n))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, sio.ErrNotFound
	}
	return b, err
}

// Write replaces the file name whole: a reader sees the old bytes or the new ones, never a part. The bytes go to a
// temp file in the same folder, which is then renamed into place.
func (r *Real) Write(n string, data []byte) error {
	if err := name(n); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return files.Replace(filepath.Join(r.dir, n), data, 0o600)
}

// Delete removes the file name, or gives sio.ErrNotFound.
func (r *Real) Delete(n string) error {
	if err := name(n); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	err := os.Remove(filepath.Join(r.dir, n))
	if errors.Is(err, fs.ErrNotExist) {
		return sio.ErrNotFound
	}
	return err
}

// List gives the names of the files in the folder, sorted. A folder that is gone gives none.
func (r *Real) List() ([]string, error) {
	es, err := os.ReadDir(r.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range es {
		if e.Type().IsRegular() && name(e.Name()) == nil {
			out = append(out, e.Name())
		}
	}
	return out, nil
}

// Fake is the door in memory.
type Fake struct {
	mu    sync.Mutex
	files map[string][]byte
	fail  error
}

// NewFake gives an empty fake.
func NewFake() *Fake { return &Fake{files: map[string][]byte{}} }

// Read: see Real.Read.
func (f *Fake) Read(n string) ([]byte, error) {
	if err := name(n); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	b, ok := f.files[n]
	if !ok {
		return nil, sio.ErrNotFound
	}
	return append([]byte(nil), b...), nil
}

// Write: see Real.Write.
func (f *Fake) Write(n string, data []byte) error {
	if err := name(n); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return f.fail
	}
	f.files[n] = append([]byte(nil), data...)
	return nil
}

// Delete: see Real.Delete.
func (f *Fake) Delete(n string) error {
	if err := name(n); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.files[n]; !ok {
		return sio.ErrNotFound
	}
	delete(f.files, n)
	return nil
}

// List: see Real.List.
func (f *Fake) List() ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Sorted(maps.Keys(f.files)), nil
}

// Fail makes each later Write fail with err; nil heals the fake.
func (f *Fake) Fail(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fail = err
}
