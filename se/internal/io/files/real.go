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
	"sort"
	"strconv"
	"strings"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
)

// Real is the files module on the disk. Relative paths are under Root, the repository. With Rules.Repo unset, the
// absolute path of Root is the repository. Clock times the file locks (nil: the system clock).
type Real struct {
	Root string
	Rules
	Clock sio.Clock
	// Private makes folders with mode 0700 and files with mode 0600: only the user reads them (the hub's runtime
	// folder, which holds tokens). Else folders get 0755 and files 0644.
	Private bool
}

// ModesHold says whether file modes guard the files of a private module on this system. On Windows Go's modes do
// not map to its access lists; there the hub's folder under %LOCALAPPDATA% is the user's own.
const ModesHold = runtime.GOOS != "windows"

// Private is the module of the folder dir that only the user reads, where owners names the element of each file.
func Private(dir string, owners map[string]string) sio.Files {
	return Real{Root: dir, Rules: Rules{Owners: owners}, Private: true}
}

// modes gives the modes of the module's folders and files.
func (r Real) modes() (dir, file os.FileMode) {
	if r.Private {
		return 0o700, 0o600
	}
	return 0o755, 0o644
}

// rules are the rules with the repository's absolute path, comparing real paths.
func (r Real) rules() Rules {
	if r.Repo == "" {
		if abs, err := filepath.Abs(r.Root); err == nil {
			r.Repo = filepath.ToSlash(abs)
		}
	}
	r.Rules.real = realPath
	return r.Rules
}

// realPath gives the absolute path p with its symbolic links resolved and, on Windows, its short 8.3 names made
// long (CI1.5): the longest part of it that exists is resolved, and the rest (a file not written yet) is added as it
// is. A link to a target that does not exist yet leads there all the same (up to 40 such links, as the disk allows).
func realPath(p string) string {
	dir, rest := long(filepath.FromSlash(p)), ""
	for links := 0; ; {
		if d, err := filepath.EvalSymlinks(dir); err == nil {
			return filepath.ToSlash(filepath.Join(d, rest))
		}
		if to, err := os.Readlink(dir); err == nil && links < 40 {
			if !filepath.IsAbs(to) {
				to = filepath.Join(filepath.Dir(dir), to)
			}
			dir, links = filepath.Join(to, rest), links+1
			rest = ""
			continue
		}
		up := filepath.Dir(dir)
		if up == dir {
			return p
		}
		dir, rest = up, filepath.Join(filepath.Base(dir), rest)
	}
}

func (r Real) full(q string, a area) string {
	if a == repo {
		return filepath.Join(r.Root, filepath.FromSlash(q))
	}
	return filepath.FromSlash(q)
}

// In is the module of the folder dir of the repository, with the same rules.
func (r Real) In(dir string) (sio.Files, error) {
	q, a, err := r.rules().where(dir)
	if err == nil && (a != repo || q == ".") {
		err = &sio.Refused{Msg: dir + " is not a folder in the repository"}
	}
	if err != nil {
		return nil, err
	}
	in := Real{Root: r.full(q, a), Rules: r.Rules, Clock: r.Clock}
	in.Repo = ""
	return in, nil
}

func (r Real) Rel(p string) (string, error) { return r.rules().rel(p) }

// Owner gives the module that owns p by the rules, or "".
func (r Real) Owner(p string) string { return r.Rules.Owners.Owner(p) }

func (r Real) Within(p string, dirs []string) bool { return r.rules().within(p, dirs) }

// Holder finds the repository by its .git (a folder, or a file in a worktree) and an SE project by its se.yaml.
func (r Real) Holder(p string) (sio.Holder, bool) {
	return r.rules().holder(p, func(dir string) (bool, bool) {
		if _, err := os.Lstat(filepath.Join(filepath.FromSlash(dir), ".git")); err != nil {
			return false, false
		}
		fi, err := os.Stat(filepath.Join(filepath.FromSlash(dir), "se.yaml"))
		return true, err == nil && fi.Mode().IsRegular()
	})
}

func (r Real) Read(p string) ([]byte, error) {
	q, a, err := r.rules().where(p)
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(r.full(q, a))
	if errors.Is(err, os.ErrNotExist) {
		return nil, sio.ErrNotFound
	}
	return b, err
}

// target checks a write of p by the element by and gives the file on the disk. It makes no folder: a write that
// does not happen changes nothing (C43).
func (r Real) target(p, by string) (string, error) {
	rl := r.rules()
	q, err := rl.canWrite(p, by)
	if err != nil {
		return "", err
	}
	_, a, _ := rl.where(q)
	return r.full(q, a), nil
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

func (r Real) replace(full string, data []byte) error {
	dmode, fmode := r.modes()
	if err := os.MkdirAll(filepath.Dir(full), dmode); err != nil {
		return err
	}
	return Replace(full, data, fmode)
}

// Replace writes data to a temp file next to the file full, with the mode, and renames it over full: a reader sees
// the old or the new bytes whole. The folder must be there.
func Replace(full string, data []byte, mode os.FileMode) error {
	f, err := tempFile(full, string(data), mode)
	if err == nil {
		err = swap(f, full, os.Rename)
	}
	if err != nil && f != "" {
		_ = os.Remove(f)
	}
	return err
}

// tempFile writes data to a new temp file next to the file full, with the mode, and gives its name ("" when none was
// made).
func tempFile(full, data string, mode os.FileMode) (string, error) {
	f, err := os.CreateTemp(filepath.Dir(full), "."+filepath.Base(full)+".tmp-*")
	if err != nil {
		return "", err
	}
	_, err = f.WriteString(data)
	if err = errors.Join(err, f.Close()); err == nil {
		err = os.Chmod(f.Name(), mode)
	}
	return f.Name(), err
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
	old, err := os.ReadFile(full)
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

// The lock of a file: a lock file in the system temp folder, named by the hash of the file's path, so the
// repository holds no lock file. A lock older than staleLock was left by a stopped process. Every wait and every
// age goes by the module's clock (C40).
const (
	lockWait  = 30 * time.Second
	staleLock = 10 * time.Second
)

// lock takes the file's lock. The lock file holds the name of the temp file it was linked from, its holder's
// token: unlock removes the lock only while it is still its holder's. A stale lock is removed only by the holder
// of a second lock file (".break"), who looks again first, so two waiters cannot both remove locks and both hold one.
func (r Real) lock(full string) (unlock func(), err error) {
	abs, err := filepath.Abs(full)
	if err != nil {
		return nil, err
	}
	h := sha256.Sum256([]byte(abs))
	l := filepath.Join(os.TempDir(), "se-lock-"+hex.EncodeToString(h[:12]))
	c := r.clock()
	for end := c.Now().Add(lockWait); ; {
		token, err := take(l)
		if err == nil {
			return func() {
				if b, err := os.ReadFile(l); err == nil && string(b) == token {
					_ = os.Remove(l)
				}
			}, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return nil, err
		}
		if c.Now().After(end) {
			return nil, fmt.Errorf("%s: locked for %v by another se (lock file %s)", full, lockWait, l)
		}
		if r.stale(l) {
			r.breakLock(l)
		} else {
			c.Sleep(2 * time.Millisecond)
		}
	}
}

// take makes the lock file l with a new token, or fails with os.ErrExist when it is there.
func take(l string) (string, error) {
	t, err := os.CreateTemp(filepath.Dir(l), filepath.Base(l)+".tmp-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(t.Name())
	token := filepath.Base(t.Name())
	_, err = t.WriteString(token)
	if err = errors.Join(err, t.Close()); err != nil {
		return "", err
	}
	if err := os.Link(t.Name(), l); err != nil {
		if _, serr := os.Lstat(l); serr == nil {
			return "", os.ErrExist
		}
		return "", err
	}
	return token, nil
}

// stale says whether the lock file l is older than staleLock by the clock.
func (r Real) stale(l string) bool {
	st, err := os.Stat(l)
	return err == nil && r.clock().Now().Sub(st.ModTime()) > staleLock
}

// breakLock removes the stale lock l under the second lock l.break; a break lock that is stale itself is removed.
func (r Real) breakLock(l string) {
	b := l + ".break"
	f, err := os.OpenFile(b, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		if r.stale(b) {
			_ = os.Remove(b)
		}
		return
	}
	_ = f.Close()
	if r.stale(l) {
		_ = os.Remove(l)
	}
	_ = os.Remove(b)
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
		err = oneLine(p, line)
	}
	if err == nil {
		dmode, _ := r.modes()
		err = os.MkdirAll(filepath.Dir(full), dmode)
	}
	if err != nil {
		return err
	}
	_, fmode := r.modes()
	f, err := os.OpenFile(full, os.O_WRONLY|os.O_APPEND|os.O_CREATE, fmode)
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
		err = oneLine(p, first)
	}
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(full); errors.Is(err, os.ErrNotExist) {
		if err := r.create(full, first+"\n"); err != nil {
			return "", err
		}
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
	dmode, fmode := r.modes()
	if err := os.MkdirAll(filepath.Dir(full), dmode); err != nil {
		return err
	}
	return Create(full, data, fmode)
}

// Create makes the file full whole with data and the mode, unless it is there already: a temp file is written and
// linked into place, so no reader sees a part of it. A file made at the same time by another process wins. The
// folder must be there.
func Create(full, data string, mode os.FileMode) error {
	t, err := tempFile(full, data, mode)
	if t != "" {
		defer os.Remove(t)
	}
	if err != nil {
		return err
	}
	if err := os.Link(t, full); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	return nil
}

func (r Real) List(dir string) ([]string, error) {
	q, a, err := r.rules().where(dir)
	if err != nil {
		return nil, err
	}
	es, err := os.ReadDir(r.full(q, a))
	if errors.Is(err, os.ErrNotExist) {
		return nil, sio.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range es {
		out = append(out, e.Name())
	}
	sort.Strings(out)
	return out, nil
}

// Folder gives the folder dir of this machine as a read-only file system, for a reader that takes an fs.FS (such
// as the benchmark's recording folder).
func Folder(dir string) fs.FS { return os.DirFS(dir) }

// asideMax is how many old files swap tries for a file in use: <name>.old, then .old1 to .old9.
const asideMax = 10

// swap renames tmp over full. Where full is in use and cannot be replaced, as a running program on Windows (HUB1.12),
// it first moves full aside to the first of <name>.old, <name>.old1, ... that it can take, then renames tmp in. The
// program that runs keeps its image under the old name; a later swap replaces that file once it no longer runs.
func swap(tmp, full string, rename func(from, to string) error) error {
	err := rename(tmp, full)
	if err == nil || !errors.Is(err, fs.ErrPermission) {
		return err
	}
	for i := range asideMax {
		aside := full + ".old"
		if i > 0 {
			aside += strconv.Itoa(i)
		}
		if rename(full, aside) == nil {
			return rename(tmp, full)
		}
	}
	return err
}
