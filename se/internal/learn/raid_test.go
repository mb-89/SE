package learn

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/sedoc"
	"se/std"
)

func project() (sio.IO, *files.Fake) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	return sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Env: map[string]string{},
		Clock: clock.NewFake(time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC))}, tree
}

// C31 use 3: the bench times each use on the reference task's scale, warns over a limit or when a use is not
// timed, and keeps the run in .se/bench/ (bench/1). The clock moves only when a use moves it.
func TestBench(t *testing.T) {
	x, tree := project()
	c := x.Clock.(*clock.Fake)
	c.SetReference(time.Second) // the reference task takes 1 s: times double
	uses := []Use{
		{Name: "hook", Limit: 0.2, Run: func(sio.IO) error { c.Advance(50 * time.Millisecond); return nil }},
		{Name: "checkpoint", Limit: 1, Run: BenchCommit},
		{Name: "prose", Limit: 1, Run: func(sio.IO) error { c.Advance(time.Second); return nil }},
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
	if n, _ := tree.Read(benchRepo + "/" + raidPath); string(n) != "1\n" {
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

// Finding 11 of the wave 3 review (C43 use 2, C41 error 1): a register without its format line, or of a newer SE, is refused with
// the file's name: a release leaves no risk out in silence.
func TestRaidUnreadableIsRefusal(t *testing.T) {
	x, tree := project()
	_ = tree.Seed(raidPath, []byte("# RAID\n\n"+columns().row()+"\n"))
	_, err := HighRisks(x.Files)
	if _, _, _, ok := api.AsRefusal(err); !ok {
		t.Errorf("no format: %v", err)
	}
	_ = tree.Seed(raidPath, []byte("---\nformat: raid/2\n---\n"))
	if _, err := HighRisks(x.Files); !errors.As(err, new(api.Newer)) {
		t.Errorf("newer register read: %v", err)
	}
}

// C09 error 2, E8: the release reads the open risks of impact 4 or more. A closed one is none, and neither is an issue.
func TestHighRisksOfTheRegister(t *testing.T) {
	x, tree := project()
	_ = tree.Seed(raidPath, register("| R1 | risk | One | 2 | 5 | a \\| b |  | person |  |\n| R2 | risk | Two | 2 | 4 | b |  | person |  |\n| R3 | risk | Small | 3 | 3 |  |  | person |  |\n| I1 | issue | Four | 1 | 5 |  |  | person |  |\n",
		"- R2 closed 2026-12-09 by person: pinned\n"))
	if high, err := HighRisks(x.Files); err != nil || !slices.Equal(high, []string{"R1 One (P2 I5; tripwire: a | b)"}) {
		t.Errorf("high risks: %q %v", high, err)
	}
}

// C09 use 1, F22: a RAID entry keeps its check command; the retro runs each open one (sh -c) and names the entries
// whose check exits 0: "R1 a".
func TestRaidChecks(t *testing.T) {
	x, tree := project()
	progs := programs.NewFake()
	x.Programs = progs
	_ = tree.Seed(raidPath, register("| R1 | risk | a | 3 | 3 |  |  | person | test -f trip.txt |\n| R2 | risk | b | 2 | 2 |  |  | person | test -f none.txt |\n"+
		"| I1 | issue | c |  |  |  |  | person |  |\n| R3 | risk | d | 1 | 1 |  |  | person | true |\n", "- R3 closed 2026-12-09 by person: gone\n"))
	progs.Teach("sh -c test -f trip.txt", sio.Result{})
	progs.Teach("sh -c test -f none.txt", sio.Result{Exit: 1})
	progs.Teach("sh -c true", sio.Result{})
	got, err := cameTrue(x)
	if err != nil || !slices.Equal(got, []string{"R1 a"}) {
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
	_ = tree.Seed(raidPath, register("| R8 | risk | New | 1 | 1 |  |  | person |  |\n", ""))
	if high, err := HighRisks(tree); err != nil || len(high) != 1 {
		t.Errorf("with a row and a file: %q %v", high, err)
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

// row gives the entry as a row of the table.
func (e entry) row() string { return "| " + strings.Join(e[:], " | ") + " |" }

// raidGate is the gate of the template itself, as checks.RaidGate gives it to the program.
func raidGate(inst map[string]any) ([]Wrong, error) {
	t, err := sedoc.Load(std.FS, "item/raid")
	if err != nil {
		return nil, err
	}
	var out []Wrong
	for _, e := range t.Check(inst, sedoc.Complete) {
		out = append(out, Wrong{e.Path, e.Observed, e.Allowed, e.Rule == sedoc.RuleMissing})
	}
	return out, nil
}

// register gives a register with the rows and the lines of the closed entries.
func register(rows, closed string) []byte {
	return []byte("---\nformat: raid/1\n---\n\n# RAID register\n\n" + columns().row() + "\n" + strings.Repeat("|---", len(entry{})) + "|\n" +
		rows + "\n## Closed\n\n" + closed)
}

// PS2.8 (F44.d): each wrong thing that somebody typed into the register gives one problem, with the entry, the line and what
// to do. The first row is on line 9.
func TestRaidRowsEditedByHand(t *testing.T) {
	const right = "| R1 | risk | Right | 2 | 5 | a sign |  | person |  |\n"
	for what, c := range map[string]struct {
		rows, closed string
		line         int
		cause        string
	}{
		"a type outside the four":     {right + "| X1 | rsk | Text |  |  |  |  | person |  |\n", "", 10, `the type "rsk"`},
		"a decision":                  {"| D1 | decision | Text |  |  |  |  | person |  |\n", "", 9, `the type "decision"`},
		"an extra column":             {right + "| I1 | issue | Text |  |  |  |  | person |  | me |\n", "", 10, "10 cells"},
		"no | at the end":             {right + "| I1 | issue | Text |  |  |  |  | person\n", "", 10, "cells"},
		"a risk with no impact":       {"| R1 | risk | Text | 2 |  |  |  | person |  |\n", "", 9, "no impact"},
		"a risk with no numbers":      {"| R1 | risk | Text | 2 | 5 |  |  | person |  |\n", "", 9, "no tripwire"},
		"a number out of the scale":   {"| R1 | risk | Text | 9 | 2 |  |  | person |  |\n", "", 9, "probability is 9"},
		"a word for a number":         {"| R1 | risk | Text | 2 | high |  |  | person |  |\n", "", 9, `impact is "high"`},
		"no text":                     {"| I1 | issue |  |  |  |  |  | person |  |\n", "", 9, "I1 has no text"},
		"an ID with another letter":   {"| A1 | issue | Text |  |  |  |  | person |  |\n", "", 9, "A1 is no I and a number"},
		"no ID":                       {"|  | issue | Text |  |  |  |  | person |  |\n", "", 9, "is no I and a number"},
		"one ID on two rows":          {right + "| R1 | risk | Other | 1 | 1 |  |  | person |  |\n", "", 10, "stands on line 9 too"},
		"a bad date":                  {right, "- R1 closed 2026-02-30 by person: gone\n", 13, "with a real day"},
		"a closed entry, no reason":   {right, "- R1 closed 2026-12-09 by person:\n", 13, "R1 is closed with no reason"},
		"a closed entry with no row":  {right, "- R9 closed 2026-12-09 by chat c1: gone\n", 13, "no row R9"},
		"a closed line of other form": {right, "- R1 is gone\n", 13, "is not \"- <id> closed"},
	} {
		ps, err := RaidProblems(register(c.rows, c.closed), raidGate)
		if err != nil {
			t.Fatal(err)
		}
		if len(ps) != 1 || ps[0].Line != c.line || !strings.Contains(ps[0].Cause, c.cause) || ps[0].Remedy == "" {
			t.Errorf("%s: %+v; want one problem on line %d that says %q", what, ps, c.line, c.cause)
		}
	}
	// A register from before the column check, a closed high risk with no tripwire, and a | in a cell are right.
	old := strings.ReplaceAll(string(register("| R1 | risk | a \\| b | 2 | 5 |  |  | person |\n", "- R1 closed 2026-12-09 by chat c1: it is gone\n")), "\n", "\r\n")
	if ps, err := RaidProblems([]byte(old), raidGate); err != nil || len(ps) > 0 {
		t.Errorf("an older register: %+v %v; want no problem", ps, err)
	}
	for what, b := range map[string]string{"another format": "---\nformat: raid/2\n---\n| x |\n", "no format": "| x |\n"} {
		if ps, err := RaidProblems([]byte(b), raidGate); err != nil || len(ps) > 0 {
			t.Errorf("%s: %+v %v; want none, for chk-038 names it", what, ps, err)
		}
	}
}

// PS2.8: the template and the release report agree from which impact on a risk is high.
func TestHighImpactAgrees(t *testing.T) {
	for impact := 1; impact <= 5; impact++ {
		errs, err := raidGate(entry{"R1", "risk", "x", "1", strconv.Itoa(impact)}.instance(""))
		if err != nil {
			t.Fatal(err)
		}
		if high := impact >= highImpact; (len(errs) > 0) != high {
			t.Errorf("impact %d: %+v; want a tripwire asked for: %v", impact, errs, high)
		}
	}
}

// PS2.8 (F22.c): a wrong row takes no right entry that came true out of the retro.
func TestCameTrueBesideAWrongRow(t *testing.T) {
	x, tree := project()
	progs := programs.NewFake()
	x.Programs = progs
	progs.Teach("sh -c true", sio.Result{})
	_ = tree.Seed(raidPath, register("| R1 | risk | First | 2 | 2 |  |  | person | true |\n| R2 | risk | Wrong | 2 | 2 |  |  | person | true | me |\n"+
		"| I1 | issue | Last |  |  |  |  | person | true |\n", ""))
	if got, err := cameTrue(x); err != nil || !slices.Equal(got, []string{"R1 First", "I1 Last"}) {
		t.Errorf("%v %v; want both right entries", got, err)
	}
}

// A block of code with no end would hide the entries below it: the register is refused with the line, and no risk is left out in silence.
func TestARegisterWithAnOpenBlockIsRefused(t *testing.T) {
	_, tree := project()
	text := "---\nformat: raid/1\n---\n\n```sh\nrun\n\n| id | type | entry | probability | impact | tripwire | fallback | source | check |\n|---|---|---|---|---|---|---|---|---|\n| R1 | risk | big | 2 | 5 | x | | me | |\n"
	_ = tree.Seed(raidPath, []byte(text))
	const says = "the block of code that begins at line 5 has no end: ```sh"
	if high, err := HighRisks(tree); err == nil || !strings.Contains(err.Error(), says) {
		t.Errorf("the high risks: %v, %v", high, err)
	}
}

// C09: what an entry says is what a reader of the register gets, whatever its words hold, and a register of an older SE reads the same.
// Only a row of the table is an entry, and only the front matter says the format.
func TestTheRegisterReadsAsItWasWritten(t *testing.T) {
	_, tree := project()
	_ = tree.Seed(raidPath, register("| R1 | risk | A \\| B | 2 | 4 | x \\| y |  | person |  |\n", ""))
	reads := func(want ...string) {
		t.Helper()
		if got, err := HighRisks(tree); err != nil || !slices.Equal(got, want) {
			t.Errorf("read %q %v; want %q", got, err, want)
		}
	}
	reads("R1 A | B (P2 I4; tripwire: x | y)")
	const head = "| id | type | entry | probability | impact | tripwire | fallback | source |\n|---|---|---|---|---|---|---|---|\n"
	_ = tree.Seed(raidPath, []byte("---\nformat: raid/1\n---\n\nR9 | risk | said in a sentence | 2 | 5 | t | f | me |\n\n"+head+"| R7 | risk | Old | 2 | 5 | t | f | me |\n"))
	reads("R7 Old (P2 I5; tripwire: t)")
	for _, text := range []string{"---\ntitle: x\n---\n\nformat: raid/1\n", "title: x\nformat: raid/1\n---\n"} {
		_ = tree.Seed(raidPath, []byte(text+head+"| R7 | risk | Old | 2 | 5 | t | f | me |\n"))
		if _, err := HighRisks(tree); err == nil {
			t.Errorf("no format in the front matter, and it reads: %q", text)
		} else if _, _, _, ok := api.AsRefusal(err); !ok {
			t.Error(err)
		}
	}
}
