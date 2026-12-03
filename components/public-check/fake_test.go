package publiccheck

// The fake repository the tests run the check on: an in-memory history (commits, refs, the
// index) beside a working tree on disk, answering the Repo interface as git answers it for the
// revision forms the check passes. No test reaches git.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// seHead is the commit of the se checkout the tests name as --se, so a verdict names it.
var seHead = strings.Repeat("5e", 20)

const (
	bs = `\`
	at = "@"
)

type fakeCommit struct {
	sha, author, committer, message string
	parents                         []string
	tree                            map[string]string
}

type fakeRepo struct {
	t       *testing.T
	dir     string
	commits map[string]*fakeCommit
	seq     []string
	head    string
	branch  string
	refs    map[string]string
	index   map[string]string
	name    string
	email   string
	origin  string
	remotes []string
	shallow map[string]bool
	holds   int // the Holds calls, each one git process for the real repository
}

// repos is every fake a test opened, by its folder; Open answers them.
var repos = map[string]*fakeRepo{}

func init() {
	Open = func(dir string) Repo {
		if r, ok := repos[filepath.Clean(dir)]; ok {
			return r
		}
		return &fakeRepo{dir: dir, commits: map[string]*fakeCommit{}, refs: map[string]string{}, index: map[string]string{}}
	}
}

// newRepo is a repository with a generic identity and an empty local list, so a run is a full
// check, without the machine's ~/.se/local.toml or a machine-level list; and the se checkout at
// seHead.
func newRepo(t *testing.T) *fakeRepo {
	t.Helper()
	root := t.TempDir()
	home := filepath.Join(root, "home")
	before := Home
	Home = func() string { return home }
	t.Setenv(MachineEnv, "")
	dir := filepath.Join(root, "repo")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	r := &fakeRepo{t: t, dir: dir, commits: map[string]*fakeCommit{}, refs: map[string]string{},
		index: map[string]string{}, branch: "main", name: "Test", email: "test" + at + "example.com",
		shallow: map[string]bool{}}
	repos[dir] = r
	se := filepath.Join(root, "se")
	repos[se] = &fakeRepo{dir: se, head: seHead, commits: map[string]*fakeCommit{seHead: {sha: seHead}}}
	t.Cleanup(func() {
		Home = before
		delete(repos, dir)
		delete(repos, se)
	})
	r.write(LocalFile, "# no terms\n")
	return r
}

// seDir is the se checkout every run names.
func (r *fakeRepo) seDir() string { return filepath.Join(filepath.Dir(r.dir), "se") }

func (r *fakeRepo) write(name, content string) {
	r.t.Helper()
	target := filepath.Join(r.dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r *fakeRepo) remove(name string) {
	if err := os.Remove(filepath.Join(r.dir, filepath.FromSlash(name))); err != nil {
		r.t.Fatal(err)
	}
}

// add stages the files as the working tree holds them.
func (r *fakeRepo) add(names ...string) {
	r.t.Helper()
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(r.dir, filepath.FromSlash(name)))
		if err != nil {
			r.t.Fatal(err)
		}
		r.index[name] = string(data)
	}
}

// addAll is `git add -A`: every file of the working tree but the ignored local list, which stays
// staged once forced in, and no file the working tree lost.
func (r *fakeRepo) addAll() {
	r.t.Helper()
	seen := map[string]bool{}
	err := filepath.WalkDir(r.dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if entry.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(r.dir, path)
		name := filepath.ToSlash(rel)
		if _, staged := r.index[name]; name == LocalFile && !staged {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		r.index[name] = string(data)
		seen[name] = true
		return nil
	})
	if err != nil {
		r.t.Fatal(err)
	}
	for name := range r.index {
		if !seen[name] {
			delete(r.index, name)
		}
	}
}

type option func(c *fakeCommit)

// by makes the commit's author `Name <email>`; committedBy its committer.
func by(identity string) option          { return func(c *fakeCommit) { c.author = identity } }
func committedBy(identity string) option { return func(c *fakeCommit) { c.committer = identity } }

// as is `git -c user.name=… -c user.email=…`: author and committer alike.
func as(identity string) option {
	return func(c *fakeCommit) { c.author, c.committer = identity, identity }
}

func (r *fakeRepo) identity() string { return r.name + " <" + r.email + ">" }

// commit writes the files, stages everything (`git add -A`) and commits; it answers the sha.
func (r *fakeRepo) commit(files map[string]string, message string, options ...option) string {
	r.t.Helper()
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		r.write(name, files[name])
	}
	r.addAll()
	return r.commitIndex(message, options...)
}

func (r *fakeRepo) commitIndex(message string, options ...option) string {
	if !strings.HasSuffix(message, "\n") {
		message += "\n"
	}
	c := &fakeCommit{author: r.identity(), committer: r.identity(), message: message, tree: map[string]string{}}
	for name, data := range r.index {
		c.tree[name] = data
	}
	if r.head != "" {
		c.parents = []string{r.head}
	}
	for _, o := range options {
		o(c)
	}
	return r.store(c)
}

func (r *fakeRepo) store(c *fakeCommit) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d %s %v", len(r.seq), c.message, c.parents)))
	c.sha = hex.EncodeToString(sum[:])[:40]
	r.commits[c.sha] = c
	r.seq = append(r.seq, c.sha)
	r.head = c.sha
	if r.branch != "" {
		r.refs["refs/heads/"+r.branch] = c.sha
	}
	return c.sha
}

// merge is `git merge --no-edit <rev>`: a commit with both parents, the other's files over its own.
func (r *fakeRepo) merge(rev string) string {
	r.t.Helper()
	other, ok := r.resolve(rev)
	if !ok {
		r.t.Fatalf("merge: no commit %s", rev)
	}
	c := &fakeCommit{author: r.identity(), committer: r.identity(), message: "Merge\n",
		parents: []string{r.head, other}, tree: map[string]string{}}
	for name, data := range r.commits[r.head].tree {
		c.tree[name] = data
	}
	for name, data := range r.commits[other].tree {
		c.tree[name] = data
	}
	return r.store(c)
}

// switchTo is `git switch [-c] <branch> [<start>]`.
func (r *fakeRepo) switchTo(branch, start string) {
	if start != "" {
		r.refs["refs/heads/"+branch], _ = r.resolve(start)
	} else if _, ok := r.refs["refs/heads/"+branch]; !ok {
		r.refs["refs/heads/"+branch] = r.head
	}
	r.branch = branch
	r.head = r.refs["refs/heads/"+branch]
}

// push is `git push <remote> <branch>`, as the remote-tracking ref records it.
func (r *fakeRepo) push(remote, branch string) {
	r.addRemote(remote, "")
	r.refs["refs/remotes/"+remote+"/"+branch] = r.refs["refs/heads/"+branch]
}

func (r *fakeRepo) addRemote(name, url string) {
	for _, known := range r.remotes {
		if known == name {
			return
		}
	}
	r.remotes = append(r.remotes, name)
	if name == "origin" {
		r.origin = url
	}
}

// resolve reads one revision: HEAD, a sha or its prefix, a ref, a branch, with ~<n> and ^.
func (r *fakeRepo) resolve(rev string) (string, bool) {
	base, steps := rev, 0
	for {
		if strings.HasSuffix(base, "^") {
			base, steps = base[:len(base)-1], steps+1
			continue
		}
		if i := strings.LastIndex(base, "~"); i >= 0 {
			n, err := strconv.Atoi(base[i+1:])
			if err == nil {
				base, steps = base[:i], steps+n
				continue
			}
		}
		break
	}
	sha := ""
	switch {
	case base == "HEAD":
		sha = r.head
	case r.refs[base] != "":
		sha = r.refs[base]
	case r.refs["refs/heads/"+base] != "":
		sha = r.refs["refs/heads/"+base]
	case r.refs["refs/remotes/"+base] != "":
		sha = r.refs["refs/remotes/"+base]
	default:
		for _, known := range r.seq {
			if len(base) >= 4 && strings.HasPrefix(known, strings.ToLower(base)) {
				sha = known
			}
		}
	}
	for ; sha != "" && steps > 0; steps-- {
		c := r.commits[sha]
		if c == nil || len(c.parents) == 0 {
			return "", false
		}
		sha = c.parents[0]
	}
	_, ok := r.commits[sha]
	return sha, ok
}

// walk is every commit the revisions name, git's way: `A..B`, `X^!`, `^X`, `--not`, `--remotes`
// and `--remotes=<name>`; newest first.
func (r *fakeRepo) walk(revisions []string) ([]string, error) {
	var include, exclude []string
	negated := false
	add := func(rev string, negative bool) error {
		sha, ok := r.resolve(rev)
		if !ok {
			return setup("git: bad revision '%s'", rev)
		}
		if negative {
			exclude = append(exclude, sha)
		} else {
			include = append(include, sha)
		}
		return nil
	}
	for _, word := range revisions {
		var err error
		switch {
		case word == "--not":
			negated = !negated
		case word == "--remotes" || strings.HasPrefix(word, "--remotes="):
			prefix := "refs/remotes/" + strings.TrimPrefix(strings.TrimPrefix(word, "--remotes"), "=")
			for ref, sha := range r.refs {
				if strings.HasPrefix(ref, prefix) {
					if negated {
						exclude = append(exclude, sha)
					} else {
						include = append(include, sha)
					}
				}
			}
		case strings.HasSuffix(word, "^!"):
			sha, ok := r.resolve(strings.TrimSuffix(word, "^!"))
			if !ok {
				return nil, setup("git: bad revision '%s'", word)
			}
			include = append(include, sha)
			exclude = append(exclude, r.commits[sha].parents...)
		case strings.Contains(word, ".."):
			from, to, _ := strings.Cut(word, "..")
			if err = add(from, !negated); err == nil {
				err = add(to, negated)
			}
		case strings.HasPrefix(word, "^"):
			err = add(word[1:], !negated)
		default:
			err = add(word, negated)
		}
		if err != nil {
			return nil, err
		}
	}
	excluded := r.reachable(exclude)
	reached := r.reachable(include)
	var found []string
	for i := len(r.seq) - 1; i >= 0; i-- {
		if sha := r.seq[i]; reached[sha] && !excluded[sha] {
			found = append(found, sha)
		}
	}
	return found, nil
}

func (r *fakeRepo) reachable(starts []string) map[string]bool {
	seen := map[string]bool{}
	for len(starts) > 0 {
		sha := starts[len(starts)-1]
		starts = starts[:len(starts)-1]
		if seen[sha] || r.commits[sha] == nil {
			continue
		}
		seen[sha] = true
		if !r.shallow[sha] {
			starts = append(starts, r.commits[sha].parents...)
		}
	}
	return seen
}

func sorted(tree map[string]string) []File {
	files := make([]File, 0, len(tree))
	for name, data := range tree {
		files = append(files, File{Path: name, Data: []byte(data)})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files
}

func (r *fakeRepo) Toplevel(dir string) (string, error) {
	if _, ok := repos[filepath.Clean(dir)]; !ok {
		return "", setup("git rev-parse --show-toplevel in %s: not a git repository", dir)
	}
	return dir, nil
}

func (r *fakeRepo) TreeFiles(rev string, staged bool, _ func(path, sha string) bool) ([]File, error) {
	if staged {
		return sorted(r.index), nil
	}
	sha, ok := r.resolve(rev)
	if !ok {
		return nil, setup("git ls-tree: not a tree object: %s", rev)
	}
	return sorted(r.commits[sha].tree), nil
}

func (r *fakeRepo) WorktreeFiles() ([]File, error) {
	var files []File
	for _, file := range sorted(r.index) {
		data, err := os.ReadFile(filepath.Join(r.dir, filepath.FromSlash(file.Path)))
		if err == nil {
			files = append(files, File{Path: file.Path, Data: data})
		}
	}
	return files, nil
}

func (r *fakeRepo) Log(revisions []string) ([]Commit, error) {
	shas, err := r.walk(revisions)
	var commits []Commit
	for _, sha := range shas {
		c := r.commits[sha]
		commits = append(commits, Commit{c.sha, c.author, c.committer, c.message})
	}
	return commits, err
}

func (r *fakeRepo) Ident(role string) (string, error) { return r.identity(), nil }

func (r *fakeRepo) HasCommit(rev string) bool {
	if strings.Trim(rev, "0") == "" {
		return false
	}
	_, ok := r.resolve(rev)
	return ok
}

func (r *fakeRepo) CommitOf(rev string) (string, error) {
	sha, ok := r.resolve(rev)
	if !ok {
		return "", setup("git rev-parse: unknown revision %s", rev)
	}
	return sha, nil
}

func (r *fakeRepo) TreeOf(rev string) (string, error) {
	sha, err := r.CommitOf(rev)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte("tree " + sha))
	return hex.EncodeToString(sum[:])[:40], nil
}

func (r *fakeRepo) RemoteRefs() ([]string, error) {
	var refs []string
	for ref := range r.refs {
		if strings.HasPrefix(ref, "refs/remotes/origin/") {
			refs = append(refs, ref)
		}
	}
	sort.Strings(refs)
	return refs, nil
}

func (r *fakeRepo) Remotes() ([]string, error) { return r.remotes, nil }

func (r *fakeRepo) Tracked(path, rev string) (bool, error) {
	if _, ok := r.index[path]; ok {
		return true, nil
	}
	if sha, ok := r.resolve(rev); rev != "" && ok {
		_, found := r.commits[sha].tree[path]
		return found, nil
	}
	return false, nil
}

func (r *fakeRepo) ShallowBoundary() (map[string]bool, error) { return r.shallow, nil }

func (r *fakeRepo) RevList(revisions []string) ([]string, error) { return r.walk(revisions) }

func (r *fakeRepo) CommonDir() (string, error) { return filepath.Join(r.dir, ".git"), nil }

func (r *fakeRepo) OriginURL() string { return r.origin }

func (r *fakeRepo) Parents() ([][]string, error) {
	shas, err := r.walk([]string{"HEAD"})
	if err != nil {
		return nil, err
	}
	var commits [][]string
	for _, sha := range shas {
		commits = append(commits, append([]string{sha}, r.commits[sha].parents...))
	}
	return commits, nil
}

func (r *fakeRepo) Holds(rev, path string) bool {
	r.holds++
	sha, ok := r.resolve(rev)
	if !ok {
		return false
	}
	_, held := r.commits[sha].tree[path]
	return held
}

// run is `se public-check --repo <repo> --se <se> <options>`: its printed text and exit code.
func (r *fakeRepo) run(o Options) (string, int) {
	r.t.Helper()
	if o.Repo == "" {
		o.Repo = r.dir
	}
	o.SE = r.seDir()
	var out bytes.Buffer
	code := Main(&o, &out)
	return out.String(), code
}

// hits is the printed lines that are hits, not the check's own lines.
func hits(out string) []string {
	var found []string
	for _, line := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		if line != "" && !strings.HasPrefix(line, "public-check") {
			found = append(found, line)
		}
	}
	return found
}

// lines is the printed lines.
func lines(out string) []string { return strings.Split(strings.TrimRight(out, "\n"), "\n") }

func last(out string) string {
	all := lines(out)
	return all[len(all)-1]
}

func has(out string, line string) bool {
	for _, l := range lines(out) {
		if l == line {
			return true
		}
	}
	return false
}

// expect fails the test where the exit code is not code or the output lacks one of the texts.
func expect(t *testing.T, out string, got, code int, texts ...string) {
	t.Helper()
	if got != code {
		t.Fatalf("exit code %d, want %d:\n%s", got, code, out)
	}
	for _, text := range texts {
		if !strings.Contains(out, text) {
			t.Fatalf("the output lacks %q:\n%s", text, out)
		}
	}
}

// lacks fails the test where the output holds one of the texts, case-insensitively.
func lacks(t *testing.T, out string, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if strings.Contains(strings.ToLower(out), strings.ToLower(text)) {
			t.Fatalf("the output holds %q:\n%s", text, out)
		}
	}
}

func textDigest(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])[:16]
}

func short(sha string) string { return sha[:12] }

func passed(r *fakeRepo, files, commits int) string {
	return fmt.Sprintf("public-check: passed (%d files, %d commits, se %s)", files, commits, seHead[:7])
}
