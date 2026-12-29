package testsel

import (
	"encoding/json"
	"path"
	"slices"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// codeWorld is a Go module m with the files, committed, and a fake go that lists its packages from their source. Each
// test passes.
func codeWorld(t *testing.T, code map[string]string) (sio.IO, *files.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/r"})
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	_ = tree.Seed("go.mod", []byte("module m\n\ngo 1.24\n"))
	for f, text := range code {
		_ = tree.Seed(f, []byte(text))
	}
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	p := programs.NewFake()
	runs := &[]string{}
	pass := goPasses(runs, nil)
	x := sio.IO{Files: tree, VCS: g, Programs: p, Clock: clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)), Harness: harness.NewFake(nil)}
	p.TeachProgram("go", func(args []string, in string) sio.Result {
		switch {
		case slices.Contains(args, "-export"):
			return sio.Result{}
		case args[0] == "list":
			return sio.Result{Stdout: listCode(t, x)}
		}
		return pass(args, in)
	})
	return x, tree
}

// listCode is what go list says of the packages in the tree.
func listCode(t *testing.T, x sio.IO) string {
	t.Helper()
	committed, _ := x.VCS.Files("HEAD")
	changed, _ := x.VCS.Changed("HEAD")
	ps := map[string]*goPackage{}
	deps, tests := map[string][]string{}, map[string][]string{}
	all := slices.Compact(slices.Sorted(slices.Values(slices.Concat(committed, changed))))
	for _, f := range all {
		b, err := x.Files.Read(f)
		if path.Ext(f) != ".go" || err != nil {
			continue
		}
		dir, name := path.Dir(f), path.Base(f)
		ip := "m/" + dir
		if ps[ip] == nil {
			ps[ip] = &goPackage{ImportPath: ip, Dir: "/r/" + dir}
		}
		q := ps[ip]
		var in []string
		for _, l := range strings.Split(string(b), "\n") {
			if _, i, ok := strings.Cut(l, `"m/`); ok && !strings.Contains(l, "(") {
				in = append(in, "m/"+strings.TrimSuffix(i, `"`))
			}
			if p, ok := strings.CutPrefix(l, "//go:embed "); ok {
				q.EmbedPatterns = append(q.EmbedPatterns, p)
				for _, d := range all {
					if covers(path.Join(dir, p), d) {
						q.EmbedFiles = append(q.EmbedFiles, strings.TrimPrefix(d, dir+"/"))
					}
				}
			}
		}
		switch {
		case !strings.HasSuffix(name, "_test.go"):
			q.GoFiles, q.Imports = append(q.GoFiles, name), append(q.Imports, in...)
			deps[ip] = append(deps[ip], in...)
		case strings.Contains(string(b), "_test\n"):
			q.XTestGoFiles, q.XTestImports, tests[ip] = append(q.XTestGoFiles, name), append(q.XTestImports, in...), append(tests[ip], in...)
		default:
			q.TestGoFiles, q.TestImports, tests[ip] = append(q.TestGoFiles, name), append(q.TestImports, in...), append(tests[ip], in...)
		}
	}
	var closure func(ip string, met map[string]bool)
	closure = func(ip string, met map[string]bool) {
		for _, d := range deps[ip] {
			if !met[d] {
				met[d] = true
				closure(d, met)
			}
		}
	}
	var out strings.Builder
	write := func(p goPackage) {
		b, _ := json.Marshal(p)
		out.Write(append(b, '\n'))
	}
	for ip, q := range ps {
		met := map[string]bool{}
		closure(ip, met)
		for d := range met {
			q.Deps = append(q.Deps, d)
		}
		write(*q)
		if len(q.TestGoFiles)+len(q.XTestGoFiles) > 0 {
			for _, d := range tests[ip] {
				met[d] = true
				closure(d, met)
			}
			main := goPackage{ImportPath: ip + ".test", Dir: "/tmp/b"}
			for d := range met {
				main.Deps = append(main.Deps, d)
			}
			write(main)
		}
	}
	return out.String()
}

// touchedBy gives the tests that run after the edits, each file with its new text ("" takes it away).
func touchedBy(t *testing.T, code, edits map[string]string) []string {
	t.Helper()
	x, tree := codeWorld(t, code)
	for f, text := range edits {
		if text == "" {
			tree.Delete(f)
		} else {
			_ = tree.Seed(f, []byte(text))
		}
	}
	changed, err := x.VCS.Changed("HEAD")
	if err != nil {
		t.Fatal(err)
	}
	o, err := SelectAsk(x, AskAll(), "HEAD", changed, "t")
	if err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for _, r := range o.Tests {
		_, name, _ := strings.Cut(r.ID, "::")
		out = append(out, name)
	}
	slices.Sort(out)
	return out
}

// doors is a module like SE: the doors of door, a real one in disk, and users of them.
func doors(more map[string]string) map[string]string {
	out := map[string]string{
		"door/door.go":      "package door\n\n// Files reads.\ntype Files interface{ Read(p string) string }\n\ntype Mode int\n\nconst (\n\tOff Mode = 1\n\tOn  Mode = 2\n)\n\nfunc Name(m Mode) string {\n\tswitch m {\n\tcase Off:\n\t\treturn \"off\"\n\tcase On:\n\t\treturn \"on\"\n\t}\n\treturn \"\"\n}\n\nconst Max = 3\n",
		"door/door_test.go": "package door\n\nimport \"testing\"\n\nfunc TestName(t *testing.T) { t.Log(Name(On)) }\n",
		"disk/disk.go":      "package disk\n\ntype Real struct{ Root string }\n\nfunc (r Real) Read(p string) string { return r.full(p) }\n\nfunc (r Real) full(p string) string { return r.Root + p }\n\nfunc (r Real) Size() int { return 1 }\n",
		"disk/disk_test.go": "package disk\n\nimport \"testing\"\n\nfunc TestSize(t *testing.T) { t.Log(Real{}.Size()) }\n",
		"use/use.go":        "package use\n\nimport (\n\t\"m/door\"\n)\n\nfunc Load(f door.Files) string { return f.Read(\"a\") }\n\nfunc Limit() int { return door.Max }\n\nfunc Plain() int { return 1 }\n",
		"use/use_test.go":   "package use_test\n\nimport (\n\t\"testing\"\n\n\t\"m/disk\"\n\t\"m/use\"\n)\n\nfunc TestLoad(t *testing.T) { t.Log(use.Load(disk.Real{})) }\n\nfunc TestLimit(t *testing.T) { t.Log(use.Limit()) }\n\nfunc TestPlain(t *testing.T) { t.Log(use.Plain()) }\n\nfunc TestMade(t *testing.T) { t.Log(disk.Real{}.Root) }\n",
	}
	for f, text := range more {
		out[f] = text
	}
	return out
}

// F29.b: a test is affected only when a declaration that it uses changed or is gone, directly or through others, and
// not when only a file changed that its program is built from.
func TestAChangeTouchesItsUsers(t *testing.T) {
	code := doors(nil)
	with := func(f string, pairs ...string) map[string]string {
		text := strings.NewReplacer(pairs...).Replace(code[f])
		if text == code[f] {
			t.Fatalf("no change in %s: %q", f, pairs)
		}
		return map[string]string{f: text}
	}
	for _, c := range []struct {
		what  string
		edits map[string]string
		want  []string
	}{
		{"a new interface that nobody uses", with("door/door.go", "const Max", "type Procs interface{ Start(name string) error }\n\nconst Max"), nil},
		{"a new test beside it", map[string]string{"door/door.go": code["door/door.go"] + "\ntype Procs interface{ Start() }\n",
			"door/procs_test.go": "package door\n\nimport \"testing\"\n\nfunc TestProcs(t *testing.T) { var p Procs; t.Log(p) }\n"}, []string{"TestProcs"}},
		{"a comment and the form", with("door/door.go", "// Files reads.", "// Files reads a file.\n//\n// Another word.", "const Max = 3", "const   Max =   3 // the limit"), nil},
		{"the body of a function", with("use/use.go", "return 1 }", "return 2 }"), []string{"TestPlain"}},
		{"a body that is called only through an interface, below the method", with("disk/disk.go", "return r.Root + p", "return p + r.Root"), []string{"TestLoad"}},
		{"a method that no interface calls", with("disk/disk.go", "Size() int { return 1 }", "Size() int { return 2 }"), []string{"TestSize"}},
		{"a constant", with("door/door.go", "Max = 3", "Max = 4"), []string{"TestLimit"}},
		{"a field of a struct", with("disk/disk.go", "struct{ Root string }", "struct{ Root, Top string }"), []string{"TestLoad", "TestMade", "TestSize"}},
		{"an interface", with("door/door.go", "interface{ Read(p string) string }", "interface{ Read(p string) string; Size() int }"), []string{"TestLoad"}},
		{"a new value that a switch has to know", with("door/door.go", "\tOn  Mode = 2\n", "\tOn  Mode = 2\n\tAuto Mode = 3\n"), []string{"TestName"}},
		{"a function that is gone", with("use/use.go", "func Plain() int { return 1 }", ""), []string{"TestPlain"}},
		{"an init", map[string]string{"disk/init.go": "package disk\n\nfunc init() { println() }\n"}, []string{"TestLimit", "TestLoad", "TestMade", "TestPlain", "TestSize"}},
		{"a directive of the file", with("use/use.go", "package use", "//go:"+"build !plan9\n\npackage use"), []string{"TestLimit", "TestLoad", "TestPlain"}},
		{"a document", map[string]string{"docs/a.md": "x\n"}, nil},
	} {
		t.Run(c.what, func(t *testing.T) {
			if got := touchedBy(t, code, c.edits); !slices.Equal(got, slices.Clip(append([]string{}, c.want...))) {
				t.Errorf("ran %q, want %q", got, c.want)
			}
		})
	}
}

// A method that is new and takes the place of one behind it changes who is called: the tests that reach the type and the
// call run.
func TestANewMethodThatIsCalledTouches(t *testing.T) {
	code := doors(map[string]string{"wrap/wrap.go": "package wrap\n\nimport (\n\t\"m/disk\"\n)\n\ntype Twice struct{ disk.Real }\n",
		"wrap/wrap_test.go": "package wrap_test\n\nimport (\n\t\"testing\"\n\n\t\"m/use\"\n\t\"m/wrap\"\n)\n\nfunc TestTwice(t *testing.T) { t.Log(use.Load(wrap.Twice{})) }\n\nfunc TestOther(t *testing.T) { t.Log(use.Plain()) }\n"})
	if got := touchedBy(t, code, map[string]string{"wrap/wrap.go": code["wrap/wrap.go"] + "\nfunc (t Twice) Read(p string) string { return p }\n"}); !slices.Equal(got, []string{"TestTwice"}) {
		t.Errorf("a new method: %q", got)
	}
	code["wrap/wrap.go"] += "\nfunc (t Twice) Read(p string) string { return p }\n"
	if got := touchedBy(t, code, map[string]string{"wrap/wrap.go": strings.Replace(code["wrap/wrap.go"], "\nfunc (t Twice) Read(p string) string { return p }\n", "", 1)}); !slices.Equal(got, []string{"TestTwice"}) {
		t.Errorf("it is gone: %q", got)
	}
}

// Data that a program binds: a changed entry touches the tests that reach it, a new one only the tests that state that
// they read the whole. The same holds for a table in a generated file.
func TestDataTouchesItsReaders(t *testing.T) {
	const made = "// Code generated by a test. DO NOT EDIT.\n\npackage reg\n\nconst One = \"x-1\"\n\nfunc All() []string {\n\treturn []string{\n\t\tOne,\n\t}\n}\n"
	code := map[string]string{
		"mod/x.yaml":        "errors:\n  - id: x-1\n",
		"mod/mod.go":        "package mod\n\n//go:embed x.yaml\nvar text string\n\nfunc Text() string { return text }\n\nfunc Size() int {\n\tn := len(Text())\n\treturn n\n}\n",
		"mod/mod_test.go":   "package mod\n\nimport \"testing\"\n\nfunc TestWhole(t *testing.T) { t.Log(Text()) }\n\nfunc TestText(t *testing.T) { t.Log(Size()) }\n",
		"reg/ids_gen.go":    made,
		"reg/reg_test.go":   "package reg\n\nimport \"testing\"\n\n// se: reads ../mod/*.yaml ids_gen.go\n\nfunc TestCurrent(t *testing.T) {}\n",
		"look/look_test.go": "package look\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestLook(t *testing.T) { t.Log(os.ReadFile(\"../docs/a.md\")) }\n\nfunc TestNoLook(t *testing.T) {}\n",
		"docs/a.md":         "a\n",
		"use/use.go":        "package use\n\nimport (\n\t\"m/reg\"\n)\n\nfunc Has() bool { return len(reg.All()) > 0 }\n",
		"use/use_test.go":   "package use\n\nimport \"testing\"\n\nfunc TestHas(t *testing.T) { t.Log(Has()) }\n",
	}
	more := strings.Replace(strings.Replace(made, "const One = \"x-1\"\n", "const One = \"x-1\"\n\nconst Two = \"x-2\"\n", 1), "\t\tOne,\n", "\t\tOne,\n\t\tTwo,\n", 1)
	for _, c := range []struct {
		what  string
		edits map[string]string
		want  []string
	}{
		{"a new error", map[string]string{"mod/x.yaml": code["mod/x.yaml"] + "  - id: x-2\n"}, []string{"TestCurrent", "TestWhole"}},
		{"a new error and its constant", map[string]string{"mod/x.yaml": code["mod/x.yaml"] + "  - id: x-2\n", "reg/ids_gen.go": more}, []string{"TestCurrent", "TestWhole"}},
		{"a file whose path stands in a test", map[string]string{"docs/a.md": "b\n"}, []string{"TestLook"}},
		{"a changed error", map[string]string{"mod/x.yaml": "errors:\n  - id: x-9\n"}, []string{"TestCurrent", "TestText", "TestWhole"}},
		{"a changed row of the table", map[string]string{"reg/ids_gen.go": strings.Replace(made, "\t\tOne,\n", "\t\t\"x\",\n", 1)}, []string{"TestCurrent", "TestHas"}},
		{"a changed constant", map[string]string{"reg/ids_gen.go": strings.Replace(made, `"x-1"`, `"x-3"`, 1)}, []string{"TestCurrent", "TestHas"}},
	} {
		if got := touchedBy(t, code, c.edits); !slices.Equal(got, c.want) {
			t.Errorf("%s: ran %q, want %q", c.what, got, c.want)
		}
	}
}

// A Go module can stand in a folder of the repository. A file beside it touches the Go tests that name it, by its path or by a line
// "se: reads", as one in the module does; any other file there touches none, and go is not asked.
func TestAFileBesideTheModuleTouchesItsReaders(t *testing.T) {
	x, tree := codeWorld(t, map[string]string{"stories/story-1.md": "one\n", "docs/a.md": "a\n", "docs/b.md": "b\n",
		"se/go.mod": "module m\n\ngo 1.24\n", "se/r/r_test.go": "package r\n\nimport \"testing\"\n\n// se: reads ../../stories/story-*.md\n\nfunc TestTables(t *testing.T) {}\n",
		"se/n/n_test.go": "package n\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestNamed(t *testing.T) { t.Log(os.ReadFile(\"../../docs/a.md\")) }\n"})
	tree.Delete("go.mod")
	_ = tree.Seed("se/f/f_test.go", []byte("package f\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestFolder(t *testing.T) { t.Log(os.ReadDir(\"../../prelim\")) }\n"))
	if _, err := x.VCS.(*vcs.Fake).CommitAll("the module in its folder", false); err != nil {
		t.Fatal(err)
	}
	for f, want := range map[string]bool{"stories/story-1.md": true, "stories/story-2.md": true, "docs/a.md": true, "docs/b.md": false, "stories/readme.md": false, "prelim/x/new.md": true} {
		if got, err := goReach(x, []string{f}); got != want || err != nil {
			t.Errorf("%s: %v %v; want %v", f, got, err, want)
		}
	}
	tree.Delete("se/go.mod")
	if got, err := goReach(x, []string{"docs/a.md"}); got || err != nil {
		t.Errorf("with no module: %v %v", got, err)
	}
}

// A test that names a folder above or beside its own, by a path with "..", reads each file below it, for nobody has to say so. A line
// "se: reads" in its file stands in place of the folder, also for a test of another file that asks the same helper. A text that only looks
// like such a path chooses nothing.
func TestAFolderThatATestNamesIsRead(t *testing.T) {
	head := func(pkg string) string {
		return "package " + pkg + "\n\nimport (\n\t\"os\"\n\t\"path/filepath\"\n\t\"strings\"\n\t\"testing\"\n)\n\n"
	}
	code := map[string]string{
		"a/b/b.go": "package b\n", "a/n.md": "n\n", "docs/a.md": "a\n", "docs/deep/b.md": "b\n", "top.md": "t\n",
		"a/w/w_test.go": head("w") + "var _ = strings.Cut\n\nfunc TestUp(t *testing.T) { t.Log(os.ReadDir(\"..\")) }\n\n" +
			"func TestTop(t *testing.T) { t.Log(filepath.Abs(\"../..\")) }\n\n" +
			"func TestAdded(t *testing.T) { t.Log(os.ReadFile(\"../../docs/\" + t.Name() + \".md\")) }\n\n" +
			"func TestJoined(t *testing.T) { t.Log(filepath.Join(\"..\", \"..\", \"docs\", t.Name())) }\n\n" +
			"func TestThroughAHelper(t *testing.T) { docs() }\n\n" +
			"func TestText(t *testing.T) { t.Log(t.Name()+\"..\"+t.Name(), strings.HasPrefix(t.Name(), \"../\"), filepath.Join(t.TempDir(), \"..\")) }\n",
		"a/w/help_test.go": "package w\n\nimport \"os\"\n\nfunc docs() { _, _ = os.ReadDir(\"../../docs\") }\n",
		"a/s/s_test.go":    "package s\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\n// se: reads ../../docs/*.md\n\nfunc top() { _, _ = os.ReadDir(\"../..\") }\n\nfunc TestStated(t *testing.T) { top() }\n",
		"a/s/o_test.go":    "package s\n\nimport \"testing\"\n\nfunc TestOther(t *testing.T) { top() }\n\nfunc TestNone(t *testing.T) {}\n",
	}
	for f, want := range map[string][]string{
		"top.md":         {"TestTop"},
		"a/n.md":         {"TestTop", "TestUp"},
		"a/b/b.go":       {"TestTop", "TestUp"},
		"docs/a.md":      {"TestAdded", "TestJoined", "TestOther", "TestStated", "TestThroughAHelper", "TestTop"},
		"docs/deep/b.md": {"TestAdded", "TestJoined", "TestThroughAHelper", "TestTop"},
	} {
		text := "changed\n"
		if path.Ext(f) == ".go" {
			text = "package b\n\nfunc New() {}\n"
		}
		if got := touchedBy(t, code, map[string]string{f: text}); !slices.Equal(got, want) {
			t.Errorf("%s: ran %q, want %q", f, got, want)
		}
	}
}

// A test that passed runs again when a file changes that it only reads: its pass was one for the file as it was. With the file as it
// was, the pass holds.
func TestAPassHoldsForTheFilesThatATestReads(t *testing.T) {
	x, tree := codeWorld(t, map[string]string{"docs/a.md": "one\n", "r/r_test.go": "package r\n\nimport \"testing\"\n\n// se: reads ../docs/a.md\n\nfunc TestTable(t *testing.T) {}\n"})
	for _, c := range []struct {
		text string
		runs int
	}{{"two\n", 1}, {"two\n", 0}, {"three\n", 1}, {"two\n", 0}} {
		_ = tree.Seed("docs/a.md", []byte(c.text))
		o, err := SelectAsk(x, AskAll(), "HEAD", []string{"docs/a.md"}, "t"+c.text)
		if err != nil || len(o.Tests)-o.Reused != c.runs {
			t.Errorf("%q: %d ran, %v; want %d; left %v", c.text, len(o.Tests)-o.Reused, err, c.runs, o.Left)
		}
	}
}

// F29.c by declaration: a contract stops a change only when it uses what changed.
func TestAContractStopsWhatItUses(t *testing.T) {
	code := map[string]string{
		"c/module.yaml":      "template: manifest/1\nelement: c\n",
		"c/c.go":             "package c\n\nfunc Shown() int { return 1 }\n\nfunc Hidden() int { return 1 }\n",
		"c/contract_test.go": "package c\n\nimport \"testing\"\n\nfunc TestContract(t *testing.T) { t.Log(Shown()) }\n",
		"u/u.go":             "package u\n\nimport (\n\t\"m/c\"\n)\n\nfunc A() int { return c.Shown() }\n\nfunc B() int { return c.Hidden() }\n",
		"u/u_test.go":        "package u\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { t.Log(A()) }\n\nfunc TestB(t *testing.T) { t.Log(B()) }\n",
	}
	for name, want := range map[string][]string{"Shown": {"TestContract"}, "Hidden": {"TestB"}} {
		if got := touchedBy(t, code, map[string]string{"c/c.go": strings.Replace(code["c/c.go"], name+"() int { return 1 }", name+"() int { return 2 }", 1)}); !slices.Equal(got, want) {
			t.Errorf("%s changed: ran %q, want %q", name, got, want)
		}
	}
}

// sealedOf gives the programs that ran sealed.
func sealedOf(x sio.IO) []string { return x.Programs.(*programs.Fake).SealedLines }
