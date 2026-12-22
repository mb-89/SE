package testsel

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// Each kind of break goes in where it belongs, no line moves, and a function that gives nothing anyway has none.
func TestBreaksOfEachKind(t *testing.T) {
	src := "package a\n\nfunc (w *W[T]) Big(n int) (bool, error) {\n\tw.mu.Lock()\n\tnote(n)\n\tif n > 3 {\n\t\treturn true, nil\n\t}\n" +
		"\tswitch {\n\tcase n < 0:\n\t\tnote(0)\n\t}\n\treturn false, nil\n}\n\nfunc none() error { return nil }\n\nfunc ok() bool { return f() }\n\n" +
		"func hidden(state state.X) state.X { return state }\n"
	all, out, err := breaksOf(map[string][]byte{"a/a.go": []byte(src)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, b := range all {
		got = append(got, b.Func+":"+strconv.Itoa(b.Line)+" "+b.What)
	}
	want := []string{"W.Big:3 gives nothing at once", "W.Big:5 leaves out the call: note(n)",
		"W.Big:11 leaves out the call: note(0)", "W.Big:6 the condition is always true: n > 3", "W.Big:6 the condition is never true: n > 3",
		"W.Big:10 the condition is always true: n < 0", "W.Big:10 the condition is never true: n < 0",
		"ok:18 gives nothing at once", "ok:18 says true at once"}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("breaks:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	now := string(out["a/a.go"])
	if strings.Count(now, "\n") != strings.Count(src, "\n") {
		t.Errorf("a line moved:\n%s", now)
	}
	for _, w := range []string{"{ if seBreak(1) { return *new(bool), *new(error) };\n", "\tw.mu.Lock()\n", ") || seBreak(", ") && !seBreak(", "{ note(n) }"} {
		if !strings.Contains(now, w) {
			t.Errorf("%q is not in:\n%s", w, now)
		}
	}
	for _, b := range all { // a break left out leaves the numbers of the others
		_, less, _ := breaksOf(map[string][]byte{"a/a.go": []byte(src)}, map[string]bool{b.id: true})
		if s := string(less["a/a.go"]); strings.Contains(s, "seBreak("+strconv.Itoa(b.n)+")") || strings.Count(s, "seBreak(") != len(all)-1 {
			t.Errorf("without %s:\n%s", b.id, s)
		}
	}
}

// breakWorld is goWorld with a function in c that differs from HEAD beside one that does not, and a go that answers
// the driver: TestB reaches the breaks of reaches, and fails for those of caught.
func breakWorld(t *testing.T, reaches, caught []int) (sio.IO, *files.Fake, *[]mutatePlan) {
	t.Helper()
	x, tree, p, _ := goWorld(t)
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc Old() int { return 1 }\n\nfunc New(n int) int { return 1 }\n"))
	if _, err := x.VCS.Commit("c", nil, []string{"c/c.go"}); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc Old() int { return 1 }\n\nfunc New(n int) int {\n\tif n > 1 {\n\t\treturn 2\n\t}\n\treturn 1\n}\n"))
	var plans []mutatePlan
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		if args[0] != "test" || args[1] != "-overlay" || args[len(args)-1] != "m/b" || !p.InSealed() {
			t.Errorf("go %q, sealed %v", args, p.InSealed())
		}
		b, err := tree.Read(strings.TrimPrefix(args[2], "/r/"))
		if err != nil {
			t.Fatal(err)
		}
		var overlay struct{ Replace map[string]string }
		_ = json.Unmarshal(b, &overlay)
		b, _ = tree.Read(strings.TrimPrefix(overlay.Replace["/r/b/se_breaks_test.go"], "/r/"))
		_, text, _ := strings.Cut(string(b), "sejson.Unmarshal([]byte(")
		q, _ := strconv.QuotedPrefix(text)
		q, _ = strconv.Unquote(q)
		var plan mutatePlan
		if err := json.Unmarshal([]byte(q), &plan); err != nil {
			t.Fatal(err)
		}
		plans = append(plans, plan)
		ran := mutateRan{Done: true, Known: map[string]mutateTest{"TestB": {Ms: 1, Passes: true, Reaches: reaches}}, Tried: map[string]string{}}
		for _, n := range plan.Try {
			ran.Tried[strconv.Itoa(n)] = map[bool]string{true: "TestB"}[slices.Contains(caught, n)]
		}
		b, _ = json.Marshal(ran)
		return sio.Result{Stdout: "=== RUN x\n\n" + mutateMark + string(b) + "\nPASS\n"}
	})
	return x, tree, &plans
}

// se test --mutate breaks only the function that differs from HEAD, names what no test sees, leaves the working tree
// and .se/ as they were but for the kept tries, and does not try the same content twice.
func TestMutateTheChange(t *testing.T) {
	x, tree, plans := breakWorld(t, []int{1, 2, 3}, []int{2}) // 1: Old; 2: New; 3, 4: its condition
	before, _ := tree.Read("c/c.go")
	a := Test(x, []string{"--mutate"}, nil)
	want := "3 breaks in 1 function: 1 caught, 2 survived, in 0 s\n" +
		"c/c.go:6 New: the condition is always true: n > 1; 1 test gets there, and it passes\n" +
		"c/c.go:6 New: true in no test: line 6"
	if a.Kind != cli.Done || a.Result != want || len(a.Warnings) != 0 {
		t.Fatalf("%+v\nwant %s", a, want)
	}
	if after, _ := tree.Read("c/c.go"); string(after) != string(before) {
		t.Errorf("c.go changed: %s", after)
	}
	if names, _ := tree.List(mutateDir); len(names) != 1 || !strings.HasSuffix(names[0], ".json") {
		t.Errorf("left in %s: %q; want the kept tries alone", mutateDir, names)
	}
	if again := Test(x, []string{"--mutate"}, nil); again.Result != want || len(*plans) != 1 {
		t.Errorf("again: %d runs, %+v; want no second run", len(*plans), again)
	}
	_ = tree.Seed("b/b.go", []byte("package b\n\n// B changed.\n"))
	if Test(x, []string{"--mutate"}, nil); len(*plans) != 2 {
		t.Errorf("a changed input of the test: %d runs, want 2", len(*plans))
	}
	if a := Test(x, []string{"--mutate", "c/c.go::Old"}, nil); !strings.Contains(a.Result, "1 break in 1 function: 0 caught, 1 survived") {
		t.Errorf("a named function: %+v", a)
	}
}

// Nothing to break is no silent pass: a clean tree says so, and a name that no function has is refused.
func TestMutateNothing(t *testing.T) {
	x, _, _, _ := goWorld(t)
	if a := Test(x, []string{"--mutate"}, nil); a.Kind != cli.Done || !strings.HasPrefix(a.Result, "0 breaks: no Go function differs from HEAD") {
		t.Errorf("clean tree: %+v", a)
	}
	if a := Test(x, []string{"--mutate", "nowhere"}, nil); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "matches nowhere") {
		t.Errorf("no such name: %+v", a)
	}
}

// A run that the time cuts, or that does not build, counts its breaks as not tried, never as caught or survived.
func TestMutateNotTried(t *testing.T) {
	x, _, _ := breakWorld(t, nil, nil)
	x.Programs.(*programs.Fake).TeachProgram("go", func([]string, string) sio.Result {
		return sio.Result{Exit: 1, Stdout: "# m/b\nb/b_test.go:3:1: syntax error\nFAIL\tm/b [build failed]\n"}
	})
	a := Test(x, []string{"--mutate"}, nil)
	if !strings.HasPrefix(a.Result, "3 breaks in 1 function: 0 caught, 0 survived, 3 not tried") || len(a.Warnings) != 2 ||
		!strings.Contains(a.Warnings[0].Cause, "syntax error") {
		t.Errorf("%+v", a)
	}
}

// A break on a line that the compiler names is left out; another line leaves the list as it is.
func TestUnbuildable(t *testing.T) {
	all := []Break{{File: "c/c.go", Line: 6, id: "x"}, {File: "c/c.go", Line: 7, id: "y"}}
	out := map[string]bool{}
	if unbuildable("c.go:9:2: no", all, out) || !unbuildable("../c/c.go:6:4: undefined: q", all, out) || !out["x"] || out["y"] || unbuildable("c.go:6:4: q", all, out) {
		t.Errorf("left out %v; want x alone, once", out)
	}
}

// The real go (SE_REAL=1): in a module of its own, a tested branch is caught, an untested one survives, a test that
// hangs on a break counts as caught, and a break that does not build is left out.
func TestRealMutate(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real go and git: set SE_REAL=1")
	}
	dir := t.TempDir()
	write := func(p, s string) {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o755)
		if err := os.WriteFile(filepath.Join(dir, p), []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("se.yaml", "{}\n")
	write("go.mod", "module m\n\ngo 1.24\n")
	write("a/a.go", "package a\n\ntype yes bool\n\nfunc odd() yes { return true }\n\n// Size sorts.\nfunc Size(n int) string {\n\tif n > 9 {\n\t\treturn \"big\"\n\t}\n"+
		"\tif n < 0 {\n\t\treturn \"below\"\n\t}\n\tif odd() {\n\t\treturn \"small\"\n\t}\n\treturn \"\"\n}\n")
	write("a/a_test.go", "package a_test\n\nimport (\n\t\"testing\"\n\n\t\"m/a\"\n)\n\nfunc TestBig(t *testing.T) {\n\tif a.Size(10) != \"big\" {\n\t\tt.Fatal()\n\t}\n}\n\n"+
		"func TestSmall(t *testing.T) {\n\tif a.Size(1) != \"small\" {\n\t\tt.Fatal()\n\t}\n}\n")
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"add", "."}, {"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-qm", "start"}} {
		c := exec.Command("git", args...)
		c.Dir = dir
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	g := &vcs.Real{Dir: dir}
	t.Cleanup(func() { _ = g.Close() })
	x := sio.IO{Clock: clock.Real{}, Programs: programs.Real{Dir: dir}, VCS: g,
		Files: files.Real{Root: dir, Rules: files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local}}}
	o, err := Mutate(x, Ask{Names: []string{"a"}}, nil)
	if err != nil || len(o.Notes) != 0 {
		t.Fatalf("%+v %v", o, err)
	}
	var left []string
	for _, s := range o.Survivors {
		left = append(left, s.Func+" "+s.What)
	}
	if want := []string{"Size the condition is never true: n < 0"}; !slices.Equal(left, want) || o.Unbuilt == 0 || o.Later != 0 {
		t.Errorf("survivors %q, %+v; want %q", left, o, want)
	}
	t.Logf("%d breaks", o.Breaks)
	c := exec.Command("git", "status", "--porcelain")
	c.Dir = dir
	if out, _ := c.Output(); strings.TrimSpace(string(out)) != "?? .se/" {
		t.Errorf("the working tree: %s", out)
	}
}
