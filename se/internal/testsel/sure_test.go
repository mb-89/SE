package testsel

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/items"
	"se/internal/msg"
)

// What go list can see of a change, by each rule: the packages embed files, also below testdata and in a group of variables, and one
// package lies below a folder testdata. Where a rule goes, its case fails.
func TestEachRuleOfAKeptList(t *testing.T) {
	const embeds = "package a\n\nimport \"embed\"\n\nvar (\n\t//go:embed testdata/*.txt web\n\tF embed.FS\n)\n"
	read := func(name string) string {
		b, err := os.ReadFile("testdata/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	l := listing{
		plain: map[string]goPackage{
			"m/a": {Name: "a", GoFiles: []string{"a.go"}, Imports: []string{"embed"}, EmbedPatterns: []string{"testdata/*.txt", "web"}, EmbedFiles: []string{"testdata/1.txt", "web/x.html"}},
			"m/b": {Name: "b", GoFiles: []string{"b.go"}, TestGoFiles: []string{"b_test.go"}, XTestGoFiles: []string{"x_test.go"}},
			"m/t": {Name: "gen", GoFiles: []string{"g.go"}},
		},
		dirs: map[string]string{"m/a": "a", "m/b": "b", "m/t": "b/testdata/gen"},
	}
	was := map[string]string{"a/a.go": embeds, "a/testdata/1.txt": "1", "a/web/x.html": "x", "b/b.go": "package b\n", "b/b_test.go": "package b\n", "b/x_test.go": "package b_test\n",
		"b/testdata/gen/g.go": "package gen\n", "b/testdata/in.txt": "in", "README.md": "r"}
	for name, c := range map[string]struct {
		file, text string // text "": it goes
		holds      bool
	}{
		"an edit in a function":                 {file: "b/b.go", text: "package b\n\nfunc F() {}\n", holds: true},
		"the text of an embedded file":          {file: "a/testdata/1.txt", text: "2", holds: true},
		"a text elsewhere":                      {file: "docs/a.md", text: "a", holds: true},
		"a new file in testdata of no embed":    {file: "b/testdata/new.txt", text: "n", holds: true},
		"a new Go file in testdata of a tool":   {file: "b/testdata/src/x/x.go", text: "package x\n", holds: true},
		"a file goes from testdata of no embed": {file: "b/testdata/in.txt", holds: true},
		"a new embedded file below testdata":    {file: "a/testdata/2.txt", text: "2"},
		"an embedded file goes":                 {file: "a/testdata/1.txt"},
		"a new file in an embedded folder":      {file: "a/web/deep/y.html", text: "y"},
		"a new file in a package of testdata":   {file: "b/testdata/gen/h.go", text: "package gen\n"},
		"an import in a package of testdata":    {file: "b/testdata/gen/g.go", text: "package gen\n\nimport \"os\"\n"},
		"an embed line in a group goes":         {file: "a/a.go", text: strings.Replace(embeds, " web", "", 1)},
		"an embed line in a group comes":        {file: "b/b.go", text: "package b\n\nvar (\n\t//go:embed x.txt\n\tX string\n)\n"},
		"a new Go file":                         {file: "b/n.go", text: "package b\n"},
		"a new package":                         {file: "n/n.go", text: "package n\n"},
		"a new C file beside a package":         {file: "b/n.c", text: "int n;"},
		"a Go file goes":                        {file: "b/b.go"},
		"a folder with a package goes":          {file: "b"},
		"an import":                             {file: "b/b.go", text: "package b\n\nimport \"os\"\n"},
		"an import of a test":                   {file: "b/b_test.go", text: "package b\n\nimport \"os\"\n"},
		"an import of an outer test":            {file: "b/x_test.go", text: "package b_test\n\nimport \"os\"\n"},
		"the name of a package":                 {file: "b/b.go", text: "package c\n"},
		"a build line":                          {file: "b/b.go", text: strings.Replace(read("constrained.txt"), "package a", "package b", 1)},
		"an old build line":                     {file: "b/b.go", text: read("constrained_old.txt")},
		"a file that does not parse":            {file: "b/b.go", text: "packag b\n"},
		"go.mod":                                {file: "go.mod", text: "module m\n"},
		"go.sum":                                {file: "go.sum", text: "x"},
		"go.work":                               {file: "go.work", text: "use .\n"},
		"go.work.sum":                           {file: "go.work.sum", text: "x"},
		"the list of the vendored modules":      {file: "vendor/modules.txt", text: "# x"},
	} {
		tree := files.NewFake(files.Rules{})
		for p, s := range was {
			_ = tree.Seed(p, []byte(s))
		}
		if tree.Delete(c.file); c.text != "" {
			_ = tree.Seed(c.file, []byte(c.text))
		}
		if got := l.holds(sio.IO{Files: tree}, []string{c.file}); got != c.holds {
			t.Errorf("%s: the list holds: %v; want %v", name, got, c.holds)
		}
	}
}

// ignoring is a Git that ignores one path.
type ignoring struct {
	sio.VersionControl
	p string
}

func (g ignoring) Changed(b string) ([]string, error) {
	ps, err := g.VersionControl.Changed(b)
	return slices.DeleteFunc(ps, func(p string) bool { return p == g.p }), err
}

func (g ignoring) Untracked() ([]string, error) {
	ps, err := g.VersionControl.Untracked()
	return slices.DeleteFunc(ps, func(p string) bool { return p == g.p }), err
}

// noTip is a Git that names no commit.
type noTip struct{ sio.VersionControl }

func (noTip) Tip(string) (string, error) { return "", sio.ErrNotFound }

// Each part of what a kept list rests on: where one differs, go is asked, also when the edit since is one that go does not see.
func TestEachPartOfTheKeyOfAKeptList(t *testing.T) {
	const inner = "package a\n\nfunc G() {}\n"
	t.Run("a setting of go, and an edit in a function", func(t *testing.T) {
		for _, k := range []string{"GOFLAGS", "CGO_ENABLED"} {
			x, tree, run := commands(t)
			_ = tree.Seed("a/a.go", []byte(inner))
			x.Env = map[string]string{k: "x"}
			if run() != 1 {
				t.Errorf("%s: the list of before is taken", k)
			}
		}
	})
	t.Run("another variable", func(t *testing.T) {
		x, tree, run := commands(t)
		_ = tree.Seed("a/a.go", []byte(inner))
		x.Env = map[string]string{"EDITOR": "x"}
		if run() != 0 {
			t.Error("go is asked for a setting that is not its own")
		}
	})
	t.Run("a Go file that Git ignores", func(t *testing.T) {
		x, tree, run := commands(t)
		x.VCS = ignoring{x.VCS, "a/gen.go"}
		_ = tree.Seed("a/gen.go", []byte("package a\n"))
		if run() != 1 || run() != 0 {
			t.Error("it comes: go is asked once")
		}
		_ = tree.Seed("a/gen.go", []byte("package a\n\nimport \"os\"\n"))
		if run() != 1 {
			t.Error("it changes, and the list of before is taken")
		}
		_ = tree.Seed("a/a.go", []byte(inner))
		if run() != 1 {
			t.Error("Git tells nothing of it, so an edit of another file asks go")
		}
	})
	t.Run("a file that changes where Git does not see it", func(t *testing.T) {
		x, tree, run := commands(t)
		_ = tree.Seed("a/a.go", []byte("package a\n\nimport \"os\"\n\nfunc G() { os.Exit(1) }\n"))
		_ = tree.Seed("b/b.go", []byte("package b\n\nfunc B() {}\n"))
		x.VCS = ignoring{x.VCS, "a/a.go"}
		if run() != 1 {
			t.Error("the list of before is taken")
		}
	})
	t.Run("no commit is known", func(t *testing.T) {
		x, _, _, _ := goWorld(t)
		git := x.VCS
		x.VCS = noTip{git}
		starts := listsOf(&x, nil)
		once(x)
		x.VCS = git
		_ = x.Files.(*files.Fake).Seed("a/a.go", []byte(inner))
		if once(x); *starts != 2 {
			t.Errorf("%d starts of go list; want 2: nobody knows which files changed since", *starts)
		}
	})
	t.Run("a changed file changes again while go looks, and is then as before", func(t *testing.T) {
		x, tree, _, _ := goWorld(t)
		_ = tree.Seed("a/a.go", []byte(inner)) // it differs from the commit already, so Git names the same files after it
		starts := 0
		p := programs.NewFake()
		p.TeachProgram("go", func(args []string, _ string) sio.Result {
			if programs.Line("go", args) != programs.Line("go", goListArgs()) {
				return sio.Result{}
			}
			if starts++; starts == 1 {
				_ = tree.Seed("a/a.go", []byte("package a\n\nimport \"os\"\n\nfunc G() { os.Exit(1) }\n"))
				return sio.Result{Stdout: strings.Replace(namedList(), `"Name": "a", `, `"Name": "a", "Imports": ["os"], `, 1)}
			}
			return sio.Result{Stdout: namedList()}
		})
		x.Programs = p
		once(x)
		_ = tree.Seed("a/a.go", []byte(inner))
		if once(x); starts != 2 {
			t.Errorf("%d starts of go list; want 2: the first answer has an import that is gone", starts)
		}
	})
	t.Run("a go.work above the repository", func(t *testing.T) {
		_, tree, run := commands(t)
		tree.Over = []string{"go.work"}
		if run() != 1 || run() != 1 {
			t.Error("the list of before is taken: no file here tells of a change there")
		}
	})
	t.Run("two modules whose lists lie in one file", func(t *testing.T) {
		x, _, _, _ := goWorld(t)
		starts := 0
		p := programs.NewFake()
		p.TeachProgram("go", func(args []string, _ string) sio.Result {
			if slices.Contains(args, "list") {
				starts++
			}
			return sio.Result{Stdout: namedList()}
		})
		x.Programs = p
		s := selection{}
		var err error
		if s.loose, s.whole, s.tree, s.differ, err = treeHashes(x); err != nil {
			t.Fatal(err)
		}
		for _, m := range []string{"x.y", "x-y"} {
			if _, err := s.listed(x, m); err != nil {
				t.Fatal(err)
			}
		}
		if listFile("x.y") != listFile("x-y") || starts != 2 {
			t.Errorf("%d starts of go list; want 2: each module has its own packages", starts)
		}
	})
	t.Run("the hook keeps a list of a module outside", func(t *testing.T) {
		x, tree, _, _ := goWorld(t)
		_ = tree.Seed("go.mod", []byte("module m\n\nreplace other => ../other\n"))
		if _, err := x.VCS.(*vcs.Fake).CommitAll("a module outside", false); err != nil {
			t.Fatal(err)
		}
		quietIndex(t, x)
		starts := listsOf(&x, nil)
		for range 2 { // each is a new start of SE
			k := new(Kept)
			if _, _, _, err := k.packages(x, ".", nil); err != nil {
				t.Fatal(err)
			}
			k.saving.Wait()
		}
		if *starts != 2 {
			t.Errorf("%d starts of go list; want 2: no file here tells of a change there", *starts)
		}
	})
}

// quietIndex is an index of the files that knows of no change.
func quietIndex(t *testing.T, x sio.IO) {
	t.Helper()
	port, err := x.Hub.Port(items.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	stop, err := port.Answer(items.SinceName, func(m msg.Message) ([]msg.Message, error) { // who has no mark knows nothing
		mark, _ := m.(*msg.Request).Args[items.FieldMark].(string)
		return items.Record(items.SinceName, items.Changes{Mark: "m", New: mark == ""})
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
}

// listsOf teaches the programs of x go list, with then after each start, and counts the starts.
func listsOf(x *sio.IO, then func()) *int {
	return listsNaming(x, func(bool) string {
		if then != nil {
			then()
		}
		return namedList()
	})
}

// listsNaming counts the starts of go list; says gives what go answers, the first time and after it.
func listsNaming(x *sio.IO, says func(first bool) string) *int {
	n := new(int)
	p := programs.NewFake()
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		if programs.Line("go", args) != programs.Line("go", goListArgs()) {
			return sio.Result{}
		}
		*n++
		return sio.Result{Stdout: says(*n == 1)}
	})
	x.Programs = p
	return n
}

// once is one run of se test for a change of a/a.go.
func once(x sio.IO) { _, _ = goTests(x, selection{changed: []string{"a/a.go"}, work: true}) }

// What decides asks go for the packages of the tree that goes out: a push and a release. It does so with each kind of
// kept answer: that of the same tree, that of a tree before an edit which go does not see, and that of the hook. se test takes these, and says so.
func TestAPushAndAReleaseAskGoWhateverIsKept(t *testing.T) {
	kinds := map[string]func(x sio.IO, tree *files.Fake){
		"the same tree": func(sio.IO, *files.Fake) {},
		"after an edit": func(_ sio.IO, tree *files.Fake) { _ = tree.Seed("a/a.go", []byte("package a\n\nfunc G() {}\n")) },
		"from the hook": func(x sio.IO, _ *files.Fake) {
			b, _ := x.Files.Read(listFile("."))
			_ = x.Files.Write(listFile("."), []byte(regexp.MustCompile(`"key":"[^"]*"`).ReplaceAllString(string(b), `"key":""`)), owner)
		},
	}
	says := "chosen by the list of packages that go gave before"
	for kind, then := range kinds {
		for way, run := range map[string]func(x sio.IO) (Outcome, error){
			"a push":    func(x sio.IO) (Outcome, error) { return Select(x, "HEAD", []string{"a/a.go"}, "t1") },
			"a release": func(x sio.IO) (Outcome, error) { return All(x, []string{"a/a.go", "b/b.go"}, "t2") },
		} {
			x, tree, _ := commands(t)
			then(*x, tree)
			starts := listsOf(x, nil)
			o, err := run(*x)
			if err != nil || *starts != 1 || o.byKept() != "" {
				t.Errorf("%s, %s: %d starts of go list, %v, %q; want 1", way, kind, *starts, err, o.byKept())
			}
		}
		x, tree, _ := commands(t)
		then(*x, tree)
		starts := listsOf(x, nil)
		if a := Test(*x, []string{"--all"}, nil); *starts != 0 || !strings.Contains(a.Result, says) {
			t.Errorf("se test, %s: %d starts of go list, and it says %q; want none, and that it says so", kind, *starts, a.Result)
		}
	}
}
