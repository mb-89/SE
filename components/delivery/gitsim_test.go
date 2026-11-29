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
	case "diff":
		return s.diff(r, rest)
	case "ls-tree":
		return s.lsTree(r, rest)
	case "status":
		return s.status(r)
	case "for-each-ref":
		return s.forEachRef(r, rest)
	case "cat-file":
		return s.catFile(r, rest)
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

func (s *gitSim) mergeBase(r *simRepo, args []string) (string, *refusal) {
	if len(args) == 3 && args[0] == "--is-ancestor" {
		a, okA := s.resolve(r, args[1])
		b, okB := s.resolve(r, args[2])
		if !okA || !okB {
			return "", refusedWith(128, "fatal: Not a valid object name")
		}
		if s.ancestors(b)[a] {
			return "", nil
		}
		return "", refusedWith(1, "")
	}
	var ids []string
	for _, a := range args {
		id, ok := s.resolve(r, a)
		if !ok {
			return "", refusedWith(128, "fatal: Not a valid object name %s", a)
		}
		ids = append(ids, id)
	}
	if len(ids) < 2 {
		return "", refusedWith(129, "git sim: merge-base takes two commits")
	}
	base := ids[0]
	for _, id := range ids[1:] {
		base = s.base(base, id)
	}
	if base == "" {
		return "", refusedWith(1, "")
	}
	return base + "\n", nil
}

func (s *gitSim) merge(r *simRepo, args []string, env []string) (string, *refusal) {
	var plain []string
	message := ""
	ffOnly := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--no-edit", "-q", "--quiet", "--no-ff":
		case "--ff-only":
			ffOnly = true
		case "-m":
			message = args[i+1]
			i++
		default:
			plain = append(plain, args[i])
		}
	}
	if len(plain) != 1 {
		return "", refusedWith(129, "git sim: merge takes one commit")
	}
	theirs, ok := s.resolve(r, plain[0])
	if !ok {
		return "", refusedWith(1, "merge: %s - not something we can merge", plain[0])
	}
	ours := r.headCommit()
	if s.ancestors(ours)[theirs] {
		return "Already up to date.\n", nil
	}
	if ours == "" || s.ancestors(theirs)[ours] {
		s.write(r, ours, theirs)
		if r.head == "" {
			r.at = theirs
		} else {
			r.refs["refs/heads/"+r.head] = theirs
		}
		return fmt.Sprintf("Updating %s..%s\nFast-forward\n", short7(ours), short7(theirs)), nil
	}
	if ffOnly {
		return "", refusedWith(128, "fatal: Not possible to fast-forward, aborting.")
	}
	base := s.base(ours, theirs)
	merged, conflicts := map[string]string{}, []string{}
	a, b, o := s.files(ours), s.files(theirs), s.files(base)
	names := map[string]bool{}
	for _, m := range []map[string]string{a, b, o} {
		for k := range m {
			names[k] = true
		}
	}
	for name := range names {
		av, aok := a[name]
		bv, bok := b[name]
		ov, ook := o[name]
		switch {
		case aok == bok && av == bv:
			if aok {
				merged[name] = av
			}
		case aok == ook && av == ov:
			if bok {
				merged[name] = bv
			}
		case bok == ook && bv == ov:
			if aok {
				merged[name] = av
			}
		default:
			conflicts = append(conflicts, name)
		}
	}
	if len(conflicts) > 0 {
		sort.Strings(conflicts)
		var said []string
		for _, name := range conflicts {
			said = append(said, "CONFLICT (content): Merge conflict in "+name)
		}
		return strings.Join(said, "\n") + "\n", refusedWith(1, "Automatic merge failed; fix conflicts and then commit the result.")
	}
	author, bad := s.identity(r, env)
	if bad != nil {
		return "", bad
	}
	if message == "" {
		message = "Merge " + plain[0]
	}
	s.newCommit(r, merged, []string{ours, theirs}, author, message)
	s.write(r, ours, r.headCommit())
	return "Merge made by the 'ort' strategy.\n", nil
}

func short7(id string) string {
	if len(id) > 7 {
		return id[:7]
	}
	return id
}

// remoteRepo is the repository a remote of r names, by its URL, a folder.
func (s *gitSim) remoteRepo(r *simRepo, name string) (*simRepo, *refusal) {
	url, ok := r.config["remote."+strings.ToLower(name)+".url"]
	if !ok {
		return nil, refusedWith(128, "fatal: '%s' does not appear to be a git repository", name)
	}
	other := s.repos[canonical(url)]
	if other == nil {
		return nil, refusedWith(128, "fatal: '%s' does not appear to be a git repository", url)
	}
	return other, nil
}

func (s *gitSim) fetch(r *simRepo, args []string) (string, *refusal) {
	name := "origin"
	var plain []string
	for _, a := range args {
		switch {
		case a == "--unshallow":
			r.shallow = false
		case strings.HasPrefix(a, "-"):
		default:
			plain = append(plain, a)
		}
	}
	if len(plain) > 0 {
		name = plain[0]
	}
	other, bad := s.remoteRepo(r, name)
	if bad != nil {
		return "", bad
	}
	for ref, id := range other.refs {
		if branch, ok := strings.CutPrefix(ref, "refs/heads/"); ok {
			r.refs["refs/remotes/"+name+"/"+branch] = id
		}
		if strings.HasPrefix(ref, "refs/tags/") {
			r.refs[ref] = id
		}
	}
	return "", nil
}

func (s *gitSim) push(r *simRepo, args []string) (string, *refusal) {
	var plain []string
	force := false
	for _, a := range args {
		switch a {
		case "-u", "--set-upstream", "-q", "--quiet", "--no-verify":
		case "--force", "-f", "--force-with-lease":
			force = true
		default:
			plain = append(plain, a)
		}
	}
	if len(plain) != 2 {
		return "", refusedWith(129, "git sim: push takes a remote and a refspec")
	}
	other, bad := s.remoteRepo(r, plain[0])
	if bad != nil {
		return "", bad
	}
	src, dst, found := strings.Cut(plain[1], ":")
	if !found {
		dst = src
	}
	dst = strings.TrimPrefix(dst, "refs/heads/")
	id, ok := s.resolve(r, src)
	if !ok {
		return "", refusedWith(1, "error: src refspec %s does not match any", src)
	}
	if old := other.refs["refs/heads/"+dst]; old != "" && !force && !s.ancestors(id)[old] {
		return "", refusedWith(1, " ! [rejected]        %s -> %s (non-fast-forward)\nerror: failed to push some refs", src, dst)
	}
	other.refs["refs/heads/"+dst] = id
	r.refs["refs/remotes/"+plain[0]+"/"+dst] = id
	return "", nil
}

func (s *gitSim) show(r *simRepo, args []string) (string, *refusal) {
	for _, a := range args {
		if rev, path, ok := strings.Cut(a, ":"); ok && !strings.HasPrefix(a, "-") {
			id, found := s.resolve(r, rev)
			if !found {
				return "", refusedWith(128, "fatal: invalid object name '%s'.", rev)
			}
			text, has := s.files(id)[path]
			if !has {
				return "", refusedWith(128, "fatal: path '%s' does not exist in '%s'", path, rev)
			}
			return text, nil
		}
	}
	format, rev := "", "HEAD"
	for _, a := range args {
		switch {
		case strings.HasPrefix(a, "--format="), strings.HasPrefix(a, "--pretty=format:"):
			format = a[strings.Index(a, ":")+1:]
			if strings.HasPrefix(a, "--format=") {
				format = strings.TrimPrefix(a, "--format=")
			}
		case strings.HasPrefix(a, "-"):
		default:
			rev = a
		}
	}
	id, ok := s.resolve(r, rev)
	if !ok {
		return "", refusedWith(128, "fatal: bad revision '%s'", rev)
	}
	return s.format(s.commits[id], format) + "\n", nil
}

func (s *gitSim) format(c *simCommit, format string) string {
	if format == "" {
		format = "%H"
	}
	subject, body, _ := strings.Cut(c.message, "\n")
	name, email, _ := strings.Cut(strings.TrimSuffix(c.author, ">"), " <")
	replacer := strings.NewReplacer("%H", c.id, "%h", c.id[:7], "%T", c.tree, "%P", strings.Join(c.parents, " "),
		"%s", subject, "%B", c.message, "%b", strings.TrimPrefix(body, "\n"), "%an", name, "%ae", email,
		"%cn", name, "%ce", email, "%n", "\n", "%x00", "\x00", "%x1f", "\x1f", "%x1e", "\x1e")
	return replacer.Replace(format)
}

// rangeCommits are the commits of a range a..b (b's, not a's), a...b, or one commit's ancestry,
// newest first.
func (s *gitSim) rangeCommits(r *simRepo, spec string) ([]string, *refusal) {
	var include, exclude []string
	switch {
	case strings.Contains(spec, "..."):
		a, b, _ := strings.Cut(spec, "...")
		include, exclude = []string{a, b}, nil
		ia, _ := s.resolve(r, a)
		ib, _ := s.resolve(r, b)
		if base := s.base(ia, ib); base != "" {
			exclude = []string{base}
		}
	case strings.Contains(spec, ".."):
		a, b, _ := strings.Cut(spec, "..")
		include, exclude = []string{b}, []string{a}
	default:
		include = []string{spec}
	}
	seen := map[string]bool{}
	for _, e := range exclude {
		id, ok := s.resolve(r, e)
		if !ok {
			return nil, refusedWith(128, "fatal: bad revision '%s'", e)
		}
		for c := range s.ancestors(id) {
			seen[c] = true
		}
	}
	var out []string
	for _, in := range include {
		id, ok := s.resolve(r, in)
		if !ok {
			return nil, refusedWith(128, "fatal: bad revision '%s'", in)
		}
		for c := range s.ancestors(id) {
			if !seen[c] {
				seen[c] = true
				out = append(out, c)
			}
		}
	}
	// Newest first: a commit before its parents, by creation order.
	order := map[string]int{}
	for _, c := range out {
		order[c] = s.depth(c)
	}
	sort.SliceStable(out, func(i, j int) bool { return order[out[i]] > order[out[j]] })
	return out, nil
}

func (s *gitSim) depth(id string) int {
	c := s.commits[id]
	if c == nil || len(c.parents) == 0 {
		return 0
	}
	best := 0
	for _, p := range c.parents {
		if d := s.depth(p); d > best {
			best = d
		}
	}
	return best + 1
}

func (s *gitSim) log(r *simRepo, args []string) (string, *refusal) {
	format, spec := "", "HEAD"
	for _, a := range args {
		switch {
		case strings.HasPrefix(a, "--format="):
			format = strings.TrimPrefix(a, "--format=")
		case strings.HasPrefix(a, "--pretty=format:"):
			format = strings.TrimPrefix(a, "--pretty=format:")
		case strings.HasPrefix(a, "-"):
		default:
			spec = a
		}
	}
	ids, bad := s.rangeCommits(r, spec)
	if bad != nil {
		return "", bad
	}
	var out []string
	for _, id := range ids {
		out = append(out, s.format(s.commits[id], format))
	}
	return lines(out), nil
}

func (s *gitSim) revList(r *simRepo, args []string) (string, *refusal) {
	count := false
	spec := ""
	for _, a := range args {
		switch {
		case a == "--count":
			count = true
		case strings.HasPrefix(a, "-"):
		default:
			spec = a
		}
	}
	ids, bad := s.rangeCommits(r, spec)
	if bad != nil {
		return "", bad
	}
	if count {
		return strconv.Itoa(len(ids)) + "\n", nil
	}
	return lines(ids), nil
}

func (s *gitSim) diff(r *simRepo, args []string) (string, *refusal) {
	mode := "patch"
	var revs []string
	paths := false
	var only []string
	for _, a := range args {
		switch {
		case a == "--name-status":
			mode = "status"
		case a == "--name-only":
			mode = "names"
		case a == "--":
			paths = true
		case paths:
			only = append(only, a)
		case strings.HasPrefix(a, "-"):
		default:
			revs = append(revs, a)
		}
	}
	var from, to map[string]string
	switch {
	case len(revs) == 1 && strings.Contains(revs[0], "..."):
		a, b, _ := strings.Cut(revs[0], "...")
		ia, okA := s.resolve(r, a)
		ib, okB := s.resolve(r, b)
		if !okA || !okB {
			return "", refusedWith(128, "fatal: bad revision '%s'", revs[0])
		}
		from, to = s.files(s.base(ia, ib)), s.files(ib)
	case len(revs) == 1 && strings.Contains(revs[0], ".."):
		a, b, _ := strings.Cut(revs[0], "..")
		revs = []string{a, b}
		fallthrough
	case len(revs) == 2:
		ia, okA := s.resolve(r, revs[0])
		ib, okB := s.resolve(r, revs[1])
		if !okA || !okB {
			return "", refusedWith(128, "fatal: bad revision")
		}
		from, to = s.files(ia), s.files(ib)
	case len(revs) == 1:
		ia, ok := s.resolve(r, revs[0])
		if !ok {
			return "", refusedWith(128, "fatal: bad revision '%s'", revs[0])
		}
		from, to = s.files(ia), s.disk(r)
	default:
		from, to = s.files(r.headCommit()), s.disk(r)
	}
	names := map[string]bool{}
	for k := range from {
		names[k] = true
	}
	for k := range to {
		names[k] = true
	}
	var out []string
	for _, name := range sortedKeys(boolsToStrings(names)) {
		if len(only) > 0 && !within(name, only) {
			continue
		}
		a, aok := from[name]
		b, bok := to[name]
		if aok && bok && a == b {
			continue
		}
		switch mode {
		case "names":
			out = append(out, name)
		case "status":
			status := "M"
			if !aok {
				status = "A"
			} else if !bok {
				status = "D"
			}
			out = append(out, status+"\t"+name)
		default:
			out = append(out, "diff --git a/"+name+" b/"+name, "--- a/"+name, "+++ b/"+name)
			for _, l := range strings.Split(strings.TrimSuffix(a, "\n"), "\n") {
				if aok {
					out = append(out, "-"+l)
				}
			}
			for _, l := range strings.Split(strings.TrimSuffix(b, "\n"), "\n") {
				if bok {
					out = append(out, "+"+l)
				}
			}
		}
	}
	return lines(out), nil
}

func boolsToStrings(m map[string]bool) map[string]string {
	out := map[string]string{}
	for k := range m {
		out[k] = ""
	}
	return out
}

func within(name string, specs []string) bool {
	for _, s := range specs {
		if name == s || strings.HasPrefix(name, strings.TrimSuffix(s, "/")+"/") {
			return true
		}
	}
	return false
}

func (s *gitSim) lsTree(r *simRepo, args []string) (string, *refusal) {
	rev := "HEAD"
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			rev = a
		}
	}
	id, ok := s.resolve(r, rev)
	if !ok {
		return "", refusedWith(128, "fatal: Not a valid object name %s", rev)
	}
	return lines(sortedKeys(s.files(id))), nil
}

func (s *gitSim) status(r *simRepo) (string, *refusal) {
	head, disk := s.files(r.headCommit()), s.disk(r)
	var out []string
	for _, name := range sortedKeys(disk) {
		if old, ok := head[name]; !ok {
			out = append(out, "?? "+name)
		} else if old != disk[name] {
			out = append(out, " M "+name)
		}
	}
	for _, name := range sortedKeys(head) {
		if _, ok := disk[name]; !ok {
			out = append(out, " D "+name)
		}
	}
	return lines(out), nil
}

func (s *gitSim) forEachRef(r *simRepo, args []string) (string, *refusal) {
	format := "%(objectname) commit\t%(refname)"
	var prefixes []string
	for _, a := range args {
		switch {
		case strings.HasPrefix(a, "--format="):
			format = strings.TrimPrefix(a, "--format=")
		case strings.HasPrefix(a, "-"):
		default:
			prefixes = append(prefixes, a)
		}
	}
	var out []string
	for _, ref := range sortedKeys(r.refs) {
		if len(prefixes) > 0 && !within(ref, prefixes) {
			continue
		}
		short := strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(ref, "refs/heads/"), "refs/remotes/"), "refs/tags/")
		line := strings.NewReplacer("%(refname)", ref, "%(refname:short)", short, "%(objectname)", r.refs[ref]).Replace(format)
		out = append(out, line)
	}
	return lines(out), nil
}

func (s *gitSim) catFile(r *simRepo, args []string) (string, *refusal) {
	if len(args) == 2 && args[0] == "-e" {
		if rev, path, ok := strings.Cut(args[1], ":"); ok {
			id, found := s.resolve(r, rev)
			if _, has := s.files(id)[path]; found && has {
				return "", nil
			}
			return "", refusedWith(128, "")
		}
		if _, ok := s.resolve(r, args[1]); ok {
			return "", nil
		}
		return "", refusedWith(128, "")
	}
	return "", refusedWith(129, "git sim: cat-file %v", args)
}

// --- the tests' own setup, no command ---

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
