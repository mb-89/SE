package testsel

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"se/internal/api"
	sio "se/internal/io"
	"se/internal/io/programs"
	"se/internal/items"
	"se/internal/msg"
)

// namedList is goList with the names and the imports of the packages, as go gives them.
func namedList() string {
	list := strings.NewReplacer(`"GoFiles"`, `"Name": "NAME", "GoFiles"`, `"TestGoFiles"`, `"TestImports": ["testing"], "TestGoFiles"`,
		`"XTestGoFiles"`, `"XTestImports": ["testing"], "XTestGoFiles"`).Replace(goList)
	for _, n := range []string{"a", "b", "c"} {
		list = strings.Replace(list, `"Dir": "/r/`+n+`", "Name": "NAME"`, `"Dir": "/r/`+n+`", "Name": "`+n+`"`, 1)
	}
	return list
}

// The hook after an edit starts go once, and again only when a change since then alters what go list says: an import, the
// package's name, a build line, a file that came or went, the module file. The index names the files that changed; the
// edited file counts also when the index has not seen it yet. The findings are those of a new answer of go.
func TestTheHookAfterAnEditKeepsTheGoList(t *testing.T) {
	x, tree, _, _ := goWorld(t)
	p := programs.NewFake()
	x.Programs = p
	list := namedList()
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
	start, moved := "s1", [][]string{nil} // the index: this start of it, and what each change names
	stop, err := port.Answer(items.SinceName, func(m msg.Message) ([]msg.Message, error) {
		c := items.Changes{Mark: fmt.Sprintf("%s.%d", start, len(moved))}
		mark, _ := m.(*msg.Request).Args[items.FieldMark].(string)
		from, n, _ := strings.Cut(mark, ".")
		if at, err := strconv.Atoi(n); err != nil || from != start {
			c.New = true
		} else {
			c.Paths = slices.Concat(moved[at:]...)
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
		moved = append(moved, also)
		pending(kept, x, file)
		kept.saving.Wait()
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
	start, moved = "s2", [][]string{nil}
	edit("another start of SE", "a/a.go", "package a\n", 0) // the listing stayed on the disk, and Git says what changed
	kept = new(Kept)
	edit("another start, and a file came meanwhile", "c/new.go", "package c\n", 1)
	kept, x.Env = new(Kept), map[string]string{"GOFLAGS": "-tags=x"}
	edit("another start, and other settings of go", "a/a.go", "package a\n", 1)
	tree.Delete("c/new.go") // the taught list never had it
	before := starts
	_, _ = goTests(x, selection{changed: []string{"a/a.go"}, work: true}) // a command after the hook; the taught go runs no test
	if starts != before {
		t.Errorf("a command after the hook starts go list %d times; want none", starts-before)
	}
	if !slices.Contains(goListArgs(), "-buildvcs=false") {
		t.Error("go list asks git for the state of the repository, which nothing here reads")
	}
}

// A go list that never ends costs the hook that started it: the next edit starts another one, once the hook of the first
// has ended, and gets its findings.
func TestAGoListThatHangsCostsOneHook(t *testing.T) {
	x, _, _, c := goWorld(t)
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

// The answer of go list stands for the next command too, as long as the tree is the same: se push after se test starts no go
// for it. A changed file, a Go file that Git ignores, another setting of go and a day are each a new question; and so is
// each run of a module that builds from a folder outside.
func TestTheNextCommandTakesTheGoList(t *testing.T) {
	x, tree, _, clk := goWorld(t)
	starts := 0
	p := programs.NewFake()
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		if programs.Line("go", args) == programs.Line("go", goListArgs()) {
			starts++
			return sio.Result{Stdout: namedList()}
		}
		return sio.Result{}
	})
	x.Programs = p
	run := func(what string, want int) {
		t.Helper()
		before := starts
		if _, err := goTests(x, selection{changed: []string{"a/a.go"}, work: true}); err != nil {
			t.Fatal(err)
		}
		if starts-before != want {
			t.Errorf("%s: %d starts of go list; want %d", what, starts-before, want)
		}
	}
	put := func(p, text string) {
		t.Helper()
		if err := tree.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	run("the first command", 1)
	run("the next one", 0)
	put("a/a.go", "package a\n\nfunc G() {}\n")
	run("a change inside a function", 0)
	put("a/a.go", "package a\n\nimport \"os\"\n\nfunc G() { os.Exit(1) }\n")
	run("a new import", 1)
	run("the same tree again", 0)
	put("a/new.go", "package a\n")
	run("a new file", 1)
	tree.Delete("a/new.go")
	run("the new file goes", 1)
	x.Env = map[string]string{"GOFLAGS": "-tags=x"}
	run("another setting of go", 1)
	run("the same setting", 0)
	clk.Advance(goListFor)
	run("a day later", 1)
	put("go.mod", "module m\n\nreplace other => ../other\n")
	run("a module outside", 1)
	run("a module outside, again", 1)
}

// A package has no folder testdata in most cases, and its list of names says so: on a slow disk a question for each package costs.
func TestTheListOfAFolderSaysWhetherItHasTestdata(t *testing.T) {
	x, tree, _, _ := goWorld(t)
	if err := tree.Seed("b/testdata/in/x.txt", []byte("x")); err != nil {
		t.Fatal(err)
	}
	asked := &asksOfLists{Files: x.Files, of: map[string]int{}}
	x.Files = asked
	got := testdata(x, selection{}, map[string]string{"m/a": "a", "m/b": "b", "m": "."})
	if len(got["m/a"])+len(got["m"]) != 0 || !slices.Equal(got["m/b"], []string{"b/testdata/in/x.txt"}) {
		t.Errorf("the files of testdata: %v", got)
	}
	if asked.of["a/testdata"]+asked.of["testdata"] != 0 || asked.of["b/testdata"] == 0 {
		t.Errorf("asked for the folders %v; want b/testdata, and no testdata that is not there", asked.of)
	}
}

// asksOfLists counts the questions for a folder.
type asksOfLists struct {
	sio.Files
	of map[string]int
}

func (a *asksOfLists) List(p string) ([]string, error) { a.of[p]++; return a.Files.List(p) }
