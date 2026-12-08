package git

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"maps"
	"path"
	"slices"
	"sort"
	"strings"

	sio "se/internal/io"
	"se/internal/io/files"
)

type commit struct {
	id      string
	parents []string
	n       int // commit order: Log is newest first
	message string
	tree    map[string][]byte
	files   []string
}

// Bare is a bare repository in memory: the far side of a remote.
type Bare struct {
	Refs    map[string]string
	refused bool
	reason  string
}

// Refuse makes every push to this remote fail, as a pre-receive hook that prints the reason and exits 1 does.
// The reason may be empty.
func (b *Bare) Refuse(reason string) { b.refused, b.reason = true, reason }

// Fake is git in memory. Its working tree is a files fake; a commit takes a copy of it. Init, CommitAll,
// CheckoutNew, InitBare and AddRemote are for the test that builds the world. A merge works on whole files: a file
// both sides changed is a conflict, where git may merge the lines.
type Fake struct {
	Tree    *files.Fake
	repo    bool
	head    string // the current branch, or "HEAD" when detached: the ref "HEAD" then holds the commit
	refs    map[string]string
	commits map[string]*commit
	remotes map[string]string // name -> url
	bares   map[string]*Bare  // url -> bare repository
	n       int
}

// NewFake is a folder that is not yet a repository.
func NewFake(tree *files.Fake) *Fake {
	return &Fake{Tree: tree, refs: map[string]string{}, commits: map[string]*commit{}, remotes: map[string]string{}, bares: map[string]*Bare{}}
}

// Init makes the folder a repository on the branch, with no commit yet.
func (f *Fake) Init(branch string) { f.repo, f.head = true, branch }

// InitBare makes a bare repository at url, for AddRemote.
func (f *Fake) InitBare(url string) *Bare {
	b := &Bare{Refs: map[string]string{}}
	f.bares[path.Clean(url)] = b
	return b
}

// Bare answers the bare repository at url, or nil.
func (f *Fake) Bare(url string) *Bare { return f.bares[path.Clean(url)] }

// AddRemote names a remote. The url need not hold a repository; a push then fails as git's does.
func (f *Fake) AddRemote(name, url string) error {
	if !f.repo {
		return ErrNoRepo
	}
	if _, ok := f.remotes[name]; ok {
		return fmt.Errorf("error: remote %s already exists.", name)
	}
	f.remotes[name] = url
	return nil
}

func (f *Fake) resolve(ref string) (string, error) {
	if !f.repo {
		return "", ErrNoRepo
	}
	if ref == "" || ref == "HEAD" {
		ref = f.head
	}
	if id, ok := f.refs[ref]; ok {
		return id, nil
	}
	if _, ok := f.commits[ref]; ok {
		return ref, nil
	}
	if ref == f.head {
		return "", fmt.Errorf("fatal: your current branch '%s' does not have any commits yet", ref)
	}
	return "", fmt.Errorf("fatal: bad revision '%s'", ref)
}

func (f *Fake) treeOf(id string) map[string][]byte {
	if c, ok := f.commits[id]; ok {
		return c.tree
	}
	return map[string][]byte{}
}

func diff(a, b map[string][]byte) []string {
	var out []string
	for p, x := range b {
		if y, ok := a[p]; !ok || !bytes.Equal(x, y) {
			out = append(out, p)
		}
	}
	for p := range a {
		if _, ok := b[p]; !ok {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

// CommitAll commits the whole working tree with the message as given ("git add -A; git commit"), local paths
// included: the test that builds the world commits as git does with no .gitignore.
func (f *Fake) CommitAll(message string, allowEmpty bool) (string, error) {
	return f.commit(message, f.Tree.Snapshot(), allowEmpty)
}

// commit commits tree on HEAD.
func (f *Fake) commit(message string, tree map[string][]byte, allowEmpty bool) (string, error) {
	if !f.repo {
		return "", ErrNoRepo
	}
	parent := f.refs[f.head]
	changed := diff(f.treeOf(parent), tree)
	if len(changed) == 0 && !allowEmpty {
		return "", fmt.Errorf("nothing to commit, working tree clean")
	}
	var parents []string
	if parent != "" {
		parents = []string{parent}
	}
	return f.add(parents, message, tree, changed), nil
}

// add makes a commit and moves HEAD to it.
func (f *Fake) add(parents []string, message string, tree map[string][]byte, changed []string) string {
	f.n++
	h := sha1.Sum([]byte(fmt.Sprintf("%v\x00%s\x00%d", parents, message, f.n)))
	id := hex.EncodeToString(h[:])
	f.commits[id] = &commit{id: id, parents: parents, n: f.n, message: strings.TrimSpace(message), tree: tree, files: changed}
	f.refs[f.head] = id
	return id
}

// ancestors are id and every commit it descends from.
func (f *Fake) ancestors(id string) map[string]bool {
	seen := map[string]bool{}
	todo := []string{id}
	for len(todo) > 0 {
		c := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if c != "" && !seen[c] {
			seen[c] = true
			todo = append(todo, f.commits[c].parents...)
		}
	}
	return seen
}

func (f *Fake) Commit(message string, trailers map[string]string) (string, error) {
	if !f.repo {
		return "", ErrNoRepo
	}
	tree, head := f.Tree.Snapshot(), f.treeOf(f.refs[f.head])
	for p := range tree {
		if files.IsLocal(p) {
			delete(tree, p)
		}
	}
	for p, b := range head {
		if files.IsLocal(p) {
			tree[p] = b
		}
	}
	return f.commit(Message(message, trailers), tree, false)
}

// lastTrailers reads the trailers of a message: its last paragraph, if every line is "Key: value".
func lastTrailers(msg string) map[string]string {
	paras := strings.Split(msg, "\n\n")
	if len(paras) < 2 {
		return map[string]string{}
	}
	last := strings.TrimSpace(paras[len(paras)-1])
	for _, l := range strings.Split(last, "\n") {
		k, _, ok := strings.Cut(l, ": ")
		if !ok || k == "" || strings.ContainsAny(k, " \t") {
			return map[string]string{}
		}
	}
	return trailers(last)
}

func (f *Fake) Log(ref string) ([]sio.Commit, error) {
	id, err := f.resolve(ref)
	if err != nil {
		return nil, err
	}
	var cs []*commit
	for a := range f.ancestors(id) {
		cs = append(cs, f.commits[a])
	}
	sort.Slice(cs, func(i, j int) bool { return cs[i].n > cs[j].n })
	out := make([]sio.Commit, len(cs))
	for i, c := range cs {
		out[i] = sio.Commit{ID: c.id, Message: c.message, Trailers: lastTrailers(c.message), Files: append([]string(nil), c.files...)}
	}
	return out, nil
}

func (f *Fake) Changed(base string) ([]string, error) {
	id, err := f.resolve(base)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(diff(f.treeOf(id), f.Tree.Snapshot()), files.IsLocal), nil
}

// Untracked: with no commit on HEAD, every file is untracked.
func (f *Fake) Untracked() ([]string, error) {
	if !f.repo {
		return nil, ErrNoRepo
	}
	head := f.treeOf(f.refs[f.head])
	var out []string
	for p := range f.Tree.Snapshot() {
		if _, ok := head[p]; !ok && !files.IsLocal(p) {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out, nil
}

func (f *Fake) Branch() (string, error) {
	if !f.repo {
		return "", ErrNoRepo
	}
	if f.head == "HEAD" {
		return "", fmt.Errorf("fatal: ref HEAD is not a symbolic ref")
	}
	return f.head, nil
}

// Checkout moves to a branch, or to a commit with no branch. The files of the old commit leave the working tree, the
// files of the new one come in; files no commit holds stay, as with git.
func (f *Fake) Checkout(ref string) error {
	if !f.repo {
		return ErrNoRepo
	}
	id, ok := f.refs[ref]
	if _, c := f.commits[ref]; c {
		id, ok = ref, true
	}
	if !ok || ref == "HEAD" {
		return fmt.Errorf("error: pathspec '%s' did not match any file(s) known to git", ref)
	}
	if err := f.move(f.treeOf(f.refs[f.head]), f.treeOf(id), "checkout"); err != nil {
		return err
	}
	delete(f.refs, "HEAD")
	f.head = ref
	if id == ref {
		f.head, f.refs["HEAD"] = "HEAD", id
	}
	return nil
}

// move changes the working tree from the commit tree old to new. A local change to a path the move changes stops
// it, as git does.
func (f *Fake) move(old, new map[string][]byte, by string) error {
	now := f.Tree.Snapshot()
	paths := diff(old, new)
	same := func(a, b map[string][]byte, p string) bool {
		x, inA := a[p]
		y, inB := b[p]
		return inA == inB && bytes.Equal(x, y)
	}
	for _, p := range paths {
		if !same(now, old, p) && !same(now, new, p) {
			return fmt.Errorf("error: your local changes to %s would be overwritten by %s", p, by)
		}
	}
	for _, p := range paths {
		if b, ok := new[p]; ok {
			_ = f.Tree.Seed(p, b)
		} else {
			f.Tree.Delete(p)
		}
	}
	return nil
}

// CheckoutNew makes a branch at the current commit and moves to it.
func (f *Fake) CheckoutNew(branch string) error {
	if !f.repo {
		return ErrNoRepo
	}
	if _, ok := f.refs[branch]; ok {
		return fmt.Errorf("fatal: a branch named '%s' already exists", branch)
	}
	if id, ok := f.refs[f.head]; ok {
		f.refs[branch] = id
	}
	f.head = branch
	return nil
}

func (f *Fake) WorktreeAdd(name string) (string, error) {
	id, err := f.resolve("HEAD")
	if err != nil {
		return "", err
	}
	if _, ok := f.refs[name]; ok {
		return "", fmt.Errorf("fatal: a branch named '%s' already exists", name)
	}
	f.refs[name] = id
	return path.Join(WorktreeDir, name), nil
}

func (f *Fake) Push(remote, ref string) error {
	id, err := f.resolve(ref)
	if err != nil {
		return err
	}
	url, ok := f.remotes[remote]
	if !ok {
		url = remote
	}
	b := f.Bare(url)
	if b == nil {
		return fmt.Errorf("fatal: '%s' does not appear to be a git repository\nfatal: Could not read from remote repository.\n\nPlease make sure you have the correct access rights\nand the repository exists.", url)
	}
	if b.refused {
		msg := ""
		if b.reason != "" {
			msg = "remote: " + b.reason + "\n"
		}
		return fmt.Errorf("%sTo %s\n ! [remote rejected] %s -> %s (pre-receive hook declined)\nerror: failed to push some refs to '%s'", msg, url, ref, ref, url)
	}
	b.Refs[ref] = id
	if ok {
		f.refs[remote+"/"+ref] = id
	}
	return nil
}

func (f *Fake) Remotes() ([]string, error) {
	if !f.repo {
		return nil, ErrNoRepo
	}
	names := make([]string, 0, len(f.remotes))
	for n := range f.remotes {
		names = append(names, n)
	}
	sort.Strings(names)
	return names, nil
}

func (f *Fake) Merge(ref, message string, trailers map[string]string) (string, []string, error) {
	ours, err := f.resolve("HEAD")
	if err != nil {
		return "", nil, err
	}
	theirs, err := f.resolve(ref)
	if err != nil {
		return "", nil, fmt.Errorf("merge: %s - not something we can merge", ref)
	}
	a, b := f.ancestors(ours), f.ancestors(theirs)
	if a[theirs] {
		return "", nil, fmt.Errorf("already up to date")
	}
	base := ""
	for c := range a {
		if b[c] && (base == "" || f.commits[c].n > f.commits[base].n) {
			base = c
		}
	}
	o, t, bt := f.treeOf(ours), f.treeOf(theirs), f.treeOf(base)
	tree := maps.Clone(o)
	var conflicts []string
	for _, p := range diff(bt, t) {
		x, inO := o[p]
		y, inT := t[p]
		z, inB := bt[p]
		switch {
		case inO == inB && bytes.Equal(x, z): // only theirs changed p
			if inT {
				tree[p] = y
			} else {
				delete(tree, p)
			}
		case inO != inT || !bytes.Equal(x, y):
			conflicts = append(conflicts, p)
		}
	}
	if len(conflicts) > 0 {
		return "", conflicts, nil
	}
	if err := f.move(o, tree, "merge"); err != nil {
		return "", nil, err
	}
	return f.add([]string{ours, theirs}, Message(message, trailers), tree, nil), nil, nil
}

func (f *Fake) FastForward(branch, id string) error {
	old, ok := f.refs[branch]
	switch {
	case !f.repo:
		return ErrNoRepo
	case !ok || branch == "HEAD":
		return fmt.Errorf("fatal: no branch %s", branch)
	case branch == f.head:
		return fmt.Errorf("fatal: %s is checked out", branch)
	case f.commits[id] == nil:
		return fmt.Errorf("fatal: bad revision '%s'", id)
	case !f.ancestors(id)[old]:
		return fmt.Errorf("not a fast-forward: %s is not an ancestor of %s", branch, id)
	}
	f.refs[branch] = id
	return nil
}
