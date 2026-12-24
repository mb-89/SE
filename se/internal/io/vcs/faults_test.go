package vcs

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	sio "se/internal/io"
)

// failingGit is a git that passes each call on, but fails the call number SE_FAIL: a full disk, a lock of another git.
const failingGit = `#!/bin/sh
n=$(($(cat "$SE_COUNT" 2>/dev/null || echo 0) + 1))
echo $n > "$SE_COUNT"
if [ $n = "$SE_FAIL" ]; then echo "fatal: the disk is full" >&2; exit 128; fi
exec "$SE_GIT" "$@"
`

// Each call of the door starts git once or more. When one of them fails, the call gives an error or the right answer,
// never a wrong one, and an uncommitted change of the person is in the tree or in the stash.
func TestAFailingGitIsAnError(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(failingGit), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if now, _ := exec.LookPath("git"); now != filepath.Join(bin, "git") {
		t.Skip("a shell script is no program on this machine")
	}
	t.Setenv("SE_GIT", git)
	// world is a repository on main, with a commit on main and one on work since their base, a tag, a remote that has the
	// base, a second working tree on side, and an uncommitted change of a.md.
	base := t.TempDir()
	sh := func(dir string, args ...string) {
		t.Helper()
		c := exec.Command(git, args...)
		c.Dir, c.Env = dir, append(os.Environ(), author...)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
	}
	for n, op := range map[string]func(r *Real) (any, error){
		"Commit":      func(r *Real) (any, error) { _, err := r.Commit("mine", nil, []string{"a.md"}); return subject(r), err },
		"CommitEmpty": func(r *Real) (any, error) { _, err := r.CommitEmpty("mark", nil); return subject(r), err },
		"Stash":       func(r *Real) (any, error) { return nil, r.Stash() },
		"Unstash":     func(r *Real) (any, error) { return nil, r.Unstash() },
		"Log":         func(r *Real) (any, error) { l, err := r.Log("HEAD"); return len(l), err },
		"Head":        func(r *Real) (any, error) { c, err := r.Head("HEAD"); return c.Message, err },
		"Trailed": func(r *Real) (any, error) {
			cs, from, err := r.Trailed("HEAD", "SE-Step")
			return fmt.Sprint(len(cs), len(from)), err
		},
		"Show":          func(r *Real) (any, error) { b, err := r.Show("HEAD", "a.md"); return string(b), err },
		"Files":         func(r *Real) (any, error) { return pair(r.Files("HEAD")) },
		"Changed":       func(r *Real) (any, error) { return pair(r.Changed("HEAD")) },
		"Changed range": func(r *Real) (any, error) { return pair(r.Changed("work..HEAD")) },
		"Untracked":     func(r *Real) (any, error) { return pair(r.Untracked()) },
		"Unmerged":      func(r *Real) (any, error) { return pair(r.Unmerged()) },
		"Branch":        func(r *Real) (any, error) { return pair(r.Branch()) },
		"Branches":      func(r *Real) (any, error) { return pair(r.Branches()) },
		"Tips":          func(r *Real) (any, error) { tips, err := r.Tips(); return len(tips), err },
		"DefaultBranch": func(r *Real) (any, error) { b, remote, err := r.DefaultBranch(); return b + " " + remote, err },
		"SetHook":       func(r *Real) (any, error) { return r.SetHook("pre-push", "#!/bin/sh\n# SE's\n") },
		"Shallow":       func(r *Real) (any, error) { return pair(r.Shallow()) },
		"Checkout":      func(r *Real) (any, error) { return nil, r.Checkout("same") },
		"Merge": func(r *Real) (any, error) {
			_, conflicts, err := r.Merge("work", "land", nil)
			return fmt.Sprint(conflicts, subject(r)), err
		},
		"Merge of a conflict": func(r *Real) (any, error) {
			_, conflicts, err := r.Merge("work", "land", nil)
			return fmt.Sprint(conflicts, subject(r)), err
		},
		"FastForward":                 func(r *Real) (any, error) { err := r.FastForward("same", "main"); return tip(r, "same"), err },
		"FastForward of another tree": func(r *Real) (any, error) { err := r.FastForward("side", "main"); return tip(r, "side"), err },
		"Remotes":                     func(r *Real) (any, error) { rs, err := r.Remotes(); return len(rs), err },
		"Fetch":                       func(r *Real) (any, error) { return nil, r.Fetch("origin", "main") },
		"Fetch of no branch": func(r *Real) (any, error) {
			err := r.Fetch("origin", "nowhere")
			if errors.Is(err, sio.ErrNotFound) {
				return "no branch", nil
			}
			return "", err
		},
		"Push": func(r *Real) (any, error) { return nil, r.Push("origin", "main") },
		"Tags": func(r *Real) (any, error) { ts, err := r.Tags(); return len(ts), err },
		"Tag": func(r *Real) (any, error) {
			err := r.Tag("v2", "HEAD", "two")
			ts, _ := clean(r).Tags()
			return len(ts), err
		},
	} {
		t.Run(n, func(t *testing.T) {
			onClean := strings.HasPrefix(n, "Merge") || n == "Checkout" // these are for a clean tree
			run := func(fail int) (answer any, err error, calls int) {
				dir, count := filepath.Join(base, strings.ReplaceAll(n, " ", "-")+strconv.Itoa(fail)), filepath.Join(t.TempDir(), "count")
				sh(base, "init", "-q", "-b", "main", dir)
				put(t, dir, "a.md", "a\n")
				sh(dir, "add", ".")
				sh(dir, "commit", "-qm", "start\n\nSE-Step: kickoff")
				sh(dir, "tag", "-am", "one", "v1")
				sh(base, "clone", "-q", "--bare", dir, dir+".git")
				sh(dir, "remote", "add", "origin", dir+".git")
				sh(dir, "branch", "same")
				sh(dir, "worktree", "add", "-q", "-b", "side", dir+"-side")
				sh(dir, "checkout", "-q", "-b", "work")
				put(t, dir, "w.md", "w\n")
				if n == "Merge of a conflict" {
					put(t, dir, "m.md", "of work\n")
				}
				sh(dir, "add", ".")
				sh(dir, "commit", "-qm", "on work")
				sh(dir, "checkout", "-q", "main")
				put(t, dir, "m.md", "m\n")
				sh(dir, "add", ".")
				sh(dir, "commit", "-qm", "on main")
				if n == "Unstash" {
					put(t, dir, "a.md", "mine\n")
					if err := (&Real{Dir: dir, Env: author}).Stash(); err != nil {
						t.Fatal(err)
					}
				} else if !onClean {
					put(t, dir, "a.md", "mine\n")
				}
				r := real(t, &Real{Dir: dir, Env: append([]string{"SE_COUNT=" + count, "SE_FAIL=" + strconv.Itoa(fail)}, author...)})
				answer, err = op(r)
				b, _ := os.ReadFile(count)
				calls, _ = strconv.Atoi(strings.TrimSpace(string(b)))
				if !onClean {
					now, _ := os.ReadFile(filepath.Join(dir, "a.md"))
					kept, _ := exec.Command(git, "-C", dir, "show", "stash@{0}:a.md").Output()
					if string(now) != "mine\n" && string(kept) != "mine\n" {
						t.Errorf("call %d fails: a.md is %q, and the stash holds %q; the change is lost", fail, now, kept)
					}
				}
				return answer, err, calls
			}
			want, err, calls := run(0)
			if err != nil || calls == 0 {
				t.Fatalf("with no fault: %v, %d calls", err, calls)
			}
			for fail := 1; fail <= calls; fail++ {
				if got, err, _ := run(fail); err == nil && fmt.Sprint(got) != fmt.Sprint(want) {
					t.Errorf("git call %d of %d fails: %v and no error; want %v", fail, calls, got, want)
				}
			}
		})
	}
}

func pair[T any](v T, err error) (any, error) { return v, err }

// clean is the repository with a git that does not fail.
func clean(r *Real) *Real {
	return &Real{Dir: r.Dir, Env: append([]string{"SE_COUNT=" + os.DevNull}, author...)}
}

func subject(r *Real) string { return tip(r, "HEAD") }

func tip(r *Real, ref string) string {
	c, err := clean(r).Head(ref)
	return fmt.Sprint(c.Message, err)
}
