package testsel

import (
	"bytes"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/module"
)

// over is the tree with one file as an edit left it: the disk stays as it is.
type over struct {
	sio.Files
	p string
	b []byte
}

func (o over) Read(p string) ([]byte, error) {
	if p == o.p {
		return o.b, nil
	}
	return o.Files.Read(p)
}

// inBody gives the text b of a Go file with one more statement in its last function that has a body, or, with none, one more
// declaration. in is the name of that function, "" for none or for a method; false: the file does not parse.
func inBody(b []byte) (text []byte, in string, ok bool) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "a.go", b, parser.SkipObjectResolution)
	if err != nil {
		return nil, "", false
	}
	for _, d := range slices.Backward(f.Decls) {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Body != nil {
			at := fset.Position(fn.Body.Lbrace).Offset + 1
			if fn.Recv == nil {
				in = fn.Name.Name
			}
			return slices.Concat(b[:at], []byte("\n_ = 1\n"), b[at:]), in, true
		}
	}
	return slices.Concat(b, []byte("\nvar zzMore = 1\n")), "", true
}

// more is code of each kind that a declaration can have, for the end of a file.
const more = `
type zzBase[T any] struct{ at T }

func (b *zzBase[T]) ZzGet() T { return b.at }

type zzOuter struct{ zzBase[int] }

func (zzOuter) String() string { return "" }

func zzCall(x interface{ ZzGet() int }) int { return x.ZzGet() + new(zzOuter).ZzGet() }

var _ = zzCall(new(zzOuter))

const (
	zzOne = iota
	zzTwo
)
`

// SE_REAL=1: the choice of tests runs over each Go file of SE itself, with an edit inside a function and with code of each kind at the
// end, as the hook after an edit reads it (Kept.graph), and for some files as se test reads it, with the types. It must break at none, and
// an edit inside a test touches that test: a choice that is empty by mistake looks like nothing to test.
func TestRealTheChoiceReadsEachFileOfSE(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the go of this machine lists the module of SE: SE_REAL=1")
	}
	top, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	home, _ := os.UserHomeDir()
	g := vcs.At(top)
	defer g.Close()
	x := sio.IO{Files: files.Real{Root: top, Rules: files.Rules{Home: filepath.ToSlash(home), Temp: filepath.ToSlash(os.TempDir())}}, Programs: programs.Real{Dir: top}, Clock: clock.Real{}, VCS: g}
	plain, mains, dirs, err := goPackages(x, "se")
	if err != nil {
		t.Fatal(err)
	}
	read, outs, err := readGraph(x, "se", plain, dirs, compiled{})
	if err != nil {
		t.Fatal(err)
	}
	var cs []candidate
	var all []string
	known := map[string]bool{} // the tests
	for _, ip := range slices.Sorted(maps.Keys(plain)) {
		p := plain[ip]
		for _, n := range slices.Concat(p.GoFiles, p.CgoFiles, p.IgnoredGoFiles, p.TestGoFiles, p.XTestGoFiles) {
			all = append(all, path.Join(dirs[ip], n))
		}
		tests, _, reads, err := goTestNames(x, ip, dirs[ip], slices.Concat(p.TestGoFiles, p.XTestGoFiles))
		if err != nil {
			t.Fatal(err)
		}
		for _, t := range tests {
			known[t.id()] = true
		}
		if len(tests) > 0 {
			cs = append(cs, candidate{ip: ip, dir: dirs[ip], deps: goDeps(plain, mains, ip), tests: tests, reads: reads})
		}
	}
	if len(all) < 500 {
		t.Fatalf("%d files: this is not SE", len(all))
	}
	broke, met := 0, 0
	for i, f := range all {
		b, err := x.Files.Read(f)
		if err != nil {
			t.Fatal(err)
		}
		edited, in, ok := inBody(b)
		if !ok {
			t.Errorf("%s does not parse", f)
			continue
		}
		for what, text := range map[string][]byte{"an edit inside a function": edited, "more code": slices.Concat(bytes.TrimSpace(b), []byte("\n"), []byte(more))} {
			y := x
			y.Files = over{x.Files, f, text}
			var r reach
			if err := module.Caught(func() {
				now := read.withNames(y, []string{f}, dirs)
				if i%200 == 0 {
					if now, _, err = readGraph(y, "se", plain, dirs, outs); err != nil {
						t.Fatal(err)
					}
				}
				if r, err = reached(y, selection{base: "HEAD", changed: []string{f}}, now, plain, dirs, cs); err != nil {
					panic(err)
				}
			}); err != nil {
				broke++
				t.Errorf("%s: %s: %v", f, what, err)
			}
			if id := f + "::" + in; what == "an edit inside a function" && known[id] {
				if met++; len(r.tests[id]) == 0 {
					t.Errorf("an edit inside %s does not touch it", id)
				}
			}
		}
		if broke > 20 {
			t.Fatal("and more")
		}
	}
	if met < 100 {
		t.Errorf("only %d edits inside a test: the look finds the tests no more", met)
	}
}

// patient is a clock whose waits never end, so that each choice here has its types.
type patient struct{ clock.Real }

func (patient) After(time.Duration) <-chan time.Time { return nil }

// SE_REAL=1: a row of edits in a copy of SE's own tree, with the real go and git, as the hook gets them one after the other. After each one the
// hook that remembers the edits before finds each test that one with no memory finds. In the row are an import of a package that comes only
// with the next edit, a new method, a new test, a commit and an edit that is taken back.
func TestRealARowOfEditsMissesNoTest(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the go of this machine lists a copy of SE: SE_REAL=1")
	}
	top, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	copied := filepath.Join(t.TempDir(), "se")
	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	git("clone", "-q", top, copied)
	home, _ := os.UserHomeDir()
	g := vcs.At(copied)
	defer g.Close()
	x := indexed(t, sio.IO{Files: files.Real{Root: copied, Rules: files.Rules{Home: filepath.ToSlash(home), Temp: filepath.ToSlash(filepath.Join(copied, "none"))}},
		Programs: programs.Real{Dir: copied}, Clock: patient{}, VCS: g})
	const line, more, own, check = "se/internal/cli/line.go", "se/internal/zzrow/row.go", "se/internal/zzrow/more.go", "se/internal/zzrow/row_test.go"
	was, err := os.ReadFile(filepath.Join(copied, filepath.FromSlash(line)))
	if err != nil {
		t.Fatal(err)
	}
	calls := strings.Replace(string(was), "import (\n", "import (\n\t\"se/internal/zzrow\"\n", 1)
	at := strings.Index(calls, "\nfunc ")
	at += strings.Index(calls[at:], "{\n") + 2
	calls = calls[:at] + "\tzzrow.Row()\n" + calls[at:]
	inside, _, _ := inBody(was)
	kept, met := new(Kept), 0
	for _, e := range []struct {
		what, file, text string
		some             bool // it touches a test
	}{
		{"an edit inside a function", line, string(inside), true},
		{"an import of a package that is not there", line, calls, false},
		{"the package comes", more, "package zzrow\n\nfunc Row() int { return 1 }\n", true},
		{"an edit in it", more, "package zzrow\n\nfunc Row() int { return 2 }\n", true},
		{"a type beside it", own, "package zzrow\n\ntype T struct{}\n", false},
		{"a test", check, "package zzrow\n\nimport (\n\t\"fmt\"\n\t\"testing\"\n)\n\nfunc TestRow(t *testing.T) { _ = fmt.Sprint(T{}, Row()) }\n", true},
		{"a method that fmt calls", own, "package zzrow\n\ntype T struct{}\n\nfunc (T) String() string { return \"\" }\n", true},
		{"an edit of the method", own, "package zzrow\n\ntype T struct{}\n\nfunc (T) String() string { return \"x\" }\n", true},
		{"a commit, and an edit", more, "package zzrow\n\nfunc Row() int { return 3 }\n", true},
		{"the edit is taken back", more, "package zzrow\n\nfunc Row() int { return 2 }\n", false},
		{"the call is taken back", line, string(was), true},
	} {
		if strings.HasPrefix(e.what, "a commit") {
			git("-C", copied, "add", "-A")
			git("-C", copied, "commit", "-q", "-m", "a row")
		}
		full := filepath.Join(copied, filepath.FromSlash(e.file))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(e.text), 0o600); err != nil {
			t.Fatal(err)
		}
		found := func(k *Kept) (ids []string, err error) {
			fs, err := k.pending(x, e.file)
			for _, f := range fs {
				name, _, _ := strings.Cut(f.Cause, " ")
				ids = append(ids, f.Path+"::"+name)
			}
			return ids, err
		}
		want, no := found(new(Kept))
		got, err := found(kept)
		if (err == nil) != (no == nil) || err != nil && !errors.As(err, new(unlisted)) {
			t.Errorf("%s: %v; with no memory: %v", e.what, err, no)
		}
		if e.some && len(want) == 0 {
			t.Errorf("%s touches no test: the row says nothing", e.what)
		}
		met += len(want)
		for _, id := range want {
			if !slices.Contains(got, id) {
				t.Errorf("%s: the hook misses %s (%d found, %d without memory)", e.what, id, len(got), len(want))
				break
			}
		}
	}
	if met == 0 {
		t.Error("no edit touched a test")
	}
}
