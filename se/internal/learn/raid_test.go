package learn

import (
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/sedoc"
	"se/std"
)

func project() (doorset.IO, *fakefiles.Fake) {
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	return doorset.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Env: map[string]string{},
		Clock: clock.NewFake(time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC))}, tree
}

// C31 use 3: the bench times each use on the reference task's scale, warns over a limit or when a use is not
// timed, and keeps the run in .se/bench/ (bench/1). The clock moves only when a use moves it.
func TestBench(t *testing.T) {
	x, tree := project()
	c := x.Clock.(*clock.Fake)
	c.SetReference(time.Second) // the reference task takes 1 s: times double
	uses := []Use{
		{Name: "hook", Limit: 0.2, Run: func(doorset.IO) error { c.Advance(50 * time.Millisecond); return nil }},
		{Name: "checkpoint", Limit: 1, Run: BenchCommit},
		{Name: "prose", Limit: 1, Run: func(doorset.IO) error { c.Advance(time.Second); return nil }},
		{Name: "trace", Limit: 2},
	}
	a := Bench(x, nil, "", uses, LiveAsk{})
	if a.Kind != cli.Done || !strings.HasPrefix(a.Result,
		"overhead per use (limit): hook 0.10 s (0.2), checkpoint 0.00 s (1), prose 2.00 s (1), trace not timed yet (2)\n") {
		t.Fatalf("%+v", a)
	}
	if len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "prose takes 2.00 s") { // a use not built yet is no warning
		t.Errorf("warnings: %+v", a.Warnings)
	}
	b, err := tree.Read(".se/bench/20261209T100000Z.json")
	if err != nil || !strings.Contains(string(b), `"format": "bench/1"`) || !strings.Contains(string(b), `"seconds": null`) {
		t.Errorf("record %s %v", b, err)
	}
	if n, _ := tree.Read(benchRepo + "/" + benchFile); string(n) != "1\n" {
		t.Errorf("scratch commit: %q", n)
	}
	if a := Bench(x, nil, "", uses[1:2], LiveAsk{}); a.Kind != cli.Done || len(a.Warnings) != 0 {
		t.Errorf("second run: %+v", a)
	}
	progs := programs.NewFake()
	x.Programs = progs
	if a := Bench(x, []string{"--agent"}, "", uses, LiveAsk{}); a.Kind != cli.Critical || !strings.Contains(a.Note.Cause, "not timed") {
		t.Errorf("--agent, no harness: %+v", a)
	}
	progs.TeachProgram("claude", func(args []string, _ string) sio.Result {
		c.Sleep(map[bool]time.Duration{true: 3 * time.Second, false: 5 * time.Second}[slices.Contains(args, "--agent")])
		return sio.Result{}
	})
	if a := Bench(x, []string{"--agent"}, "", uses, LiveAsk{}); a.Result != "reference task with SE: 60 % of the plain agent's time (limit 80 %)" {
		t.Errorf("--agent: %+v", a)
	}
	if a := Bench(x, nil, "se new <name> starts an SE project", uses, LiveAsk{}); a.Kind != cli.Refusal {
		t.Errorf("foreign project: %+v", a)
	}
}

// raids seeds one entry of the register for each text of fields and body, with the ID in front: "R1: type: risk; impact: 5 | It breaks".
func raids(tree *fakefiles.Fake, entries ...string) {
	for _, e := range entries {
		id, rest, _ := strings.Cut(e, ": ")
		fields, body, _ := strings.Cut(rest, " | ")
		_ = tree.Seed("raid/"+id+".md", []byte("---\nid: "+id+"\ntemplate: se-std/item/raid\n"+strings.ReplaceAll(fields, "; ", "\n")+"\n---\n\n"+body+"\n"))
	}
}

// C09 error 2, E8: the release reads the open risks of impact 4 or more. A closed one is none, and neither is an issue.
func TestHighRisksOfTheRegister(t *testing.T) {
	_, tree := project()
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
		_, tree := project()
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
	_, tree := project()
	_ = tree.Seed(raidTable, []byte("---\nformat: raid/1\n---\n\n| id |\n"))
	if _, err := HighRisks(tree); err == nil || !strings.Contains(err.Error(), "docs/raid.md is the table of an older SE") || !strings.Contains(err.Error(), "raid/R1.md") {
		t.Errorf("the table: %v", err)
	}
	_ = tree.Seed(raidTable, []byte("# Our risks\n"))
	if _, err := HighRisks(tree); err != nil {
		t.Errorf("a page: %v", err)
	}
}

// C09 use 1, F22: the retro runs the check of each open entry (sh -c) and names those whose check exits 0: "R1 a".
// serves: F22.c
func TestRaidChecks(t *testing.T) {
	x, tree := project()
	progs := programs.NewFake()
	x.Programs = progs
	raids(tree, "R1: type: risk; impact: 3; check: test -f trip.txt | a", "R2: type: risk; impact: 3; check: test -f none.txt | b", "I1: type: issue | c", "R3: type: risk; check: 'true'; state: 'closed: gone' | d")
	progs.Teach("sh -c test -f trip.txt", sio.Result{})
	progs.Teach("sh -c test -f none.txt", sio.Result{Exit: 1})
	entries, err := loadRaid(tree)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := cameTrue(x, entries); err != nil || !slices.Equal(got, []string{"R1 a"}) {
		t.Fatalf("%v %v", got, err)
	}
}

// serves: F22
// An entry in a file of its own, raid/R4.md, counts as one: an open high risk stops a release, and a
// check that comes true is named. A closed one is none of these.
func TestRaidReadsTheFiles(t *testing.T) {
	_, tree := project()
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
