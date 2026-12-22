package errshape

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// found gives the places of the planted file p as "line: miss, miss".
func found(p, src string) []string {
	declared := func(id string) bool { return id == "hub.port-taken" }
	consts := func(pkg, name string) (string, bool) {
		v, ok := map[string]string{" PortTaken": "hub.port-taken", "se/internal/hub PortTaken": "hub.port-taken",
			"se/internal/hub Old": "hub.old"}[pkg+" "+name]
		return v, ok
	}
	var out []string
	for _, x := range Find(p, []byte(src), Project{Declared: declared, Constant: consts, Doors: Doors(p, []byte(src))}) {
		out = append(out, fmt.Sprintf("%d: %s", x.Line, strings.Join(x.Misses, ", ")))
	}
	return out
}

func check(t *testing.T, name, p, src string, want ...string) {
	t.Helper()
	if got := found(p, src); !slices.Equal(got, want) {
		t.Errorf("%s: %q; want %q", name, got, want)
	}
}

// ER1.0 T1, new 6.5 sentence: a planted refusal with an ID and no remedy gives one err.shape finding at its line.
func TestPlantedErrorWithoutRemedy(t *testing.T) {
	const head = "package plant\n\nimport \"se/internal/msg\"\n\n"
	check(t, "keyed", "internal/plant/p.go", head+"var e = &msg.Refusal{ID: \"hub.port-taken\", Cause: \"c\"}\n", "5: no remedy")
	check(t, "an empty remedy", "internal/plant/p.go", head+"var e = &msg.Refusal{ID: \"hub.port-taken\", Remedy: \" \"}\n", "5: no remedy")
	check(t, "by position", "internal/plant/p.go", head+"var e = msg.Refusal{\"hub.port-taken\", \"c\", \"e\", \"\", \"\", nil}\n", "5: no remedy")
	check(t, "in a list, with no type of its own", "internal/plant/p.go",
		head+"var e = []*msg.Refusal{\n\t{ID: \"hub.port-taken\", Remedy: \"r\"},\n\t{ID: \"hub.port-taken\"},\n}\n", "7: no remedy")
	check(t, "inside package msg", "se/internal/msg/p.go", "package msg\n\nvar e = Refusal{ID: \"hub.port-taken\"}\n", "3: no remedy")
	check(t, "whole", "internal/plant/p.go", head+"var e = &msg.Refusal{ID: \"hub.port-taken\", Cause: \"c\", Remedy: \"r\"}\n")
}

// ER1.0 T2, new 6.5 sentence: a planted cli.Refuse with no ID, and a refusal with an undeclared ID, each give one
// err.shape finding.
func TestErrorWithoutID(t *testing.T) {
	const head = "package plant\n\nimport (\n\t\"se/internal/cli\"\n\tm \"se/internal/msg\"\n\t\"se/internal/hub\"\n)\n\n"
	for name, c := range map[string]struct{ code, want string }{
		"an empty ID":               {`var a = cli.Refuse("", "c", "r")`, "no ID"},
		"before the ID came first":  {`var a = cli.Refuse("c", "r")`, "no ID"},
		"a failure":                 {`var a = cli.Fail("", "c", "")`, "no ID, no remedy"},
		"all at once without an ID": {`var a = cli.RefuseAll("", "stop", "r", nil)`, "no ID"},
		"no field ID":               {`var a = m.Refusal{Cause: "c", Remedy: "r"}`, "no ID"},
		"undeclared":                {`var a = m.Refusal{ID: "hub.new", Remedy: "r"}`, `the ID "hub.new", which no module.yaml declares`},
		"undeclared constant":       {`var a = cli.Refuse(hub.Old, "c", "r")`, `the ID "hub.old", which no module.yaml declares`},
		"declared":                  {`var a = cli.Refuse("hub.port-taken", "c", "r")`, ""},
		"constant of a package":     {`var a = cli.Refuse(hub.PortTaken, "c", "r")`, ""},
		"constant of its package":   {`var a = cli.Refuse(PortTaken, "c", "r")`, ""},
		"constant of its own file":  {"const here = \"hub.here\"; var a = cli.Refuse(here, \"c\", \"r\")", `the ID "hub.here", which no module.yaml declares`},
		"a variable":                {`func f(id, r string) { cli.Refuse(id, "c", r) }`, ""},
		"another Refuse":            {`var a = other.Refuse("", "c", "")`, ""},
	} {
		want := []string{"9: " + c.want}
		if c.want == "" {
			want = nil
		}
		check(t, name, "internal/plant/p.go", head+c.code+"\n", want...)
	}
	check(t, "inside package cli", "se/internal/cli/p.go", "package cli\n\nvar a = Refuse(\"\", \"c\", \"r\")\n", "3: no ID")
	check(t, "a package cli of another project", "app/cli/p.go", "package cli\n\nvar a = Refuse(\"\", \"c\", \"r\")\n")
}

// ER1.3, new 6.5 sentence: a refusal inside a list, with no type of its own, is an error place.
func TestRefusalInAListIsAPlace(t *testing.T) {
	const head = "package plant\n\nimport \"se/internal/msg\"\n\n"
	check(t, "a list", "internal/plant/p.go", head+"var e = []*msg.Refusal{{Cause: \"c\", Remedy: \"r\"}}\n", "5: no ID")
}

// ER1.3, new 6.5 sentence: a function or a closure that puts its parameter id into a refusal is a door, and each call of it
// is an error place: a planted call that hands over an undeclared ID gives one finding.
func TestHelperGivesNoID(t *testing.T) {
	const (
		head = "package plant\n\nimport (\n\t\"se/internal/cli\"\n\t\"se/internal/msg\"\n)\n\n"
		door = "func refuse(cause, id, remedy string) error { return &msg.Refusal{ID: id, Cause: cause, Remedy: remedy} }\n"
	)
	const bad = `the ID "hub.new", which no module.yaml declares`
	for name, c := range map[string]struct {
		code string
		want []string
	}{
		"an undeclared ID": {door + `var a = refuse("c", "hub.new", "r")`, []string{"9: " + bad}},
		"no ID, no remedy": {door + `var a = refuse("c", "", "")`, []string{"9: no ID, no remedy"}},
		"a declared ID":    {door + `var a = refuse("c", "hub.port-taken", "r")`, nil},
		"a method": {"type t struct{}\nfunc (t) fail(id string) cli.Answer { return cli.Fail(id, \"c\", \"r\") }\nvar a = t{}.fail(\"hub.new\")",
			[]string{"10: " + bad}},
		"a closure": {"func f() {\n\tno := func(id string) cli.Answer { return cli.Refuse(id, \"c\", \"r\") }\n\tno(\"hub.new\")\n}",
			[]string{"10: " + bad}},
		"a door behind a door":    {door + "func more(id string) error { return refuse(\"c\", id, \"r\") }\nvar a = more(\"hub.new\")", []string{"10: " + bad}},
		"an id of something else": {"func load(id string) error { return &msg.Refusal{ID: \"hub.port-taken\", Cause: id, Remedy: \"r\"} }\nvar a = load(\"NOTE-1\")", nil},
	} {
		check(t, name, "internal/plant/p.go", head+c.code+"\n", c.want...)
	}
	// The door is in another file of the package, and the file with the call imports neither package.
	var got []string
	for _, x := range Find("internal/plant/q.go", []byte("package plant\n\nvar a = refuse(\"c\", \"\", \"r\")\n"),
		Project{Declared: func(string) bool { return false }, Doors: Doors("internal/plant/p.go", []byte(head+door))}) {
		got = append(got, strings.Join(x.Misses, ", "))
	}
	if !slices.Equal(got, []string{"no ID"}) {
		t.Errorf("a door of another file: %q", got)
	}
}

// ER1.0 T3, new 6.5 sentence: a remedy "none: <why>" gives no finding.
func TestStatedNoRemedy(t *testing.T) {
	const head = "package plant\n\nimport \"se/internal/cli\"\n\n"
	for remedy, want := range map[string][]string{"none: the remote refused": nil,
		"none": {"5: the remedy none without its why"}, "none: ": {"5: the remedy none without its why"}} {
		check(t, remedy, "internal/plant/p.go", head+`var a = cli.Refuse("hub.port-taken", "c", "`+remedy+"\")\n", want...)
	}
}

// Consts gives the string constants of a file: a constant of another type, a variable and a file that does not parse give
// none.
func TestConsts(t *testing.T) {
	got := Consts([]byte("package p\n\nconst (\n\tA, B = \"a.b\", `c`\n\tN = 3\n)\n\nconst C string = \"d\"\n\nvar V = \"v\"\n"))
	if len(got) != 3 || got["A"] != "a.b" || got["B"] != "c" || got["C"] != "d" {
		t.Errorf("%v", got)
	}
	if got := Consts([]byte("no go")); len(got) != 0 {
		t.Errorf("a file that does not parse: %v", got)
	}
}
