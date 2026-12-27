package testsel

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"strings"
	"testing"

	"se/internal/io/vcs"
)

// testCode gives a test file of the package: the imports, and pairs of the name and the body of a test.
func testCode(pkg, imports string, tests ...string) string {
	var b strings.Builder
	b.WriteString("package " + pkg + "\n\nimport (\n\t\"testing\"\n")
	for _, i := range strings.Fields(imports) {
		b.WriteString("\t\"" + i + "\"\n")
	}
	b.WriteString(")\n")
	for i := 0; i < len(tests); i += 2 {
		b.WriteString("\nfunc " + tests[i] + "(t *testing.T) { " + tests[i+1] + " }\n")
	}
	return b.String()
}

// The ways that Go hides a use (CK3.1 S3a to S3g): each edit has to select the test that would see it, and no other.
func TestAHiddenUseCounts(t *testing.T) {
	const door = "package door\n\ntype File string\n\ntype Files interface{ Read(p string) File }\n\nfunc Load(f Files) File { return f.Read(\"a\") }\n"
	const disk = "package disk\n\nimport (\n\t\"m/door\"\n)\n\ntype Real struct{}\n\nfunc (Real) Read(p string) door.File { return door.File(p) }\n"
	for _, c := range []struct {
		what  string
		code  map[string]string
		file  string
		edit  []string // pairs of the old and the new text; none: the file goes
		more  map[string]string
		wants []string
	}{
		{"an interface with a type of its package, which has tests of its own", map[string]string{"door/door.go": door, "door/in_test.go": testCode("door", "", "TestIn", "t.Log(File(\"\"))"),
			"disk/disk.go": disk, "use/use_test.go": testCode("use", "m/disk m/door", "TestLoad", "t.Log(door.Load(disk.Real{}))", "TestNo", "")},
			"disk/disk.go", []string{"door.File(p)", "door.File(p + p)"}, nil, []string{"TestLoad"}},
		{"a fake in a test file of the package", map[string]string{"door/door.go": door,
			"door/in_test.go": testCode("door", "", "TestIn", "t.Log(Load(fake{}))", "TestNo", "") + "\ntype fake struct{}\n\nfunc (fake) Read(p string) File { return \"x\" }\n"},
			"door/in_test.go", []string{"return \"x\"", "return \"y\""}, nil, []string{"TestIn"}},
		{"another package under the same name", map[string]string{"one/r.go": "package r\n\nfunc G() int { return 1 }\n", "two/r.go": "package r\n\nfunc G() int { return 2 }\n",
			"use/use.go": "package use\n\nimport (\n\tr \"m/one\"\n)\n\nfunc F() int { return r.G() }\n\nfunc H() {}\n", "use/use_test.go": testCode("use", "", "TestF", "t.Log(F())", "TestH", "H()")},
			"use/use.go", []string{"m/one", "m/two"}, nil, []string{"TestF"}},
		{"an interface with no name", map[string]string{"a/a.go": "package a\n\ntype T struct{}\n\nfunc (T) Give() int { return 1 }\n",
			"u/u.go": "package u\n\nfunc F(x interface{ Give() int }) int { return x.Give() }\n", "u/u_test.go": testCode("u", "m/a", "TestF", "t.Log(F(a.T{}))", "TestNo", "t.Log(a.T{})")},
			"a/a.go", []string{"return 1", "return 2"}, nil, []string{"TestF"}},
		{"the Unwrap of an error", map[string]string{"a/a.go": "package a\n\ntype E struct{}\n\nfunc (E) Error() string { return \"\" }\n\nfunc (E) Unwrap() error { return nil }\n",
			"a/a_test.go": testCode("a", "", "TestE", "t.Log(is(E{}))", "TestNo", "") + "\nfunc is(e error) bool { return e == nil }\n"},
			"a/a.go", []string{"error { return nil }", "error { return E{} }"}, nil, []string{"TestE"}},
		{"a fake in an external test package", map[string]string{"p/p.go": "package p\n\ntype T int\n", "p/in_test.go": testCode("p", "", "TestIn", ""),
			"q/q.go":      "package q\n\nimport (\n\t\"m/p\"\n)\n\ntype Store interface{ Get() p.T }\n\nfunc Use(s Store) p.T { return s.Get() }\n",
			"p/x_test.go": testCode("p_test", "m/p m/q", "TestX", "t.Log(q.Use(fake{}))", "TestNo", "t.Log(p.T(1))") + "\ntype fake struct{}\n\nfunc (fake) Get() p.T { return 1 }\n"},
			"p/x_test.go", []string{"return 1", "return 2"}, nil, []string{"TestX"}},
		{"an interface with no name and a type of its package", map[string]string{"door/door.go": "package door\n\ntype File string\n\nfunc Load(f interface{ Read(p string) File }) File { return f.Read(\"a\") }\n",
			"door/in_test.go": testCode("door", "", "TestIn", ""), "disk/disk.go": disk, "use/use_test.go": testCode("use", "m/disk m/door", "TestLoad", "t.Log(door.Load(disk.Real{}))", "TestNo", "")},
			"disk/disk.go", []string{"door.File(p)", "door.File(p + p)"}, nil, []string{"TestLoad"}},
		{"an interface with a type parameter", map[string]string{"a/a.go": "package a\n\ntype Store[T any] interface{ All() []T }\n\nfunc Len[T any](s Store[T]) int { return len(s.All()) }\n\ntype Mem struct{}\n\nfunc (Mem) All() []int { return nil }\n",
			"a/a_test.go": testCode("a", "", "TestLen", "t.Log(Len[int](Mem{}))", "TestNo", "")}, "a/a.go", []string{"return nil", "return []int{1}"}, nil, []string{"TestLen"}},
		{"a method whose signature Go calls the same", map[string]string{"g/g.go": "package g\n\ntype T struct{}\n\ntype S interface {\n\tDo(f func(name string, b []byte), t *T, v any) int\n}\n\nfunc Use(s S) int { return s.Do(nil, nil, nil) }\n",
			"h/h.go":      "package h\n\nimport (\n\t\"m/g\"\n)\n\ntype Al = g.T\n\ntype Mem struct{}\n\nfunc (Mem) Do(f func(n string, _ []uint8), t *Al, v interface{}) int { return 1 }\n",
			"h/h_test.go": testCode("h_test", "m/g m/h", "TestUse", "t.Log(g.Use(h.Mem{}))", "TestNo", "")}, "h/h.go", []string{"return 1", "return 2"}, nil, []string{"TestUse"}},
		{"a new constant, and a table of rows", map[string]string{"a/a.go": "package a\n\ntype M int\n\nconst (\n\tOff M = 1\n\tOn  M = 2\n)\n\nvar rows = []*struct {\n\tm    M\n\tname string\n}{{Off, \"off\"}, {On, \"on\"}}\n\nfunc Name() string { return rows[0].name }\n\ntype P struct{ A, B M }\n\nvar ps = []*P{{A: Off, B: On}}\n\nfunc One() *P { return ps[0] }\n",
			"a/a_test.go": testCode("a", "", "TestName", "t.Log(Name())", "TestOne", "t.Log(One())")}, "a/a.go", []string{"\tOn  M = 2\n", "\tOn  M = 2\n\tNew M = 3\n"}, nil, []string{"TestName"}},
		{"a new constant that the list names too, and a list of two out of five", map[string]string{"a/a.go": "package a\n\ntype M int\n\nconst (\n\tA M = 1\n\tB M = 2\n\tC M = 3\n\tD M = 4\n\tE M = 5\n)\n\nfunc All() []M { return []M{A, B, C, D, E} }\n\nfunc Old() bool { return len([]M{A, B}) == 2 }\n",
			"a/a_test.go": testCode("a", "", "TestAll", "t.Log(All())", "TestOld", "t.Log(Old())")}, "a/a.go", []string{"\tE M = 5\n", "\tE M = 5\n\tF M = 6\n"}, nil, []string{"TestAll"}},
		{"more new constants than old ones", map[string]string{"a/a.go": "package a\n\ntype M int\n\nconst (\n\tA M = 1\n\tB M = 2\n)\n\nfunc Name(m M) string {\n\tswitch m {\n\tcase A:\n\t\treturn \"a\"\n\tcase B:\n\t\treturn \"b\"\n\t}\n\treturn \"\"\n}\n",
			"a/a_test.go": testCode("a", "", "TestName", "t.Log(Name(A))")}, "a/a.go", []string{"\tB M = 2\n", "\tB M = 2\n\tC M = 3\n\tD M = 4\n\tE M = 5\n\tF M = 6\n"}, nil, []string{"TestName"}},
		{"a new line of a list with iota, above a constant that does not count", map[string]string{"a/a.go": "package a\n\nconst (\n\tA = iota\n\tB\n\tMax = 10\n)\n", "a/a_test.go": testCode("a", "", "TestMax", "t.Log(Max)")},
			"a/a.go", []string{"\tB\n", "\tB\n\tC\n"}, nil, nil},
		{"an assertion above a call at the start", map[string]string{"a/a.go": "package a\n\ntype T struct{}\n\nfunc reg(int) int { return 1 }\n\nvar _ = reg(1)\n", "a/a_test.go": testCode("a", "", "TestA", "")},
			"a/a.go", []string{"var _ = reg", "var _ any = T{}\n\nvar _ = reg"}, nil, nil},
		{"the C code of cgo", map[string]string{"a/a.go": "package a\n\n// int two() { return 2; }\nimport \"C\"\n\nfunc Two() int { return int(C.two()) }\n", "a/a_test.go": testCode("a", "", "TestTwo", "t.Log(Two())", "TestNo", "")},
			"a/a.go", []string{"return 2;", "return 3;"}, nil, []string{"TestTwo"}},
		{"an assertion above an init", map[string]string{"a/a.go": "package a\n\ntype T struct{}\n\nfunc init() { println(1) }\n", "a/a_test.go": testCode("a", "", "TestA", "")},
			"a/a.go", []string{"func init", "var _ any = T{}\n\nfunc init"}, nil, nil},
		{"a new constant, and a struct with two of its type", map[string]string{"a/a.go": "package a\n\ntype M int\n\nconst (\n\tOff M = 1\n\tOn  M = 2\n)\n\ntype P struct{ A, B M }\n\nfunc Two() P { return P{A: Off, B: On} }\n\nfunc One(i int) P {\n\tswitch i {\n\tcase 1:\n\t\treturn P{A: Off}\n\t}\n\treturn P{}\n}\n",
			"a/a_test.go": testCode("a", "", "TestTwo", "t.Log(Two(), One(1))")}, "a/a.go", []string{"\tOn  M = 2\n", "\tOn  M = 2\n\tNew M = 3\n"}, nil, nil},
		{"a constant that repeats a value", map[string]string{"a/a.go": "package a\n\nconst base = 1\n\nconst (\n\tA = base + iota\n\tB\n)\n\nconst (\n\tC = 5\n\tD\n)\n",
			"a/a_test.go": testCode("a", "", "TestA", "t.Log(A)", "TestB", "t.Log(B)", "TestC", "t.Log(C)", "TestD", "t.Log(D)")},
			"a/a.go", []string{"base = 1", "base = 2"}, nil, []string{"TestA", "TestB"}},
		{"the value that a constant repeats", map[string]string{"a/a.go": "package a\n\nconst (\n\tC = 5\n\tD\n)\n", "a/a_test.go": testCode("a", "", "TestC", "t.Log(C)", "TestD", "t.Log(D)", "TestNo", "")},
			"a/a.go", []string{"C = 5", "C = 6"}, nil, []string{"TestC", "TestD"}},
		{"a call at the start of the program", map[string]string{"a/a.go": "package a\n\nvar _ = reg(1)\n\nfunc reg(n int) int { return n }\n", "a/a_test.go": testCode("a", "", "TestA", ""), "b/b_test.go": testCode("b", "", "TestB", "")},
			"a/a.go", []string{"reg(1)", "reg(2)"}, nil, []string{"TestA"}},
		{"the first of two init", map[string]string{"a/a.go": "package a\n\nfunc init() { println(1) }\n\nfunc init() { println(2) }\n", "a/a_test.go": testCode("a", "", "TestA", "")},
			"a/a.go", []string{"func init() { println(1) }\n\n", ""}, nil, []string{"TestA"}},
		{"a comment beside two init", map[string]string{"a/a.go": "package a\n\nfunc init() { println(1) }\n\nfunc init() { println(2) }\n", "a/a_test.go": testCode("a", "", "TestA", "")},
			"a/a.go", []string{"func init() { println(2)", "// Two.\nfunc init() { println(2)"}, nil, nil},
		{"an init of the tests of a package", map[string]string{"a/a.go": "package a\n\nfunc F() {}\n", "a/a_test.go": testCode("a", "", "TestA", "") + "\nfunc init() { println(1) }\n",
			"b/b_test.go": testCode("b", "m/a", "TestB", "a.F()")}, "a/a_test.go", []string{"println(1)", "println(2)"}, nil, []string{"TestA"}},
		{"a TestMain that is gone", map[string]string{"a/a_test.go": testCode("a", "", "TestA", ""), "a/main_test.go": "package a\n\nimport (\n\t\"testing\"\n)\n\nfunc TestMain(m *testing.M) { m.Run() }\n"},
			"a/main_test.go", nil, nil, []string{"TestA"}},
		{"a bound file in a list of variables", map[string]string{"a/a.go": "package a\n\nvar (\n\t//go:embed a.txt\n\ttext string\n\n\tother = 1\n)\n\nfunc F() string { return text }\n\nfunc G() int { return other }\n",
			"a/a.txt": "a\n", "a/a_test.go": testCode("a", "", "TestF", "t.Log(F())", "TestG", "t.Log(G())")}, "a/a.txt", []string{"a", "b"}, nil, []string{"TestF"}},
		{"a list with the constants as values", map[string]string{"a/a.go": "package a\n\ntype M int\n\nconst (\n\tOff M = 1\n\tOn  M = 2\n)\n\nvar all = map[string]M{\"off\": Off, \"on\": On}\n\nfunc Of(s string) M { return all[s] }\n",
			"a/a_test.go": testCode("a", "", "TestOf", "t.Log(Of(\"on\"))", "TestOff", "t.Log(Off)")}, "a/a.go", []string{"\tOn  M = 2\n", "\tOn  M = 2\n\tNew M = 3\n"}, nil, []string{"TestOf"}},
		{"a file of its own folder that a test opens", map[string]string{"a/a_test.go": testCode("a", "", "TestA", "open(\"fix/d.json\")", "TestNo", "") + "\nfunc open(p string) {}\n", "a/fix/d.json": "[1]\n"},
			"a/fix/d.json", []string{"[1]", "[2]"}, nil, []string{"TestA"}},
		{"a function that only moved", map[string]string{"a/a.go": "package a\n\nfunc F() int { return 1 }\n\nfunc G() {}\n", "a/a_test.go": testCode("a", "", "TestF", "t.Log(F())")},
			"a/a.go", []string{"func F() int { return 1 }\n\n", ""}, map[string]string{"a/b.go": "package a\n\nfunc F() int { return 1 }\n"}, nil},
		{"a function that changed on the way", map[string]string{"a/a.go": "package a\n\nfunc F() int { return 1 }\n\nfunc G() {}\n", "a/a_test.go": testCode("a", "", "TestF", "t.Log(F())", "TestG", "G()")},
			"a/a.go", []string{"func F() int { return 1 }\n\n", ""}, map[string]string{"a/b.go": "package a\n\nfunc F() int { return 2 }\n"}, []string{"TestF"}},
		{"a field in an entry that was there", map[string]string{"a/x.yaml": "list:\n  - id: a\n  - id: b\n", "a/a.go": "package a\n\n//go:embed x.yaml\nvar text string\n\nfunc N() int {\n\tn := len(text)\n\treturn n\n}\n",
			"a/a_test.go": testCode("a", "", "TestN", "t.Log(N())")}, "a/x.yaml", []string{"- id: a\n", "- id: a\n    hidden: true\n"}, nil, []string{"TestN"}},
	} {
		t.Run(c.what, func(t *testing.T) {
			edits := map[string]string{c.file: ""}
			if len(c.edit) > 0 {
				if edits[c.file] = strings.Replace(c.code[c.file], c.edit[0], c.edit[1], 1); edits[c.file] == c.code[c.file] {
					t.Fatal("no change")
				}
			}
			for f, text := range c.more {
				edits[f] = text
			}
			if got := touchedBy(t, c.code, edits); !slices.Equal(got, append([]string{}, c.wants...)) {
				t.Errorf("ran %q, want %q", got, c.wants)
			}
		})
	}
}

// A generated list that gets the new constant with it changes for those only who ask for the whole of it.
func TestAGeneratedListGrows(t *testing.T) {
	old := "// Code generated by x. DO NOT EDIT.\n\npackage a\n\ntype M int\n\nconst (\n\tA M = 1\n\tB M = 2\n)\n\nfunc all() []M { return []M{A, B} }\n"
	code := map[string]string{"a/gen.go": old, "a/a.go": "package a\n\nfunc Has(m M) bool { return all()[0] == m }\n",
		"a/a_test.go": testCode("a", "", "TestHas", "t.Log(Has(A))", "TestAll", "t.Log(all())")}
	now := strings.NewReplacer("\tB M = 2\n", "\tB M = 2\n\tC M = 3\n", "{A, B}", "{A, B, C}").Replace(old)
	if got := touchedBy(t, code, map[string]string{"a/gen.go": now}); !slices.Equal(got, []string{"TestAll"}) {
		t.Errorf("ran %q", got)
	}
}

// Who asks for the whole of a data file: a test that calls a function to which nobody tells an entry, and which gives a
// list, a map or bytes made from it, also as a method of an object that was made from it, or in a function of the test.
func TestWhoAsksForTheWhole(t *testing.T) {
	code := map[string]string{"d/list.yaml": "- a\n", "d/d.go": "package d\n\nimport (\n\t_ \"embed\"\n\t\"strings\"\n)\n\n//go:embed list.yaml\nvar list string\n\ntype Reg struct{ all []string }\n\nfunc New() *Reg { return With(list) }\n\nfunc With(s string) *Reg { return &Reg{strings.Split(s, \"\\n\")} }\n\nfunc (r *Reg) Names() []string { return r.all }\n\nfunc (r *Reg) Has(n string) bool { return r.all[0] == n }\n\nfunc Lines() []string { return strings.Split(list, \"\\n\") }\n\nfunc Has(n string) bool { return strings.Contains(list, n) }\n",
		"u/u_test.go": testCode("u", "m/d", "TestLines", "t.Log(d.Lines())", "TestNames", "t.Log(d.New().Names())", "TestHelper", "t.Log(sorted())", "TestCount", "t.Log(count())", "TestVar", "t.Log(all)", "TestOne", "t.Log(d.Has(\"a\"))", "TestOneOf", "t.Log(d.New().Has(\"a\"))") +
			"\nvar all = d.Lines()\n\nfunc count() int { return len(d.Lines()) }\n\nfunc sorted() []string { return d.With(\"x\").Names()[:len(d.Lines())] }\n"}
	got := touchedBy(t, code, map[string]string{"d/list.yaml": "- a\n- b\n"})
	if slices.Sort(got); !slices.Equal(got, []string{"TestCount", "TestHelper", "TestLines", "TestNames", "TestVar"}) {
		t.Errorf("ran %q", got)
	}
}

// What is an added entry, and what changes one that was there.
func TestAddedEntries(t *testing.T) {
	for _, c := range []struct {
		what, file, old, now string
		want                 bool
	}{
		{"an element of a list", "a.yaml", "short: a\nlist:\n  - id: a\n", "short: a\nlist:\n  - id: b\n  - id: a\n", true},
		{"a list that was not there", "a.yaml", "short: a\n", "short: a\nlist:\n  - id: a\n", true},
		{"a setting", "a.yaml", "short: a\n", "short: a\nlong: b\n", false},
		{"a changed element", "a.yaml", "list:\n  - id: a\n", "list:\n  - id: b\n", false},
		{"an element of a list in an entry", "a.yaml", "list:\n  - {id: a, args: [a]}\n", "list:\n  - {id: a, args: [a, b]}\n", false},
		{"a field with a map in an entry", "a.yaml", "x-1:\n  text: a\n", "x-1:\n  text: a\n  more: {b: 1}\n", false},
		{"an entry by its key", "a.yaml", "all:\n  x-1: {text: a}\n", "all:\n  x-1: {text: a}\n  x-2: {text: b}\n", true},
		{"a second document", "a.yaml", "a: 1\n---\nb: 1\n", "a: 1\n---\nb: 2\n", false},
		{"the second of two equal documents", "a.yaml", "a: 1\n---\na: 1\n", "a: 1\n---\na: 2\n", false},
		{"no number", "a.yaml", ".nan\n", ".nan\n", false},
		{"a second block of a name", "a.cue", "#A: {\n\tx: 1\n}\n", "#A: {\n\tx: 1\n}\n#A: {\n\ty: 1\n}\n", false},
		{"more of a block", "a.cue", "#A: {\n\tx: 1\n}\n", "#A: {\n\tx: 1\n}\n#A: b: {\n\ty: 1\n}\n", false},
		{"a block with its name in quotes", "a.cue", "A: {\n\tx: 1\n}\n", "A: {\n\tx: 1\n}\n\"A\": {\n\ty: 1\n}\n", false},
		{"a block that the other makes optional", "a.cue", "A: {\n\tx: 1\n}\n", "A: {\n\tx: 1\n}\nA?: {\n\ty: 1\n}\n", false},
		{"one more name in a block", "a.cue", "#v: \"a\": {\n\tx: 1\n}\n", "#v: \"a\": {\n\tx: 1\n}\n#v: \"b\": {\n\tx: 1\n}\n", true},
		{"json", "a.json", "[1]", "[1, 2]", true},
		{"a block at the top", "a.cue", "#A: {\n\tx: 1\n}\n", "#A: {\n\tx: 1\n}\n#B: {\n\ty: 1\n}\n", true},
		{"a line in a block", "a.cue", "#A: {\n\tx: 1\n}\n", "#A: {\n\tx: 1\n\ty: {z: int}\n}\n", false},
		{"a block among blocks", "a.cue", "#A: {\n\t\"a\": {\n\t\tx: 1\n\t}\n}\n", "#A: {\n\t\"a\": {\n\t\tx: 1\n\t}\n\t\"b\": {\n\t\tx: 1\n\t}\n}\n", true},
		{"a comment", "a.cue", "#A: {\n\tx: 1\n}\n", "// A.\n#A: {\n\tx: 1\n}\n", true},
	} {
		if got := entriesOnly(c.file, []byte(c.old), []byte(c.now)); got != c.want {
			t.Errorf("%s: %v", c.what, got)
		}
	}
}

// A package that does not satisfy an interface any more is compiled, though no test of it runs.
func TestAnUserThatDoesNotCompileIsNamed(t *testing.T) {
	x, tree := codeWorld(t, map[string]string{"seam/seam.go": "package seam\n\ntype S interface{ A() }\n",
		"cg/cg.go": "package cg\n\nimport (\n\t\"m/seam\"\n)\n\ntype impl struct{}\n\nfunc (impl) A() {}\n\nvar _ seam.S = impl{}\n", "no/no.go": "package no\n"})
	_ = tree.Seed("seam/seam.go", []byte("package seam\n\ntype S interface{ A(); B() }\n"))
	if _, err := SelectAsk(x, AskAll(), "HEAD", []string{"seam/seam.go"}, "t"); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(sealedOf(x), "\n"); !strings.Contains(got, "m/cg") || strings.Contains(got, "m/no") {
		t.Errorf("compiled: %q", got)
	}
}

// A contract holds when some of its tests ran and passed and the change does not touch the others.
func TestAPartOfAContractHolds(t *testing.T) {
	code := map[string]string{"c/module.yaml": "template: manifest/1\nelement: c\n", "c/c.go": "package c\n\nfunc Shown() int { return 1 }\n\nfunc Other() int { return 1 }\n",
		"c/contract_test.go": "package c\n\nimport \"testing\"\n\nfunc TestShown(t *testing.T) { t.Log(Shown()) }\n\nfunc TestOther(t *testing.T) { t.Log(Other()) }\n",
		"u/u_test.go":        "package u\n\nimport (\n\t\"testing\"\n\n\t\"m/c\"\n)\n\nfunc TestA(t *testing.T) { t.Log(c.Shown()) }\n"}
	now := strings.Replace(code["c/c.go"], "Shown() int { return 1 }", "Shown() int { return 2 }", 1)
	if got := touchedBy(t, code, map[string]string{"c/c.go": now}); !slices.Equal(got, []string{"TestShown"}) {
		t.Errorf("ran %q", got)
	}
	// what the contract expects changed with the code, in a helper: the user runs. A helper that is new changes nothing.
	const help = "package c\n\nconst want = 1\n"
	code["c/help_test.go"], code["c/contract_test.go"] = help, strings.Replace(code["c/contract_test.go"], "t.Log(Shown())", "t.Log(Shown() == want)", 1)
	for text, want := range map[string][]string{strings.Replace(help, "1", "2", 1): {"TestA", "TestShown"}, help + "\nconst more = 1\n": {"TestShown"}} {
		got := touchedBy(t, code, map[string]string{"c/c.go": now, "c/help_test.go": text})
		if slices.Sort(got); !slices.Equal(got, want) {
			t.Errorf("%q: ran %q", text, got)
		}
	}
}

// The hook knows what the edits before this one use: the first makes a call, the second changes what it calls. Also when a
// commit lies between, and when the caller or the test is new.
func TestTheHookKnowsTheEditsBefore(t *testing.T) {
	const b, changed = "package b\n\nfunc G() int { return 1 }\n\nfunc H() int { return 1 }\n", "package b\n\nfunc G() int { return 1 }\n\nfunc H() int { return 2 }\n"
	head := "package a\n\nimport (\n\t\"m/b\"\n)\n\nfunc F() int { return b.G()"
	inTest := "package a\n\nimport (\n\t\"testing\"\n\n\t\"m/b\"\n)\n\nfunc TestF(t *testing.T) { t.Log(F(), b.G()) }\n"
	for _, c := range []struct {
		what, file, text string
		commit           bool
	}{
		{"a call", "a/a.go", head + " + b.H() }\n", false},
		{"a commit between", "a/a.go", head + " + b.H() }\n", true},
		{"a new function", "a/a.go", head + " + n() }\n\nfunc n() int { return b.H() }\n", false},
		{"a new init", "a/a.go", head + " }\n\nfunc init() { println(b.H()) }\n", true},
		{"a new test", "a/a_test.go", inTest + "\nfunc TestH(t *testing.T) { t.Log(b.H()) }\n", false},
	} {
		x, tree := codeWorld(t, map[string]string{"a/a.go": head + " }\n", "b/b.go": b, "a/a_test.go": inTest})
		kept := new(Kept)
		_ = tree.Seed("b/b.go", []byte(strings.Replace(b, "return 1", "return 3", 1)))
		pending(kept, x, "b/b.go") // the hook reads the source
		_ = tree.Seed(c.file, []byte(c.text))
		if n := len(pending(kept, x, c.file)); n != 1 {
			t.Errorf("%s, the first edit: %d findings", c.what, n)
		}
		if c.commit {
			if _, err := x.VCS.(*vcs.Fake).CommitAll("between", false); err != nil {
				t.Fatal(err)
			}
		}
		_ = tree.Seed("b/b.go", []byte(changed))
		if n := len(pending(kept, x, "b/b.go")); n == 0 {
			t.Errorf("%s, the second edit: no finding", c.what)
		}
	}
}

// Code that Go refuses is read too, and a type can hold itself there.
func TestATypeInItself(t *testing.T) {
	code := map[string]string{"a/a.go": "package a\n\ntype T interface{ M() interface{ T } }\n\ntype R struct{}\n\nfunc (R) M() interface{ T } { return nil }\n\nfunc F(t T) any { return t.M() }\n",
		"a/a_test.go": testCode("a", "", "TestF", "t.Log(F(R{}))")}
	if got := touchedBy(t, code, map[string]string{"a/a.go": strings.Replace(code["a/a.go"], "return t.M()", "return nil", 1)}); !slices.Equal(got, []string{"TestF"}) {
		t.Errorf("ran %q", got)
	}
}

// Two types have the same text just when Go calls them identical, for a package is read twice.
func TestTypesOfOneText(t *testing.T) {
	const src = `package a

type T struct{ x int }
type U struct{ x int }
type Al = T
type G[P any] struct{ p P }
type B[P any] = G[P]

var (
	_ any
	_ interface{}
	_ error
	_ interface{ Error() string }
	_ interface{ Error() (text string) }
	_ interface { error; Is(error) bool }
	_ interface { Is(e error) bool; Error() string }
	_ byte
	_ uint8
	_ rune
	_ int32
	_ *T
	_ *Al
	_ *U
	_ struct{ x int }
	_ struct{ x int "tag" }
	_ struct{ T }
	_ struct{ T T }
	_ func(a, b int) (n int)
	_ func(int, int) int
	_ func(int, []int) int
	_ func(int, ...int) int
	_ func(func(name string) []byte)
	_ func(func(string) []uint8)
	_ map[string][]any
	_ map[string][]interface{}
	_ chan int
	_ <-chan int
	_ chan<- int
	_ [2]int
	_ [3]int
	_ []int
	_ G[int]
	_ B[int]
	_ G[string]
)`
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "a.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	if _, err := new(types.Config).Check("m/a", fset, []*ast.File{f}, &info); err != nil {
		t.Fatal(err)
	}
	var all []types.Type
	for _, s := range f.Decls[len(f.Decls)-1].(*ast.GenDecl).Specs {
		all = append(all, info.Types[s.(*ast.ValueSpec).Type].Type)
	}
	text := func(t types.Type) string {
		var b strings.Builder
		if !typeText(&b, t) {
			return ""
		}
		return b.String()
	}
	for _, a := range all {
		for _, b := range all {
			if same := text(a) == text(b); text(a) == "" || same != types.Identical(a, b) {
				t.Errorf("%s and %s: the same text: %v (%s, %s)", a, b, same, text(a), text(b))
			}
		}
	}
}
