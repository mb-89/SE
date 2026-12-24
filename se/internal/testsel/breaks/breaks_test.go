package breaks

import (
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Each kind of break goes in where it belongs, no line moves, and a function that gives nothing anyway has none.
func TestBreaksOfEachKind(t *testing.T) {
	src := "package a\n\nfunc (w *W[T]) Big(n int) (bool, error) {\n\tw.mu.Lock()\n\tnote(n)\n\tif n > 3 {\n\t\treturn true, nil\n\t}\n" +
		"\tswitch {\n\tcase n < 0:\n\t\tnote(0)\n\t}\n\treturn false, nil\n}\n\nfunc none() error { return nil }\n\nfunc ok() bool { return f() }\n\n" +
		"func hidden(state state.X) state.X { return state }\n\nfunc (w *W[T]) keep(r R) {\n\tw.at = r.tip\n\tw.by[\"a\"], r.n = 1, 2\n\tn := 1\n\tn = 2\n\tw.in(R{Clock: r.Clock, Root: n})\n}\n"
	all, out, err := Of(map[string][]byte{"a/a.go": []byte(src)}, nil)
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
		_, less, _ := Of(map[string][]byte{"a/a.go": []byte(src)}, map[string]bool{b.ID: true})
		if s := string(less["a/a.go"]); strings.Contains(s, "seBreak("+strconv.Itoa(b.N)+")") || strings.Count(s, "seBreak(") != len(all)-1 {
			t.Errorf("without %s:\n%s", b.ID, s)
		}
	}
}
