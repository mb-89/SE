package testsel

import (
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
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

// A file as in HEAD changes while go looks, and is then put back. Git names it in no look of before, so the answer of go is of no tree that
// is known, and the next command asks go again: else a test that must run is left out.
func TestAFileThatChangesWhileGoLooksAndIsPutBack(t *testing.T) {
	x, tree, _, _ := goWorld(t)
	_ = tree.Seed("a/a.go", []byte("package a\n\nfunc G() {}\n"))
	starts := listsNaming(&x, func(first bool) string {
		if !first {
			return namedList()
		}
		_ = tree.Seed("b/b.go", []byte("package b\n\nimport \"os\"\n\nfunc B() { os.Exit(1) }\n"))
		return strings.Replace(namedList(), `"Name": "b", `, `"Name": "b", "Imports": ["os"], `, 1)
	})
	Test(x, nil, nil)
	_ = tree.Seed("b/b.go", []byte("package b\n"))
	if Test(x, nil, nil); *starts != 2 {
		t.Errorf("%d starts of go list; want 2: the first answer holds an import that is gone", *starts)
	}
}

// The same for a Go file that Git ignores: no look of Git names it.
func TestAnIgnoredFileThatChangesWhileGoLooksAndIsPutBack(t *testing.T) {
	x, tree, _, _ := goWorld(t)
	x.VCS = ignoring{x.VCS, "a/gen.go"}
	_ = tree.Seed("a/gen.go", []byte("package a\n"))
	starts := listsNaming(&x, func(first bool) string {
		if first {
			_ = tree.Seed("a/gen.go", []byte("package a\n\nimport \"os\"\n"))
		}
		return namedList()
	})
	b, _ := x.Files.Read("a/gen.go")
	once(x) // no list is kept yet, so nobody read the file before go
	_ = tree.Seed("a/gen.go", b)
	if once(x); *starts != 2 {
		t.Errorf("%d starts of go list; want 2", *starts)
	}
}

// A new file comes while the tests of Python run, and goes after them: they ran on code that is not there any more, so they hold for none.
func TestAFileThatComesWhilePythonTestsRun(t *testing.T) {
	x, write, _ := feeWorld(t)
	x.Programs.(*programs.Fake).TeachProgram("pytest", func([]string, string) sio.Result {
		write("conftest.py", "fee = 15\n")
		return sio.Result{Stdout: feeRun}
	})
	Test(x, []string{"--all"}, nil)
	x.Files.(*files.Fake).Delete("conftest.py")
	x.Clock.(*clock.Fake).Advance(time.Minute)
	if got := reqStates(t, x); got != "R1 not run, R2 not run" {
		t.Errorf("%s; want not run: nobody tested this code", got)
	}
}

// A test can write a new file that another test reads. What such a run gives holds for no tree (Results.Rest).
func TestAFileThatComesWhileGoTestsRun(t *testing.T) {
	for _, writes := range []bool{false, true} {
		x, tree, p, _ := goWorld(t)
		p.TeachProgram("go", func(args []string, _ string) sio.Result {
			if args[0] == "test" && writes {
				_ = tree.Seed("a/new.txt", []byte("new\n"))
			}
			return sio.Result{Stdout: `{"Action":"pass","Package":"m/b","Test":"TestB"}
{"Action":"pass","Package":"m/b"}
`}
		})
		_ = tree.Seed("c/c.go", []byte("package c\n\n// C changed.\n"))
		o, err := Select(x, "HEAD", []string{"c/c.go"}, "t1")
		if err != nil || len(o.Tests) != 1 || o.Tests[0].Result != "pass" {
			t.Fatalf("%+v, %v", o.Tests, err)
		}
		if holds := o.Tests[0].Rest != ""; holds == writes {
			t.Errorf("a test writes a new file: %v; the pass holds for the tree: %v", writes, holds)
		}
	}
}
