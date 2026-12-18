package vcs

import (
	"fmt"
	"os"
	"strings"

	sio "se/internal/io"
)

// AddWorktree: see sio.VersionControl. Git itself refuses only a folder that is not empty; the module refuses any
// folder that is there, before Git makes the branch.
func (r *Real) AddWorktree(dir, branch, base string) error {
	if _, err := os.Lstat(dir); err == nil {
		return fmt.Errorf("fatal: '%s' already exists", dir)
	}
	return r.run("", "worktree", "add", "-q", "-b", branch, dir, base)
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
	return (&Real{Dir: dir, Env: r.Env}).run("", "config", "--worktree", "core.hooksPath", hooks)
}

// RemoveWorktree: see sio.VersionControl.
func (r *Real) RemoveWorktree(dir string) error {
	return r.run("", "worktree", "remove", "--force", "--force", dir)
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
