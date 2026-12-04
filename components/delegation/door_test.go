package delegation

import (
	"bytes"
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"se/components/internal/testdoor"
)

func init() { testdoor.Require() }

// Every path to the issue-create door is a deliberate filing path (rule book wrk-007): the door,
// filedOnce, refuses a dangling command, then checks the template, before its first write; and each
// of file, backlog file and route reaches it once, naming the template it files under and passing
// --hold and the body as given. Read from the source, as tests/test_issue_creation.py reads SE's
// scripts, so a new path that files an issue fails here.

func calls(fn *ast.FuncDecl) []string {
	var names []string
	ast.Inspect(fn, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			switch f := call.Fun.(type) {
			case *ast.Ident:
				names = append(names, f.Name)
			case *ast.SelectorExpr:
				names = append(names, f.Sel.Name)
			}
		}
		return true
	})
	return names
}

func index(list []string, name string) int {
	for i, s := range list {
		if s == name {
			return i
		}
	}
	return -1
}

func TestEveryFilingPathReachesTheDoorWhichChecksBeforeItWrites(t *testing.T) {
	fset := token.NewFileSet()
	funcs := map[string]*ast.FuncDecl{}
	for _, name := range []string{"filing.go", "filecmds.go"} {
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range file.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok {
				funcs[fn.Name.Name] = fn
			}
		}
	}
	door := calls(funcs["filedOnce"])
	dangling, check, write := index(door, "refuseDangling"), index(door, "templateCheck"), index(door, "write")
	if dangling < 0 || check < 0 || write < 0 || !(dangling < check && check < write) {
		t.Fatalf("filedOnce calls refuseDangling at %d, templateCheck at %d, its first write at %d", dangling, check, write)
	}
	for path, template := range map[string]string{"fileWorkIssue": "work", "runBacklogFile": "ticket", "routeOutsideIssue": "routed"} {
		var filings []*ast.CallExpr
		ast.Inspect(funcs[path], func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if id, ok := call.Fun.(*ast.Ident); ok && id.Name == "filedOnce" {
					filings = append(filings, call)
				}
			}
			return true
		})
		if len(filings) != 1 {
			t.Fatalf("%s reaches the door %d times", path, len(filings))
		}
		named, ok := filings[0].Args[8].(*ast.BasicLit)
		if !ok || named.Value != `"`+template+`"` {
			t.Fatalf("%s files under %v, not the %s template", path, filings[0].Args[8], template)
		}
	}
	creates := 0
	for name, fn := range funcs {
		ast.Inspect(fn, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && len(call.Args) >= 2 {
				if m, ok := call.Args[0].(*ast.BasicLit); ok && m.Value == `"POST"` {
					if p, ok := call.Args[1].(*ast.BasicLit); ok && p.Value == `"issues"` {
						creates++
						if name != "filedOnce" {
							t.Errorf("%s creates an issue outside the door", name)
						}
					}
				}
			}
			return true
		})
	}
	if creates != 1 {
		t.Fatalf("the issue-create write stands %d times", creates)
	}
}

// Only the filing commands ask the filing check, so running work goes on while a retro is due or
// open (docs/fleet.md "Retro due"); tests/test_filing_check.py holds the Python gate it asks.
func TestOnlyFileAndBacklogFileAskTheFilingCheck(t *testing.T) {
	fset := token.NewFileSet()
	var callers []string
	matches, _ := filepath.Glob("*.go")
	for _, name := range matches {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range file.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Name.Name != "filingCheck" && index(calls(fn), "filingCheck") >= 0 {
				callers = append(callers, fn.Name.Name)
			}
		}
	}
	sort.Strings(callers)
	if strings.Join(callers, " ") != "fileWorkIssue runBacklogFile" {
		t.Fatalf("the filing check is asked by %v", callers)
	}
}

// fakeDoor answers a filing's REST calls: no issue open, no name used, each label there, the issue
// filed as #9; it keeps each write.
type fakeDoor struct{ writes []string }

func (f *fakeDoor) Usable() error { return nil }
func (f *fakeDoor) Call(_ context.Context, method, path string, body any, _ string) (any, error) {
	if method != "GET" {
		f.writes = append(f.writes, method+" "+path+" "+Dumps(body, false))
	}
	switch {
	case strings.HasPrefix(path, "repos/o/r/labels"):
		return []any{O("name", "work"), O("name", "ready"), O("name", "repo:r"), O("name", "retro"), O("name", "part:queue")}, nil
	case method == "POST" && path == "repos/o/r/issues":
		return O("html_url", "https://github.com/o/r/issues/9"), nil
	case method == "GET":
		if strings.Contains(path, "search/issues") {
			return O("items", []any{}), nil
		}
		return []any{}, nil
	}
	return O(), nil
}

// fakeGate answers the template gate with the text as given, checks nothing and records each step.
type fakeGate struct{ steps []string }

func (f *fakeGate) Ask(_ context.Context, step string, request *Obj) (*Obj, error) {
	f.steps = append(f.steps, step)
	if step == "body" {
		return O("body", request.Get("text"), "given", request.Get("text")), nil
	}
	return O("held", false), nil
}

// A run (a retro, an overhaul) is filed as its own agent runs it: past the filing check, which files
// it first, and without ready, so no worker takes it (overhaul.py file_run).
func TestARunIsFiledPastTheFilingCheckAndWithoutReady(t *testing.T) {
	base := t.TempDir()
	body := filepath.Join(base, "run.md")
	if err := os.WriteFile(body, []byte("## Goal\n\nA retro.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, run := range []bool{true, false} {
		door, gate := &fakeDoor{}, &fakeGate{}
		var out, errs bytes.Buffer
		words := []string{"--worktree", base, "--title", "retro-due-20261123", "--body-file", body, "--label", "retro", "--repo", "github.com/o/r"}
		if run {
			words = append(words, "--no-gate", "--not-ready")
		} else {
			words = append(words, "--part", "queue")
		}
		if code := Run(context.Background(), Env{Door: door, Gate: gate, Stdout: &out, Stderr: &errs}, "file", words); code != 0 {
			t.Fatalf("file: %d %s", code, errs.String())
		}
		asked := strings.Join(gate.steps, " ")
		labels := door.writes[0]
		if run && (asked != "body check" || !strings.Contains(labels, `"labels": ["work", "repo:r", "retro"]`)) {
			t.Fatalf("a run asked %q and filed %s", asked, labels)
		}
		if !run && (asked != "body check due" || !strings.Contains(labels, `"labels": ["work", "ready", "repo:r", "retro", "part:queue"]`)) {
			t.Fatalf("a work issue asked %q and filed %s", asked, labels)
		}
	}
}
