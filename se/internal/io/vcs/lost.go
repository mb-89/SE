package vcs

import (
	"slices"

	sio "se/internal/io"
)

// Lost: see sio.VersionControl. Nothing of it is kept: the branches of the remote move. origin/HEAD is another name of a branch, and
// holds nothing by itself.
func (r *Real) Lost(remote, id string, gone []string) ([]sio.Commit, error) {
	if _, err := r.Tip(id); err != nil {
		return nil, err
	}
	_, known, err := r.pushAddresses(remote)
	if err != nil {
		return nil, err
	}
	args := []string{"log", "--format=%x1e" + format, "-z", "--not"}
	for _, n := range known {
		for _, b := range append(slices.Clone(gone), "HEAD") {
			args = append(args, "--exclude=refs/remotes/"+n+"/"+b)
		}
		args = append(args, "--glob=refs/remotes/"+n+"/*")
	}
	out, err := r.git("", append(args, "--not", "--end-of-options", id, "--")...)
	if err != nil {
		return nil, err
	}
	return commitsIn(out)
}

// Lost: see sio.VersionControl.
func (f *Fake) Lost(remote, id string, gone []string) (cs []sio.Commit, err error) {
	if _, err := f.Head(id); err != nil {
		return nil, err
	}
	there, err := f.thereOf(remote, append(slices.Clone(gone), "HEAD")...)
	if err != nil {
		return nil, err
	}
	defer f.lock()()
	for _, c := range slices.Backward(f.sorted(f.ancestors(id))) {
		if !there[c] {
			cs = append(cs, f.graph.commits[c].out())
		}
	}
	return cs, nil
}
