package push

import (
	"errors"
	"slices"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
)

const remoteURL = "/remote"

// world is a repository on dev with one commit, pushed to the bare remote origin. One fake plays every worker's
// machine: leave makes it a machine that never held the package branch.
func world(t *testing.T) (*vcs.Fake, *vcs.Bare, string) {
	t.Helper()
	tree := files.NewFake(files.Rules{})
	if err := tree.Seed("a.txt", []byte("a")); err != nil {
		t.Fatal(err)
	}
	g := vcs.NewFake(tree)
	g.Init("dev")
	base, err := g.CommitAll("start", false)
	if err != nil {
		t.Fatal(err)
	}
	b := g.InitBare(remoteURL)
	if err := g.AddRemote("origin", remoteURL); err != nil {
		t.Fatal(err)
	}
	if err := g.Push("origin", "dev"); err != nil {
		t.Fatal(err)
	}
	return g, b, base
}

func req(pkg, worker string) ClaimRequest {
	return ClaimRequest{Package: pkg, Worker: worker, Remote: "origin", Base: "dev"}
}

// leave moves the fake back to dev and drops the local package branch: another worker's machine.
func leave(t *testing.T, g *vcs.Fake, branch string) {
	t.Helper()
	if err := g.Checkout("dev"); err != nil {
		t.Fatal(err)
	}
	if err := g.BranchDelete(branch); err != nil {
		t.Fatal(err)
	}
}

func mustClaim(t *testing.T, g sio.VersionControl, r ClaimRequest) Held {
	t.Helper()
	h, err := Claim(g, r)
	if err != nil {
		t.Fatalf("claim %s by %s: %v", r.Package, r.Worker, err)
	}
	return h
}

func wantTaken(t *testing.T, err error) *Taken {
	t.Helper()
	var tk *Taken
	if !errors.As(err, &tk) {
		t.Fatalf("want *Taken, got %v", err)
	}
	return tk
}

// T1 a first claim makes work/<id> on the remote with one claim commit and both trailers; the worker is on it.
func TestClaimFirst(t *testing.T) {
	g, b, base := world(t)
	h := mustClaim(t, g, req("WQ4.1", "w-1"))
	if h.Branch != "work/WQ4.1" || h.Package != "WQ4.1" || h.Again {
		t.Fatalf("claim: %+v", h)
	}
	if b.Refs["work/WQ4.1"] != h.Commit {
		t.Fatalf("remote work/WQ4.1 is %q, want the claim commit %q", b.Refs["work/WQ4.1"], h.Commit)
	}
	log, err := g.Log(h.Commit)
	if err != nil {
		t.Fatal(err)
	}
	if len(log) != 2 || log[1].ID != base {
		t.Fatalf("want one claim commit on the base, got %d commits", len(log))
	}
	if c := log[0]; c.Trailers.Get("SE-Claim") != "WQ4.1" || c.Trailers.Get("SE-Claimer") != "w-1" || len(c.Files) != 0 {
		t.Fatalf("claim commit: trailers %v, files %v", c.Trailers, c.Files)
	}
	if br, _ := g.Branch(); br != "work/WQ4.1" {
		t.Fatalf("worker is on %q, want work/WQ4.1", br)
	}
}

// T2 the card's test: the second claim of one package is refused, it names the holder, the remote is unchanged.
func TestClaimSecondRefused(t *testing.T) {
	g, b, _ := world(t)
	h := mustClaim(t, g, req("WQ4.1", "w-1"))
	leave(t, g, h.Branch)
	_, err := Claim(g, req("WQ4.1", "w-2"))
	tk := wantTaken(t, err)
	if tk.By != "w-1" || tk.Commit != h.Commit || tk.Package != "WQ4.1" || tk.Branch != "work/WQ4.1" {
		t.Fatalf("taken: %+v", tk)
	}
	if b.Refs["work/WQ4.1"] != h.Commit {
		t.Fatal("the refused claim changed the remote")
	}
}

// T3 the host decides, not the last fetch: a claim whose branch was deleted on the remote (released) can be taken
// again, although the stale tracking ref still names the old holder.
func TestClaimAfterRelease(t *testing.T) {
	g, b, _ := world(t)
	h := mustClaim(t, g, req("WQ4.1", "w-1"))
	leave(t, g, h.Branch)
	delete(b.Refs, "work/WQ4.1")
	h2 := mustClaim(t, g, req("WQ4.1", "w-2"))
	if b.Refs["work/WQ4.1"] != h2.Commit || h2.Commit == h.Commit {
		t.Fatalf("the new claim did not take the released branch: %+v", h2)
	}
}

// T4 the same worker claims again (a restart): Again, no new commit, no push; also on a machine with no local branch.
func TestClaimAgain(t *testing.T) {
	g, b, _ := world(t)
	h := mustClaim(t, g, req("WQ4.1", "w-1"))
	again := mustClaim(t, g, req("WQ4.1", "w-1"))
	if !again.Again || again.Commit != h.Commit || b.Refs["work/WQ4.1"] != h.Commit {
		t.Fatalf("claim again: %+v, remote %s", again, b.Refs["work/WQ4.1"])
	}
	leave(t, g, h.Branch)
	fresh := mustClaim(t, g, req("WQ4.1", "w-1"))
	if !fresh.Again || fresh.Commit != h.Commit {
		t.Fatalf("claim again from a fresh machine: %+v", fresh)
	}
	if br, _ := g.Branch(); br != "work/WQ4.1" {
		t.Fatalf("worker is on %q, want work/WQ4.1", br)
	}
	if log, _ := g.Log("work/WQ4.1"); log[0].ID != h.Commit {
		t.Fatal("the local branch is not at the remote's claim")
	}
}

// T5 claims of two different packages both pass.
func TestClaimTwoPackages(t *testing.T) {
	g, b, _ := world(t)
	h1 := mustClaim(t, g, req("WQ4.1", "w-1"))
	leave(t, g, h1.Branch)
	h2 := mustClaim(t, g, req("WQ4.2", "w-2"))
	if b.Refs["work/WQ4.1"] != h1.Commit || b.Refs["work/WQ4.2"] != h2.Commit {
		t.Fatal("both claims must be on the remote")
	}
}

// T6 a hand-made work/<id> with no claim commit is taken, holder unknown.
func TestClaimHandMade(t *testing.T) {
	g, _, _ := world(t)
	if err := g.CheckoutNew("work/WQ4.1"); err != nil {
		t.Fatal(err)
	}
	id, err := g.CommitEmpty("a colleague's start", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Push("origin", "work/WQ4.1"); err != nil {
		t.Fatal(err)
	}
	leave(t, g, "work/WQ4.1")
	tk := wantTaken(t, func() error { _, err := Claim(g, req("WQ4.1", "w-2")); return err }())
	if tk.By != "" || tk.Commit != id {
		t.Fatalf("taken: %+v", tk)
	}
}

// noGit fails the test on any call of the version control port.
type noGit struct {
	sio.VersionControl
	t *testing.T
}

func (n noGit) Fetch(string, string) error { n.t.Fatal("a bad id reached git"); return nil }

// T7 a bad id is refused before any Git call.
func TestClaimBadPackage(t *testing.T) {
	for _, id := range []string{"", "a..b", "x.lock", "-x", ".x", "a b", "a/b", "a;b", "a~1", "a:b"} {
		_, err := Claim(noGit{t: t}, req(id, "w-1"))
		if !errors.Is(err, ErrBadPackage) {
			t.Errorf("id %q: want ErrBadPackage, got %v", id, err)
		}
	}
	if _, err := Claim(noGit{t: t}, req("WQ4.1", "")); err == nil {
		t.Error("a claim with no worker passed")
	}
}

// T8 after a refusal the worker is back on its own branch, with no local work/<id>.
func TestClaimRefusedLeavesNoTrace(t *testing.T) {
	g, _, _ := world(t)
	h := mustClaim(t, g, req("WQ4.1", "w-1"))
	leave(t, g, h.Branch)
	if err := g.CheckoutNew("mine"); err != nil {
		t.Fatal(err)
	}
	wantTaken(t, func() error { _, err := Claim(g, req("WQ4.1", "w-2")); return err }())
	if br, _ := g.Branch(); br != "mine" {
		t.Fatalf("worker is on %q, want mine", br)
	}
	if bs, _ := g.Branches(); slices.Contains(bs, "work/WQ4.1") {
		t.Fatalf("a local work/WQ4.1 is left: %v", bs)
	}
}

// T9 a holder that pushed work after its claim is still named.
func TestClaimHolderWithWork(t *testing.T) {
	g, _, _ := world(t)
	h := mustClaim(t, g, req("WQ4.1", "w-1"))
	tip, err := g.CommitEmpty("work on WQ4.1", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Push("origin", h.Branch); err != nil {
		t.Fatal(err)
	}
	leave(t, g, h.Branch)
	tk := wantTaken(t, func() error { _, err := Claim(g, req("WQ4.1", "w-2")); return err }())
	if tk.By != "w-1" || tk.Commit != tip {
		t.Fatalf("taken: %+v", tk)
	}
}

// T10 a local work/<id> that the remote does not hold is not thrown away: the claim stops with an error.
func TestClaimLocalLeftover(t *testing.T) {
	g, b, _ := world(t)
	if err := g.CheckoutNew("work/WQ4.1"); err != nil {
		t.Fatal(err)
	}
	if err := g.Checkout("dev"); err != nil {
		t.Fatal(err)
	}
	_, err := Claim(g, req("WQ4.1", "w-1"))
	var tk *Taken
	if err == nil || errors.As(err, &tk) {
		t.Fatalf("want a plain error for the local leftover, got %v", err)
	}
	if bs, _ := g.Branches(); !slices.Contains(bs, "work/WQ4.1") {
		t.Fatal("the local branch was deleted")
	}
	if _, ok := b.Refs["work/WQ4.1"]; ok {
		t.Fatal("the leftover was pushed")
	}
}
