package vcs

import (
	"os"
	"path/filepath"
	"testing"

	"se/internal/io/files"
)

// kept gives a git with a memory of its own, as the next program has it: what one program heard from git stands in home.
func keptAt(dir, home string) *Real {
	mem := files.NewMemory()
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
