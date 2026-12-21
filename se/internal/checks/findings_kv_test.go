package checks

import (
	"se/internal/resolve"
	"se/internal/testkit/fakehub"
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
)

// The suite of CK1.5: the open findings live in the hub value findings/checks, not in a file. It runs on the fake
// machine of the hub, in memory, with a fake clock.

// kvHub gives a hub that opens a new bus on the same fake machine after each Close, as each se command does: a
// value outlives the bus that wrote it while the hub runs.
func kvHub(t *testing.T) sio.Hub {
	t.Helper()
	c := clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))
	m := hub.NewFake(c)
	h := hub.NewLazy(func() (*hub.Bus, error) { return hub.Open(m, c, "test", fakehub.Contracts(t), hub.Options{}) })
	t.Cleanup(h.Close)
	return h
}

// kvIO gives an SE project in memory on the hub h.
func kvIO(t *testing.T, h sio.Hub) (sio.IO, *files.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	return sio.IO{Files: tree, VCS: repo(tree), Harness: harness.NewFake(nil), Env: map[string]string{}, Hub: h}, tree
}

func opLog(cause string) Finding {
	return Finding{Rule: "se-003", Path: ".se/op.log", Severity: "critical", Cause: cause, Remedy: "r"}
}

// F-T1 (card): a finding outlives its writer.
func TestFindingOutlivesItsWriter(t *testing.T) {
	h := kvHub(t)
	x, _ := kvIO(t, h)
	if err := Apply(x, []Finding{opLog("no op log")}); err != nil {
		t.Fatal(err)
	}
	h.Close()          // the writer's bus ends; the next read opens a new one
	y, _ := kvIO(t, h) // another project tree: the hub holds the finding, no file
	o, err := Open(y)
	if err != nil || !o.Known || len(o.Findings) != 1 || o.Findings[0].Cause != "no op log" {
		t.Fatalf("after the writer closed: %+v %v", o, err)
	}
}

// F-T2 (card): a watcher sees each new, changed or closed finding once.
func TestWatcherSeesItOnce(t *testing.T) {
	h := kvHub(t)
	x, _ := kvIO(t, h)
	p, err := h.Port("pages")
	if err != nil {
		t.Fatal(err)
	}
	var got []Change
	stop, err := Watch(p, FaultsName, func(c Change) { got = append(got, c) })
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	if err := Apply(x, []Finding{opLog("no op log")}); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Closed || got[0].ID != "se-003@.se/op.log" || got[0].Finding.Cause != "no op log" {
		t.Fatalf("a new finding: %+v; want one change", got)
	}
	if err := Apply(x, []Finding{opLog("no op log")}); err != nil { // the same finding: no write, no change
		t.Fatal(err)
	}
	cp, _ := x.Hub.Port(Instance)
	o, _ := Open(x)
	sh, _ := ShapeAll(o.Findings)
	if err := Publish(cp, FaultsName, sh); err != nil { // the same set written again
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("the same set again: %+v; want no new change", got)
	}
	if err := Resolve(x, "se-003", ".se/op.log"); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || !got[1].Closed || got[1].ID != "se-003@.se/op.log" {
		t.Fatalf("a resolve: %+v; want one closed change", got)
	}
}

// F-T3: before any write the value is unknown: Open says so, and se findings shows "?", never "0 open".
func TestUnknownFindingsReadAsQuestionMark(t *testing.T) {
	x, _ := kvIO(t, kvHub(t))
	o, err := Open(x)
	if err != nil || o.Known || len(o.Findings) != 0 {
		t.Fatalf("before a write: %+v %v; want unknown", o, err)
	}
	if a := Findings(x, []string{"--open"}); !strings.HasPrefix(a.Result, "? open") {
		t.Fatalf("se findings: %q; want ? open", a.Result)
	}
	if _, err := Whole(x, "", nil); err != nil { // a tree with no finding: only now 0 is known
		t.Fatal(err)
	}
	if o, err := Open(x); err != nil || !o.Known || len(o.Findings) != 0 {
		t.Fatalf("after a check of the whole tree: %+v %v; want a known empty set", o, err)
	}
}

// F-T4: Blocking reads the value: a critical finding on another file blocks a push.
func TestBlockingReadsTheValue(t *testing.T) {
	x, tree := kvIO(t, kvHub(t))
	_ = tree.Seed("docs/a.md", []byte("---\nformat: x/1\n---\n# A\n"))
	if err := Apply(x, []Finding{opLog("no op log")}); err != nil {
		t.Fatal(err)
	}
	if _, err := Blocking(x, []string{"docs/a.md"}); err == nil || err.Error() != "not checked: findings/checks is missing" {
		t.Fatalf("with only a fault of SE known: %v; want a refusal, for no check of the tree ran", err)
	}
	if _, err := Whole(x, "", nil); err != nil {
		t.Fatal(err)
	}
	r, err := Blocking(x, []string{"docs/a.md"})
	if err != nil || len(r.Blocking) != 1 || r.Blocking[0].Rule != "se-003" {
		t.Fatalf("%+v %v; want the critical finding of se-003", r, err)
	}
}

// F-T5: no findings file is written.
func TestNoFindingsFile(t *testing.T) {
	x, tree := kvIO(t, kvHub(t))
	if err := ReportFinding(x, opLog("no op log")); err != nil {
		t.Fatal(err)
	}
	if _, err := tree.Read(".se/findings.json"); err == nil {
		t.Fatal(".se/findings.json is written")
	}
}

// openOf gives the open findings of x; none when they cannot be read.
func openOf(x sio.IO) []Finding {
	o, _ := Open(x)
	return o.Findings
}
