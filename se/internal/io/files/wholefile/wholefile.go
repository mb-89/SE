// Package wholefile reads and writes one file of this machine whole: a reader sees the old or the new bytes, never a part, also while
// another program holds the file. It knows no project and no owner: that is se/internal/io/files.
package wholefile

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"se/internal/io/files/filerules"
)

// ModesHold says whether file modes guard the files of a private module on this system. On Windows Go's modes do
// not map to its access lists; there a file with a mode for the user alone has an access list of its own (createTemp).
const ModesHold = runtime.GOOS != "windows"

// RealPath gives the absolute path p with its symbolic links resolved and, on Windows, its short 8.3 names made
// long (CI1.5): the longest part of it that exists is resolved, and the rest (a file not written yet) is added as it
// is. A link to a target that does not exist yet leads there all the same (up to 40 such links, as the disk allows).
func RealPath(p string) string {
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
		return filerules.IsTemp(e.Name()) && strings.HasPrefix(e.Name(), "."+filepath.Base(full)+filerules.TempMark)
	})
	_, err := os.Stat(full)
	return errors.Is(err, os.ErrNotExist) && !next
}

// tempFile writes data to a new temp file next to the file full, with the mode, and gives its name ("" when none was
// made).
func tempFile(full, data string, mode os.FileMode) (string, error) {
	f, err := createTemp(filepath.Dir(full), "."+filepath.Base(full)+filerules.TempMark+"*", mode&0o077 == 0)
	if err != nil {
		return "", err
	}
	_, err = f.WriteString(data)
	if err = errors.Join(err, f.Close()); err == nil {
		err = os.Chmod(f.Name(), mode)
	}
	return f.Name(), err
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

// WritePrivate writes data to the file full as Replace does. Only this user opens the file, and its folder if it is new.
func WritePrivate(full string, data []byte) error {
	if err := PrivateFolder(filepath.Dir(full)); err != nil {
		return err
	}
	return Replace(full, data, 0o600)
}
