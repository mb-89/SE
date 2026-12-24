package land

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"se/internal/resolve"
	"se/internal/testkit/itemindex"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"se/internal/api"
	"se/internal/checks"
	"se/internal/checks/store"
	"se/internal/cli"
	"se/internal/derived"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/settings"
	"se/internal/state"
)

// schema is the key schema of a push and a release.
func schema() state.Schema {
	return state.NewSchema(store.Settings(), state.Schema{"release.branch": "release", buildKey: "", artifactsKey: "", pagesKey: "", placesKey: ""})
}

// noUsers is a contracts file with one contract that no element uses: a chk-029 error finding.
const noUsers = `{"contracts": {"C1": {"users": []}}}` + "\n"

// world is an SE project with a.md and b.md on main and a work branch, checked out, that adds notes/a.md.
func world(t *testing.T) (sio.IO, *files.Fake, *vcs.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Install: "/se"})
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
		Hub: testHub(t), Clock: clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))}
	if _, err := checks.Whole(x, "", nil); err != nil { // the whole tree was checked: the open findings are known
		t.Fatal(err)
	}
	return x, tree, g
}

// testHub gives a hub on a local machine: the open findings live in it (CK1.5).
func testHub(t *testing.T) sio.Hub { return indexHub(t, nil, nil) }

// withIndex gives x a hub with the item index of its project, for a push of texts that have an ID. The worlds of the other tests
// do without: a test of faults makes hundreds, and each index stays until its end.
func withIndex(t *testing.T, x sio.IO) sio.IO {
	t.Helper()
	x.Hub = indexHub(t, x.Files, x.VCS)
	return x
}

// contracts are those of every hub of these tests. A program compiles them once, at its start.
var contracts = sync.OnceValues(hub.Embedded)

// oneMachine is the machine of every hub of these tests, and worlds counts the workspaces on it. Each world has a workspace of its own, which
// shares nothing with another. A machine for each world compiled the contracts again, and that was two thirds of the time of these tests.
var (
	oneMachine = sync.OnceValues(func() (*hub.Local, error) {
		store, err := os.MkdirTemp("", "land")
		return hub.NewLocal(clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)), store), err
	})
	worlds atomic.Int64
)

// TestMain ends that machine after the last test.
func TestMain(m *testing.M) {
	code := m.Run()
	if on, err := oneMachine(); err == nil {
		on.Close()
		_ = os.RemoveAll(on.Store)
	}
	os.Exit(code)
}

// indexHub is testHub with the item index of the project of tree and g, as the daemon runs it: a push asks it.
func indexHub(t *testing.T, tree sio.Files, g sio.VersionControl) sio.Hub {
	t.Helper()
	c := clock.NewFake(time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC))
	m, no := oneMachine()
	k, err := contracts()
	if err = errors.Join(no, err); err != nil {
		t.Fatal(err)
	}
	ws := fmt.Sprint("test-", worlds.Add(1))
	if tree != nil {
		b, err := m.Own(c, ws, k, hub.Options{})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(b.Close)
		itemindex.Serve(t, b, tree, g)
	}
	h := hub.NewLazy(func() (*hub.Bus, error) { return hub.Open(m, c, ws, k, hub.Options{}) })
	t.Cleanup(h.Close)
	return h
}

// given makes fs open findings.
func given(t *testing.T, x sio.IO, fs ...api.Finding) {
	t.Helper()
	if err := store.Apply(x, fs); err != nil {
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
	if a := Push(x, schema(), "", verify); a.Kind != cli.Done || !strings.Contains(a.Result, "checks 0 error, 1 warning") {
		t.Fatalf("warning: %+v", a)
	}
	_ = g.Checkout("work")
	seed := func(p, s string) { _ = tree.Seed(p, []byte(s)) }
	seed("se.yaml", "rule.chk-011.level: \"error\"\n")
	if _, err := g.Commit("setting", nil, []string{"se.yaml"}); err != nil {
		t.Fatal(err)
	}
	seed("notes/a.md", "We leverage note two.\n")
	if _, err := g.Commit("work: note two", nil, []string{"notes/a.md"}); err != nil {
		t.Fatal(err)
	}
	if a := Push(x, schema(), "", verify); a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Cause, "error chk-011 in notes/a.md:1: ") ||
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
	a := Push(x, schema(), "", verify)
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
	if a := Push(x, schema(), "", verify); a.Kind != cli.Refusal || strings.Contains(a.Note.Cause, "uncommitted") {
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
	a := Push(x, schema(), "", verify)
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
	given(t, x, api.Finding{Rule: "chk-029", Path: "b.md", Severity: "error", Cause: "c", Remedy: "r"})
	if a := Push(x, schema(), "", verify); a.Kind != cli.Done {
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
		return Push(x, schema(), "", verify)
	}
	if a := next("work2", func() { tree.Delete("b.md") }); a.Kind != cli.Done {
		t.Fatalf("a finding on a deleted file blocked: %+v", a)
	}
	if o, _ := store.Open(x); len(o.Findings) != 0 {
		t.Fatalf("the finding of the deleted file is still open: %+v", o)
	}
	a := next("work3", func() { _ = tree.Seed("ch6/contracts.json", []byte(noUsers)) })
	if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "chk-029 in ch6/contracts.json") {
		t.Fatalf("got %+v", a)
	}
}

// Finding 11: the push to dev line counts what the checks found (a warning does not block, and is counted) and the
// tests of the selection; it is no fixed text.
func TestPushLineCounts(t *testing.T) {
	x, tree, g := world(t)
	_ = tree.Seed("se.yaml", []byte("rule.chk-029.level: \"warning\"\n"))
	_ = tree.Seed("ch6/contracts.json", []byte(noUsers))
	if _, err := g.CommitAll("a contract with no users, at warning level", false); err != nil {
		t.Fatal(err)
	}
	a := Push(x, schema(), "", verify)
	if a.Kind != cli.Done || !strings.Contains(a.Result, ": checks 0 error, 1 warning (chk-029 in ch6/contracts.json:1), no test ran, no error finding") {
		t.Fatalf("got %+v", a)
	}
}

// Finding 6 of the wave 2 review (C05, C18 error 2, CR-6 E1): an open critical finding blocks a push to dev wherever it
// sits, also on a machine-local file the push to dev does not change; SE is down (C25).
func TestCriticalFindingAnywhereBlocks(t *testing.T) {
	x, _, g := world(t)
	given(t, x, api.Finding{Rule: "chk-039", Path: ".se/op.log", Severity: "critical",
		Cause: "op-log not written since 2026-12-01T10:00:00Z", Remedy: "r"})
	before, _ := g.Log("main")
	if a := Push(x, schema(), "", verify); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "chk-039") {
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
	if a := Push(x, schema(), "", verify); a.Kind != cli.Done || !strings.HasPrefix(a.Result, "merged ") {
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
	if a := Push(x, schema(), "", verify); a.Kind != cli.Done || !strings.HasPrefix(a.Result, "pushed ") {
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
	if a := Push(x, schema(), "", verify); a.Kind != cli.Done || !strings.HasSuffix(a.Result, "; no remote, so nothing is pushed") {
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
	if a := Push(x, schema(), "", verify); a.Kind != cli.Done || !strings.HasPrefix(a.Result, "pushed "+main.ID[:6]+" to main") || b.Refs["main"] != main.ID {
		t.Errorf("%+v", a)
	}
}

// The remote refuses commits that stand in the dev branch from before: only a person may move that branch back, for the
// sentinel refuses it to an agent. With no new work the answer names no commit of the work branch.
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
	if a := Push(x, schema(), "", verify); strings.Contains(a.Note.Remedy, "git reset --soft") {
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
	a := Push(x, schema(), "", verify)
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

// PS2.4 (F44.c): a push refuses a derived page that a commit took with no rule, and one that Git lost passes.
// serves: F44.c
func TestPushDevRefusesADerivedPage(t *testing.T) {
	x, tree, g := world(t)
	_ = tree.Seed("docs/a.html", derived.Stamp("a.html", "docs/a.md", "note@1", []byte("<html></html>")))
	if _, err := g.CommitAll("work: a page", false); err != nil {
		t.Fatal(err)
	}
	a := Push(x, schema(), "", verify)
	if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "1 derived file in the commit: docs/a.html (from docs/a.md)") {
		t.Fatalf("got %+v", a)
	}
	_ = tree.Remove("docs/a.html", "")
	if _, err := g.CommitAll("work: no page", false); err != nil {
		t.Fatal(err)
	}
	if a := Push(x, schema(), "", verify); a.Kind != cli.Done {
		t.Fatalf("without the page: %+v", a)
	}
}

// A push to dev with a hub that knows no findings, such as one that stood idle, checks the whole tree itself.
func TestPushChecksTheTreeWhenNothingIsKnown(t *testing.T) {
	x, _, _ := world(t)
	x.Hub = testHub(t) // the hub started again: it lost the findings
	if a := Push(x, schema(), "", verify); a.Kind != cli.Done {
		t.Errorf("%+v; want the push", a)
	}
	if o, err := store.Open(x); err != nil || !o.Known {
		t.Errorf("after the push: %+v %v; want the open findings known", o, err)
	}
}

// DEC-U60: a push to dev that would add an archive or a file over 1 MB is refused, and main stays. A project that lowered the rule
// pushes it.
func TestPushDevRefusesABigFile(t *testing.T) {
	for settings, stops := range map[string]bool{"": true, "rule.prc-024.level: {value: warning, why: a test}\n": false} {
		x, tree, g := world(t)
		_ = tree.Seed("run.zip", []byte("PK"))
		_ = tree.Seed("big.txt", []byte(strings.Repeat("a", 1<<20+1)))
		if settings != "" {
			_ = tree.Seed("se.yaml", []byte(settings))
		}
		if _, err := g.CommitAll("work: files", false); err != nil {
			t.Fatal(err)
		}
		before, _ := g.Tip("main")
		a := Push(x, schema(), "", verify)
		after, _ := g.Tip("main")
		said := strings.Contains(a.Note.Cause, "big.txt (1 MB); run.zip (1 KB, an archive)")
		if said != stops || stops && (a.Kind != cli.Refusal || after != before) {
			t.Errorf("with %q: %+v; want it stopped: %v", settings, a, stops)
		}
	}
}

// Every open error stops a push, and the answer names all of them at once, each with its own remedy: a handover, a
// use case whose requirement was not looked at, and a contract with no user.
func TestPushTellsEveryErrorAtOnce(t *testing.T) {
	x, tree, g := world(t)
	_ = tree.Seed("docs/use-cases.md", []byte("- UC1: a day costs at most 15 euros\n"))
	_ = tree.Seed("docs/requirements.md", []byte("- R1: the fee stops at 15 euros (serves UC1)\n"))
	if _, err := g.CommitAll("a use case", false); err != nil {
		t.Fatal(err)
	}
	if head, err := g.Tip("HEAD"); err != nil || g.FastForward("main", head) != nil { // pushed before: what is new in the same work opens nothing
		t.Fatal(err)
	}
	_ = tree.Seed("docs/use-cases.md", []byte("- UC1: a day costs at most 20 euros\n"))
	_ = tree.Seed("docs/handover.md", []byte("Next: b.\n"))
	_ = tree.Seed("ch6/contracts.json", []byte(noUsers))
	if _, err := g.CommitAll("work: three errors", false); err != nil {
		t.Fatal(err)
	}
	a := Push(x, schema(), "", verify)
	var out strings.Builder
	if code := a.Write("se push", &out, &out); code != 2 {
		t.Errorf("exit %d", code)
	}
	want := []string{"se: refused: chk-048: 3 errors stop the push; remedy: fix each one below, commit, then se push",
		"  1. the commit adds a handover (docs/handover.md)",
		"  2. error chk-027 in docs/requirements.md:1: look again at R1: it serves UC1, whose text changed from",
		"  3. error chk-029 in ch6/contracts.json:1: "}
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

// fullDisk is a disk that takes no result of the test command of the project.
type fullDisk struct{ sio.Files }

func (d fullDisk) Write(p string, b []byte, by string) error {
	if strings.HasPrefix(p, ".se/results/command.") {
		return errors.New("no space left")
	}
	return d.Files.Write(p, b, by)
}

// Where the tests of the merged tree gave no answer, a push that an open error stops says that too.
func TestPushTellsThatTheTestsGaveNoAnswer(t *testing.T) {
	x, tree, g := world(t)
	_ = tree.Seed("docs/handover.md", []byte("Next: b.\n"))
	_ = tree.Seed("se.yaml", []byte("components: {se: {config: {sentinel: {tests.command: make check}}}}\n"))
	if _, err := g.CommitAll("a handover", false); err != nil {
		t.Fatal(err)
	}
	p := programs.NewFake()
	p.TeachProgram("sh", func([]string, string) sio.Result { return sio.Result{} })
	x.Programs, x.Files = p, fullDisk{x.Files}
	a := Push(x, schema(), "", verify)
	if a.Kind != cli.Refusal || len(a.Each) != 2 || !strings.Contains(a.Each[0].Cause, "handover") || a.Each[1].Cause != "cannot keep the result of the project's tests (no space left)" || a.Each[1].Remedy == "" {
		t.Errorf("%+v; want the handover, and that the tests gave no answer", a)
	}
}

// A fault that stood on the dev branch before the work is a warning in a push that changes its file, and a new one beside it
// stops the push: with a remote, with none, and in the first push to a remote that holds nothing.
func TestPushSparesOldPlaces(t *testing.T) {
	for name, remote := range map[string]func(g *vcs.Fake){
		"a remote":        func(g *vcs.Fake) { far(t, g) },
		"no remote":       func(*vcs.Fake) {},
		"an empty remote": func(g *vcs.Fake) { g.InitBare("/far.git"); _ = g.AddRemote("origin", "/far.git") },
	} {
		x, tree, g := world(t)
		put := func(contracts string) {
			_ = tree.Seed("ch6/contracts.json", []byte(`{"contracts": {`+contracts+"}}\n"))
			if _, err := g.Commit("contracts", nil, []string{"ch6/contracts.json"}); err != nil {
				t.Fatal(err)
			}
		}
		const old, good, bad = `"C1": {"users": []}`, `, "C2": {"users": ["A"]}`, `, "C3": {"users": []}`
		_ = g.Checkout("main")
		put(old)
		remote(g)
		if err := g.CheckoutNew("more"); err != nil {
			t.Fatal(err)
		}
		put(old + good + bad)
		if a := Push(x, schema(), "", verify); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "C3 has no users") {
			t.Errorf("%s, a new fault: %+v", name, a)
		}
		put(old + good)
		if a := Push(x, schema(), "", verify); a.Kind != cli.Done || !strings.Contains(a.Result, "1 warning (chk-029") {
			t.Errorf("%s, the old fault: %+v", name, a)
		}
	}
}

// changes counts the comparisons of the files with each commit: each starts programs.
type changes struct {
	*vcs.Fake
	n map[string]int
}

func (c *changes) Changed(base string) ([]string, error) {
	c.n[base]++
	return c.Fake.Changed(base)
}

// The push compares its merge with the dev branch once, also when the checks look at what the change of a text opens.
func TestPushComparesTheMergeOnce(t *testing.T) {
	x, tree, g := world(t)
	_ = tree.Seed("docs/requirements.md", []byte("- R1: a day costs at most 15 euros\n"))
	if _, err := g.Commit("work: a requirement", nil, []string{"docs/requirements.md"}); err != nil {
		t.Fatal(err)
	}
	at, err := g.Head("main")
	if err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed(".se/results/looks-from.txt", []byte(at.ID+"\n")) // SE knows the project from its first commit on
	c := &changes{g, map[string]int{}}
	x.VCS = c
	if a := Push(x, schema(), "", verify); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	// Two commits are compared by their IDs, which Git answers once (vcs.Real): the working tree is not compared again.
	if between := slices.ContainsFunc(slices.Collect(maps.Keys(c.n)), func(k string) bool { return strings.HasPrefix(k, at.ID+"..") }); c.n[at.ID] != 0 || !between {
		t.Errorf("the working tree is compared %d times with the dev branch; want none, and the merge: %v", c.n[at.ID], c.n)
	}
}

// F54.d (WQ4.4): se push refuses work with a private term when the remote is at a public host, and the remote is
// unchanged. A host that the person's list calls not public takes it.
func TestSeededWorkRefusedByPush(t *testing.T) {
	for _, c := range []struct {
		list string
		want cli.Kind
	}{{"Jane Roe\n", cli.Refusal}, {"Jane Roe\nhost:github\\.com\n", cli.Done}, {"Jane (Roe\n", cli.Refusal}} {
		x, tree, g := world(t)
		x.Home = "" // the list is then beside the settings of the project
		_ = tree.Seed(".se/private.local", []byte(c.list))
		const far = "https://github.com/o/r.git"
		bare := g.InitBare(far)
		if err := g.AddRemote("origin", far); err != nil {
			t.Fatal(err)
		}
		if err := g.Push("origin", "main"); err != nil {
			t.Fatal(err)
		}
		before := bare.Refs["main"]
		_ = tree.Seed("notes/b.md", []byte("Ask Jane Roe.\n"))
		if _, err := g.Commit("work: ask", nil, []string{"notes/b.md"}); err != nil {
			t.Fatal(err)
		}
		a := Push(x, schema(), "", verify)
		if a.Kind != c.want || (bare.Refs["main"] == before) != (c.want == cli.Refusal) {
			t.Errorf("list %q: %+v, moved %v", c.list, a, bare.Refs["main"] != before)
		}
		if strings.Contains(a.Note.Cause, "Roe") || c.want == cli.Refusal && !strings.Contains(a.Note.Remedy, "se push") {
			t.Errorf("the refusal: %+v", a.Note)
		}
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
		"se.yaml": "components: {se: {config: {process: {process.size: full}, checks: {tests.command: make test}}}}\n", "go.mod": "module m\n\ngo 1.24\n",
		"src/report/p.go": "package report\n", "src/billing/b.go": "package billing\n", "src/util/x.rb": "x = 1\n",
		"tests/one_test.go":          "package tests\n",
		"ch5/element-structure/e.md": "- E2: It prints. Files: src/report. Uses: nothing.\n- E5: It bills. Files: src/billing. Uses: E2.\n",
	})
	green := func(kind string) []string {
		t.Helper()
		var out strings.Builder
		if a := Push(x, schema(), "", verify); a.Write("se push", &out, &out) != map[string]int{"done": 0, "refused": 2}[kind] {
			t.Errorf("want the push %s; got\n%s", kind, out.String())
		}
		var got []string
		for _, l := range strings.Split(out.String(), "\n") {
			if _, cause, ok := strings.Cut(l, "error chk-107 in "); ok {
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

// F11, Q9: a rule that the person switched off for the chat stops no push of that chat. The answer names the finding as off, with who
// and why; a release would still see it. In another chat the same finding stops the push.
func TestAChatThatSwitchedARuleOffPushes(t *testing.T) {
	x, tree, g := world(t)
	_ = tree.Seed("se.yaml", []byte("rule.chk-030.level: \"error\"\n"))
	_ = tree.Seed("notes/a.md", []byte("See [the plan](plan.md).\n"))
	if _, err := g.Commit("work: a link", sio.Trailers{{Key: "SE-Setting", Value: "rule.chk-030.level=error"}}, []string{"se.yaml", "notes/a.md"}); err != nil {
		t.Fatal(err)
	}
	if a := Push(x, schema(), "", verify); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "chk-030") {
		t.Fatalf("another chat: %+v", a)
	}
	_ = g.Checkout("work")
	x.Env = map[string]string{"SE_CHAT": "s-9"}
	_ = tree.Seed(settings.ChatFile(x.Harness.Caller(x.Env).Chat), []byte("rule.chk-030.level: {value: \"off\", why: \"the plan comes later\", by: \"person\"}\n"))
	if a := checks.Findings(x, nil); strings.Contains(a.Result, "chk-030 error") || !strings.Contains(a.Result, "off: chk-030 in notes/a.md:1 (rule.chk-030.level off for the chat, by the person: the plan comes later)") {
		t.Errorf("se findings: %q", a.Result)
	}
	a := Push(x, schema(), "", verify)
	if a.Kind != cli.Done || !strings.Contains(fmt.Sprint(a.Warnings), "this push counted settings of the chat: rule.chk-030.level = off (person: the plan comes later)") {
		t.Errorf("the chat of the person: %+v", a)
	}
}
