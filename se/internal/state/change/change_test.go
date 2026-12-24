package change

import (
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/state"
	"se/internal/state/session"
	"se/internal/testkit/fivesteps"
	wstate "se/internal/work/state"
)

// project is an SE project with a process of its own, on the branch.
func project(t *testing.T, branch string) (sio.IO, *files.Fake, *vcs.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	_ = tree.Seed(fivesteps.Path, []byte(fivesteps.CUE))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew(branch); err != nil {
		t.Fatal(err)
	}
	return sio.IO{Files: tree, VCS: g, Clock: clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)), Harness: harness.NewFake(nil), Env: map[string]string{}}, tree, g
}

// changeModel is a process model of four steps and one gate.
const changeModel = `package model

uses: {
	s2: #Step & {owns: ["ch2/"]}
	s3: #Step & {inputs: ["s2"], owns: ["ch3/"]}
	G3: #Step & {kind: "gate", inputs: ["s3"], owns: ["g/"]}
	s6: #Step & {inputs: ["G3"], owns: ["ch6/"]}
}
`

// items stands in for E6's trace reader (C30).
func items(sio.IO) ([]state.Item, error) {
	return []state.Item{
		{ID: "S3.1", Kind: "story", Path: "ch2/S31.md"},
		{ID: "F11", Kind: "requirement", Path: "ch3/F11.md", Traces: []string{"S3.1"}},
		{ID: "DEC3", Kind: "decision", Gate: "G3", Path: "g/DEC3.md", Traces: []string{"F11"}},
		{ID: "C04", Kind: "interface", Path: "ch6/C04.md", Traces: []string{"DEC3"}},
	}, nil
}

func change(t *testing.T, x sio.IO, args ...string) cli.Answer {
	t.Helper()
	return Run(x, args, items)
}

// askWhen is what the agent does with a new change request: the person says when it goes in.
func askWhen(id string) string {
	return "ask the person: now, or at the next gate? then se change enter " + id + " now, or se change enter " + id + " gate"
}

// The change enters at the first step, in the order of the process, that holds an item which the idea changes. The numbers
// of the steps say nothing, and a gate is no chapter.
// serves: F37.b
func TestTheEarliestChapterOfAChange(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed(fivesteps.Path, []byte(changeModel))
	for _, c := range []struct{ changes, enters, says string }{
		{"C04,F11,S3.1", "s2", "step s2 is the earliest one it touches; "},
		{"C04,F11", "s3", "step s3 is the earliest one it touches; "},
		{"F11.b, C04", "s3", "step s3 is the earliest one it touches; "},
		{"C04", "s6", "step s6 is the earliest one it touches; "},
	} {
		a := change(t, x, "add", "an idea", "--changes", c.changes)
		id := "CR-" + strings.TrimSuffix(strings.TrimPrefix(strings.Fields(a.Result)[4], "CR-"), "\n")
		if want := "kept as change request " + id + " (enters at " + c.enters + ")\n" + c.says + askWhen(id); a.Result != want {
			t.Errorf("%s: %+v; want %s", c.changes, a, want)
		}
	}
	if b, _ := tree.Read("docs/changes/CR-2.md"); string(b) != "---\nformat: change/1\nid: CR-2\nenters: s3\nchanges: [C04, F11]\nstate: open\n---\n\nan idea\n" {
		t.Errorf("%q", b)
	}
	if a := change(t, x, "add", "earlier", "--enters", "s2", "--changes", "F11"); !strings.Contains(a.Result, "(enters at s2)") {
		t.Errorf("an earlier step holds: %+v", a)
	}
	_ = tree.Seed(fivesteps.Path, []byte(strings.NewReplacer("s2: #Step & {", `s2: #Step & {tags: "chapter-3": true, `).Replace(changeModel)))
	if a := change(t, x, "add", "of a chapter", "--changes", "S3.1"); !strings.Contains(a.Result, "chapter 3 is the earliest one it touches") {
		t.Errorf("%+v", a)
	}
}

// Each idea with no place is refused with the way out, and no file is written.
func TestAChangeWithNoPlace(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed(fivesteps.Path, []byte(changeModel))
	_ = tree.Seed("docs/changes/CR-7.md", []byte("---\nformat: change/1\nid: CR-7\nenters: s2\nchanges: []\nstate: closed\n---\n\nold\n"))
	const step = `se change add "x" --enters <step>`
	for _, c := range []struct {
		args          []string
		cause, remedy string
	}{
		{[]string{"add", "x"}, "the idea has no place", "--changes <id>"},
		{[]string{"add", "x", "--changes", ""}, "--changes names no item", step},
		{[]string{"add", "x", "--changes"}, "se change add takes --changes and --enters, not --changes", "--changes <id>"},
		{[]string{"add", "x", "--changes", "F12"}, "nothing has the ID F12", "use F11"},
		{[]string{"add", "x", "--changes", "DEC3"}, "no step owns g/DEC3.md, the file of DEC3", step},
		{[]string{"add", "x", "--changes", "F11", "--enters", "s6"}, "s6 is too late: F11 is changed at s3 already", `se change add "x" --changes F11`},
		{[]string{"enter", "CR-7", "now"}, "CR-7 is closed", "se change add"},
		{[]string{"enter", "CR-9", "now"}, "no change request CR-9", "CR-7"},
		{[]string{"enter", "CR-7", "later"}, "later is no time to enter", "se change enter CR-7 gate"},
	} {
		if a := change(t, x, c.args...); a.Kind != cli.Refusal || a.Note.Cause != c.cause || !strings.Contains(a.Note.Remedy, c.remedy) {
			t.Errorf("%q: %+v", c.args, a)
		}
	}
	if names, _ := tree.List("docs/changes"); len(names) != 1 {
		t.Errorf("files: %v", names)
	}
}

// The person says when a request goes in, and the file keeps the word: now, or the gate that it waits for. SE writes no
// word before the person gave it, and a request that is dropped keeps it.
// serves: F37.b
func TestThePersonSaysWhen(t *testing.T) {
	x, tree, g := project(t, "work")
	_ = tree.Seed(fivesteps.Path, []byte(changeModel))
	change(t, x, "add", "an idea", "--changes", "F11")
	change(t, x, "add", "another", "--changes", "S3.1")
	when := func(id string) string {
		b, _ := tree.Read("docs/changes/" + id + ".md")
		c, _ := wstate.ParseRequest(id, b)
		return c.When
	}
	if when("CR-1") != "" {
		t.Error("a word that the person did not give")
	}
	a := change(t, x, "enter", "CR-1", "now")
	if a.Result != "write CR-1 into s3 now, in ch3/; what rests on it follows\nwhen that is done: se change drop CR-1 --reason \"it is in\"" || when("CR-1") != "now" {
		t.Errorf("%+v, %q", a, when("CR-1"))
	}
	if a := change(t, x, "enter", "CR-2", "gate"); a.Result != "CR-2 waits for G3; the work goes on" || when("CR-2") != "G3" {
		t.Errorf("%+v, %q", a, when("CR-2"))
	}
	change(t, x, "drop", "CR-2", "--reason", "no need")
	if b, _ := tree.Read("docs/changes/CR-2.md"); when("CR-2") != "G3" {
		t.Errorf("the word is lost: %q", b)
	}
	// Every step is done: no gate comes any more.
	for _, p := range []string{"ch2/a.md", "ch3/a.md", "g/a.md", "ch6/a.md"} {
		_ = tree.Seed(p, []byte("text\n"))
	}
	if _, err := g.CommitAll("all of it", false); err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"s2", "s3", "G3", "s6"} {
		if a := session.StepCmd(x, []string{"done", s, "--reason", "it is there"}); a.Kind != cli.Done {
			t.Fatalf("%s: %+v", s, a)
		}
	}
	change(t, x, "add", "late", "--changes", "C04")
	if a := change(t, x, "enter", "CR-3", "gate"); a.Kind != cli.Refusal || a.Note.Cause != "no gate comes any more" || !strings.Contains(a.Note.Remedy, "se change enter CR-3 now") {
		t.Errorf("%+v", a)
	}
	if when("CR-3") != "" {
		t.Error("a refusal wrote a word")
	}
}

// C34 use 4: each new change request takes the next number; an unknown step is refused with the closest names.
func TestChangeAdd(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed(fivesteps.Path, []byte(changeModel))
	if a := change(t, x, "add", "an idea", "--enters", "s3"); a.Result != "kept as change request CR-1 (enters at s3)\n"+askWhen("CR-1") {
		t.Fatalf("%+v", a)
	}
	if a := change(t, x, "add", "another", "--enters", "s2"); a.Result != "kept as change request CR-2 (enters at s2)\n"+askWhen("CR-2") {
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
	_ = tree.Seed(fivesteps.Path, []byte(changeModel))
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
	_ = tree.Seed(fivesteps.Path, []byte(changeModel))
	_ = tree.Seed("docs/changes/CR-1.md", []byte("---\nformat: change/2\nid: CR-1\n---\n"))
	if a := change(t, x, "suspects", "CR-1"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "change/2 is newer") {
		t.Fatalf("%+v", a)
	}
}

// C34 uses 2 and 3, error 1: an item that rests on a changed item is reworked, and all that rests on it is checked, to the
// end of the trace; a gate is no chapter.
func TestChangeSuspects(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed(fivesteps.Path, []byte(changeModel))
	_ = tree.Seed("docs/changes/CR-1.md", []byte("---\nformat: change/1\nid: CR-1\nenters: s2\nchanges: [S3.1]\nstate: open\n---\n"))
	if a := change(t, x, "suspects", "CR-1"); a.Result != "s3: F11 (rework); G3: DEC3 (check); s6: C04 (check)" {
		t.Fatalf("%+v", a)
	}
	if a := change(t, x, "gates", "CR-1"); a.Result != "delta review: G3 (requirement, interface, decision touched); the checks alone where the text of its chapter stays as it is" {
		t.Fatalf("%+v", a)
	}
	_ = tree.Seed("docs/changes/CR-2.md", []byte("---\nformat: change/1\nid: CR-2\nenters: s6\nchanges: [C04]\nstate: open\n---\n"))
	if a := change(t, x, "gates", "CR-2"); a.Result != "no gate after s6: no review" {
		t.Fatalf("%+v", a)
	}
}

// F37.f: each later chapter with no suspect is named once, in the order of the process.
func TestUnreachedChapters(t *testing.T) {
	step := func(id string, chapter int) state.Step {
		return state.Step{Step: wstate.Step{ID: id, Owns: []string{id + "/"}}, Chapter: chapter}
	}
	gate := func(id string, chapter int) state.Step { s := step(id, chapter); s.Gate = true; return s }
	for _, c := range []struct {
		name  string
		later []state.Step
		hit   string // the step with a suspect
		want  string
	}{
		{"two steps of one chapter", []state.Step{step("7.1", 7), step("8.1", 8), step("8.2", 8)}, "7.1", "7.1: X (rework); not reached: chapter 8"},
		{"one suspect in the chapter", []state.Step{step("8.1", 8), step("8.2", 8), step("8.3", 8)}, "8.2", "8.2: X (rework)"},
		{"a step of no chapter", []state.Step{step("7.1", 7), step("s9", 0), step("s10", 0)}, "s10", "s10: X (rework); not reached: chapter 7, s9"},
		{"the order of the process", []state.Step{step("9.1", 9), step("10.1", 10), step("8.1", 8)}, "8.1", "8.1: X (rework); not reached: chapter 9, chapter 10"},
		{"no later chapter", nil, "", "no suspects"},
		{"no changed item", []state.Step{step("7.1", 7), step("8.1", 8)}, "", "no suspects; not reached: chapter 7, chapter 8"},
		{"a gate alone", []state.Step{gate("G7", 7), gate("G8", 8), step("8.1", 8)}, "", "no suspects; not reached: chapter 8"},
	} {
		all, rework := []state.Item{{ID: "X", Path: c.hit + "/x.md"}}, map[string]bool{"X": true}
		if got := suspectLines(c.later, rework, nil, all); got != c.want {
			t.Errorf("%s: %q; want %q", c.name, got, c.want)
		}
	}
}

// A key below a key of the person has the name of one of SE's: it is neither read as SE's nor written over.
func TestAKeyOfThePersonIsNoKeyOfSE(t *testing.T) {
	const file = "---\nformat: change/1\nmine:\n  state: my own\nid: CR-1\nenters: s2\nchanges: []\nstate: open\nmore:\n  enters: also mine\n---\n\nAn idea.\n"
	x, tree, _ := project(t, "work")
	_ = tree.Seed(fivesteps.Path, []byte(changeModel))
	_ = tree.Seed("docs/changes/CR-1.md", []byte(file))
	if k, _ := wstate.FrontMatter([]byte(file)); k["state"] != "open" || k["enters"] != "s2" {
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
		_ = tree.Seed(fivesteps.Path, []byte(changeModel))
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
	if k, _ := wstate.FrontMatter(b); k["state"] != "closed" || k["reason"] != "no: see #12, \"later\"" {
		t.Errorf("%v from\n%s", k, b)
	}
}

// Each form in which a person writes a list of ids gives the ids.
func TestTheIDsOfAList(t *testing.T) {
	for line, want := range map[string]string{"[F1, F2]": "F1 F2", "[[F1]]": "F1", "[F1, [F2, F3]]": "F1 F2 F3", "['F1', \"F2\"] # both": "F1 F2", "\n  - F1\n  - F2": "F1 F2",
		"[F1: x, F2]": "F1: x F2", "F1": "F1", "[]": "", "": ""} {
		k, _ := wstate.FrontMatter([]byte("---\nid: A\ntraces: " + line + "\n---\n"))
		if got := strings.Join(wstate.List(k["traces"]), " "); got != want {
			t.Errorf("traces: %s: %q; want %q", line, got, want)
		}
	}
	k, _ := wstate.FrontMatter([]byte("---\none: &a F1\nmany: &b [F2, F3]\ntraces: [*a, *b]\nx: *b\ny: *a\n---\n"))
	if k["traces"] != "[*a, *b]" || k["x"] != "*b" || k["y"] != "*a" {
		t.Errorf("aliases: %v", k)
	}
	if k, _ := wstate.FrontMatter([]byte("---\nid: A\ntraces: &x [F1, *x]\n---\n")); k["traces"] != "[F1, *x]" {
		t.Errorf("a list that holds itself: %v", k)
	}
}

// Two sessions that keep an idea at the same moment both keep it, each with its own number.
func TestChangeAddAtOnce(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed(fivesteps.Path, []byte(changeModel))
	var wg sync.WaitGroup
	got := make([]cli.Answer, 8)
	for i := range got {
		wg.Go(func() { got[i] = Run(x, []string{"add", "idea " + strconv.Itoa(i), "--enters", "s2"}, nil) })
	}
	wg.Wait()
	kept := map[string]bool{}
	for _, a := range got {
		if a.Kind != cli.Done {
			t.Fatalf("%+v", a)
		}
		kept[strings.Fields(a.Result)[4]] = true
	}
	if names, err := tree.List("docs/changes"); err != nil || len(names) != 8 || len(kept) != 8 {
		t.Errorf("8 ideas gave %d numbers and %d files, %v", len(kept), len(names), err)
	}
}
