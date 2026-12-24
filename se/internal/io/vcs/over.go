package vcs

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/io/files/wholefile"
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

// settled says whether a merge of tip onto base takes each file from tip: the one commit where the two meet has the files of base.
// That is base itself when tip goes on from it, or the commit that base merged, when that merge changed nothing in it. A push
// makes such a merge, and the work goes on from before it. Where they meet in more than one commit, git compares with each.
func (r *Real) settled(base, tip string) bool {
	at, err := r.bases(base, tip)
	return err == nil && len(at) == 1 && at[0] != tip && r.sameTree(at[0], base)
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
	dir := filepath.Join(h.common, "hooks")
	es, err := os.ReadDir(dir)
	return err != nil && !os.IsNotExist(err) || slices.ContainsFunc(es, func(e os.DirEntry) bool {
		if strings.HasSuffix(e.Name(), ".sample") {
			return false
		}
		text, err := wholefile.ReadWhole(filepath.Join(dir, e.Name()))
		return err != nil || !ours(string(text)) // SE's own let the Git of SE through
	})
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
