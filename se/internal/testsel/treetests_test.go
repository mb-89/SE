package testsel

import (
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/programs"
	"se/internal/io/vcport"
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

// silent is a Git that names no files.
type silent struct{ vcport.VersionControl }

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
	if loose, _, _, _, err := treeHashes(x); err == nil {
		t.Errorf("a hash of a part of the tree: %s", loose)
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
