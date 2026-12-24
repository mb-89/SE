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

// spot is where a definition stands: words is what a line with it holds.
type spot struct{ path, words string }

// Joins: see sio.VersionControl. Git shows what a hand changed against Git's own merge (--remerge-diff, Git 2.35), and only a definition
// on a line that the hand took out can be lost. Where the definitions of such a join stand, git grep says.
func (r *Real) Joins(from, to, remote string, names sio.Names) ([]sio.Join, error) {
	args := []string{"log", "--merges", "--remerge-diff", "-U0", "--no-color", "--no-ext-diff", "--no-textconv", "--format=%x1e%H%x1f%P%x1f%B%x1f", from + ".." + to}
	if remote != "" {
		args = append(args, "--not", "--remotes="+remote)
	}
	out, err := r.gitAt(nil, []string{"-c", "core.quotePath=false"}, "", append(args, "--")...)
	if err != nil {
		return nil, noCommit(from+".."+to, err)
	}
	cuts, err := r.cuts()
	if err != nil {
		return nil, err
	}
	var js []sio.Join
	for _, rec := range recordsOf(out) {
		f := strings.SplitN(rec, "\x1f", 4)
		if len(f) < 4 {
			return nil, errors.New("git log gave the commit " + f[0] + " with no message")
		}
		j, parents := sio.Join{ID: f[0], Message: strings.TrimSpace(f[2])}, strings.Fields(f[1])
		bases, err := r.bases(parents...)
		if err != nil {
			return nil, err
		}
		if len(cuts) > 0 {
			between, err := r.git("", append(append([]string{"rev-list"}, parents...), append([]string{"--not"}, bases...)...)...)
			if err != nil {
				return nil, err
			}
			j.Cut = slices.DeleteFunc(strings.Fields(between), func(id string) bool { return !cuts[id] })
		}
		if gone := takenOut(f[3], names); len(j.Cut) == 0 && len(gone) > 0 {
			j.Lost, err = lost(gone, []string{j.ID, to}, parents, bases, func(ref string, of map[string]spot) (map[string]spot, error) {
				return r.defined(ref, of, names)
			})
			if err != nil {
				return nil, err
			}
		}
		js = append(js, j)
	}
	return js, nil
}

// takenOut gives the definitions on the lines that the patch takes out.
func takenOut(patch string, names sio.Names) map[string]spot {
	out, p, head := map[string]spot{}, "", false
	for l := range strings.Lines(patch) {
		l = strings.TrimRight(l, "\r\n")
		switch {
		case strings.HasPrefix(l, "diff --git "):
			head = true
		case strings.HasPrefix(l, "@@"):
			head = false
		case head && strings.HasPrefix(l, "--- a/"):
			p = strings.TrimSuffix(l[len("--- a/"):], "\t")
		case !head && strings.HasPrefix(l, "-"):
			if n, words := names(p, l[1:]); n != "" {
				out[n] = spot{p, words}
			}
		}
	}
	return out
}

// lost gives those of the definitions gone that no commit of now has, and that one parent added or every parent had. in gives those of the
// definitions that a commit has.
func lost(gone map[string]spot, now, parents, bases []string, in func(string, map[string]spot) (map[string]spot, error)) (out []sio.Loss, err error) {
	left := maps.Clone(gone)
	for _, ref := range now {
		has, err := in(ref, left)
		if err != nil {
			return nil, err
		}
		maps.DeleteFunc(left, func(n string, _ spot) bool { _, ok := has[n]; return ok })
		if len(left) == 0 {
			return nil, nil
		}
	}
	had := map[string][]sio.Loss{}
	for _, p := range parents {
		has, err := in(p, left)
		if err != nil {
			return nil, err
		}
		for n, at := range has {
			had[n] = append(had[n], sio.Loss{Name: n, Path: at.path, Parent: p})
		}
	}
	before := map[string]spot{}
	for _, b := range bases {
		has, err := in(b, left)
		if err != nil {
			return nil, err
		}
		maps.Copy(before, has)
	}
	for _, n := range slices.Sorted(maps.Keys(had)) {
		if _, old := before[n]; !old || len(had[n]) == len(parents) { // else a parent took it away
			out = append(out, had[n][0])
		}
	}
	return out, nil
}

// defined gives those of the definitions of that the commit ref has.
func (r *Real) defined(ref string, of map[string]spot, names sio.Names) (map[string]spot, error) {
	words := map[string]bool{}
	for _, at := range of {
		words[at.words] = true
	}
	said, err := r.git(strings.Join(slices.Sorted(maps.Keys(words)), "\n")+"\n", "grep", "-z", "-I", "-F", "--no-color", "-f", "-", ref, "--")
	if err != nil && !saysNo(err) {
		return nil, err
	}
	out := map[string]spot{}
	for l := range strings.Lines(said) {
		at, text, _ := strings.Cut(strings.TrimRight(l, "\r\n"), "\x00")
		p := strings.TrimPrefix(at, ref+":")
		if n, w := names(p, text); n != "" {
			if _, ok := of[n]; ok {
				out[n] = spot{p, w}
			}
		}
	}
	return out, nil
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
	defer func() { _ = r.Close() }() // the kept process read once where the history was cut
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

// SolveJoin gives the join id the files of the commit as: the fake solves no conflict by hand.
func (f *Fake) SolveJoin(id, as string) { f.solved = map[string]string{id: as} }

// Joins: see sio.VersionControl. It looks at every definition of the parents.
func (f *Fake) Joins(from, to, remote string, names sio.Names) ([]sio.Join, error) {
	cs, err := f.Log(from + ".." + to)
	if err != nil {
		return nil, err
	}
	defer f.lock()()
	tip, err := f.resolve(to)
	if err != nil {
		return nil, err
	}
	in := func(id string, of map[string]spot) (map[string]spot, error) {
		if as := f.solved[id]; as != "" {
			id = as
		}
		out := map[string]spot{}
		for p, b := range f.treeOf(id) {
			for l := range strings.Lines(string(b)) {
				n, w := names(p, strings.TrimRight(l, "\r\n"))
				if _, ok := of[n]; n != "" && (ok || of == nil) {
					out[n] = spot{p, w}
				}
			}
		}
		return out, nil
	}
	there := map[string]bool{}
	for name, id := range f.refs {
		if remote != "" && strings.HasPrefix(name, "refs/remotes/"+remote+"/") {
			maps.Copy(there, f.ancestors(id))
		}
	}
	var js []sio.Join
	for _, c := range cs {
		ps := f.parents(c.ID)
		if len(ps) < 2 || there[c.ID] {
			continue
		}
		both := f.ancestors(ps[0])
		maps.DeleteFunc(both, func(id string, _ bool) bool { return !f.ancestors(ps[1])[id] })
		ids := f.sorted(both)
		bases := slices.DeleteFunc(slices.Clone(ids), func(id string) bool { // one that another of them holds is no base
			return slices.ContainsFunc(ids, func(o string) bool { return o != id && f.ancestors(o)[id] })
		})
		j := sio.Join{ID: c.ID, Message: strings.TrimSpace(c.Message)}
		if f.cut != "" && (f.ancestors(ps[0])[f.cut] || f.ancestors(ps[1])[f.cut]) &&
			!slices.ContainsFunc(bases, func(b string) bool { return f.ancestors(b)[f.cut] }) {
			j.Cut = []string{f.cut}
		} else {
			had := map[string]spot{}
			for _, p := range ps {
				has, _ := in(p, nil)
				maps.Copy(had, has)
			}
			j.Lost, _ = lost(had, []string{c.ID, tip}, ps, bases, in)
		}
		js = append(js, j)
	}
	return js, nil
}
