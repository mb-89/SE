package vcs

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	sio "se/internal/io"
)

// Joins: see sio.VersionControl. The walk answers it with no start of git.
func (r *Real) Joins(ref, remote string) ([]sio.Join, error) {
	if js, err := r.joinsOf(ref, remote); err == nil {
		return js, nil
	}
	return r.joinsAsked(ref, remote)
}

// joinsAsked is Joins by one git log, and one git merge-base for each join; in a shallow clone one git rev-list more.
func (r *Real) joinsAsked(ref, remote string) ([]sio.Join, error) {
	args := []string{"log", "--merges", "--format=%x1e%H%x1f%P%x1f%B", ref}
	if remote != "" {
		args = append(args, "--not", "--remotes="+remote)
	}
	out, err := r.git("", append(args, "--")...)
	if err != nil {
		return nil, noCommit(ref, err)
	}
	cuts, err := r.cuts()
	if err != nil {
		return nil, err
	}
	var js []sio.Join
	for _, rec := range strings.Split(out, "\x1e")[1:] {
		f := strings.SplitN(rec, "\x1f", 3)
		j := sio.Join{ID: f[0], Parents: strings.Fields(f[1]), Message: strings.TrimSpace(f[2])}
		// git ends with an error where there is no common commit
		if bases, err := r.git("", append([]string{"merge-base", "--all"}, j.Parents...)...); err == nil {
			j.Bases = strings.Fields(bases)
		}
		if len(cuts) > 0 {
			between, err := r.git("", append(append([]string{"rev-list"}, j.Parents...), append([]string{"--not"}, j.Bases...)...)...)
			if err != nil {
				return nil, err
			}
			for _, id := range strings.Fields(between) {
				if cuts[id] {
					j.Cut = append(j.Cut, id)
				}
			}
		}
		js = append(js, j)
	}
	return js, nil
}

// cuts gives the commits at which a shallow clone cuts the history; none for a whole repository.
func (r *Real) cuts() (map[string]bool, error) {
	h, err := r.where()
	if err != nil {
		return nil, err
	}
	b, err := r.read(filepath.Join(h.common, "shallow"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	out := map[string]bool{}
	for _, id := range strings.Fields(string(b)) {
		out[id] = true
	}
	return out, err
}

// Deepen: see sio.VersionControl. The remote has each of these commits, for this clone got them from it.
func (r *Real) Deepen(remote string, by int, cut []string) error {
	return r.run("", append([]string{"fetch", "-q", "--no-tags", "--deepen=" + strconv.Itoa(by), remote}, cut...)...)
}

// Deepen: see sio.VersionControl. The fake brings the whole history.
func (f *Fake) Deepen(remote string, _ int, cut []string) error {
	defer f.lock()()
	if _, ok := f.remotes[remote]; !ok {
		return errors.New("fatal: '" + remote + "' does not appear to be a git repository")
	}
	if slices.Contains(cut, f.cut) {
		f.cut = ""
	}
	return nil
}

// Joins: see sio.VersionControl.
func (f *Fake) Joins(ref, remote string) ([]sio.Join, error) {
	cs, err := f.Log(ref)
	if err != nil {
		return nil, err
	}
	defer f.lock()()
	there := map[string]bool{}
	for name, tip := range f.refs {
		if remote != "" && strings.HasPrefix(name, "refs/remotes/"+remote+"/") {
			maps.Copy(there, f.ancestors(tip))
		}
	}
	var js []sio.Join
	for _, c := range cs {
		ps := f.parents(c.ID)
		if len(ps) < 2 || there[c.ID] {
			continue
		}
		both := f.ancestors(ps[0])
		for id := range both {
			if !f.ancestors(ps[1])[id] {
				delete(both, id)
			}
		}
		ids := f.sorted(both)
		bases := slices.DeleteFunc(slices.Clone(ids), func(id string) bool { // one that another of them holds is no base
			return slices.ContainsFunc(ids, func(o string) bool { return o != id && f.ancestors(o)[id] })
		})
		j := sio.Join{ID: c.ID, Message: strings.TrimSpace(c.Message), Parents: slices.Clone(ps), Bases: bases}
		if all := f.ancestors(ps[0]); f.cut != "" && (all[f.cut] || f.ancestors(ps[1])[f.cut]) &&
			!slices.ContainsFunc(bases, func(b string) bool { return f.ancestors(b)[f.cut] }) {
			j.Cut = []string{f.cut}
		}
		js = append(js, j)
	}
	return js, nil
}

// RemoteTips: see sio.VersionControl.
func (r *Real) RemoteTips(remote string) (map[string]string, error) {
	at := "refs/remotes/" + remote + "/"
	out, err := r.git("", "for-each-ref", "--format=%(objectname) %(refname)", at)
	if err != nil {
		return nil, err
	}
	tips := map[string]string{}
	for _, l := range lines(out) {
		id, ref, _ := strings.Cut(l, " ")
		if name := strings.TrimPrefix(ref, at); name != "HEAD" {
			tips[name] = id
		}
	}
	return tips, nil
}

// RemoteTips: see sio.VersionControl.
func (f *Fake) RemoteTips(remote string) (map[string]string, error) {
	defer f.lock()()
	if !f.repo {
		return nil, ErrNoRepo
	}
	tips := map[string]string{}
	for ref, id := range f.refs {
		if name, ok := strings.CutPrefix(ref, "refs/remotes/"+remote+"/"); ok && name != "HEAD" {
			tips[name] = id
		}
	}
	return tips, nil
}
