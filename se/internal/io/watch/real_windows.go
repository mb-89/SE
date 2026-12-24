package watch

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"unsafe"

	"golang.org/x/sys/windows"

	sio "se/internal/io"
	"se/internal/io/files"
)

// Real is the watcher on the real file system. Windows watches a whole tree with one handle, on its top folder. A
// watch of each folder would hold each one open, and then nobody can rename a folder that has folders.
type Real struct {
	root string
	was  os.FileInfo // the folder at root when the watch began
	gone atomic.Bool // it went: the system can give its number to the next folder there
	h    windows.Handle
	stop windows.Handle // the event that ends run
	// mark is the start of the path of a mark's file, in the .git of the root, else in its .se (a linked worktree has a
	// .git that is a file): the system reports it in the one queue with the changes under the root. "" with no such
	// folder: Mark then gives an error.
	mark string
	// dirs are the folders under the root, by their path: a folder that goes or moves names no file in it. Only run
	// reads and changes them after Open.
	dirs map[string]bool
	out  chan sio.Change
	done chan struct{}
	once sync.Once
	buf  [1 << 14]uint32 // the system wants the entries at a multiple of 4 bytes
	ov   windows.Overlapped
}

// marks begins the name of a mark's file in its folder. The name is that of a temp file: git add does not take it.
const marks = ".se-mark-"

// shortName is a part of a path that may be the short form of a longer name.
var shortName = regexp.MustCompile(`~\d`)

// what are the changes that the watcher asks for: the names of files and folders, and the bytes of files.
const what = windows.FILE_NOTIFY_CHANGE_FILE_NAME | windows.FILE_NOTIFY_CHANGE_DIR_NAME |
	windows.FILE_NOTIFY_CHANGE_LAST_WRITE | windows.FILE_NOTIFY_CHANGE_SIZE

// eachFolder: one watch follows the whole tree here, so no limit of watches can be reached.
const eachFolder = false

// open is Open: the system does not watch folder by folder, so there is none to refuse.
func open(root string, _ func(dir string) error) (*Real, error) { return Open(root) }

// Open starts a watcher on the tree under root, except .git.
func Open(root string) (*Real, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	was, err := os.Stat(abs)
	if err != nil || !was.IsDir() {
		return nil, fmt.Errorf("watch: %s is not a folder", root)
	}
	os.SameFile(was, was) // Windows reads which folder it is now, not at the first comparison
	name, err := windows.UTF16PtrFromString(abs)
	if err != nil {
		return nil, fmt.Errorf("watch: %w", err)
	}
	r := &Real{root: abs, was: was, dirs: map[string]bool{}, out: make(chan sio.Change, buffer), done: make(chan struct{})}
	r.h, err = windows.CreateFile(name, windows.FILE_LIST_DIRECTORY,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OVERLAPPED, 0)
	if err != nil {
		return nil, fmt.Errorf("watch: %w", err)
	}
	if r.stop, err = windows.CreateEvent(nil, 1, 0, nil); err == nil {
		r.ov.HEvent, err = windows.CreateEvent(nil, 1, 0, nil)
	}
	if err == nil { // the system keeps the changes from here on
		err = r.ask()
	}
	if err != nil {
		r.free()
		return nil, fmt.Errorf("watch: %w", err)
	}
	for _, d := range []string{".git", ".se"} {
		if fi, err := os.Stat(filepath.Join(abs, d)); err == nil && fi.IsDir() {
			r.mark = fmt.Sprintf("%s/%s%d-%d"+files.TempMark, d, marks, os.Getpid(), uintptr(r.h))
			break
		}
	}
	r.add("", nil)
	go r.run()
	return r, nil
}

// free closes the handles.
func (r *Real) free() {
	for _, h := range []windows.Handle{r.h, r.stop, r.ov.HEvent} {
		if h != 0 {
			_ = windows.CloseHandle(h)
		}
	}
}

// ask asks the system for the next changes of the tree; it sets the event of ov when there are some.
func (r *Real) ask() error {
	if err := windows.ResetEvent(r.ov.HEvent); err != nil {
		return err
	}
	return windows.ReadDirectoryChanges(r.h, (*byte)(unsafe.Pointer(&r.buf[0])), uint32(unsafe.Sizeof(r.buf)), true, what, nil, &r.ov, 0)
}

// add notes the folder rel and each folder in it. With found, it reports each file: a folder that came with its files
// is one change.
func (r *Real) add(rel string, found func(string)) {
	top := filepath.Join(r.root, filepath.FromSlash(rel))
	_ = filepath.WalkDir(top, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // a folder that went away while the walk ran
		}
		q, err := filepath.Rel(r.root, p)
		if err != nil || q == "." {
			return nil
		}
		if q = filepath.ToSlash(q); skip(q) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil // the .git of a linked worktree is a file: SkipDir would skip the rest of its folder
		}
		if d.IsDir() {
			r.dirs[q] = true
		} else if found != nil {
			found(q)
		}
		return nil
	})
}

func (r *Real) send(c sio.Change) {
	select {
	case r.out <- c:
	case <-r.done:
	}
}

func (r *Real) run() {
	defer close(r.out)
	for {
		n, err := windows.WaitForMultipleObjects([]windows.Handle{r.stop, r.ov.HEvent}, false, windows.INFINITE)
		if err != nil || n == windows.WAIT_OBJECT_0 {
			_ = windows.CancelIoEx(r.h, &r.ov)
			var got uint32
			_ = windows.GetOverlappedResult(r.h, &r.ov, &got, true) // the system writes no more into buf
			return
		}
		var got uint32
		if err := windows.GetOverlappedResult(r.h, &r.ov, &got, false); err != nil {
			r.gone.Store(true) // the root itself went
			r.send(sio.Change{Lost: true, Err: fmt.Errorf("watch: %w", err)})
			return
		}
		if got == 0 {
			r.send(sio.Change{Lost: true, Err: errors.New("watch: more changes than the system keeps")})
		}
		r.entries(got)
		if err := r.ask(); err != nil {
			r.send(sio.Change{Lost: true, Err: fmt.Errorf("watch: %w", err)})
			return
		}
	}
}

// entries reports the changes in the first n bytes of buf.
func (r *Real) entries(n uint32) {
	for at := uint32(0); at < n; {
		e := (*windows.FileNotifyInformation)(unsafe.Add(unsafe.Pointer(&r.buf[0]), at))
		name := windows.UTF16ToString(unsafe.Slice(&e.FileName, e.FileNameLength/2))
		r.change(e.Action, filepath.ToSlash(name))
		if e.NextEntryOffset == 0 {
			return
		}
		at += e.NextEntryOffset
	}
}

// change reports one change of the path rel.
func (r *Real) change(action uint32, rel string) {
	if m, ok := strings.CutPrefix(rel, r.mark); ok && r.mark != "" {
		if n, err := strconv.ParseUint(m, 10, 64); err == nil && action == windows.FILE_ACTION_ADDED {
			r.send(sio.Change{Mark: n})
		}
		return
	}
	gone := action == windows.FILE_ACTION_REMOVED || action == windows.FILE_ACTION_RENAMED_OLD_NAME
	came := action == windows.FILE_ACTION_ADDED || action == windows.FILE_ACTION_RENAMED_NEW_NAME
	switch {
	case skip(rel) || strings.HasPrefix(rel, ".se/"+marks): // also the mark of another watcher
	case shortName.MatchString(rel): // it may be a short name (RUNNER~1), which no reader knows
		r.send(sio.Change{Lost: true, Err: errors.New("watch: a change under the short name " + rel)})
	case gone && r.dirs[rel]:
		for d := range r.dirs {
			if d == rel || strings.HasPrefix(d, rel+"/") {
				delete(r.dirs, d)
			}
		}
		r.send(sio.Change{Lost: true, Err: errors.New("watch: the folder " + rel + " went or moved")})
	case r.dirs[rel]: // the time of a folder: its files are named by themselves
	default:
		if fi, err := os.Lstat(filepath.Join(r.root, filepath.FromSlash(rel))); came && err == nil && fi.IsDir() {
			r.add(rel, func(p string) { r.send(sio.Change{Path: p}) })
			return
		}
		r.send(sio.Change{Path: rel})
	}
}

// Here says whether the folder is still the one that is watched.
func (r *Real) Here() bool { return !r.gone.Load() && here(r.root, r.was) }

// Mark makes the file of the mark n; its event becomes the mark. In another folder at the root its event never comes.
func (r *Real) Mark(n uint64) error {
	select {
	case <-r.done:
		return os.ErrClosed
	default:
	}
	if r.mark == "" {
		return errors.New("watch: no place for a mark") // only run sends: it closes the channel at its end
	}
	f := filepath.Join(r.root, filepath.FromSlash(r.mark)+strconv.FormatUint(n, 10))
	return errors.Join(os.WriteFile(f, nil, 0o600), os.Remove(f)) // the system has noted it by now
}

// Changes gives the changes; the channel closes at Close.
func (r *Real) Changes() <-chan sio.Change { return r.out }

// Close stops the watcher and waits until the system lets the folder go.
func (r *Real) Close() error {
	var err error
	r.once.Do(func() {
		close(r.done)
		err = windows.SetEvent(r.stop)
		for range r.out { // run closes it last
		}
		r.free()
	})
	return err
}
