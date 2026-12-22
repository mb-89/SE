package release

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/resolve"
	"se/internal/testkit/fakehub"
)

// The element tests of CK5.1 (ch7/i2/packages/CK5.1.md, M-1 to M-7). Each runs in memory: the Git fake, the
// programs fake and the fake hub as the instance checks. No test pushes or starts a process.

// repo gives a fake repository on main with one committed file, and its files.
func repo(t *testing.T) (*vcs.Fake, *files.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	if err := tree.Seed("app.go", []byte("package app\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	return g, tree
}

// commit commits the file with the text on the branch checked out.
func commit(t *testing.T, g *vcs.Fake, tree *files.Fake, path, text string) string {
	t.Helper()
	if err := tree.Seed(path, []byte(text)); err != nil {
		t.Fatal(err)
	}
	id, err := g.Commit("change "+path, nil, []string{path})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// status gives the values of release/status as a reader sees them.
func status(t *testing.T, h *fakehub.Hub) map[string]any {
	t.Helper()
	v := h.Read(StatusName)
	if len(v.Messages) != 1 {
		t.Fatalf("release/status %+v; want one state", v)
	}
	s := v.Messages[0].(*msg.State)
	return s.Values
}

// held is a Git port whose MergeInto waits until release is closed: the merge is in progress meanwhile.
type held struct {
	*vcs.Fake
	started, release chan struct{}
}

func (h held) MergeInto(branch, into, message string, tr sio.Trailers) (string, []string, error) {
	close(h.started)
	<-h.release
	return h.Fake.MergeInto(branch, into, message, tr)
}

// M-1: work goes on during the merge (the card, F15.a): while the merge is held, a commit on the work branch and an
// edit in the work tree succeed; the checkout is unchanged; then the merge ends with phase merged.
func TestWorkGoesOnDuringMerge(t *testing.T) {
	g, tree := repo(t)
	h := fakehub.New(t, Instance)
	hg := held{Fake: g, started: make(chan struct{}), release: make(chan struct{})}
	done := make(chan error, 1)
	go func() { done <- Run(h.Port(), hg) }()
	select {
	case <-hg.started:
	case err := <-done:
		t.Fatalf("Run ended before the merge started: %v", err)
	}
	commit(t, g, tree, "work.go", "package work\n")
	if err := tree.Seed("draft.md", []byte("not committed\n")); err != nil {
		t.Fatal(err)
	}
	close(hg.release)
	if err := <-done; err != nil {
		t.Fatalf("Run: %v", err)
	}
	if b, _ := g.Branch(); b != "main" {
		t.Errorf("the checkout is on %q; want main, untouched", b)
	}
	if b, err := tree.Read("draft.md"); err != nil || string(b) != "not committed\n" {
		t.Errorf("the edit in the work tree: %q %v", b, err)
	}
	if v := status(t, h); v["phase"] != "merged" || len(v["fails"].([]any)) != 0 {
		t.Errorf("release/status %v; want phase merged, no fails", v)
	}
}

// M-2: at the first release, the release branch starts from the default branch's tip.
func TestFirstReleaseStartsFromDev(t *testing.T) {
	g, _ := repo(t)
	tip, _ := g.Log("main")
	h := fakehub.New(t, Instance)
	if err := Run(h.Port(), g); err != nil {
		t.Fatal(err)
	}
	if l, err := g.Log("release"); err != nil || l[0].ID != tip[0].ID {
		t.Errorf("release %v %v; want it made at main's tip %s", l, err, tip[0].ID)
	}
}

// M-3: only committed work is merged; an uncommitted file is no reason to refuse.
func TestOnlyCommittedWorkMerged(t *testing.T) {
	g, tree := repo(t)
	h := fakehub.New(t, Instance)
	if err := Run(h.Port(), g); err != nil {
		t.Fatal(err)
	}
	commit(t, g, tree, "new.go", "package app\n")
	_ = tree.Seed("dirty.go", []byte("package dirty\n"))
	if err := Run(h.Port(), g); err != nil {
		t.Fatalf("a dirty tree: %v; want no refusal", err)
	}
	if _, err := g.Show("release", "new.go"); err != nil {
		t.Errorf("the committed file is not in release: %v", err)
	}
	if _, err := g.Show("release", "dirty.go"); err == nil {
		t.Errorf("the uncommitted file is in release")
	}
}

// M-4: a conflict: the fails name the files and the remedy; release and the checkout are unchanged.
func TestConflictFails(t *testing.T) {
	g, tree := repo(t)
	h := fakehub.New(t, Instance)
	if err := Run(h.Port(), g); err != nil {
		t.Fatal(err)
	}
	if err := g.Checkout("release"); err != nil {
		t.Fatal(err)
	}
	side := commit(t, g, tree, "app.go", "package release\n")
	if err := g.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	commit(t, g, tree, "app.go", "package main\n")
	err := Run(h.Port(), g)
	var r *msg.Refusal
	if !errors.As(err, &r) || r.ID != errid.VcConflict {
		t.Fatalf("Run: %v; want the refusal vc.conflict", err)
	}
	v := status(t, h)
	fails, _ := v["fails"].([]any)
	if len(fails) != 1 || !strings.Contains(fails[0].(string), "merge conflict between main and release in app.go") ||
		!strings.Contains(fails[0].(string), "merge main into release by hand, then se release") || v["phase"] != nil {
		t.Errorf("release/status %v; want the conflict with its remedy, no phase", v)
	}
	if l, _ := g.Log("release"); l[0].ID != side {
		t.Errorf("release moved to %s; want %s", l[0].ID, side)
	}
	if b, _ := tree.Read("app.go"); string(b) != "package main\n" {
		t.Errorf("the checkout's app.go is %q", b)
	}
}

// start answers release/start on a fake hub with the programs fake; it gives the hub and the programs.
func start(t *testing.T) (*fakehub.Hub, *programs.Fake) {
	t.Helper()
	h := fakehub.New(t, Instance)
	p := programs.NewFake()
	stop, err := Starter{Detach: p.Detach}.Serve(h.Port())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	return h, p
}

func startAsk() *msg.Request {
	return &msg.Request{Type: "request", V: 1, Kind: StartName, Args: map[string]any{},
		Actor: "person", Proof: "typed command"}
}

// M-5: the start answers at once and detaches the run; a second start while the phase is merged or suite running
// is refused with the remedy.
func TestSecondStartRefused(t *testing.T) {
	h, p := start(t)
	ms, err := h.Ask(StartName, startAsk())
	if err != nil || len(ms) != 1 || ms[0].(*msg.Answer).Text != "release started; see release/status" {
		t.Fatalf("the start: %v %v", ms, err)
	}
	if d := p.Detached; len(d) != 1 || !slices.Equal(d[0], []string{RunCommand}) {
		t.Fatalf("detached %v; want %v once", d, RunCommand)
	}
	for _, phase := range []string{"merged", "suite running"} {
		h.GivenMessages(StatusName, &msg.State{Type: "state", V: 1, Kind: "release",
			Values: map[string]any{"phase": phase}})
		_, err := h.Ask(StartName, startAsk())
		r := kit.Refused(t, err)
		if r == nil || !strings.Contains(r.Cause, "a release is running") || !strings.Contains(r.Remedy, "release/status") {
			t.Errorf("phase %s: %v; want the refusal with the remedy", phase, err)
		}
	}
	if d := p.Detached; len(d) != 1 {
		t.Errorf("detached %d times; want once", len(d))
	}
	if _, err := h.Ask(StartName, &msg.Request{Type: "request", V: 1, Kind: StartName,
		Args: map[string]any{"now": true}, Actor: "person", Proof: "typed command"}); err == nil {
		t.Errorf("an arg outside assume passed")
	}
}

// settingsOf gives the settings/effective value with release.branch from origin.
func settingsOf(value, origin string) *msg.Settings {
	return &msg.Settings{Type: "settings", V: 1, Key: BranchKey, Value: value, Source: origin, By: "person"}
}

// M-6: a chat value of release.branch is ignored; the project value is used (Q9).
func TestChatBranchIgnored(t *testing.T) {
	g, _ := repo(t)
	h := fakehub.New(t, Instance)
	h.GivenMessages("settings/effective", settingsOf("chat-release", "session"))
	if err := Run(h.Port(), g); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Log("chat-release"); err == nil {
		t.Errorf("the chat's branch was made")
	}
	if _, err := g.Log("release"); err != nil {
		t.Errorf("the default branch release was not made: %v", err)
	}
	h.GivenMessages("settings/effective", settingsOf("stable", "project"))
	if err := Run(h.Port(), g); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Log("stable"); err != nil {
		t.Errorf("the project's branch stable was not made: %v", err)
	}
}

// pushes counts the pushes of a Git port.
type pushes struct {
	*vcs.Fake
	n int
}

func (p *pushes) Push(remote, branch string) error { p.n++; return p.Fake.Push(remote, branch) }
func (p *pushes) PushWithLease(remote, branch, expect string) error {
	p.n++
	return p.Fake.PushWithLease(remote, branch, expect)
}

// M-7: nothing is pushed: the run commits only on this machine (DEC-U82), and calls nothing on the hub but the
// status.
func TestNothingPushed(t *testing.T) {
	g, _ := repo(t)
	p := &pushes{Fake: g}
	h := fakehub.New(t, Instance)
	if err := Run(h.Port(), p); err != nil {
		t.Fatal(err)
	}
	if p.n != 0 {
		t.Errorf("pushed %d times", p.n)
	}
	if m := h.Made(); len(m) != 0 {
		t.Errorf("hub calls %v; want none", m)
	}
}
