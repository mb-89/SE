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
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/osdoor"
)

// Real is the files module on the disk. Relative paths are under Root, the repository. With Rules.Repo unset, the
// absolute path of Root is the repository. Clock times the file locks (nil: the system clock).
type Real struct {
	Root string
	Rules
	Clock sio.Clock
	// Memory is what the process remembers of the files that it read; nil: nothing.
	Memory  *Memory
	patient bool // Patient made it
	// Private makes folders (privateFolder) and files that only the user reads: the hub's runtime folder, which holds
	// tokens. Else folders get mode 0755 and files 0644.
	Private bool
}

// ModesHold says whether file modes guard the files of a private module on this system. On Windows Go's modes do
// not map to its access lists; there a file with a mode for the user alone has an access list of its own (createTemp).
const ModesHold = runtime.GOOS != "windows"

// Private is the module of the folder dir that only the user reads, where owners names the element of each file.
func Private(dir string, owners map[string]string) sio.Files {
	return Real{Root: dir, Rules: Rules{Owners: owners}, Private: true}
}

// place makes the folder of the file full, and gives the mode of the module's files.
func (r Real) place(full string) (os.FileMode, error) {
	r.exclude(full)
	if r.Private {
		return 0o600, privateFolder(filepath.Dir(full))
	}
	// A daemon can write a moment after the person deleted the project: that brings no folder back. (A new project has no
	// Memory yet, and its folder comes with the first file.)
	if _, err := os.Stat(r.Root); r.Memory != nil && errors.Is(err, fs.ErrNotExist) && strings.HasPrefix(full, r.Root+string(filepath.Separator)) {
		return 0, err
	}
	return 0o644, os.MkdirAll(filepath.Dir(full), 0o755)
}

// rules are the rules with the repository's absolute path, comparing real paths.
func (r Real) rules() Rules {
	if r.Repo == "" && !r.NoRepo {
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

// Same says whether a and b are names of one folder or file that is there.
func Same(a, b string) bool {
	x, err := os.Stat(filepath.FromSlash(a))
	y, no := os.Stat(filepath.FromSlash(b))
	return err == nil && no == nil && os.SameFile(x, y)
}

func (r Real) full(q string, a area) string {
	if a == repo {
		return filepath.Join(r.Root, filepath.FromSlash(q))
	}
	return filepath.FromSlash(q)
}

// In is the module of the folder dir of the repository. All but the folder is as in r.
func (r Real) In(dir string) (sio.Files, error) {
	q, a, err := r.rules().where(dir)
	if err == nil && (a != repo || q == ".") {
		err = &sio.Refused{Msg: dir + " is not a folder in the repository"}
	}
	if err != nil {
		return nil, err
	}
	r.Root, r.Repo = r.full(q, a), ""
	return r, nil
}

func (r Real) Rel(p string) (string, error) { return r.rules().rel(p) }

// Owner gives the module that owns p by the rules, or "".
func (r Real) Owner(p string) string { return r.Rules.Owners.Owner(p) }

func (r Real) Within(p string, dirs []string) bool { return r.rules().within(p, dirs) }

// Holder finds the repository by its .git (a folder, or a file in a worktree) and an SE project by the mark in its se.yaml.
func (r Real) Holder(p string) (sio.Holder, bool) {
	return r.rules().holder(p, func(dir string) (bool, bool) {
		if _, err := os.Lstat(filepath.Join(filepath.FromSlash(dir), ".git")); err != nil {
			return false, false
		}
		return true, sio.IsProject(Real{Root: filepath.FromSlash(dir), Memory: r.Memory})
	})
}

// Above: see sio.Files.
func (r Real) Above(name string) bool {
	at, err := filepath.Abs(r.Root)
	for up := filepath.Dir(at); err == nil && up != at; at, up = up, filepath.Dir(up) {
		if fi, err := os.Stat(filepath.Join(up, name)); err == nil && !fi.IsDir() {
			return true
		}
	}
	return false
}

// clockStep is more than the clock that stamps files is behind the one that SE reads.
const clockStep = 50 * time.Millisecond

// Outside: see sio.Files.
func (Real) Outside(ps []string, since time.Time) (string, error) {
	var b strings.Builder
	for _, p := range ps {
		s, err := StampOf(filepath.FromSlash(p))
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return "", fmt.Errorf("%s: %w", p, err)
		}
		if !since.IsZero() && max(s.Time, s.Changed) > since.Add(-clockStep).UnixNano() {
			return "", fmt.Errorf("%s changed since", p)
		}
		fmt.Fprintf(&b, "%s\x00%v %v\x00", p, err == nil, s)
	}
	return b.String(), nil
}

func (r Real) Folder(p string) bool {
	fi, err := os.Stat(filepath.FromSlash(p))
	return err == nil && fi.IsDir()
}

func (r Real) Read(p string) ([]byte, error) {
	q, a, err := r.rules().where(p)
	if err != nil {
		return nil, err
	}
	full := r.full(q, a)
	defer r.Memory.AtWork().Mark(r.Root)
	var b []byte
	switch {
	case r.Memory == nil: // the hub's own files are no files of a project
		b, err = ReadWhole(full)
	case a == repo:
		if b, err = r.Memory.readFile(full, r.patient); errors.Is(err, errNoFile) {
			return nil, &sio.Refused{Msg: p + " is no regular file"}
		}
	default:
		b, err = r.Memory.read(full, r.patient)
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
	q, a, err := r.rules().where(p)
	if err != nil {
		return 0, nil, err
	}
	fi, err := os.Lstat(r.full(q, a))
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
	f, err := os.Open(r.full(q, a))
	if err != nil {
		return 0, nil, err
	}
	defer f.Close()
	start, err := io.ReadAll(io.LimitReader(f, int64(most)))
	return fi.Size(), start, err
}

// Stamp: see sio.Files.
func (r Real) Stamp(p string) (string, error) {
	q, a, err := r.rules().where(p)
	if err != nil {
		return "", err
	}
	s, err := StampOf(r.full(q, a))
	if err != nil {
		return "", fmt.Errorf("stamp %s: %w", p, err)
	}
	return fmt.Sprint(s), nil
}

// StampOf gives the stamp of the file or the folder at the path p of the system. For what changed within the last tick of the clock of
// the disk it waits until that is over.
func StampOf(p string) (Stamp, error) {
	for wait := true; ; wait = false {
		at := time.Now().UnixNano() // before the look: a change after it gives a new stamp
		fi, err := os.Stat(p)
		if gone(err) {
			return Stamp{}, sio.ErrNotFound
		}
		if err != nil {
			return Stamp{}, err
		}
		s := Stamp{Size: fi.Size(), Time: fi.ModTime().UnixNano()}
		s.Changed, s.Node = changed(fi)
		rest := s.young(at)
		if rest < 0 {
			return s, nil
		}
		if !wait || rest > tick {
			return Stamp{}, errors.New("it changes just now")
		}
		time.Sleep(rest + time.Millisecond)
	}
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

// RemoveAll removes the folder dir and all in it.
func (r Real) RemoveAll(dir, by string) error {
	full, err := r.whole(dir, by)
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
	return Replace(full, data, mode)
}

// WritePrivate writes data to the file full as Replace does. Only this user opens the file, and its folder if it is new.
func WritePrivate(full string, data []byte) error { return Real{Private: true}.replace(full, data) }

// Replace writes data to a temp file next to the file full, with the mode, and renames it over full: a reader sees
// the old or the new bytes whole. The folder must be there.
func Replace(full string, data []byte, mode os.FileMode) error {
	f, err := tempFile(full, string(data), mode)
	if err == nil {
		err = theDisk().swap(f, full)
	}
	if err != nil && f != "" {
		_ = os.Remove(f)
	}
	return err
}

// Gone says whether the file at full was removed. While Replace puts another one there, it is away too for a moment on
// Windows, but its next content waits beside it. A file that cannot be read is there.
func Gone(full string) bool {
	names, _ := os.ReadDir(filepath.Dir(full)) // before the look at the file: a file that comes between the two is there
	next := slices.ContainsFunc(names, func(e fs.DirEntry) bool {
		return IsTemp(e.Name()) && strings.HasPrefix(e.Name(), "."+filepath.Base(full)+TempMark)
	})
	_, err := os.Stat(full)
	return errors.Is(err, os.ErrNotExist) && !next
}

// tempFile writes data to a new temp file next to the file full, with the mode, and gives its name ("" when none was
// made).
func tempFile(full, data string, mode os.FileMode) (string, error) {
	f, err := createTemp(filepath.Dir(full), "."+filepath.Base(full)+TempMark+"*", mode&0o077 == 0)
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
	old, err := ReadWhole(full)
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
		err = oneLine(p, line)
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
		err = oneLine(p, first)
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
	return Create(full, data, mode)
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

// Folder gives the folder dir of this machine as a read-only file system, for a reader that takes an fs.FS (such
// as the benchmark's recording folder).
func Folder(dir string) fs.FS { return os.DirFS(dir) }

// asideMax is how many old files swap tries for a file in use: <name>.old, then .old1 to .old9.
const asideMax = 10

// ReadWhole gives the bytes of the file at full: those before a Replace or those after it. On Windows it lets a
// Replace go on while it reads, and it waits a moment for a program that holds the file.
func ReadWhole(full string) ([]byte, error) {
	var b []byte
	err := theDisk().patient(func() (err error) { b, err = readShared(full); return err })
	return b, err
}

// patience is how long patient goes on: a reader, a virus scanner or an indexer holds a file for some milliseconds.
const patience = time.Second

// disk is what swap needs of the system: a rename, whether an error says that another program holds the file, and a wait.
type disk struct {
	rename func(from, to string) error
	busy   func(error) bool
	sleep  func(time.Duration)
}

func theDisk() disk { return disk{os.Rename, busy, time.Sleep} }

// patient does do again while another program holds the file, a little later each time, up to patience.
func (d disk) patient(do func() error) error {
	var err error
	for wait, spent := time.Millisecond, time.Duration(0); ; wait = min(2*wait, 50*time.Millisecond) {
		if err = do(); err == nil || !d.busy(err) || spent >= patience {
			return err
		}
		d.sleep(wait)
		spent += wait
	}
}

// swap renames tmp over full. On Windows another program may hold full. A program that runs is never let go, so its
// file moves aside to the first of <name>.old, <name>.old1, ... that swap can take, and keeps its image under that
// name; a later swap replaces that file once it no longer runs (HUB1.12). A scanner may hold it at first, so swap tries
// that again too. Any other file, tmp too, is held for a moment only: swap waits for it. When the wait does not help,
// the program goes back to its place.
func (d disk) swap(tmp, full string) error {
	put := func() error { return d.rename(tmp, full) }
	var last error // of the swap once the program moved aside
	err := d.patient(func() error {
		err := put()
		if err == nil || !d.busy(err) || !strings.EqualFold(filepath.Ext(full), ".exe") {
			return err
		}
		for i := range asideMax {
			aside := full + ".old"
			if i > 0 {
				aside += strconv.Itoa(i)
			}
			if d.rename(full, aside) == nil {
				if last = d.patient(put); last != nil {
					last = errors.Join(last, d.patient(func() error { return d.rename(aside, full) }))
				}
				return nil
			}
		}
		return err
	})
	if err != nil {
		return err
	}
	return last
}
