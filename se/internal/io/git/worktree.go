package git

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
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
