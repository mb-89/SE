package vcs

import "strings"

// SameContent: see sio.VersionControl. On a conflict git gives a tree too, and exit code 1: that tree says nothing.
func (r *Real) SameContent(base, branch string) (bool, error) {
	id, err := r.id(base)
	if err != nil {
		return false, err
	}
	want, err := r.treeID(id)
	if err != nil {
		return false, err
	}
	out, err := r.git("", "merge-tree", "--write-tree", "--name-only", "-z", "--no-messages", base, branch)
	parts := names(out)
	if err != nil && len(parts) > 1 { // exit 1: the tree, then the conflicting paths
		return false, nil
	}
	return err == nil && len(parts) == 1 && strings.TrimSpace(parts[0]) == want, err
}
