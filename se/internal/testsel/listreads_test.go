package testsel

import (
	"errors"
	"path"
	"regexp"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
)

// readsWorld is a project with one of each thing that go list reads, and some that it does not.
func readsWorld() map[string]string {
	return map[string]string{
		"go.mod": "module m\n\ngo 1.24\n", "go.sum": "x v1.0.0 h1:x\n", "vendor/modules.txt": "# x v1.0.0\n",
		"a/a.go": "// Package a.\npackage a\n\nimport \"os\"\n\nfunc A() { os.Exit(1) }\n", "a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n",
		"a/c.c": "int c;\n", "a/note.txt": "n", "a/testdata/gen/g.go": "package gen\n", "a/testdata/in.txt": "in",
		"b/b.go": "package b\n\nimport \"embed\"\n\nvar (\n\t//go:embed web all:hid page*.txt\n\tF embed.FS\n)\n", "b/web/x.html": "x", "b/hid/.x": "x", "b/page1.txt": "1", "b/other/o.txt": "o",
		"q/q.go": "package q\n\nimport _ \"embed\"\n\n//go:embed \"one page.txt\"\nvar P string\n", "q/one page.txt": "1",
		"README.md": "r", ".hidden/h.go": "package h\n", "top.go": "package m\n\nimport \"embed\"\n\n//go:embed *.tmpl .g*\nvar T embed.FS\n", ".git/HEAD": "x",
	}
}

func readsOf(t *testing.T, m map[string]string, known bool) string {
	t.Helper()
	tree, names := files.NewFake(files.Rules{}), map[string]bool{}
	for p, s := range m {
		_ = tree.Seed(p, []byte(s))
		names[p] = known
	}
	got, err := listReads(sio.IO{Files: tree}, ".", names)
	if err != nil {
		t.Fatal(err)
	}
	return got.key
}

// Each thing that go list reads, with one change of it that goes into the answer: a push that missed it would take a wrong list. A change that go
// does not read costs nothing.
func TestEachThingThatGoListReads(t *testing.T) {
	was := readsOf(t, readsWorld(), true)
	if got := readsOf(t, readsWorld(), false); got != was {
		t.Error("what Git names changes the answer; it may only spare a question")
	}
	const a = "// Package a.\npackage a\n\nimport \"os\"\n\nfunc A() { os.Exit(1) }\n"
	for name, c := range map[string]struct {
		file, text string // text "": it goes
		same       bool
	}{
		"an edit in a function":                      {"a/a.go", strings.Replace(a, "Exit(1)", "Exit(2)", 1), true},
		"a new function":                             {"a/a.go", a + "\n// B is new.\nfunc B() {}\n", true},
		"the text of an embedded file":               {"b/web/x.html", "y", true},
		"a text of the project":                      {"README.md", "s", true},
		"a new text beside a package":                {"a/new.txt", "n", true},
		"a new text in testdata":                     {"a/testdata/new.txt", "n", true},
		"a new text beside what is embedded":         {"b/other/p.txt", "p", true},
		"a Go file in a hidden folder":               {".hidden/i.go", "package h\n", true},
		"a commit":                                   {".git/index", "i", true},
		"a file that an embed line at the top takes": {"x.tmpl", "x", false},
		"go.mod":                                   {"go.mod", "module n\n", false},
		"go.sum":                                   {"go.sum", "y", false},
		"a go.work":                                {"go.work", "go 1.24\n\nuse .\n", false},
		"a go.work.sum":                            {"go.work.sum", "y", false},
		"a folder becomes a module":                {"a/go.mod", "module m/a\n", false},
		"the vendored modules":                     {"vendor/modules.txt", "# y\n", false},
		"a vendored package":                       {"vendor/x/x.go", "package x\n", false},
		"an import":                                {"a/a.go", strings.Replace(a, "\"os\"", "\"io\"", 1), false},
		"one more import":                          {"a/a.go", strings.Replace(a, "\"os\"\n", "\"os\"\nimport \"io\"\n", 1), false},
		"no import":                                {"a/a.go", "// Package a.\npackage a\n", false},
		"an import of a test":                      {"a/a_test.go", "package a\n\nimport (\n\t\"io\"\n\t\"testing\"\n)\n", false},
		"the name of a package":                    {"a/a.go", strings.Replace(a, "package a", "package z", 1), false},
		"a build line":                             {"a/a.go", "//" + "go:build windows\n\n" + a, false},
		"a line for cgo":                           {"a/a.go", strings.Replace(a, "import", "// #cgo LDFLAGS: -lm\nimport", 1), false},
		"a file that does not parse":               {"a/a.go", "packag a\n", false},
		"a new Go file":                            {"a/n.go", "package a\n", false},
		"a new Go file of another system":          {"a/n_windows.go", "package a\n", false},
		"a Go file goes":                           {"a/a_test.go", "", false},
		"a new package":                            {"n/n.go", "package n\n", false},
		"a new C file":                             {"a/n.c", "int n;\n", false},
		"a build line of a C file":                 {"a/c.c", "//" + "go:build windows\n\nint c;\n", false},
		"a new assembler file":                     {"a/n.s", "", false}, // it goes: see below
		"an import in a package of testdata":       {"a/testdata/gen/g.go", "package gen\n\nimport \"os\"\n", false},
		"a new file in an embedded folder":         {"b/web/deep/y.html", "y", false},
		"a new hidden file in an embedded folder":  {"b/hid/.y", "y", false},
		"a new file that an embed pattern takes":   {"b/page2.txt", "2", false},
		"an embedded file goes":                    {"b/web/x.html", "", false},
		"an embed line in a group":                 {"b/b.go", strings.Replace(readsWorld()["b/b.go"], " web", "", 1), false},
		"an embed line behind a comment far above": {"b/b.go", strings.Replace(readsWorld()["b/b.go"], "var (", "/*\nvar (", 1) + "*/\n", false},
		"a file beside an embed with quotes":       {"q/two page.txt", "2", false},
	} {
		m := readsWorld()
		if name == "a new assembler file" {
			c.text = "TEXT x\n"
		}
		if m[c.file] = c.text; c.text == "" {
			delete(m, c.file)
		}
		for _, known := range []bool{true, false} {
			if got := readsOf(t, m, known); (got == was) != c.same {
				t.Errorf("%s: the same to go: %v; want %v", name, got == was, c.same)
			}
		}
	}
}

// Where SE does not know all that go reads, or something does not read, it says so: then go is asked.
func TestWhereGoListReadsMore(t *testing.T) {
	tree := files.NewFake(files.Rules{})
	for p, s := range readsWorld() {
		_ = tree.Seed(p, []byte(s))
	}
	x := sio.IO{Files: tree}
	for _, p := range []string{".", "a", "a/a.go", "go.mod", "b/web", "a/note.txt"} { // the text is a file, and that it is one nobody can see
		y := x
		y.Files = brokenFiles{tree, p}
		if p == "a/note.txt" {
			y.Files = noLook{brokenFiles{tree, p}}
		}
		if _, err := listReads(y, ".", nil); err == nil {
			t.Errorf("%s does not read, and nobody says it", p)
		}
	}
	says := func(env string) (goSet, error) {
		p := programs.NewFake()
		p.Teach(programs.Line("go", goEnvArgs()), sio.Result{Stdout: env})
		return goSettings(sio.IO{Files: tree, Programs: p}, ".")
	}
	was, err := says(`{"GOVERSION": "go1.27.5", "CGO_ENABLED": "1", "GOFLAGS": "-tags=x -mod=mod"}`)
	if err != nil {
		t.Fatal(err)
	}
	for env, same := range map[string]bool{
		`{"GOVERSION": "go1.27.5", "CGO_ENABLED": "1", "GOFLAGS": "-tags=x -mod=mod"}`: true,
		`{"GOVERSION": "go1.27.6", "CGO_ENABLED": "1", "GOFLAGS": "-tags=x -mod=mod"}`: false,
		`{"GOVERSION": "go1.27.5", "CGO_ENABLED": "0", "GOFLAGS": "-tags=x -mod=mod"}`: false,
		`{"GOVERSION": "go1.27.5", "CGO_ENABLED": "1", "GOFLAGS": "-tags=y -mod=mod"}`: false,
	} {
		if got, err := says(env); err != nil || (got.key == was.key) != same {
			t.Errorf("%s: the same: %v %v; want %v", env, got.key == was.key, err, same)
		}
	}
	for _, env := range []string{`{"GOVERSION": "go1.99"}`, `{"GOVERSION": "devel"}`, `{}`, `no`, `{"GOVERSION": "go1.27", "GOFLAGS": "-modfile=/x"}`,
		`{"GOVERSION": "go1.27", "GOFLAGS": "-v -overlay=/x"}`, `{"GOVERSION": "go1.27", "GOWORK": "/elsewhere/go.work"}`,
		`{"GOVERSION": "go1.27", "GOWORK": "dev.work"}`, `{"GOVERSION": "go1.27", "GOWORK": ".w/go.work"}`, `{"GOVERSION": "go1.27", "GOMOD": "/go.mod"}`,
		`{"GOVERSION": "go1.27", "GO111MODULE": "off"}`} {
		if _, err := says(env); err == nil {
			t.Errorf("%s: SE is sure", env)
		}
	}
}

// A go.mod and a go.work name folders. What go reads in one that no walk goes into is in no key, so go is asked: one outside, a hidden one, and a line
// that SE does not read.
func TestTheFoldersThatAModuleFileNames(t *testing.T) {
	const testdata = "a/testdata/m/go.mod"
	for _, c := range []struct {
		file, text string
		sure       bool
	}{
		{"go.mod", "replace x => ./x", true},
		{"go.mod", "replace x => ./a/../x", true},
		{"go.mod", "replace x => \"./x\" // ../y", true},
		{"go.mod", "replace x v1.0.0 => example.com/y v1.0.0", true},
		{"go.mod", "replace x => .hidden v1.0.0", true}, // the name of a module: go takes a folder only with ./ before it
		{"go.mod", "// replace x => ../x", true},
		{"go.work", "use .", true},
		{"go.work", "use (\n\t.\n\t./x\n)", true},
		{testdata, "replace x => ../../../../x", true}, // go list . does not read it
		{"go.mod", "replace x => ../x", false},
		{"go.mod", "replace x => ..", false},
		{"go.mod", "replace x => ./../x", false},
		{"go.mod", "replace x => ./a/../../x", false},
		{"go.mod", "replace x => \"../x\"", false},
		{"go.mod", "replace x => `../x`", false},
		{"go.mod", "replace x=>../x", true}, // go does not take these two
		{"go.mod", "replace \"x\"=>\"../x\"", false},
		{"go.mod", "replace (\n\tx => ./x\n\ty v1.0.0 => ../y\n)", false},
		{"go.mod", "replace(\n\ty => ../y\n)", false},
		{"go.mod", "replace x => \"../x", false},
		{"go.mod", "replace x => C:\\x", false},
		{"go.mod", "replace x => ..\\x", false},
		{"go.mod", "replace x => ./.local", false},
		{"go.mod", "replace x => ./a/.local/x", false},
		{"sub/go.mod", "replace x => /x", false},
		{"sub/go.mod", "replace x => ../x", true},
		{"sub/go.mod", "replace x => ../../x", false},
		{"go.work", "use ../x", false},
		{"go.work", "use ..", false},
		{"go.work", "use (\n\t.\n\t./.tools\n)", false},
		{"go.work", "use ./a/testdata/m", false}, // and nobody looked at the go.mod there
		{"go.work", "replace x => ../x", false},
	} {
		y := files.NewFake(files.Rules{})
		_ = y.Seed(c.file, []byte(c.text+"\n"))
		if _, err := listReads(sio.IO{Files: y}, ".", nil); (err == nil) != c.sure || err != nil && !errors.Is(err, errUnsure) {
			t.Errorf("%s, %s: %v; sure: want %v", c.file, c.text, err, c.sure)
		}
	}
	y := files.NewFake(files.Rules{})
	_ = y.Seed(testdata, []byte("replace x => ../../../../x\n"))
	if _, err := listReads(sio.IO{Files: y}, path.Dir(testdata), nil); !errors.Is(err, errUnsure) {
		t.Errorf("the module of the question names a folder outside: %v", err)
	}
}

// noLook is a disk that says of nothing what it is.
type noLook struct{ sio.Files }

func (noLook) Look(string, int) (int64, []byte, error) { return 0, nil, errors.New("access denied") }

// A push takes the answer that go gave for what it would read again, and asks for all else; also where se test takes the kept list, and where Git
// does not see the change.
func TestAPushTakesTheListOnlyForTheSameReads(t *testing.T) {
	for name, c := range map[string]struct {
		do    func(x *sio.IO, tree *files.Fake)
		asked int
	}{
		"nothing changed":       {func(*sio.IO, *files.Fake) {}, 0},
		"an edit in a function": {func(_ *sio.IO, f *files.Fake) { _ = f.Seed("a/a.go", []byte("package a\n\nfunc G() {}\n")) }, 0},
		"a new import": {func(_ *sio.IO, f *files.Fake) {
			_ = f.Seed("a/a.go", []byte("package a\n\nimport \"os\"\n\nvar _ = os.Args\n"))
		}, 1},
		"a new package that Git ignores": {func(x *sio.IO, f *files.Fake) {
			x.VCS = ignoring{x.VCS, "n/n.go"}
			_ = f.Seed("n/n.go", []byte("package n\n"))
		}, 1},
		"a file does not read": {func(x *sio.IO, f *files.Fake) { x.Files = brokenFiles{f, "docs"}; _ = f.Seed("docs/a.txt", nil) }, 1},
		"a setting that only go knows": {func(x *sio.IO, _ *files.Fake) {
			x.Programs.(*programs.Fake).Teach(programs.Line("go", goEnvArgs()), sio.Result{Stdout: `{"GOVERSION": "go1.27.5", "CC": "x"}`})
		}, 1},
		"go says no settings": {func(x *sio.IO, _ *files.Fake) {
			x.Programs.(*programs.Fake).Teach(programs.Line("go", goEnvArgs()), sio.Result{Exit: 1})
		}, 1},
		"a day went by": {func(x *sio.IO, _ *files.Fake) { x.Clock.(*clock.Fake).Advance(25 * time.Hour) }, 1},
	} {
		x, tree, _ := commands(t)
		p, starts := programs.NewFake(), 0
		p.Teach(programs.Line("go", goEnvArgs()), sio.Result{Stdout: `{"GOVERSION": "go1.27.5"}`})
		p.TeachProgram("go", func(args []string, _ string) sio.Result {
			if programs.Line("go", args) == programs.Line("go", goListArgs()) {
				starts++
				return sio.Result{Stdout: namedList()}
			}
			return sio.Result{}
		})
		x.Programs = p
		push := func() int {
			was := starts
			_, _ = goTests(*x, selection{changed: []string{"a/a.go"}, work: true, extra: extra{sure: true}})
			return starts - was
		}
		if push() != 1 || push() != 0 {
			t.Fatalf("%s: the first push asks go, and the next one takes its answer", name)
		}
		if c.do(x, tree); push() != c.asked {
			t.Errorf("%s: a push asks go list %d times; want %d", name, 1-c.asked, c.asked)
		}
	}
}

// A push asks go for its settings once: what the tests of it asked says also what the environment leaves out.
//
// serves: F15.b
func TestAPushAsksGoForItsSettingsOnce(t *testing.T) {
	x, _, _ := commands(t)
	p, asked := programs.NewFake(), 0
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		switch {
		case programs.Line("go", args) == programs.Line("go", goListArgs()):
			return sio.Result{Stdout: namedList()}
		case args[0] == "env":
			asked++
			return sio.Result{Stdout: `{"GOVERSION": "go1.27.5", "GOFLAGS": "-tags=x", "GOOS": "linux", "GOARCH": "amd64", "GOHOSTOS": "linux", "GOHOSTARCH": "amd64"}`}
		}
		return sio.Result{}
	})
	x.Programs = p
	for _, push := range []string{"the first push", "one that takes the kept list"} {
		r, err := goTests(*x, selection{changed: []string{"a/a.go"}, work: true, extra: extra{sure: true}})
		if err != nil {
			t.Fatal(err)
		}
		was := asked
		left, err := Filtered(*x, []string{"a/a.go"}, Outcome{listed: r.listed})
		if err != nil || len(left) != 1 || !strings.Contains(left[0].Cause, "-tags=x in GOFLAGS") || asked != was {
			t.Errorf("%s: %v, %v, and go is asked %d times more", push, left, err, asked-was)
		}
	}
}

// A file changes while go looks, for the push or for the hook after an edit. Nobody knows then what go read, so no push takes the answer; also where
// all is as before when go is done.
func TestNoPushTakesAListOfAMovingTree(t *testing.T) {
	const imports = "package a\n\nimport \"os\"\n\nvar _ = os.Args\n"
	withoutB := regexp.MustCompile(`(?s)\{"ImportPath": "m/b[^{]*\}\n`).ReplaceAllString(namedList(), "")
	for name, c := range map[string]struct {
		during func(f *files.Fake)
		list   string // what go says of what it saw
		asks   int    // of the push after it
	}{
		"nothing changed": {func(*files.Fake) {}, namedList(), 0},
		"go.mod changed":  {func(f *files.Fake) { _ = f.Seed("go.mod", []byte("module m\n\ngo 1.25\n")) }, namedList(), 1},
		"an import came and went": {func(f *files.Fake) {
			was, _ := f.Read("a/a.go")
			_ = f.Seed("a/a.go", []byte(imports))
			_ = f.Seed("a/a.go", was)
		}, strings.Replace(namedList(), `"Name": "a", `, `"Name": "a", "Imports": ["os"], `, 1), 1},
		"a folder went and came back": {func(f *files.Fake) {
			var was [][]byte
			for _, p := range []string{"b/b.go", "b/b_test.go"} {
				t, _ := f.Read(p)
				was = append(was, t)
				f.Delete(p)
			}
			_ = f.Seed("b/b.go", was[0])
			_ = f.Seed("b/b_test.go", was[1])
		}, withoutB, 1},
		"a build line came and went": {func(f *files.Fake) {
			was, _ := f.Read("b/b_test.go")
			_ = f.Seed("b/b_test.go", append([]byte("//"+"go:build ignore\n\n"), was...))
			_ = f.Seed("b/b_test.go", was)
		}, strings.Replace(namedList(), `"XTestGoFiles": ["b_test.go"]`, `"IgnoredGoFiles": ["b_test.go"]`, 1), 1},
		"a file came and went": {func(f *files.Fake) {
			_ = f.Seed("c/n.go", []byte("package c\n"))
			f.Delete("c/n.go")
		}, strings.Replace(namedList(), `"c.go"`, `"c.go", "n.go"`, 1), 1},
	} {
		for _, by := range []string{"a push", "the hook"} {
			x, tree, _, _ := goWorld(t)
			p, starts := programs.NewFake(), 0
			p.Teach(programs.Line("go", goEnvArgs()), sio.Result{Stdout: `{"GOVERSION": "go1.27.5"}`})
			p.TeachProgram("go", func(args []string, _ string) sio.Result {
				if programs.Line("go", args) != programs.Line("go", goListArgs()) {
					return sio.Result{}
				}
				if starts++; starts == 1 {
					c.during(tree)
					return sio.Result{Stdout: c.list}
				}
				return sio.Result{Stdout: namedList()}
			})
			x.Programs = p
			push := func() {
				_, _ = goTests(x, selection{changed: []string{"a/a.go"}, work: true, extra: extra{sure: true}})
			}
			if by == "a push" {
				push()
			} else {
				quietIndex(t, x)
				k := new(Kept)
				if _, _, _, err := k.packages(x, ".", nil); err != nil {
					t.Fatal(err)
				}
				k.saving.Wait()
			}
			if push(); starts != 1+c.asks {
				t.Errorf("%s while go looked for %s: the next push asked go %d times; want %d", name, by, starts-1, c.asks)
			}
		}
	}
}

// The answer of go counts only where SE looked at all that it names, where the files say what it says, and where the settings stayed.
func TestWhatGoAnsweredIsCheckedOnceMore(t *testing.T) {
	const tagged = "//" + "go:build never\n\npackage a\n"
	for name, c := range map[string]struct {
		do   func(f *files.Fake, l *listing, p *programs.Fake)
		sure bool
	}{
		"all is as it was": {func(*files.Fake, *listing, *programs.Fake) {}, true},
		"a package in a hidden folder": {func(_ *files.Fake, l *listing, _ *programs.Fake) {
			l.dirs["m/h"] = ".local"
		}, false},
		"a file that nobody looked at": {func(_ *files.Fake, l *listing, _ *programs.Fake) {
			a := l.plain["m/a"]
			a.EmbedFiles = []string{".hidden"}
			l.plain["m/a"] = a
		}, false},
		"the settings changed": {func(_ *files.Fake, _ *listing, p *programs.Fake) {
			p.Teach(programs.Line("go", goEnvArgs()), sio.Result{Stdout: `{"GOVERSION": "go1.27.5", "GOFLAGS": "-tags=x"}`})
		}, false},
		"go says no settings any more": {func(_ *files.Fake, _ *listing, p *programs.Fake) {
			p.Teach(programs.Line("go", goEnvArgs()), sio.Result{Exit: 1})
		}, false},
		"a folder came and went": {func(f *files.Fake, _ *listing, _ *programs.Fake) {
			_ = f.Seed("n/n.txt", nil)
			f.Delete("n/n.txt")
		}, false},
	} {
		x, tree, p, _ := goWorld(t)
		p.Teach(programs.Line("go", goListArgs()), sio.Result{Stdout: namedList()})
		l, err := asked(x, ".")
		if err != nil {
			t.Fatal(err)
		}
		w := watch(x, ".", nil)
		c.do(tree, &l, p)
		if read, set := w.saw(x, l); (read != "" && set != "") != c.sure {
			t.Errorf("%s: SE is sure: %v; want %v", name, !c.sure, c.sure)
		}
	}
	// go took the package from what it kept of another text with the same size and time: all looks as it was
	x, tree, p, _ := goWorld(t)
	p.Teach(programs.Line("go", goListArgs()), sio.Result{Stdout: namedList()})
	l, err := asked(x, ".")
	if err != nil {
		t.Fatal(err)
	}
	for text, tags := range map[string]string{tagged: "never", "package a\n": ""} {
		_ = tree.Seed("a/a.go", []byte(text))
		for _, with := range []string{"", "never"} {
			set := goSet{env: map[string]string{"GOVERSION": "go1.27.5", "GOFLAGS": "-tags=" + with}}
			if want := tags == "" || with == tags; l.agrees(x, set) != want {
				t.Errorf("%q with the tag %q: the answer agrees: want %v", text, with, want)
			}
		}
	}
}
