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
	"sync"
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
	read, outs, err := readModel(x, "se", plain, dirs, compiled{})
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
	if n := faultsOf(read); n > 0 {
		t.Errorf("the types find %d errors in the code of SE: an edit can then need all of it again", n)
	}
	var order []int
	for i := range all {
		order = append(order, i)
	}
	var mu sync.Mutex
	broke, met, again := 0, 0, 0
	look := func(own *model, i int) {
		f := all[i]
		b, err := x.Files.Read(f)
		if err != nil {
			t.Error(err)
			return
		}
		edited, in, ok := inBody(b)
		if !ok {
			t.Errorf("%s does not parse", f)
			return
		}
		for what, text := range map[string][]byte{"an edit inside a function": edited, "more code": slices.Concat(bytes.TrimSpace(b), []byte("\n"), []byte(more))} {
			y := x
			y.Files = over{x.Files, f, text}
			touched := func(g *graph) []string {
				r, err := reached(y, selection{base: "HEAD", changed: []string{f}}, g, plain, dirs, cs)
				if err != nil {
					panic(err)
				}
				return slices.Sorted(maps.Keys(r.tests))
			}
			var got []string
			err := module.Caught(func() {
				now, no := (&model{c: own.c, table: own.table, parts: own.parts, g: own.g}).now(y, []string{f}, plain, dirs)
				if no != nil && !errors.Is(no, errAgain) {
					panic(no)
				}
				if no == nil {
					got = touched(now)
				}
				if no == nil && i%100 != 0 {
					return
				}
				r, _, err := readModel(y, "se", plain, dirs, outs)
				if err != nil {
					panic(err)
				}
				whole := touched(r.g)
				if no == nil && !slices.Equal(got, whole) {
					t.Errorf("%s: %s: the package read alone touches %d tests, all of SE read %d", f, what, len(got), len(whole))
				}
				got = whole
				if no != nil {
					mu.Lock()
					again++
					mu.Unlock()
				}
			})
			mu.Lock()
			if err != nil {
				if broke++; broke <= 20 {
					t.Errorf("%s: %s: %v", f, what, err)
				}
			}
			if id := f + "::" + in; what == "an edit inside a function" && known[id] {
				if met++; !slices.Contains(got, id) {
					t.Errorf("an edit inside %s does not touch it", id)
				}
			}
			mu.Unlock()
		}
	}
	if err := atOnce(order, func() func(int) {
		c := *read.c
		c.done = maps.Clone(c.done) // each at once has its own
		own := &model{c: &c, table: read.table, parts: read.parts, g: read.g}
		return func(i int) { look(own, i) }
	}); err != nil {
		t.Error(err)
	}
	if again > 20 {
		t.Errorf("%d edits had all of SE read again; one package is enough for them", again)
	}
	if met < 100 {
		t.Errorf("only %d edits inside a test: the look finds the tests no more", met)
	}
}

// faultsOf gives the number of errors in the code that r holds.
func faultsOf(r *model) (n int) {
	for _, p := range r.parts {
		n += p.faults
	}
	return n
}

// patient is a clock whose waits never end, so that each choice here has its types.
type patient struct{ clock.Real }

func (patient) After(time.Duration) <-chan time.Time { return nil }

// SE_REAL=1: a row of edits in a copy of SE's own tree, with the real go and git, as the hook gets them one after the other. After each one the
// hook that remembers the edits before finds the tests that one with no memory finds, and says how long it took. In the row are code that
// is broken for one edit, a signature that changes, an import of a package that comes only with the next edit, a new method, a new test, a commit and an edit that is taken back.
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
	first := string(inside)
	plus := func(s, more string) string { return s + "\n" + more + "\n" }
	at = strings.Index(first, "\nfunc ") + len("\nfunc ")
	renamed := first[:at] + "Zz" + first[at:]
	end := at + strings.Index(first[at:], ")")
	signed := first[:end] + ", _ ...int" + first[end:] // no caller has to give it
	const other, in = "se/internal/testsel/testsel.go", "func languages() map[string]string {\n"
	user, err := os.ReadFile(filepath.Join(copied, filepath.FromSlash(other)))
	if err != nil || !strings.Contains(string(user), in) {
		t.Fatalf("no function for the call: %v", err)
	}
	using := strings.Replace(string(user), in, in+"\tcli.ZzNew()\n", 1)
	kept, met := new(Kept), 0
	for _, e := range []struct {
		what, file, text string
		some             bool // it touches a test
	}{
		{"an edit inside a function", line, string(inside), true},
		{"code that does not parse", line, string(inside) + "\nfunc zz( {\n", true},
		{"the repair", line, string(inside), true},
		{"an edit after it", line, strings.Replace(string(inside), "_ = 1", "_ = 2", 1), true},
		{"a function with another name", line, renamed, true},
		{"its own name again", line, string(inside), true},
		{"another signature", line, signed, true},
		{"an edit after that", line, strings.Replace(signed, "_ = 1", "_ = 2", 1), true},
		{"new code beside it", line, plus(first, "func ZzNew() int { return 1 }"), true},
		{"a call of it in another package", other, using, true},
		{"an edit of the new code", line, plus(first, "func ZzNew() int { return 2 }"), true},
		{"a type beside it, which only the package uses", line, plus(first, "func ZzNew() int { return zzType{}.zz() }\n\ntype zzType struct{}\n\nfunc (zzType) zz() int { return 2 }"), true},
		{"the type is gone, and the new code is used", line, plus(first, "func ZzNew() int { return 3 }"), true},
		{"the other package is taken back", other, string(user), false},
		{"the new code is taken back", line, first, true},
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
		start := time.Now()
		got, err := found(kept)
		t.Logf("%s: %d ms, %d tests", e.what, time.Since(start).Milliseconds(), len(got))
		if (err == nil) != (no == nil) || err != nil && !errors.As(err, new(unlisted)) {
			t.Errorf("%s: %v; with no memory: %v", e.what, err, no)
		}
		if e.some && len(want) == 0 {
			t.Errorf("%s touches no test: the row says nothing", e.what)
		}
		met += len(want)
		if len(got) > len(want) {
			t.Errorf("%s: the hook finds %d tests, %d without memory", e.what, len(got), len(want))
		}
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
