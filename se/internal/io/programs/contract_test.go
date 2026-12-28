package programs

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/testsel"
)

// rig is one programs module and the ways a test prepares it. For the real module, teach checks that the
// program answers as taught (the fake must follow the world), and missing skips when the program is installed.
type rig struct {
	p       sio.Programs
	teach   func(line string, r sio.Result)
	missing func(name string)
}

// The contract suite of C38, run against the fake always and against the real module when SE_REAL=1.
func suite(t *testing.T, make func(t *testing.T) rig) {
	t.Run("run gives exit and output", func(t *testing.T) {
		r := make(t)
		r.teach("go env GOOS", sio.Result{Exit: 0, Stdout: "linux\n"})
		res, err := r.p.Run("go", []string{"env", "GOOS"}, "")
		if err != nil || res.Exit != 0 || strings.TrimSpace(res.Stdout) == "" {
			t.Fatalf("%+v %v", res, err)
		}
	})
	t.Run("a failing program is an exit code, not an error", func(t *testing.T) {
		r := make(t)
		r.teach("go nosuchcommand", sio.Result{Exit: 2, Stderr: "go nosuchcommand: unknown command\n"})
		res, err := r.p.Run("go", []string{"nosuchcommand"}, "")
		if err != nil || res.Exit == 0 || !strings.Contains(res.Stderr, "unknown command") {
			t.Fatalf("%+v %v", res, err)
		}
	})
	t.Run("an interactive run hands over the terminal", func(t *testing.T) { // C38 use 6 (CR-13 #845)
		r := make(t)
		r.teach("go env GOOS", sio.Result{Exit: 0, Stdout: "linux\n"})
		r.teach("go nosuchcommand", sio.Result{Exit: 2, Stderr: "go nosuchcommand: unknown command\n"})
		var out, errs strings.Builder
		exit, err := r.p.Interactive("go", []string{"env", "GOOS"}, strings.NewReader(""), &out, &errs)
		if err != nil || exit != 0 || strings.TrimSpace(out.String()) == "" {
			t.Fatalf("exit %d, %v, stdout %q", exit, err, out.String())
		}
		out.Reset()
		exit, err = r.p.Interactive("go", []string{"nosuchcommand"}, strings.NewReader(""), &out, &errs)
		if err != nil || exit == 0 || !strings.Contains(errs.String(), "unknown command") {
			t.Fatalf("the program's exit code, not an error: exit %d, %v, stderr %q", exit, err, errs.String())
		}
		var ref *sio.Refused
		if _, err := r.p.Interactive("bash", nil, strings.NewReader(""), &out, &errs); !errors.As(err, &ref) {
			t.Fatalf("a program not on the list: %v", err)
		}
	})
	t.Run("a program not on the list is refused", func(t *testing.T) {
		r := make(t)
		var ref *sio.Refused
		if _, err := r.p.Run("bash", []string{"-c", "true"}, ""); !errors.As(err, &ref) {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("a missing program says how to repair", func(t *testing.T) {
		r := make(t)
		r.missing("contextgit")
		_, err := r.p.Run("contextgit", []string{"--version"}, "")
		if err == nil || err.Error() != "contextgit is not installed; remedy: RUNME setup repair" {
			t.Fatalf("got %v", err)
		}
	})
}

func TestFake(t *testing.T) {
	suite(t, func(t *testing.T) rig {
		f := NewFake()
		return rig{f, f.Teach, f.Missing}
	})
}

func TestReal(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	suite(t, func(t *testing.T) rig {
		return rig{Real{}, func(string, sio.Result) {}, func(name string) {
			if _, err := exec.LookPath(name); err == nil {
				t.Skipf("%s is installed here", name)
			}
		}}
	})
}

// The fake records an interactive run, and a taught program sees the stdin "<terminal>": a case can tell that the
// terminal was handed over (CR-13 #845).
func TestFakeInteractive(t *testing.T) {
	f := NewFake()
	var seen string
	f.TeachProgram("claude", func(_ []string, stdin string) sio.Result {
		seen = stdin
		return sio.Result{Exit: 7, Stdout: "hello\n"}
	})
	var out strings.Builder
	exit, err := f.Interactive("claude", []string{"--agent", "se"}, strings.NewReader("typed"), &out, &out)
	if err != nil || exit != 7 || out.String() != "hello\n" || seen != Terminal {
		t.Fatalf("exit %d, %v, out %q, stdin %q", exit, err, out.String(), seen)
	}
	if len(f.Interactives) != 1 || f.Interactives[0] != "claude --agent se" {
		t.Fatalf("recorded: %q", f.Interactives)
	}
}

// The real module hands over stdin too: the program reads what the person types.
func TestRealInteractiveStdin(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	var out strings.Builder
	exit, err := Real{}.Interactive("sh", []string{"-c", "read x; echo got $x; exit 3"}, strings.NewReader("hi\n"), &out, &out)
	if err != nil || exit != 3 || out.String() != "got hi\n" {
		t.Fatalf("exit %d, %v, out %q", exit, err, out.String())
	}
}

func TestFakeNotTaught(t *testing.T) {
	_, err := NewFake().Run("go", []string{"build"}, "")
	if err == nil || err.Error() != "not taught: go build" || !errors.Is(err, sio.ErrNotImplemented) {
		t.Fatalf("got %v", err)
	}
}

// C38 use 3: one adapter per program: apm, contextgit, pytest (testmon), go, jest, and the harness
// programs claude and copilot (E5, E9; CR-13 #415), and obs-document and obs-html for the pages (PG1.1). The system package manager is the OS door's (C44). Vale and
// lefthook are gone (CR-13 #828, #829).
func TestAdapters(t *testing.T) {
	l := List()
	for _, p := range []string{"vale", "lefthook"} {
		if slices.Contains(l, p) {
			t.Fatalf("%s is on the list: %v", p, l)
		}
	}
	if slices.Contains(l, "apt") || slices.Contains(l, "winget") {
		t.Skipf("not implemented: the package manager moves to the OS door (C44, a stand-in): %v", l)
	}
	want := []string{"apm", "claude", "contextgit", "copilot", "go", "jest", "node", "npm", "obs-document", "obs-html", "pytest", "uv"}
	got := slices.Clone(l)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("%v; want %v", got, want)
	}
}

// C38 use 3: each program starts through the OS door (C44): the programs module does not start a process itself.
func TestStartsThroughTheOSDoor(t *testing.T) {
	for _, name := range []string{"programs.go"} {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(b), `"os/exec"`) {
			t.Skipf("not implemented: %s starts programs with os/exec; the OS door (C44) is a stand-in", name)
		}
	}
}

// C9: a sealed run reaches no git; the program itself still runs.
func TestRealSealed(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	res, err := Real{}.Sealed("go", []string{"env", "GOOS"}, "")
	if err != nil || res.Exit != 0 || strings.TrimSpace(res.Stdout) == "" {
		t.Fatalf("go: %+v %v", res, err)
	}
	dir := t.TempDir()
	_ = os.WriteFile(dir+"/go.mod", []byte("module m\n\ngo 1.22\n"), 0o644)
	_ = os.WriteFile(dir+"/m_test.go", []byte("package m\n\nimport (\n\t\"os/exec\"\n\t\"testing\"\n)\n\n"+
		"func TestGit(t *testing.T) {\n\tif _, err := exec.LookPath(\"git\"); err == nil {\n\t\tt.Fatal(\"git found\")\n\t}\n}\n"), 0o644)
	if res, err := (Real{Dir: dir}).Sealed("go", []string{"test", "./..."}, ""); err != nil || res.Exit != 0 {
		t.Fatalf("git on the sealed PATH: %+v %v", res, err)
	}
}

// test.link: the sealed run makes no link, which a normal user on Windows cannot do. A sealed Go test reads its PATH: no
// folder of it holds a link to the program, and none holds git.
func TestSealedMakesNoLink(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	dir := t.TempDir()
	_ = os.WriteFile(dir+"/go.mod", []byte("module m\n\ngo 1.22\n"), 0o644)
	_ = os.WriteFile(dir+"/m_test.go", []byte(`package m

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPath(t *testing.T) {
	for _, d := range filepath.SplitList(os.Getenv("PATH")) {
		for _, n := range []string{"go", "go.exe"} {
			if fi, err := os.Lstat(filepath.Join(d, n)); err == nil && fi.Mode()&os.ModeSymlink != 0 {
				t.Error("a link to the program in " + d)
			}
		}
		for _, n := range []string{"git", "git.exe"} {
			if _, err := os.Lstat(filepath.Join(d, n)); err == nil {
				t.Error("git in " + d)
			}
		}
	}
}
`), 0o644)
	if res, err := (Real{Dir: dir}).Sealed("go", []string{"test", "./..."}, ""); err != nil || res.Exit != 0 {
		t.Fatalf("the sealed PATH: %+v %v", res, err)
	}
}

// The real go answers `go list -deps -test -json` and `go test -json` in the form the case runner's go fake gives
// (CR-13 #836, tests/gofake_test.go): the fields SE's Go adapter reads, a test binary "<path>.test" whose Deps name
// the packages it builds from, and one event per test with Action, Package, Test and Elapsed.
func TestRealGoJSON(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	dir := t.TempDir()
	for p, s := range map[string]string{
		"go.mod":      "module m\n\ngo 1.22\n",
		"b/b.go":      "package b\n\nfunc B() int { return 2 }\n",
		"a/a.go":      "package a\n\nimport \"m/b\"\n\nfunc A() int { return b.B() }\n",
		"a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestPass(t *testing.T) {}\n\nfunc TestFail(t *testing.T) { t.Fatal(\"no\") }\n\nfunc TestSkip(t *testing.T) { t.Skip(\"no tool\") }\n",
		"b/b_test.go": "package b\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) { gone() }\n",
	} {
		_ = os.MkdirAll(dir+"/"+p[:max(strings.LastIndex(p, "/"), 0)], 0o755)
		_ = os.WriteFile(dir+"/"+p, []byte(s), 0o644)
	}
	r := Real{Dir: dir}
	res, err := r.Run("go", []string{"list", "-deps", "-test", "-json=ImportPath,Dir,Standard,ForTest,Deps,GoFiles,TestGoFiles,XTestGoFiles", "./..."}, "")
	if err != nil || res.Exit != 0 {
		t.Fatalf("go list: %+v %v", res, err)
	}
	for _, want := range []string{`"ImportPath": "m/a"`, `"GoFiles": [`, `"TestGoFiles": [`, `"ImportPath": "m/a.test"`, `"m/b"`, `"Dir": ` + strings.TrimSuffix(quoted(dir), `"`)} {
		if !strings.Contains(res.Stdout, want) {
			t.Errorf("go list: no %s in %s", want, res.Stdout)
		}
	}
	res, err = r.Run("go", []string{"test", "-json", "-count=1", "-run", "^(TestPass|TestFail)$", "m/a"}, "")
	if err != nil || res.Exit != 1 {
		t.Fatalf("go test: %+v %v", res, err)
	}
	for _, want := range []string{`"Action":"pass","Package":"m/a","Test":"TestPass","Elapsed":`,
		`"Action":"fail","Package":"m/a","Test":"TestFail","Elapsed":`, `"Action":"fail","Package":"m/a","Elapsed":`} {
		if !strings.Contains(res.Stdout, want) {
			t.Errorf("go test: no %s in %s", want, res.Stdout)
		}
	}
}

// The one check of SE's Go adapter against the real go (CR-13 #836): on three tiny packages, `se test --all` reads a
// pass, a fail with its text, a skip with its reason, a suite-only test, a failed example and a failed build, with and
// without a test, from the real go. Every other case runs on the go fake of the case runner (tests/gofake_test.go).
func TestRealGoAdapter(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	dir := t.TempDir()
	for p, s := range map[string]string{
		"se.yaml":       "{}\n",
		"go.mod":        "module m\n\ngo 1.22\n",
		"a/a.go":        "package a\n\nfunc A() int { return 1 }\n",
		"a/a_test.go":   "package a\n\nimport \"testing\"\n\nfunc TestPass(t *testing.T) {}\n\nfunc TestFail(t *testing.T) { t.Fatal(\"no\") }\n\nfunc TestSkip(t *testing.T) { t.Skip(\"no tool\") }\n",
		"b/b_test.go":   "package b\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) { gone() }\n",
		"c/c.go":        "package c\n\nvar C int = \"no test compiles this\"\n",
		"a/ex_test.go":  "package a\n\nfunc ExampleA() {\n\tprintln(A())\n\t// Output: 2\n}\n",
		"a/e2e_test.go": "// se: suite-only\npackage a\n\nimport \"testing\"\n\nfunc TestE2E(t *testing.T) { t.Fatal(\"ran during work\") }\n",
	} {
		_ = os.MkdirAll(dir+"/"+p[:max(strings.LastIndex(p, "/"), 0)], 0o755)
		_ = os.WriteFile(dir+"/"+p, []byte(s), 0o644)
	}
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"add", "-A"},
		{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit", "-q", "-m", "a"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	g := &vcs.Real{Dir: dir}
	t.Cleanup(func() { _ = g.Close() })
	x := sio.IO{Files: files.Real{Root: dir, Rules: files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Temp: t.TempDir()}, Clock: clock.Real{}},
		VCS: g, Programs: Real{Dir: dir}, Clock: clock.Real{}, Harness: harness.NewFake(nil)}
	if err := os.WriteFile(dir+"/go.mod", []byte("module m\n\ngo 1.22\n\n// changed: touches every package (CK3.1)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := testsel.Test(x, []string{"--all"}, nil)
	for _, want := range []string{"a/a_test.go::TestPass: pass", "a/a_test.go::TestFail: fail\n        a_test.go:7: no\n", "1 suite-only test left",
		"b/b_test.go::TestB: fail\n", "\n    b/b_test.go:5:28: undefined: gone\n", "1 passed, 4 failed, 1 not run",
		"a/ex_test.go::ExampleA: fail\n", "c/c.go::build: fail\n    # m/c\n    c/c.go:3:13: cannot use ",
		"1 test not run: no tool (1)"} {
		if !strings.Contains(a.Result+fmt.Sprint(a.Warnings), want) {
			t.Errorf("no %q in %+v", want, a)
		}
	}
	if strings.Contains(a.Result, "TestE2E") {
		t.Errorf("the suite-only test ran: %+v", a)
	}
}

// Headless, stdin is no terminal: a pipe or a reader (a benchmark runs RUNME so). The fake answers a terminal unless
// it is told it is headless.
func TestFakeTerminal(t *testing.T) {
	f := NewFake()
	if !f.Terminal(strings.NewReader("")) {
		t.Fatal("the fake has a terminal by default")
	}
	f.Headless = true
	if f.Terminal(os.Stdin) {
		t.Fatal("a headless fake has no terminal")
	}
}

func TestRealTerminal(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	if (Real{}).Terminal(r) || (Real{}).Terminal(strings.NewReader("")) {
		t.Fatal("a pipe or a reader is no terminal")
	}
	null, err := os.Open(os.DevNull) // a character device, but no terminal (a benchmark runs RUNME < /dev/null)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	if (Real{}).Terminal(null) {
		t.Fatal("/dev/null is no terminal")
	}
}

// OnPath finds a program as a shell finds it, on the PATH the variables give; the fake finds every program but a
// missing one.
func TestFakeOnPath(t *testing.T) {
	f := NewFake()
	f.Missing("se")
	if !f.OnPath("go", nil) || f.OnPath("se", nil) {
		t.Fatal("the fake finds every program but a missing one")
	}
}

func TestRealOnPath(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, Real{}.File("se")), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "notes"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	path := map[string]string{"PATH": "/nonexistent" + string(os.PathListSeparator) + dir}
	if !(Real{}).OnPath("se", path) {
		t.Fatal("se is in a folder of the PATH")
	}
	if (Real{}).OnPath("notes", path) {
		t.Fatal("a file that does not run is no program")
	}
	if (Real{}).OnPath("se", map[string]string{"PATH": "/nonexistent"}) {
		t.Fatal("se is in no folder of the PATH")
	}
}

// quoted gives s as a JSON string.
func quoted(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
