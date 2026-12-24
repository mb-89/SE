package raid

import (
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/resolve"
	"se/internal/sedoc"
	"se/std"
)

func world() (sio.IO, *files.Fake) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	return sio.IO{Files: tree, Harness: harness.NewFake(nil), Env: map[string]string{}}, tree
}

// raids seeds one entry of the register for each text of fields and body, with the ID in front: "R1: type: risk; impact: 5 | It breaks".
func raids(tree *files.Fake, entries ...string) {
	for _, e := range entries {
		id, rest, _ := strings.Cut(e, ": ")
		fields, body, _ := strings.Cut(rest, " | ")
		_ = tree.Seed("raid/"+id+".md", []byte("---\nid: "+id+"\ntemplate: se-std/item/raid\n"+strings.ReplaceAll(fields, "; ", "\n")+"\n---\n\n"+body+"\n"))
	}
}

// C09 error 2, E8: the release reads the open risks of impact 4 or more. A closed one is none, and neither is an issue.
func TestHighRisksOfTheRegister(t *testing.T) {
	_, tree := world()
	if high, err := HighRisks(tree); err != nil || high != nil {
		t.Errorf("no register: %q %v", high, err)
	}
	raids(tree, "R1: type: risk; probability: 2; impact: 5; tripwire: a sign | One", "R2: type: risk; probability: 2; impact: 4; tripwire: b; state: 'closed: pinned' | Two",
		"R3: type: risk; probability: 3; impact: 3 | Small", "I1: type: issue; impact: 5 | Four")
	if high, err := HighRisks(tree); err != nil || !slices.Equal(high, []string{"R1 One (P2 I5; tripwire: a sign)"}) {
		t.Errorf("high risks: %q %v", high, err)
	}
}

// An entry that SE cannot read as the template has it could be a high risk: the release names it, with and without a template line.
func TestAnUnclearRiskIsNotLeftOut(t *testing.T) {
	for text, want := range map[string]string{
		"type: Risk\nimpact: 5":                                   `the type is "Risk"`,
		"type: risk\nimpact: high":                                `the impact of the risk is "high"`,
		"type: risk\nimpact: 9":                                   `the impact of the risk is "9"`,
		"template: se-std/item/raid\ntype: risk\nse-state: draft": `the impact of the risk is ""`,
		"type: issue":                                             "",
	} {
		_, tree := world()
		_ = tree.Seed("raid/R1.md", []byte("---\n"+text+"\n---\n\nIt breaks\n"))
		_ = tree.Seed("raid/notes.md", []byte("---\ntype: page\n---\n\nMine\n"))
		_, err := HighRisks(tree)
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), "raid/R1.md: "+want)) {
			t.Errorf("%q: %v; want %q", text, err, want)
		}
	}
}

// The table of an older SE is read no more: the release and the retro say so, for no risk is left out in silence. A page of the
// person at that path is none.
func TestTheTableOfAnOlderSEIsNamed(t *testing.T) {
	_, tree := world()
	_ = tree.Seed(table, []byte("---\nformat: raid/1\n---\n\n| id |\n"))
	if _, err := HighRisks(tree); err == nil || !strings.Contains(err.Error(), "docs/raid.md is the table of an older SE") || !strings.Contains(err.Error(), "raid/R1.md") {
		t.Errorf("the table: %v", err)
	}
	_ = tree.Seed(table, []byte("# Our risks\n"))
	if _, err := HighRisks(tree); err != nil {
		t.Errorf("a page: %v", err)
	}
}

// C09 use 1, F22: the retro runs the check of each open entry (sh -c) and names those whose check exits 0: "R1 a".
// serves: F22.c
func TestRaidChecks(t *testing.T) {
	x, tree := world()
	progs := programs.NewFake()
	x.Programs = progs
	raids(tree, "R1: type: risk; impact: 3; check: test -f trip.txt | a", "R2: type: risk; impact: 3; check: test -f none.txt | b", "I1: type: issue | c", "R3: type: risk; check: 'true'; state: 'closed: gone' | d")
	progs.Teach("sh -c test -f trip.txt", sio.Result{})
	progs.Teach("sh -c test -f none.txt", sio.Result{Exit: 1})
	if got, _, err := CameTrue(x); err != nil || !slices.Equal(got, []string{"R1 a"}) {
		t.Fatalf("%v %v", got, err)
	}
}

// serves: F22
// An entry in a file of its own, raid/R4.md, counts as one: an open high risk stops a release, and a
// check that comes true is named. A closed one is none of these.
func TestRaidReadsTheFiles(t *testing.T) {
	_, tree := world()
	seed := func(id, state string) {
		_ = tree.Seed("raid/"+id+".md", []byte("---\nid: "+id+"\ntemplate: \"se-std/item/raid\"\ntype: risk\nprobability: 4\nimpact: 5\nstate: "+
			state+"\ntripwire: 'it''s so'\ncheck: test -f trip.txt\n---\n\nThe process\ndegenerates\n\n## Notes\n\nMore.\n"))
	}
	seed("R4", "open")
	seed("R7", "'closed: Gate 3'")
	_ = tree.Seed("raid/README.md", []byte("# No entry\n"))
	b, _ := tree.Read("raid/R4.md")
	_ = tree.Seed("raid/R4.md", []byte(strings.ReplaceAll(string(b), "\n", "\r\n"))) // as an editor of Windows writes it
	high, err := HighRisks(tree)
	if want := "R4 The process degenerates (P4 I5; tripwire: it's so)"; err != nil || len(high) != 1 || high[0] != want {
		t.Errorf("%q %v; want %q", high, err, want)
	}
	_ = tree.Seed("raid/R8.md", []byte("# Costs\n"))
	if _, err := HighRisks(tree); err == nil || !strings.Contains(err.Error(), "raid/R8.md") {
		t.Errorf("an entry with no front matter: %v; want its name", err)
	}
	tree.Delete("raid/R8.md")
	_ = tree.Seed("raid/R9.md", []byte("---\ntype: [\n---\n\nx\n"))
	if _, err := HighRisks(tree); err == nil || !strings.Contains(err.Error(), "raid/R9.md") {
		t.Errorf("a broken file: %v; want its name", err)
	}
}

// PS2.8: the template and the release report agree from which impact on a risk is high.
func TestHighImpactAgrees(t *testing.T) {
	tmpl, err := sedoc.Load(std.FS, "item/raid")
	if err != nil {
		t.Fatal(err)
	}
	for impact := 1; impact <= 5; impact++ {
		errs := tmpl.Check(map[string]any{"type": "risk", "probability": 1, "impact": impact, "body": map[string]any{"lead": "x"}}, sedoc.Complete)
		if high := impact >= highImpact; (len(errs) > 0) != high {
			t.Errorf("impact %d: %+v; want a tripwire asked for: %v", impact, errs, high)
		}
	}
}
