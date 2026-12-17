package programs

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// doors are the files outside this package that may start a process (PR1 P2), each with its reason. A new start
// elsewhere fails TestNoProcessOutsidePrograms; a door that no longer starts one fails it too, so the list shrinks.
var doors = map[string]string{
	"internal/io/git/real.go": "the VC door owns git (contracts.cue programs/run: only programs no other I/O " +
		"module owns)",
	"internal/io/git/kept.go": "the kept git cat-file process of VC1.1 needs a long-lived pipe, which request and " +
		"answer cannot carry",
	"internal/hub/real.go": "the hub starts its own daemon before any bus exists, so it cannot ask programs/run " +
		"(HUB1.1 open 2, CR-12 M1, C44)",
	"internal/hub/procs_real.go": "the hub's supervisor starts the module programs of the install record and " +
		"watches their exit (HUB1.4 S17); it runs inside the hub daemon, before any workspace bus",
	"internal/io/detach/detach.go": "the hub's detached start by the hook forwarder, which must stay small: no " +
		"programs module and no bus (AB1.5 H11)",
	"internal/io/detach/detach_unix.go": "the hub's detached start on Linux and macOS, by se and the hook " +
		"forwarder (HUB1.1 open 2, AB1.5)",
	"internal/io/detach/detach_windows.go": "the hub's detached start on Windows, by se and the hook forwarder " +
		"(HUB1.1 open 2, AB1.5)",
	"internal/io/osdoor/real.go": "the OS door owns the package manager and the system name (C44); open: move " +
		"its starts to PR1",
	"internal/testkit/cost/cost.go": "the test kit counts instructions: it runs the test binary, or a program, " +
		"under Valgrind (DEC-U38); only tests use it",
}

// starts gives why a Go file starts a process, or "": it imports os/exec, or it calls os.StartProcess,
// syscall.StartProcess, syscall.ForkExec or syscall.Exec.
func starts(f *ast.File) string {
	names := map[string]string{} // local name -> import path
	for _, im := range f.Imports {
		p, _ := strconv.Unquote(im.Path.Value)
		if p == "os/exec" {
			return "imports os/exec"
		}
		n := p[strings.LastIndex(p, "/")+1:]
		if im.Name != nil {
			n = im.Name.Name
		}
		names[n] = p
	}
	why := ""
	ast.Inspect(f, func(n ast.Node) bool {
		s, ok := n.(*ast.SelectorExpr)
		if !ok || why != "" {
			return why == ""
		}
		x, ok := s.X.(*ast.Ident)
		if !ok {
			return true
		}
		switch names[x.Name] + "." + s.Sel.Name {
		case "os.StartProcess", "syscall.StartProcess", "syscall.ForkExec", "syscall.Exec":
			why = "calls " + names[x.Name] + "." + s.Sel.Name
		}
		return true
	})
	return why
}

// module gives the folder of se's go.mod.
func module(t *testing.T) string {
	dir, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "go.mod")); err != nil || !strings.HasPrefix(string(b), "module se\n") {
		t.Fatalf("no go.mod of se in %s: %v", dir, err)
	}
	return dir
}

// scan gives each non-test Go file of the module that starts a process, as its path from the module, and why.
func scan(t *testing.T, root string) map[string]string {
	out := map[string]string{}
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if n := d.Name(); p != root && (n == "testdata" || n == "vendor" || strings.HasPrefix(n, ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, p, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		if why := starts(f); why != "" {
			rel, _ := filepath.Rel(root, p)
			out[filepath.ToSlash(rel)] = why
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// T6, the card: no package outside programs starts a process, but the named doors.
func TestNoProcessOutsidePrograms(t *testing.T) {
	found := scan(t, module(t))
	var paths []string
	for p := range found {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		if strings.HasPrefix(p, "internal/io/programs/") {
			continue
		}
		if _, ok := doors[p]; !ok {
			t.Errorf("%s %s: only se/internal/io/programs starts processes; run the program through it (or "+
				"programs/run), or name a door with its reason in scan_test.go", p, found[p])
		}
	}
	for p := range doors {
		if found[p] == "" {
			t.Errorf("the door %s starts no process any more: take it off the list", p)
		}
	}
	if !strings.HasPrefix(found["internal/io/programs/programs.go"], "imports") {
		t.Errorf("the scan does not see programs.go start a process: %v", found)
	}
}

// The scan sees each way in: an import, an alias, and the start calls of os and syscall.
func TestScanSeesEachStart(t *testing.T) {
	for src, want := range map[string]string{
		"package a\nimport \"os/exec\"\n":                                                     "imports os/exec",
		"package a\nimport x \"os/exec\"\n":                                                   "imports os/exec",
		"package a\nimport \"os\"\nfunc f() { os.StartProcess(\"a\", nil, nil) }\n":           "calls os.StartProcess",
		"package a\nimport s \"syscall\"\nfunc f() { s.ForkExec(\"a\", nil, nil) }\n":         "calls syscall.ForkExec",
		"package a\nimport \"syscall\"\nfunc f() { syscall.Exec(\"a\", nil, nil) }\n":         "calls syscall.Exec",
		"package a\nimport \"syscall\"\nfunc f() { syscall.StartProcess(\"a\", nil, nil) }\n": "calls syscall.StartProcess",
		"package a\nimport \"os\"\nfunc f() { os.Getenv(\"StartProcess\") }\n":                "",
		"package a\n// os/exec in a comment\nvar s = \"os/exec\"\n":                           "",
	} {
		f, err := parser.ParseFile(token.NewFileSet(), "a.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		if got := starts(f); got != want {
			t.Errorf("%s: %q; want %q", src, got, want)
		}
	}
}
