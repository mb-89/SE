package casegen

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"se/internal/app"
	sio "se/internal/io"
	"se/internal/io/doorset"
	"se/internal/io/files"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/tests/runner"
)

const story = "---\nkind: story\nid: Story 2\ntitle: \"start\"\n---\n\n# Story 2: start\n\n" +
	"| You do | SE does |\n|---|---|\n" +
	"| Start a session | Boots |\n" +
	"| Look around |  |\n" +
	"| Wait | Works on its own |\n" +
	"| Stop | Keeps the work |\n\n" +
	"## Usage\n\n" +
	"### Start a session\n```shell\nclaude --agent se\n# expect: the status bar shows \"SE 0\"\n# expect: no findings\n```\n\n" +
	"### Wait\nSE works on its own; nothing to type.\n\n" +
	"### Stop\n```session\n/se:stop\n# expect: the work is committed\ngit log -1\n# expect: the checkpoint commit\n```\n"

func ids(ls []Line) []string {
	var out []string
	for _, l := range ls {
		out = append(out, l.ID)
	}
	return out
}

// G1
func TestEveryExpectLineGivesOneCase(t *testing.T) {
	ls, err := Story("story-02-start", story)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"S2.u1.e1", "S2.u1.e2", "S2.u3", "S2.u4.e1", "S2.u4.e2"}
	if got := ids(ls); !slices.Equal(got, want) {
		t.Fatalf("ids %v; want %v", got, want)
	}
	l := ls[0]
	if l.Table != "story-02-start" || l.Source != "stories/story-02-start.md" || !slices.Equal(l.Serves, []string{"S2.r1"}) {
		t.Errorf("first line: %+v", l)
	}
	if l.Text != `shell: claude --agent se # expect: the status bar shows "SE 0"` {
		t.Errorf("text %q", l.Text)
	}
	if ls[1].Text != "shell: claude --agent se # expect: no findings" {
		t.Errorf("a second expect line takes the same command: %q", ls[1].Text)
	}
	if ls[4].Text != "session: git log -1 # expect: the checkpoint commit" || !slices.Equal(ls[4].Serves, []string{"S2.r4"}) {
		t.Errorf("a later command: %+v", ls[4])
	}
	if ls[3].Text != "session: /se:stop # expect: the work is committed" {
		t.Errorf("text %q", ls[3].Text)
	}
	ls, err = Story("story-03.1-change", strings.Replace(story, "id: Story 2", "id: Story 3.1", 1))
	if err != nil || len(ls) == 0 || ls[0].ID != "S3.1.u1.e1" {
		t.Errorf("story 3.1: %v %v", ids(ls), err)
	}
}

// G2
func TestProseUsageGivesOneCase(t *testing.T) {
	ls, _ := Story("story-02-start", story)
	var prose *Line
	for i := range ls {
		if ls[i].ID == "S2.u3" {
			prose = &ls[i]
		}
	}
	if prose == nil {
		t.Fatalf("no case for the prose usage: %v", ids(ls))
	}
	if prose.Text != "you: Wait | SE: Works on its own" || !slices.Equal(prose.Serves, []string{"S2.r3"}) {
		t.Errorf("prose: %+v", *prose)
	}
}

func TestRowWithoutUsage(t *testing.T) {
	ls, err := Story("story-02-start", story)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range ls {
		if strings.HasPrefix(l.ID, "S2.u2") {
			t.Errorf("a row where SE does nothing gives a case: %v", l.ID)
		}
	}
	bad := strings.Replace(story, "### Wait\n", "### Pause\n", 1)
	if _, err := Story("story-02-start", bad); err == nil || !strings.Contains(err.Error(), `row "Wait" has no usage`) {
		t.Errorf("a row with SE behaviour and no usage: %v", err)
	}
	if _, err := Story("story-02-start", bad); err == nil || !strings.Contains(err.Error(), `usage "Pause" matches no row`) {
		t.Errorf("a usage with no row: %v", err)
	}
	noExpect := strings.Replace(story, "# expect: the status bar shows \"SE 0\"\n# expect: no findings\n", "", 1)
	if _, err := Story("story-02-start", noExpect); err == nil || !strings.Contains(err.Error(), "no \"# expect:\" line") {
		t.Errorf("a block with no expect line: %v", err)
	}
}

// G3
func TestBacklogged(t *testing.T) {
	if ls, _ := Story("story-02-start", story); len(ls) == 0 {
		t.Fatal("the story without the mark gives no case")
	}
	ls, err := Story("story-02-start", strings.Replace(story, "kind: story\n", "kind: story\nbacklogged: G6-9\n", 1))
	if err != nil || len(ls) != 0 {
		t.Errorf("a backlogged story: %v %v", ids(ls), err)
	}
}

const its = `# a comment
tests:
  IT1:
    serves: C1.a
    kind: test
    given: "the cap at 3"
    when: "the dispatcher runs"
    then: "three asks"
  IT2:
    serves: F22.c
    kind: judged
    given: "a project"
    when: "the retro runs"
    then: "the report reads well"
    rubric: ["clear"]
    pass: all
  IT10:
    serves: Q2
    kind: test
    given: "g"
    when: "w"
    then: "t"
`

// G4
func TestEveryIntegrationTestGivesOneCase(t *testing.T) {
	ls, err := Tests([]byte(its))
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(ls); !slices.Equal(got, []string{"IT1", "IT2", "IT10"}) {
		t.Fatalf("ids %v; want IT1 IT2 IT10, in number order", got)
	}
	l := ls[0]
	if l.Table != "integration" || l.Source != Integration || !slices.Equal(l.Serves, []string{"IT1", "C1.a"}) {
		t.Errorf("IT1: %+v", l)
	}
	if l.Text != "IT1 (C1.a): given the cap at 3; when the dispatcher runs; then three asks" {
		t.Errorf("text %q", l.Text)
	}
	if _, err := Tests([]byte("tests:\n  IT1:\n    serves: C1.a\n")); err == nil {
		t.Error("a test with no then is not an error")
	}
}

// G5: a pending case is red for the right reason in red mode, and "not built yet" in normal mode.
func TestPendingIsRed(t *testing.T) {
	l := Line{ID: "S2.u1.e1", Table: "t", Source: "stories/t.md", Text: "shell: x # expect: y", Serves: []string{"S2.r1"}}
	raw := Pending(l)
	c := asCase(t, raw)
	if c.ID != l.ID || c.Text != l.Text || c.Source != l.Source || !slices.Equal(c.Serves, l.Serves) || c.Status != "ready" || c.Todo != "" {
		t.Errorf("pending case: %+v", c)
	}
	if !IsPending(raw) {
		t.Error("IsPending of a pending case is false")
	}
	var r runner.Run
	if err := json.Unmarshal(c.Run, &r); err != nil || r.Call != PendingCall {
		t.Fatalf("run %s: %v", c.Run, err)
	}
	v, err := app.WithCalls(doorset.IO{}).Call(r.Call, r.Args)
	res := runner.Result{Value: v, Err: err}
	if got := runner.Judge(runner.Mode{Red: true}, c, nil, nil, res); got.Outcome != runner.RightRed || got.Reason != runner.ReasonNotImplemented {
		t.Errorf("red mode: %s (%q), %v", got.Outcome, got.Reason, err)
	}
	if got := runner.Judge(runner.Mode{}, c, nil, nil, res); got.Outcome != runner.NotYet {
		t.Errorf("normal mode: %s", got.Outcome)
	}
	// the want can fail on an answer: a written answer passes it, so it is not a want that holds for nothing
	if got := runner.Judge(runner.Mode{}, c, nil, nil, runner.Result{Value: map[string]any{"written": true}}); got.Outcome != runner.Pass {
		t.Errorf("the want does not hold on its answer: %s %v", got.Outcome, got.Fails)
	}
}

func written(l Line, cmd string) *yaml.Node {
	return node(map[string]any{"id": l.ID, "source": l.Source, "text": l.Text, "serves": l.Serves, "level": "system",
		"kind": "cli", "setup": []any{}, "run": map[string]any{"cmd": cmd}, "want": map[string]any{"exit": 0}, "status": "ready"})
}

func table(t *testing.T, cs ...*yaml.Node) []byte {
	b, err := yaml.Marshal(cs)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// asCase reads a case as the runner does.
func asCase(t *testing.T, n *yaml.Node) (c runner.Case) {
	t.Helper()
	b, err := yaml.Marshal(n)
	if err == nil {
		err = runner.Decode(b, &c)
	}
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func read(t *testing.T, b []byte) map[string]*yaml.Node {
	var cs []yaml.Node
	if err := yaml.Unmarshal(b, &cs); err != nil {
		t.Fatalf("table: %v: %s", err, b)
	}
	out := map[string]*yaml.Node{}
	for i := range cs {
		out[asCase(t, &cs[i]).ID] = &cs[i]
	}
	return out
}

// G6 (the card): a changed story changes its case.
func TestChangedStoryChangesItsCase(t *testing.T) {
	a := Line{ID: "S2.u1.e1", Table: "t", Source: "stories/t.md", Text: "shell: se a # expect: one", Serves: []string{"S2.r1"}}
	b := Line{ID: "S2.u1.e2", Table: "t", Source: "stories/t.md", Text: "shell: se a # expect: two", Serves: []string{"S2.r1"}}
	old := table(t, written(a, "se a"), written(b, "se a"))

	out, rep, err := Merge([]Line{a, b}, old)
	if err != nil {
		t.Fatal(err)
	}
	got := read(t, out)
	if IsPending(got["S2.u1.e1"]) || IsPending(got["S2.u1.e2"]) || !slices.Equal(rep.Kept, []string{"S2.u1.e1", "S2.u1.e2"}) {
		t.Errorf("same text: written cases not kept: %+v", rep)
	}

	b2 := b
	b2.Text = "shell: se a # expect: two, and three"
	out, rep, _ = Merge([]Line{a, b2}, old)
	got = read(t, out)
	if !IsPending(got["S2.u1.e2"]) || IsPending(got["S2.u1.e1"]) || !slices.Equal(rep.Reset, []string{"S2.u1.e2"}) {
		t.Errorf("changed expect line: %+v, report %+v", asCase(t, got["S2.u1.e2"]), rep)
	}
	if c := asCase(t, got["S2.u1.e2"]); !strings.Contains(c.Text, "two, and three") {
		t.Errorf("the pending case has the old text: %s", c.Text)
	}

	a2 := a
	a2.Text = "shell: se b # expect: one"
	_, rep, _ = Merge([]Line{a2, b}, old)
	if !slices.Equal(rep.Reset, []string{"S2.u1.e1"}) {
		t.Errorf("changed command: report %+v", rep)
	}

	// a line moves: a new line before it, so its id changes; the written case follows its text
	n := Line{ID: "S2.u1.e1", Table: "t", Source: "stories/t.md", Text: "shell: se a # expect: zero", Serves: []string{"S2.r1"}}
	a3, b3 := a, b
	a3.ID, b3.ID = "S2.u1.e2", "S2.u1.e3"
	out, rep, _ = Merge([]Line{n, a3, b3}, old)
	got = read(t, out)
	if !IsPending(got["S2.u1.e1"]) || IsPending(got["S2.u1.e2"]) || IsPending(got["S2.u1.e3"]) {
		t.Errorf("moved lines: %+v", rep)
	}
	c := asCase(t, got["S2.u1.e2"])
	if c.Text != a.Text || c.ID != "S2.u1.e2" {
		t.Errorf("moved case: %+v", c)
	}
	if len(rep.Reset) != 0 || len(rep.Removed) != 0 {
		t.Errorf("a move is no reset and no removal: %+v", rep)
	}

	out, rep, _ = Merge([]Line{a}, old)
	if _, ok := read(t, out)["S2.u1.e2"]; ok || !slices.Equal(rep.Removed, []string{"S2.u1.e2"}) {
		t.Errorf("removed line: %+v", rep)
	}

	out, rep, _ = Merge([]Line{a}, nil)
	if !IsPending(read(t, out)["S2.u1.e1"]) || !slices.Equal(rep.Pending, []string{"S2.u1.e1"}) {
		t.Errorf("no table yet: %+v", rep)
	}
	// a written case keeps every field of its own, byte for byte, with its comments (PS2.14)
	was := "# why this table\n- id: S2.u1.e1\n  source: stories/t.md\n  text: 'shell: se a # expect: one'\n  serves: [S2.r1]\n" +
		"  # why this command\n  run:\n    cmd: se a # and no other\n  want: {exit: 0}\n"
	if out, _, _ = Merge([]Line{a}, []byte(was)); string(out) != was {
		t.Errorf("written case changed:\n%s\nwant\n%s", out, was)
	}
}

// G7: the tables in se/tests/cases/i2 are what the generator gives from the stories and integration.yaml now.
func TestTablesAreCurrent(t *testing.T) {
	disk := files.Real{Root: "../../../.."} // the repository, from se/tests/cases/casegen
	all, old, rep, err := Tables(disk)
	if err != nil {
		t.Fatal(err)
	}
	tables, gone, err := OnDisk(all, nil)
	if err != nil {
		t.Fatal(err)
	}
	gone = slices.DeleteFunc(gone, func(p string) bool { // a table with no written case has no file
		_, err := disk.Read(p)
		return errors.Is(err, sio.ErrNotFound)
	})
	gone = append(gone, old...)
	if len(tables) == 0 {
		t.Fatal("no tables")
	}
	for p, want := range tables {
		got, err := disk.Read(p)
		switch {
		case errors.Is(err, sio.ErrNotFound):
			t.Errorf("%s: missing; run go run ./tests/cases/casegen/write in se/", p)
		case err != nil:
			t.Errorf("%s: %v", p, err)
		case !bytes.Equal(got, want):
			t.Errorf("%s: not current (reset %v, removed %v); run go run ./tests/cases/casegen/write in se/", p, rep.Reset, rep.Removed)
		}
	}
	for _, p := range gone {
		t.Errorf("%s: no source gives it any more; run go run ./tests/cases/casegen/write in se/", p)
	}
}

// Where SE does nothing there is nothing to build: the line gets no pending case, and a case that somebody wrote stays.
func TestALineWhereSEDoesNothing(t *testing.T) {
	ls, err := Story("story-02-start", strings.Replace(story, "| Works on its own |", "| Nothing; the call is outside SE |", 1))
	if err != nil || len(ls) != 5 || !ls[2].Idle || ls[1].Idle {
		t.Fatalf("%+v %v", ls, err)
	}
	b, rep, err := Merge(ls, nil)
	if err != nil || len(read(t, b)) != 4 || slices.Contains(rep.Pending, "S2.u3") {
		t.Errorf("no case written: %v %v\n%s", err, rep.Pending, b)
	}
	b, _, err = Merge(ls, []byte("- id: S2.u3\n  source: a\n  text: '"+ls[2].Text+"'\n  serves: []\n  run: {cmd: se a}\n"))
	if err != nil || len(read(t, b)) != 5 {
		t.Errorf("a written case: %v\n%s", err, b)
	}
}

// The tables on disk hold no pending case; the runner still gets each of them, made from its line.
func TestThePendingCasesAreNotKept(t *testing.T) {
	a, b := Line{ID: "S2.u1.e1", Text: "a"}, Line{ID: "S2.u1.e2", Text: "b"}
	written := "- id: S2.u1.e1\n  source: \"\"\n  text: a\n  serves: []\n  run:\n    cmd: se a\n"
	full, _, err := Merge([]Line{a, b}, []byte(written))
	if err != nil {
		t.Fatal(err)
	}
	none, _, _ := Merge([]Line{b}, nil)
	p, q := TablesDir+"/t.yaml", TablesDir+"/u.yaml"
	disk, gone, err := OnDisk(map[string][]byte{p: full, q: none}, nil)
	if err != nil || len(disk) != 1 || string(disk[p]) != written || !slices.Equal(gone, []string{q}) {
		t.Errorf("on disk: %s, gone %v, %v", disk[p], gone, err)
	}
	again, _, _ := Merge([]Line{a, b}, disk[p])
	if !bytes.Equal(again, full) {
		t.Errorf("made again:\n%s\nwant\n%s", again, full)
	}
	all := All{p: again}
	if ns, _ := all.List("cases/i2"); !slices.Equal(ns, []string{"t.yaml"}) {
		t.Errorf("tables %v", ns)
	}
	if got, err := all.Read("cases/i2/t.yaml"); err != nil || len(read(t, got)) != 2 {
		t.Errorf("the runner gets %s, %v", got, err)
	}
	if _, err := all.Read("cases/i2/x.yaml"); !errors.Is(err, sio.ErrNotFound) {
		t.Errorf("no table: %v", err)
	}
}

// TestTables checks the counts of the generated tables against the sources: one case per expect line, per prose
// usage and per integration test.
func TestTables(t *testing.T) {
	disk := files.Real{Root: "../../../.."}
	tables, _, _, err := Tables(disk)
	if err != nil {
		t.Fatal(err)
	}
	n, expects, its := 0, 0, 0
	for p, b := range tables {
		n += len(read(t, b))
		if strings.HasSuffix(p, "/integration.yaml") {
			its = len(read(t, b))
		}
	}
	names, _ := disk.List(StoriesDir)
	for _, name := range names {
		if strings.HasPrefix(name, "story-") {
			b, _ := disk.Read(StoriesDir + "/" + name)
			if !strings.Contains(strings.SplitN(string(b), "\n---", 2)[0], "backlogged:") {
				expects += strings.Count(string(b), "# expect:")
			}
		}
	}
	y, _ := disk.Read(Integration)
	ls, _ := Tests(y)
	if its != len(ls) || its == 0 {
		t.Errorf("integration cases %d; want one per test, %d", its, len(ls))
	}
	if n < expects+its {
		t.Errorf("%d cases; want at least one per expect line (%d) and per integration test (%d)", n, expects, its)
	}
}

// A line that Go tests hold names them, and the runner does not get it. A changed line is open again. A proof that
// proves nothing is an error: no Go test has the name, or it cannot fail. So is a run beside a proof.
func TestAProofStandsInPlaceOfARun(t *testing.T) {
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners{filerules.Root: "test"}})
	put := func(p, text string) {
		t.Helper()
		if err := tree.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	p := TablesDir + "/integration.yaml"
	line := func(then string) {
		put(Integration, "tests:\n  IT1: {serves: C1.a, given: a, when: b, then: "+then+"}\n  IT2: {serves: C1.b, given: a, when: b, then: c}\n")
	}
	proof := func(name string) {
		put(p, "- id: IT1\n  text: 'IT1 (C1.a): given a; when b; then c'\n  proof: ['"+name+"']\n")
	}
	run := func() []string {
		t.Helper()
		tables, _, _, err := Tables(tree)
		if err != nil {
			t.Fatal(err)
		}
		b, err := All(tables).Read("cases/i2/integration.yaml")
		if err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, c := range read(t, b) {
			var h struct{ ID string }
			_ = c.Decode(&h)
			ids = append(ids, h.ID)
		}
		slices.Sort(ids) // read gives them in no order
		return ids
	}
	put(StoriesDir+"/story-02-start.md", story)
	put("se/internal/work/a.go", "package work\n\nfunc TestNoTest(t *testing.T) { t.Fatal() }\n")
	put("se/internal/work/a_test.go", "package work\n\nfunc TestTheCap(t *testing.T) {\n\tif cap(x) == 0 {\n\t\tt.Skip()\n\t}\n\tt.Fatal()\n}\n\n"+
		"/*\nfunc TestInAComment(t *testing.T) { t.Fatal() }\n*/\n\nfunc helper(t *testing.T) { t.Fatal() }\n\nfunc TestTwo(t *testing.T, n int) { t.Fatal() }\n\n"+
		"func TestEmpty(t *testing.T) {\n}\n\nfunc TestLazy(t *testing.T) { _ = cap(x) }\n\nfunc TestSkips(t *testing.T) {\n\tt.Skipf(\"later\")\n\tt.Fatal()\n}\n\n"+
		"func (s suite) TestOfAType(t *testing.T) { t.Fatal() }\n")
	put("se/internal/work/never_test.go", "//go:build never\n\npackage work\n\nfunc TestNever(t *testing.T) { t.Fatal() }\n")
	put("se/internal/work/b_windows_test.go", "package work\n\nfunc TestOnWindows(t *testing.T) { t.Fatal() }\n")
	put("tools/listener/a_test.go", "package main\n\nfunc TestBeside(t *testing.T) { t.Fatal() }\n")
	put("se/tests/cases/RF.yaml", "- {id: F1.v, status: ready, run: {cmd: se}}\n- {id: F2.v, status: pending, run: {call: pending}}\n- {id: F3.v, status: ready}\n")
	line("c")
	for _, name := range []string{"internal/work::TestOnWindows", "../tools/listener::TestBeside", "tests/cases/RF.yaml::F1.v", "internal/work::TestTheCap"} {
		proof(name)
		if got := run(); !slices.Equal(got, []string{"IT2"}) {
			t.Errorf("%s: the runner gets %v; want IT2 alone", name, got)
		}
	}
	line("d")
	if got := run(); !slices.Equal(got, []string{"IT1", "IT2"}) {
		t.Errorf("after a change of the line the runner gets %v; want IT1 again", got)
	}
	line("c")
	refused := func(name, why string) {
		t.Helper()
		if _, _, _, err := Tables(tree); err == nil || !strings.Contains(err.Error(), p+":1: "+why) {
			t.Errorf("%s: %v; want %q", name, err, why)
		}
	}
	for name, why := range map[string]string{
		"internal/work::TestTheCa":      "is no Go test",
		"internal/work::TestNoTest":     "is no Go test",
		"internal/none::TestTheCap":     "is no Go test",
		"TestTheCap":                    "is no Go test",
		"../tools/listener::TestBesid":  "is no Go test",
		"../tools/none::TestBeside":     "is no Go test",
		"internal/work::TestInAComment": "is no Go test",
		"internal/work::helper":         "is no Go test",
		"internal/work::TestTwo":        "is no Go test",
		"internal/work::TestOfAType":    "is no Go test",
		"internal/work::TestEmpty":      "checks nothing",
		"internal/work::TestLazy":       "checks nothing",
		"internal/work::TestSkips":      "always skips",
		"internal/work::TestNever":      "stands in a file that neither Linux nor Windows builds",
		"tests/cases/RF.yaml::F2.v":     "is no case that runs",
		"tests/cases/RF.yaml::F3.v":     "is no case that runs",
		"tests/cases/RF.yaml::F4.v":     "is no case that runs",
		"tests/cases/RG.yaml::F1.v":     "is no case",
	} {
		proof(name)
		refused(name, name+" "+why)
	}
	put(p, "- id: IT1\n  text: 'IT1 (C1.a): given a; when b; then c'\n  proof: ['internal/work::TestTheCap']\n  run: {cmd: se}\n")
	refused("a run and a proof", "the case has a proof and a run")
}
