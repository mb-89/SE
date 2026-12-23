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

// C09 use 1 and error 1: an entry gets the next id of its type; a risk with impact 4 or more needs a tripwire; the
// release reads the high risks back (E8).
func TestRaid(t *testing.T) {
	x, tree := project()
	add := func(args ...string) cli.Answer { return Raid(x, append([]string{"add"}, args...), "", raidGate) }
	if a := add("risk", "APM changes", "its manifest", "--p", "3", "--i=3", "--tripwire", "apm.yml | schema"); a.Result != "R1 added" {
		t.Fatalf("%+v", a)
	}
	if a := add("risk", "Big", "--p", "2", "--i", "4"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "tripwire") {
		t.Errorf("no tripwire: %+v", a)
	}
	for _, bad := range [][]string{{"risk", "x"}, {"risk", "x", "--p", "6", "--i", "1"}, {"rsk", "x"}, {"issue"}, {"issue", "x", "--q", "1"}} {
		if a := add(bad...); a.Kind != cli.Refusal {
			t.Errorf("%v: %+v", bad, a)
		}
	}
	if a := add("issue", "an issue"); a.Result != "I1 added" {
		t.Errorf("%+v", a)
	}
	x.Env["SE_CHAT"] = "c1"
	if a := add("risk", "Big", "--p", "2", "--i", "5", "--tripwire", "x"); a.Result != "R2 added" {
		t.Errorf("%+v", a)
	}
	b, _ := tree.Read(raidPath)
	if !strings.HasPrefix(string(b), "---\nformat: raid/1\n---\n") || !strings.Contains(string(b), `| apm.yml \| schema |`) ||
		!strings.Contains(string(b), "| R2 | risk | Big | 2 | 5 | x |  | chat c1 |") {
		t.Errorf("register:\n%s", b)
	}
	high, err := HighRisks(tree)
	if err != nil || len(high) != 1 || high[0] != "R2 Big (P2 I5; tripwire: x)" {
		t.Errorf("high risks: %q %v", high, err)
	}
	if a := Raid(x, []string{"add", "issue", "y"}, "se new <name> starts an SE project", raidGate); a.Kind != cli.Refusal {
		t.Errorf("foreign project: %+v", a)
	}
	_ = tree.Seed(raidPath, []byte("---\nformat: raid/2\n---\n"))
	if a := add("issue", "y"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "raid/2 is newer") {
		t.Errorf("newer register: %+v", a)
	}
	if _, err := HighRisks(tree); !errors.As(err, new(api.Newer)) {
		t.Errorf("newer register read: %v", err)
	}
}

// An entry names who made it: the session when a script of a session made it with no chat, and the person only in a terminal of
// their own.
func TestRaidSource(t *testing.T) {
	for want, env := range map[string]map[string]string{"chat s-1": {"CLAUDECODE": "1", "CLAUDE_CODE_SESSION_ID": "s-1"},
		"agent": {"CLAUDECODE": "1"}, "person": {"TERM": "xterm"}} {
		x, tree := project()
		x.Env = env
		if a := Raid(x, []string{"add", "issue", "y"}, "", raidGate); a.Result != "I1 added" {
			t.Fatalf("%+v", a)
		}
		if b, _ := tree.Read(raidPath); !strings.Contains(string(b), "| "+want+" |") {
			t.Errorf("%v: the source is not %s:\n%s", env, want, b)
		}
	}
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

// Finding 11 of the wave 3 review (C43 use 2, C41 error 1): a register without its format line is the file's
// fault: a refusal (exit 2) that names the file and changes nothing, never SE's failure; the release reads it so too.
func TestRaidUnreadableIsRefusal(t *testing.T) {
	x, tree := project()
	hand := "# RAID\n\n| id | type | entry | probability | impact | tripwire | fallback | source |\n|---|---|---|---|---|---|---|---|\n"
	_ = tree.Seed(raidPath, []byte(hand))
	a := Raid(x, []string{"add", "issue", "x"}, "", raidGate)
	if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, raidPath) || !strings.Contains(a.Note.Remedy, raidFormat) {
		t.Fatalf("%+v", a)
	}
	if b, _ := tree.Read(raidPath); string(b) != hand {
		t.Fatalf("changed: %s", b)
	}
	_, err := HighRisks(tree)
	if _, _, _, ok := api.AsRefusal(err); !ok {
		t.Fatalf("release read: %v", err)
	}
}

// C09 error 2 (CR-7 G9): a closed risk is no longer a high risk; an entry added later stays in the table, above the
// list of closed entries.
func TestRaidClose(t *testing.T) {
	x, tree := project()
	add := func(args ...string) cli.Answer { return Raid(x, append([]string{"add"}, args...), "", raidGate) }
	closeR := func(args ...string) cli.Answer { return Raid(x, append([]string{"close"}, args...), "", raidGate) }
	if a := closeR("R1", "--reason", "x"); a.Kind != cli.Refusal {
		t.Errorf("no register: %+v", a)
	}
	add("risk", "One", "--p", "2", "--i", "5", "--tripwire", "a")
	add("risk", "Two", "--p", "2", "--i", "4", "--tripwire", "b")
	if a := closeR("R2", "--reason", "pinned"); a.Result != "R2 closed" {
		t.Fatalf("%+v", a)
	}
	for _, bad := range [][]string{{"R2", "--reason", "again"}, {"R9", "--reason", "x"}, {"R1"}, {"R1", "--reason", " "}} {
		if a := closeR(bad...); a.Kind != cli.Refusal {
			t.Errorf("%v: %+v", bad, a)
		}
	}
	if a := add("risk", "Three", "--p", "1", "--i", "4", "--tripwire", "c"); a.Result != "R3 added" {
		t.Fatalf("%+v", a)
	}
	b, _ := tree.Read(raidPath)
	if !strings.HasSuffix(string(b), "| R3 | risk | Three | 1 | 4 | c |  | person |  |\n\n## Closed\n\n- R2 closed 2026-12-09 by person: pinned\n") {
		t.Errorf("register:\n%s", b)
	}
	high, err := HighRisks(tree)
	if err != nil || len(high) != 2 || !strings.HasPrefix(high[0], "R1 ") || !strings.HasPrefix(high[1], "R3 ") {
		t.Errorf("high risks: %q %v", high, err)
	}
}

// C09 use 1, F22: a RAID entry keeps its check command; the retro runs each open one (sh -c) and names the entries
// whose check exits 0: "R1 a".
func TestRaidChecks(t *testing.T) {
	x, tree := project()
	progs := programs.NewFake()
	x.Programs = progs
	for _, args := range [][]string{
		{"add", "risk", "a", "--p", "3", "--i", "3", "--check", "test -f trip.txt"},
		{"add", "risk", "b", "--p", "2", "--i", "2", "--check", "test -f none.txt"},
		{"add", "issue", "c"},
		{"add", "risk", "d", "--p", "1", "--i", "1", "--check", "true"},
	} {
		if a := Raid(x, args, "", raidGate); a.Kind != cli.Done {
			t.Fatalf("%v: %+v", args, a)
		}
	}
	if a := Raid(x, []string{"close", "R3", "--reason", "gone"}, "", raidGate); a.Kind != cli.Done {
		t.Fatalf("close: %+v", a)
	}
	if b, _ := tree.Read(raidPath); !strings.Contains(string(b), "| test -f trip.txt |") {
		t.Fatalf("register %s", b)
	}
	progs.Teach("sh -c test -f trip.txt", sio.Result{})
	progs.Teach("sh -c test -f none.txt", sio.Result{Exit: 1})
	progs.Teach("sh -c true", sio.Result{})
	got, err := cameTrue(x)
	if err != nil || !slices.Equal(got, []string{"R1 a"}) {
		t.Fatalf("%v %v", got, err)
	}
}

// serves: F22
// An entry in a file of its own, raid/R4.md, counts as one: its number is taken, an open high risk stops a release, and a
// check that comes true is named. A closed one is none of these.
func TestRaidReadsTheFiles(t *testing.T) {
	x, tree := project()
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
	if a := Raid(x, []string{"add", "risk", "New", "--p", "1", "--i", "1"}, "", raidGate); a.Result != "R8 added" {
		t.Errorf("%+v; want R8, for R4 and R7 are files", a)
	}
	if high, err := HighRisks(tree); err != nil || len(high) != 1 {
		t.Errorf("with a row and a file: %q %v", high, err)
	}
	if a := Raid(x, []string{"close", "R4", "--reason", "solved"}, "", raidGate); a.Kind != cli.Refusal || !strings.Contains(a.Note.Remedy, "raid/R4.md") {
		t.Errorf("%+v; want the file to change", a)
	}
	if a := Raid(x, []string{"close", "R4", "--reason", "it's solved"}, "", raidGate); !strings.Contains(a.Note.Remedy, "state: 'closed: it''s solved'") {
		t.Errorf("%+v; want a line that YAML reads", a)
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

// PS2.8 (F44.d): a register that only se raid wrote has nothing wrong.
func TestRaidRegisterOfTheCommandIsClean(t *testing.T) {
	x, tree := project()
	for _, args := range [][]string{
		{"add", "risk", "apm | npm", "--p", "3", "--i=4", "--tripwire", "a | b", "--fallback", "x", "--check", "true"},
		{"add", "risk", "small", "--p", "1", "--i", "1"}, {"add", "assumption", "a"}, {"add", "issue", "## i", "--p", "5"},
		{"add", "dependency", "d", "--source", "UC1"}, {"close", "R1", "--reason", "gone: for good"}, {"add", "issue", "one more"},
		{"close", "I2", "--reason", "done"},
	} {
		if a := Raid(x, args, "", raidGate); a.Kind != cli.Done {
			t.Fatalf("%v: %+v", args, a)
		}
	}
	b, _ := tree.Read(raidPath)
	if ps, err := RaidProblems(b, raidGate); err != nil || len(ps) > 0 {
		t.Errorf("%+v %v\n%s", ps, err, b)
	}
}

// PS2.8: the rules come from the template, and the person reads the words of before.
func TestRaidSentencesStay(t *testing.T) {
	const usage = `se raid add <risk|assumption|issue|dependency> "<entry>" [--p 1-5 --i 1-5] [--tripwire "<sign>"] [--fallback "<plan>"] [--source "<where>"] [--check "<command>"]`
	for _, c := range []struct {
		args          []string
		cause, remedy string
	}{
		{[]string{"risk", "x"}, "a risk needs its probability and impact (--p, --i)", usage},
		{[]string{"risk", "x", "--p", "2"}, "a risk needs its probability and impact (--p, --i)", usage},
		{[]string{"risk", "x", "--p", "6", "--i", "1"}, "probability 6 is not 1 to 5", usage},
		{[]string{"risk", "x", "--p", "6", "--i", "9"}, "probability 6 is not 1 to 5", usage},
		{[]string{"risk", "x", "--p", "6"}, "probability 6 is not 1 to 5", usage},
		{[]string{"issue", "x", "--i", "high"}, "impact high is not 1 to 5", usage},
		{[]string{"issue", "x", "--i", "0"}, "impact 0 is not 1 to 5", usage},
		{[]string{"risk", "x", "--p", "2", "--i", "4"}, "a risk with impact 4 or more needs a tripwire", `add --tripwire "<the sign that it comes true>"`},
		{[]string{"issue"}, "the entry has no text", usage},
		{nil, "se raid add needs a type and an entry", usage},
	} {
		x, _ := project()
		if a := Raid(x, append([]string{"add"}, c.args...), "", raidGate); a.Kind != cli.Refusal || a.Note.Cause != c.cause || a.Note.Remedy != c.remedy {
			t.Errorf("%q: %+v; want %q, %q", c.args, a, c.cause, c.remedy)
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
