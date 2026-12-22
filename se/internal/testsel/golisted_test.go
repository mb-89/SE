package testsel

import (
	"os"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/programs"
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
		kept.Pending(x, file)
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
	if ids := kept.Pending(x, "b/b_test.go"); len(ids) != 1 || ids[0].Path != "b/b_test.go" {
		t.Errorf("the tests with no pass: %+v; want TestB, as with a new answer of go", ids)
	}
	edit("a new import", "a/a.go", "package a\n\nimport \"m/c\"\n\nfunc F() { c.C() }\n", 1)
	edit("the import is gone", "a/a.go", "package a\n\nfunc F() {}\n", 0) // the taught list never had it
	edit("another package", "a/a.go", "package z\n", 1)
	edit("a build line", "a/a.go", string(constrained), 1)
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
