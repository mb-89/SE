// Package logfile is the door of the Log element's files (LOG1.1): one plain-text file per session in the user's
// state folder, outside the repository. Real is the module on disk; Fake keeps the files in memory. One door suite
// runs on both (C9).
//
// An append is one write of the whole line and its line break, with the file opened for append. A crash cuts at
// most the line being written. The next append sees the part line (the last byte is not a line break) and starts
// on a new line, so a cut line loses only itself. A new file is made whole with its first line and then linked into
// place, so no line comes before the first line.
package logfile

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	sio "se/internal/io"
)

// StateDir gives the folder of a workspace's session logs: $XDG_STATE_HOME/se/<workspace>/sessions, else
// $HOME/.local/state/se/<workspace>/sessions; on Windows %LOCALAPPDATA%\se\<workspace>\sessions (LOG1 D1).
func StateDir(o sio.OS, workspace string) (string, error) { return stateDir(o, workspace, "sessions") }

// stateDir gives the folder leaf of a workspace in the user's state folder.
func stateDir(o sio.OS, workspace, leaf string) (string, error) {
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
		return "", errors.New("LOCALAPPDATA is not set: SE finds no state folder for the log")
	case env("XDG_STATE_HOME") != "":
		base = []string{env("XDG_STATE_HOME")}
	case env("HOME") != "":
		base = []string{env("HOME"), ".local", "state"}
	default:
		return "", errors.New("neither XDG_STATE_HOME nor HOME is set: SE finds no state folder for the log")
	}
	return o.Join(append(base, "se", workspace, leaf)...)
}

// Real is the door on disk: the files <dir>/<session>.log.
type Real struct {
	dir, head string
	mu        sync.Mutex // one append at a time in this process; O_APPEND keeps processes apart
}

// Open gives the door of the folder dir and makes the folder. It refuses a folder that is not absolute, or that
// lies in the repository repo (the logs never enter the repository). head is the first line of each new file.
func Open(dir, repo, head string) (*Real, error) {
	if !filepath.IsAbs(dir) {
		return nil, fmt.Errorf("the log folder %q is not an absolute path", dir)
	}
	if err := outside(filepath.Clean(dir), filepath.Clean(repo)); err != nil {
		return nil, err
	}
	if err := outside(resolved(dir), resolved(repo)); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &Real{dir: dir, head: head}, nil
}

// resolved gives p with the links of its deepest existing folder resolved, so a link into the repository is seen
// before any folder is made.
func resolved(p string) string {
	p = filepath.Clean(p)
	var rest []string
	for {
		if r, err := filepath.EvalSymlinks(p); err == nil {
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

// outside refuses dir when it is repo or lies below it.
func outside(dir, repo string) error {
	if repo == "" || repo == "." {
		return nil
	}
	rel, err := filepath.Rel(repo, dir)
	if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("the log folder %s is in the repository %s; logs never enter the repository", dir, repo)
	}
	return nil
}

// Append adds line and its line break to the file of session in one write. A file that ends in a part line (a cut
// write) gets a line break first.
func (r *Real) Append(session, line string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := filepath.Join(r.dir, session+".log")
	if err := r.create(p); err != nil {
		return err
	}
	f, err := os.OpenFile(p, os.O_RDWR|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	data := line + "\n"
	if info, err := f.Stat(); err == nil && info.Size() > 0 {
		last := make([]byte, 1)
		if _, err := f.ReadAt(last, info.Size()-1); err == nil && last[0] != '\n' {
			data = "\n" + data
		}
	}
	_, werr := f.Write([]byte(data))
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	return werr
}

// create makes the file p with its first line, whole, when it is missing: a temp file is written and linked into
// place. A file made at the same time by another process wins; this one is dropped.
func (r *Real) create(p string) error {
	if _, err := os.Stat(p); err == nil {
		return nil
	}
	tmp, err := os.CreateTemp(r.dir, ".new-*.log")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, werr := tmp.WriteString(r.head + "\n")
	if cerr := tmp.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		return werr
	}
	if err := os.Chmod(tmp.Name(), 0o600); err != nil {
		return err
	}
	if err := os.Link(tmp.Name(), p); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	return nil
}

// Read gives the whole file of session; a missing file is fs.ErrNotExist. A session that is no file name is
// refused, so no read leaves the folder.
func (r *Real) Read(session string) (string, error) {
	if err := fileName(session); err != nil {
		return "", err
	}
	b, err := os.ReadFile(filepath.Join(r.dir, session+".log"))
	return string(b), err
}

// fileName refuses a name that is no plain file name: empty, ".", "..", or with a path separator.
func fileName(s string) error {
	if s == "" || s == "." || s == ".." || strings.ContainsAny(s, `/\:`) {
		return fmt.Errorf("the name %q is no file name", s)
	}
	return nil
}

// Fake keeps the files in memory, with the same rules as Real.
type Fake struct {
	head  string
	mu    sync.Mutex
	files map[string][]byte
	fail  error
}

// NewFake gives a fake with no files; head is the first line of each new file.
func NewFake(head string) *Fake { return &Fake{head: head, files: map[string][]byte{}} }

// Append adds line and its line break to the file of session, as Real does.
func (f *Fake) Append(session, line string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return f.fail
	}
	b := f.open(session)
	if b[len(b)-1] != '\n' {
		b = append(b, '\n')
	}
	f.files[session] = append(b, line+"\n"...)
	return nil
}

// open gives the file of session, made with its first line when missing.
func (f *Fake) open(session string) []byte {
	if b, ok := f.files[session]; ok {
		return b
	}
	return []byte(f.head + "\n")
}

// File gives the bytes of the file of session; "" when there is none.
func (f *Fake) File(session string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return string(f.files[session])
}

// Tear adds part with no line break, as a write cut by a crash leaves it.
func (f *Fake) Tear(session, part string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.files[session] = append(f.open(session), part...)
}

// Fail makes each later Append fail with err; nil heals the fake.
func (f *Fake) Fail(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fail = err
}

// Read gives the whole file of session, as Real does.
func (f *Fake) Read(session string) (string, error) {
	if err := fileName(session); err != nil {
		return "", err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	b, ok := f.files[session]
	if !ok {
		return "", fmt.Errorf("the log of session %s: %w", session, fs.ErrNotExist)
	}
	return string(b), nil
}

// NotesDir gives the folder of a workspace's local notes, beside the session logs of StateDir (LOG1.3 N1).
func NotesDir(o sio.OS, workspace string) (string, error) { return stateDir(o, workspace, "notes") }

// RealNotes is the door of the local notes on disk: the files <dir>/<id>.json, each private to the user.
type RealNotes struct{ dir string }

// OpenNotes gives the notes door of the folder dir and makes the folder. It refuses a folder that is not absolute,
// or that lies in the repository repo (the notes never enter the repository).
func OpenNotes(dir, repo string) (*RealNotes, error) {
	if !filepath.IsAbs(dir) {
		return nil, fmt.Errorf("the notes folder %q is not an absolute path", dir)
	}
	if err := outside(filepath.Clean(dir), filepath.Clean(repo)); err != nil {
		return nil, err
	}
	if err := outside(resolved(dir), resolved(repo)); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &RealNotes{dir: dir}, nil
}

func (r *RealNotes) path(id string) (string, error) {
	if err := fileName(id); err != nil {
		return "", err
	}
	return filepath.Join(r.dir, id+".json"), nil
}

// Put writes the note id whole: a temp file, then a rename into place, so a crash leaves the old note or the new.
func (r *RealNotes) Put(id string, data []byte) error {
	p, err := r.path(id)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(r.dir, ".new-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, werr := tmp.Write(data)
	if cerr := tmp.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		return werr
	}
	if err := os.Chmod(tmp.Name(), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), p)
}

// Get reads the note id; a missing note is fs.ErrNotExist.
func (r *RealNotes) Get(id string) ([]byte, error) {
	p, err := r.path(id)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(p)
}

// Delete removes the note id; a missing note is fs.ErrNotExist.
func (r *RealNotes) Delete(id string) error {
	p, err := r.path(id)
	if err != nil {
		return err
	}
	return os.Remove(p)
}

// FakeNotes keeps the notes in memory, with the same rules as RealNotes.
type FakeNotes struct {
	mu    sync.Mutex
	notes map[string][]byte
}

// NewFakeNotes gives a fake with no notes.
func NewFakeNotes() *FakeNotes { return &FakeNotes{notes: map[string][]byte{}} }

// Put writes the note id.
func (f *FakeNotes) Put(id string, data []byte) error {
	if err := fileName(id); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.notes[id] = append([]byte(nil), data...)
	return nil
}

// Get reads the note id; a missing note is fs.ErrNotExist.
func (f *FakeNotes) Get(id string) ([]byte, error) {
	if err := fileName(id); err != nil {
		return nil, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	b, ok := f.notes[id]
	if !ok {
		return nil, fmt.Errorf("the note %s: %w", id, fs.ErrNotExist)
	}
	return append([]byte(nil), b...), nil
}

// Delete removes the note id; a missing note is fs.ErrNotExist.
func (f *FakeNotes) Delete(id string) error {
	if err := fileName(id); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.notes[id]; !ok {
		return fmt.Errorf("the note %s: %w", id, fs.ErrNotExist)
	}
	delete(f.notes, id)
	return nil
}
