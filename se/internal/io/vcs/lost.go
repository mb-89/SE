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
func (f *Fake) Lost(remote, id string, gone []string) ([]sio.Commit, error) {
	if _, err := f.Head(id); err != nil {
		return nil, err
	}
	address, isRemote := f.RemoteURL(remote)
	if !isRemote {
		address = remote
	}
	rs, err := f.Remotes()
	if err != nil {
		return nil, err
	}
	defer f.lock()()
	ids := f.ancestors(id)
	for _, r := range rs {
		if r.URL != address {
			continue
		}
		for b, tip := range f.under("refs/remotes/" + r.Name + "/") {
			if b == "HEAD" || slices.Contains(gone, b) {
				continue
			}
			for c := range f.ancestors(tip) {
				delete(ids, c)
			}
		}
	}
	var out []sio.Commit
	for _, c := range slices.Backward(f.sorted(ids)) {
		n := f.graph.commits[c].out()
		n.Files = nil
		out = append(out, n)
	}
	return out, nil
}
