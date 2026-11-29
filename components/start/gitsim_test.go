package start_test

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"kern/v4/git"
)

// sim is a git door backend over repositories held in memory, their files written to disk at each
// checkout: the commands of the update check, the refresh, the boot and the update, answered as
// git answers them (kern's gitfake knows no fetch, merge, clone or worktree yet: kern's ticket
// "the git fake answers the commands of a release refresh"). Remotes are repositories by url. It
// starts no process.
type sim struct {
	t       *testing.T
	repos   map[string]*simRepo // by folder
	urls    map[string]*simRepo // a remote by its url
	commits map[string]*simCommit
	fail    map[string]string // a command (its first words) -> git's message
	calls   []string
	n       int
	mu      sync.Mutex // the start reads remotes in goroutines of their own: one command at a time
}

type simCommit struct {
	parents []string
	files   map[string]string
}

type simRepo struct {
	dir     string
	head    string            // the commit checked out
	branch  string            // "" detached
	heads   map[string]string // branch -> commit
	tags    map[string]string // tag -> commit
	tracked map[string]string // "origin/main" -> commit
	remotes map[string]string // name -> url
	dirty   bool
}

func newSim(t *testing.T) *sim {
	s := &sim{t: t, repos: map[string]*simRepo{}, urls: map[string]*simRepo{}, commits: map[string]*simCommit{}, fail: map[string]string{}}
	t.Cleanup(git.Use(s))
	return s
}

// repo is a repository at dir (a folder of a checkout, or a remote's url), its branch main.
func (s *sim) repo(dir string) *simRepo {
	r := &simRepo{dir: dir, branch: "main", heads: map[string]string{}, tags: map[string]string{},
		tracked: map[string]string{}, remotes: map[string]string{}}
	if strings.Contains(dir, "://") {
		s.urls[dir] = r
	} else {
		s.repos[dir] = r
	}
	return r
}

// commit adds a commit of files on top of r's head (a merge where more parents are given) and
// moves r's branch, or its detached head, to it.
func (s *sim) commit(r *simRepo, files map[string]string, more ...string) string {
	s.n++
	all := map[string]string{}
	if r.head != "" {
		for k, v := range s.commits[r.head].files {
			all[k] = v
		}
	}
	for k, v := range files {
		all[k] = v
	}
	sum := sha1.Sum([]byte(fmt.Sprint(s.n, r.dir)))
	id := hex.EncodeToString(sum[:])
	var parents []string
	if r.head != "" {
		parents = append(parents, r.head)
	}
	s.commits[id] = &simCommit{append(parents, more...), all}
	s.move(r, id)
	return id
}

// release commits a se.toml at version (says, where it is given) and tags it v<version>.
func (s *sim) release(r *simRepo, version string, files map[string]string, says ...string) string {
	set := version
	if len(says) > 0 {
		set = says[0]
	}
	all := map[string]string{"se.toml": "[project]\nversion = \"" + set + "\"\n"}
	for k, v := range files {
		all[k] = v
	}
	id := s.commit(r, all)
	r.tags["v"+version] = id
	return id
}

// clone is a clone of the remote at url in dir, checked out at its head and its files on disk.
func (s *sim) clone(url, dir string) *simRepo {
	from := s.urls[url]
	r := s.repo(dir)
	r.remotes["origin"] = url
	s.fetchAll(r, from)
	r.branch = from.branch
	r.heads[r.branch] = from.head
	s.move(r, from.head)
	s.mark(dir)
	return r
}

// mark makes dir look like a checkout to the code that asks the disk: a .git folder.
func (s *sim) mark(dir string) {
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
		s.t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, ".git", "index"), nil, 0o644)
}

func (s *sim) move(r *simRepo, id string) {
	r.head = id
	if r.branch != "" {
		r.heads[r.branch] = id
	}
	if strings.Contains(r.dir, "://") {
		return
	}
	for name, text := range s.commits[id].files {
		write(s.t, filepath.Join(r.dir, filepath.FromSlash(name)), text)
	}
}

func (s *sim) fetchAll(r, from *simRepo) {
	for b, id := range from.heads {
		r.tracked["origin/"+b] = id
	}
	for t, id := range from.tags {
		r.tags[t] = id
	}
}

// ancestor says whether a is b or reaches it through b's parents.
func (s *sim) ancestor(a, b string) bool {
	if a == b {
		return true
	}
	c := s.commits[b]
	for c != nil && len(c.parents) > 0 {
		for _, p := range c.parents[1:] {
			if s.ancestor(a, p) {
				return true
			}
		}
		if c.parents[0] == a {
			return true
		}
		c = s.commits[c.parents[0]]
	}
	return false
}

// resolve is the commit name names in r: a remote-tracking branch, a branch, a tag, a commit.
func (s *sim) resolve(r *simRepo, name string) string {
	name = strings.TrimSuffix(strings.TrimPrefix(name, "refs/tags/"), "^{commit}")
	for _, refs := range []map[string]string{r.tracked, r.heads, r.tags} {
		if id, ok := refs[name]; ok {
			return id
		}
	}
	if name == "HEAD" {
		return r.head
	}
	if _, ok := s.commits[name]; ok {
		return name
	}
	return ""
}

func refusal(c git.Command, code int, said string) error {
	return &git.Error{Command: c, Code: code, Stderr: said, Err: fmt.Errorf("exit status %d", code)}
}

func (s *sim) Run(_ context.Context, c git.Command) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	args := c.Args
	for len(args) >= 2 && args[0] == "-c" {
		args = args[2:]
	}
	line := strings.Join(args, " ")
	s.calls = append(s.calls, line)
	for prefix, said := range s.fail {
		if strings.HasPrefix(line, prefix) {
			return "", refusal(c, 128, said)
		}
	}
	if args[0] == "ls-remote" {
		remote, ok := s.urls[args[len(args)-1]]
		if !ok {
			return "", refusal(c, 128, "fatal: could not read from remote repository")
		}
		var out []string
		for tag, id := range remote.tags {
			out = append(out, id+"\trefs/tags/"+tag)
		}
		sort.Strings(out)
		return strings.Join(out, "\n") + "\n", nil
	}
	if args[0] == "clone" {
		s.clone(args[len(args)-2], args[len(args)-1])
		return "", nil
	}
	r, ok := s.repos[c.Dir]
	if !ok {
		return "", refusal(c, 128, "fatal: not a git repository (or any of the parent directories): .git")
	}
	origin := s.urls[r.remotes["origin"]]
	switch {
	case line == "rev-parse --show-toplevel":
		return r.dir + "\n", nil
	case args[0] == "remote" && len(args) == 1:
		var names []string
		for name := range r.remotes {
			names = append(names, name)
		}
		sort.Strings(names)
		return strings.Join(names, "\n") + "\n", nil
	case args[0] == "remote" && args[1] == "get-url":
		if url, ok := r.remotes[args[2]]; ok {
			return url + "\n", nil
		}
		return "", refusal(c, 2, "error: No such remote '"+args[2]+"'")
	case args[0] == "remote" && args[1] == "set-url":
		r.remotes[args[2]] = args[3]
		return "", nil
	case args[0] == "status":
		if r.dirty {
			return " M notes.md\n", nil
		}
		return "", nil
	case line == "rev-parse --abbrev-ref HEAD":
		if r.branch == "" {
			return "HEAD\n", nil
		}
		return r.branch + "\n", nil
	case line == "rev-parse --short HEAD":
		return r.head[:7] + "\n", nil
	case args[0] == "rev-parse":
		if id := s.resolve(r, args[len(args)-1]); id != "" {
			return id + "\n", nil
		}
		return "", refusal(c, 128, "fatal: Needed a single revision")
	case args[0] == "rev-list":
		count := 0
		for id := range s.commits {
			if !s.ancestor(id, r.head) {
				continue
			}
			held := false
			for _, refs := range []map[string]string{r.tracked, r.tags} {
				for _, at := range refs {
					held = held || s.ancestor(id, at)
				}
			}
			if !held {
				count++
			}
		}
		return fmt.Sprint(count) + "\n", nil
	case args[0] == "fetch":
		if origin == nil {
			return "", refusal(c, 128, "fatal: '"+r.remotes["origin"]+"' does not appear to be a git repository")
		}
		s.fetchAll(r, origin)
		return "", nil
	case args[0] == "worktree" && args[1] == "add":
		at := s.repo(args[4])
		at.branch = ""
		s.move(at, args[5])
		return "", nil
	case args[0] == "worktree":
		return "", nil
	case args[0] == "checkout":
		r.branch = ""
		s.move(r, s.resolve(r, args[len(args)-1]))
		return "", nil
	case args[0] == "merge-base":
		a, b := s.resolve(r, args[2]), s.resolve(r, args[3])
		if a != "" && b != "" && s.ancestor(a, b) {
			return "", nil
		}
		return "", refusal(c, 1, "")
	case line == "merge --abort":
		return "", nil
	case args[0] == "merge" && args[2] == "--ff-only":
		target := s.resolve(r, args[3])
		if !s.ancestor(r.head, target) {
			return "", refusal(c, 128, "fatal: Not possible to fast-forward, aborting.")
		}
		s.move(r, target)
		return "", nil
	case args[0] == "merge":
		target := s.resolve(r, args[len(args)-1])
		for name, text := range s.commits[target].files {
			if mine, ok := s.commits[r.head].files[name]; ok && mine != text && s.changedSince(name, r.head, target) {
				return "", refusal(c, 1, "CONFLICT (content): Merge conflict in "+name)
			}
		}
		s.commit(r, s.commits[target].files, target)
		return "", nil
	}
	return "", errors.New("sim: unknown command git " + line)
}

// changedSince says whether both mine and theirs changed name since they parted.
func (s *sim) changedSince(name, mine, theirs string) bool {
	base := mine
	for base != "" && !s.ancestor(base, theirs) {
		base = s.commits[base].parents[0]
	}
	if base == "" {
		return true
	}
	was := s.commits[base].files[name]
	return s.commits[mine].files[name] != was && s.commits[theirs].files[name] != was
}

// has is whether a call of calls starts with prefix.
func has(calls []string, prefix string) bool {
	for _, call := range calls {
		if strings.HasPrefix(call, prefix) {
			return true
		}
	}
	return false
}
