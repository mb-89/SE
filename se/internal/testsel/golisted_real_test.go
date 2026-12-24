package testsel

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/items"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/testkit/hubkit"

	sio "se/internal/io"
)

// The listing that an earlier SE kept is the one that go gives now, after any changes: SE stops, files change, come and go, some in
// commits and some not, and SE starts again. Go is asked only for a change that can alter its answer.
func TestRealAKeptGoListIsThatOfGo(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	top, home := vcs.At(t.TempDir()).Dir, t.TempDir()
	env := []string{"HOME=" + home, "GIT_CONFIG_GLOBAL=" + filepath.Join(home, "none"), "GIT_CONFIG_NOSYSTEM=1", "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.invalid",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.invalid"}
	git := func(args ...string) {
		t.Helper()
		c := exec.Command("git", args...)
		c.Dir, c.Env = top, append(os.Environ(), env...)
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	put := func(p, s string) {
		t.Helper()
		full := filepath.Join(top, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	dirs := []string{"a", "b", "c", "d/e"}
	text := func(n, step int, more string) string { // a package imports only those after it
		dir := dirs[n]
		return fmt.Sprintf("package %s\n%s\nfunc F%d() {}\n", filepath.Base(dir), more, step)
	}
	put(".gitignore", ".se/\nmade.go\n")
	put("se.yaml", "project:\n  name: p\n")
	put("go.mod", "module m\n\ngo 1.24\n")
	for n, dir := range dirs {
		put(dir+"/x.go", text(n, 0, ""))
		put(dir+"/x_test.go", "package "+filepath.Base(dir)+"_test\n\nimport \"testing\"\n\nfunc TestX(t *testing.T) {}\n")
	}
	git("init", "-q", "-b", "main")
	git("add", "-A")
	git("commit", "-qm", "start")

	c := clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))
	h := hub.NewLazy(func() (*hub.Bus, error) {
		return hubkit.Machine(t, c).Own(c, "test", hubkit.Contracts(t), hub.Options{})
	})
	t.Cleanup(h.Close)
	port, err := h.Port(items.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	stop, err := port.Answer(items.SinceName, func(m msg.Message) ([]msg.Message, error) { // the index of a new SE knows no mark of before
		return items.Record(items.SinceName, items.Changes{Mark: "s.1", New: m.(*msg.Request).Args[items.FieldMark] != "s.1"})
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	constrained, err := os.ReadFile("testdata/constrained.txt")
	if err != nil {
		t.Fatal(err)
	}
	table := resolve.BuiltinTable()
	starts := 0
	x := sio.IO{Files: files.Real{Root: top, Rules: files.Rules{Owners: files.Owners(table.Owners), Local: table.Local}}, VCS: &vcs.Real{Dir: top, Env: env},
		Programs: startsOf{programs.Real{Dir: top}, &starts}, Clock: clock.Real{}, Hub: h}
	compare := func(what string) (started bool) {
		t.Helper()
		was, k := starts, new(Kept)
		var got, want listing
		var gotErr, wantErr error
		got.plain, got.mains, got.dirs, gotErr = k.packages(x, ".", nil)
		k.saving.Wait()
		started = starts != was
		want.plain, want.mains, want.dirs, wantErr = goPackages(x, ".")
		if (gotErr == nil) != (wantErr == nil) {
			t.Fatalf("%s: %v; go says %v", what, gotErr, wantErr)
		}
		a, b := plainJSON(t, got.toKeep()), plainJSON(t, want.toKeep())
		if a != b {
			t.Fatalf("%s:\n%s\ngo says\n%s", what, a, b)
		}
		return started
	}
	command := func(what string) { // as se test and se push ask, with what the step before kept
		t.Helper()
		s, err := selection{}, error(nil)
		if s.loose, s.whole, s.tree, s.differ, err = treeHashes(x); err != nil {
			t.Fatal(err)
		}
		var got, want listing
		var gotErr, wantErr error
		got, gotErr = s.listed(x, ".")
		want.plain, want.mains, want.dirs, wantErr = goPackages(x, ".")
		if (gotErr == nil) != (wantErr == nil) {
			t.Fatalf("a command, %s: %v; go says %v", what, gotErr, wantErr)
		}
		if a, b := plainJSON(t, got.toKeep()), plainJSON(t, want.toKeep()); a != b {
			t.Fatalf("a command, %s:\n%s\ngo says\n%s", what, a, b)
		}
	}
	for _, step := range []struct {
		what string
		do   func()
		asks bool
	}{
		{"nothing is kept", func() {}, true},
		{"nothing changed", func() {}, false},
		{"an edit in a function", func() { put("a/x.go", text(0, -1, "")) }, false},
		{"the edit is in a commit", func() { git("commit", "-qam", "edit") }, false},
		{"a new file in no commit", func() { put("b/y.go", text(1, -1, "")) }, true},
		{"that file is gone, and Git tells nothing of it", func() { _ = os.Remove(filepath.Join(top, "b", "y.go")) }, true},
		{"a new import in a commit", func() { put("a/x.go", text(0, 0, "\nimport _ \"m/c\"\n")); git("commit", "-qam", "import") }, true},
	} {
		if step.do(); compare(step.what) != step.asks {
			t.Errorf("%s: go was asked: %v; want %v", step.what, !step.asks, step.asks)
		}
	}
	seed := uint64(time.Now().UnixNano()) //nolint:gosec // any seed is good
	r := rand.New(rand.NewPCG(seed, 1))
	for step := 1; step <= 60; step++ {
		var did []string
		for range 1 + r.IntN(2) {
			n := r.IntN(len(dirs))
			dir := dirs[n]
			what := r.IntN(12)
			switch what {
			case 0, 1, 2, 3:
				put(dir+"/x.go", text(n, step, ""))
			case 4:
				if n < len(dirs)-1 {
					put(dir+"/x.go", text(n, step, "\nimport _ \"m/"+dirs[n+1+r.IntN(len(dirs)-n-1)]+"\"\n"))
				}
			case 5:
				put(dir+"/y.go", text(n, step, ""))
			case 6:
				_ = os.Remove(filepath.Join(top, dir, "y.go"))
			case 7:
				put(dir+"/z.go", strings.Replace(string(constrained), "package a", text(n, 1000+step, ""), 1)) // of Windows alone
			case 8:
				put(dir+"/page.txt", fmt.Sprint(step))
				put(dir+"/w.go", "package "+filepath.Base(dir)+"\n\nimport _ \"embed\"\n\n//go:embed page.txt\nvar Page string\n")
			case 9:
				put(dir+"/page.txt", fmt.Sprint(step))
			case 10:
				put("go.mod", fmt.Sprintf("module m\n\n// %d\n\ngo 1.24\n", step))
			case 11:
				put("docs/a.md", fmt.Sprint(step))
			}
			did = append(did, fmt.Sprint(what, " in ", dir))
		}
		if r.IntN(3) == 0 {
			git("add", "-A")
			git("commit", "-qm", "step", "--allow-empty")
			did = append(did, "commit")
		}
		what := fmt.Sprintf("seed %d, step %d, %v", seed, step, did)
		if step%3 != 0 { // some steps of the hook alone come between
			command(what)
		}
		if step%3 != 1 {
			compare(what)
		}
	}

	tests := func() (started bool) { // as se test and se push ask
		t.Helper()
		was, s := starts, selection{}
		var err error
		if s.loose, s.whole, s.tree, s.differ, err = treeHashes(x); err != nil {
			t.Fatal(err)
		}
		if _, err := s.listed(x, "."); err != nil {
			t.Fatal(err)
		}
		return starts != was
	}
	git("checkout", "-q", "--", ".")
	git("clean", "-fdq")
	put("a/new.go", "package a\n")
	if !compare("a new file") || tests() {
		t.Error("the tests ask go for what the hook kept")
	}
	put("a/new.go", "package a\n\nfunc New() {}\n")
	if compare("the hook after the tests") {
		t.Error("the hook asks go for what the tests kept")
	}
	if tests() {
		t.Error("the tests ask go after an edit in a function")
	}
	put("a/new.go", "package a\n\nimport _ \"os\"\n")
	if !tests() {
		t.Error("the tests took the answer from before a new import")
	}
	if tests() {
		t.Error("the tests ask go twice for one tree")
	}

	was := starts // a file that Git ignores is of a package: nothing would tell of its change, so nothing is kept
	put("a/made.go", "package a\n")
	put("go.mod", "module m\n\ngo 1.24\n")
	for range 2 {
		k := new(Kept)
		if _, _, _, err := k.packages(x, ".", []string{"go.mod"}); err != nil {
			t.Fatal(err)
		}
		k.saving.Wait()
	}
	if starts-was != 2 {
		t.Errorf("a package with a file that Git ignores: %d starts of go; want 2", starts-was)
	}
	if b, err := os.ReadFile(filepath.Join(top, filepath.FromSlash(listFile(".")))); err == nil && strings.Contains(string(b), "made.go") {
		t.Error("the listing with that file is kept")
	}
}

// startsOf counts the starts of go list.
type startsOf struct {
	programs.Real
	n *int
}

func (c startsOf) Run(name string, args []string, in string) (sio.Result, error) {
	if slices.Contains(args, "list") {
		*c.n++
	}
	return c.Real.Run(name, args, in)
}

// plainJSON gives v as JSON: a list with nothing in it is as one that is not there.
func plainJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "[]", "null")
}
