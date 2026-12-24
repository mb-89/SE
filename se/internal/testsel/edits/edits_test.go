package edits

import (
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/items"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/testkit/hubkit"
)

// goList is what go list says of the module m: b's external test imports c.
const goList = `{"ImportPath": "m/c", "Dir": "/r/c", "Name": "c", "GoFiles": ["c.go"]}
{"ImportPath": "m/a", "Dir": "/r/a", "Name": "a", "GoFiles": ["a.go"], "TestImports": ["testing"], "TestGoFiles": ["a_test.go"]}
{"ImportPath": "m/b", "Dir": "/r/b", "Name": "b", "GoFiles": ["b.go"], "XTestImports": ["testing"], "XTestGoFiles": ["b_test.go"]}
{"ImportPath": "m/a.test", "Dir": "/tmp/go-build", "Deps": ["m/a [m/a.test]", "testing"]}
{"ImportPath": "m/b.test", "Dir": "/tmp/go-build", "Deps": ["m/b", "m/b_test [m/b.test]", "m/c", "testing"]}
`

// goAnswers is a go whose tests all pass.
func goAnswers(args []string, _ string) sio.Result {
	if args[0] == "test" {
		return sio.Result{Stdout: `{"Action":"pass","Package":"m/a","Test":"TestA"}
{"Action":"pass","Package":"m/a","Test":"TestA2"}
{"Action":"pass","Package":"m/b","Test":"TestB"}
`}
	}
	return sio.Result{Stdout: goList}
}

// goWorld is an SE project with that module committed.
func goWorld(t *testing.T) (sio.IO, *files.Fake, *programs.Fake, *clock.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/r"})
	for p, s := range map[string]string{
		"se.yaml": "{}\n", "go.mod": "module m\n\ngo 1.24\n",
		"a/a.go": "package a\n", "a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n\nfunc TestA2(t *testing.T) {}\n",
		"b/b.go": "package b\n", "b/b_test.go": "package b_test\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) {}\n",
		"c/c.go": "package c\n",
	} {
		if err := tree.Seed(p, []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	p := programs.NewFake()
	p.TeachProgram("go", goAnswers)
	c := clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))
	m := hubkit.Machine(t, c)
	h := hub.NewLazy(func() (*hub.Bus, error) { return m.Own(c, "test", hubkit.Contracts(t), hub.Options{}) })
	t.Cleanup(h.Close)
	return sio.IO{Files: tree, VCS: g, Programs: p, Clock: c, Harness: harness.NewFake(nil), Hub: h}, tree, p, c
}

// readsOf counts the reads of each file.
type readsOf struct {
	sio.Files
	of map[string]int
}

func (r readsOf) Read(p string) ([]byte, error) { r.of[p]++; return r.Files.Read(p) }

// The files that one edit read serve the next one. A file that changed is read again: the edited one, one that the index names, and each
// one when the index started anew or does not know what changed.
func TestAnEditReadsOnlyWhatChanged(t *testing.T) {
	x, tree, _, _ := goWorld(t)
	port, err := x.Hub.Port(items.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	next := items.Changes{Mark: "1", New: true}
	stop, err := port.Answer(items.SinceName, func(msg.Message) ([]msg.Message, error) { return items.Record(items.SinceName, next) })
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	reads := readsOf{tree, map[string]int{}}
	x.Files = reads
	k := new(Kept)
	for _, c := range []struct {
		what string
		says items.Changes
		b, c int // the reads of b/b.go, the edited file, and of c/c.go
	}{
		{"the first edit", items.Changes{Mark: "1", New: true}, 1, 1},
		{"the next one", items.Changes{Mark: "2"}, 1, 0},
		{"the index names another file", items.Changes{Mark: "3", Paths: []string{"c/c.go"}}, 1, 1},
		{"the index does not know what changed", items.Changes{Mark: "4", All: true}, 1, 1},
		{"the index started anew", items.Changes{Mark: "5", New: true}, 1, 1},
	} {
		next = c.says
		clear(reads.of)
		f := k.view(x, "b/b.go")
		for range 2 {
			for _, p := range []string{"b/b.go", "c/c.go"} {
				if _, err := f.Read(p); err != nil {
					t.Fatal(err)
				}
			}
		}
		if reads.of["b/b.go"] != c.b || reads.of["c/c.go"] != c.c {
			t.Errorf("%s: %v; want %d and %d", c.what, reads.of, c.b, c.c)
		}
	}
	x.Hub = nil // with no index nobody knows
	clear(reads.of)
	if _, err := k.view(x, "b/b.go").Read("c/c.go"); err != nil || reads.of["c/c.go"] != 1 {
		t.Errorf("no index: %v, %v", reads.of, err)
	}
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
