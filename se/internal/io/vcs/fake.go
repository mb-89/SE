package vcs

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"sort"
	"strings"
	"time"

	sio "se/internal/io"
	"se/internal/io/files"
)

type commit struct {
	id      string
	parents []string
	n       int // commit order: Log is newest first
	date    time.Time
	message string
	tree    map[string][]byte
	files   []string
}

// FakeAuthor is the author of every commit of the fake.
const FakeAuthor = "SE Fake <fake@example.invalid>"

// Bare is a bare repository in memory: the far side of a remote.
type Bare struct {
	Refs    map[string]string  // branch -> commit
	Tags    map[string]string  // tag -> commit: a pushed tag (git push <remote> <tag>)
	commits map[string]*commit // the commits pushed to it, so that a clone or a fetch on another machine has them
	refused bool
	reason  string
}

// Refuse makes every push to this remote fail, as a pre-receive hook that prints the reason and exits 1 does.
// The reason may be empty.
func (b *Bare) Refuse(reason string) { b.refused, b.reason = true, reason }

// Fake is git in memory. Its working tree is a files fake; a commit takes a copy of it. Init, CommitAll,
// CheckoutNew, InitBare, AddRemote, SetConfig and SetRemoteHEAD are for the test that builds the world. A merge
// works on whole files: a file both sides changed is a conflict, where git may merge the lines. A commit is dated
// by Clock, or with no Clock at 1 Jan 2026, 00:00 UTC.
type Fake struct {
	Tree  *files.Fake
	Clock sio.Clock
	// Global holds the writes to Git's global settings (SetIdentity); identity is the identity Git commits with.
	Global    map[string]string
	identity  *[2]string
	repo      bool
	head      string // the current branch, or "HEAD" when detached: the ref "HEAD" then holds the commit
	refs      map[string]string
	commits   map[string]*commit
	remotes   map[string]string   // name -> url
	bares     map[string]*Bare    // url -> bare repository
	config    map[string]string   // git config: init.defaultBranch, branch.<name>.remote
	heads     map[string]string   // remote -> the branch its HEAD names (origin/HEAD)
	tags      map[string]string   // tag name -> the commit it names
	stashes   []map[string][]byte // what each Stash put aside, by path; nil bytes: the file was deleted
	n         int
	worktrees map[string]*worktree // folder -> working tree (AddWorktree)
	occupied  map[string]bool      // folders that are there (Occupy)
	// Made holds the repositories New made, by folder, with the branch each starts on (a test reads it: the fake
	// keeps no .git folder).
	Made map[string]string
}

// NewFake is a folder that is not yet a repository.
func NewFake(tree *files.Fake) *Fake {
	return &Fake{Tree: tree, refs: map[string]string{}, commits: map[string]*commit{}, remotes: map[string]string{},
		bares: map[string]*Bare{}, config: map[string]string{}, heads: map[string]string{}, tags: map[string]string{},
		Global: map[string]string{}, identity: &[2]string{"SE Test", "test@example.invalid"}}
}

// NoIdentity makes the fake a Git with no identity, as on a host where Git was just installed (CR-13 #846). The
// fake starts with the identity of the real suite (SE Test): a test machine has one.
func (f *Fake) NoIdentity() { *f.identity = [2]string{} }

// Identity: see sio.Identity.
func (f *Fake) Identity() (string, string, error) { return f.identity[0], f.identity[1], nil }

// SetIdentity: see sio.Identity. The writes are in Global.
func (f *Fake) SetIdentity(name, email string) error {
	f.Global["user.name"], f.Global["user.email"] = name, email
	*f.identity = [2]string{name, email}
	return nil
}

// SetConfig sets a git config key of the repository.
func (f *Fake) SetConfig(key, value string) { f.config[key] = value }

// SetRemoteHEAD sets the branch the HEAD of a remote names, as a clone or `git remote set-head` does.
func (f *Fake) SetRemoteHEAD(remote, branch string) { f.heads[remote] = branch }

// Init makes the folder a repository on the branch, with no commit yet.
func (f *Fake) Init(branch string) { f.repo, f.head = true, branch }

// InitBare makes a bare repository at url, for AddRemote.
func (f *Fake) InitBare(url string) *Bare {
	b := &Bare{Refs: map[string]string{}, Tags: map[string]string{}, commits: map[string]*commit{}}
	f.bares[path.Clean(url)] = b
	return b
}

// RemoteURL gives the url of a remote, as `git remote get-url` does.
func (f *Fake) RemoteURL(name string) (string, bool) {
	u, ok := f.remotes[name]
	return u, ok
}

// Refs gives every ref by its full name with the commit it names, as `git for-each-ref` does with tags peeled:
// refs/heads/<branch>, refs/remotes/<remote>/<branch> (what a push leaves), refs/tags/<tag>. A detached HEAD is
// no ref. For the test that reads the world.
func (f *Fake) Refs() map[string]string {
	out := map[string]string{}
	for k, id := range f.refs {
		if k == "HEAD" {
			continue
		}
		if r, _, ok := strings.Cut(k, "/"); ok {
			if _, remote := f.remotes[r]; remote {
				out["refs/remotes/"+k] = id
				continue
			}
		}
		out["refs/heads/"+k] = id
	}
	for k, id := range f.tags {
		out["refs/tags/"+k] = id
	}
	return out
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
	// A full ref name, as git takes it: refs/heads/<branch>, refs/remotes/<remote>/<branch>, refs/tags/<tag>.
	if t, ok := strings.CutPrefix(ref, "refs/tags/"); ok {
		ref = t
		if id, ok := f.tags[t]; ok {
			return id, nil
		}
	} else if b, ok := strings.CutPrefix(ref, "refs/heads/"); ok {
		ref = b
	} else if b, ok := strings.CutPrefix(ref, "refs/remotes/"); ok {
		ref = b
	}
	if id, ok := f.refs[ref]; ok {
		return id, nil
	}
	if id, ok := f.tags[ref]; ok {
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
	date := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if f.Clock != nil {
		date = f.Clock.Now()
	}
	f.commits[id] = &commit{id: id, parents: parents, n: f.n, date: date, message: strings.TrimSpace(message), tree: tree, files: changed}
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

// Commit commits the named paths of the working tree on HEAD's tree: a path (a file or a folder) takes its files
// as the working tree has them, and drops the ones the working tree no longer has.
func (f *Fake) Commit(message string, trailers sio.Trailers, paths []string) (string, error) {
	if !f.repo {
		return "", ErrNoRepo
	}
	now := f.Tree.Snapshot()
	tree := maps.Clone(f.treeOf(f.refs[f.head]))
	in := func(p string) bool {
		return !f.Tree.IsLocal(p) && slices.ContainsFunc(paths, func(n string) bool {
			n = strings.TrimSuffix(path.Clean(n), "/")
			return n == "." || p == n || strings.HasPrefix(p, n+"/")
		})
	}
	for p := range tree {
		if _, ok := now[p]; !ok && in(p) {
			delete(tree, p)
		}
	}
	for p, b := range now {
		if in(p) {
			tree[p] = b
		}
	}
	return f.commit(Message(message, trailers), tree, false)
}

func (f *Fake) CommitEmpty(message string, trailers sio.Trailers) (string, error) {
	if !f.repo {
		return "", ErrNoRepo
	}
	return f.commit(Message(message, trailers), maps.Clone(f.treeOf(f.refs[f.head])), true)
}

// lastTrailers reads the trailers of a message: its last paragraph, if every line is "Key: value".
func lastTrailers(msg string) sio.Trailers {
	paras := strings.Split(msg, "\n\n")
	if len(paras) < 2 {
		return nil
	}
	last := strings.TrimSpace(paras[len(paras)-1])
	for _, l := range strings.Split(last, "\n") {
		k, _, ok := strings.Cut(l, ": ")
		if !ok || k == "" || strings.ContainsAny(k, " \t") {
			return nil
		}
	}
	return trailers(last)
}

// Head gives the newest commit of ref, with no files (VC1.5).
func (f *Fake) Head(ref string) (sio.Commit, error) {
	if ref == "" {
		ref = "HEAD"
	}
	id, err := f.resolve(ref)
	if err != nil {
		return sio.Commit{}, fmt.Errorf("%s: %w", ref, sio.ErrNotFound)
	}
	c, ok := f.commits[id]
	if !ok {
		return sio.Commit{}, fmt.Errorf("%s: %w", ref, sio.ErrNotFound)
	}
	return c.out(), nil
}

// out is the commit as the port gives it, with no files.
func (c *commit) out() sio.Commit {
	return sio.Commit{ID: c.id, Date: c.date, Author: FakeAuthor, Message: c.message, Trailers: lastTrailers(c.message)}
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
		out[i] = c.out()
		out[i].Files = slices.Clone(c.files)
	}
	return out, nil
}

func (f *Fake) Show(ref, p string) ([]byte, error) {
	id, err := f.resolve(ref)
	if err != nil {
		if !f.repo {
			return nil, err
		}
		return nil, sio.ErrNotFound
	}
	b, ok := f.treeOf(id)[path.Clean(p)]
	if !ok {
		return nil, sio.ErrNotFound
	}
	return append([]byte(nil), b...), nil
}

func (f *Fake) Files(ref string) ([]string, error) {
	id, err := f.resolve(ref)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(slices.Sorted(maps.Keys(f.treeOf(id))), f.Tree.IsLocal), nil
}

func (f *Fake) Tags() ([]sio.Tag, error) {
	if !f.repo {
		return nil, ErrNoRepo
	}
	return tagList(f.tags, nil), nil
}

// Tag keeps the tag's commit; the fake keeps no message.
func (f *Fake) Tag(name, _ string) error {
	id, err := f.resolve("HEAD")
	if err != nil {
		return err
	}
	if _, ok := f.tags[name]; ok {
		return fmt.Errorf("fatal: tag '%s' already exists", name)
	}
	f.tags[name] = id
	return nil
}

func (f *Fake) Changed(base string) ([]string, error) {
	id, err := f.resolve(base)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(diff(f.treeOf(id), f.Tree.Snapshot()), f.Tree.IsLocal), nil
}

// Untracked: with no commit on HEAD, every file is untracked.
func (f *Fake) Untracked() ([]string, error) {
	if !f.repo {
		return nil, ErrNoRepo
	}
	head := f.treeOf(f.refs[f.head])
	var out []string
	for p := range f.Tree.Snapshot() {
		if _, ok := head[p]; !ok && !f.Tree.IsLocal(p) {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out, nil
}

// New: see sio.VersionControl. The new repository's working tree is the folder dir of this one's tree.
func (f *Fake) New(dir string) (sio.VersionControl, error) {
	if err := folder(dir); err != nil {
		return nil, err
	}
	t, err := f.Tree.At(dir)
	if err != nil {
		return nil, err
	}
	g := NewFake(t)
	g.Clock = f.Clock
	g.Global, g.identity = f.Global, f.identity // one machine: the global settings are shared
	branch := f.config["init.defaultBranch"]
	if branch == "" {
		branch = "main"
	}
	g.Init(branch)
	if f.Made == nil {
		f.Made = map[string]string{}
	}
	f.Made[dir] = branch
	return g, nil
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

// DefaultBranch: see sio.VersionControl.
func (f *Fake) DefaultBranch() (string, string, error) {
	if !f.repo {
		return "", "", ErrNoRepo
	}
	exists := func(b string) bool { _, ok := f.refs[b]; return b != "" && b != "HEAD" && ok }
	branch := f.heads["origin"]
	if branch == "" {
		for _, b := range []string{f.config["init.defaultBranch"], "main", "master"} {
			if exists(b) {
				branch = b
				break
			}
		}
	}
	if branch == "" {
		return "", "", errors.New("no default branch: no origin/HEAD, no init.defaultBranch, no main or master")
	}
	remote := f.config["branch."+branch+".remote"]
	if remote == "" && len(f.remotes) == 1 {
		for r := range f.remotes {
			remote = r
		}
	}
	return branch, remote, nil
}

// Stash: see sio.VersionControl. The fake has no index: staged and unstaged are one.
func (f *Fake) Stash() (bool, error) {
	if !f.repo {
		return false, ErrNoRepo
	}
	head := f.treeOf(f.refs[f.head])
	now := f.Tree.Snapshot()
	aside := map[string][]byte{}
	for _, p := range diff(head, now) {
		if _, tracked := head[p]; !tracked || f.Tree.IsLocal(p) {
			continue
		}
		aside[p] = now[p]
		_ = f.Tree.Seed(p, head[p])
	}
	if len(aside) == 0 {
		return false, nil
	}
	f.stashes = append(f.stashes, aside)
	return true, nil
}

// Unstash: see sio.VersionControl.
func (f *Fake) Unstash() error {
	if len(f.stashes) == 0 {
		return errors.New("No stash entries found.")
	}
	aside := f.stashes[len(f.stashes)-1]
	f.stashes = f.stashes[:len(f.stashes)-1]
	for p, b := range aside {
		if b == nil {
			f.Tree.Delete(p)
		} else {
			_ = f.Tree.Seed(p, b)
		}
	}
	return nil
}

func (f *Fake) Push(remote, ref string) error {
	id, err := f.resolve(ref)
	if err != nil {
		return err
	}
	b, err := f.far(remote)
	if err != nil {
		return err
	}
	url, ok := f.remotes[remote]
	if !ok {
		url = remote
	}
	if b.refused {
		msg := ""
		if b.reason != "" {
			msg = "remote: " + b.reason + "\n"
		}
		return fmt.Errorf("%sTo %s\n ! [remote rejected] %s -> %s (pre-receive hook declined)\nerror: failed to push some refs to '%s'", msg, url, ref, ref, url)
	}
	if t, isTag := strings.CutPrefix(ref, "refs/tags/"); isTag || (f.tags[ref] != "" && f.refs[ref] == "") {
		if !isTag {
			t = ref
		}
		b.Tags[t] = id // a tag goes to the remote's tags, not its branches
		return nil
	}
	if old := b.Refs[ref]; old != "" && !f.ancestors(id)[old] { // git refuses what is not a fast-forward (VC1.2)
		return fmt.Errorf("To %s\n ! [rejected]        %s -> %s (non-fast-forward)\nerror: failed to push some refs to '%s'", url, ref, ref, url)
	}
	b.Refs[ref] = id
	if b.commits == nil {
		b.commits = map[string]*commit{}
	}
	for a := range f.ancestors(id) {
		b.commits[a] = f.commits[a]
	}
	if ok {
		f.refs[remote+"/"+ref] = id
	}
	return nil
}

// far gives the bare repository of a remote, or git's error for a remote that leads to none.
func (f *Fake) far(remote string) (*Bare, error) {
	if !f.repo {
		return nil, ErrNoRepo
	}
	url, ok := f.remotes[remote]
	if !ok {
		url = remote
	}
	if b := f.Bare(url); b != nil {
		return b, nil
	}
	return nil, noRepoAt(url)
}

// Fetch: see sio.VersionControl. The remote's one branch comes to <remote>/<branch>; no other branch, no tag.
func (f *Fake) Fetch(remote, branch string) error {
	b, err := f.far(remote)
	if err != nil {
		return err
	}
	id, ok := b.Refs[branch]
	if !ok {
		return fmt.Errorf("fatal: couldn't find remote ref %s: %w", branch, sio.ErrNotFound)
	}
	f.take(b, id)
	f.refs[remote+"/"+branch] = id
	return nil
}

// PushWithLease: see sio.VersionControl. As the real module: expect must be in the local branch (a lease push is
// a force push, SP10), and the lease holds when the remote's branch is at expect.
func (f *Fake) PushWithLease(remote, branch, expect string) error {
	b, err := f.far(remote)
	if err != nil {
		return err
	}
	if expect != "" && !f.ancestors(f.refs[branch])[expect] {
		return fmt.Errorf("push %s to %s: %s is not in %s: %w", branch, remote, expect, branch, sio.ErrNotMerged)
	}
	if id, ok := f.refs[branch]; ok && b.Refs[branch] == id {
		return nil // git: "up to date"; with nothing to send it does not look at the lease
	}
	if now := b.Refs[branch]; now != expect {
		return &sio.Moved{Remote: remote, Branch: branch, Now: now}
	}
	return f.Push(remote, branch)
}

func (f *Fake) Remotes() ([]sio.Remote, error) {
	if !f.repo {
		return nil, ErrNoRepo
	}
	out := make([]sio.Remote, 0, len(f.remotes))
	for n, u := range f.remotes {
		out = append(out, sio.Remote{Name: n, URL: u})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (f *Fake) Merge(ref, message string, trailers sio.Trailers) (string, []string, error) {
	ours, err := f.resolve("HEAD")
	if err != nil {
		return "", nil, err
	}
	theirs, err := f.resolve(ref)
	if err != nil {
		return "", nil, fmt.Errorf("merge: %s - not something we can merge", ref)
	}
	if f.ancestors(ours)[theirs] {
		return "", nil, fmt.Errorf("already up to date")
	}
	tree, conflicts := f.merged(ours, theirs)
	if len(conflicts) > 0 {
		return "", conflicts, nil
	}
	if err := f.move(f.treeOf(ours), tree, "merge"); err != nil {
		return "", nil, err
	}
	return f.add([]string{ours, theirs}, Message(message, trailers), tree, nil), nil, nil
}

// merged merges the trees of the commits ours and theirs from their newest common ancestor, by whole files: it
// gives the merged tree, or the paths that both sides changed.
func (f *Fake) merged(ours, theirs string) (map[string][]byte, []string) {
	a, b := f.ancestors(ours), f.ancestors(theirs)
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
	return tree, conflicts
}

func (f *Fake) FastForward(branch, id string) error {
	old, ok := f.refs[branch]
	switch {
	case !f.repo:
		return ErrNoRepo
	case branch == "HEAD":
		return fmt.Errorf("fatal: no branch %s", branch)
	case !ok && f.commits[id] != nil: // a missing branch starts at id
		f.refs[branch] = id
		return nil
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

// BranchDelete deletes a branch, merged or not (git branch -D); never the branch checked out.
func (f *Fake) BranchDelete(name string) error {
	switch _, ok := f.refs[name]; {
	case !f.repo:
		return ErrNoRepo
	case name == "HEAD" || f.isRemoteRef(name) || !ok:
		return fmt.Errorf("error: branch '%s' not found", name)
	case name == f.head || f.inWorktree(name):
		return fmt.Errorf("error: cannot delete branch '%s' checked out", name)
	}
	delete(f.refs, name)
	return nil
}

func (f *Fake) isRemoteRef(k string) bool {
	r, _, ok := strings.Cut(k, "/")
	_, remote := f.remotes[r]
	return ok && remote
}

func (f *Fake) Branches() ([]string, error) {
	if !f.repo {
		return nil, ErrNoRepo
	}
	var out []string
	for k := range f.refs {
		if k != "HEAD" && !f.isRemoteRef(k) {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out, nil
}

// change is what a commit changes against its first parent: path -> new bytes, deleted as nil.
func (f *Fake) change(id string) map[string]string {
	c := f.commits[id]
	var old map[string][]byte
	if len(c.parents) > 0 {
		old = f.treeOf(c.parents[0])
	}
	out := map[string]string{}
	for p, b := range c.tree {
		if o, ok := old[p]; !ok || !bytes.Equal(o, b) {
			out[p] = "+" + string(b)
		}
	}
	for p := range old {
		if _, ok := c.tree[p]; !ok {
			out[p] = "-"
		}
	}
	return out
}

func (f *Fake) Unpushed(base, branch string) ([]string, error) {
	b, err := f.resolve(base)
	if err != nil {
		return nil, err
	}
	h, err := f.resolve(branch)
	if err != nil {
		return nil, err
	}
	onBase, onBranch := f.ancestors(b), f.ancestors(h)
	var baseOnly []map[string]string
	for id := range onBase {
		if !onBranch[id] {
			baseOnly = append(baseOnly, f.change(id))
		}
	}
	var out []string
	for id := range onBranch {
		if onBase[id] {
			continue
		}
		ch := f.change(id)
		if !slices.ContainsFunc(baseOnly, func(m map[string]string) bool { return maps.Equal(m, ch) }) {
			out = append(out, id)
		}
	}
	sort.Slice(out, func(i, j int) bool { return f.commits[out[i]].n < f.commits[out[j]].n })
	return out, nil
}

// take copies the commit id and its ancestors from the bare b into the fake: what a fetch brings. A commit the bare
// lacks (another worker's commit, made in this fake by the rig) is this fake's already.
func (f *Fake) take(b *Bare, id string) {
	todo := []string{id}
	for len(todo) > 0 {
		c := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		if c == "" || f.commits[c] != nil {
			continue
		}
		cm := b.commits[c]
		if cm == nil {
			continue
		}
		f.commits[c] = cm
		f.n = max(f.n, cm.n)
		todo = append(todo, cm.parents...)
	}
}

// Clone is a new machine: a clone of the bare repository at url, as `git clone -b main` does (VC2.3). The new fake
// works on tree, shares the bare, names it origin, has origin/<branch> for each branch of the bare, and has main
// checked out. The commits come from the bare, else from this fake (the rig's commits pushed not through a push).
func (f *Fake) Clone(url string, tree *files.Fake) (*Fake, error) {
	b := f.Bare(url)
	if b == nil {
		return nil, fmt.Errorf("fatal: repository '%s' does not exist", url)
	}
	c := NewFake(tree)
	c.Clock, c.Global, c.identity = f.Clock, f.Global, f.identity
	c.Init("main")
	c.bares[path.Clean(url)] = b
	c.remotes["origin"] = url
	for branch, id := range b.Refs {
		for a := range f.ancestors(id) {
			if b.commits[a] == nil {
				b.commits[a] = f.commits[a]
			}
		}
		c.take(b, id)
		c.refs["origin/"+branch] = id
	}
	id, ok := b.Refs["main"]
	if !ok {
		return nil, fmt.Errorf("fatal: Remote branch main not found in upstream origin")
	}
	c.refs["main"] = id
	c.config["branch.main.remote"] = "origin"
	for p, data := range c.commits[id].tree {
		if err := tree.Seed(p, data); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// Accept makes the remote take pushes again, after Refuse.
func (b *Bare) Accept() { b.refused, b.reason = false, "" }

// DropRef removes a ref, as `git update-ref -d` does: a branch, or a remote-tracking ref <remote>/<branch>.
func (f *Fake) DropRef(ref string) { delete(f.refs, ref) }

// RemoteTags: see sio.VersionControl. The bare repository at url answers; none there: git's error.
func (f *Fake) RemoteTags(url string) ([]sio.Tag, error) {
	b := f.Bare(url)
	if b == nil {
		return nil, noRepoAt(url)
	}
	return tagList(b.Tags, []sio.Tag{}), nil
}

// ShowRemote: see sio.VersionControl.
func (f *Fake) ShowRemote(url, tag, p string) ([]byte, error) {
	b := f.Bare(url)
	if b == nil {
		return nil, noRepoAt(url)
	}
	id, ok := b.Tags[tag]
	if !ok {
		return nil, fmt.Errorf("fatal: couldn't find remote ref refs/tags/%s", tag)
	}
	data, ok := f.treeOf(id)[path.Clean(p)]
	if !ok {
		return nil, sio.ErrNotFound
	}
	return append([]byte(nil), data...), nil
}

// Tracked: see sio.VersionControl. The fake has no index: a file of HEAD's commit is tracked.
func (f *Fake) Tracked(p string) (bool, error) {
	if !f.repo {
		return false, ErrNoRepo
	}
	_, ok := f.treeOf(f.refs[f.head])[path.Clean(p)]
	return ok, nil
}

// tagList gives the tags of names (tag -> commit), sorted by name, after out.
func tagList(names map[string]string, out []sio.Tag) []sio.Tag {
	for _, n := range slices.Sorted(maps.Keys(names)) {
		out = append(out, sio.Tag{Name: n, ID: names[n]})
	}
	return out
}

// noRepoAt is git's error for a url that leads to no repository.
func noRepoAt(url string) error {
	return fmt.Errorf("fatal: '%s' does not appear to be a git repository\nfatal: Could not read from remote repository.\n\nPlease make sure you have the correct access rights\nand the repository exists.", url)
}

// Release makes a commit of another repository, with the files and no parent, and tags it on the bare repository at
// url (made when missing). HEAD does not move. For the test that builds the world: a component's release (ST1.6).
func (f *Fake) Release(url, tag string, tree map[string]string) string {
	b := f.Bare(url)
	if b == nil {
		b = f.InitBare(url)
	}
	t := map[string][]byte{}
	for p, s := range tree {
		t[p] = []byte(s)
	}
	f.n++
	h := sha1.Sum([]byte(fmt.Sprintf("%s\x00%s\x00%d", url, tag, f.n)))
	id := hex.EncodeToString(h[:])
	f.commits[id] = &commit{id: id, n: f.n, date: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), message: tag,
		tree: t, files: slices.Sorted(maps.Keys(t))}
	b.Tags[tag] = id
	return id
}
