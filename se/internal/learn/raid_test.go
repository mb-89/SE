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
)

func project() (sio.IO, *files.Fake) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	return sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Env: map[string]string{},
		Clock: clock.NewFake(time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC))}, tree
}

// C09 use 1: an entry gets the next id of its type; a risk of any impact may name a tripwire, and none has to; the
// release reads the high risks back (E8).
func TestRaid(t *testing.T) {
	x, tree := project()
	add := func(args ...string) cli.Answer { return Raid(x, append([]string{"add"}, args...), "") }
	if a := add("risk", "APM changes", "its manifest", "--p", "3", "--i=3", "--tripwire", "apm.yml | schema"); a.Result != "R1 added" {
		t.Fatalf("%+v", a)
	}
	if a := add("risk", "Big", "--p", "2", "--i", "4"); a.Result != "R2 added" {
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
	if a := add("risk", "Big", "--p", "2", "--i", "5", "--tripwire", "x"); a.Result != "R3 added" {
		t.Errorf("%+v", a)
	}
	b, _ := tree.Read(raidPath)
	if !strings.HasPrefix(string(b), "---\nformat: raid/1\n---\n") || !strings.Contains(string(b), `| apm.yml \| schema |`) ||
		!strings.Contains(string(b), "| R3 | risk | Big | 2 | 5 | x |  | chat c1 |") {
		t.Errorf("register:\n%s", b)
	}
	high, err := HighRisks(tree)
	if err != nil || len(high) != 2 || high[0] != "R2 Big (P2 I4; tripwire: none)" || high[1] != "R3 Big (P2 I5; tripwire: x)" {
		t.Errorf("high risks: %q %v", high, err)
	}
	if a := Raid(x, []string{"add", "issue", "y"}, "se new <name> starts an SE project"); a.Kind != cli.Refusal {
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

// C09: the row of an entry takes new values in its place, and every other line stays.
func TestRaidChange(t *testing.T) {
	x, tree := project()
	raid := func(args ...string) cli.Answer { return Raid(x, args, "") }
	raid("add", "risk", "Rain gets in", "--p", "3", "--i", "3")
	raid("add", "assumption", "Riders charge it")
	was, _ := tree.Read(raidPath)
	if a := raid("change", "R1", "--p", "2", "--fallback=we glue the plug | twice"); a.Result != "R1 changed" {
		t.Fatalf("%+v", a)
	}
	b, _ := tree.Read(raidPath)
	if !strings.Contains(string(b), `| R1 | risk | Rain gets in | 2 | 3 |  | we glue the plug \| twice |`) || strings.Count(string(b), "\n") != strings.Count(string(was), "\n") ||
		!strings.Contains(string(b), "| A1 | assumption | Riders charge it |") {
		t.Errorf("register:\n%s", b)
	}
	if a := raid("change", "A1", "Riders charge it once a month"); a.Result != "A1 changed" {
		t.Errorf("%+v", a)
	}
	raid("close", "A1", "--reason", "asked them")
	now, _ := tree.Read(raidPath)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"R1", "--i", "9"}, "not 1 to 5"},
		{[]string{"R1", "--colour", "red"}, "unknown option"},
		{[]string{"R1", "--p"}, "needs a value"},
		{[]string{"R1", "--p", "2"}, "already"},
		{[]string{"R1"}, "takes an id"},
		{[]string{"R7", "--p", "2"}, "no entry R7"},
		{[]string{"R1", "--tripwire", "smoke", "signal"}, "a word stands beside the options"},
		{[]string{"R1", "Fire", "in the shed"}, "a word stands beside the options"},
		{[]string{"R1", "--tripwire", "--p", "1"}, "needs a value"},
		{[]string{"R1", ""}, "no text"},
		{[]string{"A1", "--source", "x"}, "closed already"},
	} {
		if a := raid(append([]string{"change"}, c.args...)...); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, c.want) {
			t.Errorf("%v: %+v; want %q", c.args, a, c.want)
		}
	}
	if after, _ := tree.Read(raidPath); string(after) != string(now) {
		t.Errorf("a refusal changed the register:\n%s", after)
	}
	const other = "| id | who asked |\r\n|---|---|\r\n| R1 | the board |\r\n\r\n```\r\n| R1 | risk | in code | 1 | 1 |  |  | x |  |\r\n```\r\n"
	text := strings.Replace(strings.ReplaceAll(string(now), "\n", "\r\n"), "# RAID register\r\n", "# RAID register\r\n\r\n"+other, 1)
	_ = tree.Seed(raidPath, []byte(text))
	if a := raid("change", "R1", "--p", "5"); a.Result != "R1 changed" { // the row of another table, and one in code, stay
		t.Fatalf("%+v", a)
	}
	if b, _ := tree.Read(raidPath); string(b) != strings.Replace(text, "| Rain gets in | 2 |", "| Rain gets in | 5 |", 1) {
		t.Errorf("beside another table:\n%q", b)
	}
}

// The register has six types, each with its prefix, and carries its scales. A dependency that an older SE numbered with D stays, and
// no ID is used twice.
func TestRaidTypes(t *testing.T) {
	x, tree := project()
	raid := func(args ...string) cli.Answer { return Raid(x, args, "") }
	for _, c := range [][]string{{"risk", "R1", "--p=1", "--i=1"}, {"assumption", "A1"}, {"issue", "I1"}, {"dependency", "DEP1"}, {"decision", "DEC1"}} {
		if a := raid(append([]string{"add", c[0], "words"}, c[2:]...)...); a.Result != c[1]+" added" {
			t.Errorf("%v: %+v", c, a)
		}
	}
	for _, text := range []string{"Windows is not tested", "Windows is not tested. Repayment: "} {
		if a := raid("add", "debt", text); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "repayment") {
			t.Errorf("%q: %+v", text, a)
		}
	}
	if a := raid("add", "debt", "Windows is not tested. Repayment: a machine in January"); a.Result != "D1 added" {
		t.Errorf("%+v", a)
	}
	b, _ := tree.Read(raidPath)
	if !strings.Contains(string(b), scales) {
		t.Errorf("the register does not carry its scales:\n%s", b)
	}
	if ps, err := RaidProblems(b); err != nil || len(ps) > 0 {
		t.Errorf("%+v %v", ps, err)
	}
	older := register("| D1 | dependency | winget works |  |  |  |  | person |  |\n", "")
	if ps, err := RaidProblems(older); err != nil || len(ps) > 0 {
		t.Errorf("an older dependency: %+v %v", ps, err)
	}
	_ = tree.Seed(raidPath, older)
	if a := raid("add", "debt", "x. Repayment: soon"); a.Result != "D2 added" {
		t.Errorf("beside an older dependency: %+v", a)
	}
	if a := raid("add", "dependency", "Git"); a.Result != "DEP1 added" {
		t.Errorf("%+v", a)
	}
}

// The state of an entry: open, accepted, closed, merged into another one or superseded by it. An accepted risk is still a high one.
func TestRaidStates(t *testing.T) {
	x, tree := project()
	raid := func(args ...string) cli.Answer { return Raid(x, args, "") }
	for _, e := range []string{"One", "Two", "Three", "Four"} {
		raid("add", "risk", e, "--p", "2", "--i", "5", "--tripwire", "smoke")
	}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"accept", "R1", "--reason", "we live with it"}, "R1 accepted"},
		{[]string{"accept", "R1", "--reason", "again"}, "accepted already"},
		{[]string{"accept", "R1"}, "se raid accept takes an id and a reason"},
		{[]string{"close", "R2", "--reason", "merged into R9"}, "no other open entry R9"},
		{[]string{"close", "R2", "--reason", "merged into R2"}, "no other open entry R2"},
		{[]string{"close", "R2", "--reason", "merged into R1: the same smoke"}, "R2 closed"},
		{[]string{"close", "R3", "--reason", "superseded by R4"}, "R3 closed"},
		{[]string{"accept", "R3", "--reason", "late"}, "closed already"},
	} {
		if a := raid(c.args...); a.Result != c.want && !strings.Contains(a.Note.Cause, c.want) {
			t.Errorf("%v: %+v; want %q", c.args, a, c.want)
		}
	}
	b, _ := tree.Read(raidPath)
	if ps, err := RaidProblems(b); err != nil || len(ps) > 0 {
		t.Errorf("%+v %v in\n%s", ps, err, b)
	}
	if high, err := HighRisks(tree); err != nil || len(high) != 2 || !strings.HasPrefix(high[0], "R1 ") {
		t.Errorf("high risks: %q %v", high, err)
	}
	if a := raid("close", "R1", "--reason", "gone"); a.Result != "R1 closed" { // an accepted one can end too
		t.Errorf("%+v", a)
	}
	b, _ = tree.Read(raidPath)
	if ps, err := RaidProblems(b); err != nil || len(ps) > 0 {
		t.Errorf("%+v %v in\n%s", ps, err, b)
	}
	const right = "| R1 | risk | Right | 2 | 5 | a sign |  | person |  |\n"
	for closed, want := range map[string]string{
		"- R1 closed 2026-12-09 by person: merged into R8\n":     "no row R8",
		"## Accepted\n\n- R1 closed 2026-12-09 by person: x\n":   "- <id> accepted <YYYY-MM-DD>",
		"## Accepted\n\n- R7 accepted 2026-12-09 by person: x\n": "no row R7",
		"- R1 accepted 2026-12-09 by person: x\n":                "- <id> closed <YYYY-MM-DD>",
	} {
		if ps, err := RaidProblems(register(right, closed)); err != nil || len(ps) != 1 || !strings.Contains(ps[0].Cause, want) {
			t.Errorf("%q: %+v %v; want %q", closed, ps, err, want)
		}
	}
}

// A register with a file for each entry stays one: each act reads and writes the file of the entry, and nothing else of it. A project
// with docs/raid.md keeps that, and one with both is told.
func TestRaidInFiles(t *testing.T) {
	x, tree := project()
	const r2 = "---\nid: R2\ntemplate: se-std/item/raid\ntype: risk\nprobability: 3 # a guess\nimpact: 4\nstate: open\nfrom: \"1.6 Top risks\"\n---\n\nGuardrails grow back\ninto scar tissue\n\n## Notes\n\nMine.\n"
	_ = tree.Seed("raid/R2.md", []byte(r2))
	_ = tree.Seed("raid/README.md", []byte("# The register\n"))
	raid := func(args ...string) cli.Answer { return Raid(x, args, "") }
	read := func(id string) string { b, _ := tree.Read("raid/" + id + ".md"); return string(b) }
	if a := raid("add", "risk", "Rain: gets in", "--p", "3", "--i", "5", "--source", "1.4", "--check", "true"); a.Result != "R3 added" {
		t.Fatalf("%+v", a)
	}
	if got, want := read("R3"), "---\nid: R3\ntemplate: se-std/item/raid\ntype: risk\nprobability: 3\nimpact: 5\nfrom: \"1.4\"\ncheck: \"true\"\nstate: open\n---\n\nRain: gets in\n"; got != want {
		t.Errorf("%q\nwant %q", got, want)
	}
	if a := raid("add", "decision", "One pump"); a.Result != "DEC1 added" {
		t.Errorf("%+v", a)
	}
	if a := raid("change", "R2", "--p", "2", "--tripwire", "a guard that nobody asked for"); a.Result != "R2 changed" {
		t.Fatalf("%+v", a)
	}
	if got, want := read("R2"), strings.Replace(strings.Replace(r2, "probability: 3 # a guess", "probability: 2 # a guess", 1), "Top risks\"\n", "Top risks\"\ntripwire: a guard that nobody asked for\n", 1); got != want {
		t.Errorf("%q\nwant %q", got, want)
	}
	if a := raid("change", "R2", "Guards grow back"); a.Result != "R2 changed" || !strings.HasSuffix(read("R2"), "---\n\nGuards grow back\n\n## Notes\n\nMine.\n") {
		t.Errorf("%+v %q", a, read("R2"))
	}
	if high, err := HighRisks(tree); err != nil || len(high) != 2 || !strings.HasPrefix(high[0], "R2 Guards grow back (P2 I4") {
		t.Errorf("%q %v", high, err)
	}
	for _, c := range []struct {
		args        []string
		want, state string
	}{
		{[]string{"change", "R9", "--p", "1"}, "no entry R9 in raid/", ""},
		{[]string{"change", "R2", "--i", "9"}, "not 1 to 5", ""},
		{[]string{"accept", "R2", "--reason", "we live with it"}, "R2 accepted; its file has no field for the reason, so write it into the commit: we live with it", "R2 state: accepted"},
		{[]string{"accept", "R2", "--reason", "again"}, "accepted already", ""},
		{[]string{"close", "DEC1", "--reason", "merged into R9"}, "no other open entry R9", ""},
		{[]string{"close", "DEC1", "--reason", "merged into R2: the same"}, "no room for more words: the same", ""},
		{[]string{"close", "DEC1", "--reason", "superseded by R2: the same"}, "DEC1 closed", "DEC1 state: 'superseded by R2: the same'"},
		{[]string{"close", "R3", "--reason", "it is dry"}, "R3 closed", "R3 state: 'closed: it is dry'"},
		{[]string{"close", "R3", "--reason", "it is dry"}, "closed already", ""},
	} {
		if a := raid(c.args...); a.Result != c.want && !strings.Contains(a.Note.Cause, c.want) {
			t.Errorf("%v: %+v; want %q", c.args, a, c.want)
		}
		if id, state, ok := strings.Cut(c.state, " "); ok && !strings.Contains(strings.ReplaceAll(read(id), `"`, "'"), "\n"+state+"\n") {
			t.Errorf("%v: %q; want %q", c.args, read(id), state)
		}
	}
	progs := programs.NewFake()
	x.Programs = progs
	if came, err := cameTrue(x); err != nil || len(came) != 0 { // the one with a check is closed
		t.Errorf("%q %v", came, err)
	}
	if _, err := tree.Read(raidPath); err == nil {
		t.Error("the project got a second register")
	}
	_ = tree.Seed(raidPath, register("", ""))
	was := read("R2")
	for _, args := range [][]string{{"add", "issue", "x"}, {"change", "R2", "--p", "1"}, {"close", "R2", "--reason", "x"}} {
		if a := raid(args...); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "two registers") {
			t.Errorf("%v with both: %+v", args, a)
		}
	}
	if read("R2") != was {
		t.Error("a refusal changed the entry")
	}
}

// An ID is never given twice, also when the file of its entry is gone.
func TestRaidGivesNoIDTwice(t *testing.T) {
	x, tree := project()
	for _, id := range []string{"R1", "R7"} {
		_ = tree.Seed("raid/"+id+".md", []byte("---\nid: "+id+"\ntype: risk\nprobability: 1\nimpact: 1\n---\n\nx\n"))
	}
	if _, err := x.VCS.Commit("entries", nil, []string{"raid/R1.md", "raid/R7.md"}); err != nil {
		t.Fatal(err)
	}
	tree.Delete("raid/R7.md")
	if _, err := x.VCS.Commit("one goes", nil, []string{"raid/R7.md"}); err != nil {
		t.Fatal(err)
	}
	if a := Raid(x, []string{"add", "risk", "y", "--p", "1", "--i", "1"}, ""); a.Result != "R8 added" {
		t.Errorf("%+v", a)
	}
}

// Each wrong thing that somebody typed into the file of an entry gives one problem, with its line.
func TestRaidEntryEditedByHand(t *testing.T) {
	const right = "---\nid: R1\ntemplate: se-std/item/raid\ntype: risk\nprobability: 2\nimpact: 5\nstate: open\nfrom: \"1.6\"\n---\n\nRain gets in\n"
	for what, c := range map[string]struct {
		path, old, new, cause string
		line                  int
	}{
		"right":            {"raid/R1.md", "", "", "", 0},
		"merged":           {"raid/R1.md", "state: open", "state: merged into R2", "", 0},
		"another ID":       {"raid/R2.md", "", "", `the file R2.md has the ID "R1"`, 2},
		"a wrong type":     {"raid/R1.md", "type: risk", "type: rsk", `the type "rsk"`, 4},
		"another letter":   {"raid/R1.md", "type: risk", "type: issue", "R1 is no I and a number", 4},
		"out of the scale": {"raid/R1.md", "impact: 5", "impact: 9", "the field impact is 9", 6},
		"no probability":   {"raid/R1.md", "probability: 2\n", "", "the field probability is nothing", 1},
		"an unknown state": {"raid/R1.md", "state: open", "state: done", `the field state is "done"`, 7},
		"no text":          {"raid/R1.md", "Rain gets in\n", "", "R1 has no text", 1},
		"no front matter":  {"raid/R1.md", "---\nid", "id", "SE cannot read the entry", 1},
		"no YAML":          {"raid/R1.md", "type: risk", "type: [risk", "SE cannot read the entry", 1},
	} {
		ps, err := EntryProblems(c.path, []byte(strings.Replace(right, c.old, c.new, 1)))
		if err != nil || (c.cause == "") != (len(ps) == 0) || c.cause != "" && (len(ps) != 1 || ps[0].Line != c.line || !strings.Contains(ps[0].Cause, c.cause) || ps[0].Remedy == "") {
			t.Errorf("%s: %+v %v; want %q on line %d", what, ps, err, c.cause, c.line)
		}
	}
	for p, want := range map[string]bool{"raid/R1.md": true, "raid/README.md": false, "raid/old/R1.md": false, "docs/raid.md": false} {
		if IsEntry(p) != want {
			t.Errorf("%s: %v", p, !want)
		}
	}
}

// An entry names who made it: the session when a script of a session made it with no chat, and the person only in a terminal of
// their own.
func TestRaidSource(t *testing.T) {
	for want, env := range map[string]map[string]string{"chat s-1": {"CLAUDECODE": "1", "CLAUDE_CODE_SESSION_ID": "s-1"},
		"agent": {"CLAUDE_CODE_CHILD_SESSION": "1"}, "person": {"TERM_PROGRAM": "vscode", "CLAUDECODE": "1"}} {
		x, tree := project()
		x.Env = env
		if a := Raid(x, []string{"add", "issue", "y"}, ""); a.Result != "I1 added" {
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
	a := Bench(x, nil, "", uses)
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
	if a := Bench(x, nil, "", uses[1:2]); a.Kind != cli.Done || len(a.Warnings) != 0 {
		t.Errorf("second run: %+v", a)
	}
	progs := programs.NewFake()
	x.Programs = progs
	if a := Bench(x, []string{"--agent"}, "", uses); a.Kind != cli.Critical || !strings.Contains(a.Note.Cause, "not timed") {
		t.Errorf("--agent, no harness: %+v", a)
	}
	progs.TeachProgram("claude", func(args []string, _ string) sio.Result {
		c.Sleep(map[bool]time.Duration{true: 3 * time.Second, false: 5 * time.Second}[slices.Contains(args, "--agent")])
		return sio.Result{}
	})
	if a := Bench(x, []string{"--agent"}, "", uses); a.Result != "reference task with SE: 60 % of the plain agent's time (limit 80 %)" {
		t.Errorf("--agent: %+v", a)
	}
	if a := Bench(x, nil, "se new <name> starts an SE project", uses); a.Kind != cli.Refusal {
		t.Errorf("foreign project: %+v", a)
	}
}

// Finding 11 of the wave 3 review (C43 use 2, C41 error 1): a register without its format line is the file's
// fault: a refusal (exit 2) that names the file and changes nothing, never SE's failure; the release reads it so too.
func TestRaidUnreadableIsRefusal(t *testing.T) {
	x, tree := project()
	hand := "# RAID\n\n| id | type | entry | probability | impact | tripwire | fallback | source |\n|---|---|---|---|---|---|---|---|\n"
	_ = tree.Seed(raidPath, []byte(hand))
	a := Raid(x, []string{"add", "issue", "x"}, "")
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
	add := func(args ...string) cli.Answer { return Raid(x, append([]string{"add"}, args...), "") }
	closeR := func(args ...string) cli.Answer { return Raid(x, append([]string{"close"}, args...), "") }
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
		if a := Raid(x, args, ""); a.Kind != cli.Done {
			t.Fatalf("%v: %+v", args, a)
		}
	}
	if a := Raid(x, []string{"close", "R3", "--reason", "gone"}, ""); a.Kind != cli.Done {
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
		"a type outside the six":      {right + "| X1 | rsk | Text |  |  |  |  | person |  |\n", "", 10, `the type "rsk"`},
		"a decision with another ID":  {"| D1 | decision | Text |  |  |  |  | person |  |\n", "", 9, "D1 is no DEC and a number"},
		"a debt with no repayment":    {"| D1 | debt | Text |  |  |  |  | person |  |\n", "", 9, "does not name its repayment"},
		"an extra column":             {right + "| I1 | issue | Text |  |  |  |  | person |  | me |\n", "", 10, "10 cells"},
		"no | at the end":             {right + "| I1 | issue | Text |  |  |  |  | person\n", "", 10, "no | at its start or at its end"},
		"no | at the start":           {right + "I1 | issue | Text |  |  |  |  | person |  |\n", "", 10, "no | at its start or at its end"},
		"an ID that is a line":        {right + "| - | issue | Text |  |  |  |  | person |  |\n", "", 10, "- is no I and a number"},
		"a broken row that is closed": {"| R1 | risk | Text | 2 | 5 |\n", "- R1 closed 2026-12-09 by person: gone\n", 9, "5 cells"},
		"a risk with no impact":       {"| R1 | risk | Text | 2 |  |  |  | person |  |\n", "", 9, "no impact"},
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
		ps, err := RaidProblems(register(c.rows, c.closed))
		if err != nil {
			t.Fatal(err)
		}
		if len(ps) != 1 || ps[0].Line != c.line || !strings.Contains(ps[0].Cause, c.cause) || ps[0].Remedy == "" {
			t.Errorf("%s: %+v; want one problem on line %d that says %q", what, ps, c.line, c.cause)
		}
	}
	// Text around the table is no row, also with a | in it.
	beside := strings.Replace(string(register(right+"A note under it.\n\nRead a | b.\n", "")), "# RAID register", "# RAID register\n\nOne | two.", 1)
	if ps, err := RaidProblems([]byte(beside)); err != nil || len(ps) > 0 {
		t.Errorf("text beside the table: %+v %v; want no problem", ps, err)
	}
	// A register from before the column check, a high risk with no tripwire, open or closed, and a | in a cell are right.
	old := strings.ReplaceAll(string(register("| R1 | risk | a \\| b | 2 | 5 |  |  | person |\n| R2 | risk | c | 2 | 5 |  |  | person |\n", "- R1 closed 2026-12-09 by chat c1: it is gone\n")), "\n", "\r\n")
	old = strings.Replace(strings.Replace(old, " | check |", " |", 1), "|---|", "|", 1)
	if ps, err := RaidProblems([]byte(old)); err != nil || len(ps) > 0 {
		t.Errorf("an older register: %+v %v; want no problem", ps, err)
	}
	// A small table of another kind is no register, also beside it.
	legend := strings.Replace(string(register(right, "")), "# RAID register", "| scale | meaning |\n| :-- | --- |\n| 1 | least |", 1) + "\n## Scale\n\n| scale | meaning |\n|---|---|\n| 5 | most |\n"
	if ps, err := RaidProblems([]byte(legend)); err != nil || len(ps) > 0 {
		t.Errorf("a legend: %+v %v; want no problem", ps, err)
	}
}

// PS2.8 (F44.d): what stands around the rows can hide them. A wrong frame of the register gives one problem too, for SE would
// read less than the person wrote, or another thing.
func TestRaidFrameEditedByHand(t *testing.T) {
	const high = "| R1 | risk | Big | 2 | 5 | a sign | a plan | person |  |\n"
	good, line := string(register(high, "")), "- R1 closed 2026-12-09 by person: gone\n"
	eight := strings.Replace(strings.Replace(good, " | check |", " |", 1), "|---|---|---|---|---|---|---|---|---|", "|---|---|---|---|---|---|---|---|", 1)
	for what, c := range map[string]struct {
		text  string
		line  int // 0 for no problem
		cause string
	}{
		"a right register":              {good, 0, ""},
		"a newer format":                {strings.Replace(good, "raid/1", "raid/2", 1), 1, "raid/2 is newer"},
		"a format in quotes":            {strings.Replace(good, "raid/1", `"raid/1"`, 1), 1, "SE reads no entry of the register"},
		"a line above the front matter": {"\n" + good, 1, "SE reads no entry of the register"},
		"a closed entry, no heading":    {strings.Replace(good, "## Closed\n", line, 1), 11, "takes the entry as open"},
		"a heading in small letters":    {strings.Replace(good, "## Closed", "## closed", 1) + line, 13, "takes the entry as open"},
		"a heading that is indented":    {strings.Replace(good, "## Closed", " ## Closed", 1) + line, 13, "takes the entry as open"},
		"a deeper heading":              {strings.Replace(good, "## Closed", "### Closed", 1) + line, 13, "takes the entry as open"},
		"two columns changed places":    {strings.Replace(good, "probability | impact", "impact | probability", 1), 7, "has other columns"},
		"an ID that is the word id":     {strings.Replace(good, "| R1 |", "| id |", 1), 9, "the entry id is no R and a number"},
		"a cell too few":                {strings.Replace(good, "| a sign ", "", 1), 9, "8 cells"},
		"a row of an older register":    {strings.Replace(eight, high, "| R1 | risk | Big | 2 | 5 | a sign | a plan | person |\n", 1), 0, ""},
		"a new row in an older one":     {eight, 0, ""},
		"no | at the end":               {strings.Replace(good, "person |  |", "a \\| b | c", 1), 9, "no | at its start or at its end"},
		"no | at the start, apart":      {strings.Replace(good, "\n| R1", "\n\nR1", 1), 10, "no | at its start or at its end"},
		"a reason on two lines":         {good + "- R1 closed 2026-12-09 by person:\n  it is gone\n  since May\n", 0, ""},
	} {
		ps, err := RaidProblems([]byte(c.text))
		if err != nil {
			t.Fatal(err)
		}
		if c.line == 0 && len(ps) > 0 || c.line > 0 && (len(ps) != 1 || ps[0].Line != c.line || !strings.Contains(ps[0].Cause, c.cause) || ps[0].Remedy == "") {
			t.Errorf("%s: %+v; want line %d (0: none) that says %q\n%s", what, ps, c.line, c.cause, c.text)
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
		if a := Raid(x, args, ""); a.Kind != cli.Done {
			t.Fatalf("%v: %+v", args, a)
		}
	}
	b, _ := tree.Read(raidPath)
	if ps, err := RaidProblems(b); err != nil || len(ps) > 0 {
		t.Errorf("%+v %v\n%s", ps, err, b)
	}
}

// PS2.8: the rules come from the template, and the person reads the words of before.
func TestRaidSentencesStay(t *testing.T) {
	const usage = `se raid add <risk|assumption|issue|dependency|decision|debt> "<entry>" [--p 1-5 --i 1-5] [--tripwire "<sign>"] [--fallback "<plan>"] [--source "<where>"] [--check "<command>"]`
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
		{[]string{"issue"}, "the entry has no text", usage},
		{nil, "se raid add needs a type and an entry", usage},
	} {
		x, _ := project()
		if a := Raid(x, append([]string{"add"}, c.args...), ""); a.Kind != cli.Refusal || a.Note.Cause != c.cause || a.Note.Remedy != c.remedy {
			t.Errorf("%q: %+v; want %q, %q", c.args, a, c.cause, c.remedy)
		}
	}
}

// PS2.8: the template asks for a tripwire at no impact; a risk with an impact of 4 or more is a high one for the release.
func TestNoImpactNeedsATripwire(t *testing.T) {
	form, err := raidForm()
	if err != nil {
		t.Fatal(err)
	}
	for impact := 1; impact <= 5; impact++ {
		e := entry{"R1", "risk", "x", "1", strconv.Itoa(impact), "", "", "person"}
		if errs := form.Check(e.instance(""), sedoc.Complete); len(errs) > 0 {
			t.Errorf("impact %d: %+v", impact, errs)
		}
		_, tree := project()
		_ = tree.Seed(raidPath, register(e.row()+"\n", ""))
		if high, err := HighRisks(tree); err != nil || (len(high) == 1) != (impact >= 4) {
			t.Errorf("impact %d: high risks %q %v", impact, high, err)
		}
	}
}

// PS2.8 (F22.c): a wrong row takes no right entry that came true out of the retro, also when the log of a session is missing and
// no session left a note.
func TestCameTrueBesideAWrongRow(t *testing.T) {
	x, tree, g, h, _ := retroWorld(t)
	h.Chats["c1"] = []string{`{"type":"user","timestamp":"2026-01-08T08:00:00Z"}`}
	x.Programs.(*programs.Fake).Teach("sh -c true", sio.Result{})
	_ = tree.Seed(raidPath, register("| R1 | risk | First | 2 | 2 |  |  | person | true |\n| R2 | risk | Wrong | 2 | 2 |  |  | person | true | me |\n"+
		"| I1 | issue | Last |  |  |  |  | person | true |\n", ""))
	if _, err := g.CommitAll("work\n\nClaude-Session: https://example.test/s-1", false); err != nil {
		t.Fatal(err)
	}
	r := mustRetro(t, x, Ask{}).Report
	if !slices.Equal(r.CameTrue, []string{"R1 First", "I1 Last"}) {
		t.Errorf("%v; want both right entries", r.CameTrue)
	}
	if !names(r.Missing, "the log", "s-1") {
		t.Errorf("%+v; want the missing log named beside them", r.Missing)
	}
}
