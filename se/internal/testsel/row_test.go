package testsel

import (
	"encoding/json"
	"errors"
	"go/parser"
	"go/token"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
)

// exact is a go that lists the packages as the real one does: with their names and all their imports, and with an error when a package of
// the module is imported and not there. slow, when it is not nil, holds each ask for compiled packages until it closes.
type exact struct {
	sio.Programs
	tree    sio.Files
	exports *atomic.Int32
	slow    chan struct{}
}

func (e exact) Run(program string, args []string, in string) (sio.Result, error) {
	if slices.Contains(args, "-export") {
		e.exports.Add(1)
		if e.slow != nil {
			<-e.slow
		}
		return e.Programs.Run(program, args, in)
	}
	r, err := e.Programs.Run(program, args, in)
	if err != nil || args[0] != "list" {
		return r, err
	}
	var out strings.Builder
	var ps []goPackage
	for d := json.NewDecoder(strings.NewReader(r.Stdout)); ; {
		p := goPackage{}
		if d.Decode(&p) != nil {
			break
		}
		ps = append(ps, p)
	}
	for _, p := range ps {
		imports := func(files []string) (is []string) {
			for _, f := range files {
				b, _ := e.tree.Read(path.Join(strings.TrimPrefix(p.Dir, "/r/"), f))
				a, err := parser.ParseFile(token.NewFileSet(), f, b, parser.ImportsOnly)
				if err != nil {
					continue
				}
				if p.Name == "" {
					p.Name = strings.TrimSuffix(a.Name.Name, "_test")
				}
				for _, i := range a.Imports {
					ip, _ := strconv.Unquote(i.Path.Value)
					is = append(is, ip)
				}
			}
			slices.Sort(is)
			return slices.Compact(is)
		}
		p.Imports, p.TestImports, p.XTestImports = imports(p.GoFiles), imports(p.TestGoFiles), imports(p.XTestGoFiles)
		for _, i := range slices.Concat(p.Imports, p.TestImports, p.XTestImports) {
			if strings.HasPrefix(i, "m/") && !slices.ContainsFunc(ps, func(q goPackage) bool { return q.ImportPath == i }) {
				return sio.Result{Exit: 1, Stderr: "a.go:3:8: package " + i + " is not in std"}, nil
			}
		}
		b, _ := json.Marshal(p)
		out.Write(append(b, '\n'))
	}
	r.Stdout = out.String()
	return r, nil
}

// row is a row of edits of one project: found gives the tests that the hook finds after one, by their names.
type row struct {
	t    *testing.T
	x    sio.IO
	kept *Kept
	go_  *exact
	seed func(p, text string)
}

func newRow(t *testing.T, code map[string]string) *row {
	t.Helper()
	x, tree := codeWorld(t, code)
	e := &exact{Programs: x.Programs, tree: x.Files, exports: new(atomic.Int32)}
	x.Programs = e
	return &row{t: t, x: indexed(t, x), kept: new(Kept), go_: e, seed: func(p, text string) { _ = tree.Seed(p, []byte(text)) }}
}

func (r *row) found(k *Kept, p string) string {
	fs, err := k.pending(r.x, p)
	if err != nil {
		return "error: " + err.Error()
	}
	var out []string
	for _, f := range fs {
		name, _, _ := strings.Cut(f.Cause, " ")
		out = append(out, name)
	}
	slices.Sort(out)
	return strings.Join(out, " ")
}

const testOf = "import \"testing\"\n\nfunc Test"

// An import of a package that comes only with the next edit is a normal way to work: go cannot list the module in between. What the hook
// read before that must not answer for the new listing.
func TestAFailedListingEndsWhatTheHookKept(t *testing.T) {
	r := newRow(t, map[string]string{"a/a.go": "package a\n\nfunc F() int { return 1 }\n",
		"a/a_test.go": "package a\n\n" + testOf + "F(t *testing.T) { F() }\n"})
	r.seed("a/a.go", "package a\n\nfunc F() int { return 2 }\n")
	if got := r.found(r.kept, "a/a.go"); got != "TestF" {
		t.Fatalf("the first edit: %q", got)
	}
	r.seed("a/a.go", "package a\n\nimport \"m/b\"\n\nfunc F() int { return b.G() }\n")
	_ = r.found(r.kept, "a/a.go") // go cannot list it
	for _, body := range []string{"1", "2"} {
		r.seed("b/b.go", "package b\n\nfunc G() int { return "+body+" }\n")
		if got := r.found(r.kept, "b/b.go"); got != "TestF" {
			t.Errorf("the package that was missing, %s: %q; want TestF, which calls it through F", body, got)
		}
	}
}

// far is a module whose tests c and d read a file of a: c names its path in its code, d states it.
func far() map[string]string {
	return map[string]string{"a/a.go": "package a\n\nfunc F() int { return 1 }\n", "a/a_test.go": "package a\n\n" + testOf + "A(t *testing.T) { F() }\n",
		"c/c.go": "package c\n", "c/c_test.go": "package c\n\nimport (\n\t\"os\"\n\t\"testing\"\n)\n\nfunc TestC(t *testing.T) { _, _ = os.ReadFile(\"../a/a.go\") }\n",
		"d/d.go": "package d\n", "d/d_test.go": "package d\n\n// se: reads ../a/a.go\n\n" + testOf + "D(t *testing.T) {}\n",
		"e/e.go": "package e\n", "e/e_test.go": "package e\n\n" + testOf + "E(t *testing.T) {}\n"}
}

// Going by the files finds too many tests and never too few: also those that read a changed file of another folder. In the hook while go still
// compiles, and in se test when the types cannot be read.
func TestGoingByTheFilesMissesNoTestThatReadsOne(t *testing.T) {
	const want = "TestA TestC TestD"
	r := newRow(t, far())
	r.seed("a/a.go", "package a\n\nfunc F() int { return 2 }\n")
	if got := r.found(r.kept, "a/a.go"); got != want {
		t.Fatalf("with the types: %q; want %q", got, want)
	}
	r = newRow(t, far())
	r.go_.slow = make(chan struct{})
	defer close(r.go_.slow)
	r.x.Clock = over3{r.x.Clock.(*clock.Fake)}
	r.seed("a/a.go", "package a\n\nfunc F() int { return 2 }\n")
	if got := r.found(r.kept, "a/a.go"); got != want {
		t.Errorf("while go compiles: %q; want %q", got, want)
	}
	x, tree := codeWorld(t, far())
	x.Programs = noTypes{&exact{Programs: x.Programs, tree: x.Files, exports: new(atomic.Int32)}}
	_ = tree.Seed("a/a.go", []byte("package a\n\nfunc F() int { return 2 }\n"))
	if a := Test(x, nil, nil); !strings.HasPrefix(a.Result, "3 selected") || strings.Contains(a.Result, "TestE: pass") {
		t.Errorf("se test with no types: %s; want %q", a.Result, want)
	}
}

// over3 is a clock whose waits are over a moment later.
type over3 struct{ *clock.Fake }

func (over3) After(time.Duration) <-chan time.Time { return clock.Real{}.After(20 * time.Millisecond) }

// A break is told once for the edit that met it. The next edit reads again: its cause can be gone.
func TestABreakThatIsGoneIsNotKept(t *testing.T) {
	r := newRow(t, map[string]string{"a/a.go": "package a\n\nfunc F() int { return 1 }\n",
		"a/a_test.go": "package a\n\n" + testOf + "F(t *testing.T) { F() }\n", "b/b.go": "package b\n"})
	armed := new(atomic.Bool)
	r.x.Files = plantedFiles{r.x.Files, "b/b.go", "planted once", armed}
	r.seed("a/a.go", "package a\n\nfunc F() int { return 2 }\n")
	armed.Store(true)
	if _, err := r.kept.pending(r.x, "a/a.go"); !errors.As(err, new(Broke)) {
		t.Fatalf("the edit that meets the break: %v", err)
	}
	for _, body := range []string{"3", "4"} {
		r.seed("a/a.go", "package a\n\nfunc F() int { return "+body+" }\n")
		if got := r.found(r.kept, "a/a.go"); got != "TestF" {
			t.Errorf("an edit after it: %q; want TestF", got)
		}
	}
}

// One failed ask for the compiled packages does not hold for all later edits.
func TestGoIsAskedAgainAfterItFailed(t *testing.T) {
	r := newRow(t, map[string]string{"a/a.go": "package a\n\nfunc F() int { return 1 }\n\nfunc G() int { return 1 }\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) { F() }\n\nfunc TestG(t *testing.T) { G() }\n"})
	good := r.x.Programs
	r.x.Programs = noTypes{good}
	r.seed("a/a.go", "package a\n\nfunc F() int { return 2 }\n\nfunc G() int { return 1 }\n")
	if got := r.found(r.kept, "a/a.go"); got != "TestF TestG" {
		t.Fatalf("by the files: %q", got)
	}
	r.x.Programs = good
	r.seed("a/a.go", "package a\n\nfunc F() int { return 3 }\n\nfunc G() int { return 1 }\n")
	if got := r.found(r.kept, "a/a.go"); got != "TestF" {
		t.Errorf("go answers again: %q; want TestF alone", got)
	}
}

// While go compiles, new listings start no second ask for the compiled packages: one that hangs costs one goroutine and one go.
func TestOneReadingAtATime(t *testing.T) {
	r := newRow(t, map[string]string{"a/a.go": "package a\n\nfunc F() int { return 1 }\n", "a/a_test.go": "package a\n\n" + testOf + "F(t *testing.T) { F() }\n"})
	slow := make(chan struct{})
	r.go_.slow = slow
	r.x.Clock = over3{r.x.Clock.(*clock.Fake)}
	for _, f := range []string{"b", "c", "d"} {
		r.seed("a/"+f+".go", "package a\n\nfunc "+strings.ToUpper(f)+"x() {}\n")
		_ = r.found(r.kept, "a/"+f+".go")
	}
	if n := r.go_.exports.Load(); n != 1 {
		t.Errorf("%d asks beside each other; want 1", n)
	}
	close(slow)
	r.seed("a/a.go", "package a\n\nfunc F() int { return 2 }\n")
	for stop := time.Now().Add(10 * time.Second); r.found(r.kept, "a/a.go") != "TestF"; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(stop) {
			t.Fatal("the reading of the last listing never comes")
		}
	}
}

// A test that names a file of another folder only since the last edit reads it from then on.
func TestAnEditedTestReadsWhatItNames(t *testing.T) {
	code := far()
	c := code["c/c_test.go"]
	code["c/c_test.go"] = strings.ReplaceAll(c, "../a/a.go", "x.txt")
	r := newRow(t, code)
	_ = r.found(r.kept, "a/a.go")
	r.seed("c/c_test.go", c)
	_ = r.found(r.kept, "c/c_test.go")
	r.seed("a/a.go", "package a\n\nfunc F() int { return 2 }\n")
	if got := r.found(r.kept, "a/a.go"); got != "TestA TestC TestD" {
		t.Errorf("%q; want TestC too", got)
	}
}

// A git that does not answer for the old text is no file without one: then nobody knows what changed in the file, and each test that is
// built from it counts.
func TestAGitThatDoesNotAnswerHidesNoTest(t *testing.T) {
	code := map[string]string{"a/a.go": "package a\n\nconst C = 1\n", "a/a_test.go": "package a\n\n" + testOf + "C(t *testing.T) { _ = C }\n"}
	r := newRow(t, code)
	r.x.VCS = deaf{r.x.VCS}
	r.seed("a/a.go", "package a\n\nconst C = 2\n")
	if got := r.found(r.kept, "a/a.go"); got != "TestC" {
		t.Errorf("after an edit: %q; want TestC", got)
	}
	x, tree := codeWorld(t, code)
	x.VCS = deaf{x.VCS}
	_ = tree.Seed("a/a.go", []byte("package a\n\nconst C = 2\n"))
	if a := Test(x, nil, nil); !strings.HasPrefix(a.Result, "1 selected") {
		t.Errorf("se test: %+v; want TestC", a)
	}
}

// deaf is a git that does not answer for the text of a file.
type deaf struct{ sio.VersionControl }

func (deaf) Show(string, string) ([]byte, error) { return nil, errors.New("git gave no answer") }

// A source file that cannot be read now, as with too many open files, leaves a hole in what uses what: the choice goes by the files.
func TestASourceThatCannotBeReadHidesNoTest(t *testing.T) {
	r := newRow(t, map[string]string{"a/a.go": "package a\n\nimport \"m/b\"\n\nfunc F() int { return b.G() }\n",
		"a/a_test.go": "package a\n\n" + testOf + "F(t *testing.T) { F() }\n",
		"b/b.go":      "package b\n\nimport \"m/c\"\n\nfunc G() int { return c.H() }\n", "c/c.go": "package c\n\nfunc H() int { return 1 }\n"})
	good := r.x.Files
	r.x.Files = shut{good, "b/b.go", new(atomic.Bool), false}
	r.seed("c/c.go", "package c\n\nfunc H() int { return 2 }\n")
	if got := r.found(r.kept, "c/c.go"); got != "TestF" {
		t.Errorf("%q; want TestF", got)
	}
	r.x.Files = shut{good, "b/b.go", new(atomic.Bool), true}
	if _, line := r.kept.AfterChange(r.x, "", "c/c.go"); !strings.Contains(line, "cannot say which tests") || !strings.Contains(line, "too many open files") {
		t.Errorf("a file that stays shut: %q; want a warning with the cause", line)
	}
	r.x.Files = good
	r.seed("c/c.go", "package c\n\nfunc H() int { return 3 }\n")
	if got := r.found(r.kept, "c/c.go"); got != "TestF" {
		t.Errorf("once it can be read: %q; want TestF", got)
	}
}

// shut is a disk where one file cannot be read, once or each time.
type shut struct {
	sio.Files
	p    string
	met  *atomic.Bool
	each bool
}

func (s shut) Read(p string) ([]byte, error) {
	if p == s.p && (!s.met.Swap(true) || s.each) {
		return nil, errors.New("too many open files")
	}
	return s.Files.Read(p)
}

// A method that came since the reading can make its type fit an interface: it counts for each test that reaches the type.
func TestANewMethodCountsForItsType(t *testing.T) {
	const a = "package a\n\ntype T struct{}\n\nfunc G() int { return 1 }\n" // the call stands in a file that no edit reads again
	r := newRow(t, map[string]string{"a/a.go": a, "a/do.go": "package a\n\ntype I interface{ M() }\n\nfunc Do(x any) {\n\tif i, ok := x.(I); ok {\n\t\ti.M()\n\t}\n}\n",
		"a/a_test.go": "package a\n\n" + testOf + "F(t *testing.T) { Do(T{}) }\n\nfunc TestG(t *testing.T) {}\n"})
	r.seed("a/a.go", strings.Replace(a, "return 1", "return 2", 1))
	_ = r.found(r.kept, "a/a.go")
	for _, body := range []string{"", " _ = 1 "} {
		r.seed("a/a.go", a+"\nfunc (T) M() {"+body+"}\n")
		if got := r.found(r.kept, "a/a.go"); got != "TestF" {
			t.Errorf("M with {%s}: %q; want TestF", body, got)
		}
	}
}

// Without an index the edit waits no longer for go than with one.
func TestAnEditWithNoIndexDoesNotWaitForASlowReading(t *testing.T) {
	r := newRow(t, map[string]string{"a/a.go": "package a\n\nfunc F() int { return 1 }\n", "a/a_test.go": "package a\n\n" + testOf + "F(t *testing.T) { F() }\n"})
	slow := make(chan struct{})
	defer close(slow)
	r.go_.slow, r.x.Hub, r.x.Clock = slow, nil, over3{r.x.Clock.(*clock.Fake)}
	r.seed("a/a.go", "package a\n\nfunc F() int { return 2 }\n")
	got := make(chan string, 1)
	go func() { got <- r.found(r.kept, "a/a.go") }()
	select {
	case s := <-got:
		if s != "TestF" {
			t.Errorf("%q; want TestF, by the files", s)
		}
	case <-time.After(10 * time.Second): // hang safety
		t.Fatal("the edit waits for go")
	}
}

// A test that is named by its file runs when the choice breaks, also with a folder named beside it. The break is told for the folder.
func TestANamedFileRunsBesideAFolderWhenTheChoiceBreaks(t *testing.T) {
	for where, x := range brokenWorlds(t) {
		a := Test(x, []string{"a/a_test.go", "b"}, nil)
		if a.Exit != exitFailed || !strings.Contains(a.Result, "TestF: pass") || len(a.Warnings) == 0 || !strings.Contains(a.Warnings[0].Cause, "planted in "+where) {
			t.Errorf("%s: exit %d, %+v; want TestF run, and the break told", where, a.Exit, a)
		}
	}
}

// same runs the edits one after the other: after each one the hook that remembers finds the tests that one with no memory finds. The last one
// touches want.
func (r *row) same(want string, edits ...[2]string) {
	r.t.Helper()
	got, fresh := "", ""
	for i, e := range edits {
		if e[1] == "" {
			r.x.Files.(*files.Fake).Delete(e[0])
		} else {
			r.seed(e[0], e[1])
		}
		if got, fresh = r.found(r.kept, e[0]), r.found(new(Kept), e[0]); got != fresh {
			r.t.Errorf("edit %d, of %s: %q; with no memory %q", i+1, e[0], got, fresh)
		}
	}
	if got != want {
		r.t.Errorf("the last edit: %q; want %q", got, want)
	}
}

// Ordinary rows of edits, in which what the hook read first is no longer what the code says: code that is broken for a moment, a signature or
// a type that changes, a name that hides another one, and code that came since.
func TestTheHookThatRemembersFindsTheSame(t *testing.T) {
	const testF = "package a\n\n" + testOf + "F(t *testing.T) { F() }\n"
	b := func(s string) string { return "package b\n\n" + s }
	useB := func(s string) string { return "package a\n\nimport \"m/b\"\n\n" + s }
	for name, c := range map[string]struct {
		code  map[string]string
		edits [][2]string
		want  string
	}{
		"broken, and repaired": {map[string]string{"a/a.go": "package a\n\nfunc F() int { return 1 }\n", "a/a_test.go": testF},
			[][2]string{{"a/a.go", "package a\n\nfunc F() int { return 2 \n"}, {"a/a.go", "package a\n\nfunc F() int { return 2 }\n"}, {"a/a.go", "package a\n\nfunc F() int { return 3 }\n"}}, "TestF"},
		"another name for one edit": {map[string]string{"a/a.go": "package a\n\nfunc F() int { return 1 }\n", "a/a_test.go": testF},
			[][2]string{{"a/a.go", "package a\n\nfunc F2() int { return 1 }\n"}, {"a/a.go", "package a\n\nfunc F() int { return 2 }\n"}, {"a/a.go", "package a\n\nfunc F() int { return 3 }\n"}}, "TestF"},
		"a type that is missing for one edit": {map[string]string{"b/b.go": b("type T struct{}\n\nfunc New() T { return T{} }\n\nfunc (T) Do() int { return 1 }\n"), "a/a.go": useB("func F() { b.New().Do() }\n"), "a/a_test.go": testF},
			[][2]string{{"b/b.go", b("func New() T { return T{} }\n")}, {"b/b.go", b("type T struct{}\n\nfunc New() T { return T{} }\n\nfunc (T) Do() int { return 2 }\n")}, {"b/b.go", b("type T struct{}\n\nfunc New() T { return T{} }\n\nfunc (T) Do() int { return 3 }\n")}}, "TestF"},
		"another result type": {map[string]string{"b/b.go": b("func New() *T { return nil }\n"), "b/d.go": b("type T struct{}\n\ntype U struct{}\n\nfunc (*T) Do() int { return 1 }\n\nfunc (*U) Do() int { return 1 }\n"), "a/a.go": useB("func F() { b.New().Do() }\n"), "a/a_test.go": testF},
			[][2]string{{"b/b.go", b("func New() *T { return new(T) }\n")}, {"b/b.go", b("func New() *U { return nil }\n")}, {"b/d.go", b("type T struct{}\n\ntype U struct{}\n\nfunc (*T) Do() int { return 1 }\n\nfunc (*U) Do() int { return 2 }\n")}}, "TestF"},
		"a signature that fits an interface now": {map[string]string{"b/b.go": b("type T struct{}\n\nfunc (T) M(int) {}\n\nfunc G() int { return 1 }\n"), "a/a.go": useB("type I interface{ M() }\n\nfunc F() {\n\tif i, ok := any(b.T{}).(I); ok {\n\t\ti.M()\n\t}\n}\n"), "a/a_test.go": testF},
			[][2]string{{"b/b.go", b("type T struct{}\n\nfunc (T) M(int) {}\n\nfunc G() int { return 2 }\n")}, {"b/b.go", b("type T struct{}\n\nfunc (T) M() {}\n\nfunc G() int { return 2 }\n")}, {"b/b.go", b("type T struct{}\n\nfunc (T) M() { _ = 1 }\n\nfunc G() int { return 2 }\n")}}, "TestF"},
		"a variable with the name of an import": {map[string]string{"b/b.go": b("type T struct{}\n\nfunc New() T { return T{} }\n\nfunc (T) Do() int { return 1 }\n"), "a/a.go": useB("func F() int { b.New(); return 1 }\n"), "a/a_test.go": testF},
			[][2]string{{"a/a.go", useB("func F() int { b.New(); return 2 }\n")}, {"a/a.go", useB("func F() int { b := b.New(); return b.Do() }\n")}, {"b/b.go", b("type T struct{}\n\nfunc New() T { return T{} }\n\nfunc (T) Do() int { return 2 }\n")}}, "TestF"},
		"a package with another name than its folder": {map[string]string{"b/b.go": "package other\n\nfunc G() int { return 1 }\n\nfunc H() int { return 1 }\n", "a/a.go": useB("func F() int { return other.H() }\n"), "a/a_test.go": testF},
			[][2]string{{"a/a.go", useB("func F() int { return other.H() + 1 }\n")}, {"a/a.go", useB("func F() int { return other.G() }\n")}, {"b/b.go", "package other\n\nfunc G() int { return 2 }\n\nfunc H() int { return 1 }\n"}}, "TestF"},
		"an import with a dot": {map[string]string{"b/b.go": b("func G() int { return 1 }\n\nfunc H() int { return 1 }\n"), "a/a.go": "package a\n\nimport . \"m/b\"\n\nfunc F() int { return H() }\n", "a/a_test.go": testF},
			[][2]string{{"a/a.go", "package a\n\nimport . \"m/b\"\n\nfunc F() int { return H() + 1 }\n"}, {"a/a.go", "package a\n\nimport . \"m/b\"\n\nfunc F() int { return G() }\n"}, {"b/b.go", b("func G() int { return 2 }\n\nfunc H() int { return 1 }\n")}}, "TestF"},
		"a new test over a whole table": {map[string]string{"a/a.go": "// Code generated by x. DO NOT EDIT.\n\npackage a\n\nvar Table = []string{\"a\", \"b\"}\n", "a/a_test.go": "package a\n\n" + testOf + "A(t *testing.T) { _ = 1 }\n"},
			[][2]string{{"a/a_test.go", "package a\n\n" + testOf + "A(t *testing.T) { _ = 2 }\n"}, {"a/a_test.go", "package a\n\n" + testOf + "A(t *testing.T) { _ = 2 }\n\nfunc TestAll(t *testing.T) {\n\tfor range Table {\n\t}\n}\n"},
				{"a/a.go", "// Code generated by x. DO NOT EDIT.\n\npackage a\n\nvar Table = []string{\"a\", \"b\", \"c\"}\n"}}, "TestAll"},
		"a new constant": {map[string]string{"a/a.go": "package a\n\ntype K int\n\nconst (\n\tA K = iota\n\tB\n)\n", "a/s.go": "package a\n\nfunc F() {\n\tswitch K(1) {\n\tcase A, B:\n\t}\n}\n\nfunc G() int { return 1 }\n", "a/a_test.go": testF},
			[][2]string{{"a/s.go", "package a\n\nfunc F() {\n\tswitch K(1) {\n\tcase A, B:\n\t}\n}\n\nfunc G() int { return 2 }\n"}, {"a/a.go", "package a\n\ntype K int\n\nconst (\n\tA K = iota\n\tB\n\tC\n)\n"}}, "TestF"},
		"another value of a constant": {map[string]string{"b/b.go": b("const Size = 16\n"), "h/h.go": "package h\n\nimport \"m/b\"\n\ntype Hasher interface{ Sum() [b.Size]byte }\n\nfunc Use(x any) {\n\tif h, ok := x.(Hasher); ok {\n\t\th.Sum()\n\t}\n}\n",
			"s/s.go": "package s\n\ntype S struct{}\n\nfunc (S) Sum() [32]byte { return [32]byte{1} }\n", "a/a.go": "package a\n\nimport \"m/h\"\nimport \"m/s\"\n\nfunc F() { h.Use(s.S{}) }\n", "a/a_test.go": testF},
			[][2]string{{"s/s.go", "package s\n\ntype S struct{}\n\nfunc (S) Sum() [32]byte { return [32]byte{2} }\n"}, {"b/b.go", b("const Size = 32\n")}, {"s/s.go", "package s\n\ntype S struct{}\n\nfunc (S) Sum() [32]byte { return [32]byte{3} }\n"}}, "TestF"},
		"a new function, and its use elsewhere": {map[string]string{"b/b.go": b("func H() int { return 1 }\n"), "a/a.go": useB("func F() int { return b.H() }\n"), "a/a_test.go": testF},
			[][2]string{{"b/b.go", b("func H() int { return 2 }\n")}, {"b/b.go", b("func H() int { return 2 }\n\nfunc N() int { return 1 }\n")}, {"a/a.go", useB("func F() int { return b.N() }\n")}, {"b/b.go", b("func H() int { return 2 }\n\nfunc N() int { return 2 }\n")}}, "TestF"},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRow(t, c.code)
			r.t = t
			r.same(c.want, c.edits...)
		})
	}
}

// go says more than that the tree is in the middle of an edit: then the check of an edit says it. And one module that go cannot list hides no
// test of another one.
func TestAListThatFailsIsTold(t *testing.T) {
	r := newRow(t, map[string]string{"a/a.go": "package a\n\nfunc F() int { return 1 }\n", "a/a_test.go": "package a\n\n" + testOf + "F(t *testing.T) { F() }\n",
		"0other/go.mod": "module other\n\ngo 1.24\n"})
	r.x.Programs = other{r.x.Programs}
	r.seed("a/a.go", "package a\n\nfunc F() int { return 2 }\n")
	found, line := r.kept.AfterChange(r.x, "", "a/a.go")
	if len(found) != 1 || !strings.Contains(line, "updates to go.mod needed") || !strings.Contains(line, "remedy: ") {
		t.Errorf("%v, %q; want TestF, and the module that go cannot list", found, line)
	}
	r.x.Programs = crashed{r.x.Programs}
	if _, line := new(Kept).AfterChange(r.x, "", "a/a.go"); !strings.Contains(line, "cannot allocate memory") {
		t.Errorf("a go that crashes: %q; want its words", line)
	}
	r = newRow(t, map[string]string{"a/a.go": "package a\n"})
	r.x.VCS = nolist{r.x.VCS}
	if _, line := new(Kept).AfterChange(r.x, "", "a/a.go"); !strings.Contains(line, "git gave no list") {
		t.Errorf("a git that lists no file: %q; want the cause", line)
	}
}

// other is a go that cannot list the module 0other.
type other struct{ sio.Programs }

func (o other) Run(program string, args []string, in string) (sio.Result, error) {
	if slices.Contains(args, "0other") {
		return sio.Result{Exit: 1, Stderr: "go: updates to go.mod needed"}, nil
	}
	return o.Programs.Run(program, args, in)
}

// crashed is a go that ends with a fault of its own: the places in its trace are none of the project.
type crashed struct{ sio.Programs }

func (crashed) Run(string, []string, string) (sio.Result, error) {
	return sio.Result{Exit: 2, Stderr: "fatal error: runtime: cannot allocate memory\n\nmain.main()\n\t/usr/local/go/src/cmd/go/main.go:102 +0x1d"}, nil
}

// nolist is a git that does not list the files.
type nolist struct{ sio.VersionControl }

func (nolist) Files(string) ([]string, error) { return nil, errors.New("git gave no list") }

// The file of a compiled package that cannot be read now, as with too many open files, says nothing of its types: the next edit reads it.
func TestACompiledPackageThatCannotBeReadIsReadAgain(t *testing.T) {
	r := newRow(t, map[string]string{"a/a.go": "package a\n\nfunc F() int { return 1 }\n", "a/a_test.go": "package a\n\n" + testOf + "F(t *testing.T) { F() }\n"})
	r.seed("compiled/testing", "no real form")
	r.x.Programs = placed{r.x.Programs}
	n := new(atomic.Int32)
	r.x.Files = dear{r.x.Files, n}
	for i, body := range []string{"2", "3"} {
		r.seed("a/a.go", "package a\n\nfunc F() int { return "+body+" }\n")
		if got := r.found(r.kept, "a/a.go"); got != "TestF" || int(n.Load()) != i+1 {
			t.Errorf("edit %d: %q, %d reads of the compiled package; want TestF and %d", i+1, got, n.Load(), i+1)
		}
	}
}

// placed is a go that has compiled the package testing.
type placed struct{ sio.Programs }

func (p placed) Run(program string, args []string, in string) (sio.Result, error) {
	if slices.Contains(args, "-export") {
		return sio.Result{Stdout: `{"ImportPath":"testing","Export":"compiled/testing"}`}, nil
	}
	return p.Programs.Run(program, args, in)
}

// dear is a disk that cannot read the compiled package testing now; n counts the reads of it.
type dear struct {
	sio.Files
	n *atomic.Int32
}

func (d dear) Read(p string) ([]byte, error) {
	if p == "compiled/testing" {
		d.n.Add(1)
		return nil, errors.New("too many open files")
	}
	return d.Files.Read(p)
}

// A test file that is not finished says nothing in the background: the edit that ends it comes next. A go.mod that go refuses does.
func TestTheBackgroundIsSilentInTheMiddleOfAnEdit(t *testing.T) {
	code := map[string]string{"a/a.go": "package a\n", "a/a_test.go": "package a\n\n" + testOf + "F(t *testing.T) {}\n"}
	x, tree := codeWorld(t, code)
	_ = tree.Seed("a/a_test.go", []byte("package a\n\n"+testOf+"F(t *testing.T) {\n"))
	if ids, err := NewBackground(x).open([]string{"a/a_test.go"}); len(ids) != 0 || err != nil {
		t.Errorf("an unfinished test file: %q, %v; want nothing", ids, err)
	}
	r := newRow(t, map[string]string{"a/a.go": "package a\n", "0other/go.mod": "module other\n\ngo 1.24\n"})
	r.x.Programs = other{r.x.Programs}
	if _, err := NewBackground(r.x).open([]string{"a/a.go"}); err == nil {
		t.Error("a go.mod that go refuses: no word")
	}
}

// An edit with no index meets a reading that began before it: that one knows nothing of a file that came since, so the edit goes by the files.
func TestAnOlderReadingAnswersForNoLaterFile(t *testing.T) {
	r := newRow(t, map[string]string{"a/a.go": "package a\n\ntype T struct{}\n\nfunc Do(x any) {\n\tif i, ok := x.(interface{ M() }); ok {\n\t\ti.M()\n\t}\n}\n",
		"a/a_test.go": "package a\n\n" + testOf + "F(t *testing.T) { Do(T{}) }\n"})
	slow := make(chan struct{})
	good := r.x.Clock
	r.go_.slow, r.x.Hub, r.x.Clock = slow, nil, over3{good.(*clock.Fake)}
	_ = r.found(r.kept, "a/a.go") // the reading goes on
	r.kept.mu.Lock()
	begun := r.kept.now["."]
	r.kept.mu.Unlock()
	if begun == nil {
		t.Fatal("no reading goes on")
	}
	r.seed("a/m.go", "package a\n\nfunc (T) M() {}\n")
	r.x.Clock = ends{good, sync.OnceFunc(func() { close(slow) })}
	if got := r.found(r.kept, "a/m.go"); got != "TestF" {
		t.Errorf("%q; want TestF", got)
	}
}

// ends is a clock with which a wait lets the reading end, and is never over itself.
type ends struct {
	sio.Clock
	let func()
}

func (e ends) After(time.Duration) <-chan time.Time {
	e.let()
	return nil
}

// A git that lists no file says nothing of Go: nobody knows which tests there are, also in a project with no Go. The answer names git and what
// to do, and no language is blamed.
func TestAGitThatListsNoFileIsNamedInAnyProject(t *testing.T) {
	x, tree := codeWorld(t, map[string]string{"docs/a.md": "a\n"})
	if err := tree.Remove("go.mod", "test"); err != nil {
		tree.Delete("go.mod")
	}
	_ = tree.Seed("docs/a.md", []byte("b\n"))
	x.VCS = nolist{x.VCS}
	o, err := Select(x, "HEAD", []string{"docs/a.md"}, "tree")
	if err == nil || !strings.Contains(err.Error(), "git gave no list") || len(o.Stopped) > 0 {
		t.Errorf("a push: %v, stopped by %q; want the words of git", err, o.Stopped)
	}
	a := Test(x, nil, nil)
	if a.Kind != cli.Critical || !strings.Contains(a.Note.Cause, "git gave no list") || strings.Contains(a.Note.Cause, "go ") || a.Note.Remedy == "" {
		t.Errorf("se test: %+v; want the words of git and a remedy", a)
	}
}
