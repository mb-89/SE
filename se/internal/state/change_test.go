package state

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
)

// changeModel is a process model of four steps and one gate.
const changeModel = `package model

uses: {
	s2: #Step & {owns: ["ch2/"]}
	s3: #Step & {inputs: ["s2"], owns: ["ch3/"]}
	G3: #Step & {kind: "gate", inputs: ["s3"], owns: ["g/"], holds: [{in: "g/", verdict: true}]}
	s6: #Step & {inputs: ["G3"], owns: ["ch6/"]}
}
`

// items stands in for E6's trace reader (C30).
func items(sio.IO) ([]Item, error) {
	return []Item{
		{ID: "S3.1", Kind: "story", Path: "ch2/S31.md"},
		{ID: "F11", Kind: "requirement", Path: "ch3/F11.md", Traces: []string{"S3.1"}},
		{ID: "DEC3", Kind: "decision", Gate: "G3", Path: "g/DEC3.md", Traces: []string{"F11"}},
		{ID: "C04", Kind: "interface", Path: "ch6/C04.md", Traces: []string{"DEC3"}},
	}, nil
}

func change(t *testing.T, x sio.IO, args ...string) cli.Answer {
	t.Helper()
	return Change(x, args, items)
}

// C34 use 4: each new change request takes the next number; an unknown step is refused with the closest names.
func TestChangeAdd(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed(stepsFile, []byte(changeModel))
	if a := change(t, x, "add", "an idea", "--enters", "s3"); a.Result != "kept as change request CR-1 (enters at s3)" {
		t.Fatalf("%+v", a)
	}
	if a := change(t, x, "add", "another", "--enters", "s2"); a.Result != "kept as change request CR-2 (enters at s2)" {
		t.Fatalf("%+v", a)
	}
	b, _ := tree.Read("docs/changes/CR-2.md")
	want := "---\nformat: change/1\nid: CR-2\nenters: s2\nchanges: []\nstate: open\n---\n\nanother\n"
	if string(b) != want {
		t.Fatalf("%q", b)
	}
	a := change(t, x, "add", "x", "--enters", "s7")
	if a.Kind != cli.Refusal || a.Note.Cause != "no step s7 in the process model" || !strings.Contains(a.Note.Remedy, "s6") {
		t.Fatalf("%+v", a)
	}
	if a := change(t, x, "add", "--enters", "s2"); a.Kind != cli.Refusal {
		t.Fatalf("no idea: %+v", a)
	}
}

// C34 use 5: a dropped change request stays, closed, with the reason; it cannot be dropped twice. An unknown change
// request is refused with the closest names.
func TestChangeDrop(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed(stepsFile, []byte(changeModel))
	change(t, x, "add", "an idea", "--enters", "s2")
	if a := change(t, x, "drop", "CR-1", "--reason", "not needed"); a.Result != "closed CR-1" {
		t.Fatalf("%+v", a)
	}
	b, _ := tree.Read("docs/changes/CR-1.md")
	if !strings.Contains(string(b), "state: closed\nreason: not needed\n") || !strings.HasSuffix(string(b), "\nan idea\n") {
		t.Fatalf("%q", b)
	}
	if a := change(t, x, "drop", "CR-1", "--reason", "again"); a.Kind != cli.Refusal || a.Note.Cause != "CR-1 is closed already" {
		t.Fatalf("%+v", a)
	}
	if a := change(t, x, "drop", "CR-9", "--reason", "x"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Remedy, "CR-1") {
		t.Fatalf("%+v", a)
	}
}

// C41 use 2: a change request in a newer major format is refused.
func TestChangeNewerFormat(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed(stepsFile, []byte(changeModel))
	_ = tree.Seed("docs/changes/CR-1.md", []byte("---\nformat: change/2\nid: CR-1\n---\n"))
	if a := change(t, x, "suspects", "CR-1"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "change/2 is newer") {
		t.Fatalf("%+v", a)
	}
}

// C34 uses 2 and 3, error 1: an item that rests on a changed item is reworked, and all that rests on it is checked, to the
// end of the trace; a gate is no chapter.
func TestChangeSuspects(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed(stepsFile, []byte(changeModel))
	_ = tree.Seed("docs/changes/CR-1.md", []byte("---\nformat: change/1\nid: CR-1\nenters: s2\nchanges: [S3.1]\nstate: open\n---\n"))
	if a := change(t, x, "suspects", "CR-1"); a.Result != "s3: F11 (rework); G3: DEC3 (check); s6: C04 (check)" {
		t.Fatalf("%+v", a)
	}
	if a := change(t, x, "gates", "CR-1"); a.Result != "delta review: G3 (requirement, interface, decision touched)" {
		t.Fatalf("%+v", a)
	}
	_ = tree.Seed("docs/changes/CR-2.md", []byte("---\nformat: change/1\nid: CR-2\nenters: s6\nchanges: [C04]\nstate: open\n---\n"))
	if a := change(t, x, "gates", "CR-2"); a.Result != "no gate after s6: no review" {
		t.Fatalf("%+v", a)
	}
}

// A key below a key of the person has the name of one of SE's: it is neither read as SE's nor written over.
func TestAKeyOfThePersonIsNoKeyOfSE(t *testing.T) {
	const file = "---\nformat: change/1\nmine:\n  state: my own\nid: CR-1\nenters: s2\nchanges: []\nstate: open\nmore:\n  enters: also mine\n---\n\nAn idea.\n"
	x, tree, _ := project(t, "work")
	_ = tree.Seed(stepsFile, []byte(changeModel))
	_ = tree.Seed("docs/changes/CR-1.md", []byte(file))
	if k, _ := FrontMatter([]byte(file)); k["state"] != "open" || k["enters"] != "s2" {
		t.Errorf("the keys are %v", k)
	}
	if a := change(t, x, "drop", "CR-1", "--reason", "no"); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	want := strings.Replace(file, "state: open\n", "state: closed\nreason: no\n", 1)
	if b, _ := tree.Read("docs/changes/CR-1.md"); string(b) != want {
		t.Errorf("%s\nwant\n%s", b, want)
	}
}

// What a person wrote on the line of the state, or in another form of YAML, is read as YAML reads it: a closed request stays closed, and
// the first reason stays.
func TestADropKeepsTheFirstReason(t *testing.T) {
	const head, tail = "---\nformat: change/1\nid: CR-1\nenters: s2\nchanges: []\n", "---\n\nAn idea.\n"
	for name, c := range map[string][2]string{
		"a comment":      {"state: open # waits for us\n", "state: closed # waits for us\nreason: no\n"},
		"a quoted key":   {"\"state\": open\n", "\"state\": closed\nreason: no\n"},
		"a quoted value": {"state: 'open'\n", "state: 'closed'\nreason: no\n"},
		"a long reason":  {"state: open\nreason: |\n  first\n  second\nmine: 1\n", "state: closed\nreason: no\nmine: 1\n"},
	} {
		x, tree, _ := project(t, "work")
		_ = tree.Seed(stepsFile, []byte(changeModel))
		_ = tree.Seed("docs/changes/CR-1.md", []byte(head+c[0]+tail))
		if a := change(t, x, "drop", "CR-1", "--reason", "no"); a.Kind != cli.Done {
			t.Errorf("%s: %+v", name, a)
		}
		if a := change(t, x, "drop", "CR-1", "--reason", "another"); a.Note.Cause != "CR-1 is closed already" {
			t.Errorf("%s, a second drop: %+v", name, a)
		}
		if b, _ := tree.Read("docs/changes/CR-1.md"); string(b) != head+c[1]+tail {
			t.Errorf("%s: %q; want %q", name, b, head+c[1]+tail)
		}
	}
	x, tree, _ := project(t, "work") // a reason that YAML reads as something else comes back as it was typed
	change(t, x, "add", "an idea", "--enters", "kickoff")
	change(t, x, "drop", "CR-1", "--reason", "no: see #12, \"later\"")
	b, _ := tree.Read("docs/changes/CR-1.md")
	if k, _ := FrontMatter(b); k["state"] != "closed" || k["reason"] != "no: see #12, \"later\"" {
		t.Errorf("%v from\n%s", k, b)
	}
}

// Each form in which a person writes a list of ids gives the ids.
func TestTheIDsOfAList(t *testing.T) {
	for line, want := range map[string]string{"[F1, F2]": "F1 F2", "[[F1]]": "F1", "[F1, [F2, F3]]": "F1 F2 F3", "['F1', \"F2\"] # both": "F1 F2", "\n  - F1\n  - F2": "F1 F2",
		"[F1: x, F2]": "F1: x F2", "F1": "F1", "[]": "", "": ""} {
		k, _ := FrontMatter([]byte("---\nid: A\ntraces: " + line + "\n---\n"))
		if got := strings.Join(List(k["traces"]), " "); got != want {
			t.Errorf("traces: %s: %q; want %q", line, got, want)
		}
	}
	k, _ := FrontMatter([]byte("---\none: &a F1\nmany: &b [F2, F3]\ntraces: [*a, *b]\nx: *b\ny: *a\n---\n"))
	if k["traces"] != "[*a, *b]" || k["x"] != "*b" || k["y"] != "*a" {
		t.Errorf("aliases: %v", k)
	}
	if k, _ := FrontMatter([]byte("---\nid: A\ntraces: &x [F1, *x]\n---\n")); k["traces"] != "[F1, *x]" {
		t.Errorf("a list that holds itself: %v", k)
	}
}

// F37.c: the suspects are exactly the items that rest on the change, also over many steps and in a loop. A change of a part
// (F1.a) reaches what rests on that part or on the whole.
func TestSuspectsAreExactlyTheItemsThatTraceToTheChange(t *testing.T) {
	all := []Item{{ID: "S1"}, {ID: "S2"}, {ID: "F1", Traces: []string{"S1"}}, {ID: "F2", Traces: []string{"S2"}},
		{ID: "D1", Traces: []string{"F1.a", "D2"}}, {ID: "D2", Traces: []string{"F1.b", "D1"}}, {ID: "D3", Traces: []string{"F1"}},
		{ID: "a.go", Traces: []string{"D3"}}, {ID: "a_test.go::TestA", Traces: []string{"a.go"}}, {ID: "DEC-8", Traces: nil},
		{ID: "DEC-8e", Traces: nil}, {ID: "D4", Traces: []string{"DEC-8e"}}}
	keys := func(m map[string]bool) string { return strings.Join(slices.Sorted(maps.Keys(m)), " ") }
	for _, c := range []struct{ changed, rework, check string }{
		{"S1", "F1", "D1 D2 D3 a.go a_test.go::TestA"},
		{"F1", "D1 D2 D3", "a.go a_test.go::TestA"},
		{"F1.a", "D1 D3", "D2 a.go a_test.go::TestA"},
		{"F1b", "D2 D3", "D1 a.go a_test.go::TestA"},
		{"S1 F1", "D1 D2 D3", "a.go a_test.go::TestA"},
		{"D1", "D2", ""},
		{"DEC-8", "", ""},
		{"DEC-8e", "D4", ""},
		{"X9", "", ""},
	} {
		if r, k := suspects(strings.Fields(c.changed), all); keys(r) != c.rework || keys(k) != c.check {
			t.Errorf("%s: rework %q, check %q; want %q, %q", c.changed, keys(r), keys(k), c.rework, c.check)
		}
	}
}

// F37.f: each later chapter with no suspect is named once, in the order of the process.
func TestUnreachedChapters(t *testing.T) {
	step := func(id string, chapter int) Step { return Step{ID: id, Chapter: chapter, Owns: []string{id + "/"}} }
	gate := func(id string, chapter int) Step { s := step(id, chapter); s.Gate = true; return s }
	for _, c := range []struct {
		name  string
		later []Step
		hit   string // the step with a suspect
		want  string
	}{
		{"two steps of one chapter", []Step{step("7.1", 7), step("8.1", 8), step("8.2", 8)}, "7.1", "7.1: X (rework); not reached: chapter 8"},
		{"one suspect in the chapter", []Step{step("8.1", 8), step("8.2", 8), step("8.3", 8)}, "8.2", "8.2: X (rework)"},
		{"a step of no chapter", []Step{step("7.1", 7), step("s9", 0), step("s10", 0)}, "s10", "s10: X (rework); not reached: chapter 7, s9"},
		{"the order of the process", []Step{step("9.1", 9), step("10.1", 10), step("8.1", 8)}, "8.1", "8.1: X (rework); not reached: chapter 9, chapter 10"},
		{"no later chapter", nil, "", "no suspects"},
		{"no changed item", []Step{step("7.1", 7), step("8.1", 8)}, "", "no suspects; not reached: chapter 7, chapter 8"},
		{"a gate alone", []Step{gate("G7", 7), gate("G8", 8), step("8.1", 8)}, "", "no suspects; not reached: chapter 8"},
	} {
		all, rework := []Item{{ID: "X", Path: c.hit + "/x.md"}}, map[string]bool{"X": true}
		if got := suspectLines(c.later, rework, nil, all); got != c.want {
			t.Errorf("%s: %q; want %q", c.name, got, c.want)
		}
	}
}
