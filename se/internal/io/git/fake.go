package git

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"path"
	"sort"
	"strings"

	sio "se/internal/io"
	"se/internal/io/files"
)

type commit struct {
	id, parent string
	message    string
	tree       map[string][]byte
	files      []string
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

// Fake is git in memory. Its working tree is a files fake; a commit takes a copy of it. Init, CommitAll, Checkout,
// CheckoutNew, InitBare and AddRemote are for the test that builds the world.
type Fake struct {
	Tree    *files.Fake
	repo    bool
	head    string // the current branch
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

// CommitAll commits the whole working tree with the message as given ("git add -A; git commit").
func (f *Fake) CommitAll(message string, allowEmpty bool) (string, error) {
	if !f.repo {
		return "", ErrNoRepo
	}
	parent := f.refs[f.head]
	tree := f.Tree.Snapshot()
	changed := diff(f.treeOf(parent), tree)
	if len(changed) == 0 && !allowEmpty {
		return "", fmt.Errorf("nothing to commit, working tree clean")
	}
	f.n++
	h := sha1.Sum([]byte(fmt.Sprintf("%s\x00%s\x00%d", parent, message, f.n)))
	id := hex.EncodeToString(h[:])
	f.commits[id] = &commit{id: id, parent: parent, message: strings.TrimSpace(message), tree: tree, files: changed}
	f.refs[f.head] = id
	return id, nil
}

func (f *Fake) Commit(message string, trailers map[string]string) (string, error) {
	return f.CommitAll(Message(message, trailers), false)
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
	var out []sio.Commit
	for id != "" {
		c := f.commits[id]
		out = append(out, sio.Commit{ID: c.id, Message: c.message, Trailers: lastTrailers(c.message), Files: append([]string(nil), c.files...)})
		id = c.parent
	}
	return out, nil
}

func (f *Fake) Changed(base string) ([]string, error) {
	id, err := f.resolve(base)
	if err != nil {
		return nil, err
	}
	return diff(f.treeOf(id), f.Tree.Snapshot()), nil
}

func (f *Fake) Branch() (string, error) {
	if !f.repo {
		return "", ErrNoRepo
	}
	return f.head, nil
}

// Checkout moves to a branch: the files of the old commit leave the working tree, the files of the new one come in.
// Files no commit holds stay, as with git.
func (f *Fake) Checkout(branch string) error {
	if !f.repo {
		return ErrNoRepo
	}
	id, ok := f.refs[branch]
	if !ok {
		return fmt.Errorf("error: pathspec '%s' did not match any file(s) known to git", branch)
	}
	old := f.treeOf(f.refs[f.head])
	for _, p := range diff(old, f.Tree.Snapshot()) {
		if _, tracked := old[p]; tracked {
			return fmt.Errorf("error: your local changes to %s would be overwritten by checkout", p)
		}
	}
	for p := range old {
		f.Tree.Delete(p)
	}
	for p, b := range f.treeOf(id) {
		_ = f.Tree.Seed(p, b)
	}
	f.head = branch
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
