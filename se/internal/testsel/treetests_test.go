package testsel

import (
	"os"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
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
		if got := strings.Join(foldersRead("se/internal/x/x_test.go", []byte(code)), " "); got != want {
			t.Errorf("%s: %q, want %q", code, got, want)
		}
	}
	b, err := os.ReadFile("../checks/datalang/datalang_test.go")
	if err != nil {
		t.Fatal(err)
	}
	if got := foldersRead("se/internal/checks/datalang/datalang_test.go", b); !slices.Contains(got, ".") {
		t.Errorf("TestTodaysTree walks the whole tree, and the selection reads %q", got)
	}
}
