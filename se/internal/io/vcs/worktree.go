package vcs

import (
	"fmt"
	"strings"

	sio "se/internal/io"
)

// MergeInto: see vcport.VersionControl. git merge-tree computes the merged tree with no checkout; commit-tree and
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

// SameContent: see vcport.VersionControl. On a conflict git gives a tree too, and exit code 1: that tree says nothing.
func (r *Real) SameContent(base, branch string) (bool, error) {
	want, err := r.git("", "rev-parse", "--verify", "-q", base+"^{tree}")
	if err != nil {
		return false, err
	}
	out, err := r.git("", "merge-tree", "--write-tree", "--name-only", "-z", "--no-messages", base, branch)
	parts := names(out)
	if err != nil {
		if len(parts) > 1 { // exit 1: the tree, then the conflicting paths
			return false, nil
		}
		return false, err
	}
	return len(parts) == 1 && strings.TrimSpace(parts[0]) == strings.TrimSpace(want), nil
}
