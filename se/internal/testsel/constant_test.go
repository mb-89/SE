package testsel

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

// A type with two constants, and a switch over both.
const constSwitch = "\nfunc Name(m M) string {\n\tswitch m {\n\tcase Off:\n\t\treturn \"off\"\n\tcase On:\n\t\treturn \"on\"\n\t}\n\treturn \"\"\n}\n"

const constHead = "package a\n\ntype M int\n\nconst (\n\tOff M = 1\n\tOn  M = 2\n)\n"

// F29.b, CK3.1 S3d: a new constant touches each switch and each list over its type that names at least half of the old ones.
func TestANewConstant(t *testing.T) {
	name := testCode("a", "", "TestName", "t.Log(Name(On))")
	one := map[string]string{"a/a.go": constHead + constSwitch, "a/a_test.go": name}
	four := "package a\n\ntype M int\n\nconst (\n\tA M = iota\n\tB\n\tC\n\tD\n)\n"
	fourMore := strings.Replace(four, "\tD\n", "\tD\n\tE\n", 1)
	both := func(body string) map[string]string {
		return map[string]string{"a/a.go": four, "a/b.go": "package a\n\n" + body, "a/a_test.go": testCode("a", "", "TestF", "t.Log(F(A))")}
	}
	const sw = "func F(m M) int {\n\tswitch m {\n\tcase %:\n\t\treturn 1\n\t}\n\treturn 0\n}\n"
	add := func(s string) map[string]string { return map[string]string{"a/new.go": "package a\n\n" + s} }
	other := func(f, s string) map[string]string { return map[string]string{f: s} }
	two := func(m map[string]string, more ...string) map[string]string {
		out := map[string]string{}
		for k, v := range m {
			out[k] = v
		}
		for i := 0; i < len(more); i += 2 {
			out[more[i]] = more[i+1]
		}
		return out
	}
	for _, c := range []struct {
		what        string
		code, edits map[string]string
		want        []string
	}{
		{"typed", one, add("const New M = 3\n"), []string{"TestName"}},
		{"conversion", one, add("const New = M(3)\n"), []string{"TestName"}},
		{"inferred: On + 1", one, add("const New = On + 1\n"), []string{"TestName"}},
		{"inferred: Off | On", one, add("const New = Off | On\n"), []string{"TestName"}},
		{"inferred: = On", one, add("const New = On\n"), []string{"TestName"}},
		{"inferred: M(1) << 3", one, add("const New = M(1) << 3\n"), []string{"TestName"}},
		{"second of a line", one, add("const X, New = 7, M(3)\n"), []string{"TestName"}},
		{"alias type", two(one, "a/al.go", "package a\n\ntype Al = M\n"), add("const New Al = 3\n"), []string{"TestName"}},
		{"blank", one, add("const _ M = 3\n"), nil},
		{"in a new file, continued iota", one, add("const (\n\tP M = iota + 3\n\tQ\n)\n"), []string{"TestName"}},
		{"other package", two(one, "b/b.go", "package b\n\nimport (\n\t\"m/a\"\n)\n\nfunc G(a.M) {}\n"), other("b/n.go", "package b\n\nimport (\n\t\"m/a\"\n)\n\nconst New a.M = 3\n"), []string{"TestName"}},
		{"other package, import with a name", two(one, "b/b.go", "package b\n\nimport (\n\t\"m/a\"\n)\n\nfunc G(a.M) {}\n"), other("b/n.go", "package b\n\nimport (\n\tq \"m/a\"\n)\n\nconst New q.M = 3\n"), []string{"TestName"}},
		{"other package, same name as an old one", two(one, "b/b.go", "package b\n\nimport (\n\t\"m/a\"\n)\n\nfunc G(a.M) {}\n"), other("b/n.go", "package b\n\nimport (\n\t\"m/a\"\n)\n\nconst On a.M = 3\n"), []string{"TestName"}},
		{"type of the same name in another folder a", two(one, "x/a/a.go", "package a\n\ntype M int\n", "b/b.go", "package b\n\nimport (\n\t\"m/x/a\"\n)\n\nfunc G(a.M) {}\n"), other("b/n.go", "package b\n\nimport (\n\t\"m/x/a\"\n)\n\nconst New a.M = 3\n"), nil},
		{"constant in a test file", one, other("a/n_test.go", "package a\n\nconst bad M = 99\n"), []string{"TestName"}},
		{"two types", map[string]string{"a/a.go": constHead + constSwitch + "\ntype N int\n\nconst (\n\tX N = 1\n\tY N = 2\n)\n\nfunc Of(n N) int {\n\tswitch n {\n\tcase X, Y:\n\t\treturn 1\n\t}\n\treturn 0\n}\n", "a/a_test.go": testCode("a", "", "TestName", "t.Log(Name(On))", "TestOf", "t.Log(Of(X))")},
			add("const New M = 3\n\nconst Z N = 3\n"), []string{"TestName", "TestOf"}},
		{"two types, one new constant", map[string]string{"a/a.go": constHead + constSwitch + "\ntype N int\n\nconst (\n\tX N = 1\n\tY N = 2\n)\n\nfunc Of(n N) int {\n\tswitch n {\n\tcase X, Y:\n\t\treturn 1\n\t}\n\treturn 0\n}\n", "a/a_test.go": testCode("a", "", "TestName", "t.Log(Name(On))", "TestOf", "t.Log(Of(X))")},
			add("const Z N = 3\n"), []string{"TestOf"}},
		{"two types, constants in one block", map[string]string{"a/a.go": constHead + constSwitch + "\ntype N int\n\nconst (\n\tX N = 1\n\tY N = 2\n)\n\nfunc Of(n N) int {\n\tswitch n {\n\tcase X, Y:\n\t\treturn 1\n\t}\n\treturn 0\n}\n", "a/a_test.go": testCode("a", "", "TestName", "t.Log(Name(On))", "TestOf", "t.Log(Of(X))")},
			add("const (\n\tNew M = 3\n\tK = 5\n\tZ N = 3\n)\n"), []string{"TestName", "TestOf"}},
		{"iota in the middle", both(strings.Replace(sw, "%", "A, B", 1)), other("a/a.go", strings.Replace(four, "\tC\n", "\tNew\n\tC\n", 1)), []string{"TestF"}},
		{"iota in the middle, a switch of the last one only", both("func F(m M) int { return int(D) }\n"), other("a/a.go", strings.Replace(four, "\tC\n", "\tNew\n\tC\n", 1)), []string{"TestF"}},
		{"half of four, with two new ones of which the switch names one", both(strings.Replace(sw, "%", "A, B", 1)), two(other("a/a.go", strings.Replace(four, "\tD\n", "\tD\n\tE\n\tG\n", 1)),
			"a/b.go", "package a\n\n"+strings.Replace(sw, "%", "A, B, E", 1), "a/c_test.go", testCode("a", "", "TestNew", "")), []string{"TestF", "TestNew"}},
		{"a time of Go's library", map[string]string{"a/a.go": "package a\n\nimport (\n\t\"time\"\n)\n\nconst (\n\tA time.Duration = 1\n\tB time.Duration = 2\n)\n\nfunc All() []time.Duration { return []time.Duration{A, B} }\n", "a/a_test.go": testCode("a", "", "TestAll", "t.Log(All())")},
			other("a/n.go", "package a\n\nimport (\n\t\"time\"\n)\n\nconst C time.Duration = 3\n"), nil},
		{"a case in brackets", both(strings.Replace(sw, "%", "(A), (B)", 1)), other("a/a.go", fourMore), []string{"TestF"}},
		{"a constant inside a function", both(strings.Replace(strings.Replace(sw, "%", "A, L", 1), "\tswitch", "\tconst L M = 9\n\tswitch", 1)), other("a/a.go", fourMore), nil},
		{"half of four", both(strings.Replace(sw, "%", "A, B", 1)), other("a/a.go", fourMore), []string{"TestF"}},
		{"a quarter of four", both(strings.Replace(sw, "%", "A", 1)), other("a/a.go", fourMore), nil},
		{"a quarter of four, three new", both(strings.Replace(sw, "%", "A", 1)), other("a/a.go", strings.Replace(four, "\tD\n", "\tD\n\tE\n\tG\n\tH\n", 1)), nil},
		{"two switches of a quarter in one function", both("func F(m M) int {\n\tswitch m {\n\tcase A:\n\t\treturn 1\n\t}\n\tswitch m + 1 {\n\tcase B:\n\t\treturn 2\n\t}\n\treturn 0\n}\n"), other("a/a.go", fourMore), nil},
		{"two lists with one each, in one function", both("func F(m M) []M {\n\tif m == A {\n\t\treturn []M{A}\n\t}\n\treturn []M{B}\n}\n"), other("a/a.go", fourMore), nil},
		{"rows whose lists have one each", both("var rows = []struct {\n\tn string\n\tw []M\n}{{\"a\", []M{A}}, {\"b\", []M{B}}}\n\nfunc F(m M) int { return len(rows[m].w) }\n"), other("a/a.go", fourMore), nil},
		{"case m == A", both("func F(m M) int {\n\tswitch {\n\tcase m == A, m == B:\n\t\treturn 1\n\t}\n\treturn 0\n}\n"), other("a/a.go", fourMore), nil},
		{"case int(A)", both("func F(m M) int {\n\tswitch int(m) {\n\tcase int(A), int(B):\n\t\treturn 1\n\t}\n\treturn 0\n}\n"), other("a/a.go", fourMore), nil},
		{"list of one of one", map[string]string{"a/a.go": "package a\n\ntype M int\n\nconst A M = 1\n\nfunc All() []M { return []M{A} }\n", "a/a_test.go": testCode("a", "", "TestAll", "t.Log(All())")}, add("const B M = 2\n"), nil},
		{"brand new type", one, add("type Z int\n\nconst (\n\tZ1 Z = 1\n\tZ2 Z = 2\n)\n\nfunc OfZ(z Z) int {\n\tswitch z {\n\tcase Z1:\n\t\treturn 1\n\t}\n\treturn 0\n}\n"), nil},
		{"generated list names one of two new ones, and one of five old", map[string]string{"a/a.go": strings.Replace(fourMore, "a\n", "a\n", 1), "a/gen.go": "// Code generated by x. DO NOT EDIT.\n\npackage a\n\nvar some = []M{A, B}\n", "a/h.go": "package a\n\nfunc F(m M) bool { return some[0] == m }\n", "a/a_test.go": testCode("a", "", "TestF", "t.Log(F(A))")},
			map[string]string{"a/new.go": "package a\n\nconst (\n\tN1 M = 11\n\tN2 M = 12\n)\n", "a/gen.go": "// Code generated by x. DO NOT EDIT.\n\npackage a\n\nvar some = []M{A, B, N1}\n"}, nil},
	} {
		t.Run(c.what, func(t *testing.T) {
			if got := touchedBy(t, c.code, c.edits); !slices.Equal(got, append([]string{}, c.want...)) {
				t.Errorf("ran %q, want %q", got, c.want)
			}
		})
	}
}

// Two files bring a new constant that one switch does not know: the passing contract of one stops the change of its own
// file only.
func TestANewConstantInTwoModules(t *testing.T) {
	code := map[string]string{"c/module.yaml": "template: manifest/1\nelement: c\n", "c/c.go": strings.Replace(constHead+constSwitch, "package a", "package c", 1),
		"c/contract_test.go": testCode("c", "", "TestContract", "t.Log(Name(On))"),
		"d/d.go":             "package d\n\nimport (\n\t\"m/c\"\n)\n\nfunc G(c.M) {}\n",
		"u/u.go":             "package u\n\nimport (\n\t\"m/c\"\n)\n\nfunc F() string { return c.Name(c.On) }\n",
		"u/u_test.go":        testCode("u", "", "TestU", "t.Log(F())")}
	inC := "package c\n\nconst New M = 3\n"
	inD := "package d\n\nimport (\n\t\"m/c\"\n)\n\nconst New2 c.M = 4\n"
	for _, c := range []struct {
		edits map[string]string
		want  []string
	}{
		{map[string]string{"c/n.go": inC}, []string{"TestContract"}},
		{map[string]string{"d/n.go": inD}, []string{"TestContract", "TestU"}},
		{map[string]string{"c/n.go": inC, "d/n.go": inD}, []string{"TestContract", "TestU"}},
	} {
		if got := touchedBy(t, code, c.edits); !slices.Equal(got, c.want) {
			t.Errorf("%v: ran %q, want %q", c.edits, got, c.want)
		}
	}
}

// The hook after an edit knows the type of a new constant.
func TestTheHookKnowsTheTypeOfANewConstant(t *testing.T) {
	x, tree := codeWorld(t, map[string]string{"a/a.go": constHead + constSwitch, "b/b.go": "package b\n\nimport (\n\t\"m/a\"\n)\n\nfunc G(a.M) {}\n", "a/n.go": "package a\n"})
	plain, _, dirs, err := goPackages(x, ".")
	if err != nil {
		t.Fatal(err)
	}
	r, _, err := readModel(x, ".", plain, dirs, compiled{})
	if err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("a/n.go", []byte("package a\n\nconst (\n\tA M = iota + 3\n\tB\n)\n\nconst X, C = 7, M(3)\n\nconst D = On + 1\n\nconst _ M = 9\n"))
	_ = tree.Seed("b/b.go", []byte("package b\n\nimport (\n\tq \"m/a\"\n)\n\nconst E q.M = 5\n\nconst Other = 1\n\nfunc G(q.M) {}\n"))
	g := r.g
	now, err := r.now(x, []string{"a/n.go", "b/b.go"}, plain, dirs)
	if err != nil {
		t.Fatal(err)
	}
	got := slices.Sorted(maps.Keys(now.consts["m/a.M"]))
	if want := []string{"m/a.A", "m/a.B", "m/a.C", "m/a.D", "m/a.Off", "m/a.On", "m/b.E"}; !slices.Equal(got, want) {
		t.Errorf("the constants %q, want %q", got, want)
	}
	if n := len(g.consts["m/a.M"]); n != 2 {
		t.Errorf("the kept graph has %d constants, want 2", n)
	}
}
