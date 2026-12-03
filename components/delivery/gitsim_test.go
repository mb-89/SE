// se:template se/go-package 1.0.0

package delivery_test

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"kern/v4/git"
)

// gitSim is a git door backend over repositories held in memory, their working trees on disk: the
// commands delivery runs (a sync's fetch and merge, a push, the guard's diffs, the acceptance's
// reads), answered as git answers them. kern's gitfake answers no fetch, merge, merge-base, push,
// log or show yet (kern's ticket "the git fake answers a delivery's commands"), so delivery's tests
// carry this one, as package start's do theirs. A remote is a repository by its folder. It starts
// no process.
type gitSim struct {
	t       *testing.T
	mu      sync.Mutex
	repos   map[string]*simRepo
	commits map[string]*simCommit
	n       int
	calls   [][]string
	fail    map[string]string // a command's first words -> git's message, exit 1
	aliases map[string]string // a remote's URL -> the folder of the repository it reaches
}

// alias makes url reach the repository at dir, as a host's URL reaches its repository.
func (s *gitSim) alias(url, dir string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.aliases == nil {
		s.aliases = map[string]string{}
	}
	s.aliases[url] = canonical(dir)
}

type simCommit struct {
	id, tree        string
	parents         []string
	files           map[string]string
	author, message string
}

type simRepo struct {
	dir     string // the working tree, or the bare repository's folder
	bare    bool
	head    string // the branch checked out, "" detached
	at      string // the commit checked out where detached
	refs    map[string]string
	config  map[string]string
	index   map[string]string // the staged files; nil: HEAD's
	gitDir  string
	shallow bool
	// conflicts are the files a merge stopped in, until merge --abort; nil where none stopped.
	conflicts []string
}

func newGitSim(t *testing.T) *gitSim {
	s := &gitSim{t: t, repos: map[string]*simRepo{}, commits: map[string]*simCommit{}, fail: map[string]string{}}
	t.Cleanup(git.Use(s))
	return s
}

func canonical(dir string) string {
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		dir = resolved
	}
	return filepath.Clean(dir)
}

// find is the repository holding dir: its working tree's root or a folder below it.
func (s *gitSim) find(dir string) *simRepo {
	dir = canonical(dir)
	for d := dir; ; d = filepath.Dir(d) {
		if r, ok := s.repos[d]; ok {
			return r
		}
		if filepath.Dir(d) == d {
			return nil
		}
	}
}

// repo is the repository at dir, made where none is (a test's own setup, no command).
func (s *gitSim) repo(dir string, bare bool) *simRepo {
	dir = canonical(dir)
	if r, ok := s.repos[dir]; ok {
		return r
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		s.t.Fatal(err)
	}
	r := &simRepo{dir: dir, bare: bare, head: "main", refs: map[string]string{}, config: map[string]string{}}
	r.gitDir = filepath.Join(dir, ".git")
	if bare {
		r.gitDir = dir
	}
	if err := os.MkdirAll(r.gitDir, 0o755); err != nil {
		s.t.Fatal(err)
	}
	s.repos[dir] = r
	return r
}

type refusal struct {
	code int
	msg  string
}

func refusedWith(code int, format string, args ...any) *refusal {
	return &refusal{code: code, msg: fmt.Sprintf(format, args...)}
}

func (s *gitSim) Run(_ context.Context, c git.Command) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	args := append([]string{}, c.Args...)
	dir := c.Dir
	for len(args) >= 2 && args[0] == "-C" {
		dir = filepath.Join(dir, args[1])
		args = args[2:]
	}
	if dir == "" {
		dir, _ = os.Getwd()
	}
	s.calls = append(s.calls, append([]string{}, args...))
	for words, msg := range s.fail {
		if strings.HasPrefix(strings.Join(args, " "), words) {
			return "", &git.Error{Command: c, Code: 1, Stderr: msg, Err: fmt.Errorf("exit status 1")}
		}
	}
	out, r := s.answer(dir, args, c.Env)
	if r != nil {
		return "", &git.Error{Command: c, Code: r.code, Stderr: r.msg, Err: fmt.Errorf("exit status %d", r.code)}
	}
	return out, nil
}

func (s *gitSim) answer(dir string, args []string, env []string) (string, *refusal) {
	if len(args) == 0 {
		return "", refusedWith(1, "usage: git")
	}
	if args[0] == "init" {
		return s.initRepo(dir, args[1:])
	}
	r := s.find(dir)
	if r == nil {
		return "", refusedWith(128, "fatal: not a git repository (or any of the parent directories): .git")
	}
	rest := args[1:]
	switch args[0] {
	case "config":
		return s.config(r, rest)
	case "remote":
		return s.remote(r, rest)
	case "add":
		return s.add(r)
	case "commit":
		return s.commit(r, rest, env)
	case "rev-parse":
		return s.revParse(r, dir, rest)
	case "branch":
		return s.branch(r, rest)
	case "checkout", "switch":
		return s.checkout(r, rest)
	case "merge-base":
		return s.mergeBase(r, rest)
	case "merge":
		return s.merge(r, rest, env)
	case "fetch":
		return s.fetch(r, rest)
	case "push":
		return s.push(r, rest)
	case "show":
		return s.show(r, rest)
	case "log":
		return s.log(r, rest)
	case "rev-list":
		return s.revList(r, rest)
	case "status":
		return s.status(r, rest)
	case "for-each-ref":
		return s.forEachRef(r, rest)
	case "cat-file":
		return s.catFile(r, rest)
	case "diff":
		return s.diff(r, rest)
	case "archive":
		return s.archive(r, rest)
	case "ls-tree":
		return s.lsTree(r, rest)
	case "ls-files":
		return s.lsFiles(r, rest)
	case "ls-remote":
		return s.lsRemote(r, rest)
	case "symbolic-ref":
		if r.head == "" {
			return "", refusedWith(128, "fatal: ref HEAD is not a symbolic ref")
		}
		return "refs/heads/" + r.head + "\n", nil
	}
	return "", refusedWith(129, "git sim: no `%s` (components/delivery/gitsim_test.go answers what delivery runs)", args[0])
}

func (s *gitSim) initRepo(dir string, args []string) (string, *refusal) {
	bare, branch, target := false, "main", dir
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--bare":
			bare = true
		case "-b", "--initial-branch":
			branch = args[i+1]
			i++
		case "-q":
		default:
			target = filepath.Join(dir, args[i])
			if filepath.IsAbs(args[i]) {
				target = args[i]
			}
		}
	}
	r := s.repo(target, bare)
	r.head = branch
	return "", nil
}

// head is the commit HEAD names, "" before the first.
func (r *simRepo) headCommit() string {
	if r.head == "" {
		return r.at
	}
	return r.refs["refs/heads/"+r.head]
}

func (s *gitSim) config(r *simRepo, args []string) (string, *refusal) {
	var plain []string
	get, unset := false, false
	for _, a := range args {
		switch a {
		case "--get":
			get = true
		case "--unset":
			unset = true
		case "--local", "--global", "--bool":
		default:
			plain = append(plain, a)
		}
	}
	if len(plain) == 0 {
		return "", refusedWith(129, "git sim: config takes a key")
	}
	key := strings.ToLower(plain[0])
	switch {
	case unset:
		delete(r.config, key)
		return "", nil
	case get || len(plain) == 1:
		value, ok := r.config[key]
		if !ok {
			return "", refusedWith(1, "")
		}
		return value + "\n", nil
	}
	r.config[key] = plain[1]
	return "", nil
}

func (s *gitSim) remote(r *simRepo, args []string) (string, *refusal) {
	switch {
	case len(args) == 0:
		var names []string
		for key := range r.config {
			if strings.HasPrefix(key, "remote.") && strings.HasSuffix(key, ".url") {
				names = append(names, strings.TrimSuffix(strings.TrimPrefix(key, "remote."), ".url"))
			}
		}
		sort.Strings(names)
		return lines(names), nil
	case args[0] == "get-url" && len(args) == 2:
		url, ok := r.config["remote."+strings.ToLower(args[1])+".url"]
		if !ok {
			return "", refusedWith(2, "error: No such remote '%s'", args[1])
		}
		return url + "\n", nil
	case args[0] == "add" && len(args) == 3:
		r.config["remote."+strings.ToLower(args[1])+".url"] = args[2]
		return "", nil
	}
	return "", refusedWith(129, "git sim: remote %v", args)
}

func lines(items []string) string {
	if len(items) == 0 {
		return ""
	}
	return strings.Join(items, "\n") + "\n"
}

// disk is the working tree's files, .git aside.
func (s *gitSim) disk(r *simRepo) map[string]string {
	files := map[string]string{}
	_ = filepath.Walk(r.dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(r.dir, path)
		rel = filepath.ToSlash(rel)
		if info.IsDir() {
			if rel == ".git" || (rel != "." && s.repos[canonical(path)] != nil) || rel == ".se" || strings.HasPrefix(rel, ".se/") {
				return filepath.SkipDir
			}
			return nil
		}
		data, err := os.ReadFile(path)
		if err == nil {
			files[rel] = string(data)
		}
		return nil
	})
	return files
}

func (s *gitSim) add(r *simRepo) (string, *refusal) {
	r.index = s.disk(r)
	return "", nil
}

func treeID(files map[string]string) string {
	h := sha1.New()
	for _, name := range sortedKeys(files) {
		fmt.Fprintf(h, "%s\x00%s\x00", name, files[name])
	}
	return hex.EncodeToString(h.Sum(nil))
}

// blobID is the id git gives a blob of text.
func blobID(text string) string {
	h := sha1.Sum([]byte(fmt.Sprintf("blob %d\x00%s", len(text), text)))
	return hex.EncodeToString(h[:])
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func (s *gitSim) files(id string) map[string]string {
	if c := s.commits[id]; c != nil {
		return c.files
	}
	return map[string]string{}
}

func (s *gitSim) identity(r *simRepo, env []string) (string, *refusal) {
	name, email := r.config["user.name"], r.config["user.email"]
	for _, e := range env {
		if v, ok := strings.CutPrefix(e, "GIT_AUTHOR_NAME="); ok {
			name = v
		}
		if v, ok := strings.CutPrefix(e, "GIT_AUTHOR_EMAIL="); ok {
			email = v
		}
	}
	if name == "" || email == "" {
		return "", refusedWith(128, "Author identity unknown\n\n*** Please tell me who you are.")
	}
	return name + " <" + email + ">", nil
}

// newCommit records a commit of files on parents and moves the checked-out branch to it.
func (s *gitSim) newCommit(r *simRepo, files map[string]string, parents []string, author, message string) string {
	s.n++
	copied := map[string]string{}
	for k, v := range files {
		copied[k] = v
	}
	tree := treeID(copied)
	h := sha1.Sum([]byte(fmt.Sprintf("%s %v %s %d", tree, parents, message, s.n)))
	id := hex.EncodeToString(h[:])
	s.commits[id] = &simCommit{id: id, tree: tree, parents: parents, files: copied, author: author, message: message}
	if r.head == "" {
		r.at = id
	} else {
		r.refs["refs/heads/"+r.head] = id
	}
	r.index = nil
	return id
}

func (s *gitSim) commit(r *simRepo, args []string, env []string) (string, *refusal) {
	message, empty := "", false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-m":
			message = args[i+1]
			i++
		case "--allow-empty":
			empty = true
		}
	}
	author, bad := s.identity(r, env)
	if bad != nil {
		return "", bad
	}
	parent := r.headCommit()
	staged := r.index
	if staged == nil {
		staged = s.files(parent)
	}
	if !empty && parent != "" && treeID(staged) == s.commits[parent].tree {
		return "nothing to commit, working tree clean\n", refusedWith(1, "")
	}
	var parents []string
	if parent != "" {
		parents = []string{parent}
	}
	id := s.newCommit(r, staged, parents, author, message)
	return fmt.Sprintf("[%s %s] %s\n", r.head, id[:7], message), nil
}

// resolve is the commit rev names in r: a full or abbreviated id, a ref, HEAD, with ^ and ~ suffixes.
func (s *gitSim) resolve(r *simRepo, rev string) (string, bool) {
	base, steps := rev, []string{}
	for {
		i := strings.LastIndexAny(base, "^~")
		if i <= 0 {
			break
		}
		steps = append([]string{base[i:]}, steps...)
		base = base[:i]
	}
	id, ok := s.name(r, base)
	if !ok {
		return "", false
	}
	for _, step := range steps {
		n := 1
		if len(step) > 1 {
			v, err := strconv.Atoi(step[1:])
			if err != nil {
				return "", false
			}
			n = v
		}
		c := s.commits[id]
		if c == nil {
			return "", false
		}
		if step[0] == '^' {
			if n == 0 {
				continue
			}
			if len(c.parents) < n {
				return "", false
			}
			id = c.parents[n-1]
			continue
		}
		for ; n > 0; n-- {
			c = s.commits[id]
			if c == nil || len(c.parents) == 0 {
				return "", false
			}
			id = c.parents[0]
		}
	}
	return id, true
}

func (s *gitSim) name(r *simRepo, name string) (string, bool) {
	if name == "HEAD" {
		id := r.headCommit()
		return id, id != ""
	}
	for _, ref := range []string{name, "refs/heads/" + name, "refs/remotes/" + name, "refs/tags/" + name} {
		if id, ok := r.refs[ref]; ok {
			return id, true
		}
	}
	if len(name) >= 4 {
		var found []string
		for id := range s.commits {
			if strings.HasPrefix(id, strings.ToLower(name)) {
				found = append(found, id)
			}
		}
		if len(found) == 1 {
			return found[0], true
		}
	}
	return "", false
}

func (s *gitSim) revParse(r *simRepo, dir string, args []string) (string, *refusal) {
	var out []string
	shortened := false
	for _, a := range args {
		switch a {
		case "--verify", "--quiet", "-q":
		case "--short":
			shortened = true
		case "--git-common-dir", "--git-dir":
			out = append(out, r.gitDir)
		case "--show-toplevel":
			out = append(out, r.dir)
		case "--show-prefix":
			rel, err := filepath.Rel(r.dir, dir)
			if err != nil || rel == "." {
				rel = ""
			} else {
				rel = filepath.ToSlash(rel) + "/"
			}
			out = append(out, rel)
		case "--is-shallow-repository":
			out = append(out, strconv.FormatBool(r.shallow))
		case "--abbrev-ref":
			shortened = false
			out = append(out, "\x00abbrev")
		default:
			if len(out) > 0 && out[len(out)-1] == "\x00abbrev" {
				out = out[:len(out)-1]
				if a == "HEAD" && r.head != "" {
					out = append(out, r.head)
					continue
				}
				if a == "HEAD" {
					out = append(out, "HEAD")
					continue
				}
			}
			rev, tree := a, false
			if strings.HasSuffix(rev, "^{commit}") {
				rev = strings.TrimSuffix(rev, "^{commit}")
			} else if strings.HasSuffix(rev, "^{tree}") {
				rev, tree = strings.TrimSuffix(rev, "^{tree}"), true
			}
			id, ok := s.resolve(r, rev)
			if !ok {
				return "", refusedWith(128, "")
			}
			if tree {
				id = s.commits[id].tree
			}
			if shortened {
				id = id[:7]
			}
			out = append(out, id)
		}
	}
	return lines(out), nil
}

func (s *gitSim) branch(r *simRepo, args []string) (string, *refusal) {
	if len(args) == 1 && args[0] == "--show-current" {
		return lines([]string{r.head}), nil
	}
	if len(args) >= 1 && !strings.HasPrefix(args[0], "-") {
		from := r.headCommit()
		if len(args) == 2 {
			var ok bool
			if from, ok = s.resolve(r, args[1]); !ok {
				return "", refusedWith(128, "fatal: not a valid object name: '%s'", args[1])
			}
		}
		r.refs["refs/heads/"+args[0]] = from
		return "", nil
	}
	return "", refusedWith(129, "git sim: branch %v", args)
}

// write puts the files of commit id on disk in place of those of the commit checked out.
func (s *gitSim) write(r *simRepo, from, to string) {
	old, now := s.files(from), s.files(to)
	for name := range old {
		if _, kept := now[name]; !kept {
			_ = os.Remove(filepath.Join(r.dir, filepath.FromSlash(name)))
		}
	}
	for name, text := range now {
		path := filepath.Join(r.dir, filepath.FromSlash(name))
		_ = os.MkdirAll(filepath.Dir(path), 0o755)
		_ = os.WriteFile(path, []byte(text), 0o644)
	}
}

func (s *gitSim) checkout(r *simRepo, args []string) (string, *refusal) {
	create := ""
	var plain []string
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-b", "-c", "-B", "-C":
			create = args[i+1]
			i++
		case "-q", "--quiet":
		default:
			plain = append(plain, args[i])
		}
	}
	from := r.headCommit()
	if create != "" {
		at := from
		if len(plain) == 1 {
			var ok bool
			if at, ok = s.resolve(r, plain[0]); !ok {
				return "", refusedWith(128, "fatal: '%s' is not a commit", plain[0])
			}
		}
		r.refs["refs/heads/"+create] = at
		r.head = create
		s.write(r, from, at)
		return "", nil
	}
	if len(plain) != 1 {
		return "", refusedWith(129, "git sim: checkout %v", args)
	}
	if _, ok := r.refs["refs/heads/"+plain[0]]; ok {
		r.head = plain[0]
	} else if id, ok := s.resolve(r, plain[0]); ok {
		r.head, r.at = "", id
	} else {
		return "", refusedWith(1, "error: pathspec '%s' did not match any file(s) known to git", plain[0])
	}
	s.write(r, from, r.headCommit())
	return "", nil
}

// ancestors is every commit reachable from id, id included.
func (s *gitSim) ancestors(id string) map[string]bool {
	seen := map[string]bool{}
	stack := []string{id}
	for len(stack) > 0 {
		c := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if c == "" || seen[c] {
			continue
		}
		seen[c] = true
		if commit := s.commits[c]; commit != nil {
			stack = append(stack, commit.parents...)
		}
	}
	return seen
}

// base is the best common ancestor of a and b, "" for none.
func (s *gitSim) base(a, b string) string {
	ofA, ofB := s.ancestors(a), s.ancestors(b)
	var common []string
	for c := range ofA {
		if ofB[c] {
			common = append(common, c)
		}
	}
	for _, c := range common {
		best := true
		for _, other := range common {
			if other != c && s.ancestors(other)[c] {
				best = false
				break
			}
		}
		if best {
			return c
		}
	}
	return ""
}

// reachable says whether commit is reachable from a ref of r.
// remoteRepo is the repository a remote of r names, by its URL, a folder.
// rangeCommits are the commits of a range a..b (b's, not a's), a...b, or one commit's ancestry,
// newest first.
// archive answers `archive --format=tar <rev>`: the tree's files as a tar.
// lsRemote answers `ls-remote <folder>`: its refs, each with its commit.
// clone is a working copy of the bare repository origin at dir, on origin's main, origin its remote.
func (s *gitSim) clone(origin, dir string) *simRepo {
	o := s.repos[canonical(origin)]
	r := s.repo(dir, false)
	r.config["remote.origin.url"] = canonical(origin)
	for ref, id := range o.refs {
		if branch, ok := strings.CutPrefix(ref, "refs/heads/"); ok {
			r.refs["refs/remotes/origin/"+branch] = id
			if branch == "main" {
				r.refs["refs/heads/main"] = id
				s.write(r, "", id)
			}
		}
	}
	return r
}

// commitFiles commits files (beside the last commit's) on r's branch, as a test's setup does.
func (s *gitSim) commitFiles(r *simRepo, message string, files map[string]string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	from := r.headCommit()
	all := map[string]string{}
	for k, v := range s.files(from) {
		all[k] = v
	}
	for k, v := range files {
		if v == "\x00delete" {
			delete(all, k)
			continue
		}
		all[k] = v
	}
	var parents []string
	if from != "" {
		parents = []string{from}
	}
	id := s.newCommit(r, all, parents, "alice <alice@example.com>", message)
	s.write(r, from, id)
	return id
}
