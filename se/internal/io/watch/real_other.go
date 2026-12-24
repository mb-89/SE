//go:build !windows

package watch

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"

	"github.com/fsnotify/fsnotify"

	sio "se/internal/io"
)

// Real is the watcher on the real file system.
type Real struct {
	root string
	was  os.FileInfo // the folder at root when the watch began
	gone atomic.Bool // it went: the system can give its number to the next folder there
	// marks is a folder of its own in the temp folder. Mark makes a file in it, which the system reports in the one
	// queue with the changes under the root, after those that were made before it (inotify).
	marks string
	// dirs are the watched folders under the root, by their path. Only run reads and changes them after Open.
	dirs map[string]bool
	// blind are the folders that could not be watched, by their full path, each with the reason, such as the system's limit
	// of watches. While there is one, each mark comes after a Lost: no event tells what changed there.
	blind map[string]error
	place func(w *fsnotify.Watcher, dir string) error // watches one folder
	out   chan sio.Change
	done  chan struct{}

	mu     sync.Mutex // guards w and closed
	w      *fsnotify.Watcher
	closed bool
}

// Open starts a watcher on every folder under root, except .git. A folder made later is watched at once.
func Open(root string) (*Real, error) { return open(root, nil) }

// eachFolder says that each folder has a watch of its own here, so the system's limit of watches can be reached.
const eachFolder = true

// open is Open where the system refuses to watch a folder with the error of refuse; nil: it refuses none by itself.
func open(root string, refuse func(dir string) error) (*Real, error) {
	place := func(w *fsnotify.Watcher, dir string) error {
		if refuse != nil {
			if err := refuse(dir); err != nil {
				return err
			}
		}
		return w.Add(dir)
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	fi, err := os.Stat(abs)
	if err != nil || !fi.IsDir() {
		return nil, fmt.Errorf("watch: %s is not a folder", root)
	}
	r := &Real{root: abs, was: fi, place: place, out: make(chan sio.Change, buffer), done: make(chan struct{})}
	if r.marks, err = os.MkdirTemp("", "se-watch-"); err != nil {
		return nil, fmt.Errorf("watch: %w", err)
	}
	if err := r.watch(); err != nil {
		_ = os.RemoveAll(r.marks)
		return nil, err
	}
	go r.run()
	return r, nil
}

// watch starts the system's watch of the marks and of every folder under the root, in place of an earlier one.
func (r *Real) watch() error {
	w, err := fsnotify.NewBufferedWatcher(buffer)
	if err != nil {
		return unwatched("the project", err)
	}
	r.mu.Lock()
	old := r.w
	if r.closed {
		r.mu.Unlock()
		return errors.Join(os.ErrClosed, w.Close())
	}
	r.w, r.dirs, r.blind = w, map[string]bool{}, map[string]error{}
	r.mu.Unlock()
	if old != nil {
		_ = old.Close()
	}
	if err := w.Add(r.marks); err != nil {
		return errors.Join(fmt.Errorf("watch: %w", err), w.Close())
	}
	if err := r.add(r.root, nil); err != nil {
		return errors.Join(err, w.Close())
	}
	return nil
}

// rel gives the path of abs relative to the root, with /.
func (r *Real) rel(abs string) (string, bool) {
	p, err := filepath.Rel(r.root, abs)
	if err != nil || p == "." || strings.HasPrefix(p, "..") {
		return "", false
	}
	return filepath.ToSlash(p), true
}

// add watches dir and every folder under it. With found, it reports each file under dir: a file written before its
// new folder was watched.
func (r *Real) add(dir string, found func(string)) error {
	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == dir {
				return err
			}
			return nil // a folder that went away while the walk ran
		}
		rel, ok := r.rel(p)
		if ok && skip(rel) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil // the .git of a linked worktree is a file: SkipDir would skip the rest of its folder
		}
		if d.IsDir() {
			err := r.place(r.w, p)
			delete(r.blind, p)
			switch {
			case err == nil:
				r.dirs[rel] = true
			case !errors.Is(err, fs.ErrNotExist):
				r.blind[p] = err
			}
			return nil
		}
		if found != nil && ok {
			found(rel)
		}
		return nil
	})
}

// again tries once more to watch the folders that are not watched, up to the first one that is still over the limit: at the
// limit it costs one call of the system. It gives why some are still not watched; nil when all are.
func (r *Real) again() error {
	for _, p := range slices.Sorted(maps.Keys(r.blind)) {
		if r.blind[p] == nil {
			continue // it came with a folder above it, or it went
		}
		err := r.place(r.w, p)
		if err == nil {
			err = r.add(p, nil) // the folders in it that came meanwhile too
		}
		if errors.Is(err, fs.ErrNotExist) {
			delete(r.blind, p)
		}
		if errors.Is(err, syscall.ENOSPC) {
			break
		}
	}
	for _, p := range slices.Sorted(maps.Keys(r.blind)) {
		return unwatched(p, r.blind[p])
	}
	return nil
}

// unwatched is the error of a system that does not watch what, with what the person can do.
func unwatched(what string, err error) error {
	remedy := "make it a folder that you can read, or remove it"
	switch {
	case errors.Is(err, syscall.ENOSPC):
		remedy = "raise the system's limit of file watches: " + raise("fs.inotify.max_user_watches=1048576")
	case errors.Is(err, syscall.EMFILE):
		remedy = "raise the system's limit of programs that watch files: " + raise("fs.inotify.max_user_instances=1024")
	}
	return &sio.Unwatched{Err: fmt.Errorf("the system does not tell SE what changes in %s: %w", what, err), Remedy: remedy}
}

// raise gives the command that sets a limit of Linux, now and at each start.
func raise(limit string) string {
	return "echo " + limit + " | sudo tee /etc/sysctl.d/60-se-watches.conf && sudo sysctl --system"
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
		select {
		case <-r.done:
			return
		case e, ok := <-r.w.Events:
			if !ok {
				return
			}
			if filepath.Dir(e.Name) == r.marks {
				if e.Has(fsnotify.Create) {
					r.marked(filepath.Base(e.Name))
				}
				continue
			}
			if e.Name == r.root && (e.Has(fsnotify.Remove) || e.Has(fsnotify.Rename)) { // the folder went: another one can come
				r.gone.Store(true)
				r.send(sio.Change{Lost: true, Err: errors.New("watch: the folder " + r.root + " went or moved")})
				return
			}
			rel, ok := r.rel(e.Name)
			if !ok || skip(rel) || e.Op == fsnotify.Chmod {
				continue
			}
			if r.dirs[rel] && e.Has(fsnotify.Rename) {
				// The system still reports the folders in a moved folder under their old paths: watch again.
				if err := r.watch(); err != nil {
					r.send(sio.Change{Lost: true, Err: err})
					return
				}
				r.send(sio.Change{Lost: true, Err: errors.New("watch: the folder " + rel + " moved")})
				ms, _ := os.ReadDir(r.marks) // the marks whose event went to the old watch
				for _, m := range ms {
					r.marked(m.Name())
				}
				continue
			}
			if e.Has(fsnotify.Remove) {
				delete(r.dirs, rel)
			}
			if e.Has(fsnotify.Create) {
				if fi, err := os.Stat(e.Name); err == nil && fi.IsDir() {
					_ = r.add(e.Name, func(p string) { r.send(sio.Change{Path: p}) })
					continue
				}
			}
			r.send(sio.Change{Path: rel})
		case err, ok := <-r.w.Errors:
			if !ok {
				return
			}
			r.send(sio.Change{Lost: true, Err: err})
		}
	}
}

// marked reports the mark of the file name, and takes the file away.
func (r *Real) marked(name string) {
	n, err := strconv.ParseUint(name, 10, 64)
	if err != nil {
		return
	}
	_ = os.Remove(filepath.Join(r.marks, name))
	if len(r.blind) > 0 {
		err := r.again()
		if err == nil { // what changed there before now came with no event
			err = errors.New("watch: folders that were not watched are watched now")
		}
		r.send(sio.Change{Lost: true, Err: err})
	}
	r.send(sio.Change{Mark: n})
}

// Here says whether the folder is still the one that is watched.
func (r *Real) Here() bool { return !r.gone.Load() && here(r.root, r.was) }

// Mark makes the file of the mark n; its event becomes the mark. The marks are not under the root, so a root that went with
// the folder above it, which no event tells, gives an error.
func (r *Real) Mark(n uint64) error {
	select {
	case <-r.done:
		return os.ErrClosed
	default:
	}
	if !r.Here() {
		return fmt.Errorf("watch: %s is another folder now", r.root)
	}
	return os.WriteFile(filepath.Join(r.marks, strconv.FormatUint(n, 10)), nil, 0o600)
}

// Changes gives the changes; the channel closes at Close.
func (r *Real) Changes() <-chan sio.Change { return r.out }

// Close stops the watcher.
func (r *Real) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil
	}
	r.closed = true
	close(r.done)
	return errors.Join(r.w.Close(), os.RemoveAll(r.marks))
}
