package state

import (
	"slices"
	"strings"
	"testing"

	"se/internal/io/files"
	"se/internal/msg"
)

// The test command is read as people write it: bare, in marks, with a remark after it, in a list, or in a block below.
func TestCommandAsPeopleWriteIt(t *testing.T) {
	const want = "python3 -m unittest discover -s tests -v"
	holds := []msg.Hold{{In: "tests/", Tests: "fail", Command: "shape.md"}}
	for _, line := range []string{
		"Test command: " + want,
		"Test command: `" + want + "`",
		"Test command: `" + want + "` (run from the top folder)",
		"- **Test command:** `" + want + "`.",
		"**Test command**: `" + want + "`",
		"Test command:\n\n```sh\n" + want + "\n```",
		"Test command:\n\n    " + want,
		"## Test command: `" + want + "`",
	} {
		f := files.NewFake(files.Rules{})
		_ = f.Seed("shape.md", []byte("# Shape\n\n"+line+"\n\nMore words.\n"))
		if _, got, err := TestCommand(holds, f); err != nil || got != want {
			t.Errorf("%q: %q %v", line, got, err)
		}
	}
}

// The marks around a command go, and the full stop of a sentence. A dot that is a word of the command stays, for it is a folder.
func TestTheDotsOfACommand(t *testing.T) {
	for line, want := range map[string]string{
		"python3 -m unittest discover -s tests -t .": "python3 -m unittest discover -s tests -t .",
		"./run.sh":            "./run.sh",
		"pytest .":            "pytest .",
		"pytest ..":           "pytest ..",
		"go test ./...":       "go test ./...",
		"ctest --test-dir ./": "ctest --test-dir ./",
		"make test.":          "make test",
		"**make test**":       "make test",
		"`pytest .`.":         "pytest .",
	} {
		if got := commandIn(line); got != want {
			t.Errorf("%q: %q; want %q", line, got, want)
		}
	}
}

// Items are read in the forms that people and agents use, and each form is checked for its labels.
func TestItemsInTheirForms(t *testing.T) {
	h := []msg.Hold{{In: "need.md", Items: &msg.HoldItems{Prefix: "R", Says: "one thing",
		Labels: []msg.Named{{Name: "Check", Says: "what you see"}}}}}
	for name, c := range map[string]struct{ text, want string }{
		"a list":            {"- R1: It finds equal photos. Check: run it on two copies.", ""},
		"bold":              {"- **R1:** It finds equal photos. **Check:** run it on two copies.", ""},
		"a heading":         {"### R1 It finds equal photos\n\nCheck: run it on two copies.", ""},
		"lines below":       {"- R1: It finds equal photos.\n  - Check: run it on two copies.\n", ""},
		"another language":  {"- R1: Es findet gleiche Fotos. Check: zwei Kopien anlegen und starten.", ""},
		"no blanks":         {"- R1: 同じ写真を見つける。 Check: 写真を二枚置いて実行する。", ""},
		"no check":          {"- R1: It finds equal photos.", `R1 of need.md has no "Check: ..."`},
		"an empty check":    {"- R1: It finds equal photos. Check: x", `"Check:" says too little`},
		"the second fails":  {"- R1: It finds equal photos. Check: run it on two copies.\n- R2: It is quick.", "R2 of need.md"},
		"nothing but check": {"- R1: Check: run it on two copies.", "R1 of need.md says nothing"},
		"a short check":     {"- R1: It finds equal photos. Check: run it", "\"Check:\" says too little"},
		"no item":           {"It finds equal photos and says so.", "has no item"},
	} {
		f := files.NewFake(files.Rules{})
		_ = f.Seed("need.md", []byte(c.text))
		got, err := Missing(h, f)
		all := strings.Join(got, "\n")
		if err != nil || c.want == "" && all != "" || !strings.Contains(all, c.want) {
			t.Errorf("%s: %q, want %q (%v)", name, all, c.want, err)
		}
	}
}

// F57.a: a step is not done while its output leaves out a requirement due there, and it is done once the requirement is
// named or in the backlog.
func TestAStepAsksForWhatIsDue(t *testing.T) {
	h := []msg.Hold{{In: "fit/", Names: []msg.HoldRef{{Prefix: "F", From: "need/"}, {Prefix: "Q", From: "quality/"}}}}
	f := files.NewFake(files.Rules{})
	_ = f.Seed("need/a.md", []byte("- F1: It adds.\n- F2: It prints.\n\n| F3 | It beeps. |\n"))
	_ = f.Seed("quality/q.md", []byte("- Q1: It is quick.\n"))
	_ = f.Seed("fit/out.md", []byte("F1 goes to the adder.\n"))
	lack := func() string {
		got, err := Missing(h, f)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(got, "; ")
	}
	if got := lack(); !strings.Contains(got, "F2, F3 of need/") || !strings.Contains(got, "Q1 of quality/") {
		t.Errorf("due and not named: %s", got)
	}
	_ = f.Seed("need/a.md", []byte("- F1: It adds.\n- **F2:** Backlogged: not now. It prints.\n\n| F3 | backlogged: it beeps. |\n"))
	_ = f.Seed("quality/q.md", []byte("---\nid: Q1\nkind: requirement\nstate: backlogged\n---\n\n- Q1: It is quick.\n"))
	if got := lack(); got != "" {
		t.Errorf("in the backlog: %s", got)
	}
}

// An id counts in prose and in the names of tests, and R1 is not R10.
func TestNamesAnItem(t *testing.T) {
	for text, want := range map[string]bool{"serves R1.": true, "(R1, R2)": true, "def test_r1_finds():": true,
		"func TestR1Finds(": true, "R01": true, "R10": false, "PR1": false, "var1": false, "R 1": false} {
		if names(text, "R1") != want {
			t.Errorf("%q: %v, want %v", text, !want, want)
		}
	}
}

// A short label takes an id, a name or a number: "From: UC1", "Weight: 5". It takes no filler.
func TestShortLabels(t *testing.T) {
	h := []msg.Hold{{In: "f.md", Items: &msg.HoldItems{Prefix: "F", Says: "one thing",
		Labels: []msg.Named{{Name: "From", Says: "the use case", Short: true}}}}}
	for value, good := range map[string]bool{"UC1": true, "UC1, V1.": true, "Git": true, "5": true, "x": false, "{}": false,
		"": false, "TODO": false, "-": false} {
		f := files.NewFake(files.Rules{})
		_ = f.Seed("f.md", []byte("- F1: It adds up. From: "+value+"\n"))
		if got, _ := Missing(h, f); (len(got) == 0) != good {
			t.Errorf("From: %q gives %v, want good %v", value, got, good)
		}
	}
}

// The Work queue gives each gate its state (PS5.1): not ready while its preparation is not green, then open, then
// passed once its report has the verdict.
func TestGateStates(t *testing.T) {
	steps := []Step{{ID: "1.9"}, {ID: "gate-1", Gate: true, Inputs: []string{"1.9"}}}
	for want, of := range map[string]map[string]string{
		GateNotReady: {"1.9": OutOfDate, "gate-1": OutOfDate},
		GateOpen:     {"1.9": Green, "gate-1": OutOfDate},
		GatePassed:   {"1.9": Green, "gate-1": Green},
	} {
		if got := (States{Of: of}).Gates(steps); len(got) != 1 || got["gate-1"] != want {
			t.Errorf("%v gives %v, want %s", of, got, want)
		}
	}
}

// An output that rests on the register names its entries by their IDs, and each of them stands there with its probability, its
// impact and where it comes from. Who wrote an entry is not where it comes from.
func TestHoldOfTheRegister(t *testing.T) {
	const head = "| id | type | entry | probability | impact | tripwire | fallback | source | check |\n|---|---|---|---|---|---|---|---|---|\n"
	hold := []msg.Hold{{In: "ch1/top-risks/", Register: []msg.HoldEntry{{Prefix: "R", Says: "each top risk"}}}}
	for name, c := range map[string]struct {
		text, rows string
		want       []string
	}{
		"right":                 {"R1 and R2.", `| R1 | risk | a \| b | 2 | 3 |  |  | step 1.5 |  |` + "\n| R2 | risk | c | 1 | 1 |  |  | story 2 |  |\n", nil},
		"an older row":          {"R1", "| R1 | risk | a | 2 | 3 |  |  | step 1.5 |\n", nil},
		"no ID":                 {"The rain gets in.", "| R1 | risk | a | 2 | 3 |  |  | step 1.5 |  |\n", []string{"names no entry of the register"}},
		"no such entry":         {"R1 and R7", "| R1 | risk | a | 2 | 3 |  |  | step 1.5 |  |\n", []string{"names R7, and the register has no such entry"}},
		"no register":           {"R1", "", []string{"names R1, and the register has no such entry"}},
		"no numbers":            {"R1", "| R1 | risk | a |  |  |  |  | step 1.5 |  |\n", []string{"R1 of the register has no probability", "has no impact"}},
		"only who wrote it":     {"R1", "| R1 | risk | a | 2 | 3 |  |  | chat s-1 |  |\n", []string{"no word on where it comes from"}},
		"an entry nobody names": {"R1", "| R1 | risk | a | 2 | 3 |  |  | x |  |\n| R2 | risk | b |  |  |  |  |  |  |\n", nil},
	} {
		f := files.NewFake(files.Rules{})
		_ = f.Seed("ch1/top-risks/risks.md", []byte(c.text))
		if c.rows != "" {
			_ = f.Seed("docs/raid.md", []byte(head+c.rows))
		}
		got, err := Missing(hold, f)
		if err != nil || len(got) != len(c.want) {
			t.Errorf("%s: %q, %v; want %q", name, got, err, c.want)
			continue
		}
		for i, w := range c.want {
			if !strings.Contains(got[i], w) {
				t.Errorf("%s: %q; want %q", name, got[i], w)
			}
		}
	}
}

// serves: F61.i
// A decision with a high impact, or a middle one that is likely, has a tripwire and a fallback in the register; one with a lower impact needs none.
func TestAHighEntryHasATripwireAndAFallback(t *testing.T) {
	const head = "| id | type | entry | probability | impact | tripwire | fallback | source | check |\n|---|---|---|---|---|---|---|---|---|\n"
	for row, want := range map[string]bool{
		"| DEC1 | decision | a | 2 | 3 |  |  | F1 |  |\n":                         true,
		"| DEC1 | decision | a | 3 | 3 |  |  | F1 |  |\n":                         false,
		"| DEC1 | decision | a | 4 | 2 |  |  | F1 |  |\n":                         true,
		"| DEC1 | decision | a | 2 | 4 |  |  | F1 |  |\n":                         false,
		"| DEC1 | decision | a | 2 | 5 | it slows down |  | F1 |  |\n":            false,
		"| DEC1 | decision | a | 2 | 5 | it slows down | the old one | F1 |  |\n": true,
	} {
		f := files.NewFake(files.Rules{})
		_ = f.Seed("d/d.md", []byte("DEC1"))
		_ = f.Seed("docs/raid.md", []byte(head+row))
		got, err := Missing([]msg.Hold{{In: "d/", Register: []msg.HoldEntry{{Prefix: "DEC", Says: "each decision", High: true}}}}, f)
		if err != nil || (len(got) == 0) != want || !want && !strings.Contains(got[0], "no tripwire or no fallback: se raid change DEC1") {
			t.Errorf("%s: %q, %v", row, got, err)
		}
	}
}

// Items that there need not be are held to their fields when they are there; and a requirement says shall or should.
func TestHoldOfAnItemThatMayLack(t *testing.T) {
	hold := []msg.Hold{
		{In: "r/", Items: &msg.HoldItems{Prefix: "F", Says: "one requirement", OneOf: []string{"shall", "should"}, Labels: []msg.Named{{Name: "From", Says: "its source", Short: true}}}},
		{In: "r/", Items: &msg.HoldItems{Prefix: "C", Says: "one constraint", Optional: true, OneOf: []string{"shall", "should"}, Labels: []msg.Named{{Name: "From", Says: "its source", Short: true}}}},
	}
	for text, want := range map[string]string{
		"- F1: The pump shall stop at once. From: UC1.\n":                                                  "",
		"- F1: The pump stops at once. From: UC1.\n":                                                       "F1 of r/ has none of the words shall, should",
		"- F1: The pump shall stop at once. From: UC1.\n- C1: The pump should run on 12 volt.\n":           `C1 of r/ has no "From: ..."`,
		"- F1: The pump shall stop at once.\n- C1: The pump should run on 12 volt. From: UC2, the boat.\n": `F1 of r/ has no "From: ..."`,
	} {
		f := files.NewFake(files.Rules{})
		_ = f.Seed("r/a.md", []byte(text))
		got, err := Missing(hold, f)
		if err != nil || (want == "") != (len(got) == 0) || want != "" && (len(got) != 1 || !strings.Contains(got[0], want)) {
			t.Errorf("%q: %q, %v; want %q", text, got, err, want)
		}
	}
}

// A hold may ask for a table: its rows and columns by the start of their names, and a mark in a cell.
func TestHoldOfATable(t *testing.T) {
	hold := []msg.Hold{{In: "m/", Table: &msg.HoldTable{Says: "the cells that apply", Rows: []string{"Security", "Safety"}, Columns: []string{"1", "5a"}}}}
	for text, want := range map[string]string{
		"| what | 1 engineering | **5a** operation |\n|---|---|---|\n| UC1 Pump | x | |\n| Security | | |\n| safety of people | | |\n": "",
		"| what | 1 | 5a |\n|---|---|---|\n| Security | x | |\n":                                                                       "has no row for Safety",
		"| what | 1 | 5b |\n|---|---|---|\n| Security | x | |\n| Safety | | |\n":                                                       "has no column for 5a",
		"| what | 1 | 5a |\n|---|---|---|\n| Security | | |\n| Safety | | |\n":                                                         "has no mark",
		"Security applies in 5a.\n": "has no table",
	} {
		f := files.NewFake(files.Rules{})
		_ = f.Seed("m/a.md", []byte("## Matrix\n\n"+text))
		got, err := Missing(hold, f)
		if err != nil || (want == "") != (len(got) == 0) || want != "" && (len(got) != 1 || !strings.Contains(got[0], want)) {
			t.Errorf("%q: %q, %v; want %q", text, got, err, want)
		}
	}
}

// serves: F61.i
// A row that the line of the hold names as one that never applies may be left out, also when the line goes on as a list. Any other row is asked for.
func TestARowThatNeverApplies(t *testing.T) {
	hold := []msg.Hold{{In: "m/", Table: &msg.HoldTable{Says: "the cells that apply", Rows: []string{"Security", "Safety"}, Columns: []string{"1"}, Settled: "Settled"},
		Lines: []msg.Named{{Name: "Settled", Says: "what never applies", None: true}}}}
	const table = "| what | 1 |\n|---|---|\n| UC1 | x |\n"
	for text, want := range map[string]string{
		table + "\nSettled: security and safety never apply, as nobody is there.\n":      "",
		table + "\nSettled:\n- Security: nobody is there\n- Safety: it has no motor\n":   "",
		table + "\nSettled: security never applies, as nobody is there.\n":               "no row for Safety",
		table + "\nSettled: none\n\nSafety and security are fine.\n":                     "no row for Security, Safety",
		table + "| Safety | |\n\nSettled: security never applies, as nobody is there.\n": "",
	} {
		f := files.NewFake(files.Rules{})
		_ = f.Seed("m/a.md", []byte(text))
		got, err := Missing(hold, f)
		if all := strings.Join(got, "; "); err != nil || (want == "") != (all == "") || !strings.Contains(all, want) {
			t.Errorf("%q: %q, %v; want %q", text, all, err, want)
		}
	}
}

// A label can ask for each facet of its item, and for entries that the register has. A section can take a short answer.
func TestLabelsOfFacetsAndOfTheRegister(t *testing.T) {
	hold := []msg.Hold{{In: "r/", Sections: []msg.Named{{Name: "People", Says: "who", Short: true}}, Items: &msg.HoldItems{Prefix: "F", Says: "one requirement", Labels: []msg.Named{
		{Name: "Verification", Says: "its test", Short: true, Facets: true}, {Name: "Relies on", Says: "its assumptions", Short: true, Register: true, None: true}}}}}
	const facets = "- F1: The pump shall help:\n  a. Start: it starts.\n  b. Stop: it stops.\n"
	for text, want := range map[string]string{
		facets + "  Verification: a. test; b. inspection. Relies on: A1.\n":                      "",
		facets + "  Verification: a, b. Test. Relies on: none.\n":                                "",
		facets + "  Verification: a to b. Test. Relies on: A1.\n":                                "",
		facets + "  Verification: Test per facet. Relies on: A1.\n":                              "",
		facets + "  Verification: a and b: test. Relies on: A1.\n":                               "",
		facets + "  Verification: Demonstration with a boat; a tool decides b. Relies on: A1.\n": "",
		facets + "  c. Backlogged: it sings.\n  Verification: a, b. Test. Relies on: A1.\n":      "",
		facets + "  Verification: a. a test of a pump. Relies on: A1.\n":                         `does not name the facet b`,
		"- F1: The pump shall start at once. Verification: test. Relies on: A1, A7.\n":           `names A7, and the register has no such entry`,
		"- F1: The pump shall start at once. Verification: test. Relies on: A2.\n":               `A2 of the register has no word on where it comes from`,
	} {
		f := files.NewFake(files.Rules{})
		_ = f.Seed("r/a.md", []byte("## People\n\nKim (S1)\n\n## Rest\n\n"+text))
		_ = f.Seed("docs/raid.md", []byte("| A1 | assumption | a | 1 | 1 |  |  | S1 |  |\n| A2 | assumption | b | 1 | 1 |  |  | person |  |\n"))
		got, err := Missing(hold, f)
		if err != nil || (want == "") != (len(got) == 0) || want != "" && (len(got) != 1 || !strings.Contains(got[0], want)) {
			t.Errorf("%q: %q, %v; want %q", text, got, err, want)
		}
	}
}

// Items that are known by their names, in the forms that people write, with or with no ID; another output names each of them.
func TestHoldOfNamedItems(t *testing.T) {
	labels := []msg.Named{{Name: "Need", Says: "the need"}, {Name: "Boat", Says: "what the boat does about it"}, {Name: "Measure", Says: "what is counted"}}
	hold := []msg.Hold{{In: "v/", Named: &msg.HoldNamed{Says: "one value", Labels: labels}}}
	const rest = "Boat: it pumps by itself at night. Measure: how many boats are wet."
	for name, c := range map[string]struct{ text, want, names string }{
		"headings":        {"# Values\n\n## Dry boat\n\nNeed: the rain fills it.\n\nBoat: it pumps by itself.\n\nMeasure: how many boats are wet.\n\n## Little work\n\n**Need:** the owner lives far away.\n" + rest, "", "Dry boat, Little work"},
		"a list, IDs":     {"- V1: Dry boat. Need: the rain fills it. " + rest + "\n- **V2** Little work: Need: the owner lives far away. " + rest, "", "V1, V2"},
		"labels in lists": {"## Dry boat\n\n- Need: the rain fills it.\n- Boat: it pumps by itself.\n- Measure: how many boats are wet.\n", "", "the dry boat"},
		"bold names":      {"**Dry boat**\nNeed: the rain fills it.\n" + rest, "", "dry boat"},
		"a label lacks":   {"## Dry boat\n\nNeed: the rain fills it.\nMeasure: how many boats are wet.\n", `"Dry boat" of v/ has no "Boat: ..."`, "Dry boat"},
		"none":            {"A boat should be dry in the rain.", "v/ has none", ""},
		"not named":       {"## Dry boat\n\nNeed: the rain fills it.\n" + rest, "", ""},
	} {
		f := files.NewFake(files.Rules{})
		_ = f.Seed("v/a.md", []byte(c.text))
		got, err := Missing(hold, f)
		if err != nil || (c.want == "") != (len(got) == 0) || c.want != "" && (len(got) != 1 || !strings.Contains(got[0], c.want)) {
			t.Errorf("%s: %q, %v; want %q", name, got, err, c.want)
		}
		_ = f.Seed("s/a.md", []byte("The stories answer this: "+c.names+"."))
		got, err = Missing([]msg.Hold{{In: "s/", Titles: []msg.HoldTitle{{By: "Need", From: "v/"}}}}, f)
		if want := name == "not named"; err != nil || (len(got) == 1) != want || want && !strings.Contains(got[0], `does not name "Dry boat"`) {
			t.Errorf("%s: named %q: %q, %v", name, c.names, got, err)
		}
	}
}

// Stories in the form of a page each: the name of a label alone on its line, the steps as a table; use cases name them in a list.
func TestStoriesByTheirName(t *testing.T) {
	hold := []msg.Hold{{In: "s/", Named: &msg.HoldNamed{Says: "one story", Labels: []msg.Named{{Name: "Want", Says: "the want"}, {Name: "Steps", Says: "the steps", Table: true}, {Name: "Assumes", Says: "what it assumes", Short: true}}}}}
	const rest = "\n\n**Want**\n\nAs an owner, I want a dry boat.\n\n| You do | It does |\n|---|---|\n| go home | pumps |\n\nAssumes: rain.\n"
	f := files.NewFake(files.Rules{})
	for name, id := range map[string]string{"a": "1: the rain", "b": "3.1: the frost", "c": "4: the wave"} {
		_ = f.Seed("s/"+name+".md", []byte("# Story "+id+rest))
	}
	if got, err := Missing(hold, f); err != nil || len(got) > 0 {
		t.Errorf("%q %v", got, err)
	}
	hold[0].Named.Number = "Story"
	_ = f.Seed("s/e.md", []byte("# The fog"+rest))
	if got, err := Missing(hold, f); err != nil || len(got) > 0 { // a story with no number is no fault
		t.Errorf("%q %v", got, err)
	}
	if got, err := Unnumbered(hold, f); err != nil || !slices.Equal(got, []string{`"The fog" of s/`}) {
		t.Errorf("with no number: %q %v", got, err)
	}
	if got := Asks(hold[0]); !strings.Contains(got, `a heading with its number and its name, such as "## Story 1: <name>": one story`) {
		t.Errorf("SE does not say how a story begins: %s", got)
	}
	_ = f.Remove("s/e.md", "")
	hold[0].Named.Number = ""
	_ = f.Seed("s/d.md", []byte("# Story 5: the thief\n\n## Want\n\nAs an owner, I want to keep my boat.\n\nAssumes: a thief.\n"))
	if got, err := Missing(hold, f); err != nil || len(got) != 1 || !strings.Contains(got[0], `"the thief" of s/ has no "Steps: ..."`) {
		t.Errorf("%q %v", got, err)
	}
	for text, lack := range map[string]string{
		"From: stories 1, 3.1, 4 and 5.":            "",
		"From: stories 1–5, story 3.1.":             "",
		"The rain, the frost, the wave, the thief.": "",
		"From: stories 1 and 3.1, story 5.":         "the wave",
		"From: story 3.1. In day 1, 4 and 5.":       "the rain",
	} {
		_ = f.Seed("u/a.md", []byte(text))
		got, err := Missing([]msg.Hold{{In: "u/", Titles: []msg.HoldTitle{{By: "Want", From: "s/"}}}}, f)
		if err != nil || (lack == "") != (len(got) == 0) || lack != "" && !strings.Contains(got[0], lack) {
			t.Errorf("%q: %q %v; want %q", text, got, err, lack)
		}
	}
}

// A heading can say its chapter before its name, and a line can stand inside a paragraph.
func TestWhereThePersonWroteIt(t *testing.T) {
	hold := []msg.Hold{{In: "p/", Sections: []msg.Named{{Name: "Pitch", Says: "the pitch"}}, Lines: []msg.Named{{Name: "Settled", Says: "what never applies"}}}}
	for text, want := range map[string]int{
		"# Chapter 1 · 1.9 Pitch\n\nA box keeps the boat dry. Settled: phase 2 never applies.\n": 0,
		"# 1.9 Pitch\n\nA box keeps the boat dry.\n\nSettled: phase 2 never applies.\n":          0,
		"# Our pitch\n\nA box keeps the boat dry, and nothing is settled: we wait.\n":            2,
	} {
		f := files.NewFake(files.Rules{})
		_ = f.Seed("p/a.md", []byte(text))
		if got, err := Missing(hold, f); err != nil || len(got) != want {
			t.Errorf("%q: %q %v; want %d", text, got, err, want)
		}
	}
}

// A file that is one item, with its fields in the front matter and a heading for each label, is held as an item in a text is.
func TestAFileThatIsAnItem(t *testing.T) {
	hold := []msg.Hold{{In: "r/", Items: &msg.HoldItems{Prefix: "Q", Says: "one quality", OneOf: []string{"shall", "should"}, Labels: []msg.Named{
		{Name: "Kind", Says: "its sub-characteristic", Short: true, OneOf: []string{"co-existence", "capacity"}}, {Name: "Phase", Says: "its phase", Short: true, OneOf: []string{"4", "5a"}},
		{Name: "Verification", Says: "how", Short: true, Facets: true, OneOf: []string{"test", "analy"}}, {Name: "Why", Says: "the reason"}, {Name: "From", Says: "its source", Short: true},
		{Name: "Adds", Says: "what is new", Short: true}}}}}
	const file = "---\nid: Q3\ntype: quality\nqualities: [\"Compatibility: co-existence\"]\nphases: [5a, \"8\"]\nfrom: [UC6]\n---\n\nSE shall change no file:\n\na. Machine: none.\n\nb. Project: none.\n\n" +
		"## Verification\n\nTest per facet: run it\n\n## Why\n\nYour machine stays yours\n\nQ9 is another one\n\n## Adds\n\n5 minutes\n\n## Proposed, not decided\n\nKind: other\n"
	for name, c := range map[string]struct{ old, new, want string }{
		"right":             {"", "", ""},
		"no phase":          {`phases: [5a, "8"]`, `phases: ["40"]`, `"Phase:" has none of 4, 5a`},
		"another kind":      {"co-existence", "beauty", `"Kind:" has none of co-existence, capacity`},
		"no way to look":    {"Test per facet: run it", "a, b. Somehow", `"Verification:" has none of test, analy`},
		"a facet with none": {"Test per facet: run it", "a. Analysis", "does not name the facet b"},
		"no why":            {"## Why\n\nYour machine stays yours\n\nQ9 is another one\n\n", "", `has no "Why: ..."`},
	} {
		f := files.NewFake(files.Rules{})
		_ = f.Seed("r/Q3.md", []byte(strings.Replace(file, c.old, c.new, 1)))
		got, err := Missing(hold, f)
		if err != nil || (c.want == "") != (len(got) == 0) || c.want != "" && (len(got) != 1 || !strings.Contains(got[0], c.want)) {
			t.Errorf("%s: %q %v; want %q", name, got, err, c.want)
		}
	}
}

// An item that one of two outputs may name counts in either; and "none" is an answer where the step says so.
func TestNamedInEitherOutput(t *testing.T) {
	hold := []msg.Hold{{In: "q/", Lines: []msg.Named{{Name: "Settled", Says: "what never applies", None: true}}, Names: []msg.HoldRef{{Prefix: "UC", From: "u/", Also: "f/"}}, Titles: []msg.HoldTitle{{By: "Need", From: "v/", Also: "f/"}}}}
	f := files.NewFake(files.Rules{})
	_ = f.Seed("u/a.md", []byte("- UC1: Keep it dry.\n- UC2: Empty it.\n"))
	_ = f.Seed("v/a.md", []byte("## Dry boat\n\nNeed: it rains a lot.\n"))
	_ = f.Seed("f/a.md", []byte("From: UC1, dry boat.\n"))
	_ = f.Seed("q/a.md", []byte("Settled: none.\n\nFrom: UC2.\n"))
	if got, err := Missing(hold, f); err != nil || len(got) > 0 {
		t.Errorf("%q %v", got, err)
	}
	_ = f.Seed("f/a.md", []byte("From: UC7.\n"))
	if got, err := Missing(hold, f); err != nil || len(got) != 2 || !strings.Contains(got[0]+got[1], "q/ or f/ does not name UC1") || !strings.Contains(got[0]+got[1], `"Dry boat"`) {
		t.Errorf("%q %v", got, err)
	}
}

// The name of a facet and a word of a sentence are no labels: the item still has to have the real one.
func TestALabelInTheTextIsNoField(t *testing.T) {
	hold := []msg.Hold{{In: "r/", Items: &msg.HoldItems{Prefix: "Q", Says: "one quality", Labels: []msg.Named{{Name: "Why", Says: "the reason"}, {Name: "From", Says: "its source", Short: true}}}}}
	for text, want := range map[string]string{
		"- Q5: It shall say:\n  c. Remedy: one action.\n  d. Why: a link to the page.\n  Why: a stop with no way out blocks you.\n  From: UC5.\n": "",
		"- Q5: It shall say:\n  c. Remedy: one action.\n  d. Why: a link to the page.\n  From: UC5.\n":                                            `has no "Why: ..."`,
		"- Q5: It shall keep who set it, when and why: nobody must guess. From: UC5.\n":                                                           `has no "Why: ..."`,
		"- Q5: It shall say what is wrong. Why: a stop with no way out blocks you. From: UC5.\n":                                                  "",
		"- Q5: It shall say what is wrong.\n  - **why:** a stop with no way out blocks you.\n  - from: UC5.\n":                                    "",
	} {
		f := files.NewFake(files.Rules{})
		_ = f.Seed("r/a.md", []byte(text))
		got, err := Missing(hold, f)
		if err != nil || (want == "") != (len(got) == 0) || want != "" && (len(got) != 1 || !strings.Contains(got[0], want)) {
			t.Errorf("%q: %q %v; want %q", text, got, err, want)
		}
	}
}

// "DEC1 to DEC4" names each entry between that the register has; a gap in the numbers is no fault. "none" is an answer where the step says so.
func TestARangeOfEntries(t *testing.T) {
	hold := []msg.Hold{{In: "a/", Register: []msg.HoldEntry{{Prefix: "A", Says: "each assumption", None: true}, {Prefix: "DEC", Says: "each decision", Optional: true}}}}
	const rows = "| DEC1 | decision | a | 1 | 1 |  |  | 5.4 |  |\n| DEC2 | decision | b |  | 1 |  |  | 5.4 |  |\n| DEC4 | decision | c | 1 | 1 |  |  | 5.4 |  |\n"
	for text, want := range map[string]string{
		"# Assumptions\n\nnone\n\nDEC1 and DEC4.\n":              "",
		"# Assumptions\n\nAssumptions: none.\n":                  "",
		"# Assumptions\n\nnone\n\nDEC1 to DEC4.\n":               "DEC2 of the register has no probability",
		"# Assumptions\n\nnone\n\nDEC4 to DEC6.\n":               "names DEC6, and the register has no such entry",
		"# Assumptions\n\nWe looked, and none of them is new.\n": "names no entry of the register",
	} {
		f := files.NewFake(files.Rules{})
		_ = f.Seed("a/a.md", []byte(text))
		_ = f.Seed("docs/raid.md", []byte(rows))
		got, err := Missing(hold, f)
		if err != nil || (want == "") != (len(got) == 0) || want != "" && (len(got) != 1 || !strings.Contains(got[0], want)) {
			t.Errorf("%q: %q %v; want %q", text, got, err, want)
		}
	}
}

// The register may have a file for each entry: a step finds its entries there too.
func TestHoldOfARegisterInFiles(t *testing.T) {
	hold := []msg.Hold{{In: "a/", Register: []msg.HoldEntry{{Prefix: "R", Says: "each top risk"}}}}
	f := files.NewFake(files.Rules{})
	_ = f.Seed("raid/R1.md", []byte("---\nid: R1\ntype: risk\nprobability: 4\nimpact: 5\nfrom: \"1.6 Top risks; L2\"\n---\n\nIt costs too much\n"))
	_ = f.Seed("raid/R2.md", []byte("---\nid: R2\ntype: risk\nimpact: 5\nfrom: person\n---\n\nIt grows back\n"))
	for text, want := range map[string][]string{"R1.": nil, "R1, R2.": {"R2 of the register has no probability", "R2 of the register has no word on where it comes from"}, "R1, R3.": {"names R3, and the register has no such entry"}} {
		_ = f.Seed("a/a.md", []byte(text))
		got, err := Missing(hold, f)
		if err != nil || len(got) != len(want) {
			t.Errorf("%q: %q %v; want %q", text, got, err, want)
			continue
		}
		for i, w := range want {
			if !strings.Contains(got[i], w) {
				t.Errorf("%q: %q; want %q", text, got[i], w)
			}
		}
	}
}

// An entry with a file of its own has a tripwire and a fallback too: a high one needs both, and the question to the person shows them.
func TestAHighEntryInAFile(t *testing.T) {
	hold := []msg.Hold{{In: "a/", Person: []string{"Is each rating right?"}, Register: []msg.HoldEntry{{Prefix: "DEC", Says: "each decision", High: true}}}}
	f := files.NewFake(files.Rules{})
	_ = f.Seed("a/a.md", []byte("DEC1, DEC2.\n"))
	_ = f.Seed("raid/DEC1.md", []byte("---\nid: DEC1\ntype: decision\nprobability: 2\nimpact: 5\nfrom: 5.4\ntripwire: it is silent\nfallback: a lamp\n---\n\nRing with the bell.\n\nWhy: it is loud.\n"))
	_ = f.Seed("raid/DEC2.md", []byte("---\nid: DEC2\ntype: decision\nprobability: 2\nimpact: 5\nfrom: 5.4\n---\n\nPaint it red.\n"))
	if got, err := Missing(hold, f); err != nil || len(got) != 1 || !strings.Contains(got[0], "DEC2 of the register has the probability 2 and the impact 5, and no tripwire") {
		t.Errorf("%q %v", got, err)
	}
	lines, where, err := Ratings(hold, f)
	want := []string{"DEC1 Ring with the bell: probability 2, impact 5, tripwire: it is silent, fallback: a lamp", "DEC2 Paint it red: probability 2, impact 5"}
	if err != nil || where != "raid/" || !slices.Equal(lines, want) {
		t.Errorf("%q in %q, %v; want %q", lines, where, err, want)
	}
}
