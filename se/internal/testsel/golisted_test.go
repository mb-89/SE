package testsel

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"se/internal/api"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/items"
	"se/internal/msg"
)

// The hook after an edit starts go once, and again only when a change since then alters what go list says: an import, the
// package's name, a build line, a file that came or went, the module file. The index names the files that changed; the
// edited file counts also when the index has not seen it yet. The findings are those of a new answer of go.
func TestTheHookAfterAnEditKeepsTheGoList(t *testing.T) {
	x, tree, _, _ := goWorld(t)
	p := programs.NewFake()
	x.Programs = p
	list := strings.NewReplacer(`"GoFiles"`, `"Name": "NAME", "GoFiles"`, `"TestGoFiles"`, `"TestImports": ["testing"], "TestGoFiles"`,
		`"XTestGoFiles"`, `"XTestImports": ["testing"], "XTestGoFiles"`).Replace(goList)
	for _, n := range []string{"a", "b", "c"} {
		list = strings.Replace(list, `"Dir": "/r/`+n+`", "Name": "NAME"`, `"Dir": "/r/`+n+`", "Name": "`+n+`"`, 1)
	}
	starts, kept := 0, new(Kept)
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		if programs.Line("go", args) != programs.Line("go", goListArgs()) {
			return sio.Result{Exit: 2, Stderr: "unexpected: go " + strings.Join(args, " ")}
		}
		starts++
		return sio.Result{Stdout: list}
	})
	port, err := x.Hub.Port(items.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	var moved []string // what the index names after a mark
	answer := items.Changes{Mark: "s1.4"}
	stop, err := port.Answer(items.SinceName, func(m msg.Message) ([]msg.Message, error) {
		c := answer
		mark, _ := m.(*msg.Request).Args[items.FieldMark].(string)
		if c.New = mark != "s1.4" || c.Mark != mark; !c.New {
			c.Paths = moved
		}
		return items.Record(items.SinceName, c)
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	edit := func(what, file, text string, starting int, also ...string) {
		t.Helper()
		if text == "" {
			tree.Delete(file)
		} else if err := tree.Seed(file, []byte(text)); err != nil {
			t.Fatal(err)
		}
		before := starts
		moved = also
		pending(kept, x, file)
		if starts-before != starting {
			t.Errorf("%s: %d starts of go; want %d", what, starts-before, starting)
		}
	}
	constrained, err := os.ReadFile("testdata/constrained.txt")
	if err != nil {
		t.Fatal(err)
	}
	edit("the first edit", "a/a.go", "package a\n\nfunc F() {}\n", 1)
	edit("an edit in a function", "a/a.go", "package a\n\nfunc F() { _ = 1 }\n", 0)
	edit("an edit of a test", "a/a_test.go", "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { F() }\n", 0)
	edit("an edit of an external test", "b/b_test.go", "package b_test\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) { _ = 1 }\n", 0)
	if ids := pending(kept, x, "b/b_test.go"); len(ids) != 1 || ids[0].Path != "b/b_test.go" {
		t.Errorf("the tests with no pass: %+v; want TestB, as with a new answer of go", ids)
	}
	edit("a new import", "a/a.go", "package a\n\nimport \"m/c\"\n\nfunc F() { c.C() }\n", 1)
	edit("the import is gone", "a/a.go", "package a\n\nfunc F() {}\n", 0) // the taught list never had it
	edit("another package", "a/a.go", "package z\n", 1)
	edit("a build line", "a/a.go", string(constrained), 1)
	plain := list
	list = strings.Replace(list, `"GoFiles": ["a.go"]`, `"EmbedPatterns": ["all:page", "x.html"], "EmbedFiles": ["x.html"], "GoFiles": ["a.go"]`, 1)
	const embeds = "package a\n\n//go:embed x.html all:page\n//go:embed x.html\nvar page string\n"
	edit("a line of embedded files", "a/a.go", embeds, 1)
	edit("an edit beside it", "a/a.go", embeds+"\nfunc F() {}\n", 0)
	edit("another embedded file", "a/a.go", strings.Replace(embeds, "all:page", "y.html", 1), 1)
	list = plain
	edit("no embedded file", "a/a.go", "package a\n", 1)
	edit("a new file", "a/new.go", "package a\n", 1)
	edit("a file that is gone", "a/new.go", "", 0) // the taught list never had it
	edit("a file of the package that is gone", "c/c.go", "", 1)
	edit("the file is back", "c/c.go", "package c\n", 0)
	edit("a change of the module file that the index names", "a/a.go", "package a\n", 1, "go.mod")
	edit("a change of a text that the index names", "a/a.go", "package a\n", 0, "docs/a.md")
	answer.Mark, moved = "s2.1", nil
	edit("another start of the index", "a/a.go", "package a\n", 1)
	if !slices.Contains(goListArgs(), "-buildvcs=false") {
		t.Error("go list asks git for the state of the repository, which nothing here reads")
	}
}

// A go list that never ends costs the hook that started it: the next edit starts another one, once the hook of the first
// has ended, and gets its findings.
func TestAGoListThatHangsCostsOneHook(t *testing.T) {
	x, tree, _, c := goWorld(t)
	_ = tree.Seed("b/b.go", []byte("package b\n\nfunc F() int { return len(\"changed\") }\n"))
	p := programs.NewFake()
	x.Programs = p
	hang, hangs := make(chan bool), make(chan bool)
	var starts atomic.Int32
	p.TeachProgram("go", func([]string, string) sio.Result {
		if starts.Add(1) == 1 {
			close(hangs)
			<-hang
		}
		return sio.Result{Stdout: goList}
	})
	kept, first := new(Kept), make(chan bool)
	go func() { defer close(first); pending(kept, x, "b/b.go") }()
	<-hangs
	next := make(chan int, 1)
	go func() { next <- len(pending(kept, x, "b/b.go")) }()
	select {
	case n := <-next:
		t.Errorf("two starts of go at once (%d findings)", n)
	case <-time.After(50 * time.Millisecond):
	}
	c.Advance(ListTurn)
	select {
	case n := <-next:
		if n != 1 {
			t.Errorf("the next edit has %d findings; want TestB, which has no pass", n)
		}
	case <-time.After(10 * time.Second): // hang safety
		t.Error("the next edit waits for the go that hangs")
	}
	close(hang)
	<-first
}

// With no go to start, the hook says that it did not look; a tree that go cannot list, as in the middle of an edit, is
// no reason to speak.
func TestAnEditWithNoGoSaysSo(t *testing.T) {
	x, _, _, _ := goWorld(t)
	p := programs.NewFake()
	x.Programs = p
	p.TeachProgram("go", func([]string, string) sio.Result { return sio.Result{Exit: 1, Stderr: "a.go:1: expected package"} })
	if found, line := new(Kept).AfterChange(x, "", "a/a.go"); len(found) != 0 || line != "" {
		t.Errorf("a tree that go cannot list: %v, %q; want nothing", found, line)
	}
	p.Missing("go")
	if _, line := new(Kept).AfterChange(x, "", "a/a.go"); !strings.Contains(line, "a/a.go") || !strings.Contains(line, "go is not installed; remedy: ") {
		t.Errorf("no go: %q; want a warning with a remedy", line)
	}
	if _, line := new(Kept).AfterChange(x, "", "a.md"); line != "" {
		t.Errorf("a text: %q; want nothing", line)
	}
}

// pending gives the findings of k for the changed file p.
func pending(k *Kept, x sio.IO, p string) []api.Finding {
	found, _ := k.pending(x, p)
	return found
}

// indexed gives x the hub of an index that names no change beside the edit, so that the hook keeps what it read.
func indexed(t *testing.T, x sio.IO) sio.IO {
	t.Helper()
	w, _, _, _ := goWorld(t)
	port, err := w.Hub.Port(items.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	stop, err := port.Answer(items.SinceName, func(m msg.Message) ([]msg.Message, error) {
		mark, _ := m.(*msg.Request).Args[items.FieldMark].(string)
		return items.Record(items.SinceName, items.Changes{Mark: "s1.4", New: mark != "s1.4"})
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	x.Hub = w.Hub
	return x
}

// The second edit reads the names of the declarations, and one of an import that is only there for its start (import _ "net/http/pprof")
// holds a path. Each such edit broke the hook, so nobody checked it: in SE, and in each project with such an import.
func TestAnEditInAModuleWithABlankImport(t *testing.T) {
	x, tree := codeWorld(t, map[string]string{
		"a/a.go":      "package a\n\nimport _ \"net/http/pprof\"\n\nfunc F() int { return 1 }\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) { F() }\n",
	})
	fake := x.Programs
	p := programs.NewFake()
	starts := 0
	p.TeachProgram("go", func(args []string, in string) sio.Result { // go names the package and each import too
		r, _ := fake.Run("go", args, in)
		if !slices.Contains(args, "-export") {
			starts++
			q := goPackage{}
			if err := json.NewDecoder(strings.NewReader(r.Stdout)).Decode(&q); err != nil || q.ImportPath != "m/a" {
				t.Fatalf("%+v %v", q, err)
			}
			q.Name, q.Imports, q.TestImports = "a", []string{"net/http/pprof"}, []string{"testing"}
			b, _ := json.Marshal(q)
			_, tests, _ := strings.Cut(r.Stdout, "\n")
			r.Stdout = string(b) + "\n" + tests
		}
		return r
	})
	x.Programs = p
	x, kept := indexed(t, x), new(Kept)
	for _, n := range []string{"2", "3"} {
		_ = tree.Seed("a/a.go", []byte("package a\n\nimport _ \"net/http/pprof\"\n\nfunc F() int { return "+n+" }\n"))
		if ids := pending(kept, x, "a/a.go"); len(ids) != 1 || ids[0].Path != "a/a_test.go" {
			t.Errorf("the edit to %s: %+v; want TestF, which has no pass", n, ids)
		}
	}
	if starts != 1 {
		t.Errorf("%d lists of go: this test needs the second edit to go on with the first list", starts)
	}
}

// asked counts what the hook asks git for the text of a file.
type asked struct {
	sio.VersionControl
	shows *int
}

func (a asked) Show(ref, p string) ([]byte, error) { *a.shows++; return a.VersionControl.Show(ref, p) }

// The process of git that gives the text of a file ends when nothing asks it for some seconds, so each edit started one: the text of the
// last commit does not change until the next commit, and the hook keeps it.
func TestTheHookAsksGitOnceForTheOldText(t *testing.T) {
	x, tree := codeWorld(t, map[string]string{"a/a.go": "package a\n\nfunc F() int { return 1 }\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) { F() }\n"})
	shows := 0
	repo := x.VCS.(*vcs.Fake)
	x.VCS = asked{repo, &shows}
	x, kept := indexed(t, x), new(Kept)
	edit := func(what, body string, want, found int) {
		t.Helper()
		shows = 0
		_ = tree.Seed("a/a.go", []byte("package a\n\nfunc F() int { return "+body+" }\n"))
		if got := pending(kept, x, "a/a.go"); shows != want || len(got) != found {
			t.Errorf("%s: git was asked %d times and %d tests found; want %d and %d", what, shows, len(got), want, found)
		}
	}
	edit("the first edit", "2", 1, 1)
	edit("the next one", "3", 0, 1)
	edit("back to the text of the commit", "1", 0, 0)
	shows = 0
	_ = tree.Seed("a/new.go", []byte("package a\n\nfunc New() int { return 1 }\n"))
	if pending(kept, x, "a/new.go"); shows != 0 {
		t.Errorf("a file that no commit has: git was asked %d times; want 0", shows)
	}
	_ = tree.Seed("a/a.go", []byte("package a\n\nfunc F() int { return 4 }\n"))
	if _, err := repo.CommitAll("more", false); err != nil {
		t.Fatal(err)
	}
	edit("the text of a new commit", "4", 1, 0)
	edit("an edit after it", "1", 0, 1)
}

// Where the compiled form of a package outside the module stands changes with the module file only. So the hook starts go for it once for
// each package: a new file, or an import that another file has, needs none.
func TestTheHookAsksGoOnceForACompiledPackage(t *testing.T) {
	const f = "\n\nfunc F() int { return 1 }\n"
	x, tree := codeWorld(t, map[string]string{"a/a.go": "package a\n\nimport _ \"net/http\"" + f,
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) { F() }\n"})
	list := x.Programs
	p := programs.NewFake()
	compiled := map[string]string{}
	place := func(ip string) string {
		at := "compiled/" + strings.ReplaceAll(ip, "/", "-")
		_ = tree.Seed(at, []byte("no real form"))
		return at
	}
	imports := []string{"net/http"}
	var asked []string
	p.TeachProgram("go", func(args []string, in string) sio.Result {
		r, _ := list.Run("go", args, in)
		if slices.Contains(args, "-export") {
			asked = args[slices.IndexFunc(args, func(a string) bool { return strings.HasPrefix(a, "-json") })+1:]
			for _, ip := range asked {
				compiled[ip] = place(ip)
				r.Stdout += `{"ImportPath":"` + ip + `","Export":"` + compiled[ip] + `"}` + "\n"
			}
			return r
		}
		q := goPackage{}
		if err := json.NewDecoder(strings.NewReader(r.Stdout)).Decode(&q); err != nil {
			t.Fatal(err)
		}
		q.Name, q.Imports, q.TestImports = "a", imports, []string{"testing"}
		b, _ := json.Marshal(q)
		_, tests, _ := strings.Cut(r.Stdout, "\n")
		r.Stdout = string(b) + "\n" + tests
		return r
	})
	x.Programs = p
	x, kept := indexed(t, x), new(Kept)
	edit := func(what, file, text string, want ...string) {
		t.Helper()
		asked = nil
		_ = tree.Seed(file, []byte(text))
		pending(kept, x, file)
		if !slices.Equal(asked, want) {
			t.Errorf("%s: go was asked for %q; want %q", what, asked, want)
		}
	}
	edit("the first edit", "a/a.go", "package a\n\nimport _ \"net/http\"\n"+f, "net/http", "testing")
	edit("a new file", "a/b.go", "package a\n\nfunc G() int { return 1 }\n")
	imports = []string{"net/http", "strings"}
	edit("a new import", "a/b.go", "package a\n\nimport _ \"strings\"\n", "strings")
	tree.Delete(compiled["testing"]) // go cleans its cache by itself
	edit("a compiled form that is gone", "a/c.go", "package a\n", "net/http", "strings", "testing")
	edit("another module file", "go.mod", "module m\n\ngo 1.25\n") // no Go file: the hook does not look
	edit("an edit after it", "a/d.go", "package a\n", "net/http", "strings", "testing")
}

// Go can take long for the compiled form of the packages, as with an empty build cache. The hook then goes by the files, which finds too many
// tests and never too few, and the reading goes on: a later edit has it, and nobody asks go a second time.
func TestAnEditDoesNotWaitForASlowReading(t *testing.T) {
	x, tree := codeWorld(t, map[string]string{"a/a.go": "package a\n\nfunc F() int { return 1 }\n\nfunc G() int { return 1 }\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) { F() }\n\nfunc TestG(t *testing.T) { G() }\n"})
	list, c := x.Programs, x.Clock.(*clock.Fake)
	p := programs.NewFake()
	slow, begun := make(chan struct{}), make(chan struct{}, 9)
	p.TeachProgram("go", func(args []string, in string) sio.Result {
		r, _ := list.Run("go", args, in)
		if slices.Contains(args, "-export") {
			begun <- struct{}{}
			<-slow
			return r
		}
		q := goPackage{}
		if err := json.NewDecoder(strings.NewReader(r.Stdout)).Decode(&q); err != nil {
			t.Error(err)
		}
		q.Name, q.TestImports = "a", []string{"testing"}
		b, _ := json.Marshal(q)
		_, tests, _ := strings.Cut(r.Stdout, "\n")
		r.Stdout = string(b) + "\n" + tests
		return r
	})
	x.Programs = p
	x, kept := indexed(t, x), new(Kept)
	edit := func(n string) <-chan int {
		_ = tree.Seed("a/a.go", []byte("package a\n\nfunc F() int { return "+n+" }\n\nfunc G() int { return 1 }\n"))
		found := make(chan int, 1)
		go func() { found <- len(pending(kept, x, "a/a.go")) }()
		return found
	}
	for i, n := range []string{"2", "3"} {
		found := edit(n)
		if i == 0 {
			<-begun
		}
		for stop := time.Now().Add(10 * time.Second); len(found) == 0 && time.Now().Before(stop); { // hang safety
			c.Advance(readWait)
			time.Sleep(5 * time.Millisecond)
		}
		if len(found) == 0 {
			t.Fatal("the edit waits for go")
		}
		if got := <-found; got != 2 {
			t.Errorf("edit %d while go compiles: %d tests; want both, by the files", i+1, got)
		}
	}
	close(slow)
	for stop := time.Now().Add(10 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		if got := <-edit("4"); got == 1 {
			break
		} else if time.Now().After(stop) {
			t.Fatalf("after go is done: %d tests; want TestF alone", got)
		}
	}
	if len(begun) != 0 {
		t.Errorf("go was asked %d more times", len(begun))
	}
}
