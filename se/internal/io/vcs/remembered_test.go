package vcs

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/files/ondisk"
)

// kept gives a git with a memory of its own, as the next program has it: what one program heard from git stands in home.
func keptAt(dir, home string) *Real {
	mem := ondisk.NewMemory()
	Keep(mem, home)
	return In(mem, dir)
}

// The next program takes from the disk where a repository is, and asks git again as soon as anything that the answer rests on
// is otherwise. A folder that is no SE project leaves nothing behind.
func TestRealWhereIsKept(t *testing.T) {
	r, kept := keptRepo(t), t.TempDir()
	top := At(r.Dir).Dir
	person := t.TempDir()
	t.Setenv("HOME", person)
	answers := func() int {
		fs, _ := filepath.Glob(filepath.Join(kept, "*.json"))
		return len(fs)
	}
	if got := keptAt(top, kept); got.Dir != top || answers() != 0 {
		t.Fatalf("no SE project: %s, %d answers kept; want %s and none", got.Dir, answers(), top)
	}
	put(t, top, "se.yaml", "project:\n  name: p\n")
	sub := filepath.Join(top, "deep", "er")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{top, sub} {
		if got := keptAt(d, kept); got.Dir != top {
			t.Fatalf("%s: %s; want %s", d, got.Dir, top)
		}
	}
	if answers() != 2 {
		t.Fatalf("%d answers kept; want 2", answers())
	}
	// asks says whether the next program asks git for d: no git is on the PATH then, so it finds no repository.
	asks := func(what, d string, want bool) {
		t.Helper()
		path := os.Getenv("PATH")
		t.Setenv("PATH", t.TempDir())
		got := keptAt(d, kept)
		t.Setenv("PATH", path)
		if (got.Dir != top) != want {
			t.Errorf("%s: %s; asks git: %v, want %v", what, got.Dir, got.Dir != top, want)
		}
		if got := keptAt(d, kept); want && got.Dir == "" {
			t.Errorf("%s: git gives nothing", what)
		}
	}
	// from the sub folder, whose name is not the one of the top
	asks("nothing changed", sub, false)
	put(t, person, ".gitconfig", "[user]\n\tname = t\n")
	asks("the person's settings", sub, true)
	asks("nothing changed after it", sub, false)
	run(t, top, "config", "core.x", "y")
	asks("the settings of the repository", sub, true)
	if err := os.Mkdir(filepath.Join(top, "deep", ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	asks("a repository between", sub, true)
	if err := os.Remove(filepath.Join(top, "deep", ".git")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_COUNT", "0")
	asks("a variable with settings", sub, true)
	t.Setenv("GIT_CEILING_DIRECTORIES", "/nowhere")
	asks("a variable that rules where git looks", sub, true)
}

// What git said of commits that are named by their IDs stands for the next program too: it starts no git for the same history.
// A new commit is a new question, and a file that was written half is no answer.
func TestRealHistoryIsKept(t *testing.T) {
	r, kept := keptRepo(t), t.TempDir()
	top := At(r.Dir).Dir
	t.Setenv("HOME", t.TempDir())
	put(t, top, "se.yaml", "project:\n  name: p\n")
	log := func() (string, int) {
		t.Helper()
		g := keptAt(top, kept)
		cs, err := g.Log("HEAD")
		if err != nil {
			t.Fatal(err)
		}
		return cs[0].Message, len(cs)
	}
	quiet := func(fn func()) { // with no git on the PATH
		path := os.Getenv("PATH")
		t.Setenv("PATH", t.TempDir())
		fn()
		t.Setenv("PATH", path)
	}
	want, n := log()
	quiet(func() {
		if got, m := log(); got != want || m != n {
			t.Errorf("the next program: %q and %d commits; want %q and %d", got, m, want, n)
		}
	})
	// Where two commits meet, and the project file of a commit, too: each command asks both.
	run(t, top, "add", "se.yaml")
	run(t, top, "commit", "-q", "-m", "a project")
	run(t, top, "branch", "side", "HEAD~1")
	push := func() (string, string) {
		t.Helper()
		g := keptAt(top, kept)
		defer g.Close()
		at, err := g.Meet("refs/heads/side", "HEAD")
		if err != nil {
			t.Fatal(err)
		}
		tip, _ := g.Tip("HEAD")
		b, err := g.Show(tip, "se.yaml")
		if err != nil {
			t.Fatal(err)
		}
		return at, string(b)
	}
	meet, file := push()
	quiet(func() {
		if at, b := push(); at != meet || b != file {
			t.Errorf("the next program: %s and %q; want %s and %q", at, b, meet, file)
		}
	})
	// A commit has the project file of its own: the answer for one is none for another, in this program and in the next.
	first, _ := keptAt(top, kept).Tip("HEAD")
	put(t, top, "se.yaml", "project:\n  name: q\n")
	run(t, top, "commit", "-q", "-am", "another name")
	second, _ := keptAt(top, kept).Tip("HEAD")
	for range 2 {
		g := keptAt(top, kept)
		for id, name := range map[string]string{first: "p", second: "q"} {
			if b, err := g.Show(id, "se.yaml"); err != nil || string(b) != "project:\n  name: "+name+"\n" {
				t.Errorf("the project file of %s: %q %v; want the name %s", id, b, err, name)
			}
		}
		_ = g.Close()
	}
	want, n = log()
	// The settings, too. A setting that can hold a password is copied nowhere.
	t.Setenv("GIT_CONFIG_COUNT", "")
	remotes := func() int { t.Helper(); rs, _ := keptAt(top, kept).Remotes(); return len(rs) }
	run(t, top, "remote", "add", "far", "https://example.invalid/r.git")
	if remotes() != 1 {
		t.Fatal("no remote")
	}
	quiet(func() {
		if n := remotes(); n != 1 {
			t.Errorf("the next program sees %d remotes; want 1", n)
		}
	})
	settings, _ := filepath.Glob(filepath.Join(kept, "*"+configEnding))
	for _, f := range settings {
		_ = os.Remove(f)
	}
	run(t, top, "remote", "set-url", "far", "https://me:word@example.invalid/r.git")
	if remotes() != 1 {
		t.Fatal("no remote")
	}
	if fs, _ := filepath.Glob(filepath.Join(kept, "*"+configEnding)); len(settings) != 1 || len(fs) != 0 {
		t.Errorf("settings kept: %v, and with a password %v; want one, and none", settings, fs)
	}
	run(t, top, "commit", "-q", "--allow-empty", "-m", "newer")
	if got, m := log(); got != "newer" || m != n+1 {
		t.Errorf("after a commit: %q and %d commits; want newer and %d", got, m, n+1)
	}
	fs, _ := filepath.Glob(filepath.Join(kept, "*"+toldEnding))
	if len(fs) == 0 {
		t.Fatal("no answer is kept")
	}
	for _, f := range fs {
		b, err := os.ReadFile(f)
		if err == nil {
			err = os.WriteFile(f, b[:len(b)-3], 0o600)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if got, m := log(); got != "newer" || m != n+1 {
		t.Errorf("after answers that were cut: %q and %d commits; want newer and %d", got, m, n+1)
	}
}

// git replace, and a file of grafts, make Git show another history for the same IDs. An answer from before stands no more, in
// the next program and in the one that runs, and it is back when the change is taken back.
func TestRealAnAnswerEndsWithTheHistoryItIsOf(t *testing.T) {
	r, kept := keptRepo(t), t.TempDir()
	top := At(r.Dir).Dir
	t.Setenv("HOME", t.TempDir())
	put(t, top, "se.yaml", "project:\n  name: p\n")
	run(t, top, "add", "se.yaml")
	run(t, top, "commit", "-q", "-m", "a project")
	base := strings.TrimSpace(gitOut(t, top, "rev-parse", "HEAD"))
	run(t, top, "branch", "side")
	run(t, top, "commit", "-q", "--allow-empty", "-m", "on main")
	run(t, top, "checkout", "-q", "side")
	run(t, top, "commit", "-q", "--allow-empty", "-m", "beside")
	run(t, top, "checkout", "-q", "main")
	one, other := strings.TrimSpace(gitOut(t, top, "rev-parse", "main")), strings.TrimSpace(gitOut(t, top, "rev-parse", "side"))
	running := keptAt(top, kept)
	t.Cleanup(func() { _ = running.Close() })
	want := func(what string, meet bool) {
		t.Helper()
		time.Sleep(glance) // a program that asks without a pause looks once
		for name, g := range map[string]*Real{"the next program": keptAt(top, kept), "the one that runs": running} {
			at, err := g.Meet(one, other)
			if meet && (err != nil || at != base) || !meet && !errors.Is(err, sio.ErrNotFound) {
				t.Errorf("%s, %s: %q %v; meet: %v", what, name, at, err, meet)
			}
			if _, err := g.Show(one+"~1", "a.md"); (err == nil) != meet {
				t.Errorf("%s, %s: the parent of the last commit: %v; there: %v", what, name, err, meet)
			}
		}
	}
	want("before", true)
	run(t, top, "replace", "--graft", one)
	want("replaced", false)
	run(t, top, "pack-refs", "--all")
	want("replaced, in the packed refs", false)
	run(t, top, "replace", "-d", one)
	want("the replacement is gone", true)
	run(t, top, "config", "advice.graftFileDeprecated", "false") // else each answer of git comes with a hint
	put(t, top, ".git/info/grafts", one+"\n")
	want("a graft", false)
}

// The process that reads the objects knows where the history is cut from its start. After a fetch that moves the cut, by SE or by
// a person, a new one reads.
func TestRealTheReaderFollowsTheCut(t *testing.T) {
	r := keptRepo(t)
	for range 3 {
		run(t, r.Dir, "commit", "-q", "--allow-empty", "-m", "more")
	}
	top := t.TempDir()
	run(t, top, "clone", "-q", "--depth", "1", "file://"+filepath.ToSlash(r.Dir), "clone")
	clone := real(t, &Real{Dir: filepath.Join(top, "clone"), Env: author})
	parent := func(what, of string, there bool) {
		t.Helper()
		if _, err := clone.Show(of, "a.md"); (err == nil) != there {
			t.Errorf("%s: a file at %s: %v; there: %v", what, of, err, there)
		}
	}
	parent("cloned", "HEAD~1", false)
	cut := strings.TrimSpace(gitOut(t, clone.Dir, "rev-parse", "HEAD"))
	if err := clone.Deepen("origin", 1, []string{cut}); err != nil {
		t.Fatal(err)
	}
	parent("SE brought one more", "HEAD~1", true)
	parent("SE brought one more", "HEAD~2", false)
	run(t, clone.Dir, "fetch", "-q", "--unshallow")
	parent("a person brought all", "HEAD~2", true)
	run(t, clone.Dir, "fetch", "-q", "--depth", "1")
	parent("a person cut it again", "HEAD~1", false)
}

// A full ID that names no commit of this repository meets nothing, itself neither.
func TestRealAnIDThatIsNotThereMeetsNothing(t *testing.T) {
	r := keptRepo(t)
	run(t, r.Dir, "tag", "-a", "-m", "a tag", "v1")
	tip, tag := strings.TrimSpace(gitOut(t, r.Dir, "rev-parse", "HEAD")), strings.TrimSpace(gitOut(t, r.Dir, "rev-parse", "v1"))
	tree := strings.TrimSpace(gitOut(t, r.Dir, "rev-parse", "HEAD^{tree}"))
	for id, want := range map[string]string{tip: tip, tag: tip, tree: "", strings.Repeat("ab", 20): ""} {
		if at, err := r.Meet(id, id); at != want || (want == "") != errors.Is(err, sio.ErrNotFound) {
			t.Errorf("%s with itself: %q %v; want %q", id, at, err, want)
		}
	}
}
