package vcs

import "strings"

// SameContent: see sio.VersionControl. On a conflict git gives a tree too, and exit code 1: that tree says nothing.
func (r *Real) SameContent(base, branch string) (bool, error) {
	want, _, _, err := r.ask("info", base+"^{tree}")
	if err != nil { // none, or a process that is late: git says which
		want, err = r.git("", "rev-parse", "--verify", "-q", base+"^{tree}")
	}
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
