package vcs

import (
	"bytes"
	"cmp"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/io/files/fakefiles"
	"se/internal/io/vcport"
	"se/internal/io/vcs/gitwords"
)

// The fake is one commit graph: every commit of a machine, of the machines cloned from it or made by New, and of
// their bare remotes lives in one store. A ref is a full name (refs/heads/<branch>, refs/remotes/<remote>/<branch>,
// refs/tags/<tag>, and HEAD while detached) that names a commit of the store, so a push, a fetch or a clone moves
// refs only. A merge works on whole files: a file both sides changed is a conflict, where git may merge the lines.

// FakeAuthor is the author of every commit of the fake.
const FakeAuthor = "SE Fake <fake@example.invalid>"

// fixedDate is the date of a commit when the fake has no Clock, and of a release.
func fixedDate() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }

type commit struct {
	id      string
	parents []string
	n       int // commit order: Log is newest first
	date    time.Time
	message string
	tree    map[string][]byte
	files   []string
}

// graph is the one store of commits.
type graph struct {
	commits map[string]*commit
	n       int
}

// Bare is a bare repository in memory: the far side of a remote.
type Bare struct {
	Refs    map[string]string // branch -> commit
	Tags    map[string]string // tag -> commit: a pushed tag (git push <remote> <tag>)
	Notes   map[string]string // "<name> <commit>" -> the note
	refused bool
	reason  string
}

// Refuse makes every push to this remote fail, as a pre-receive hook that prints the reason and exits 1 does.
// The reason may be empty.
func (b *Bare) Refuse(reason string) { b.refused, b.reason = true, reason }

// Accept makes the remote take pushes again, after Refuse.
func (b *Bare) Accept() { b.refused, b.reason = false, "" }

// Fake is git in memory. Its working tree is a files fake; a commit takes a copy of it. Init, CommitAll,
// CheckoutNew, InitBare, AddRemote, SetConfig and SetRemoteHEAD are for the test that builds the world. A commit
// is dated by Clock, or with no Clock at 1 Jan 2026, 00:00 UTC. It takes calls at the same time, as git does: SE reads the
// history in the background too. A test touches its open fields, and those of a Bare, while no call runs.
type Fake struct {
	Tree  *fakefiles.Fake
	Clock sio.Clock
	// Global holds the writes to Git's global settings (SetIdentity); identity is the identity Git commits with.
	Global map[string]string
	// Made holds the repositories New made, by folder, with the branch each starts on (a test reads it: the fake
	// keeps no .git folder).
	Made map[string]string
	// Open are the files that Unmerged gives: a merge of the fake leaves none.
	Open      []string
	mu        *sync.Mutex // held by each call of the port and of the test, shared by the machines of one graph
	identity  *[2]string
	graph     *graph
	cut       string            // SetCut
	solved    map[string]string // SolveJoin
	repo      bool
	head      string              // the current branch, or "HEAD" when detached: the ref "HEAD" then holds the commit
	refs      map[string]string   // full ref name -> commit
	remotes   map[string]string   // name -> url
	bares     map[string]*Bare    // url -> bare repository
	config    map[string]string   // git config: init.defaultBranch, branch.<name>.remote
	heads     map[string]string   // remote -> the branch its HEAD names (origin/HEAD)
	stashes   []map[string][]byte // what each Stash put aside, by path; nil bytes: the file was deleted
	worktrees map[string]string   // the working trees: folder -> branch
	index     []string            // the paths Stage named
	tagged    map[string]string   // tag -> its message
}

// NewFake is a folder that is not yet a repository.
func NewFake(tree *fakefiles.Fake) *Fake {
	return &Fake{Tree: tree, mu: &sync.Mutex{}, Global: map[string]string{}, identity: &[2]string{"SE Test", "test@example.invalid"},
		graph: &graph{commits: map[string]*commit{}}, refs: map[string]string{}, remotes: map[string]string{},
		bares: map[string]*Bare{}, config: map[string]string{}, heads: map[string]string{},
		worktrees: map[string]string{}, tagged: map[string]string{}}
}

// lock holds the fake until the function it gives is called: defer f.lock()(). A call that holds it calls no exported
// method.
func (f *Fake) lock() func() {
	f.mu.Lock()
	return f.mu.Unlock
}

// machine is another repository on this machine's commit store and global settings, on tree and the branch.
func (f *Fake) machine(tree *fakefiles.Fake, branch string) *Fake {
	g := NewFake(tree)
	g.Clock, g.Global, g.identity, g.graph, g.mu = f.Clock, f.Global, f.identity, f.graph, f.mu
	g.repo, g.head = true, branch
	return g
}

// Beside gives the port of another folder on this machine, whose files are tree: no repository yet, and the same remotes can be
// reached.
func (f *Fake) Beside(tree *fakefiles.Fake) *Fake {
	defer f.lock()()
	g := f.machine(tree, "main")
	g.repo, g.bares = false, f.bares
	return g
}

// NoIdentity makes the fake a Git with no identity, as on a host where Git was just installed (CR-13 #846). The
// fake starts with the identity of the real suite (SE Test): a test machine has one.
func (f *Fake) NoIdentity() {
	defer f.lock()()
	*f.identity = [2]string{}
}

// Identity: see sio.Identity.
func (f *Fake) Identity() (string, string, error) {
	defer f.lock()()
	return f.identity[0], f.identity[1], nil
}

// SetIdentity: see sio.Identity. The writes are in Global.
func (f *Fake) SetIdentity(name, email string) error {
	defer f.lock()()
	f.Global["user.name"], f.Global["user.email"] = name, email
	*f.identity = [2]string{name, email}
	return nil
}

// SetConfig: see vcport.VersionControl.
func (f *Fake) SetConfig(key, value string) error {
	defer f.lock()()
	if f.config[key] = value; value == "" {
		delete(f.config, key)
	}
	return nil
}

// SetRemoteHEAD sets the branch the HEAD of a remote names, as a clone or `git remote set-head` does.
func (f *Fake) SetRemoteHEAD(remote, branch string) {
	defer f.lock()()
	f.heads[remote] = branch
}

// Init makes the folder a repository on the branch, with no commit yet.
func (f *Fake) Init(branch string) error {
	defer f.lock()()
	f.repo, f.head = true, branch
	return nil
}

// InitBare makes a bare repository at url, for AddRemote.
func (f *Fake) InitBare(url string) *Bare {
	defer f.lock()()
	return f.initBare(url)
}

func (f *Fake) initBare(url string) *Bare {
	b := &Bare{Refs: map[string]string{}, Tags: map[string]string{}}
	f.bares[path.Clean(url)] = b
	return b
}

// Bare answers the bare repository at url, or nil.
func (f *Fake) Bare(url string) *Bare {
	defer f.lock()()
	return f.bare(url)
}

func (f *Fake) bare(url string) *Bare { return f.bares[path.Clean(url)] }

// RemoteURL gives the url of a remote, as `git remote get-url` does.
func (f *Fake) RemoteURL(name string) (string, bool) {
	defer f.lock()()
	u, ok := f.remotes[name]
	return u, ok
}

// Refs gives every ref by its full name with the commit it names, as `git for-each-ref` does with tags peeled. A
// detached HEAD is no ref. For the test that reads the world.
func (f *Fake) Refs() map[string]string {
	defer f.lock()()
	out := maps.Clone(f.refs)
	delete(out, "HEAD")
	return out
}

// DropRef removes a ref, as `git update-ref -d` does: a branch, or a remote-tracking ref <remote>/<branch>.
func (f *Fake) DropRef(ref string) {
	defer f.lock()()
	delete(f.refs, "refs/heads/"+ref)
	delete(f.refs, "refs/remotes/"+ref)
}

// under gives the refs whose full name starts with prefix, by the rest of the name.
func (f *Fake) under(prefix string) map[string]string {
	out := map[string]string{}
	for k, id := range f.refs {
		if name, ok := strings.CutPrefix(k, prefix); ok {
			out[name] = id
		}
	}
	return out
}

// AddRemote names a remote. The url need not hold a repository; a push then fails as git's does.
func (f *Fake) AddRemote(name, url string) error {
	defer f.lock()()
	if !f.repo {
		return gitwords.ErrNoRepo
	}
	if _, ok := f.remotes[name]; ok {
		return fmt.Errorf("error: remote %s already exists.", name)
	}
	f.remotes[name] = url
	return nil
}

// headRef is the full name of the ref HEAD stands for.
func (f *Fake) headRef() string {
	if f.head == "HEAD" {
		return "HEAD"
	}
	return "refs/heads/" + f.head
}

// tip is the commit of HEAD, "" before the first commit.
func (f *Fake) tip() string { return f.refs[f.headRef()] }

// resolve gives the commit a name stands for, as git takes it: HEAD, a full ref name, a branch, <remote>/<branch>,
// a tag or a commit id. "<ref>~<n>" is the n-th first parent of ref.
func (f *Fake) resolve(ref string) (string, error) {
	if !f.repo {
		return "", gitwords.ErrNoRepo
	}
	if of, up, ok := strings.Cut(ref, "~"); ok {
		id, err := f.resolve(of)
		n, _ := strconv.Atoi(up)
		for ; err == nil && n > 0; n-- {
			ps := f.parents(id)
			if len(ps) == 0 {
				return "", fmt.Errorf("fatal: bad revision '%s'", ref)
			}
			id = ps[0]
		}
		return id, err
	}
	if (ref == "" || ref == "HEAD") && f.head != "HEAD" {
		ref = f.head
	} else if ref == "" {
		ref = "HEAD"
	}
	for _, name := range []string{ref, "refs/heads/" + ref, "refs/remotes/" + ref, "refs/tags/" + ref} {
		if id, ok := f.refs[name]; ok {
			return id, nil
		}
	}
	if f.graph.commits[ref] != nil {
		return ref, nil
	}
	if ref == f.head {
		return "", fmt.Errorf("fatal: your current branch '%s' does not have any commits yet", ref)
	}
	return "", fmt.Errorf("fatal: bad revision '%s'", ref)
}

func (f *Fake) treeOf(id string) map[string][]byte {
	if c, ok := f.graph.commits[id]; ok {
		return c.tree
	}
	return map[string][]byte{}
}

// diff gives the paths whose files differ between the trees a and b.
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

// add makes a commit in the store; no ref moves.
func (f *Fake) add(parents []string, message string, tree map[string][]byte, changed []string) string {
	f.graph.n++
	h := sha1.Sum([]byte(fmt.Sprintf("%v\x00%s\x00%d", parents, message, f.graph.n)))
	id := hex.EncodeToString(h[:])
	date := fixedDate()
	if f.Clock != nil {
		date = f.Clock.Now()
	}
	f.graph.commits[id] = &commit{id: id, parents: parents, n: f.graph.n, date: date,
		message: strings.TrimSpace(message), tree: tree, files: changed}
	return id
}

// commit commits tree on HEAD.
func (f *Fake) commit(message string, tree map[string][]byte, allowEmpty bool) (string, error) {
	if !f.repo {
		return "", gitwords.ErrNoRepo
	}
	parent := f.tip()
	changed := diff(f.treeOf(parent), tree)
	if len(changed) == 0 && !allowEmpty {
		return "", fmt.Errorf("nothing to commit, working tree clean")
	}
	var parents []string
	if parent != "" {
		parents = []string{parent}
	}
	id := f.add(parents, message, tree, changed)
	f.refs[f.headRef()] = id
	return id, nil
}

// CommitAll commits the whole working tree with the message as given ("git add -A; git commit"), local paths
// included: the test that builds the world commits as git does with no .gitignore.
func (f *Fake) CommitAll(message string, allowEmpty bool) (string, error) {
	defer f.lock()()
	return f.commit(message, f.Tree.Snapshot(), allowEmpty)
}

// Commit commits the named paths of the working tree on HEAD's tree: a path (a file or a folder) takes its files
// as the working tree has them, and drops the ones the working tree no longer has.
func (f *Fake) Commit(message string, trailers sio.Trailers, paths []string) (string, error) {
	defer f.lock()()
	if !f.repo {
		return "", gitwords.ErrNoRepo
	}
	now := f.Tree.Snapshot()
	tree := maps.Clone(f.treeOf(f.tip()))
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
	defer f.lock()()
	return f.commit(Message(message, trailers), maps.Clone(f.treeOf(f.tip())), true)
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

// out is the commit as the port gives it, with no files.
func (c *commit) out() sio.Commit {
	return sio.Commit{ID: c.id, Date: c.date, Author: FakeAuthor, Message: c.message, Trailers: lastTrailers(c.message)}
}

// Trailed: see vcport.VersionControl.
func (f *Fake) Trailed(ref, key string) (cs []sio.Commit, from []string, err error) {
	defer f.lock()()
	base, tip, ranged := strings.Cut(ref, "..")
	if !ranged {
		base, tip = "", ref
	}
	id, err := f.resolve(tip)
	if err != nil {
		return nil, nil, err
	}
	in, out := f.ancestors(id), map[string]bool{}
	if ranged {
		if base, err = f.resolve(base); err != nil {
			return nil, nil, err
		}
		out = f.ancestors(base)
	}
	maps.DeleteFunc(in, func(c string, _ bool) bool { return out[c] })
	ids := f.sorted(in)
	edges := map[string]bool{}
	for _, a := range ids {
		c := f.graph.commits[a].out()
		if c.Trailers.Get(key) != "" {
			cs = append(cs, sio.Commit{ID: c.ID, Date: c.Date, Trailers: c.Trailers})
		}
		for _, p := range f.parents(a) {
			edges[p] = edges[p] || out[p]
		}
		if len(f.parents(a)) == 0 { // a history begins in the range
			edges[a] = true
		}
	}
	slices.Reverse(cs)
	if !ranged {
		return cs, ids[:1], nil
	}
	maps.DeleteFunc(edges, func(_ string, outside bool) bool { return !outside })
	return cs, slices.Sorted(maps.Keys(edges)), nil
}

// Head gives the newest commit of ref, with no files (VC1.5).
func (f *Fake) Head(ref string) (sio.Commit, error) {
	defer f.lock()()
	id, err := f.resolve(ref)
	if err != nil {
		if ref == "" {
			ref = "HEAD"
		}
		return sio.Commit{}, fmt.Errorf("%s: %w", ref, sio.ErrNotFound)
	}
	return f.graph.commits[id].out(), nil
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
			todo = append(todo, f.parents(c)...)
		}
	}
	return seen
}

func (f *Fake) Log(ref string) ([]sio.Commit, error) {
	defer f.lock()()
	base, tip, ranged := strings.Cut(ref, "..")
	if !ranged {
		tip = ref
	}
	id, err := f.resolve(tip)
	if err != nil {
		return nil, err
	}
	in := f.ancestors(id)
	if ranged {
		if base, err = f.resolve(base); err != nil {
			return nil, err
		}
		old := f.ancestors(base)
		maps.DeleteFunc(in, func(c string, _ bool) bool { return old[c] })
	}
	var out []sio.Commit
	for _, a := range f.sorted(in) {
		c := f.graph.commits[a]
		out = append(out, c.out())
		out[len(out)-1].Files = slices.Clone(c.files)
	}
	slices.Reverse(out)
	return out, nil
}

// LogSince gives the commits of Log made at since or later.
func (f *Fake) LogSince(ref string, since time.Time) ([]sio.Commit, error) {
	l, err := f.Log(ref)
	l = slices.DeleteFunc(l, func(c sio.Commit) bool { return c.Date.Before(since) })
	defer f.lock()()
	for i, c := range l {
		l[i].Cut = c.ID == f.cut
		if len(c.Files) == 0 {
			continue
		}
		var was map[string][]byte
		if ps := f.parents(c.ID); len(ps) > 0 && ps[0] != "" {
			was = f.treeOf(ps[0])
		}
		is := f.treeOf(c.ID)
		l[i].Texts = map[string]sio.Text{}
		for _, p := range c.Files {
			l[i].Texts[p] = sio.Text{Was: textID(was, p), Is: textID(is, p)}
		}
	}
	return l, err
}

// textID names the text of the file p in the tree; "" for no file.
func textID(tree map[string][]byte, p string) string {
	b, ok := tree[p]
	if !ok {
		return ""
	}
	return fmt.Sprintf("%x", sha1.Sum(b))
}

// Newest gives the newest n commits of Log, with no files.
func (f *Fake) Newest(ref string, n int) ([]sio.Commit, error) {
	l, err := f.Log(ref)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", ref, sio.ErrNotFound)
	}
	l = l[:min(n, len(l))]
	for i := range l {
		l[i].Files = nil
	}
	return l, nil
}

// sorted gives the commits of the set, oldest first.
func (f *Fake) sorted(ids map[string]bool) []string {
	out := slices.Collect(maps.Keys(ids))
	sort.Slice(out, func(i, j int) bool { return f.graph.commits[out[i]].n < f.graph.commits[out[j]].n })
	return out
}

func (f *Fake) Show(ref, p string) ([]byte, error) {
	defer f.lock()()
	id, err := f.resolve(ref)
	if err != nil && !f.repo {
		return nil, err
	}
	b, ok := f.treeOf(id)[path.Clean(p)]
	if err != nil || !ok {
		return nil, sio.ErrNotFound
	}
	return bytes.Clone(b), nil
}

func (f *Fake) Files(ref string) ([]string, error) {
	defer f.lock()()
	at, below, part := strings.Cut(ref, ":")
	below = path.Clean(below)
	part = part && below != "."
	id, err := f.resolve(at)
	if err != nil && part && f.repo { // as git does, for a commit or a folder that is not there
		return nil, fmt.Errorf("%s: %w", ref, sio.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	out := slices.DeleteFunc(slices.Sorted(maps.Keys(f.treeOf(id))), func(p string) bool {
		return f.Tree.IsLocal(p) || part && p != below && !strings.HasPrefix(p, below+"/")
	})
	if part && len(out) == 0 { // git keeps no empty folder
		return nil, fmt.Errorf("%s: %w", ref, sio.ErrNotFound)
	}
	return out, nil
}

func (f *Fake) Tags() ([]sio.Tag, error) {
	defer f.lock()()
	if !f.repo {
		return nil, gitwords.ErrNoRepo
	}
	return tagList(f.under("refs/tags/"), nil), nil
}

// Tag keeps the tag's commit and its message.
func (f *Fake) Tag(name, message string) error {
	defer f.lock()()
	id, err := f.resolve("HEAD")
	if err != nil {
		return err
	}
	if _, ok := f.refs["refs/tags/"+name]; ok {
		return fmt.Errorf("fatal: tag '%s' already exists", name)
	}
	f.refs["refs/tags/"+name], f.tagged[name] = id, message
	return nil
}

func (f *Fake) Changed(base string) ([]string, error) {
	defer f.lock()()
	from, to, commits := strings.Cut(base, "..")
	id, err := f.resolve(from)
	if err != nil {
		return nil, err
	}
	now := f.Tree.Snapshot()
	if commits {
		if to, err = f.resolve(to); err != nil {
			return nil, err
		}
		now = f.treeOf(to)
	}
	return slices.DeleteFunc(diff(f.treeOf(id), now), f.Tree.IsLocal), nil
}

func (f *Fake) Unmerged() ([]string, error) {
	defer f.lock()()
	return f.Open, nil
}

// Untracked: see vcport.VersionControl. The fake has no index.
func (f *Fake) Untracked() ([]string, error) {
	defer f.lock()()
	if !f.repo {
		return nil, gitwords.ErrNoRepo
	}
	head := f.treeOf(f.tip())
	var out []string
	for p := range f.Tree.Snapshot() {
		if _, ok := head[p]; !ok && !f.Tree.IsLocal(p) && !slices.Contains(f.index, p) {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out, nil
}

// Stage is a git add of the path p by another program. The fake keeps no index: only Staged knows of it.
func (f *Fake) Stage(p string) { f.index = append(f.index, p) }

// Staged gives the paths of Stage that the working tree has otherwise than HEAD.
func (f *Fake) Staged() ([]string, error) {
	if !f.repo {
		return nil, gitwords.ErrNoRepo
	}
	return slices.DeleteFunc(diff(f.treeOf(f.tip()), f.Tree.Snapshot()), func(p string) bool {
		return !slices.Contains(f.index, p) || f.Tree.IsLocal(p)
	}), nil
}

// Unstage: see vcport.VersionControl.
func (f *Fake) Unstage(paths []string) error {
	if !f.repo {
		return gitwords.ErrNoRepo
	}
	f.index = slices.DeleteFunc(f.index, func(p string) bool { return slices.Contains(paths, p) })
	return nil
}

// Tip: see vcport.VersionControl.
func (f *Fake) Tip(ref string) (string, error) {
	c, err := f.Head(ref)
	return c.ID, err
}

// Uncommitted: see vcport.VersionControl.
func (f *Fake) Uncommitted() (untracked, changed []string, err error) {
	if untracked, err = f.Untracked(); err != nil {
		return nil, nil, err
	}
	if _, no := f.Tip("HEAD"); no != nil { // no commit yet
		return untracked, nil, nil
	}
	changed, err = f.Changed("HEAD")
	return untracked, slices.DeleteFunc(changed, func(p string) bool { return slices.Contains(untracked, p) }), err
}

// Tracked: see vcport.VersionControl. The fake has no index: a file of HEAD's commit is tracked.
func (f *Fake) Tracked(p string) (bool, error) {
	defer f.lock()()
	if !f.repo {
		return false, gitwords.ErrNoRepo
	}
	_, ok := f.treeOf(f.tip())[path.Clean(p)]
	return ok, nil
}

// New: see vcport.VersionControl. The new repository's working tree is the folder dir of this one's tree.
func (f *Fake) New(dir string) (vcport.VersionControl, error) {
	defer f.lock()()
	if err := folder(dir); err != nil {
		return nil, err
	}
	t, err := f.Tree.At(dir)
	if err != nil {
		return nil, err
	}
	branch := f.config["init.defaultBranch"]
	if branch == "" {
		branch = "main"
	}
	if f.Made == nil {
		f.Made = map[string]string{}
	}
	f.Made[dir] = branch
	return f.machine(t, branch), nil
}

func (f *Fake) Branch() (string, error) {
	defer f.lock()()
	if !f.repo {
		return "", gitwords.ErrNoRepo
	}
	if f.head == "HEAD" {
		return "", fmt.Errorf("fatal: ref HEAD is not a symbolic ref")
	}
	return f.head, nil
}

func (f *Fake) Branches() ([]string, error) {
	defer f.lock()()
	if !f.repo {
		return nil, gitwords.ErrNoRepo
	}
	return slices.Sorted(maps.Keys(f.under("refs/heads/"))), nil
}

// Tips gives the branches with their newest commits.
func (f *Fake) Tips() (map[string]string, error) {
	defer f.lock()()
	if !f.repo {
		return nil, gitwords.ErrNoRepo
	}
	return f.under("refs/heads/"), nil
}

// Checkout moves to a branch, or to a commit with no branch. The files of the old commit leave the working tree, the
// files of the new one come in; files no commit holds stay, as with git.
func (f *Fake) Checkout(ref string) error {
	defer f.lock()()
	if !f.repo {
		return gitwords.ErrNoRepo
	}
	id, branch := f.refs["refs/heads/"+ref]
	if !branch && f.graph.commits[ref] == nil {
		return fmt.Errorf("error: pathspec '%s' did not match any file(s) known to git", ref)
	}
	if !branch {
		id = ref
	}
	if err := f.move(f.treeOf(f.tip()), f.treeOf(id), "checkout"); err != nil {
		return err
	}
	delete(f.refs, "HEAD")
	f.head = ref
	if !branch {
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
	f.put(new, paths)
	return nil
}

// put writes the paths of the tree into the working tree; a path the tree does not hold is deleted.
func (f *Fake) put(tree map[string][]byte, paths []string) {
	for _, p := range paths {
		if b, ok := tree[p]; ok && b != nil {
			_ = f.Tree.Seed(p, b)
		} else {
			f.Tree.Delete(p)
		}
	}
}

// CheckoutNew makes a branch at the current commit and moves to it.
func (f *Fake) CheckoutNew(branch string) error {
	defer f.lock()()
	if !f.repo {
		return gitwords.ErrNoRepo
	}
	if _, ok := f.refs["refs/heads/"+branch]; ok {
		return fmt.Errorf("fatal: a branch named '%s' already exists", branch)
	}
	if id := f.tip(); id != "" {
		f.refs["refs/heads/"+branch] = id
	}
	delete(f.refs, "HEAD")
	f.head = branch
	return nil
}

// Shallow: see vcport.VersionControl. SetShallow sets it.
func (f *Fake) Shallow() (bool, error) {
	cut, err := f.Cut()
	return cut != "", err
}

// SetShallow makes the repository a shallow clone, or no more one. The fake then still tells its whole history.
func (f *Fake) SetShallow(on bool) {
	defer f.lock()()
	if f.cut = ""; on {
		f.cut = "shallow"
	}
}

// Cut: see vcport.VersionControl. SetCut sets it.
func (f *Fake) Cut() (string, error) {
	defer f.lock()()
	if !f.repo {
		return "", gitwords.ErrNoRepo
	}
	return f.cut, nil
}

// SetCut makes the repository a shallow clone whose history begins at the commit id, or a whole one with "".
func (f *Fake) SetCut(id string) {
	defer f.lock()()
	f.cut = id
}

// parents gives the parents of the commit id that the repository holds.
func (f *Fake) parents(id string) []string {
	if id == f.cut {
		return nil
	}
	return f.graph.commits[id].parents
}

// DefaultBranch: see vcport.VersionControl.
func (f *Fake) DefaultBranch() (string, string, error) {
	defer f.lock()()
	if !f.repo {
		return "", "", gitwords.ErrNoRepo
	}
	branch := f.heads["origin"]
	for _, b := range []string{f.config["init.defaultBranch"], "main", "master"} {
		if _, ok := f.refs["refs/heads/"+b]; branch == "" && b != "" && ok {
			branch = b
		}
	}
	if branch == "" {
		return "", "", errors.New("no default branch: no origin/HEAD, no init.defaultBranch, no main or master")
	}
	remote := f.config["branch."+branch+".remote"]
	if remote == "" && len(f.remotes) == 1 {
		remote = slices.Collect(maps.Keys(f.remotes))[0]
	}
	return branch, remote, nil
}

// PushRemote: see vcport.VersionControl.
func (f *Fake) PushRemote(b string) (string, error) {
	defer f.lock()()
	if !f.repo {
		return "", gitwords.ErrNoRepo
	}
	return cmp.Or(f.config["branch."+b+".pushRemote"], f.config["remote.pushDefault"], f.config["branch."+b+".remote"]), nil
}

// Stash: see vcport.VersionControl. The fake has no index: staged and unstaged are one.
func (f *Fake) Stash() error {
	defer f.lock()()
	if !f.repo {
		return gitwords.ErrNoRepo
	}
	head := f.treeOf(f.tip())
	now := f.Tree.Snapshot()
	aside := map[string][]byte{}
	for _, p := range diff(head, now) {
		if _, tracked := head[p]; tracked && !f.Tree.IsLocal(p) {
			aside[p] = now[p]
		}
	}
	if len(aside) == 0 {
		return nil
	}
	f.put(head, slices.Collect(maps.Keys(aside)))
	f.stashes = append(f.stashes, aside)
	return nil
}

// Unstash: see vcport.VersionControl.
func (f *Fake) Unstash() error {
	defer f.lock()()
	if len(f.stashes) == 0 {
		return fmt.Errorf("no stash entry: %w", sio.ErrNotFound)
	}
	aside, head, now := f.stashes[len(f.stashes)-1], f.treeOf(f.tip()), f.Tree.Snapshot()
	for p := range aside {
		if !bytes.Equal(now[p], head[p]) {
			return fmt.Errorf("error: your local changes to %s would be overwritten by merge", p)
		}
	}
	f.stashes = f.stashes[:len(f.stashes)-1]
	f.put(aside, slices.Collect(maps.Keys(aside)))
	return nil
}

// far gives the bare repository of a remote (a name or a url) and its url, or git's error for a remote that leads
// to none.
func (f *Fake) far(remote string) (*Bare, string, error) {
	if !f.repo {
		return nil, "", gitwords.ErrNoRepo
	}
	url, ok := f.remotes[remote]
	if !ok {
		url = remote
	}
	if b := f.bare(url); b != nil {
		return b, url, nil
	}
	return nil, url, noRepoAt(url)
}

func (f *Fake) Push(remote, ref string) error {
	defer f.lock()()
	return f.push(remote, ref)
}

func (f *Fake) push(remote, ref string) error {
	src, to, named := strings.Cut(ref, ":") // git's <source>:<full name on the remote's side>
	id, err := f.resolve(src)
	if err != nil {
		return err
	}
	if named {
		ref = strings.TrimPrefix(to, "refs/heads/")
	}
	b, url, err := f.far(remote)
	if err != nil {
		return err
	}
	if b.refused {
		msg := ""
		if b.reason != "" {
			msg = "remote: " + b.reason + "\n"
		}
		return fmt.Errorf("%sTo %s\n ! [remote rejected] %s -> %s (pre-receive hook declined)\nerror: failed to push some refs to '%s'", msg, url, ref, ref, url)
	}
	_, branch := f.refs["refs/heads/"+ref]
	if t, isTag := strings.CutPrefix(ref, "refs/tags/"); isTag || f.refs["refs/tags/"+ref] != "" && !branch {
		b.Tags[t] = id // a tag goes to the remote's tags, not its branches
		return nil
	}
	if old := b.Refs[ref]; old != "" && !f.ancestors(id)[old] { // git refuses what is not a fast-forward (VC1.2)
		return fmt.Errorf("To %s\n ! [rejected]        %s -> %s (non-fast-forward)\nerror: failed to push some refs to '%s'", url, ref, ref, url)
	}
	b.Refs[ref] = id
	if _, named := f.remotes[remote]; named {
		f.refs["refs/remotes/"+remote+"/"+ref] = id
	}
	return nil
}

// PushWithLease: see vcport.VersionControl. As the real module: expect must be in the local branch (a lease push is
// a force push, SP10), and the lease holds when the remote's branch is at expect.
func (f *Fake) PushWithLease(remote, branch, expect string) error {
	defer f.lock()()
	b, _, err := f.far(remote)
	if err != nil {
		return err
	}
	id, ok := f.refs["refs/heads/"+branch]
	if expect != "" && !f.ancestors(id)[expect] {
		return fmt.Errorf("push %s to %s: %s is not in %s: %w", branch, remote, expect, branch, vcport.ErrNotMerged)
	}
	if ok && b.Refs[branch] == id {
		return nil // git: "up to date"; with nothing to send it does not look at the lease
	}
	if now := b.Refs[branch]; now != expect {
		return &vcport.Moved{Remote: remote, Branch: branch, Now: now}
	}
	return f.push(remote, branch)
}

// Fetch: see vcport.VersionControl. The remote's one branch comes to <remote>/<branch>; no other branch, no tag.
func (f *Fake) Fetch(remote, branch string) error {
	defer f.lock()()
	b, _, err := f.far(remote)
	if err != nil {
		return err
	}
	id, ok := b.Refs[branch]
	if !ok {
		return fmt.Errorf("fatal: couldn't find remote ref %s: %w", branch, sio.ErrNotFound)
	}
	f.refs["refs/remotes/"+remote+"/"+branch] = id
	return nil
}

func (f *Fake) Remotes() ([]sio.Remote, error) {
	defer f.lock()()
	if !f.repo {
		return nil, gitwords.ErrNoRepo
	}
	out := []sio.Remote{}
	for _, n := range slices.Sorted(maps.Keys(f.remotes)) {
		out = append(out, sio.Remote{Name: n, URL: f.remotes[n]})
	}
	return out, nil
}

func (f *Fake) Merge(ref, message string, trailers sio.Trailers) (string, []string, error) {
	defer f.lock()()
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
	if s, _ := f.Staged(); len(s) > 0 {
		return "", nil, fmt.Errorf("error: Your local changes to the following files would be overwritten by merge:\n  %s", strings.Join(s, " "))
	}
	tree, conflicts := f.merged(ours, theirs)
	if len(conflicts) > 0 {
		return "", conflicts, nil
	}
	if err := f.move(f.treeOf(ours), tree, "merge"); err != nil {
		return "", nil, err
	}
	id := f.add([]string{ours, theirs}, Message(message, trailers), tree, nil)
	f.refs[f.headRef()] = id
	return id, nil, nil
}

// MergeInto: see vcport.VersionControl. The merge of Merge, on the trees of the two commits, with HEAD kept.
func (f *Fake) MergeInto(branch, into, message string, trailers sio.Trailers) (string, []string, error) {
	defer f.lock()()
	if !f.repo {
		return "", nil, gitwords.ErrNoRepo
	}
	if into == f.head || f.inWorktree(into) {
		return "", nil, fmt.Errorf("fatal: %s is checked out", into)
	}
	theirs, err := f.resolve(branch)
	if err != nil {
		return "", nil, fmt.Errorf("merge: %s - not something we can merge", branch)
	}
	ours, ok := f.refs["refs/heads/"+into]
	switch {
	case !ok:
		f.refs["refs/heads/"+into] = theirs
		return theirs, nil, nil
	case f.ancestors(ours)[theirs]:
		return ours, nil, nil
	}
	tree, conflicts := f.merged(ours, theirs)
	if len(conflicts) > 0 {
		return "", conflicts, nil
	}
	id := f.add([]string{ours, theirs}, Message(message, trailers), tree, nil)
	f.refs["refs/heads/"+into] = id
	return id, nil, nil
}

// SameContent: see vcport.VersionControl.
func (f *Fake) SameContent(base, branch string) (bool, error) {
	defer f.lock()()
	ours, err := f.resolve(base)
	if err != nil {
		return false, err
	}
	theirs, err := f.resolve(branch)
	if err != nil {
		return false, err
	}
	tree, conflicts := f.merged(ours, theirs)
	return len(conflicts) == 0 && maps.EqualFunc(tree, f.treeOf(ours), bytes.Equal), nil
}

// merged merges the trees of the commits ours and theirs from their newest common ancestor, by whole files: it
// gives the merged tree, or the paths that both sides changed.
func (f *Fake) merged(ours, theirs string) (map[string][]byte, []string) {
	a, b := f.ancestors(ours), f.ancestors(theirs)
	maps.DeleteFunc(a, func(c string, _ bool) bool { return !b[c] })
	common := append([]string{""}, f.sorted(a)...) // "": unrelated histories merge from an empty tree
	o, t, base := f.treeOf(ours), f.treeOf(theirs), f.treeOf(common[len(common)-1])
	tree := maps.Clone(o)
	var conflicts []string
	for _, p := range diff(base, t) {
		x, inO := o[p]
		y, inT := t[p]
		z, inB := base[p]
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
	defer f.lock()()
	old, ok := f.refs["refs/heads/"+branch]
	switch {
	case !f.repo:
		return gitwords.ErrNoRepo
	case branch == "HEAD":
		return fmt.Errorf("fatal: no branch %s", branch)
	case !ok && f.graph.commits[id] != nil: // a missing branch starts at id
	case branch == f.head:
		return fmt.Errorf("fatal: %s is checked out", branch)
	case f.graph.commits[id] == nil:
		return fmt.Errorf("fatal: bad revision '%s'", id)
	case !f.ancestors(id)[old]:
		return fmt.Errorf("not a fast-forward: %s is not an ancestor of %s", branch, id)
	}
	f.refs["refs/heads/"+branch] = id
	return nil
}

// BranchDelete deletes a branch, merged or not (git branch -D); never the branch checked out.
func (f *Fake) BranchDelete(name string) error {
	defer f.lock()()
	switch _, ok := f.refs["refs/heads/"+name]; {
	case !f.repo:
		return gitwords.ErrNoRepo
	case !ok:
		return fmt.Errorf("error: branch '%s' not found", name)
	case name == f.head || f.inWorktree(name):
		return fmt.Errorf("error: cannot delete branch '%s' checked out", name)
	}
	delete(f.refs, "refs/heads/"+name)
	return nil
}

// change is what a commit changes against its first parent: path -> new bytes, deleted as nil.
func (f *Fake) change(id string) map[string]string {
	c := f.graph.commits[id]
	var old map[string][]byte
	if len(c.parents) > 0 {
		old = f.treeOf(c.parents[0])
	}
	out := map[string]string{}
	for _, p := range diff(old, c.tree) {
		out[p] = "-"
		if b, ok := c.tree[p]; ok {
			out[p] = "+" + string(b)
		}
	}
	return out
}

// Unpushed: see vcport.VersionControl. As git cherry: a commit of branch whose change a commit of base has is
// pushed.
func (f *Fake) Unpushed(base, branch string) ([]string, error) {
	defer f.lock()()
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
	for _, id := range f.sorted(onBranch) {
		ch := f.change(id)
		if !onBase[id] && !slices.ContainsFunc(baseOnly, func(m map[string]string) bool { return maps.Equal(m, ch) }) {
			out = append(out, id)
		}
	}
	return out, nil
}

// Clone is a new machine: a clone of the bare repository at url, as `git clone -b main` does (VC2.3). The new fake
// works on tree, shares the bare and the commit store, names it origin, has origin/<branch> for each branch of
// the bare, and has main checked out.
func (f *Fake) Clone(url string, tree *fakefiles.Fake) (*Fake, error) {
	defer f.lock()()
	b := f.bare(url)
	if b == nil {
		return nil, fmt.Errorf("fatal: repository '%s' does not exist", url)
	}
	id, ok := b.Refs["main"]
	if !ok {
		return nil, fmt.Errorf("fatal: Remote branch main not found in upstream origin")
	}
	c := f.machine(tree, "main")
	c.bares[path.Clean(url)] = b
	c.remotes["origin"] = url
	for branch, at := range b.Refs {
		c.refs["refs/remotes/origin/"+branch] = at
	}
	c.refs["refs/heads/main"] = id
	c.config["branch.main.remote"], c.config["branch.main.merge"] = "origin", "refs/heads/main"
	for p, data := range c.treeOf(id) {
		if err := tree.Seed(p, data); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// RemoteTags: see vcport.VersionControl. The bare repository at url answers; none there: git's error.
func (f *Fake) RemoteTags(url string) ([]sio.Tag, error) {
	defer f.lock()()
	b := f.bare(url)
	if b == nil {
		return nil, noRepoAt(url)
	}
	return tagList(b.Tags, []sio.Tag{}), nil
}

// ShowRemote: see vcport.VersionControl.
func (f *Fake) ShowRemote(url, tag, p string) ([]byte, error) {
	defer f.lock()()
	b := f.bare(url)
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
	return bytes.Clone(data), nil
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
	defer f.lock()()
	b := f.bare(url)
	if b == nil {
		b = f.initBare(url)
	}
	t := map[string][]byte{}
	for p, s := range tree {
		t[p] = []byte(s)
	}
	id := f.add(nil, url+"\x00"+tag, t, slices.Sorted(maps.Keys(t)))
	c := f.graph.commits[id]
	c.message, c.date = tag, fixedDate()
	b.Tags[tag] = id
	return id
}

// AddWorktree makes a new branch at base with a working tree in dir, as another program does.
func (f *Fake) AddWorktree(dir, branch, base string) error {
	defer f.lock()()
	if !f.repo {
		return gitwords.ErrNoRepo
	}
	dir = filepath.Clean(dir)
	if _, ok := f.worktrees[dir]; ok {
		return fmt.Errorf("fatal: '%s' already exists", dir)
	}
	if _, ok := f.refs["refs/heads/"+branch]; ok || branch == "" || branch == "HEAD" || strings.ContainsAny(branch, " ~^:") {
		return fmt.Errorf("fatal: a branch named '%s' already exists", branch)
	}
	id, err := f.resolve(base)
	if err != nil {
		return err
	}
	f.refs["refs/heads/"+branch] = id
	f.worktrees[dir] = branch
	return nil
}

// Worktree gives the branch of the working tree in dir. For the test that reads the world.
func (f *Fake) Worktree(dir string) (branch string, ok bool) {
	defer f.lock()()
	b, ok := f.worktrees[filepath.Clean(dir)]
	return b, ok
}

// inWorktree says whether a working tree is on the branch.
func (f *Fake) inWorktree(branch string) bool {
	return slices.Contains(slices.Collect(maps.Values(f.worktrees)), branch)
}

// Config gives a git config key of the repository, for a test.
func (f *Fake) Config(key string) string {
	defer f.lock()()
	return f.config[key]
}
