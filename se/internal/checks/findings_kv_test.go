package checks

import (
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"se/internal/checks/finds"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/testkit/hubkit"
	"se/internal/testkit/itemindex"
)

// The suite of CK1.5: the open findings live in the hub value findings/sentinel, not in a file. It runs on the
// hub's daemon in this process, with a fake clock.

// kvHub gives a hub that opens a new bus on the same machine after each Close, as each se command does: a
// value outlives the bus that wrote it while the hub runs.
func kvHub(t *testing.T) sio.Hub {
	t.Helper()
	c := clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))
	m := hubkit.Machine(t, c)
	h := hub.NewLazy(func() (*hub.Bus, error) { return hubkit.Open(t, m, c) })
	t.Cleanup(h.Close)
	machines.Store(h, func() sio.Hub { // a bus of the daemon's own, which stays open for the test
		b, err := m.Own(c, "test", hubkit.Contracts(t), hub.Options{})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(b.Close)
		return b
	})
	return h
}

// machines gives, for each hub of kvHub, the daemon's bus on its machine.
var machines sync.Map

// withIndex gives x with a hub on which the item index of its project answers, as the daemon runs it.
func withIndex(t *testing.T, x sio.IO) sio.IO {
	t.Helper()
	if x.Hub == nil {
		x.Hub = kvHub(t)
	}
	itemindex.Serve(t, daemonOf(x.Hub), x.Files, x.VCS)
	return x
}

// daemonOf gives a bus of the daemon on the machine of the hub h of kvHub.
func daemonOf(h sio.Hub) sio.Hub {
	own, _ := machines.Load(h)
	return own.(func() sio.Hub)()
}

// kvIO gives an SE project in memory on the hub h.
func kvIO(t *testing.T, h sio.Hub) (sio.IO, *files.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	return sio.IO{Files: tree, VCS: repo(tree), Harness: harness.NewFake(nil), Env: map[string]string{}, Hub: h}, tree
}

func opLog(cause string) finds.Finding {
	return finds.Finding{Rule: "chk-039", Path: ".se/op.log", Severity: "critical", Cause: cause, Remedy: "r"}
}

// F-T1 (card): a finding outlives its writer.
func TestFindingOutlivesItsWriter(t *testing.T) {
	h := kvHub(t)
	x, _ := kvIO(t, h)
	if err := finds.Apply(x, []finds.Finding{opLog("no op log")}); err != nil {
		t.Fatal(err)
	}
	h.Close()          // the writer's bus ends; the next read opens a new one
	y, _ := kvIO(t, h) // another project tree: the hub holds the finding, no file
	o, err := finds.Open(y)
	if err != nil || len(o.Findings) != 1 || o.Findings[0].Cause != "no op log" {
		t.Fatalf("after the writer closed: %+v %v", o, err)
	}
}

// F-T2 (card): a watcher sees each write that changes the counts once, and gets the counts, not the findings.
func TestWatcherGetsTheCounts(t *testing.T) {
	c := clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))
	b, err := hub.Open(hubkit.Machine(t, c), c, "test", hubkit.Contracts(t), hub.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	x, _ := kvIO(t, hub.Kept(b))
	p, err := b.Port("pages")
	if err != nil {
		t.Fatal(err)
	}
	var got []int
	stop, err := p.Watch(finds.FaultsName, func(v sio.Value) {
		if len(v.Messages) > 0 {
			t.Errorf("the watcher got %d findings; want the counts only", len(v.Messages))
		}
		got = append(got, v.Counts["critical"])
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	for _, c := range []struct {
		what string
		do   func() error
		want []int
	}{
		{"a new finding", func() error { return finds.Apply(x, []finds.Finding{opLog("no op log")}) }, []int{1}},
		{"the same finding again", func() error { return finds.Apply(x, []finds.Finding{opLog("no op log")}) }, []int{1}},
		{"the finding closed", func() error { return finds.Resolve(x, "chk-039", ".se/op.log") }, []int{1, 0}},
	} {
		if err := errors.Join(c.do(), b.Settle()); err != nil || !slices.Equal(got, c.want) {
			t.Fatalf("%s: the watcher got %v, %v; want %v", c.what, got, err, c.want)
		}
	}
}

// F-T3: before any write the value is unknown: Open says so, and se findings shows "?", never "0 open".
func TestUnknownFindingsReadAsQuestionMark(t *testing.T) {
	x, _ := kvIO(t, kvHub(t))
	o, err := finds.Open(x)
	if err != nil || o.Known || len(o.Findings) != 0 {
		t.Fatalf("before a write: %+v %v; want unknown", o, err)
	}
	if a := Findings(x, []string{"--open"}); !strings.HasPrefix(a.Result, "? open") {
		t.Fatalf("se findings: %q; want ? open", a.Result)
	}
	one := finds.Finding{Rule: "chk-030", Path: "docs/a.md", Severity: "warning", Cause: "c", Remedy: "r"}
	if err := finds.Apply(x, []finds.Finding{one}); err != nil { // one file was checked: it says nothing about the others
		t.Fatal(err)
	}
	if o, err := finds.Open(x); err != nil || o.Known || len(o.Findings) != 1 {
		t.Fatalf("after a check of one file: %+v %v; want its finding, and the rest unknown", o, err)
	}
	if err := finds.Resolve(x, one.Rule, one.Path); err != nil {
		t.Fatal(err)
	}
	if _, err := Whole(x, "", nil); err != nil { // a tree with no finding: only now 0 is known
		t.Fatal(err)
	}
	if o, err := finds.Open(x); err != nil || !o.Known || len(o.Findings) != 0 {
		t.Fatalf("after a check of the whole tree: %+v %v; want a known empty set", o, err)
	}
}

// One checked file is not the tree: its finding is kept, and the rest stays unknown until a check of the whole tree.
func TestOneCheckedFileIsNotTheTree(t *testing.T) {
	x, tree := kvIO(t, kvHub(t))
	_ = tree.Seed("docs/a.md", []byte("We leverage it.\n"))
	check := func() {
		t.Helper()
		if _, err := Paths(x, "", []string{"docs/a.md"}); err != nil {
			t.Fatal(err)
		}
	}
	check()
	if o, err := finds.Open(x); err != nil || o.Known || len(o.Findings) != 1 {
		t.Fatalf("after a check of one file: %+v %v; want its finding, and the rest unknown", o, err)
	}
	if a := Findings(x, []string{"--open"}); !strings.HasPrefix(a.Result, "? open") || !strings.Contains(a.Result, "docs/a.md") {
		t.Errorf("se findings: %q; want ? open, with the finding", a.Result)
	}
	if _, err := Whole(x, "", []string{"docs/a.md"}); err != nil {
		t.Fatal(err)
	}
	if o, err := finds.Open(x); err != nil || !o.Known || len(o.Findings) != 1 {
		t.Fatalf("after a check of the whole tree: %+v %v; want the finding, known", o, err)
	}
	_ = tree.Seed("docs/a.md", []byte("They leverage it.\n"))
	check()
	if o, err := finds.Open(x); err != nil || !o.Known || len(o.Findings) != 1 {
		t.Errorf("one file checked after the whole tree: %+v %v; want its finding, still known", o, err)
	}

	x, tree = kvIO(t, kvHub(t))
	_ = tree.Seed("docs/a.md", []byte("We leverage it.\n"))
	check()
	_ = tree.Seed("docs/a.md", []byte("We use it.\n"))
	check()
	if a := Findings(x, []string{"--open"}); !strings.HasPrefix(a.Result, "? open") {
		t.Errorf("one file checked and fixed: %q; want ? open", a.Result)
	}
}

// The hub started again and knows no finding: a push checks the whole tree itself, and it passes only on what that check
// says. When the tree cannot be checked, no push passes.
func TestPushChecksTheTreeWhenNothingIsKnown(t *testing.T) {
	x, tree := kvIO(t, kvHub(t))
	_ = tree.Seed("docs/a.md", []byte("We leverage it.\n"))
	_ = tree.Seed("docs/b.md", []byte("They leverage it.\n"))
	r, err := Blocking(x, []string{"docs/a.md"})
	if err != nil || len(r.Found) != 1 || r.Found[0].Path != "docs/a.md" {
		t.Errorf("%+v %v; want the finding of the changed file", r, err)
	}
	if o, err := finds.Open(x); err != nil || !o.Known || len(o.Findings) != 2 {
		t.Errorf("after the push: %+v %v; want the findings of the whole tree, known", o, err)
	}

	x, tree = kvIO(t, kvHub(t))
	x.VCS = vcs.NewFake(tree) // no repository: the files of the tree cannot be listed
	if _, err := Blocking(x, []string{"docs/a.md"}); err == nil {
		t.Error("a push passes, and no check of the whole tree ran")
	}
}

// F-T4: Blocking reads the value: a critical finding on another file blocks a push.
func TestBlockingReadsTheValue(t *testing.T) {
	x, tree := kvIO(t, kvHub(t))
	_ = tree.Seed("docs/a.md", []byte("---\nformat: x/1\n---\n# A\n"))
	if err := finds.Apply(x, []finds.Finding{opLog("no op log")}); err != nil {
		t.Fatal(err)
	}
	r, err := Blocking(x, []string{"docs/a.md"})
	if err != nil || len(r.Blocking) != 1 || r.Blocking[0].Rule != "chk-039" {
		t.Fatalf("%+v %v; want the critical finding of chk-039", r, err)
	}
}

// A push stops for an error and for a critical finding of a file that it holds; a warning and an information never stop it.
// The level that a person set decides, and a rule that is off gives no finding (F26.a).
func TestTheLevelDecidesWhatStopsAPush(t *testing.T) {
	for level, want := range map[string]struct{ found, stops int }{
		"critical": {1, 1}, "error": {1, 1}, "warning": {1, 0}, "info": {1, 0}, "off": {0, 0},
	} {
		x, tree := kvIO(t, kvHub(t))
		_ = tree.Seed("se.yaml", []byte("rule.chk-011.level: \""+level+"\"\n"))
		_ = tree.Seed("docs/a.md", []byte("We leverage it.\n"))
		r, err := Blocking(x, []string{"docs/a.md"})
		if err != nil || len(r.Found) != want.found || len(r.Blocking) != want.stops {
			t.Errorf("%s: %d found, %d stop the push (%v); want %+v", level, len(r.Found), len(r.Blocking), err, want)
		}
	}
}

// F-T5: no findings file is written.
func TestNoFindingsFile(t *testing.T) {
	x, tree := kvIO(t, kvHub(t))
	if err := finds.ReportFinding(x, opLog("no op log")); err != nil {
		t.Fatal(err)
	}
	if _, err := tree.Read(".se/findings.json"); err == nil {
		t.Fatal(".se/findings.json is written")
	}
}

// openOf gives the open findings of x; none when they cannot be read.
func openOf(x sio.IO) []finds.Finding {
	o, _ := finds.Open(x)
	return o.Findings
}

// In a folder with no Git repository the rules of one file still check, and the answer names the rules that need the
// tree. An item that the tree would hold is not said to be missing.
func TestNoRepositoryIsSaid(t *testing.T) {
	x, tree := kvIO(t, kvHub(t))
	x.VCS = vcs.NewFake(tree)
	_ = tree.Seed("n.md", []byte("---\nid: X-1\ntraces: [Y-1]\n---\n# A\n\nSee [x](nope.md).\n"))
	res, err := Paths(x, "", []string{"n.md"})
	if err != nil || len(res.Found) != 1 || res.Found[0].Rule != "chk-030" {
		t.Fatalf("%+v %v; want the finding of the broken link", res.Found, err)
	}
	if len(res.Missed) != 1 || res.Missed[0].Error() != "not checked: the item index of an SE project is missing" ||
		res.Missed[0].Remedy != "se new <name> starts an SE project" {
		t.Errorf("missed: %+v; want the item index, and a remedy that helps", res.Missed)
	}
}
