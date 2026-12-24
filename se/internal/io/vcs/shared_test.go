package vcs

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
)

// One git status says what git diff and git ls-files say, in each state that a file can have. byTwo is a name of HEAD
// that only git can read: SE compares with it by the two commands.
func TestOneStatusSaysWhatTwoCommandsSay(t *testing.T) {
	const byTwo = "HEAD^{commit}"
	long := strings.Repeat("the same text\n", 20)
	for _, c := range []struct {
		what string
		one  bool // git status is enough
		do   func(git func(args ...string), put func(name, text string), dir string)
	}{
		{"nothing", true, func(func(...string), func(string, string), string) {}},
		{"an edit", true, func(_ func(...string), put func(string, string), _ string) { put("a", "x") }},
		{"a file only touched", true, func(_ func(...string), _ func(string, string), dir string) {
			_ = os.Chtimes(filepath.Join(dir, "a"), time.Now(), time.Now().Add(-time.Hour))
		}},
		{"new files, one with a strange name, one ignored, one local", true, func(_ func(...string), put func(string, string), dir string) {
			put("new", "x")
			put("d/ü n", "x")
			_ = os.WriteFile(filepath.Join(dir, "d", "ü n \"q\""), []byte("x"), 0o600) // not every file system takes the quotes
			put("x.log", "x")
			put(".se/op.log", "x")
		}},
		{"an edit in the index", true, func(git func(...string), put func(string, string), _ string) { put("a", "x"); git("add", "a") }},
		{"a new file in the index", true, func(git func(...string), put func(string, string), _ string) { put("n", "x"); git("add", "n") }},
		{"a new file in the index, edited", true, func(git func(...string), put func(string, string), _ string) {
			put("n", "x")
			git("add", "n")
			put("n", "y")
		}},
		{"a new file in the index, gone", false, func(git func(...string), put func(string, string), dir string) {
			put("n", "x")
			git("add", "n")
			_ = os.Remove(filepath.Join(dir, "n"))
		}},
		{"an edit in the index, and another one", false, func(git func(...string), put func(string, string), _ string) {
			put("a", "x")
			git("add", "a")
			put("a", "y")
		}},
		{"an edit in the index, undone in the file", false, func(git func(...string), put func(string, string), _ string) {
			put("a", "x")
			git("add", "a")
			put("a", long)
		}},
		{"an edit in the index, and the file is gone", true, func(git func(...string), put func(string, string), dir string) {
			put("a", "x")
			git("add", "a")
			_ = os.Remove(filepath.Join(dir, "a"))
		}},
		{"a file that is gone", true, func(_ func(...string), _ func(string, string), dir string) { _ = os.Remove(filepath.Join(dir, "a")) }},
		{"a file taken out", true, func(git func(...string), _ func(string, string), _ string) { git("rm", "-q", "a") }},
		{"a file taken out of the index alone", false, func(git func(...string), _ func(string, string), _ string) { git("rm", "-q", "--cached", "a") }},
		{"the same, and edited", false, func(git func(...string), put func(string, string), _ string) {
			git("rm", "-q", "--cached", "a")
			put("a", "x")
		}},
		{"a file with another name", true, func(git func(...string), _ func(string, string), _ string) { git("mv", "a", "z") }},
		{"a file that will be added", false, func(git func(...string), put func(string, string), _ string) { put("n", "x"); git("add", "-N", "n") }},
		{"a repository inside", true, func(git func(...string), _ func(string, string), dir string) {
			git("init", "-q", filepath.Join(dir, "inner"))
		}},
		{"a repository inside with a commit", true, func(git func(...string), _ func(string, string), dir string) {
			in := filepath.Join(dir, "inner")
			git("init", "-q", in)
			git("-C", in, "commit", "-q", "--allow-empty", "-m", "x")
		}},
		{"a merge that stopped", false, func(git func(...string), put func(string, string), _ string) {
			git("checkout", "-q", "-b", "other")
			put("a", "theirs")
			git("commit", "-qam", "x")
			git("checkout", "-q", "-")
			put("a", "ours")
			git("commit", "-qam", "y")
			git("merge", "-q", "other")
		}},
		{"a submodule with an edit", false, func(git func(...string), put func(string, string), dir string) {
			git("clone", "-q", dir, filepath.Join(dir, "sub"))
			git("add", "sub")
			git("commit", "-qm", "sub")
			put("sub/a", "x")
		}},
		{"a submodule with a new file", false, func(git func(...string), put func(string, string), dir string) {
			git("clone", "-q", dir, filepath.Join(dir, "sub"))
			git("add", "sub")
			git("commit", "-qm", "sub")
			put("sub/new", "x")
		}},
	} {
		t.Run(c.what, func(t *testing.T) {
			r, dir := indexRepo(t)
			r.Local = []string{".se/op.log"}
			write := func(name, text string) {
				if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
					t.Fatal(err)
				}
				put(t, dir, name, text)
			}
			git := func(args ...string) { _ = r.run("", args...) } // a merge that stops is an error
			write("a", long)
			write(".gitignore", "*.log\n")
			git("add", "-A")
			git("commit", "-qm", "second")
			c.do(git, write, dir)
			want, err := r.Changed(byTwo)
			if err != nil {
				t.Fatal(err)
			}
			free, err := r.Untracked()
			if err != nil {
				t.Fatal(err)
			}
			n := counted(t)
			got, err := r.Changed("HEAD")
			if err != nil || !slices.Equal(got, want) {
				t.Errorf("changed %q, %v; want %q as two commands say", got, err, want)
			}
			ls := n()
			if c.one != (len(ls) == 1) {
				t.Errorf("%d starts of git, want one: %v\n%s", len(ls), c.one, strings.Join(ls, "\n"))
			}
			if _, err := r.Changed(byTwo); err != nil {
				t.Fatal(err)
			}
			if two := n(); len(ls) > len(two) {
				t.Errorf("%d starts of git, and the two commands take %d", len(ls), len(two))
			}
			u, ch, err := r.Uncommitted()
			rest := slices.DeleteFunc(slices.Clone(want), func(p string) bool { return slices.Contains(free, p) })
			if err != nil || !slices.Equal(u, free) || !slices.Equal(ch, rest) {
				t.Errorf("not committed %q and %q, %v; want %q and %q", u, ch, err, free, rest)
			}
		})
	}
}

// Parts that look at the working tree at the same time share the looks, and none misses an edit of before its call.
func TestLooksAtTheSameTimeAreShared(t *testing.T) {
	r, dir := indexRepo(t)
	n := counted(t)
	mem := files.NewMemory()
	parts := make([]*Real, 12)
	for i := range parts {
		parts[i] = real(t, &Real{Dir: dir, Env: r.Env, Memory: mem})
	}
	if _, err := parts[0].Changed("HEAD"); err != nil {
		t.Fatal(err)
	}
	n()
	var wg sync.WaitGroup
	for i, p := range parts {
		wg.Go(func() {
			name := fmt.Sprint("new", i)
			if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600); err != nil {
				t.Error(err)
			}
			if ps, err := p.Changed("HEAD"); err != nil || !slices.Contains(ps, name) {
				t.Errorf("part %d: %v %v; want its own %s in it", i, ps, err, name)
			}
		})
	}
	wg.Wait()
	if ls := n(); len(ls) > 4 {
		t.Errorf("%d starts of git for %d parts:\n%s", len(ls), len(parts), strings.Join(ls, "\n"))
	}
}

// What the whole history tells of a range is what git says of it: on histories with branches, merges and equal dates.
func TestARangeFromTheWholeHistory(t *testing.T) {
	r := keptRepo(t)
	ids := []string{strings.TrimSpace(gitOut(t, r.Dir, "rev-parse", "HEAD"))}
	tree := strings.TrimSpace(gitOut(t, r.Dir, "rev-parse", "HEAD^{tree}"))
	dice := rand.New(rand.NewPCG(1, 2))
	for i := range 40 {
		args := []string{"commit-tree", tree, "-m", fmt.Sprint("c", i, "\n\nK", dice.IntN(4), ": v")}
		if dice.IntN(12) > 0 { // else a history of its own
			args = append(args, "-p", ids[max(0, len(ids)-1-dice.IntN(4))])
		}
		if other := ids[dice.IntN(len(ids))]; dice.IntN(4) == 0 && !slices.Contains(args, other) {
			args = append(args, "-p", other)
		}
		ids = append(ids, strings.TrimSpace(gitOut(t, r.Dir, args...)))
	}
	run(t, r.Dir, "update-ref", "refs/heads/main", ids[len(ids)-1])
	n, saved := counted(t), 0
	for range 150 {
		a, b := ids[dice.IntN(len(ids))], ids[dice.IntN(len(ids))]
		plain, knows := real(t, &Real{Dir: r.Dir, Env: r.Env}), real(t, &Real{Dir: r.Dir, Env: r.Env})
		want, edge, err := plain.Trailed(a+".."+b, "K1")
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := knows.Trailed(b, "K1"); err != nil {
			t.Fatal(err)
		}
		n()
		got, from, err := knows.Trailed(a+".."+b, "K1")
		if err != nil || !reflect.DeepEqual(got, want) || !slices.Equal(from, edge) {
			t.Fatalf("%.7s..%.7s: %v %v %v; want as git %v %v", a, b, got, from, err, want, edge)
		}
		if len(n()) == 0 {
			saved++
		}
	}
	if saved == 0 {
		t.Errorf("none of 150 ranges came from the whole history")
	}
}

// The parts of a process that have one Memory share what git said: with no git to start, a second one gives the answers of
// the first. Each sees at once what another program changes.
func TestThePartsOfAProcessShareWhatGitSaid(t *testing.T) {
	r := keptRepo(t)
	mem, path := files.NewMemory(), os.Getenv("PATH")
	part := func() *Real { return real(t, &Real{Dir: r.Dir, Env: r.Env, Memory: mem}) }
	for i := range 3 {
		t.Setenv("PATH", path)
		first, want := part(), ""
		if want = answers(first); strings.Contains(want, "top error") {
			t.Fatal(want)
		}
		log, err := first.Log("HEAD")
		if err != nil {
			t.Fatal(err)
		}
		t.Setenv("PATH", "")
		second := part()
		if got := answers(second); got != want {
			t.Errorf("round %d: the second part says\n%s\nwant\n%s", i, got, want)
		}
		if ls, err := second.Log("HEAD"); err != nil || len(ls) != len(log) || len(ls) != i+1 {
			t.Errorf("round %d: %d commits, %v; want %d", i, len(ls), err, i+1)
		}
		t.Setenv("PATH", path)
		run(t, r.Dir, "commit", "-q", "--allow-empty", "-m", fmt.Sprint("more ", i))
	}
}

// Who asks what another part asks git already waits as long as that git runs, by its own limit: a slow git gets no second one beside it.
// When it fails, one of those who wait asks anew for all of them. A git that SE ended twice is ended for them too.
func TestASlowGitGetsNoSecondOne(t *testing.T) {
	const parts = 8
	for name, c := range map[string]struct {
		says   []error // of each start, the last one for all after it
		starts int
		took   time.Duration
		err    error
	}{
		"slow": {[]error{nil}, 1, time.Minute, nil}, "ended once": {[]error{ErrLate, nil}, 2, 2 * time.Minute, nil},
		"ended twice": {[]error{ErrLate}, 2, 2 * time.Minute, ErrLate}, "no answer for anybody": {[]error{sio.ErrNotFound}, parts, 3 * time.Minute, sio.ErrNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				r, starts, bubble := &Real{}, atomic.Int32{}, clock.Real{} // the time in the bubble is fake
				begin := bubble.Now()
				ask := func() (string, error) {
					n := int(starts.Add(1))
					time.Sleep(time.Minute)
					return "said", c.says[min(n, len(c.says))-1]
				}
				var wg sync.WaitGroup
				for i := range parts {
					wg.Go(func() {
						s, err := shared(r, "what", ask)
						if first := i == 0 && c.says[0] != nil; !first && (!errors.Is(err, c.err) || c.err == nil && s != "said") {
							t.Errorf("part %d: %q %v; want %v", i, s, err, c.err)
						}
					})
					synctest.Wait() // the first one asks git
				}
				wg.Wait()
				if n, took := int(starts.Load()), bubble.Now().Sub(begin); n != c.starts || took != c.took {
					t.Errorf("%d starts of git in %s; want %d in %s", n, took, c.starts, c.took)
				}
			})
		})
	}
}

// A look that takes long gets no second one beside it, but the one after it, which all share who came meanwhile.
func TestASlowLookIsShared(t *testing.T) {
	r, dir := indexRepo(t)
	n := counted(t)
	mem := files.NewMemory()
	part := func() *Real { return real(t, &Real{Dir: dir, Env: r.Env, Memory: mem}) }
	if _, err := part().Changed("HEAD"); err != nil {
		t.Fatal(err)
	}
	n()
	at, _ := exec.LookPath("git")
	put(t, filepath.Dir(at), "slow", "status")
	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() {
			if _, err := part().Changed("HEAD"); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if ls := n(); len(ls) > 2 {
		t.Errorf("%d starts of git for 6 parts:\n%s", len(ls), strings.Join(ls, "\n"))
	}
}

// A part in a hurry waits for no git of another part. Who is in none has its answer once the git that hangs is ended.
func TestAGitThatHangsHoldsNoPartInAHurry(t *testing.T) {
	r := keptRepo(t)
	dir, _ := testGit(t)
	hang := filepath.Join(dir, "hang") // the next start hangs
	put(t, dir, "hang", "")
	mem := files.NewMemory()
	const limit = 5 * time.Second
	part := func() *Real {
		return real(t, &Real{Dir: r.Dir, Env: r.Env, Memory: mem, limit: limit})
	}
	quick := part()
	quick.Hurry = true
	hung := make(chan error, 1)
	go func() { _, err := part().where(); hung <- err }()
	for { // until the first one started its git
		if _, err := os.Stat(hang); err != nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if h, err := quick.where(); err != nil || h.dir == "" {
		t.Errorf("the part in a hurry: %+v %v; want an answer", h, err)
	}
	if len(hung) > 0 {
		t.Error("the part in a hurry waited until the git that hangs was ended")
	}
	quick.facts().mu.Lock()
	quick.facts().home = home{} // the next one finds no answer
	quick.facts().mu.Unlock()
	if h, err := part().where(); err != nil || h.dir == "" {
		t.Errorf("the second part: %+v %v; want an answer", h, err)
	}
	if err := <-hung; err == nil {
		t.Error("the git that hung gave an answer")
	}
}

// What the files of Git tell starts no git: that nothing is between a commit and itself, that another ref names a commit
// that SE knows, and that a merge goes on from the commit that a branch is at.
func TestWhatIsKnownStartsNoGit(t *testing.T) {
	r := keptRepo(t)
	n := counted(t)
	head, err := r.Head("HEAD")
	if err != nil {
		t.Fatal(err)
	}
	n()
	if c, err := r.Head("refs/heads/main"); err != nil || c.ID != head.ID || c.Message != head.Message {
		t.Errorf("another name of the commit: %+v %v", c, err)
	}
	cs, from, err := r.Trailed(head.ID+"..HEAD", "Key")
	if err != nil || len(cs) != 0 || len(from) != 0 {
		t.Errorf("an empty range: %v %v %v", cs, from, err)
	}
	if l, err := r.Log("HEAD..HEAD"); err != nil || len(l) != 0 {
		t.Errorf("the log of an empty range: %v %v", l, err)
	}
	if ts, err := r.Tags(); err != nil || len(ts) != 0 {
		t.Errorf("the tags of a repository with none: %v %v", ts, err)
	}
	if ls := n(); len(ls) != 0 {
		t.Errorf("git started:\n%s", strings.Join(ls, "\n"))
	}
	for _, pack := range []bool{false, true} { // a tag in a file of its own, and in the one file of all refs
		run(t, r.Dir, "tag", "-f", "one/v1")
		if pack {
			run(t, r.Dir, "pack-refs", "--all")
		}
		if ts, err := r.Tags(); err != nil || len(ts) != 1 || ts[0].Name != "one/v1" || ts[0].ID != head.ID {
			t.Errorf("one tag, packed %v: %v %v", pack, ts, err)
		}
	}
	n()
	run(t, r.Dir, "branch", "dev")
	id, err := r.CommitEmpty("next", nil)
	if err != nil {
		t.Fatal(err)
	}
	n()
	if err := r.FastForward("dev", id); err != nil {
		t.Fatal(err)
	}
	if ls := n(); slices.ContainsFunc(ls, func(l string) bool { return strings.Contains(l, "merge-base") }) {
		t.Errorf("git started:\n%s", strings.Join(ls, "\n"))
	}
	run(t, r.Dir, "checkout", "-q", "--orphan", "else")
	run(t, r.Dir, "commit", "-q", "--allow-empty", "-m", "apart")
	apart, err := r.id("HEAD")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.FastForward("dev", apart); err == nil || !strings.Contains(err.Error(), "not a fast-forward") {
		t.Errorf("a commit that does not go on from the branch: %v", err)
	}
	if _, err := r.Meet("dev", apart); !errors.Is(err, sio.ErrNotFound) {
		t.Errorf("two histories: %v", err)
	}
	for _, a := range r.facts().told { // a git that another program ends can say the same
		if strings.HasPrefix(a.asked, "merge-base") && a.said == "" {
			t.Errorf("it is kept that two commits share no history: %q", a.asked)
		}
	}
}

// What Files gave of a part of a tree starts no git again, also that it is not there, until the ref names another commit.
// The list of the whole commit tells of a part, but not of a part with a path that it leaves out.
func TestAPartOfATreeIsReadOnce(t *testing.T) {
	r := keptRepo(t)
	for _, p := range []string{"d/in/x", "d/y"} {
		if err := os.MkdirAll(filepath.Join(r.Dir, filepath.Dir(p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(r.Dir, p), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	run(t, r.Dir, "add", "-A")
	run(t, r.Dir, "commit", "-qm", "a folder")
	same := func(q *Real, ref string, want ...string) {
		t.Helper()
		if ps, err := q.Files(ref); !slices.Equal(ps, want) || (err == nil) != (len(want) > 0) || err != nil && !errors.Is(err, sio.ErrNotFound) {
			t.Errorf("%s: %q %v; want %q", ref, ps, err, want)
		}
	}
	mem := files.NewMemory()
	part := func(local ...string) *Real {
		return real(t, &Real{Dir: r.Dir, Env: r.Env, Local: local, Memory: mem})
	}
	quiet := func(q *Real, ref string, want ...string) {
		t.Helper()
		if err := q.Close(); err != nil { // the next question to git starts one
			t.Fatal(err)
		}
		same(q, ref, want...)
		if q.keptPid() != 0 {
			t.Errorf("%s started git", ref)
		}
	}
	a := part()
	for _, look := range []func(*Real, string, ...string){same, quiet} {
		look(a, "HEAD:d", "d/in/x", "d/y")
		look(a, "HEAD:none")
	}
	if _, err := part("d/in/").Files("HEAD"); err != nil {
		t.Fatal(err)
	}
	same(a, "refs/heads/main:d", "d/in/x", "d/y")                     // the list of before leaves out d/in/
	quiet(part(".se/results/"), "refs/heads/main:d", "d/in/x", "d/y") // what it leaves out is elsewhere
	quiet(part(), "refs/heads/main:d/y", "d/y")
	quiet(part(), "refs/heads/main:else")
	run(t, r.Dir, "rm", "-q", "d/y")
	run(t, r.Dir, "commit", "-qm", "less")
	same(a, "HEAD:d", "d/in/x")
}
