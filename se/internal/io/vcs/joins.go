package vcs

import (
	"slices"
	"strings"

	sio "se/internal/io"
)

// Joins: see sio.VersionControl. One git log, and one git merge-base for each join.
func (r *Real) Joins(ref string) ([]sio.Join, error) {
	out, err := r.git("", "log", "--merges", "--format=%x1e%H%x1f%P%x1f%B", ref, "--")
	if err != nil {
		return nil, noCommit(ref, err)
	}
	var js []sio.Join
	for _, rec := range strings.Split(out, "\x1e")[1:] {
		f := strings.SplitN(rec, "\x1f", 3)
		j := sio.Join{ID: f[0], Parents: strings.Fields(f[1]), Message: strings.TrimSpace(f[2])}
		// git ends with an error where there is no common commit, as in a shallow clone
		if bases, err := r.git("", append([]string{"merge-base", "--all"}, j.Parents...)...); err == nil {
			j.Bases = strings.Fields(bases)
		}
		js = append(js, j)
	}
	return js, nil
}

// Joins: see sio.VersionControl.
func (f *Fake) Joins(ref string) ([]sio.Join, error) {
	cs, err := f.Log(ref)
	if err != nil {
		return nil, err
	}
	defer f.lock()()
	var js []sio.Join
	for _, c := range cs {
		ps := f.parents(c.ID)
		if len(ps) < 2 {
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
		js = append(js, sio.Join{ID: c.ID, Message: strings.TrimSpace(c.Message), Parents: slices.Clone(ps), Bases: bases})
	}
	return js, nil
}
