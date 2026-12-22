package land

import (
	"se/internal/resolve"
	"se/internal/testkit/fakehub"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/cli"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/state"
)

// schema is the key schema of a push: E6.s settings and E8.s.
func schema() state.Schema { return state.NewSchema(checks.Settings(), Settings()) }

// noUsers is a contracts file with one contract that no element uses: a des-004 error finding.
const noUsers = `{"contracts": {"C1": {"users": []}}}` + "\n"

// world is an SE project with a.md and b.md on main and a work branch, checked out, that adds notes/a.md.
func world(t *testing.T) (sio.IO, *files.Fake, *vcs.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	seed := func(p, s string) {
		if err := tree.Seed(p, []byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	seed("se.yaml", "{}\n")
	seed("a.md", "a\n")
	seed("b.md", "b\n")
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	seed("notes/a.md", "A note.\n")
	if _, err := g.CommitAll("work: add a note", false); err != nil {
		t.Fatal(err)
	}
	x := sio.IO{Files: tree, VCS: g, Programs: programs.NewFake(), Harness: harness.NewFake(nil), Env: map[string]string{},
		Hub: fakeHub(t)}
	if _, err := checks.Whole(x, "", nil); err != nil { // the whole tree was checked: the open findings are known
		t.Fatal(err)
	}
	return x, tree, g
}

// fakeHub gives a hub on a fake machine: the open findings live in it (CK1.5).
func fakeHub(t *testing.T) sio.Hub {
	t.Helper()
	c := clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))
	m := hub.NewFake(c)
	h := hub.NewLazy(func() (*hub.Bus, error) { return hub.Open(m, c, "test", fakehub.Contracts(t), hub.Options{}) })
	t.Cleanup(h.Close)
	return h
}

// given makes fs open findings.
func given(t *testing.T, x sio.IO, fs ...api.Finding) {
	t.Helper()
	if err := checks.Apply(x, fs); err != nil {
		t.Fatal(err)
	}
}

// Finding 2 of the wave 3 review (F26, F32): the push to dev reads the prose findings on the changed prose files at
// their level in force: a warning does not stop it; the prose rule raised to error does (CR-13 #829: SE's own rules).
func TestPushDevProse(t *testing.T) {
	x, tree, g := world(t)
	_ = tree.Seed("notes/a.md", []byte("We leverage a note.\n"))
	if _, err := g.Commit("work: leverage", nil, []string{"notes/a.md"}); err != nil {
		t.Fatal(err)
	}
	if a := Push(x, schema()); a.Kind != cli.Done || !strings.Contains(a.Result, "checks 0 error, 1 warning") {
		t.Fatalf("warning: %+v", a)
	}
	_ = g.Checkout("work")
	seed := func(p, s string) { _ = tree.Seed(p, []byte(s)) }
	seed("se.yaml", "rule.doc-003.level: \"error\"\n")
	if _, err := g.Commit("setting", sio.Trailers{{Key: "SE-Setting", Value: "rule.doc-003.level=error"}}, []string{"se.yaml"}); err != nil {
		t.Fatal(err)
	}
	seed("notes/a.md", "We leverage note two.\n")
	if _, err := g.Commit("work: note two", nil, []string{"notes/a.md"}); err != nil {
		t.Fatal(err)
	}
	if a := Push(x, schema()); a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Cause, "error doc-003 in notes/a.md:1: ") ||
		a.Note.Remedy != `replace "leverage" with "use"` {
		t.Fatalf("error: %+v", a)
	}
}

// C18 use 4 (CR-11 K4, finding 3 of the round 2 review): with uncommitted changes the committed state is checked and
// pushed; the answer names the files that stay uncommitted, and they stay as they were. A change that would give an
// error finding takes no part.
func TestPushDevUncommitted(t *testing.T) {
	x, tree, g := world(t)
	_ = tree.Seed("ch6/contracts.json", []byte(`{"contracts": {}}`+"\n"))
	if _, err := g.CommitAll("contracts", false); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("a.md", []byte("changed\n"))
	_ = tree.Seed("ch6/contracts.json", []byte(noUsers))
	a := Push(x, schema())
	if a.Kind != cli.Done || !strings.HasPrefix(a.Result, "merged ") ||
		!strings.HasSuffix(a.Result, "; no remote, so nothing is pushed; 2 files stay uncommitted: a.md, ch6/contracts.json") {
		t.Fatalf("got %+v", a)
	}
	if b, err := g.Branch(); err != nil || b != "work" {
		t.Fatalf("branch %q %v", b, err)
	}
	if got, _ := g.Show("main", "a.md"); string(got) != "a\n" {
		t.Fatalf("main holds a.md %q", got)
	}
	if got, _ := tree.Read("a.md"); string(got) != "changed\n" {
		t.Fatalf("a.md is %q", got)
	}
	if got, _ := tree.Read("ch6/contracts.json"); string(got) != noUsers {
		t.Fatalf("contracts.json is %q", got)
	}
}

// A refused push with uncommitted changes gives them back as they were.
func TestPushDevUncommittedRefused(t *testing.T) {
	x, tree, g := world(t)
	_ = tree.Seed("ch6/contracts.json", []byte(noUsers))
	if _, err := g.CommitAll("contracts", false); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("a.md", []byte("changed\n"))
	before, _ := g.Log("main")
	if a := Push(x, schema()); a.Kind != cli.Refusal || strings.Contains(a.Note.Cause, "uncommitted") {
		t.Fatalf("got %+v", a)
	}
	if after, _ := g.Log("main"); after[0].ID != before[0].ID {
		t.Fatal("main moved")
	}
	if got, _ := tree.Read("a.md"); string(got) != "changed\n" {
		t.Fatalf("a.md is %q", got)
	}
}

// An untracked file takes no part in a push to dev; the work branch stays checked out (C18): no dirty tree, and no check of its findings.
func TestUntrackedIgnored(t *testing.T) {
	x, tree, g := world(t)
	_ = tree.Seed("scratch/contracts.json", []byte(noUsers))
	a := Push(x, schema())
	if a.Kind != cli.Done || !strings.HasPrefix(a.Result, "merged ") || !strings.HasSuffix(a.Result, "; no remote, so nothing is pushed") {
		t.Fatalf("got %+v", a)
	}
	if b, _ := g.Branch(); b != "work" {
		t.Fatalf("branch %q", b)
	}
	if got, _ := tree.Read("scratch/contracts.json"); string(got) != noUsers {
		t.Fatal("the untracked file changed")
	}
}

// Finding 5: an open finding on a file the push to dev does not change does not block it; the findings of a deleted
// file are gone; a committed file with an error finding blocks.
func TestFindingsOfThePush(t *testing.T) {
	x, tree, g := world(t)
	given(t, x, api.Finding{Rule: "des-004", Path: "b.md", Severity: "error", Cause: "c", Remedy: "r"})
	if a := Push(x, schema()); a.Kind != cli.Done {
		t.Fatalf("a finding on a file the push to dev does not change blocked: %+v", a)
	}
	next := func(branch string, change func()) cli.Answer {
		if err := g.CheckoutNew(branch); err != nil {
			t.Fatal(err)
		}
		change()
		if _, err := g.CommitAll(branch, false); err != nil {
			t.Fatal(err)
		}
		return Push(x, schema())
	}
	if a := next("work2", func() { tree.Delete("b.md") }); a.Kind != cli.Done {
		t.Fatalf("a finding on a deleted file blocked: %+v", a)
	}
	if o, _ := checks.Open(x); len(o.Findings) != 0 {
		t.Fatalf("the finding of the deleted file is still open: %+v", o)
	}
	a := next("work3", func() { _ = tree.Seed("ch6/contracts.json", []byte(noUsers)) })
	if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "des-004 in ch6/contracts.json") {
		t.Fatalf("got %+v", a)
	}
}

// Finding 11: the push to dev line counts what the checks found (a warning does not block, and is counted) and the
// tests of the selection; it is no fixed text.
func TestPushLineCounts(t *testing.T) {
	x, tree, g := world(t)
	_ = tree.Seed("se.yaml", []byte("rule.des-004.level: \"warning\"\n"))
	_ = tree.Seed("ch6/contracts.json", []byte(noUsers))
	if _, err := g.CommitAll("a contract with no users, at warning level", false); err != nil {
		t.Fatal(err)
	}
	a := Push(x, schema())
	if a.Kind != cli.Done || !strings.Contains(a.Result, ": checks 0 error, 1 warning (des-004 in ch6/contracts.json:1), 0 of 0 selected tests pass, no error finding") {
		t.Fatalf("got %+v", a)
	}
}

// Finding 6 of the wave 2 review (C05, C18 error 2, CR-6 E1): an open critical finding blocks a push to dev wherever it
// sits, also on a machine-local file the push to dev does not change; SE is down (C25).
func TestCriticalFindingAnywhereBlocks(t *testing.T) {
	x, _, g := world(t)
	given(t, x, api.Finding{Rule: "se-003", Path: ".se/op.log", Severity: "critical",
		Cause: "op-log not written since 2026-12-01T10:00:00Z", Remedy: "r"})
	before, _ := g.Log("main")
	if a := Push(x, schema()); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "se-003") {
		t.Fatalf("got %+v", a)
	}
	if after, _ := g.Log("main"); after[0].ID != before[0].ID {
		t.Fatal("main moved")
	}
}

// C18 error 1 (K7.4): the work branch is behind the dev branch: the push merges locally and checks the merged tree,
// which holds both sides.
func TestPushDevBehind(t *testing.T) {
	x, tree, g := world(t)
	_ = g.Checkout("main")
	_ = tree.Seed("c.md", []byte("c\n"))
	if _, err := g.Commit("c on main", nil, []string{"c.md"}); err != nil {
		t.Fatal(err)
	}
	_ = g.Checkout("work")
	if a := Push(x, schema()); a.Kind != cli.Done || !strings.HasPrefix(a.Result, "merged ") {
		t.Fatalf("got %+v", a)
	}
	for _, p := range []string{"c.md", "notes/a.md"} {
		if _, err := g.Show("main", p); err != nil {
			t.Fatalf("%s not on main: %v", p, err)
		}
	}
}

// The remote refuses the push for what is in it: the dev branch and the work are as before, and the answer names the
// remote's reason. Work that the person takes out of the branch then never gets out.
func TestPushDevRemoteRefuses(t *testing.T) {
	x, tree, g := world(t)
	b := far(t, g)
	b.Refuse("denied by policy")
	for range 2 {
		refusedDev(t, x, "not pushed, main is as before: remote: denied by policy", "git reset --soft ")
	}
	start, _ := g.Head("main")
	_ = g.Checkout(start.ID)
	if err := g.CheckoutNew("again"); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("b.md", []byte("b2\n"))
	if _, err := g.Commit("work without the note", nil, []string{"b.md"}); err != nil {
		t.Fatal(err)
	}
	b.Accept()
	if a := Push(x, schema()); a.Kind != cli.Done || !strings.HasPrefix(a.Result, "pushed ") {
		t.Fatalf("once the remote takes it: %+v", a)
	}
	if _, err := g.Show(b.Refs["main"], "notes/a.md"); err == nil {
		t.Error("the remote has what the person took out")
	}
	refusedDev(t, x, "nothing to push", "commit the work on again")
}

// A project got its remote after its first pushes: the next se push sends the merges that stand in the dev branch, also
// with no new work.
func TestPushDevToANewRemote(t *testing.T) {
	x, _, g := world(t)
	if a := Push(x, schema()); a.Kind != cli.Done || !strings.HasSuffix(a.Result, "; no remote, so nothing is pushed") {
		t.Fatalf("%+v", a)
	}
	b := g.InitBare("/far")
	if err := g.AddRemote("origin", "/far"); err != nil {
		t.Fatal(err)
	}
	b.Refuse("denied by policy")
	refusedDev(t, x, "not pushed, main is as before: remote: denied by policy", "fix what the remote names")
	b.Accept()
	main, _ := g.Head("main")
	if a := Push(x, schema()); a.Kind != cli.Done || !strings.HasPrefix(a.Result, "pushed "+main.ID[:6]+" to main") || b.Refs["main"] != main.ID {
		t.Errorf("%+v", a)
	}
}

// The remote refuses commits that stand in the dev branch from before: only a person may move that branch back, for the
// guard refuses it to an agent. With no new work the answer names no commit of the work branch.
func TestPushDevRefusedForCommitsFromBefore(t *testing.T) {
	x, tree, g := world(t)
	b := far(t, g)
	_ = g.Checkout("main")
	_ = tree.Seed("d.md", []byte("d\n"))
	if _, err := g.Commit("d", sio.Trailers{{Key: "SE-Push-Dev", Value: "1"}}, []string{"d.md"}); err != nil {
		t.Fatal(err)
	}
	_ = g.Checkout("work")
	b.Refuse("denied by policy")
	const back = "goes when a person runs git branch -f main origin/main"
	refusedDev(t, x, "not pushed, main is as before", back)
	_ = g.Checkout("main")
	if err := g.CheckoutNew("none"); err != nil {
		t.Fatal(err)
	}
	refusedDev(t, x, "not pushed, main is as before", back)
	if a := Push(x, schema()); strings.Contains(a.Note.Remedy, "git reset --soft") {
		t.Errorf("no new work: %+v", a)
	}
}

// HND1 (the person's decision of 20 Dec): a push to dev that would add a handover file is refused, and main stays.
func TestPushDevRefusesAHandover(t *testing.T) {
	x, tree, g := world(t)
	_ = tree.Seed("docs/handover.md", []byte("Next: b.\n"))
	if _, err := g.CommitAll("work: handover", false); err != nil {
		t.Fatal(err)
	}
	before, _ := g.Log("main")
	a := Push(x, schema())
	if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "adds a handover (docs/handover.md)") {
		t.Fatalf("got %+v", a)
	}
	if after, _ := g.Log("main"); after[0].ID != before[0].ID {
		t.Fatal("main moved")
	}
	if b, _ := g.Branch(); b != "work" {
		t.Fatalf("branch %q", b)
	}
}

// A push to dev with a hub that knows no findings, such as one that stood idle, checks the whole tree itself.
func TestPushChecksTheTreeWhenNothingIsKnown(t *testing.T) {
	x, _, _ := world(t)
	x.Hub = fakeHub(t) // the hub started again: it lost the findings
	if a := Push(x, schema()); a.Kind != cli.Done {
		t.Errorf("%+v; want the push", a)
	}
	if o, err := checks.Open(x); err != nil || !o.Known {
		t.Errorf("after the push: %+v %v; want the open findings known", o, err)
	}
}

// Every open error stops a push, and the answer names all of them at once, each with its own remedy: a handover, a
// use case whose requirement was not looked at, and a contract with no user.
func TestPushTellsEveryErrorAtOnce(t *testing.T) {
	x, tree, g := world(t)
	_ = tree.Seed("docs/use-cases.md", []byte("- UC1: a day costs at most 15 euros\n"))
	_ = tree.Seed("docs/requirements.md", []byte("- R1: the fee stops at 15 euros (serves UC1)\n"))
	if _, err := g.CommitAll("work: a use case", false); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("docs/use-cases.md", []byte("- UC1: a day costs at most 20 euros\n"))
	_ = tree.Seed("docs/handover.md", []byte("Next: b.\n"))
	_ = tree.Seed("ch6/contracts.json", []byte(noUsers))
	if _, err := g.CommitAll("work: three errors", false); err != nil {
		t.Fatal(err)
	}
	a := Push(x, schema())
	var out strings.Builder
	if code := a.Write("se push", &out, &out); code != 2 {
		t.Errorf("exit %d", code)
	}
	want := []string{"se: refused: 3 errors stop the push; remedy: fix each one below, commit, then se push",
		"  1. the commit adds a handover (docs/handover.md)",
		"  2. error trc-002 in docs/requirements.md:1: look again at R1: it serves UC1, whose text changed from",
		"  3. error des-004 in ch6/contracts.json:1: "}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != len(want) {
		t.Fatalf("got\n%s", out.String())
	}
	for i, l := range lines {
		if !strings.HasPrefix(l, want[i]) || !strings.Contains(l, "; remedy: ") {
			t.Errorf("line %d: %s; want %s", i, l, want[i])
		}
	}
	if b, _ := g.Branch(); b != "work" {
		t.Errorf("on %s", b)
	}
}

// F57.f: a push in which an integration test passes compares the code with the elements, stops at a departure and names
// each one with its remedy. A project with no integration test pushes as before.
func TestGreenPointStopsThePush(t *testing.T) {
	x, tree, g := world(t)
	x.Clock, tree.Rules.Repo = clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)), "/r"
	p := x.Programs.(*programs.Fake)
	p.TeachProgram("sh", func([]string, string) sio.Result { return sio.Result{} })
	p.TeachProgram("go", func(args []string, _ string) sio.Result {
		return sio.Result{Stdout: `{"ImportPath": "m/src/report", "Dir": "/r/src/report", "Imports": ["m/src/billing"], "GoFiles": ["p.go"]}
{"ImportPath": "m/src/billing", "Dir": "/r/src/billing", "GoFiles": ["b.go"]}
`}
	})
	commit := func(files map[string]string) {
		t.Helper()
		for f, s := range files {
			if err := tree.Seed(f, []byte(s)); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := g.CommitAll("work", false); err != nil {
			t.Fatal(err)
		}
	}
	commit(map[string]string{
		"se.yaml": "process.size: full\ncomponents: {se: {config: {checks: {tests.command: make test}}}}\n", "go.mod": "module m\n\ngo 1.24\n",
		"src/report/p.go": "package report\n", "src/billing/b.go": "package billing\n", "src/util/x.rb": "x = 1\n",
		"tests/one_test.go":          "package tests\n",
		"ch5/element-structure/e.md": "- E2: It prints. Files: src/report. Uses: nothing.\n- E5: It bills. Files: src/billing. Uses: E2.\n",
	})
	green := func(kind string) []string {
		t.Helper()
		var out strings.Builder
		if a := Push(x, schema()); a.Write("se push", &out, &out) != map[string]int{"done": 0, "refused": 2}[kind] {
			t.Errorf("want the push %s; got\n%s", kind, out.String())
		}
		var got []string
		for _, l := range strings.Split(out.String(), "\n") {
			if _, cause, ok := strings.Cut(l, "error arc-001 in "); ok {
				got = append(got, cause)
			}
		}
		return got
	}
	if got := green("done"); got != nil {
		t.Errorf("with no integration test: %q", got)
	}
	commit(map[string]string{"ch6/integration-tests/t.md": "- IT2: It bills what it prints. Test: tests/one_test.go::TestOne. Needs: W1, W2.\n", "src/util/x.rb": "x = 2\n"})
	want := []string{
		"src/report: forbidden dependency: src/report imports src/billing (E2 may not use E5), at green point IT2; remedy: change the code, or change E2 in ch5/element-structure/ and run se 5.5",
		"src/util/x.rb: src/util/x.rb belongs to no element of 5.5, at green point IT2; remedy: move it, or name it in the Files of an element in ch5/element-structure/ and run se 5.5"}
	if got := green("refused"); !slices.Equal(got, want) {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
