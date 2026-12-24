package testsel

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/programs"
)

// Each kind of break goes in where it belongs, no line moves, and a function that gives nothing anyway has none.
func TestBreaksOfEachKind(t *testing.T) {
	src := "package a\n\nfunc (w *W[T]) Big(n int) (bool, error) {\n\tw.mu.Lock()\n\tnote(n)\n\tif n > 3 {\n\t\treturn true, nil\n\t}\n" +
		"\tswitch {\n\tcase n < 0:\n\t\tnote(0)\n\t}\n\treturn false, nil\n}\n\nfunc none() error { return nil }\n\nfunc ok() bool { return f() }\n\n" +
		"func hidden(state state.X) state.X { return state }\n\nfunc (w *W[T]) keep(r R) {\n\tw.at = r.tip\n\tw.by[\"a\"], r.n = 1, 2\n\tn := 1\n\tn = 2\n\tw.in(R{Clock: r.Clock, Root: n})\n}\n"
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
		"ok:18 gives nothing at once", "ok:18 says true at once",
		"W.keep:22 gives nothing at once", "W.keep:23 leaves out the write: w.at = r.tip", `W.keep:24 leaves out the write: w.by["a"], r.n = 1, 2`,
		"W.keep:27 leaves out the call: w.in(R{Clock: r.Clock, Root: n})", "W.keep:27 the copy loses the field: Clock: r.Clock"}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("breaks:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	now := string(out["a/a.go"])
	if strings.Count(now, "\n") != strings.Count(src, "\n") {
		t.Errorf("a line moved:\n%s", now)
	}
	for _, w := range []string{"{ if seBreak(1) { return *new(bool), *new(error) };\n", "\tw.mu.Lock()\n", ") || seBreak(", ") && !seBreak(", "{ note(n) }", "{ w.at = r.tip }", "Clock: seBreakField(seBreak("} {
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
func breakWorld(t *testing.T, reaches, caught []int) (doorset.IO, *fakefiles.Fake, *[]mutatePlan) {
	t.Helper()
	x, tree, p, _ := goWorld(t)
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc Old() int { return 1 }\n\nfunc New(n int) int { return 1 }\n"))
	if _, err := x.VCS.Commit("c", nil, []string{"c/c.go"}); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("c/c.go", []byte("package c\n\nfunc Old() int { return 1 }\n\nfunc New(n int) int {\n\tif n > 1 {\n\t\treturn 2\n\t}\n\treturn 1\n}\n"))
	var plans []mutatePlan
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		copied := strings.TrimSuffix(mutateTree, "/")
		if args[0] != "-C" || args[1] != copied || args[3] != "-overlay" || !strings.HasPrefix(args[len(args)-1], "m/") || !p.InSealed() {
			t.Errorf("go %q, sealed %v", args, p.InSealed())
		}
		for _, f := range []string{"go.mod", "a/a_test.go"} {
			now, _ := tree.Read(f)
			if b, err := tree.Read(copied + "/" + f); err != nil || string(b) != string(now) {
				t.Errorf("the copy of %s: %v %q", f, err, b)
			}
		}
		b, err := tree.Read(strings.TrimPrefix(args[4], "/r/"))
		if err != nil {
			t.Fatal(err)
		}
		var overlay struct{ Replace map[string]string }
		_ = json.Unmarshal(b, &overlay)
		b, _ = tree.Read(strings.TrimPrefix(overlay.Replace["/r/"+mutateTree+strings.TrimPrefix(args[len(args)-1], "m/")+"/se_breaks_test.go"], "/r/"))
		_, text, _ := strings.Cut(string(b), "sejson.Unmarshal([]byte(")
		q, _ := strconv.QuotedPrefix(text)
		q, _ = strconv.Unquote(q)
		var plan mutatePlan
		if err := json.Unmarshal([]byte(q), &plan); err != nil {
			t.Fatal(err)
		}
		plans = append(plans, plan)
		ran := mutateRan{Known: map[string]mutateTest{"TestB": {Ms: 1, Passes: true, Reaches: reaches}}, Tried: map[string]string{}}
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

// editing is a programs door where a file is edited at the end of a run.
type editing struct {
	sio.Programs
	edit func()
}

func (e editing) Sealed(name string, args []string, stdin string) (sio.Result, error) {
	defer e.edit()
	return e.Programs.Sealed(name, args, stdin)
}

// An edit while the breaks are tried keeps no try of the old code for the new one: the tests of each package run again.
func TestMutateKeepsTheContentItTried(t *testing.T) {
	x, tree, plans := breakWorld(t, []int{1, 2, 3}, []int{2})
	door := x.Programs
	door.(*programs.Fake).Teach(programs.Line("go", goListArgs()), sio.Result{Stdout: strings.Replace(goList,
		`"Deps": ["m/a [m/a.test]", "testing"]`, `"Deps": ["m/a [m/a.test]", "m/c", "testing"]`, 1)}) // a's tests build from c too
	x.Programs = editing{door, func() {
		_ = tree.Seed("c/c.go", []byte("package c\n\nfunc Old() int { return 1 }\n\nfunc New(n int) int {\n\tif n > 2 {\n\t\treturn 2\n\t}\n\treturn 1\n}\n"))
	}}
	if _, err := Mutate(x, AskAll(), []string{"c/c.go"}); err != nil || len(*plans) != 2 {
		t.Fatalf("%v, %d runs; want one for a and one for b", err, len(*plans))
	}
	x.Programs = door
	if _, err := Mutate(x, AskAll(), []string{"c/c.go"}); err != nil || len(*plans) != 4 {
		t.Errorf("the new code: %v, %d runs in all; want both again", err, len(*plans))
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
