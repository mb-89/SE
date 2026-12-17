package vcs

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"

	sio "se/internal/io"
)

// AddWorktree: see sio.VersionControl. Git itself refuses only a folder that is not empty; the module refuses any
// folder that is there, before Git makes the branch.
func (r *Real) AddWorktree(dir, branch, base string) error {
	if _, err := os.Lstat(dir); err == nil {
		return fmt.Errorf("fatal: '%s' already exists", dir)
	}
	_, err := r.git("", "worktree", "add", "-q", "-b", branch, dir, base)
	return err
}

// WorktreeHooks: see sio.VersionControl. It turns on the per-worktree settings of the repository
// (extensions.worktreeConfig) and sets core.hooksPath in the worktree's own settings. No hooks is the null
// device: an empty core.hooksPath would make Git look for hooks in the worktree's top folder.
func (r *Real) WorktreeHooks(dir, hooks string) error {
	if _, err := r.git("", "config", "extensions.worktreeConfig", "true"); err != nil {
		return err
	}
	if hooks == "" {
		hooks = os.DevNull
	}
	_, err := (&Real{Dir: dir, Env: r.Env}).git("", "config", "--worktree", "core.hooksPath", hooks)
	return err
}

// RemoveWorktree: see sio.VersionControl.
func (r *Real) RemoveWorktree(dir string) error {
	_, err := r.git("", "worktree", "remove", "--force", "--force", dir)
	return err
}

// worktree is a working tree of the fake: its branch and its own hook setting.
type worktree struct {
	branch string
	hooks  string
	set    bool
}

func clean(dir string) string { return filepath.Clean(dir) }

// AddWorktree: see sio.VersionControl.
func (f *Fake) AddWorktree(dir, branch, base string) error {
	if !f.repo {
		return ErrNoRepo
	}
	dir = clean(dir)
	if _, ok := f.worktrees[dir]; ok || f.occupied[dir] {
		return fmt.Errorf("fatal: '%s' already exists", dir)
	}
	if _, ok := f.refs[branch]; ok || branch == "" || branch == "HEAD" || strings.ContainsAny(branch, " ~^:") {
		return fmt.Errorf("fatal: a branch named '%s' already exists", branch)
	}
	id, err := f.resolve(base)
	if err != nil {
		return err
	}
	if f.worktrees == nil {
		f.worktrees = map[string]*worktree{}
	}
	f.refs[branch] = id
	f.worktrees[dir] = &worktree{branch: branch}
	return nil
}

// WorktreeHooks: see sio.VersionControl.
func (f *Fake) WorktreeHooks(dir, hooks string) error {
	w, ok := f.worktrees[clean(dir)]
	if !ok {
		return fmt.Errorf("fatal: '%s' is not a working tree", dir)
	}
	w.hooks, w.set = hooks, true
	return nil
}

// RemoveWorktree: see sio.VersionControl.
func (f *Fake) RemoveWorktree(dir string) error {
	if _, ok := f.worktrees[clean(dir)]; !ok {
		return fmt.Errorf("fatal: '%s' is not a working tree", dir)
	}
	delete(f.worktrees, clean(dir))
	return nil
}

// Worktree gives the branch and the hook setting of the working tree in dir; set is false while WorktreeHooks
// was not called. For the test that reads the world.
func (f *Fake) Worktree(dir string) (branch, hooks string, set, ok bool) {
	w, ok := f.worktrees[clean(dir)]
	if !ok {
		return "", "", false, false
	}
	return w.branch, w.hooks, w.set, true
}

// Occupy makes the folder dir one that is there already, as a folder another program made.
func (f *Fake) Occupy(dir string) {
	if f.occupied == nil {
		f.occupied = map[string]bool{}
	}
	f.occupied[clean(dir)] = true
}

// inWorktree says whether a working tree is on the branch.
func (f *Fake) inWorktree(branch string) bool {
	for _, w := range f.worktrees {
		if w.branch == branch {
			return true
		}
	}
	return false
}

// WorktreeHooksPath: see sio.VersionControl. Git run in the tree's folder reads every scope in order; --default
// gives "" for none instead of exit 1.
func (r *Real) WorktreeHooksPath(dir string) (string, error) {
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return "", fmt.Errorf("fatal: '%s' is not a working tree", dir)
	}
	out, err := (&Real{Dir: dir, Env: r.Env}).git("", "config", "--get", "--default", "", "core.hooksPath")
	return strings.TrimSpace(out), err
}

// WorktreeHooksPath: see sio.VersionControl. The fake's repository settings (SetConfig) stand for every scope
// below the tree's own.
func (f *Fake) WorktreeHooksPath(dir string) (string, error) {
	w, ok := f.worktrees[clean(dir)]
	switch {
	case !ok:
		return "", fmt.Errorf("fatal: '%s' is not a working tree", dir)
	case w.set && w.hooks == "":
		return os.DevNull, nil
	case w.set:
		return w.hooks, nil
	}
	return f.config["core.hooksPath"], nil
}

// MergeInto: see sio.VersionControl. git merge-tree computes the merged tree with no checkout; commit-tree and
// update-ref (with the old id) make the merge commit and move into.
func (r *Real) MergeInto(branch, into, message string, trailers sio.Trailers) (string, []string, error) {
	wt, err := r.git("", "worktree", "list", "--porcelain")
	if err != nil {
		return "", nil, err
	}
	for _, l := range strings.Split(wt, "\n") {
		if strings.TrimSpace(l) == "branch refs/heads/"+into {
			return "", nil, fmt.Errorf("fatal: %s is checked out", into)
		}
	}
	t, err := r.git("", "rev-parse", "--verify", "-q", branch+"^{commit}")
	if err != nil {
		return "", nil, fmt.Errorf("merge: %s - not something we can merge", branch)
	}
	theirs := strings.TrimSpace(t)
	o, err := r.git("", "rev-parse", "--verify", "-q", "refs/heads/"+into)
	if err != nil { // a missing into starts at the tip of branch
		if _, err := r.git("", "update-ref", "refs/heads/"+into, theirs, ""); err != nil {
			return "", nil, err
		}
		return theirs, nil, nil
	}
	ours := strings.TrimSpace(o)
	if _, err := r.git("", "merge-base", "--is-ancestor", theirs, ours); err == nil {
		return ours, nil, nil // into holds branch already
	}
	out, err := r.git("", "merge-tree", "--write-tree", "--name-only", "-z", "--no-messages", ours, theirs)
	parts := names(out)
	if err != nil {
		if len(parts) > 1 { // exit 1: the tree, then the conflicting paths
			return "", parts[1:], nil
		}
		return "", nil, err
	}
	if len(parts) != 1 {
		return "", nil, fmt.Errorf("git merge-tree gave %q", out)
	}
	c, err := r.git(Message(message, trailers), "commit-tree", strings.TrimSpace(parts[0]), "-p", ours, "-p", theirs, "-F", "-")
	if err != nil {
		return "", nil, err
	}
	id := strings.TrimSpace(c)
	if _, err := r.git("", "update-ref", "refs/heads/"+into, id, ours); err != nil {
		return "", nil, err
	}
	return id, nil, nil
}

// MergeInto: see sio.VersionControl. The merge of Merge, on the trees of the two commits, with HEAD kept.
func (f *Fake) MergeInto(branch, into, message string, trailers sio.Trailers) (string, []string, error) {
	if !f.repo {
		return "", nil, ErrNoRepo
	}
	if into == f.head || f.inWorktree(into) {
		return "", nil, fmt.Errorf("fatal: %s is checked out", into)
	}
	theirs, err := f.resolve(branch)
	if err != nil {
		return "", nil, fmt.Errorf("merge: %s - not something we can merge", branch)
	}
	ours, ok := f.refs[into]
	if !ok {
		f.refs[into] = theirs
		return theirs, nil, nil
	}
	a, b := f.ancestors(ours), f.ancestors(theirs)
	if a[theirs] {
		return ours, nil, nil
	}
	base := ""
	for c := range a {
		if b[c] && (base == "" || f.commits[c].n > f.commits[base].n) {
			base = c
		}
	}
	o, t, bt := f.treeOf(ours), f.treeOf(theirs), f.treeOf(base)
	tree := maps.Clone(o)
	var conflicts []string
	for _, p := range diff(bt, t) {
		x, inO := o[p]
		y, inT := t[p]
		z, inB := bt[p]
		switch {
		case inO == inB && bytes.Equal(x, z):
			if inT {
				tree[p] = y
			} else {
				delete(tree, p)
			}
		case inO != inT || !bytes.Equal(x, y):
			conflicts = append(conflicts, p)
		}
	}
	if len(conflicts) > 0 {
		return "", conflicts, nil
	}
	head, had := f.refs[f.head]
	id := f.add([]string{ours, theirs}, Message(message, trailers), tree, nil)
	if had {
		f.refs[f.head] = head
	} else {
		delete(f.refs, f.head)
	}
	f.refs[into] = id
	return id, nil, nil
}
