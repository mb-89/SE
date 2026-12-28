package process

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/io/files"
	"se/internal/msg"
	"se/internal/testkit/outputs"
	"se/internal/work/state"
)

func installedUses(t *testing.T) []Use {
	t.Helper()
	m, fs := Installed()
	if len(fs) > 0 {
		t.Fatalf("the installed process gives findings: %v", fs)
	}
	return m.Uses()
}

// Each chapter ends with its preparation and its gate. A project with no process of its own walks them all, whatever its
// se.yaml says, and a checkpoint of a step that SE had before is no strange one.
func TestEveryProjectWalksTheChapters(t *testing.T) {
	var ids, known []string
	for _, u := range installedUses(t) {
		ids, known = append(ids, u.ID), append(append(known, u.ID), u.RenamedFrom...)
	}
	for i := 1; i <= 7; i++ {
		gate := slices.Index(ids, "gate-"+string(rune('0'+i)))
		if gate < 1 || !strings.HasPrefix(ids[gate-1], string(rune('0'+i))+".") ||
			gate+1 < len(ids) && ids[gate+1] != string(rune('1'+i))+".0" {
			t.Errorf("gate-%d does not close its chapter: %v", i, ids)
		}
	}
	for _, id := range []string{"kickoff", "need", "shape", "red", "build", "acceptance", "6.1"} {
		if !slices.Contains(known, id) {
			t.Errorf("the step %s of an old checkpoint is strange", id)
		}
	}
	for _, text := range []string{"", "project: {}\n", "project: {}\nprocess:\n  size: small\n"} {
		f := files.NewFake(files.Rules{})
		_ = f.Seed("se.yaml", []byte(text))
		if steps, _ := ProjectSteps(f, nil); len(steps) != len(ids) || steps[0].ID != "1.0" {
			t.Errorf("%q: %d steps; want all %d", text, len(steps), len(ids))
		}
	}
}

// write puts one text into each place that the holds of a step name.
func write(f *files.Fake, holds []msg.Hold, text func(h msg.Hold) string) {
	for n, h := range holds { // a folder can hold the answers to several
		p := h.In
		if strings.HasSuffix(p, "/") {
			p += "out" + strings.Repeat("-more", n) + ".md"
		}
		_ = f.Seed(p, []byte(text(h)))
	}
}

// No step is done with "{}", "x" or a filler, and each finding names the place and what is missing.
func TestNoStepPassesOnNothing(t *testing.T) {
	for _, u := range installedUses(t) {
		if len(u.Holds) == 0 {
			t.Errorf("%s names nothing that its output must hold", u.ID)
			continue
		}
		for _, h := range u.Holds {
			if !slices.ContainsFunc(u.Owns, func(o string) bool { return h.In == o }) {
				t.Errorf("%s: its output %s is none of its owned paths %v", u.ID, h.In, u.Owns)
			}
		}
		for _, junk := range []string{"", "{}", "x", "[]", "TODO", "# TODO\n\ntbd\n", "x x x x", "null", "...", "R1: x\nF1: x\nV1: x"} {
			f := files.NewFake(files.Rules{})
			write(f, u.Holds, func(msg.Hold) string { return junk })
			// the items that the output must name are there: only the output is empty
			missing, err := state.Missing(u.Holds, f)
			if err != nil {
				t.Fatal(err)
			}
			if len(missing) == 0 {
				t.Errorf("%s passes on %q", u.ID, junk)
			}
			for _, m := range missing {
				if !strings.Contains(m, "ch") && !strings.Contains(m, "docs/") && !strings.Contains(m, "src/") && !strings.Contains(m, "tests/") {
					t.Errorf("%s on %q: %q names no place", u.ID, junk, m)
				}
			}
		}
	}
}

// Every step can be done: an output that says what the step asks for has no finding.
func TestEveryStepCanBeDone(t *testing.T) {
	f := files.NewFake(files.Rules{})
	_ = f.Seed("docs/raid.md", []byte(outputs.Register))
	for _, u := range installedUses(t) {
		for n, h := range u.Holds {
			outputs.Write(h, "out"+strings.Repeat("-more", n)+".md", func(p, text string) { _ = f.Seed(p, []byte(text)) })
		}
		missing, err := state.Missing(u.Holds, f)
		if err != nil {
			t.Fatal(err)
		}
		if len(missing) > 0 {
			t.Errorf("%s: %v", u.ID, missing)
		}
		want, command, _ := state.TestCommand(u.Holds, f)
		if want != "" && command != "make test" {
			t.Errorf("%s runs %q, want the command of its hold", u.ID, command)
		}
	}
}

// F61.a and F61.c: the checks at load refuse a step that its gate preparation does not reach, a gate with another
// input, a gate that owns more than its report, and a step that reads the preparation. F61.d: they refuse a gate that asks for no verdict.
func TestGateChecks(t *testing.T) {
	const defs = `package model
#Prep: #StepDef & {tags: {"gate-prep": true}}
uses: [string]: tags: "chapter-1": true
`
	for name, c := range map[string]struct{ uses, want string }{
		"good":             {`"1.1": #Step & {owns: ["ch1/a/"]}, "1.2": #Prep & {inputs: ["1.1"]}, g: #Step & {kind: "gate", inputs: ["1.2"], owns: ["ch1/gate/"], holds: [{in: "ch1/gate/", verdict: true}]}`, ""},
		"a step left out":  {`"1.1": #Step & {owns: ["ch1/a/"]}, "1.2": #Prep & {}, g: #Step & {kind: "gate", inputs: ["1.2"], owns: ["ch1/gate/"], holds: [{in: "ch1/gate/", verdict: true}]}`, "does not reach the gate preparation"},
		"no preparation":   {`g: #Step & {kind: "gate", owns: ["ch1/gate/"], holds: [{in: "ch1/gate/", verdict: true}]}`, "no gate preparation"},
		"another input":    {`"1.1": #Step & {owns: ["ch1/a/"]}, "1.2": #Prep & {inputs: ["1.1"]}, g: #Step & {kind: "gate", inputs: ["1.1"], owns: ["ch1/gate/"], holds: [{in: "ch1/gate/", verdict: true}]}`, "the one input"},
		"owns too much":    {`"1.2": #Prep & {}, g: #Step & {kind: "gate", inputs: ["1.2"], owns: ["ch1/"], holds: [{in: "ch1/", verdict: true}]}`, "owns only its report"},
		"reads the handed": {`"1.1": #Step & {inputs: ["1.2"], owns: ["ch1/a/"]}, "1.2": #Prep & {}`, "only the gate takes"},
		"no verdict":       {`"1.1": #Step & {owns: ["ch1/a/"]}, "1.2": #Prep & {inputs: ["1.1"]}, g: #Step & {kind: "gate", inputs: ["1.2"], owns: ["ch1/gate/"], holds: [{in: "ch1/gate/"}]}`, "asks for no verdict in its report"},
		"another file":     {`"1.1": #Step & {owns: ["ch1/a/"]}, "1.2": #Prep & {inputs: ["1.1"]}, g: #Step & {kind: "gate", inputs: ["1.2"], owns: ["ch1/gate/"], holds: [{in: "ch1/a/", verdict: true}]}`, "asks for no verdict in its report"},
	} {
		_, fs := Load(fstest.MapFS{"p.cue": {Data: []byte(defs + "uses: {" + c.uses + "}\n")}})
		var all string
		for _, f := range fs {
			all += f.Cause + " / " + f.Expectation + "\n"
		}
		if c.want == "" && all != "" || !strings.Contains(all, c.want) {
			t.Errorf("%s: findings %q, want %q", name, all, c.want)
		}
	}
}

// serves: F61.h, F61.g
// The note of the gate preparation has the question on each item, and the person alone changes or removes a requirement.
func TestThePreparationPrunes(t *testing.T) {
	r, _ := InstalledGuidance()
	u, ok := r.Use("3.5")
	at := slices.IndexFunc(u.Notes, func(n Note) bool { return n.Name == "gate preparation" })
	if !ok || at < 0 || len(u.Notes) != 2 { // the other one is the checklist IEEE 29148
		t.Fatalf("the notes of 3.5: %+v", u.Notes)
	}
	for _, w := range []string{"what do we lose without it?", "The person alone changes or removes a requirement", "applied, dropped, backlogged, or open point for a later chapter", "Run the trace tool"} {
		if !strings.Contains(u.Notes[at].Text, w) {
			t.Errorf("the note does not say %q: %s", w, u.Notes[at].Text)
		}
	}
}

// F61.b: the reviewer's brief holds the chapter and the method, and nothing else.
func TestBriefHoldsOnlyTheChapter(t *testing.T) {
	r, fs := InstalledGuidance()
	if len(fs) > 0 {
		t.Fatalf("findings: %v", fs)
	}
	for _, gate := range []string{"gate-1", "gate-4", "gate-7"} {
		b, err := BriefOf(r, gate)
		if err != nil {
			t.Fatal(err)
		}
		chapter := "ch" + strings.TrimPrefix(gate, "gate-") + "/"
		if b.Report != chapter+"gate/" || len(b.Paths) < 4 || slices.Contains(b.Paths, b.Report) {
			t.Errorf("%s: %+v", gate, b)
		}
		for _, p := range b.Paths {
			if !strings.HasPrefix(p, chapter) && !(gate == "gate-7" && !strings.HasPrefix(p, "ch")) {
				t.Errorf("%s: the brief leaks %s", gate, p)
			}
		}
		if gate == "gate-7" && (!slices.Contains(b.Paths, "go.mod") || !slices.Contains(b.Paths, "*.py")) {
			t.Errorf("%s: the brief leaves out the files at the top: %v", gate, b.Paths)
		}
		two := b.Texts()
		b.Method = slices.DeleteFunc(slices.Clone(b.Method), func(n Note) bool { // what one gate has more, and the cards that name every gate
			return slices.Contains([]string{"architecture review", "rules pull their weight", "gate 4", LateNote}, n.Name)
		})
		if len(b.Method) != 9 || b.Method[0].Name != "how the rounds run" || b.Method[1].Name != "round 1" || b.Method[8].Name != "round 8" {
			t.Errorf("%s: the method is %d notes, want how the rounds run, the eight rounds in order, and the cards that name every gate", gate, len(b.Method))
		}
		for n := 1; n <= 8; n++ { // each reviewer has their own rounds
			if in := strings.Contains(two[0], fmt.Sprintf("\nround %d\n", n)); len(two) != 2 || in != (n == 1) || in == strings.Contains(two[1], fmt.Sprintf("\nround %d\n", n)) {
				t.Errorf("%s: round %d is not with one of the two reviewers", gate, n)
			}
		}
	}
	text := func(use, note string) string {
		u, _ := r.Use(use)
		for _, n := range u.Notes {
			if n.Name == note {
				return n.Text
			}
		}
		return ""
	}
	if prep := text("6.9", "gate preparation"); !strings.Contains(prep, "open points and notes of the last review") {
		t.Errorf("the note of the gate preparation: %s", prep)
	}
	if b, err := BriefOf(r, "gate-3"); err != nil || !strings.Contains(b.Texts()[1], "for round 4 also the earlier chapters in ch1/ and ch2/") || strings.Contains(b.Texts()[0], "earlier chapters in") {
		t.Errorf("round 4 of gate-3 does not say where the earlier chapters are: %v\n%s", err, b.Texts()[1])
	}
	if _, err := BriefOf(r, "1.1"); err == nil {
		t.Error("a step gets a brief")
	}
}

// A step of a project's own process can ask for a result for each quality requirement, as for each function, where the project has one.
func TestTheLastLookAsksForEachQuality(t *testing.T) {
	holds := []msg.Hold{{
		In:    "ch7/output-and-merge/",
		Items: &msg.HoldItems{Prefix: "F", Says: "the result of its check, on the real program", Labels: []msg.Named{{Name: "Seen", Says: "what came out"}}, Results: true},
		Names: []msg.HoldRef{{Prefix: "F", From: "ch3/functional-requirements/"}},
	}, {
		In:    "ch7/output-and-merge/",
		Items: &msg.HoldItems{Prefix: "Q", Says: "the result of its check, on the real program", Labels: []msg.Named{{Name: "Seen", Says: "the number you measured"}}, Results: true},
		Names: []msg.HoldRef{{Prefix: "Q", From: "ch3/quality-requirements/"}},
		IfAny: true,
	}}
	const (
		f1   = "- F1: It works. Result: pass. Seen: run on three photos, and one pair came out.\n"
		q1   = "- Q1: The start. Result: pass. Seen: 0.4 seconds in ten starts, and it asks for 1.\n"
		open = "- Q1: The start. Result: open. Seen: I timed it here; the person times it on their own phone.\n"
		need = "- Q1: It starts in 1 second. Check: time it.\n"
		two  = need + "- Q2: It uses 10 MB. Check: watch it.\n"
	)
	for name, c := range map[string]struct{ q, out, want string }{
		"no quality requirement":            {"", f1, ""},
		"a step that was left out":          {"Skipped: a small tool, with no numbers yet.\n", f1, ""},
		"one in the backlog":                {"- Q1: Backlogged: it starts in 1 second. Check: time it.\n", f1, ""},
		"both in one file":                  {need, f1 + q1, ""},
		"the quality first":                 {need, q1 + f1, ""},
		"one that waits for the person":     {need, f1 + open, ""},
		"no result":                         {need, f1, `has no result of its own for Q1 of ch3/quality-requirements/; write a line such as "- Q1: ..."`},
		"a line that skips it":              {need, f1 + "\nSkipped: there was no time to measure it.\n", `"- Q1: ..."`},
		"one of two":                        {two, f1 + q1, "has no result of its own for Q2 of"},
		"a word about it in another result": {two, f1 + "- Q2: The memory. Result: pass. Seen: 4 MB in ten starts, more than Q1 asks.\n", "has no result of its own for Q1 of"},
		"the result of F1 stands at Q1":     {need, "- F1: It works.\n" + q1, `F1 of ch7/output-and-merge/ has no "Result: pass"`},
		"the result of Q1 stands at F1":     {need, "- Q1: The start.\n" + f1, `Q1 of ch7/output-and-merge/ has no "Result: pass"`},
		"every result is open":              {need, strings.Replace(f1, "pass", "open", 1) + open, "has only open results"},
		"left out, with ideas for later":    {"Skipped: no numbers yet; ideas for later:\n- Q1: it is quick\n", f1, ""},
		"a backlogged one is named":         {need + "- Q2: Backlogged: it uses 10 MB.\n", f1 + q1 + "- Q2: Backlogged, not measured in this version.\n", ""},
		"every function is open":            {need, strings.Replace(f1, "pass", "open", 1) + q1, "has only open results"},
		"every quality is open":             {need, f1 + open, ""},
		"a line of F1 begins with Q1":       {need, "- F1: It finds the pairs within the time that\n  Q1 asks for. Result: pass. Seen: run on three photos, and one pair came out.\n" + q1, ""},
		"a line of F1 begins with a date":   {"", "- F1: It finds the pairs since\n  Q3 2026. Result: pass. Seen: run on three photos, and one pair came out.\n", ""},
		"a point of F1 names Q1":            {need, "- F1: It works.\n  - Q1 was timed in the same run.\n  - Result: pass\n  - Seen: run on three photos, and one pair came out.\n" + q1, ""},
		"the result of F1 names Q1":         {need, f1 + "- F1: the speed, as\n  Q1 asks. Result: pass. Seen: run on three photos, fast.\n", "has no result of its own for Q1"},
		"headings with points":              {need, "### **Q1** The start\n- Result: pass\n- Seen: 0.4 seconds in ten starts, and it asks for 1.\n\n### F1 Pairs\n- Result: pass\n- Seen: run on three photos, and one pair came out.\n", ""},
		"one point for two":                 {two, f1 + "- Q1, Q2: The start. Result: pass. Seen: 0.4 seconds in ten starts, with 4 MB.\n", "has no result of its own for Q2"},
		"a result that fails":               {need, f1 + strings.Replace(q1, "pass", "fail", 1), "Q1 of ch7/output-and-merge/ failed"},
	} {
		f := files.NewFake(files.Rules{})
		_ = f.Seed("ch3/functional-requirements/a.md", []byte("- F1: It finds pairs. From: UC1. Check: three photos give one pair.\n"))
		if c.q != "" {
			_ = f.Seed("ch3/quality-requirements/a.md", []byte(c.q))
		}
		_ = f.Seed("ch7/output-and-merge/a.md", []byte(c.out))
		got, err := state.Missing(holds, f)
		all := strings.Join(got, "\n")
		if err != nil || c.want == "" && all != "" || !strings.Contains(all, c.want) {
			t.Errorf("%s: %q; want %q (%v)", name, all, c.want, err)
		}
	}
	if a := state.Asks(holds[1]); !strings.HasPrefix(a, `for each Q<number> of ch3/quality-requirements/ that is not in the backlog: items "- Q1: ...`) {
		t.Errorf("the ask: %q", a)
	}
}
