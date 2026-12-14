// Command probe runs the cases of the jj spike (SP3) on throw-away repositories in a temporary folder. Each case
// has a Git repository and a bare repository as its origin, both local. It prints one block per case and a verdict
// line "CASE <id> held|failed: <reason>". Usage: go run . <path to jj> <path to se or "">.
package main

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

var jj, se string

// how is the undo of a case: "undo1" (one jj undo), "undo2" (two jj undo), or "restore" (jj op restore to the
// operation recorded just before the Git step, as a side tool would record it).
var how string

// mark and markBranch are the operation id and Git branch the last colocateIn or before() recorded.
var mark, markBranch string

func main() {
	jj, se = os.Args[1], ""
	if len(os.Args) > 2 {
		se = os.Args[2]
	}
	fmt.Println("jj:", out("", jj, "--version"), " git:", out("", "git", "--version"))
	for _, c := range []struct {
		id string
		f  func(string) (bool, string)
	}{
		{"J-1 colocate", colocate}, {"J-2 se-checks", seChecks}, {"J-3 undo-commit", undoCommit},
		{"J-4 undo-merge", undoMerge}, {"J-5 undo-checkout", undoCheckout}, {"J-6 undo-reset", undoReset},
		{"J-8a batch-a", batchA}, {"J-8b batch-b", batchB}, {"J-12 undo-dirty", undoDirty}, {"J-13 snap-dirty", snapDirty}, {"J-11a push-hooks", pushHooks},
		{"J-11b commit-hooks", commitHooks}, {"J-11c buildvcs", buildvcs}, {"J-11d jj-only", jjOnly},
		{"J-11e jj-push", jjPush},
	} {
		hows := []string{""}
		if strings.Contains(c.id, "snap-") {
			hows = []string{"restore+switch", "git-snapshot"}
		} else if strings.Contains(c.id, "undo-") || strings.Contains(c.id, "batch") {
			hows = []string{"undo1", "undo2", "restore", "restore+switch", "git-reflog"}
		}
		for _, h := range hows {
			how = h
			id := strings.TrimSpace(c.id + " " + h)
			dir, _ := os.MkdirTemp("", "sp3-")
			fmt.Printf("\n=== %s (%s)\n", id, dir)
			bare := setup(dir)
			before := refs(bare)
			ok, why := c.f(dir)
			if after := refs(bare); after != before && !strings.HasPrefix(c.id, "J-11e") {
				ok, why = false, why+"; the bare remote changed (J-7 failed)"
			} else if !strings.HasPrefix(c.id, "J-11e") {
				why += "; bare remote unchanged"
			}
			v := "held"
			if !ok {
				v = "failed"
			}
			fmt.Printf("CASE %s %s: %s\n", id, v, why)
			os.RemoveAll(dir)
		}
	}
}

// run runs a program in dir and returns its combined output; a failure is printed, not fatal.
func run(dir, prog string, args ...string) (string, error) {
	c := exec.Command(prog, args...)
	c.Dir = dir
	c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.invalid",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.invalid", "JJ_USER=t", "JJ_EMAIL=t@example.invalid",
		"GIT_AUTHOR_DATE=2000-01-01T00:00:00Z", "GIT_COMMITTER_DATE=2000-01-01T00:00:00Z")
	b, err := c.CombinedOutput()
	fmt.Printf("$ %s %s\n%s", filepath.Base(prog), strings.Join(args, " "), indent(string(b)))
	if err != nil {
		fmt.Printf("  (exit: %v)\n", err)
	}
	return string(b), err
}

func out(dir, prog string, args ...string) string {
	c := exec.Command(prog, args...)
	c.Dir = dir
	b, _ := c.CombinedOutput()
	return strings.TrimSpace(string(b))
}

func indent(s string) string {
	if s == "" {
		return ""
	}
	return "  " + strings.ReplaceAll(strings.TrimRight(s, "\n"), "\n", "\n  ") + "\n"
}

func write(dir, name, text string) { os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644) }

// setup makes dir/repo with one commit on main, and dir/origin.git as its bare origin with main pushed.
func setup(dir string) string {
	bare, repo := filepath.Join(dir, "origin.git"), filepath.Join(dir, "repo")
	out(dir, "git", "init", "-q", "--bare", "-b", "main", bare)
	out(dir, "git", "init", "-q", "-b", "main", repo)
	write(repo, "a.txt", "one\n")
	run(repo, "git", "add", "a.txt")
	run(repo, "git", "commit", "-q", "-m", "first")
	run(repo, "git", "remote", "add", "origin", bare)
	run(repo, "git", "push", "-q", "origin", "main")
	return bare
}

// refs is a hash of all refs of a repository (J3).
func refs(repo string) string {
	s := out(repo, "git", "for-each-ref")
	return fmt.Sprintf("%x", sha256.Sum256([]byte(s)))[:12]
}

// state is what SE's version control door reads (J4), plus a hash of the working tree files outside .git and .jj.
type state struct{ status, log, refs, head, branch, tree string }

func read(repo string) state {
	var files []string
	filepath.WalkDir(repo, func(p string, d fs.DirEntry, _ error) error {
		if d.IsDir() && (d.Name() == ".git" || d.Name() == ".jj") {
			return filepath.SkipDir
		}
		if !d.IsDir() {
			b, _ := os.ReadFile(p)
			r, _ := filepath.Rel(repo, p)
			files = append(files, r+"="+string(b))
		}
		return nil
	})
	sort.Strings(files)
	var own []string // the refs of Git's own namespaces; jj's refs/jj/keep/* are counted apart (jjRefs)
	for _, l := range strings.Split(out(repo, "git", "for-each-ref"), "\n") {
		if !strings.Contains(l, "\trefs/jj/") {
			own = append(own, l)
		}
	}
	return state{out(repo, "git", "status", "--porcelain"),
		out(repo, "git", "log", "--branches", "--remotes", "--tags", "--oneline"),
		strings.Join(own, "\n"), out(repo, "git", "rev-parse", "HEAD"),
		out(repo, "git", "symbolic-ref", "-q", "--short", "HEAD"),
		fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(files, "\x00"))))[:12]}
}

// diff names the fields of two states that differ, with both values.
func diff(a, b state) string {
	var d []string
	add := func(n, x, y string) {
		if x != y {
			d = append(d, fmt.Sprintf("%s: %q -> %q", n, x, y))
		}
	}
	add("status", a.status, b.status)
	add("log", a.log, b.log)
	add("refs", a.refs, b.refs)
	add("head", a.head, b.head)
	add("branch", a.branch, b.branch)
	add("tree", a.tree, b.tree)
	return strings.Join(d, "; ")
}

func colocateIn(repo string) {
	if strings.HasPrefix(how, "git-") { // Git alone: no jj in the folder
		return
	}
	run(repo, jj, "git", "init", "--colocate")
	before(repo)
}

// before records the current operation id; restore goes back to it.
func before(repo string) {
	mark = out(repo, jj, "op", "log", "--no-graph", "-n", "1", "-T", "id")
	markBranch = out(repo, "git", "symbolic-ref", "-q", "--short", "HEAD")
	fmt.Println("  mark", mark[:12], markBranch)
}

// summary is a short form of a diff for the verdict line.
func same(a, b state) (bool, string) {
	if d := diff(a, b); d != "" {
		fmt.Println("  DIFF", d)
		return false, "differs in " + fields(a, b)
	}
	return true, "Git reads the same status, log, refs, HEAD, branch and files"
}

func fields(a, b state) string {
	var f []string
	for _, p := range [][3]string{{"status", a.status, b.status}, {"log", a.log, b.log}, {"refs", a.refs, b.refs},
		{"head", a.head, b.head}, {"branch", a.branch, b.branch}, {"files", a.tree, b.tree}} {
		if p[1] != p[2] {
			f = append(f, p[0])
		}
	}
	return strings.Join(f, ", ")
}

func colocate(dir string) (bool, string) {
	repo := filepath.Join(dir, "repo")
	b := read(repo)
	colocateIn(repo)
	a := read(repo)
	ok, why := same(b, a)
	run(repo, "git", "status", "--porcelain", "--ignored")
	all := out(repo, "git", "log", "--all", "--oneline")
	return ok, fmt.Sprintf("%s; jj adds %d refs/jj/keep refs, and git log --all shows %d commits instead of 1",
		why, jjRefs(repo), len(strings.Split(all, "\n")))
}

func seChecks(dir string) (bool, string) {
	if se == "" {
		return false, "no se program given"
	}
	repo := filepath.Join(dir, "repo")
	cmds := [][]string{{"status"}, {"check"}, {"state"}}
	var b []string
	for _, c := range cmds {
		o, _ := run(repo, se, c...)
		b = append(b, o)
	}
	colocateIn(repo)
	for i, c := range cmds {
		if a, _ := run(repo, se, c...); strings.TrimSpace(a) != strings.TrimSpace(b[i]) {
			return false, "se " + c[0] + " differs after colocation"
		}
	}
	return true, "se status, se check and se state give the same answers before and after colocation"
}

// undoLast runs jj op log and jj op undo, and prints the op log after.
func undo(repo string) {
	run(repo, jj, "op", "log", "--no-graph", "-T", `id.short() ++ " " ++ description ++ "\n"`, "-n", "5")
	switch how {
	case "undo1":
		run(repo, jj, "undo")
	case "undo2":
		run(repo, jj, "undo")
		run(repo, jj, "undo")
	case "restore":
		run(repo, jj, "op", "restore", mark)
	case "git-reflog":
		gitUndo(repo)
	case "restore+switch":
		run(repo, jj, "op", "restore", mark)
		if markBranch != "" {
			run(repo, "git", "switch", markBranch)
		}
	}
	run(repo, jj, "op", "log", "--no-graph", "-T", `id.short() ++ " " ++ description ++ "\n"`, "-n", "3")
}

func undoCommit(dir string) (bool, string) {
	repo := filepath.Join(dir, "repo")
	colocateIn(repo)
	b := read(repo)
	write(repo, "a.txt", "two\n")
	run(repo, "git", "commit", "-q", "-am", "second")
	undo(repo)
	return same(b, read(repo))
}

func undoMerge(dir string) (bool, string) {
	repo := filepath.Join(dir, "repo")
	run(repo, "git", "checkout", "-q", "-b", "feature")
	write(repo, "a.txt", "feature\n")
	run(repo, "git", "commit", "-q", "-am", "feature")
	run(repo, "git", "checkout", "-q", "main")
	write(repo, "a.txt", "main\n")
	run(repo, "git", "commit", "-q", "-am", "main side")
	colocateIn(repo)
	b := read(repo)
	run(repo, "git", "merge", "feature")
	write(repo, "a.txt", "resolved by hand\n")
	run(repo, "git", "add", "a.txt")
	run(repo, "git", "commit", "-q", "--no-edit")
	undo(repo)
	return same(b, read(repo))
}

func undoCheckout(dir string) (bool, string) {
	repo := filepath.Join(dir, "repo")
	run(repo, "git", "checkout", "-q", "-b", "other")
	write(repo, "b.txt", "other\n")
	run(repo, "git", "add", "b.txt")
	run(repo, "git", "commit", "-q", "-m", "other")
	run(repo, "git", "checkout", "-q", "main")
	colocateIn(repo)
	b := read(repo)
	run(repo, "git", "checkout", "-q", "other")
	undo(repo)
	return same(b, read(repo))
}

func undoReset(dir string) (bool, string) {
	repo := filepath.Join(dir, "repo")
	write(repo, "a.txt", "two\n")
	run(repo, "git", "commit", "-q", "-am", "second")
	colocateIn(repo)
	b := read(repo)
	run(repo, "git", "reset", "-q", "--hard", "HEAD~1")
	undo(repo)
	return same(b, read(repo))
}

// batchA: one Git commit after the last jj command, one undo.
func batchA(dir string) (bool, string) { return batch(dir, 1) }

// batchB: three Git commits with no jj command between, one undo.
func batchB(dir string) (bool, string) { return batch(dir, 3) }

func batch(dir string, n int) (bool, string) {
	repo := filepath.Join(dir, "repo")
	colocateIn(repo)
	var states []state
	for i := 0; i < n; i++ {
		states = append(states, read(repo))
		write(repo, "a.txt", fmt.Sprintf("step %d\n", i))
		run(repo, "git", "commit", "-q", "-am", fmt.Sprintf("step %d", i))
	}
	undo(repo)
	after := read(repo)
	for i := len(states) - 1; i >= 0; i-- {
		if diff(states[i], after) == "" {
			return true, fmt.Sprintf("the undo took back %d of %d Git commits", n-i, n)
		}
	}
	for i := len(states) - 1; i >= 0; i-- {
		x := states[i]
		x.branch = after.branch
		if diff(x, after) == "" {
			return false, fmt.Sprintf("the undo took back %d of %d Git commits, but left HEAD detached", n-i, n)
		}
	}
	fmt.Println("  DIFF to the first state:", diff(states[0], after))
	return false, fmt.Sprintf("after the undo the state equals none of the %d states before the Git commits", n)
}

// pushHooks: does jj git push run Git's pre-push hook?
func pushHooks(dir string) (bool, string) {
	repo := filepath.Join(dir, "repo")
	hook := filepath.Join(repo, ".git", "hooks", "pre-push")
	os.WriteFile(hook, []byte("#!/bin/sh\necho ran > \"$(git rev-parse --git-dir)/pre-push-ran\"\nexit 1\n"), 0o755)
	colocateIn(repo)
	write(repo, "a.txt", "two\n")
	run(repo, jj, "commit", "-m", "second")
	run(repo, jj, "bookmark", "track", "main", "--remote", "origin")
	run(repo, jj, "bookmark", "set", "main", "-r", "@-")
	run(repo, jj, "git", "push", "--bookmark", "main", "--dry-run")
	_, err := os.Stat(filepath.Join(repo, ".git", "pre-push-ran"))
	if err == nil {
		return true, "jj git push --dry-run ran Git's pre-push hook"
	}
	_, gerr := run(repo, "git", "push", "--dry-run", "origin", "main")
	_, err = os.Stat(filepath.Join(repo, ".git", "pre-push-ran"))
	return false, fmt.Sprintf("jj git push did not run Git's pre-push hook (git push did: %v, refused: %v)", err == nil, gerr != nil)
}

func commitHooks(dir string) (bool, string) {
	repo := filepath.Join(dir, "repo")
	hook := filepath.Join(repo, ".git", "hooks", "pre-commit")
	os.WriteFile(hook, []byte("#!/bin/sh\necho ran > \"$(git rev-parse --git-dir)/pre-commit-ran\"\nexit 1\n"), 0o755)
	colocateIn(repo)
	write(repo, "a.txt", "two\n")
	_, err := run(repo, jj, "commit", "-m", "second")
	if _, e := os.Stat(filepath.Join(repo, ".git", "pre-commit-ran")); e == nil {
		return true, "jj commit ran Git's pre-commit hook"
	}
	return false, fmt.Sprintf("jj commit did not run Git's pre-commit hook; the commit was made: %v", err == nil)
}

// buildvcs: does go build (default -buildvcs=auto) work in a colocated repository and in a jj-only one?
func buildvcs(dir string) (bool, string) {
	mk := func(repo string) {
		write(repo, "go.mod", "module p\n\ngo 1.22\n")
		write(repo, "main.go", "package main\n\nfunc main() {}\n")
	}
	repo := filepath.Join(dir, "repo")
	mk(repo)
	colocateIn(repo)
	_, e1 := run(repo, "go", "build", "-o", filepath.Join(dir, "p1"), ".")
	v1 := out(dir, "go", "version", "-m", filepath.Join(dir, "p1"))
	only := filepath.Join(dir, "only")
	os.Mkdir(only, 0o755)
	run(only, jj, "git", "init", "--no-colocate")
	mk(only)
	_, e2 := run(only, "go", "build", "-o", filepath.Join(dir, "p2"), ".")
	v2 := out(dir, "go", "version", "-m", filepath.Join(dir, "p2"))
	fmt.Print(indent(v1), indent(v2))
	return e1 == nil && e2 == nil, fmt.Sprintf("colocated: built %v, vcs stamp %v; jj only: built %v, vcs stamp %v",
		e1 == nil, strings.Contains(v1, "vcs=git"), e2 == nil, strings.Contains(v2, "vcs="))
}

// jjOnly: a jj repository without colocation; what Git and SE's door see.
func jjOnly(dir string) (bool, string) {
	only := filepath.Join(dir, "only")
	os.Mkdir(only, 0o755)
	run(only, jj, "git", "clone", "--no-colocate", filepath.Join(dir, "origin.git"), ".")
	_, err := run(only, "git", "status")
	run(only, "ls", "-a")
	if err != nil {
		return false, "git (and so SE's version control door) finds no repository in a jj-only folder"
	}
	return true, "git reads the jj-only folder"
}

// jjPush: jj git push to the bare remote of a branch; the remote must get exactly the commit.
func jjPush(dir string) (bool, string) {
	repo := filepath.Join(dir, "repo")
	colocateIn(repo)
	write(repo, "a.txt", "two\n")
	run(repo, jj, "commit", "-m", "second")
	run(repo, jj, "bookmark", "create", "work", "-r", "@-")
	run(repo, jj, "bookmark", "track", "work", "--remote", "origin")
	_, err := run(repo, jj, "git", "push", "--bookmark", "work")
	got := out(filepath.Join(dir, "origin.git"), "git", "log", "--oneline", "work")
	return err == nil && strings.Contains(got, "second"), "jj git push of a new bookmark to the bare remote: " +
		strings.ReplaceAll(got, "\n", " | ")
}

// jjRefs counts jj's own refs in the Git repository.
func jjRefs(repo string) int {
	return strings.Count(out(repo, "git", "for-each-ref", "refs/jj/"), "\n") + 1
}

// gitUndo takes back the last step of Git's reflog with Git alone: a checkout goes back to the branch it left;
// any other step resets the branch to where it was (reset --keep keeps uncommitted edits or refuses).
func gitUndo(repo string) {
	last := out(repo, "git", "reflog", "-1", "--format=%gs")
	fmt.Println("  reflog:", last)
	if from, ok := strings.CutPrefix(last, "checkout: moving from "); ok {
		run(repo, "git", "checkout", "-q", strings.Fields(from)[0])
		return
	}
	run(repo, "git", "reset", "-q", "--keep", "HEAD@{1}")
}

// undoDirty: an uncommitted edit, then git reset --hard of the last commit, with no jj command between the edit
// and the reset. Is the edit back after the undo?
func undoDirty(dir string) (bool, string) {
	repo := filepath.Join(dir, "repo")
	write(repo, "a.txt", "two\n")
	run(repo, "git", "commit", "-q", "-am", "second")
	colocateIn(repo)
	write(repo, "b.txt", "uncommitted\n")
	run(repo, "git", "add", "b.txt")
	write(repo, "a.txt", "edited, not committed\n")
	b := read(repo)
	run(repo, "git", "reset", "-q", "--hard", "HEAD~1")
	undo(repo)
	ok, why := same(b, read(repo))
	got, _ := os.ReadFile(filepath.Join(repo, "a.txt"))
	return ok, fmt.Sprintf("%s; a.txt after the undo: %q", why, strings.TrimSpace(string(got)))
}

// snapDirty: like undoDirty, but a snapshot is taken after the edit and before the reset: jj by any jj command
// (before() runs jj op log, which snapshots the working copy), Git by git stash create kept under a ref of SE's.
func snapDirty(dir string) (bool, string) {
	repo := filepath.Join(dir, "repo")
	write(repo, "a.txt", "two\n")
	run(repo, "git", "commit", "-q", "-am", "second")
	colocateIn(repo)
	write(repo, "a.txt", "edited, not committed\n")
	b := read(repo)
	var snap string
	if how == "git-snapshot" {
		snap = out(repo, "git", "stash", "create")
		run(repo, "git", "update-ref", "refs/se/snap", snap)
	} else {
		before(repo)
	}
	run(repo, "git", "reset", "-q", "--hard", "HEAD~1")
	if how == "git-snapshot" {
		gitUndo(repo)
		run(repo, "git", "stash", "apply", "-q", snap)
		run(repo, "git", "update-ref", "-d", "refs/se/snap")
	} else {
		undo(repo)
	}
	ok, why := same(b, read(repo))
	got, _ := os.ReadFile(filepath.Join(repo, "a.txt"))
	return ok, fmt.Sprintf("%s; a.txt after the undo: %q", why, strings.TrimSpace(string(got)))
}
