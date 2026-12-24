// Package files is the real files door (C36): the disk of this machine, and what the process remembers of it. Its rules, and what a part
// needs that only hands the door on, are in filerules, and its fake is in fakefiles.
package files

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files/filerules"
	"se/internal/io/files/wholefile"
	"se/internal/io/osdoor"
)

// Real is the files module on the disk. Relative paths are under Root, the repository. With Rules.Repo unset, the
// absolute path of Root is the repository. Clock times the file locks (nil: the system clock).
type Real struct {
	Root string
	filerules.Rules
	Clock sio.Clock
	// Memory is what the process remembers of the files that it read, a *Memory; nil: nothing.
	Memory  filerules.Memory
	patient bool // Patient made it
	// Private makes folders (privateFolder) and files that only the user reads: the hub's runtime folder, which holds
	// tokens. Else folders get mode 0755 and files 0644.
	Private bool
}

// Private is the module of the folder dir that only the user reads, where owners names the element of each file.
func Private(dir string, owners map[string]string) sio.Files {
	return Real{Root: dir, Rules: filerules.Rules{Owners: owners}, Private: true}
}

// place makes the folder of the file full, and gives the mode of the module's files.
func (r Real) place(full string) (os.FileMode, error) {
	r.exclude(full)
	if r.Private {
		return 0o600, wholefile.PrivateFolder(filepath.Dir(full))
	}
	// A daemon can write a moment after the person deleted the project: that brings no folder back. (A new project has no
	// Memory yet, and its folder comes with the first file.)
	if _, err := os.Stat(r.Root); r.memory() != nil && errors.Is(err, fs.ErrNotExist) && strings.HasPrefix(full, r.Root+string(filepath.Separator)) {
		return 0, err
	}
	return 0o644, os.MkdirAll(filepath.Dir(full), 0o755)
}

// rules are the rules with the repository's absolute path, comparing real paths.
func (r Real) rules() filerules.Rules {
	if r.Repo == "" && !r.NoRepo {
		if abs, err := filepath.Abs(r.Root); err == nil {
			r.Repo = filepath.ToSlash(abs)
		}
	}
	r.Rules.Links = wholefile.RealPath
	return r.Rules
}

// full gives the file on the disk of the path q that Rules.Find gave.
func (r Real) full(q string, project bool) string {
	if project {
		return filepath.Join(r.Root, filepath.FromSlash(q))
	}
	return filepath.FromSlash(q)
}

// In is the module of the folder dir of the repository. All but the folder is as in r.
func (r Real) In(dir string) (sio.Files, error) {
	q, project, err := r.rules().Find(dir)
	if err == nil && (!project || q == ".") {
		err = &sio.Refused{Msg: dir + " is not a folder in the repository"}
	}
	if err != nil {
		return nil, err
	}
	r.Root, r.Repo = r.full(q, project), ""
	return r, nil
}

func (r Real) Rel(p string) (string, error) { return r.rules().Rel(p) }

func (r Real) Within(p string, dirs []string) bool { return r.rules().Within(p, dirs) }

// Holder finds the repository by its .git (a folder, or a file in a worktree) and an SE project by the mark in its se.yaml.
func (r Real) Holder(p string) (sio.Holder, bool) {
	return r.rules().HolderOf(p, func(dir string) (bool, bool) {
		if _, err := os.Lstat(filepath.Join(filepath.FromSlash(dir), ".git")); err != nil {
			return false, false
		}
		return true, sio.IsProject(Real{Root: filepath.FromSlash(dir), Memory: r.Memory})
	})
}

func (r Real) Folder(p string) bool {
	fi, err := os.Stat(filepath.FromSlash(p))
	return err == nil && fi.IsDir()
}

func (r Real) Read(p string) ([]byte, error) {
	q, project, err := r.rules().Find(p)
	if err != nil {
		return nil, err
	}
	full := r.full(q, project)
	var b []byte
	switch m := r.memory(); {
	case m == nil: // the hub's own files are no files of a project
		b, err = wholefile.ReadWhole(full)
	case project:
		if b, err = m.readFile(full, r.patient); errors.Is(err, errNoFile) {
			return nil, &sio.Refused{Msg: p + " is no regular file"}
		}
	default:
		b, err = m.read(full, r.patient)
	}
	if gone(err) {
		return nil, sio.ErrNotFound
	}
	return b, err
}

// gone says whether nothing is at the path: also when a folder of it is a file now, or the path is a file and no folder.
func gone(err error) bool {
	return errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ENOTDIR)
}

// Look: see sio.Files.
func (r Real) Look(p string, most int) (int64, []byte, error) {
	q, project, err := r.rules().Find(p)
	if err != nil {
		return 0, nil, err
	}
	fi, err := os.Lstat(r.full(q, project))
	switch {
	case gone(err):
		return 0, nil, sio.ErrNotFound
	case err != nil:
		return 0, nil, err
	case !fi.Mode().IsRegular():
		return 0, nil, &sio.Refused{Msg: p + " is no regular file"}
	case most == 0:
		return fi.Size(), nil, nil
	}
	f, err := os.Open(r.full(q, project))
	if err != nil {
		return 0, nil, err
	}
	defer f.Close()
	start, err := io.ReadAll(io.LimitReader(f, int64(most)))
	return fi.Size(), start, err
}

// target checks a write of p by the element by and gives the file on the disk. It makes no folder: a write that
// does not happen changes nothing (C43).
func (r Real) target(p, by string) (string, error) {
	rl := r.rules()
	q, err := rl.CanWrite(p, by)
	if err != nil {
		return "", err
	}
	_, project, _ := rl.Find(q)
	return r.full(q, project), nil
}

// Write writes a temp file next to the file, then renames it over the file: a reader sees the old or the new
// bytes whole.
func (r Real) Write(p string, data []byte, by string) error {
	full, err := r.target(p, by)
	if err != nil {
		return err
	}
	return r.replace(full, data)
}

// Remove removes the file; a missing file is no error.
func (r Real) Remove(p, by string) error {
	full, err := r.target(p, by)
	if err != nil {
		return err
	}
	if err := os.Remove(full); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// RemoveAll removes the folder dir and all in it.
func (r Real) RemoveAll(dir, by string) error {
	full, err := r.Whole(dir, by)
	if err != nil {
		return err
	}
	return os.RemoveAll(full)
}

func (r Real) replace(full string, data []byte) error {
	mode, err := r.place(full)
	if err != nil {
		return err
	}
	return wholefile.Replace(full, data, mode)
}

// Update reads, changes and replaces the file while it holds the file's lock.
func (r Real) Update(p, by string, change func(old []byte) ([]byte, error)) error {
	full, err := r.target(p, by)
	if err != nil {
		return err
	}
	unlock, err := r.lock(full)
	if err != nil {
		return err
	}
	defer unlock()
	old, err := wholefile.ReadWhole(full)
	if errors.Is(err, os.ErrNotExist) {
		old, err = nil, nil
	}
	if err != nil {
		return err
	}
	data, err := change(old)
	if err != nil || data == nil {
		return err
	}
	return r.replace(full, data)
}

// lockWait is how long a caller waits for a file's lock, by the module's clock (C40).
const lockWait = 30 * time.Second

// lockFolders gives the folders for the lock files; the first that serves is used. The folder of the environment
// (TMPDIR) differs between a shell and the sandbox of an agent, so /tmp comes first where the system has it.
func lockFolders() []string {
	if runtime.GOOS == "windows" {
		return []string{os.TempDir()}
	}
	return []string{"/tmp", os.TempDir()}
}

// lock takes the file's lock: an OS lock (osdoor.TryLock) on a file in a temp folder (lockFolders), named by the hash
// of the file's path, so the repository holds no lock file. The OS frees the lock when its holder ends. So no lock is
// stale, and no age can take it from a holder that is slow.
func (r Real) lock(full string) (unlock func(), err error) {
	abs, err := filepath.Abs(full)
	if err != nil {
		return nil, err
	}
	h := sha256.Sum256([]byte(abs))
	for _, dir := range lockFolders() {
		if unlock, err = r.lockAt(full, filepath.Join(dir, "se-oslock-"+hex.EncodeToString(h[:12]))); !errors.Is(err, errNoLock) {
			return unlock, err
		}
	}
	return nil, err
}

// errNoLock is the error of a lock file that cannot be used.
var errNoLock = errors.New("no lock")

// lockAt takes the lock of the file full on the lock file l; errNoLock when l cannot be used.
func (r Real) lockAt(full, l string) (unlock func(), err error) {
	c := r.clock()
	for end := c.Now().Add(lockWait); ; c.Sleep(2 * time.Millisecond) {
		unlock, held, err := osdoor.Real{}.TryLock(l)
		if err != nil {
			return nil, fmt.Errorf("%s: %w: %w", full, errNoLock, err)
		}
		if !held {
			return unlock, nil
		}
		if c.Now().After(end) {
			return nil, fmt.Errorf("%s: locked for %v by another se (lock file %s)", full, lockWait, l)
		}
	}
}

// clock gives the module's clock: the system clock unless the module names one.
func (r Real) clock() sio.Clock {
	if r.Clock == nil {
		return clock.Real{}
	}
	return r.Clock
}

// Append opens the file for appending only (O_APPEND) and writes the line with its line break in one write, so
// lines that callers append at the same time do not overwrite each other.
func (r Real) Append(p, line, by string) error {
	full, err := r.target(p, by)
	if err == nil {
		err = filerules.OneLine(p, line)
	}
	if err != nil {
		return err
	}
	mode, err := r.place(full)
	if err == nil && r.Private { // it has its own access list on Windows only so
		err = r.create(full, "")
	}
	if err != nil {
		return err
	}
	f, err := os.OpenFile(full, os.O_WRONLY|os.O_APPEND|os.O_CREATE, mode)
	if err != nil {
		return err
	}
	_, err = f.Write([]byte(line + "\n"))
	return errors.Join(err, f.Close())
}

// Head makes a missing file as a temp file with the first line, then links it to its name: the link fails when the
// file is there, so only one caller makes it. Then it reads up to the first line break.
func (r Real) Head(p, first, by string) (string, error) {
	full, err := r.target(p, by)
	if err == nil {
		err = filerules.OneLine(p, first)
	}
	if err != nil {
		return "", err
	}
	if err := r.create(full, first+"\n"); err != nil {
		return "", err
	}
	f, err := os.Open(full)
	if err != nil {
		return "", err
	}
	defer f.Close()
	l, err := bufio.NewReader(f).ReadString('\n')
	if errors.Is(err, io.EOF) {
		err = nil
	}
	return strings.TrimSuffix(l, "\n"), err
}

// create makes the file full with data, unless it is there already.
func (r Real) create(full, data string) error {
	if _, err := os.Stat(full); !errors.Is(err, os.ErrNotExist) {
		return nil
	}
	mode, err := r.place(full)
	if err != nil {
		return err
	}
	return wholefile.Create(full, data, mode)
}

func (r Real) List(dir string) ([]string, error) {
	q, project, err := r.rules().Find(dir)
	if err != nil {
		return nil, err
	}
	es, err := os.ReadDir(r.full(q, project))
	if gone(err) {
		return nil, sio.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range es {
		out = append(out, e.Name())
	}
	return out, nil
}
