// Package modules holds the acceptance tests of the modules (MOD1.15): a module plugs in from its folder, and no other file
// changes for it.
package modules

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/files/ondisk"
	"se/internal/io/programs"
	"se/internal/resolve"
	"se/internal/testkit/real"
)

// echoDir is the folder of the test module, from here.
const echoDir = "../../internal/module/testdata/echo"

// rig is a machine with a built se, whose installation has no module yet, and two projects.
type rig struct {
	t             *testing.T
	se, home, run string
	proj, other   string
	env           []string
	hub           hub.Real
}

func newRig(t *testing.T) *rig {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the built se, its daemon and the module: SE_REAL=1")
	}
	if os.Getenv("SE_HUB_OFF") == "1" {
		t.Skip("a real hub: not with the hub off (SE_HUB_OFF=1)")
	}
	tmp := t.TempDir()
	r := &rig{t: t, home: filepath.Join(tmp, "home"), run: filepath.Join(tmp, "run"), proj: filepath.Join(tmp, "proj"), other: filepath.Join(tmp, "other")}
	for _, d := range []string{r.home, r.run, r.proj, r.other, filepath.Join(tmp, "bin")} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	r.se = real.BuildSE(t, filepath.Join(tmp, "bin"))
	for _, p := range []string{r.proj, r.other} {
		r.write(filepath.Join(p, "se.yaml"), "project:\n  name: "+filepath.Base(p)+"\n")
		if out, err := exec.Command("git", "init", "-q", p).CombinedOutput(); err != nil {
			t.Fatalf("git init: %v %s", err, out)
		}
	}
	r.env = append(slices.DeleteFunc(os.Environ(), func(kv string) bool {
		return strings.HasPrefix(kv, "SE_") || strings.HasPrefix(kv, "XDG_") || strings.HasPrefix(kv, "GIT_") || strings.HasPrefix(kv, "CLAUDE")
	}), hub.DirEnv+"="+r.run, "HOME="+r.home, "USERPROFILE="+r.home, "LOCALAPPDATA="+r.home)
	r.hub = hub.Real{Dir: r.run, Doors: hub.Doors{Files: ondisk.Private, Process: programs.Process{}, Clock: clock.Real{}}}
	t.Cleanup(func() { real.StopHub(r.pid()) })
	return r
}

func (r *rig) write(p, text string) {
	r.t.Helper()
	if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
		r.t.Fatal(err)
	}
}

func (r *rig) pid() int { st, _ := r.hub.Standing(); return st.Pid }

// se runs se with args in the project and gives what it says.
func (r *rig) in(project string, args ...string) string {
	c := exec.Command(r.se, args...)
	c.Dir, c.Env = project, r.env
	out, _ := c.CombinedOutput()
	return string(out)
}

// install puts the module echo in its folder of the installation, as an installer does: beside it, and then at its place.
// change changes a file of it by its name.
func (r *rig) install(change map[string]func(string) string) {
	r.t.Helper()
	at := filepath.Join(r.home, ".se", resolve.ModulesFolder)
	next := filepath.Join(at, ".echo.new")
	if err := os.MkdirAll(next, 0o700); err != nil {
		r.t.Fatal(err)
	}
	for _, f := range []string{"module.yaml", "contract.cue"} {
		b, err := os.ReadFile(filepath.Join(echoDir, f))
		if err != nil {
			r.t.Fatal(err)
		}
		if fn := change[f]; fn != nil {
			b = []byte(fn(string(b)))
		}
		r.write(filepath.Join(next, f), string(b))
	}
	real.Build(r.t, next, "echo", echoDir)
	old := filepath.Join(at, "echo")
	aside, err := os.MkdirTemp(at, ".echo.old") // one for each time: Windows keeps the program that still runs, and its folder
	if err != nil {
		r.t.Fatal(err)
	}
	r.move(old, filepath.Join(aside, "echo"))
	r.move(next, old)
	_ = os.RemoveAll(aside)
}

// move renames a folder, also one that is not there. Windows refuses it while a program reads a file in it, so it tries for a while.
func (r *rig) move(from, to string) {
	r.t.Helper()
	err := os.Rename(from, to)
	for end := time.Now().Add(10 * time.Second); err != nil && !errors.Is(err, fs.ErrNotExist) && time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		err = os.Rename(from, to)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		r.t.Fatal(err)
	}
}

// until waits for the answer of se in the project to have want.
func (r *rig) until(project, want string, args ...string) {
	r.t.Helper()
	got := ""
	for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if got = r.in(project, args...); strings.Contains(got, want) {
			return
		}
	}
	r.t.Fatalf("se %v in %s: %s; want %q", args, filepath.Base(project), got, want)
}

// T9 (MOD1.15, Q17.a; SE_REAL=1): the module echo comes with its folder in the installation and one line under components
// in the se.yaml of a project. It then has its command, its setting, its help, its error and its program, while SE runs. A
// project that does not name it has none of them. When its folder goes, all goes with it.
func TestEchoFromItsFolder(t *testing.T) {
	r := newRig(t)
	if got := r.in(r.proj, "echo", "hi"); !strings.Contains(got, "unknown command echo") {
		t.Fatalf("before the install: %s", got)
	}
	r.install(nil)
	r.write(filepath.Join(r.proj, "se.yaml"), "project:\n  name: proj\ncomponents:\n  echo: {}\n")
	r.until(r.proj, "> hi\n", "echo", "hi")
	r.until(r.proj, "echo.prefix = > (default", "cfg", "get", "echo.prefix")
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"echo", "--loud"}, "se: refused: ech-001: "},
		{[]string{"help", "echo"}, "Says the text after the prefix"},
		{[]string{"help", "ech-001"}, "it is never loud"},
		{[]string{"-h"}, "\n  echo "},
		{[]string{"status"}, " W 0 E 0 C 0"},
	} {
		if got := r.in(r.proj, c.args...); !strings.Contains(got, c.want) {
			t.Errorf("se %v: %s; want %q", c.args, got, c.want)
		}
	}
	r.write(filepath.Join(r.proj, "se.yaml"), "project:\n  name: proj\ncomponents:\n  echo: {}\n  se: {config: {echo: {echo.prefix: \"*\"}}}\n")
	r.until(r.proj, "* hi\n", "echo", "hi")

	pid := real.Child(r.pid(), "echo")
	if pid == 0 {
		t.Fatal("the hub runs no program echo")
	}
	if got := r.in(r.other, "echo", "hi"); !strings.Contains(got, "unknown command echo") {
		t.Errorf("a project that does not name the module: %s", got)
	}
	if got := r.in(r.other, "cfg", "get", "echo.prefix"); !strings.Contains(got, "no setting") {
		t.Errorf("a project that does not name the module: %s", got)
	}
	r.write(filepath.Join(r.other, "se.yaml"), "project:\n  name: other\ncomponents:\n  echo: {}\n")
	r.until(r.other, "> hi\n", "echo", "hi")
	if now := real.Child(r.pid(), "echo"); now != pid {
		t.Errorf("the program of a second project is %d and that of the first was %d; want one", now, pid)
	}

	at := filepath.Join(r.home, ".se", resolve.ModulesFolder)
	if err := os.Rename(filepath.Join(at, "echo"), filepath.Join(at, ".echo.old")); err != nil {
		t.Fatal(err)
	}
	r.until(r.proj, "unknown command echo", "echo", "hi")
	for end := time.Now().Add(15 * time.Second); real.Child(r.pid(), "echo") != 0 || r.pid() == 0; time.Sleep(50 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("the program of the module that went still runs")
		}
	}
}

// Q17.d (SE_REAL=1): a module with a broken contract, a broken description or a program that does not start stops only
// itself: SE answers, tells of it, and takes the module once it is repaired.
func TestABrokenModuleStopsOnlyItself(t *testing.T) {
	r := newRig(t)
	r.write(filepath.Join(r.proj, "se.yaml"), "project:\n  name: proj\ncomponents:\n  echo: {}\n")
	for _, c := range []struct {
		file  string
		wrong func(string) string
	}{
		{"contract.cue", func(s string) string { return s + "\n}" }},
		{"module.yaml", func(s string) string { return strings.Replace(s, "short: ech\n", "", 1) }},
	} {
		r.install(map[string]func(string) string{c.file: c.wrong})
		r.until(r.proj, "hub-081", "status", "W")
		if got := r.in(r.proj, "cfg", "get", "process.size"); !strings.Contains(got, "process.size = ") {
			t.Errorf("with a broken %s of a module, SE says: %s", c.file, got)
		}
		r.install(nil)
		r.until(r.proj, "> hi\n", "echo", "hi")
		if got := r.in(r.proj, "status", "W"); strings.Contains(got, "hub-081") {
			t.Errorf("the module is repaired, and SE still tells of it: %s", got)
		}
	}
}

// T10 (MOD1.15, Q17.a): the core names no module: no file of a package of se-hub has the name of a module of SE as a text,
// but for the words that mean something else, and no code or module of SE names a part of echo.
func TestTheCoreNamesNoModule(t *testing.T) {
	ms, err := resolve.Load(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	var modules []string
	for _, m := range ms {
		if m.Element != hub.ModuleName && !strings.Contains(m.Path(), "/internal/io/") { // the hub is the core, and reaches the world through the doors
			modules = append(modules, m.Element)
		}
	}
	c := exec.Command("go", "list", "-deps", "-f", "{{.Dir}}", "./cmd/se-hub")
	c.Dir = "../.."
	out, err := c.Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	words := map[string]string{
		"internal/resolve/manifest.go shell": "the place of a command that a person types in a shell",
		"internal/msg/msg.go log":            "a type of the messages",
		"internal/msg/msg.go settings":       "a type of the messages",
	}
	for _, dir := range strings.Fields(string(out)) {
		rel, err := filepath.Rel(root, dir)
		if err != nil || strings.HasPrefix(rel, "..") || strings.HasPrefix(filepath.ToSlash(rel), "internal/io") {
			continue // the code of others, and the doors: git log and apt install are words of the programs there
		}
		for _, u := range texts(t, dir) {
			at := filepath.ToSlash(filepath.Join(rel, u.file)) + " " + u.text
			if slices.Contains(modules, u.text) && words[at] == "" {
				t.Errorf("%s:%d names the module %s", filepath.ToSlash(filepath.Join(rel, u.file)), u.line, u.text)
			}
		}
	}
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if err != nil || rel == "internal/module/testdata/echo" || rel == "tests/modules" {
			return fs.SkipDir
		}
		if d.IsDir() || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for _, s := range []string{"echo/say", "echo/last", "echo.prefix", "ech-001"} {
			if strings.Contains(string(b), s) {
				t.Errorf("%s names %s of the module echo", rel, s)
			}
		}
		return nil
	})
}

// text is a string in the code of a package.
type text struct {
	file, text string
	line       int
}

// texts gives the strings in the files of the package in dir, without its tests.
func texts(t *testing.T, dir string) []text {
	t.Helper()
	var out []text
	set := token.NewFileSet()
	ps, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range ps {
		if strings.HasSuffix(p, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(set, p, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING {
				if s, err := strconv.Unquote(l.Value); err == nil {
					out = append(out, text{filepath.Base(p), s, set.Position(l.Pos()).Line})
				}
			}
			return true
		})
	}
	return out
}
