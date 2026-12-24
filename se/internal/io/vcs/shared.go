package vcs

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/io/files"
)

// This file shares what git said of a repository between the parts of one process: each has a Real of its own, and each
// start of git is slow on many machines. What is shared holds for each of them: where the repository is, its settings, and
// what git says of commits that are named by their IDs.

// facts are what git said of one repository.
type facts struct {
	mu      sync.Mutex
	home    home
	seen    time.Time     // when the folder of home was looked at last
	disk    *files.Memory // git's own files, as SE read them last. The memory of the project keeps none of .git
	config  config
	objects map[string]object     // the commits that the kept process gave, by their IDs
	heads   map[string]sio.Commit // the commit that Head gave last for a ref
	told    []answer              // the last answers of history, the newest last
	asks    map[string]*ask       // what a part asks git now
	files   map[string]listed     // what Files gave last, by the part of a tree that it read and the local paths that it leaves out
	looks   map[string]*looking   // the looks at the working tree, by the paths that they leave out
	last    map[string]*seenTree  // the last look of each kind (follow.go)
	watch   *follower             // the watcher of the working tree; nil: none
}

// listed are the files of the commit id, or of a part of it, as Files gave them last. err says that it has no such part.
type listed struct {
	id    string
	files []string
	err   error
}

// ask is a question that git answers now. said and err hold once done is closed.
type ask struct {
	done chan struct{}
	said any
	err  error
}

// facts gives what this process knows of the repository of r: with a Memory, one for each Real of the same folder.
func (r *Real) facts() *facts {
	r.once.Do(func() {
		if r.own != nil {
			return
		}
		r.own = newFacts()
		if r.Memory != nil {
			r.own = r.Memory.Beside(r.place(), func() any { return newFacts() }).(*facts)
		}
	})
	return r.own
}

func newFacts() *facts {
	return &facts{disk: files.NewMemory(), heads: map[string]sio.Commit{}, asks: map[string]*ask{}, files: map[string]listed{}, looks: map[string]*looking{}, last: map[string]*seenTree{}}
}

// Forget drops what the process remembers of the project at top, whose folder is gone, with what git said of it.
func Forget(mem *files.Memory, top string) {
	mem.Forget(top, func(name string) bool {
		dir, _, _ := strings.Cut(strings.TrimPrefix(name, placeMark), "\x00")
		return strings.HasPrefix(name, placeMark) && (dir == top || strings.HasPrefix(dir, top+string(filepath.Separator)))
	})
}

// placeMark begins each name of place.
const placeMark = "git "

// place names the repository of r in a Memory: its folder, and the variables that can change what git says.
func (r *Real) place() string {
	return placeMark + strings.Join(append([]string{r.Dir}, r.Env...), "\x00")
}

// shared gives the answer of fn to the question what. While another part asks the same, it waits for that answer, as long as that
// git runs: a git that is slow is not dead, and a second one beside it makes both slower. One that hangs is ended by its own limit
// (limitOf). An error is not shared at first, for the limit of the other part can be shorter: one of those who waited asks anew, for all of
// them. A git that did not end in time twice is late for them too, and any other error each hears from its own git. One that is in a hurry
// waits for nobody.
func shared[T any](r *Real, what string, fn func() (T, error)) (T, error) {
	f := r.facts()
	f.mu.Lock()
	for waited := 0; f.asks[what] != nil; waited++ {
		other := f.asks[what]
		f.mu.Unlock()
		if r.Hurry {
			return fn()
		}
		<-other.done
		said, ok := other.said.(T)
		if ok && other.err == nil || waited == 1 && errors.Is(other.err, ErrLate) {
			return said, other.err
		}
		if waited == 1 {
			return fn()
		}
		f.mu.Lock()
	}
	mine := &ask{done: make(chan struct{}), err: errAsk}
	f.asks[what] = mine
	f.mu.Unlock()
	defer func() {
		f.mu.Lock()
		delete(f.asks, what)
		f.mu.Unlock()
		close(mine.done)
	}()
	said, err := fn()
	mine.said, mine.err = said, err
	return said, err
}

// In is At with the memory of the process: it asks git nothing where a part of the process knows the folder. It waits for
// no other part: a hook asks it first.
func In(mem *files.Memory, dir string) *Real {
	r := &Real{Dir: dir, Hurry: true}
	if mem != nil {
		r.homes, _ = mem.Beside(keptHomes, nil).(string)
		if mem.Beside(r.place(), nil) != nil {
			r.Memory = mem
		}
	}
	h, err := r.where()
	if err != nil || h.top == "" {
		return &Real{Dir: dir, Memory: r.Memory, late: errors.Is(err, ErrLate)}
	}
	top := &Real{Dir: h.top, Memory: mem}
	h.at = h.tree
	f := top.facts()
	f.mu.Lock()
	f.home = h
	f.mu.Unlock()
	return top
}

// headOf gives the commit id when Head gave it before, for any ref.
func (f *facts) headOf(id string) (sio.Commit, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.heads {
		if c.ID == id {
			return c, true
		}
	}
	return sio.Commit{}, false
}

// filesOf gives what Files gave last for asked, "" for a whole commit, when that was the commit id. A list of the whole
// commit tells of the path below, too, when it leaves out nothing there.
func (f *facts) filesOf(id, asked, below string, local []string) (listed, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if l := f.files[listKey(asked, local)]; l.id == id {
		return listed{id, slices.Clone(l.files), l.err}, true
	}
	for key, l := range f.files {
		whole, ok := strings.CutPrefix(key, listKey("", nil))
		if !ok || asked == "" || l.id != id || len(local) > 0 || len(about(strings.Split(whole, "\x00"), below)) > 0 {
			continue
		}
		fs := slices.DeleteFunc(slices.Clone(l.files), func(p string) bool { return p != below && !strings.HasPrefix(p, below+"/") })
		if len(fs) == 0 {
			return listed{id, nil, fmt.Errorf("%s: %w", asked, sio.ErrNotFound)}, true
		}
		return listed{id, fs, nil}, true
	}
	return listed{}, false
}

func (f *facts) keepFiles(asked string, local []string, l listed) {
	f.mu.Lock()
	defer f.mu.Unlock()
	l.files = slices.Clone(l.files)
	f.files[listKey(asked, local)] = l
}

func listKey(asked string, local []string) string {
	return asked + "\x00" + strings.Join(local, "\x00")
}

// about gives those of the local paths that hold the path below or are in it.
func about(local []string, below string) []string {
	return slices.DeleteFunc(slices.Clone(local), func(p string) bool {
		return !files.IsLocal([]string{p}, below) && !strings.HasPrefix(p, below+"/")
	})
}

// tree is how the working tree is: the paths that Git tracks and that differ from the commit HEAD, and those that it does
// not track. sure is false where git status does not tell whether a file is as in HEAD: one that has a change in the index
// and another one after it, a submodule, a file that waits for a merge.
type tree struct {
	changed, untracked []string
	staged             []string // those of changed that are otherwise in the index than in HEAD
	sure               bool
}

func (t tree) clone() tree {
	return tree{slices.Clone(t.changed), slices.Clone(t.untracked), slices.Clone(t.staged), t.sure}
}

// looking are the looks of the parts of a process at one working tree: the one that runs, and the one after it.
type looking struct {
	runs chan struct{} // closed when the look that runs is over; nil: none runs
	next *ask          // the look that starts then; nil: nobody waits for one
}

// look gives how the working tree is now. A look that began before the call can miss an edit of just before it. So who
// comes while one runs waits for the next one, however long it takes, and all who wait share that one: ten at the same time cost two
// starts. Where a watcher follows the tree, the last look counts as long as nothing changed.
func (r *Real) look(index string) (tree, error) {
	f, what := r.facts(), strings.Join(append([]string{index}, r.Local...), "\x00")
	alone := func() (tree, error) {
		began := r.begin(index)
		git, _, done := r.ownIndex(index, true)
		defer done()
		t, err := r.now(git)
		if err == nil && t.sure && began != nil {
			began.tree = t.clone()
			f.mu.Lock()
			f.last[what] = began
			f.mu.Unlock()
		}
		return t, err
	}
	if r.Hurry {
		return alone()
	}
	if t, ok := r.again(index, what); ok {
		return t, nil
	}
	f.mu.Lock()
	l := f.looks[what]
	if l == nil {
		l = &looking{}
		f.looks[what] = l
	}
	if l.runs != nil && l.next != nil {
		mine := l.next
		f.mu.Unlock()
		<-mine.done
		if t, ok := mine.said.(tree); ok && (mine.err == nil || errors.Is(mine.err, ErrLate)) {
			return t.clone(), mine.err
		}
		return alone()
	}
	var mine *ask
	if l.runs != nil {
		mine = &ask{done: make(chan struct{}), err: errAsk}
		l.next = mine
		runs := l.runs
		f.mu.Unlock()
		<-runs
		f.mu.Lock()
		l.next = nil // who comes from here on may have seen an edit that this look misses
	}
	runs := make(chan struct{})
	l.runs = runs
	f.mu.Unlock()
	t, ok := tree{}, false
	var err error
	defer func() { // also after a panic: the others wait for nothing else
		f.mu.Lock()
		if l.runs == runs { // else one that came between two looks took the place
			l.runs = nil
		}
		f.mu.Unlock()
		close(runs)
		if mine != nil {
			mine.said, mine.err = t.clone(), err
			close(mine.done)
		}
	}()
	if mine != nil { // it waited for a look: often that one is good for it
		t, ok = r.again(index, what)
	}
	if !ok {
		err = errAsk
		t, err = alone()
	}
	return t, err
}

// now looks at the working tree with one start of git.
func (r *Real) now(git gitFunc) (t tree, err error) {
	var changed, untracked, staged []string
	out, err := git("", append([]string{"status", "--porcelain=v2", "-z", "--untracked-files=all", "--no-renames"}, r.all()...)...)
	if err != nil {
		return tree{}, err
	}
	sure := true
	for _, l := range names(out) {
		if p, ok := strings.CutPrefix(l, "? "); ok {
			untracked = append(untracked, p)
			continue
		}
		f := strings.SplitN(l, " ", 9) // 1 <XY> <sub> <mH> <mI> <mW> <hH> <hI> <path>
		if len(f) < 9 || f[0] != "1" || len(f[1]) != 2 || !strings.HasPrefix(f[2], "N") {
			sure = false
			continue
		}
		in, after := f[1][0], f[1][1] // the change from HEAD to the index, and from there to the file
		switch {
		case after == 'A', in == 'A' && after == 'D', in != '.' && after != '.' && in != 'A' && after != 'D':
			sure = false
		}
		changed = append(changed, f[8])
		if in != '.' {
			staged = append(staged, f[8])
		}
	}
	slices.Sort(changed)
	slices.Sort(untracked)
	slices.Sort(staged)
	for _, p := range untracked { // Git tracks it no more, and it is there: it can be as in HEAD
		if _, both := slices.BinarySearch(changed, p); both {
			sure = false
		}
	}
	return tree{changed, untracked, staged, sure}, nil
}

// isHead says whether base names the commit HEAD, as Git's files tell it.
func (r *Real) isHead(base string) bool {
	head, err := r.tip("HEAD")
	if err != nil {
		return false
	}
	id, err := r.fixed(base)
	return err == nil && id == head
}

// Uncommitted: see sio.VersionControl.
func (r *Real) Uncommitted() (untracked, changed []string, err error) {
	index, err := r.index()
	if err != nil {
		return nil, nil, err
	}
	if r.isHead("HEAD") {
		n, err := r.look(index)
		if err == nil && n.sure || errors.Is(err, ErrLate) {
			return n.untracked, n.changed, err
		}
	}
	if untracked, err = r.Untracked(); err != nil {
		return nil, nil, err
	}
	if _, no := r.tip("HEAD"); errors.Is(no, errMissing) { // no commit yet: what is staged is all that differs
		changed, err = r.Staged()
		return untracked, changed, err
	}
	changed, err = r.Changed("HEAD")
	return untracked, slices.DeleteFunc(changed, func(p string) bool { return slices.Contains(untracked, p) }), err
}

// parent says whether the commit id names old as a parent of it.
func (r *Real) parent(old, id string) bool {
	_, typ, b, err := r.ask("contents", id)
	if err != nil || typ != "commit" {
		return false
	}
	head, _, _ := strings.Cut(string(b), "\n\n")
	return slices.Contains(strings.Split(head, "\n"), "parent "+old)
}
