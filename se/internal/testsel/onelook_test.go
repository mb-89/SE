package testsel

import (
	"strings"
	"testing"

	sio "se/internal/io"
)

// lookedAt counts the looks at the working tree.
type lookedAt struct {
	sio.VersionControl
	n *int
}

func (g lookedAt) Changed(base string) ([]string, error) {
	if !strings.Contains(base, "..") {
		*g.n++
	}
	return g.VersionControl.Changed(base)
}

// A command that runs tests looks at the tree at its start, and once more when tests ran, for these can write files. A push and
// a release do so too. Before, se test looked four times.
func TestARunOfTestsLooksAtTheTreeOnce(t *testing.T) {
	for way, run := range map[string]func(x sio.IO) error{
		"se test": func(x sio.IO) error {
			selectOnly(t, x)
			return nil
		},
		"a push":    func(x sio.IO) error { _, err := Select(x, "HEAD", []string{"a/a.go"}, "t1"); return err },
		"a release": func(x sio.IO) error { _, err := All(x, []string{"a/a.go", "b/b.go"}, "t2"); return err },
	} {
		x, tree, _ := commands(t)
		_ = tree.Seed("a/a.go", []byte("package a\n\nimport \"os\"\n\nfunc G() { os.Exit(1) }\n")) // go is asked anew
		n := 0
		x.VCS = lookedAt{x.VCS, &n}
		if err := run(*x); err != nil {
			t.Fatalf("%s: %v", way, err)
		}
		if n < 1 || n > 2 { // none: it took the look of another process
			t.Errorf("%s: %d looks; want 1, and one more when tests ran", way, n)
		}
	}
}

// selectOnly is se test up to the end of the tests: what comes after them is a work of its own.
func selectOnly(t *testing.T, x sio.IO) {
	t.Helper()
	if a := Test(x, []string{"a"}, nil); a.Result == "" {
		t.Fatalf("se test says nothing: %+v", a)
	}
}

// A new file that comes while go looks is in the answer of go and in no look of before. That answer is of no tree that is known,
// so the next command does not take it when the file is gone again: a Go file, and one that a package embeds.
func TestAFileThatComesWhileGoLooks(t *testing.T) {
	for file, in := range map[string]string{
		"a/new.go":  `"a.go", "new.go"]`,
		"a/new.txt": `"a.go"], "EmbedPatterns": ["*.txt"], "EmbedFiles": ["new.txt"]`,
	} {
		x, tree, _, _ := goWorld(t)
		starts := listsNaming(&x, func(first bool) string {
			if !first {
				return namedList()
			}
			_ = tree.Seed(file, []byte("package a\n"))
			said := strings.Replace(namedList(), `"a.go"]`, in, 1)
			if said == namedList() {
				t.Fatal("go does not name the file")
			}
			return said
		})
		for range 2 {
			y := x
			y.VCS = sio.OneLook(x.VCS)
			once(y)
			tree.Delete(file)
		}
		if *starts != 2 {
			t.Errorf("%s: %d starts of go list; want 2: the first answer names a file that is gone", file, *starts)
		}
	}
}
