package testsel

import (
	"errors"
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
	"se/internal/io/clock"
	"se/internal/io/files"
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
	// The hook parses no file and hashes no file that did not change: before, each edit did so with each test file of the project.
	sio.Told(kept.seen, "tests ", "a/a_test.go", func([]byte, error) (in testsOf) {
		t.Error("an edit parses the test files of other packages again")
		return in
	})
	sio.Told(kept.seen, "hash", "b/b.go", func([]byte, error) (h hashed) { t.Error("an edit hashes a file again that did not change"); return h })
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
	got, err := testdata(x, selection{}, map[string]string{"m/a": "a", "m/b": "b", "m": "."})
	if err != nil || len(got["m/a"])+len(got["m"]) != 0 || !slices.Equal(got["m/b"], []string{"b/testdata/in/x.txt"}) {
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

// commands gives a project whose go list was asked once, and a function that runs the tests as se test does and gives how often it
// asked go list for it.
func commands(t *testing.T) (x *sio.IO, tree *files.Fake, run func() int) {
	t.Helper()
	y, tree, _, _ := goWorld(t)
	x = &y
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
	run = func() int {
		before := starts
		_, _ = goTests(*x, selection{changed: []string{"a/a.go"}, work: true}) // a question that fails can stop the run
		return starts - before
	}
	if run() != 1 || run() != 0 {
		t.Fatal("the first command asks go once, and the next one takes its answer")
	}
	return x, tree, run
}

// Each change that go list can see makes a command ask it again; one that it cannot see does not.
func TestACommandAsksGoAfterEachChangeThatGoSees(t *testing.T) {
	constrained, err := os.ReadFile("testdata/constrained.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		what, file, text string // text "": the file goes
		asks             int
	}{
		{"an edit in a function", "a/a.go", "package a\n\nfunc G() {}\n", 0},
		{"a text of the project", "docs/a.md", "Text.\n", 0},
		{"go.mod", "go.mod", "module m\n\ngo 1.25\n", 1},
		{"go.sum", "go.sum", "x v1.0.0 h1:x\n", 1},
		{"go.work", "go.work", "go 1.24\n\nuse .\n", 1},
		{"a build tag", "a/a.go", string(constrained), 1},
		{"a new import", "a/a.go", "package a\n\nimport \"os\"\n\nfunc G() { os.Exit(1) }\n", 1},
		{"another package name", "a/a.go", "package z\n", 1},
		{"an embedded file", "a/a.go", "package a\n\nimport _ \"embed\"\n\n//go:embed x.txt\nvar X string\n", 1},
		{"a new file", "a/new.go", "package a\n", 1},
		{"a file goes", "a/a.go", "", 1},
		{"a new package", "d/d.go", "package d\n", 1},
	} {
		t.Run(c.what, func(t *testing.T) {
			_, tree, run := commands(t)
			if c.text == "" {
				tree.Delete(c.file)
			} else if err := tree.Seed(c.file, []byte(c.text)); err != nil {
				t.Fatal(err)
			}
			if got := run(); got != c.asks {
				t.Errorf("%d starts of go list; want %d", got, c.asks)
			}
		})
	}
}

// brokenGit is a Git that does not say what changed; brokenFiles a disk on which one path does not read.
type brokenGit struct{ sio.VersionControl }

func (brokenGit) Changed(string) ([]string, error) { return nil, errors.New("git was cut off") }

type brokenFiles struct {
	sio.Files
	p string
}

func (b brokenFiles) Read(p string) ([]byte, error) {
	if p == b.p {
		return nil, errors.New("access denied")
	}
	return b.Files.Read(p)
}

func (b brokenFiles) List(p string) ([]string, error) {
	if p == b.p {
		return nil, errors.New("access denied")
	}
	return b.Files.List(p)
}

// A question that fails is no answer: the kept list never stands on it, and no list is kept that does. After it, all is as before.
func TestAFailedQuestionTakesNoKeptList(t *testing.T) {
	const imports = "package a\n\nimport \"os\"\n\nfunc G() { os.Exit(1) }\n"
	t.Run("Git does not say what changed", func(t *testing.T) {
		x, tree, run := commands(t)
		_ = tree.Seed("a/a.go", []byte(imports))
		git := x.VCS
		x.VCS = brokenGit{git}
		run()
		x.VCS = git
		if got := run(); got != 1 {
			t.Errorf("after it: %d starts of go list; want 1, for the new import", got)
		}
	})
	for _, c := range []struct{ what, path, seed string }{
		{"a Go file that Git ignores", "a/made.go", "package a\n"},
		{"the folder of a package", "a", ""},
		{"go.mod", "go.mod", ""},
		{"a changed Go file that the list does not know", "a/new.go", "package a\n"},
	} {
		t.Run(c.what+" does not read", func(t *testing.T) {
			x, tree, run := commands(t)
			if c.path == "a/made.go" {
				_ = tree.Seed(".gitignore", []byte(".se/\nmade.go\n"))
				run()
			}
			if c.seed != "" {
				_ = tree.Seed(c.path, []byte(c.seed))
			}
			whole := x.Files
			x.Files = brokenFiles{whole, c.path}
			if got := run(); got != 1 {
				t.Errorf("%d starts of go list; want 1: nobody knows what changed", got)
			}
			want := 0 // the list of before still stands
			if c.seed != "" {
				want = 1
			}
			if x.Files = whole; run() != want {
				t.Errorf("after it: want %d starts of go list", want)
			}
		})
	}
}

// What changes while go looks counts as changed: go can have read it.
func TestAFileThatChangesWhileGoLooks(t *testing.T) {
	x, tree, _, _ := goWorld(t)
	starts, during := 0, func() { _ = tree.Seed("b/b.go", []byte("package b\n\nimport \"os\"\n\nfunc B() { os.Exit(1) }\n")) }
	p := programs.NewFake()
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		if programs.Line("go", args) != programs.Line("go", goListArgs()) {
			return sio.Result{}
		}
		if starts++; starts == 1 {
			during()
			return sio.Result{Stdout: strings.Replace(namedList(), `"Name": "b", `, `"Name": "b", "Imports": ["os"], `, 1)}
		}
		return sio.Result{Stdout: namedList()}
	})
	x.Programs = p
	run := func() { _, _ = goTests(x, selection{changed: []string{"a/a.go"}, work: true}) }
	run()
	if b, err := x.VCS.Show("HEAD", "b/b.go"); err != nil {
		t.Fatal(err)
	} else {
		_ = tree.Seed("b/b.go", b) // as in the commit again
	}
	if run(); starts != 2 {
		t.Errorf("%d starts of go list; want 2: the first answer holds an import that is gone", starts)
	}
}

// setWorld is a project whose go counts the asks for its settings and for the packages. during runs while go lists.
type setWorld struct {
	x           sio.IO
	p           *programs.Fake
	clk         *clock.Fake
	k           *Kept
	envs, lists atomic.Int32
	set         atomic.Value // what go says of its settings
	during      func()
}

func newSetWorld(t *testing.T) *setWorld {
	t.Helper()
	x, _, _, clk := goWorld(t)
	w := &setWorld{x: x, p: programs.NewFake(), clk: clk, k: new(Kept), during: func() {}}
	w.x.Programs = w.p
	w.set.Store("")
	w.p.TeachProgram("go", func(args []string, _ string) sio.Result {
		switch programs.Line("go", args) {
		case programs.Line("go", goEnvArgs()):
			w.envs.Add(1)
			return sio.Result{Stdout: `{"GOVERSION": "go1.27.5", "GOFLAGS": "` + w.set.Load().(string) + `"}`}
		case programs.Line("go", goListArgs()):
			w.lists.Add(1)
			w.during()
			return sio.Result{Stdout: namedList()}
		}
		return sio.Result{}
	})
	quietIndex(t, x)
	return w
}

// edit asks for the packages as the hook after an edit does that changes what go list says.
func (w *setWorld) edit(t *testing.T) {
	t.Helper()
	w.k.mu.Lock()
	w.k.by = nil
	w.k.mu.Unlock()
	w.x.Files.(*files.Fake).Delete(listFile("."))
	if _, _, _, err := w.k.packages(w.x, ".", nil); err != nil {
		t.Fatal(err)
	}
	w.k.saving.Wait()
}

// push gives how often a push asks go list.
func (w *setWorld) push() int32 {
	was := w.lists.Load()
	_, _ = goTests(w.x, selection{changed: []string{"a/a.go"}, work: true, extra: extra{sure: true}})
	return w.lists.Load() - was
}

// The start of a session and the first edit ask for the settings of go at the same moment: go starts once, and each edit after it takes that
// answer, until go or a file of its settings changes. A push still finds the proof of the list.
func TestOneAnswerOfTheSettingsForAllEdits(t *testing.T) {
	w := newSetWorld(t)
	w.k.Ahead(w.x)
	w.edit(t)
	w.edit(t)
	if n := w.envs.Load(); n != 1 {
		t.Errorf("go says its settings %d times for the start of a session and two edits; want 1", n)
	}
	if n := w.push(); n != 0 {
		t.Errorf("the push asks go list %d times; want 0, for the edit kept the list with its proof", n)
	}
	was := w.envs.Load()
	w.x.Files.(*files.Fake).Touch("/bin/go")
	w.edit(t)
	if n := w.envs.Load() - was; n != 1 {
		t.Errorf("another go: it says its settings %d times; want 1", n)
	}
}

// An answer that SE holds never lets a push take a list of other settings: not where they changed while go looked and came back, not where they changed
// before the edit in a way that no file tells, and not where they changed after it.
func TestAHeldAnswerOfTheSettingsProvesNoOtherList(t *testing.T) {
	for name, do := range map[string]func(w *setWorld){
		"while go looks, and back": func(w *setWorld) {
			w.during = func() { w.x.Files.(*files.Fake).Touch("/bin/go"); w.during = func() {} }
			w.edit(t)
		},
		"before the edit, and no file tells": func(w *setWorld) { w.set.Store("-tags=x"); w.edit(t) },
		"after the edit":                     func(w *setWorld) { w.edit(t); w.set.Store("-tags=x") },
	} {
		w := newSetWorld(t)
		w.k.Ahead(w.x)
		w.k.saving.Wait()
		if do(w); w.push() != 1 {
			t.Errorf("the settings changed %s: the push takes the kept list; want that it asks go", name)
		}
	}
}

// A go that hangs at the start of a session holds the first edit for ListTurn and no longer: it asks by itself then. A go that fails or breaks there leaves
// nothing held.
func TestTheFirstEditDoesNotHangOnTheStartOfTheSession(t *testing.T) {
	w := newSetWorld(t)
	hang, hangs := make(chan bool), make(chan bool)
	first := true
	w.p.TeachProgram("go", func(args []string, _ string) sio.Result {
		if args[0] == "list" {
			return sio.Result{Stdout: namedList()}
		}
		if w.envs.Add(1); first {
			first = false
			close(hangs)
			<-hang
			return sio.Result{Exit: 1}
		}
		return sio.Result{Stdout: `{"GOVERSION": "go1.27.5"}`}
	})
	w.k.Ahead(w.x)
	<-hangs
	done := make(chan error, 1)
	go func() { _, _, _, err := w.k.packages(w.x, ".", nil); done <- err }()
	for end := time.Now().Add(10 * time.Second); ; { // hang safety
		select {
		case err := <-done:
			if n := w.envs.Load(); err != nil || n != 2 {
				t.Errorf("the edit: %v, and go says its settings %d times; want 2", err, n)
			}
			close(hang)
			w.k.saving.Wait()
			return
		case <-time.After(20 * time.Millisecond):
			w.clk.Advance(ListTurn)
		}
		if time.Now().After(end) {
			t.Fatal("the edit waits for the start of the session")
		}
	}
}

// A go.work above the project comes, an edit lists by it, and it goes again: the list is no proof for a push, for go would answer another way.
func TestAGoWorkAboveComesAndGoes(t *testing.T) {
	w := newSetWorld(t)
	w.k.Ahead(w.x) // the start of the session: no go.work
	w.k.saving.Wait()
	w.x.Files.(*files.Fake).Over = []string{"go.work"}
	w.set.Store(`", "GOWORK": "/above/go.work`)
	w.edit(t)
	w.x.Files.(*files.Fake).Over = nil
	w.set.Store("")
	if n := w.push(); n != 1 {
		t.Errorf("the push asks go list %d times; want 1: the kept list is of a go.work that is gone", n)
	}
}
