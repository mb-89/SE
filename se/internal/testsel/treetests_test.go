package testsel

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/io/vcs"
)

// PS2.5a: a file that came or went makes plain se test run the tests that walk its folder, also when the file is outside the
// Go module, and no other test. A second run on the same files finds the pass.
// serves: C10
func TestANewFileRunsTheTestsOfTheTree(t *testing.T) {
	x, tree, p, _ := goWorld(t)
	walks := func(root string) string {
		return "package a\n\nimport \"testing\"\n\nfunc TestWalk(t *testing.T) { filepath.WalkDir(" + root + ", look) }\n"
	}
	_ = tree.Seed("a/walk_test.go", []byte(walks(`"../data"`)))
	_ = tree.Seed("data/old.yaml", []byte("a: 1\n"))
	g := x.VCS.(*vcs.Fake)
	if _, err := g.CommitAll("walk", false); err != nil {
		t.Fatal(err)
	}
	var runs []string
	list := strings.Replace(goList, `"a_test.go"`, `"a_test.go", "walk_test.go"`, 1)
	if list == goList {
		t.Fatal("the package a has no walk_test.go")
	}
	p.Teach(programs.Line("go", goListArgs()), sio.Result{Stdout: list})
	p.TeachProgram("go", goPasses(&runs, nil))
	one := []string{"test -json -count=1 -run ^(TestWalk)$ m/a"}
	for _, c := range []struct {
		name, file, text string
		want             []string
	}{
		{"a page elsewhere", "docs/x.md", "x\n", nil},
		{"a new file", "data/b.toml", "a = 1\n", one},
		{"the same again", "data/b.toml", "a = 1\n", nil},
		{"a changed text of an old file", "data/old.yaml", "a: 2\n", one}, // b.toml is still new, and the tree is another one
		{"a new file elsewhere beside it", "docs/y.md", "y\n", one},
	} {
		_ = tree.Seed(c.file, []byte(c.text))
		if got := ranNow(x, &runs); !slices.Equal(got, c.want) {
			t.Errorf("%s: ran %q, want %q", c.name, got, c.want)
		}
	}
	if _, err := g.CommitAll("all", false); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("data/old.yaml", []byte("a: 3\n"))
	if got := ranNow(x, &runs); len(got) != 0 {
		t.Errorf("a changed text alone: ran %q", got)
	}
	tree.Delete("data/old.yaml")
	if got := ranNow(x, &runs); !slices.Equal(got, one) {
		t.Errorf("a file that is gone: ran %q", got)
	}
}

// Which folders a test file walks: the paths of its code that climb out of its folder.
// serves: C10
func TestWhichFoldersATestReads(t *testing.T) {
	for code, want := range map[string]string{
		`filepath.WalkDir("../../..", f)`:                                        ".",
		"const top = `../..`\nfs.WalkDir(os.DirFS(top), \".\", f)":               "se",
		`root := filepath.Join("..", "..", "..", "stories"); fs.Glob(x, "*.md")`: "stories",
		`filepath.Glob("../../../stories/story-*.md")`:                           "stories/story-*.md",
		`files.Real{Root: "../../.."}`:                                           "", // a door names what it reads
		`filepath.WalkDir("../../../..", f)`:                                     "", // outside the repository
		`filepath.WalkDir(t.TempDir(), f)`:                                       "",
		`os.ReadFile("../../../README.md")`:                                      "", // it walks nothing
	} {
		if got := strings.Join(foldersRead(map[string][]byte{"se/internal/x/x_test.go": []byte("func TestX(t *testing.T) {\n" + code + "\n}")})["se/internal/x/x_test.go"], " "); got != want {
			t.Errorf("%s: %q, want %q", code, got, want)
		}
	}
	b, err := os.ReadFile("../checks/datalang/datalang_test.go")
	if err != nil {
		t.Fatal(err)
	}
	if got := foldersRead(map[string][]byte{"se/internal/checks/datalang/datalang_test.go": b})["se/internal/checks/datalang/datalang_test.go"]; !slices.Contains(got, ".") {
		t.Errorf("TestTodaysTree walks the whole tree, and the selection reads %q", got)
	}
}

// The files of a package share their names: one holds the path and another walks it. So it is in se/tests, where a new page of
// requirements must run the tests that list them. TestCases there is left out on purpose: it reads its own tables only.
// serves: C10
func TestAPackageSharesItsPath(t *testing.T) {
	const names, walks, helper, calls = "package x\nconst root = `../../..`\nfunc TestN(t *testing.T) {}\n", "package x\nfunc TestW(t *testing.T) { filepath.Glob(filepath.Join(root, dir)) }\n",
		"package x\nfunc list() { filepath.WalkDir(root, f) }\n", "package x\nfunc TestC(t *testing.T) { list() }\n"
	for name, c := range map[string]struct {
		pkg  map[string]string
		want string
	}{
		"the path is in another file": {map[string]string{"n_test.go": names, "w_test.go": walks, "c_test.go": calls}, "w_test.go"},
		"a helper walks":              {map[string]string{"n_test.go": names, "h_test.go": helper, "c_test.go": calls}, "c_test.go n_test.go"},
		"nothing walks":               {map[string]string{"n_test.go": names, "c_test.go": calls}, ""},
	} {
		pkg := map[string][]byte{}
		for p, b := range c.pkg {
			pkg["se/internal/x/"+p] = []byte(b)
		}
		var got []string
		for p, folders := range foldersRead(pkg) {
			got = append(got, strings.TrimPrefix(p, "se/internal/x/"))
			if !slices.Equal(folders, []string{"."}) {
				t.Errorf("%s: %s walks %q", name, p, folders)
			}
		}
		slices.Sort(got)
		if strings.Join(got, " ") != c.want {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
	top := os.DirFS("../../..") // the real package
	pkg := map[string][]byte{}
	files, err := fs.Glob(top, "se/tests/*_test.go")
	if err != nil || len(files) == 0 {
		t.Fatal(files, err)
	}
	for _, p := range files {
		if pkg[p], err = fs.ReadFile(top, p); err != nil {
			t.Fatal(err)
		}
	}
	got := foldersRead(pkg)
	if !slices.Contains(got["se/tests/items_test.go"], ".") || got["se/tests/runner_test.go"] != nil {
		t.Errorf("items_test.go walks %q and runner_test.go %q; want the whole tree, and nothing", got["se/tests/items_test.go"], got["se/tests/runner_test.go"])
	}
}

// Which tests can read a text that the program holds (reading): by the paths in their code, and in what that code names.
// serves: C10
func TestWhichTestsReadAText(t *testing.T) {
	const text = "se/internal/m/agents/a.md"
	for name, c := range map[string]struct {
		file, code string
		want       bool
	}{
		"it names the text":              {"x/x_test.go", "func TestA(t *testing.T) { os.ReadFile(`../m/agents/a.md`) }", true},
		"it names another text":          {"x/x_test.go", "func TestA(t *testing.T) { os.ReadFile(`../m/agents/b.md`) }", false},
		"it walks a folder above it":     {"x/x_test.go", "func TestA(t *testing.T) { filepath.WalkDir(`../..`, f) }", true},
		"it walks a folder beside it":    {"x/x_test.go", "func TestA(t *testing.T) { filepath.WalkDir(`../n`, f) }", false},
		"a pattern":                      {"x/x_test.go", "func TestA(t *testing.T) { filepath.Glob(`../*/agents/*.md`) }", true},
		"the parts of a path":            {"x/x_test.go", "func TestA(t *testing.T) { files.Real{Root: filepath.Join(`..`, `..`)}.List() }", true},
		"a path that climbs later":       {"x/x_test.go", "func TestA(t *testing.T) { os.DirFS(`testdata/../..`) }", true},
		"a constant holds the path":      {"x/x_test.go", "const top = `../..`\nfunc TestA(t *testing.T) { os.DirFS(top) }", true},
		"a helper of a helper walks":     {"x/x_test.go", "func a() { b() }\nfunc b() { filepath.WalkDir(`..`, f) }\nfunc TestA(t *testing.T) { a() }", true},
		"a method of the package walks":  {"x/x_test.go", "func (w w) all() { filepath.WalkDir(`..`, f) }\nfunc TestA(t *testing.T) { w{}.all() }", true},
		"another test walks":             {"x/x_test.go", "func TestB(t *testing.T) { filepath.WalkDir(`..`, f) }\nfunc TestA(t *testing.T) {}", false},
		"TestMain goes there":            {"x/x_test.go", "func TestMain(m *testing.M) { os.Chdir(`..`) }\nfunc TestA(t *testing.T) {}", true},
		"a variable with no name does":   {"x/x_test.go", "var _ = os.DirFS(`..`)\nfunc TestA(t *testing.T) {}", true},
		"it asks where it runs":          {"x/x_test.go", "func TestA(t *testing.T) { d, _ := os.Getwd(); _ = d }", true},
		"it asks for the path of here":   {"x/x_test.go", "func TestA(t *testing.T) { d, _ := filepath.Abs(`.`); os.DirFS(filepath.Dir(filepath.Dir(d))) }", true},
		"it takes the folder of a shell": {"x/x_test.go", "func TestA(t *testing.T) { os.DirFS(filepath.Dir(os.Getenv(`PWD`))) }", true},
		"it asks Git for the way up":     {"x/x_test.go", "func TestA(t *testing.T) { exec.Command(`git`, `rev-parse`, `--show-cdup`) }", true},
		"it asks Git for all files":      {"x/x_test.go", "func TestA(t *testing.T) { exec.Command(`git`, `grep`, `x`, `--`, `:/`) }", true},
		"it builds a program":            {"x/x_test.go", "func TestA(t *testing.T) { exec.Command(\"go\", \"build\", \"se/cmd/se\") }", true},
		"the text lies below the folder": {"m/x_test.go", "func TestA(t *testing.T) { os.ReadFile(`agents/a.md`) }", true},
		"it reads nothing":               {"x/x_test.go", "func TestA(t *testing.T) {}", false},
	} {
		at, got := "se/internal/"+c.file, map[string]bool{}
		err := reading(path.Dir(at), map[string][]byte{at: []byte("package x\n\n" + c.code + "\n")}, []string{text}, got)
		if err != nil || got[at+"::TestA"] != c.want {
			t.Errorf("%s: %v, %v; want %v", name, got, err, c.want)
		}
	}
}

// Only a text that a program holds, or held, touches the tests that read it: a text beside the code does not.
func TestWhichTextsTouchTheirReaders(t *testing.T) {
	l := listing{Plain: map[string]goPackage{"m": {EmbedFiles: []string{"a.md"}}}, Dirs: map[string]string{"m": "se/m"}}
	changed := []string{"se/m/a.md", "se/m/README.md", "se/m/gone.md", "se/m/gone.go", "docs/gone.md"}
	gone := map[string]string{"se/m/gone.md": "se/m", "se/m/gone.go": "se/m", "docs/gone.md": "."}
	if got := l.texts("se", changed, gone); !slices.Equal(got, []string{"se/m/a.md", "se/m/gone.md"}) {
		t.Errorf("%q", got)
	}
}

// textWorld is the module of goWorld, all committed: a holds page.html, and TestB walks a, from which its package does not build.
func textWorld(t *testing.T) (sio.IO, *files.Fake, *[]string) {
	t.Helper()
	x, tree, p, _ := goWorld(t)
	runs := &[]string{}
	p.TeachProgram("go", goPasses(runs, nil))
	list := strings.Replace(goList, `"Dir": "/r/a", "GoFiles": ["a.go"], "T`, `"Dir": "/r/a", "GoFiles": ["a.go"], "EmbedFiles": ["page.html"], "T`, 1)
	p.Teach(programs.Line("go", goListArgs()), sio.Result{Stdout: list})
	_ = tree.Seed("a/page.html", []byte("0\n"))
	_ = tree.Seed("b/b_test.go", []byte("package b_test\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) { filepath.WalkDir(\"../a\", look) }\n"))
	commitAll(t, x, "all")
	return x, tree, runs
}

// A changed text that a program holds runs the test that reads it from the disk, though no build says so, and its pass holds for that text
// alone. A dry run says the same as the run.
// serves: C10
func TestAChangedTextRunsItsReaders(t *testing.T) {
	x, tree, runs := textWorld(t)
	for i, c := range []struct {
		text string
		runs bool
	}{{"1", true}, {"1", false}, {"2", true}, {"1", false}} {
		_ = tree.Seed("a/page.html", []byte(c.text+"\n"))
		if said := Test(x, []string{"--dry-run"}, nil).Result; strings.Contains(said, "TestB") != c.runs {
			t.Errorf("dry run %d: %q; want the reader: %v", i, said, c.runs)
		}
		if got := ranNow(x, runs); strings.Contains(strings.Join(got, " "), "TestB") != c.runs {
			t.Errorf("run %d: %q; want the reader: %v", i, got, c.runs)
		}
	}
}

// The text of the pass counts also where another change touches the reader: the text can be committed by then, or beside the edit.
// serves: C10
func TestAPassIsForItsTextAlsoWhenCodeChanged(t *testing.T) {
	x, tree, runs := textWorld(t)
	_ = tree.Seed("c/c.go", []byte("package c\n\nvar V = 1\n"))
	b := NewBackground(x)
	open := func() bool { return slices.Contains(b.open([]string{"c/c.go"}), "b/b_test.go::TestB") }
	if !open() {
		t.Error("the reader has a pass before any run")
	}
	if ranNow(x, runs); open() {
		t.Error("the pass does not hold for the same text")
	}
	_ = tree.Seed("a/page.html", []byte("1\n"))
	if !open() {
		t.Error("in the background the pass holds for another text")
	}
	if _, err := x.VCS.(*vcs.Fake).Commit("the page", nil, []string{"a/page.html"}); err != nil {
		t.Fatal(err)
	}
	if got := ranNow(x, runs); !strings.Contains(strings.Join(got, " "), "TestB") {
		t.Errorf("the text is committed: ran %q", got)
	}
}

// The verdict for a requirement (E7.holds) takes the pass of a reader for the text of now alone, and that of another test for its inputs.
// serves: C10
func TestTheVerdictTakesAPassForItsText(t *testing.T) {
	x, tree, runs := textWorld(t)
	_ = tree.Seed("c/c.go", []byte("package c\n\nvar V = 1\n"))
	_ = tree.Seed("a/a.go", []byte("package a\n\nvar V = 1\n"))
	ranNow(x, runs)
	holds := func() string {
		got, err := HoldsCall(x, []byte(`{"tests": ["a/a_test.go::TestA", "b/b_test.go::TestB"]}`))
		return fmt.Sprint(got, err)
	}
	const a, b = "a/a_test.go::TestA:pass", "b/b_test.go::TestB:pass"
	if got := holds(); !strings.Contains(got, a) || !strings.Contains(got, b) {
		t.Errorf("after the run: %s", got)
	}
	_ = tree.Seed("b/more.yaml", []byte("a: 1\n")) // the code is another one now, and the texts are the same
	if got := holds(); !strings.Contains(got, a) || !strings.Contains(got, b) {
		t.Errorf("another file: %s", got)
	}
	_ = tree.Seed("a/page.html", []byte("1\n"))
	if got := holds(); strings.Contains(got, b) {
		t.Errorf("another text: %s", got)
	}
}

// A dry run does not know the rest of the tree, so it names a test that walks the folder of a new file, also when it passed.
func TestADryRunNamesTheTestsThatWalk(t *testing.T) {
	x, tree, runs := textWorld(t)
	for _, text := range []string{"1", "2"} {
		_ = tree.Seed("a/new.toml", []byte("a = "+text+"\n"))
		if said := Test(x, []string{"--dry-run"}, nil).Result; !strings.Contains(said, "TestB") {
			t.Errorf("%s: %q", text, said)
		}
		ranNow(x, runs)
	}
}

// silent is a Git that names no files.
type silent struct{ sio.VersionControl }

func (silent) Files(string) ([]string, error) { return nil, vcs.ErrLate }

// While Git does not name the files, nobody knows which tests walk the folder of a new one: that is no "none".
func TestNoWalkIsKnownWhileGitIsSilent(t *testing.T) {
	x, tree, _, _ := goWorld(t)
	_ = tree.Seed("data/new.yaml", []byte("a: 1\n"))
	x.VCS = silent{x.VCS}
	if got, err := walked(x, "HEAD", []string{"data/new.yaml"}); err == nil {
		t.Errorf("%v and no error", got)
	}
	if in, err := goReach(x, []string{"data/new.yaml"}); err == nil {
		t.Errorf("a file that go can read: %v, and no error", in)
	}
	if sum, err := treeHashes(x); err == nil {
		t.Errorf("a hash of a part of the tree: %s", sum.loose)
	}
}

// The process names the command that runs the tests. While it does not load, nobody knows the command: that is no "none".
func TestNoCommandIsKnownWhileTheProcessDoesNotLoad(t *testing.T) {
	x, tree, _, _ := goWorld(t)
	_ = tree.Seed("process/steps.cue", []byte("package model\n\nuses: {\n"))
	if command, err := Command(x); err == nil {
		t.Errorf("%q and no error", command)
	}
}
