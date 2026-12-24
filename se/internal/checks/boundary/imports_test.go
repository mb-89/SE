package boundary

import (
	"fmt"
	"go/ast"
	"go/token"
	"io/fs"
	"os"
	"path"
	"slices"
	"strconv"
	"strings"
	"testing"

	"se/internal/msg"
)

// imports runs the import check on an in-memory module.
func imports(t *testing.T, files map[string]string) []msg.Finding {
	t.Helper()
	fs, err := Imports(tree(files))
	if err != nil {
		t.Fatalf("Imports: %v", err)
	}
	return fs
}

// one fails unless fs is one error finding of the import rule at path:line.
func one(t *testing.T, fs []msg.Finding, path string, line int) msg.Finding {
	t.Helper()
	if len(fs) != 1 {
		t.Fatalf("%d findings, want 1 at %s:%d: %+v", len(fs), path, line, fs)
	}
	f := fs[0]
	if f.Severity != "error" || f.Rule != ImportRule || f.Path != path || f.Line != line {
		t.Fatalf("finding %+v; want an error of %s at %s:%d", f, ImportRule, path, line)
	}
	return f
}

// none fails when fs holds a finding.
func none(t *testing.T, what string, fs []msg.Finding) {
	t.Helper()
	for _, f := range fs {
		t.Errorf("%s: %s:%d %s", what, f.Path, f.Line, f.Cause)
	}
}

const osPlant = `package plant

import "os"

func f() ([]byte, error) { return os.ReadFile("x") }
`

// I-1, the card: a module outside the doors that imports os gets one error with its path and line.
// serves: Q11.d
func TestPlantedOsImportIsError(t *testing.T) {
	f := one(t, imports(t, map[string]string{"internal/plant/p.go": osPlant}), "internal/plant/p.go", 3)
	if f.ID != "chk-005@internal/plant/p.go:3" || f.Link != "se help chk-005" {
		t.Errorf("id %q, link %q", f.ID, f.Link)
	}
	if !strings.Contains(f.Cause, `"os"`) || !strings.Contains(f.Remedy, "sio.Files") {
		t.Errorf("cause %q, remedy %q; want the import and the door to use", f.Cause, f.Remedy)
	}
}

// I-2: each kind of outside thing gives one finding; a duration gives none.
func TestEachOutsideKind(t *testing.T) {
	for imp, use := range map[string]string{
		`"os/exec"`:                      "exec.Command",
		`"net/http"`:                     "http.Get",
		`"syscall"`:                      "syscall.Getpid",
		`"golang.org/x/sys/unix"`:        "unix.Getpid",
		`"github.com/anthropics/sdk-go"`: "sdk.New",
		`"os/signal"`:                    "signal.Notify",
	} {
		src := "package plant\n\nimport " + imp + "\n\nvar _ = " + use + "\n"
		one(t, imports(t, map[string]string{"internal/plant/p.go": src}), "internal/plant/p.go", 3)
	}
	one(t, imports(t, map[string]string{"internal/plant/p.go": "package plant\n\nimport \"time\"\n\n" +
		"func f() { _ = time.Second; t := time.Now(); _ = t }\n"}), "internal/plant/p.go", 5)
	none(t, "a duration", imports(t, map[string]string{"internal/plant/p.go": "package plant\n\nimport \"time\"\n\n" +
		"const d = 2 * time.Second\n\nfunc f(t time.Time) time.Duration { return t.Sub(t) + time.Duration(d) }\n"}))
	for _, call := range []string{"Since(t)", "Until(t)", "Sleep(0)", "After(0)", "AfterFunc(0, nil)", "Tick(1)",
		"NewTicker(1)", "NewTimer(1)"} {
		src := "package plant\n\nimport tm \"time\"\n\nfunc f(t tm.Time) { _ = tm." + call + " }\n"
		one(t, imports(t, map[string]string{"internal/plant/p.go": src}), "internal/plant/p.go", 5)
	}
	// a clock read passed as a value is a read too
	one(t, imports(t, map[string]string{"internal/plant/p.go": "package plant\n\nimport \"time\"\n\nvar now = time.Now\n"}),
		"internal/plant/p.go", 5)
}

// I-3: a door may touch the world.
func TestDoorsMayTouch(t *testing.T) {
	none(t, "a door", imports(t, map[string]string{
		"internal/io/x/x.go":   osPlant,
		"internal/io/x/y.go":   "package x\n\nimport \"time\"\n\nvar now = time.Now\n",
		"internal/io/x/z/z.go": "package z\n\nimport \"os/exec\"\n\nvar c = exec.Command\n",
	}))
}

// The contracts of the doors stand in their folder and are no door: a contract that reads a file is a finding, and the folder needs no
// outside thing.
func TestTheContractsAreNoDoor(t *testing.T) {
	one(t, imports(t, map[string]string{"internal/io/port/p.go": osPlant}), "internal/io/port/p.go", 3)
}

// I-7, DEC-U46 and DEC-U63: the hub is no door. A lock, a file or a clock read in the hub is a finding like in any
// module; an element package too.
func TestHubIsNoDoor(t *testing.T) {
	lock := "package hub\n\nimport \"syscall\"\n\nfunc f(fd int) error { return syscall.Flock(fd, 2) }\n"
	one(t, imports(t, map[string]string{"internal/hub/lock.go": lock}), "internal/hub/lock.go", 3)
	one(t, imports(t, map[string]string{"internal/items/lock.go": strings.Replace(lock, "package hub", "package items", 1)}),
		"internal/items/lock.go", 3)
	one(t, imports(t, map[string]string{"internal/hub/tick.go": "package hub\n\nimport \"time\"\n\nvar t = time.NewTicker(1)\n"}),
		"internal/hub/tick.go", 5)
}

// I-8: a main wires doors. Arguments, standard streams, the environment, the working folder, the exit code and the
// signals are its own; everything else goes through a door.
func TestMainWiresDoors(t *testing.T) {
	wires := `package main

import (
	"os"
	"os/signal"
	"syscall"
)

func main() {
	dir, _ := os.Getwd()
	_ = dir
	_ = os.Environ()
	_, _ = os.UserCacheDir()
	_ = os.TempDir()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	_, _ = os.Stdout.WriteString(os.Args[0])
	_ = os.Stdin
	os.Stderr.WriteString("")
	os.Exit(0)
}
`
	none(t, "a main that wires", imports(t, map[string]string{"cmd/se/serve.go": wires}))
	for _, work := range []struct{ imp, use string }{
		{`"os"`, "os.Stat(\"x\")"},
		{`"os"`, "os.ReadFile(\"x\")"},
		{`"os/exec"`, "exec.Command(\"x\")"},
		{`"syscall"`, "syscall.Getpid()"},
		{`"time"`, "time.Now()"},
	} {
		src := "package main\n\nimport " + work.imp + "\n\nfunc main() { _ = " + work.use + " }\n"
		line := 5
		if work.imp == `"os/exec"` {
			line = 3
		}
		f := one(t, imports(t, map[string]string{"cmd/se/main.go": src}), "cmd/se/main.go", line)
		if !strings.Contains(f.Expectation, "main") {
			t.Errorf("%s: expectation %q; want the rule of a main", work.use, f.Expectation)
		}
	}
}

// I-9: test support is out of scope, and only test code reaches it, so it is never in a program SE ships.
func TestTestSupportIsOutOfScope(t *testing.T) {
	none(t, "test support", imports(t, map[string]string{
		"tests/runner/x.go":          osPlant,
		"internal/testkit/cost/x.go": osPlant,
		"internal/plant/p_test.go":   osPlant,
		"internal/plant/q_test.go":   "package plant\n\nimport \"se/internal/testkit/cost\"\n\nvar _ = cost.X\n",
		"tests/fake/main.go":         "package main\n\nimport \"os\"\n\nfunc main() { os.ReadFile(\"x\") }\n",
	}))
	for p, imp := range map[string]string{
		"internal/plant/p.go":  "se/internal/testkit/hubkit",
		"internal/io/x/x.go":   "se/tests/runner",
		"cmd/se/main.go":       "se/tests",
		"internal/hub/fake.go": "se/internal/testkit",
	} {
		src := "package x\n\nimport \"" + imp + "\"\n\nvar _ = 1\n"
		f := one(t, imports(t, map[string]string{p: src}), p, 3)
		if !strings.Contains(f.Cause, imp) || !strings.Contains(f.Expectation, "test") {
			t.Errorf("%s: %+v; want a finding on the import of test support", p, f)
		}
	}
	// a module of another name
	m := tree(map[string]string{"internal/plant/p.go": "package plant\n\nimport \"other/tests/x\"\n\nvar _ = x.Y\n"})
	m["go.mod"].Data = []byte("module other\n\ngo 1.24\n")
	fs, err := Imports(m)
	if err != nil {
		t.Fatal(err)
	}
	one(t, fs, "internal/plant/p.go", 3)
}

// I-10: a file for another system is read on any system. The build line is split, so the OS door's scan of the tests
// does not take this planted text for a constraint of the test.
func TestOtherOSFileIsRead(t *testing.T) {
	src := "//go:" + "build windows\n\npackage plant\n\nimport \"syscall\"\n\nvar _ = syscall.EscapeArg\n"
	one(t, imports(t, map[string]string{"internal/plant/x_windows.go": src}), "internal/plant/x_windows.go", 5)
}

// A file that does not parse is an error, not a pass.
func TestBrokenFileIsAnError(t *testing.T) {
	if _, err := Imports(tree(map[string]string{"internal/plant/p.go": "package"})); err == nil {
		t.Error("a broken file passes")
	}
}

// I-5, B5: each door folder leads to outside things of the modules (module.yaml), and each outside thing has its door or the
// reason it has none.
// serves: Q11.d
func TestEachDoorHasAnOutsideThing(t *testing.T) {
	ports := "outside:\n  clock: {what: c}\n  vcs: {what: g}\n"
	good := map[string]string{
		"internal/clock/module.yaml": ports,
		"internal/io/clock/c.go":     "package clock\n",
		"internal/io/vcs/g.go":       "package vcs\n",
	}
	table := map[string][]string{"clock": {"clock"}, "vcs": {"vcs"}}
	fs, err := doors(tree(good), table, nil)
	if err != nil {
		t.Fatal(err)
	}
	none(t, "a full map", fs)
	for name, c := range map[string]struct {
		files  map[string]string
		table  map[string][]string
		noDoor map[string]string
		want   string
	}{
		"door with no row":      {map[string]string{"internal/io/watch/w.go": "package watch\n"}, table, nil, "internal/io/watch"},
		"row with no door":      {nil, map[string][]string{"clock": {"clock"}, "vcs": {"vcs"}, "gone": {"vcs"}}, nil, "gone"},
		"thing no module names": {nil, map[string][]string{"clock": {"clock", "moon"}, "vcs": {"vcs"}}, nil, "moon"},
		"thing with no door":    {nil, map[string][]string{"clock": {"clock"}, "vcs": {"clock"}}, nil, "vcs has no door"},
		"no door, but no ports": {nil, table, map[string]string{"moon": "why"}, "moon"},
	} {
		files := map[string]string{}
		for k, v := range good {
			files[k] = v
		}
		for k, v := range c.files {
			files[k] = v
		}
		fs, err := doors(tree(files), c.table, c.noDoor)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(fs) != 1 || fs[0].Severity != "error" || !strings.Contains(fs[0].Cause, c.want) {
			t.Errorf("%s: %+v; want one error naming %s", name, fs, c.want)
		}
	}
}

// I-6: SE's own module keeps the rules, with no exception.
// serves: Q11.d
func TestTodaysTree(t *testing.T) {
	fsys := os.DirFS(module(t))
	fs, err := Imports(fsys)
	if err != nil {
		t.Fatalf("Imports: %v", err)
	}
	more, err := Doors(fsys)
	if err != nil {
		t.Fatalf("Doors: %v", err)
	}
	for _, f := range append(fs, more...) {
		t.Errorf("%s:%d %s; remedy: %s", f.Path, f.Line, f.Cause, f.Remedy)
	}
}

// servers gives each place of the module at fsys, outside the door of the hooks, that opens a web server, and each text that
// starts the one of obs-html.
func servers(t *testing.T, fsys fs.FS) (out []string) {
	t.Helper()
	opens := map[string][]string{"net/http": {"Server", "Serve", "ServeTLS", "ListenAndServe", "ListenAndServeTLS"},
		"net": {"Listen", "ListenTCP", "ListenUnix", "ListenConfig"}}
	err := walkGo(fsys, "the test", func(fset *token.FileSet, p string, f *ast.File) {
		if strings.HasPrefix(p, "internal/io/localdoor/") {
			return
		}
		names := map[string]string{} // the name in the file -> the import
		for _, im := range f.Imports {
			of, _ := strconv.Unquote(im.Path.Value)
			if name := path.Base(of); im.Name != nil {
				names[im.Name.Name] = of
			} else {
				names[name] = of
			}
		}
		ast.Inspect(f, func(n ast.Node) bool {
			said := ""
			switch n := n.(type) {
			case *ast.SelectorExpr:
				if x, ok := n.X.(*ast.Ident); ok && slices.Contains(opens[names[x.Name]], n.Sel.Name) {
					said = names[x.Name] + "." + n.Sel.Name
				}
			case *ast.BasicLit:
				if strings.Contains(n.Value, "obs-html serve") {
					said = "obs-html serve"
				}
			}
			if said != "" {
				out = append(out, fmt.Sprintf("%s:%d %s", p, fset.Position(n.Pos()).Line, said))
			}
			return true
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// IF4.c, IF4.h, DEC-U91: SE has one door to the network. The local port for the hooks is the one web server of SE, and shows a
// form to the person at this computer too. A program that only asks a server, as the door to GitHub does, is no server.
func TestOnlyTheLocalDoorListens(t *testing.T) {
	planted := servers(t, tree(map[string]string{
		"internal/pages/p.go": "package pages\n\nimport (\n\t\"net\"\n\tweb \"net/http\"\n)\n\n" +
			"var a, b = net.Listen, web.ListenAndServe\n\nconst c = \"obs-html serve --live\"\n",
		"internal/io/localdoor/l.go": "package localdoor\n\nimport \"net/http\"\n\nvar s http.Server\n",
		"internal/io/forge/f.go":     "package forge\n\nimport \"net/http\"\n\nvar c http.Client\n",
	}))
	want := []string{"internal/pages/p.go:8 net.Listen", "internal/pages/p.go:8 net/http.ListenAndServe", "internal/pages/p.go:10 obs-html serve"}
	if !slices.Equal(planted, want) {
		t.Errorf("planted: %v; want %v", planted, want)
	}
	today := os.DirFS(module(t))
	for _, s := range servers(t, today) {
		t.Errorf("%s; SE has one server, internal/io/localdoor: ask it for an address (door/page), or give a file", s)
	}
	if _, err := fs.Stat(today, "internal/io/browser"); err == nil {
		t.Error("internal/io/browser is back; the local door is the one way to a browser, and SE starts none")
	}
}

// The rule has its help entry (Interfaces: se help chk-005).
func TestImportRuleHasHelp(t *testing.T) {
	b, err := os.ReadFile(module(t) + "/internal/sentinel/module.yaml")
	if err != nil || !strings.Contains(string(b), "id: "+ImportRule+"\n") {
		t.Errorf("no entry %s in the register of checks: %v", ImportRule, err)
	}
}
