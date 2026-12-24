package vcs

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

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
	objects map[string]object        // the commits that the kept process gave, by their IDs
	told    []answer                 // the last answers of history, the newest last
	asks    map[string]*ask          // what a part asks git now
	files   map[string]listed        // what Files read last, by the part of a tree; "": the whole one
	looks   map[string]chan struct{} // the look at the working tree that runs, by the paths that it leaves out: closed when it is over
	last    map[string]*seenTree     // the last look of each kind (follow.go)
	watch   *follower                // the watcher of the working tree; nil: none
}

// listed are the files of the commit id, or of a part of it; none: it has no such part.
type listed struct {
	id    string
	files []string
}

// ask is a question that git answers now. said and err hold once done is closed.
type ask struct {
	done chan struct{}
	said any
	err  error
}

// patience is how long a part waits for the answer that another part asks git for. Then it asks by itself: a git that
// hangs costs the others this time, and no more.
const patience = 3 * time.Second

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
	return &facts{disk: files.NewMemory(), objects: map[string]object{}, asks: map[string]*ask{}, files: map[string]listed{}, looks: map[string]chan struct{}{}, last: map[string]*seenTree{}}
}

// do runs fn while no other part reads or changes f.
func (f *facts) do(fn func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	fn()
}

// place names the repository of r in a Memory: its folder, and the variables that can change what git says.
func (r *Real) place() string {
	return "git " + strings.Join(append([]string{r.Dir}, r.Env...), "\x00")
}

// shared gives the answer of fn to the question what. While another part asks the same, it takes that answer. An error is
// not shared: each asks git by itself then, and so does one that waited for longer than patience, or that is in a hurry.
func shared[T any](r *Real, what string, fn func() (T, error)) (T, error) {
	f := r.facts()
	f.mu.Lock()
	if other := f.asks[what]; other != nil {
		f.mu.Unlock()
		if r.Hurry {
			return fn()
		}
		if wait(other.done, patience) && other.err == nil {
			if said, ok := other.said.(T); ok {
				return said, nil
			}
		}
		return fn()
	}
	mine := &ask{done: make(chan struct{}), err: errAsk}
	f.asks[what] = mine
	f.mu.Unlock()
	defer func() {
		f.do(func() { delete(f.asks, what) })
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
	top.keepHome(h)
	return top
}

// filesOf gives what Files read last for asked, "" for a whole commit, when that was the commit id. The list of the whole commit
// tells of the part below, too.
func (f *facts) filesOf(id, asked, below string) (out []string, ok bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if l := f.files[asked]; l.id == id {
		return l.files, true
	}
	if l := f.files[""]; l.id == id {
		return slices.DeleteFunc(slices.Clone(l.files), func(p string) bool { return p != below && !strings.HasPrefix(p, below+"/") }), true
	}
	return nil, false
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

// look gives how the working tree is now. A look that began before the call can miss an edit of just before it. So who
// comes while one runs waits for the next one, and all who wait share that one: ten at the same time cost two starts. Who
// waited for longer than patience looks by itself. Where a watcher follows the tree, the last look counts as long as nothing changed.
func (r *Real) look(index string) (tree, error) {
	f, what := r.facts(), strings.Join(append([]string{index}, r.Local...), "\x00")
	alone := func() (tree, error) {
		began := r.begin(index)
		git, _, done := r.ownIndex(index)
		defer done()
		t, err := r.now(git)
		if err == nil && t.sure && began != nil {
			began.tree = t.clone()
			f.do(func() { f.last[what] = began })
		}
		return t, err
	}
	if r.Hurry {
		return alone()
	}
	if t, ok := r.again(index, what); ok {
		return t, nil
	}
	mine := make(chan struct{}) // the look of this part, for those that come while it runs
	over := func() {
		f.do(func() {
			if f.looks[what] == mine { // else a look that did not wait took the place
				delete(f.looks, what)
			}
		})
		close(mine)
	}
	var runs chan struct{}
	f.do(func() {
		if runs = f.looks[what]; runs == nil {
			f.looks[what] = mine
		}
	})
	if runs == nil {
		defer over()
		return alone()
	}
	t, err := shared(r, fmt.Sprintf("the look after %p", runs), func() (tree, error) {
		wait(runs, patience)
		f.do(func() { f.looks[what] = mine }) // who comes from here on may have seen an edit that this look misses
		defer over()
		if t, ok := r.again(index, what); ok { // often the look that it waited for is good for it
			return t, nil
		}
		return alone()
	})
	return t.clone(), err
}

// wait waits until done is closed, for so long at most, and says whether it is.
func wait(done chan struct{}, most time.Duration) bool {
	late := time.NewTimer(most)
	defer late.Stop()
	select {
	case <-done:
		return true
	case <-late.C:
		return false
	}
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
