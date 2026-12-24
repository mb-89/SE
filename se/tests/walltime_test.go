package tests

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// No wall-clock time in a normal test (brief rule; retro of night 1). Only the benchmark measures time: the files
// named overhaul_test.go (the overhaul tier, SE_OVERHAUL=1) and Go Benchmark functions. Every other test takes time
// from the clock port (a fake) and counts cost in instructions (internal/testkit/cost).
//
// A read of the wall clock that can judge a result is refused:
//   - a call of time.Since or time.Until;
//   - time.Now() kept in a variable, as the start of a measurement;
//   - time.Now().Sub(...).
//
// The timed files of the case-file suite are gated by their tiers (gated).
//
// A hang-safety timeout is no judgement and stays allowed: time.After in a select, context.WithTimeout, a deadline
// time.Now().Add(...) and its check time.Now().After(deadline).

// overhaulFile says whether a test file belongs to the benchmark.
func overhaulFile(path string) bool { return filepath.Base(path) == "overhaul_test.go" }

// gated are the files of the case-file suite of iteration 1 that time a run. Their tiers gate them: the "within"
// want of a timed case runs only in the overhaul tier (SE_OVERHAUL=1), an agent run only in the release tier
// (SE_SUITE=1). They are no normal tests.
func gated() map[string]string {
	return map[string]string{
		"tests/runner_test.go": "the want within of a timed case, overhaul tier",
		"tests/memory_test.go": "the elapsed time a timed case's want within reads",
		"tests/real_test.go":   "the elapsed time a timed case's want within reads",
		"tests/judged_test.go": "the time to an agent's answer, release tier",
		"tests/claude_test.go": "an agent run ends at its answer, release tier",
	}
}

// wallReads gives each read of the wall clock that can judge a result in one test file, as file:line (function).
func wallReads(fset *token.FileSet, f *ast.File, rel string) []string {
	var out []string
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Body == nil || strings.HasPrefix(fn.Name.Name, "Benchmark") {
			continue
		}
		where := func(n ast.Node, what string) {
			out = append(out, rel+":"+itoa(fset.Position(n.Pos()).Line)+" ("+fn.Name.Name+"): "+what)
		}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				switch {
				case isTimeCall(x, "Since"):
					where(x, "time.Since")
				case isTimeCall(x, "Until"):
					where(x, "time.Until")
				case isMethodOnNow(x, "Sub"):
					where(x, "time.Now().Sub")
				}
			case *ast.AssignStmt:
				for _, r := range x.Rhs {
					if c, ok := r.(*ast.CallExpr); ok && isTimeCall(c, "Now") {
						where(x, "time.Now() kept as the start of a measurement")
					}
				}
			case *ast.ValueSpec:
				for _, r := range x.Values {
					if c, ok := r.(*ast.CallExpr); ok && isTimeCall(c, "Now") {
						where(x, "time.Now() kept as the start of a measurement")
					}
				}
			}
			return true
		})
	}
	return out
}

// isTimeCall says whether c calls time.<name>.
func isTimeCall(c *ast.CallExpr, name string) bool {
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	return ok && id.Name == "time"
}

// isMethodOnNow says whether c calls time.Now().<name>(...).
func isMethodOnNow(c *ast.CallExpr, name string) bool {
	sel, ok := c.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	inner, ok := sel.X.(*ast.CallExpr)
	return ok && isTimeCall(inner, "Now")
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for ; n > 0; n /= 10 {
		b = append([]byte{byte('0' + n%10)}, b...)
	}
	return string(b)
}

// TestNoWallClockInNormalTests scans every _test.go file of the module. A read of the wall clock that can judge a
// result, outside the benchmark, fails the test with its place.
func TestNoWallClockInNormalTests(t *testing.T) {
	root := ".."
	var found []string
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "testdata" || strings.HasPrefix(d.Name(), ".")) && p != root {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(p, "_test.go") || overhaulFile(p) {
			return nil
		}
		f, err := parser.ParseFile(fset, p, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		if _, ok := gated()[filepath.ToSlash(rel)]; ok {
			return nil
		}
		found = append(found, wallReads(fset, f, filepath.ToSlash(rel))...)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(found)
	if len(found) > 0 {
		t.Errorf("%d reads of the wall clock in normal tests; move the measurement to an overhaul_test.go "+
			"(SE_OVERHAUL=1), use the fake clock for order and time-outs, or count instructions "+
			"(internal/testkit/cost) for cost:\n  %s", len(found), strings.Join(found, "\n  "))
	}
}

// TestWallClockScanFindsThePlantedForms checks the scan on planted code: each judging form is found, each
// hang-safety form is not, and the benchmark is not scanned.
func TestWallClockScanFindsThePlantedForms(t *testing.T) {
	src := `package x
func TestA(t *testing.T) {
	t0 := time.Now()
	work()
	if time.Since(t0) > time.Second { t.Fail() }
	var s = time.Now()
	_ = time.Now().Sub(s)
	_ = time.Until(s)
}
func TestSafe(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	end := time.Now().Add(2 * time.Second)
	for !time.Now().After(end) { break }
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("hangs")
	}
	_ = ctx
}
func BenchmarkB(b *testing.B) { t0 := time.Now(); _ = time.Since(t0) }
`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x_test.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	got := wallReads(fset, f, "x_test.go")
	want := []string{
		"x_test.go:3 (TestA): time.Now() kept as the start of a measurement",
		"x_test.go:5 (TestA): time.Since",
		"x_test.go:6 (TestA): time.Now() kept as the start of a measurement",
		"x_test.go:7 (TestA): time.Now().Sub",
		"x_test.go:8 (TestA): time.Until",
	}
	if !slices.Equal(got, want) {
		t.Errorf("found\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
	if !overhaulFile("se/internal/items/index/overhaul_test.go") || overhaulFile("se/internal/items/index/index_test.go") {
		t.Errorf("the benchmark files are the files named overhaul_test.go")
	}
	for f := range gated() {
		if _, err := os.Stat(filepath.Join("..", f)); err != nil {
			t.Errorf("a gated file is gone; drop it from the list: %v", err)
		}
	}
}
