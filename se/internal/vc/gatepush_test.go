package vc

import (
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

const remoteURL = "/remotes/project.git"

// machine is a fake repository on the work branch wp-3 with the remote origin, which holds main.
func machine(t *testing.T) (*vcs.Fake, *files.Fake) {
	t.Helper()
	f, tree := repo(t)
	f.InitBare(remoteURL)
	if err := f.AddRemote("origin", remoteURL); err != nil {
		t.Fatal(err)
	}
	if err := f.Push("origin", "main"); err != nil {
		t.Fatal(err)
	}
	return f, tree
}

// other is a second machine: a clone of a's remote, on the work branch of the remote.
func other(t *testing.T, a *vcs.Fake) (*vcs.Fake, *files.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	b, err := a.Clone(remoteURL, tree)
	if err != nil {
		t.Fatal(err)
	}
	return b, tree
}

// step commits the step's output as the step target does: one file, the step's trailers.
func step(t *testing.T, f *vcs.Fake, tree *files.Fake, id string) string {
	t.Helper()
	p := "docs/" + id + ".md"
	seed(t, tree, p, id+"\n")
	r, err := Commit(f, Checkpoint{Step: id, Title: "step " + id, Owns: []string{p}, Version: "0.9.0"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return r.ID
}

func far(t *testing.T, f *vcs.Fake, branch string) string {
	t.Helper()
	return f.Bare(remoteURL).Refs[branch]
}

func wantFinding(t *testing.T, p Pushed, rule, gate string) {
	t.Helper()
	fd := p.Finding
	if fd == nil {
		t.Fatalf("want a finding %s, got none: %+v", rule, p)
	}
	if fd.Rule != rule || fd.ID != "vc/gate-not-pushed:"+gate || fd.Step != gate || fd.Severity != "warning" ||
		fd.Cause == "" || fd.Expectation == "" || fd.Remedy == "" {
		t.Fatalf("want a warning %s for %s with cause, expectation and remedy, got %+v", rule, gate, *fd)
	}
	if p.ID != "" {
		t.Fatalf("a finding, yet pushed %s", p.ID)
	}
}

// P-1 (card, F4.b): a new machine gets the state of the last gate, and no later step.
func TestNewMachineGetsLastGate(t *testing.T) {
	a, tree := machine(t)
	step(t, a, tree, "S1")
	g1 := step(t, a, tree, "G1")
	p := PushGate(a, "G1")
	if p.Finding != nil || p.ID != g1 || p.Remote != "origin" || p.Branch != "wp-3" {
		t.Fatalf("gate push: %+v", p)
	}
	step(t, a, tree, "S2")
	b, _ := other(t, a)
	log, err := b.Log("refs/remotes/origin/wp-3")
	if err != nil {
		t.Fatalf("the new machine has no wp-3: %v", err)
	}
	cp, ok := Read(log[0])
	if !ok || cp.Step != "G1" {
		t.Fatalf("the new machine's last checkpoint: %+v %v, want G1", cp, ok)
	}
	for _, c := range log {
		if cp, _ := Read(c); cp.Step == "S2" {
			t.Fatal("S2 is no gate, yet it reached the new machine")
		}
	}
}

// P-2 (F4.b): a session killed after a step loses nothing on this machine; the step is not pushed (DEC-U82).
func TestKilledSessionLosesNothing(t *testing.T) {
	a, tree := machine(t)
	step(t, a, tree, "G1")
	PushGate(a, "G1")
	before := far(t, a, "wp-3")
	s2 := step(t, a, tree, "S2")
	var again sio.VersionControl = a // the session stops; a new one opens the same repository
	log, err := again.Log("HEAD")
	if err != nil || log[0].ID != s2 {
		t.Fatalf("after the stop: %v %v", log, err)
	}
	if far(t, a, "wp-3") != before {
		t.Fatal("a step pushed")
	}
}

// P-3: the second gate push takes the first push's id as its lease.
func TestLeaseFromTrackingRef(t *testing.T) {
	a, tree := machine(t)
	step(t, a, tree, "G1")
	if p := PushGate(a, "G1"); p.Finding != nil {
		t.Fatalf("first: %+v", *p.Finding)
	}
	g2 := step(t, a, tree, "G2")
	if p := PushGate(a, "G2"); p.Finding != nil || p.ID != g2 || far(t, a, "wp-3") != g2 {
		t.Fatalf("second: %+v", p)
	}
}

// P-4: another machine pushed the branch: a finding; its commit stays on the remote, ours stays here.
func TestRemoteMovedIsAFinding(t *testing.T) {
	a, tree := machine(t)
	step(t, a, tree, "G1")
	PushGate(a, "G1")
	b, btree := other(t, a)
	if err := b.CheckoutNew("wp-3"); err != nil { // b takes the work branch from the remote's copy
		t.Fatal(err)
	}
	if _, _, err := b.Merge("origin/wp-3", "take", nil); err != nil && !strings.Contains(err.Error(), "up to date") {
		t.Fatal(err)
	}
	step(t, b, btree, "G9")
	if p := PushGate(b, "G9"); p.Finding != nil {
		t.Fatalf("b: %+v", *p.Finding)
	}
	theirs := far(t, a, "wp-3")
	g2 := step(t, a, tree, "G2")
	p := PushGate(a, "G2")
	wantFinding(t, p, RuleNotMerged, "G2")
	if far(t, a, "wp-3") != theirs {
		t.Fatal("the other machine's commit is gone from the remote")
	}
	if log, _ := a.Log("HEAD"); log[0].ID != g2 {
		t.Fatal("the local gate commit is gone")
	}
}

// P-5: no tracking ref, and the remote's branch is in ours: the second try pushes.
func TestStaleTrackingRefRetries(t *testing.T) {
	a, tree := machine(t)
	step(t, a, tree, "S1")
	if err := a.Push("origin", "wp-3"); err != nil { // pushed by another tool: the fake moves origin/wp-3
		t.Fatal(err)
	}
	a.DropRef("origin/wp-3")
	g1 := step(t, a, tree, "G1")
	if p := PushGate(a, "G1"); p.Finding != nil || far(t, a, "wp-3") != g1 {
		t.Fatalf("retry: %+v", p)
	}
}

// P-6: no remote: a finding, and the commit stays.
func TestNoRemoteIsAFinding(t *testing.T) {
	a, tree := repo(t)
	g1 := step(t, a, tree, "G1")
	wantFinding(t, PushGate(a, "G1"), RuleNoRemote, "G1")
	if log, _ := a.Log("HEAD"); log[0].ID != g1 {
		t.Fatal("the gate commit is gone")
	}
}

// P-7: the remote refuses: the finding carries its reason.
func TestHookRefusalIsAFinding(t *testing.T) {
	a, tree := machine(t)
	a.Bare(remoteURL).Refuse("no pushes today")
	step(t, a, tree, "G1")
	p := PushGate(a, "G1")
	wantFinding(t, p, RuleRefused, "G1")
	if !strings.Contains(p.Finding.Cause, "no pushes today") {
		t.Fatalf("the remote's reason is missing: %q", p.Finding.Cause)
	}
}

// P-8: the finding is derived: it holds while the remote lacks the gate, and goes after a later push.
func TestFindingIsDerived(t *testing.T) {
	a, tree := machine(t)
	bare := a.Bare(remoteURL)
	bare.Refuse("down")
	g1 := step(t, a, tree, "G1")
	PushGate(a, "G1")
	fd := GateFinding(a, "G1", g1)
	if fd == nil || fd.ID != "vc/gate-not-pushed:G1" || fd.Rule != RuleMissing || fd.Remedy == "" {
		t.Fatalf("while the remote lacks G1: %+v", fd)
	}
	bare.Accept() // the remote takes pushes again
	step(t, a, tree, "G2")
	if p := PushGate(a, "G2"); p.Finding != nil {
		t.Fatalf("G2: %+v", *p.Finding)
	}
	if fd := GateFinding(a, "G1", g1); fd != nil {
		t.Fatalf("after a later push: %+v", *fd)
	}
}

// The line that repairs a push holds the branch as one word: a branch that came with a fetch can have a name that a shell runs.
func TestTheRemedyOfAPushQuotesTheBranch(t *testing.T) {
	a, _ := machine(t)
	const name = "a;touch${IFS}pwned"
	if err := a.CheckoutNew(name); err != nil {
		t.Fatal(err)
	}
	fd := GateFinding(a, "G1", "HEAD")
	if fd == nil || !strings.Contains(fd.Remedy, "git push origin '"+name+"'") || !strings.Contains(fd.Remedy, "fetch and merge origin/") {
		t.Errorf("%+v", fd)
	}
}
