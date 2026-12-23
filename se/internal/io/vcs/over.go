package vcs

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	sio "se/internal/io"
)

// MergeOver makes the merge of the branch work, which is checked out, onto the commit base, and checks it out on no branch.
// It does so where the merge has nothing to decide (settled), so its files are those of work, and no file moves. done is
// false where git merge must do it: base has changes of its own, something else is checked out, or git has a hook or a
// setting for a merge, or for a commit. Then nothing changed.
func (r *Real) MergeOver(base, work, message string, trailers sio.Trailers) (id string, done bool, err error) {
	tip, err := r.id(work)
	if head, herr := r.tip("HEAD"); err != nil || herr != nil || head != tip || base == tip || !isID(base) || r.asksOfAMerge() || !r.settled(base, tip) {
		return "", false, nil
	}
	tree, err := r.treeID(tip)
	if err != nil {
		return "", false, nil
	}
	out, err := r.git(Message(message, trailers)+"\n", "commit-tree", tree, "-p", base, "-p", tip, "-F", "-")
	if err != nil {
		return "", false, nil // git merge says why
	}
	id = strings.TrimSpace(out)
	return id, true, r.Checkout(id)
}

// settled says whether a merge of tip onto base takes each file from tip. That is so where git compares the two with a
// commit whose files are those of base: base itself when tip goes on from it, or the commit that base merged, when that
// merge changed nothing in it. A push makes such a merge, and the work goes on from before it. The commit must hold all
// that the two have in common: else git compares with another one too.
func (r *Real) settled(base, tip string) bool {
	set := func(id string) (map[string]bool, error) {
		os, err := r.whole(id)
		out := map[string]bool{}
		for _, o := range os {
			out[o.ID] = true
		}
		return out, err
	}
	of, err := set(tip)
	if err != nil || of[base] {
		return err == nil
	}
	b, err := r.object(base)
	on, serr := set(base)
	files, terr := r.treeID(base)
	if err != nil || serr != nil || terr != nil || on[tip] {
		return false
	}
	for _, p := range b.parents {
		if same, err := r.treeID(p); !of[p] || err != nil || same != files {
			continue
		}
		below, err := set(p)
		if err != nil {
			return false
		}
		if !slices.ContainsFunc(slices.Collect(maps.Keys(on)), func(id string) bool { return of[id] && !below[id] }) {
			return true
		}
	}
	return false
}

// treeID gives the ID of the files of the commit id.
func (r *Real) treeID(id string) (string, error) {
	_, typ, b, err := r.ask("contents", id)
	if err != nil {
		return "", err
	}
	tree, ok := strings.CutPrefix(string(b), "tree ")
	if tree, _, _ = strings.Cut(tree, "\n"); typ != "commit" || !ok || !isID(tree) {
		return "", errAsk
	}
	return tree, nil
}

// asksOfAMerge says whether the person or the repository has a hook or a setting that git merge heeds and MergeOver does not.
func (r *Real) asksOfAMerge() bool {
	h, herr := r.where()
	c, cerr := r.config()
	if herr != nil || cerr != nil {
		return true
	}
	for name := range c.values {
		if slices.Contains([]string{"commit.gpgsign", "merge.verifysignatures", "core.hookspath"}, name) ||
			strings.HasPrefix(name, "hook.") || strings.HasPrefix(name, "branch.") && strings.HasSuffix(name, ".mergeoptions") {
			return true
		}
	}
	es, err := os.ReadDir(filepath.Join(h.common, "hooks"))
	return err != nil && !os.IsNotExist(err) || slices.ContainsFunc(es, func(e os.DirEntry) bool { return !strings.HasSuffix(e.Name(), ".sample") })
}

// sameTree says whether two commits have the same files; false where Git's objects do not tell.
func (r *Real) sameTree(a, b string) bool {
	a, aerr := r.fixed(a)
	b, berr := r.fixed(b)
	if aerr != nil || berr != nil || !isID(a) || !isID(b) {
		return false
	}
	one, oerr := r.treeID(a)
	two, terr := r.treeID(b)
	return oerr == nil && terr == nil && one == two
}
