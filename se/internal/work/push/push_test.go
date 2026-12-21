package push

import (
	"errors"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/msg"
)

// verdicts is a fake checks/verdict: it records each tree it is asked about and answers with next.
type verdicts struct {
	trees []string
	next  msg.Verdict
}

func (v *verdicts) Verdict(tree, target string) (msg.Verdict, error) {
	v.trees = append(v.trees, tree+"@"+target)
	return v.next, nil
}

func allow() *verdicts { return &verdicts{next: msg.Verdict{Allow: true, Reason: "no open error"}} }

// racing is a Git port whose remote moves once, just before its first lease push: another worker pushed to the
// package branch. The other worker's change is the file b.txt.
type racing struct {
	sio.VersionControl
	g      *vcs.Fake
	b      *vcs.Bare
	branch string
	times  int
	pushes int
}

func (r *racing) PushWithLease(remote, branch, expect string) error {
	r.pushes++
	if r.times > 0 {
		r.times--
		other(r.g, r.b, r.branch, r.times)
	}
	return r.VersionControl.PushWithLease(remote, branch, expect)
}

// other puts one commit of another worker on the remote's package branch, with no change to this machine.
func other(g *vcs.Fake, b *vcs.Bare, branch string, n int) {
	back, _ := g.Branch()
	tip, _ := g.Head(branch)
	_ = g.Checkout(tip.ID)
	_ = g.CheckoutNew("other")
	name := "b" + string(rune('0'+n)) + ".txt"
	_ = g.Tree.Seed(name, []byte("other"))
	id, err := g.Commit("other worker "+name, nil, []string{name})
	if err != nil {
		panic(err)
	}
	b.Refs[branch] = id
	_ = g.Checkout(back)
	_ = g.BranchDelete("other")
	g.Tree.Delete(name)
}

func claimed(t *testing.T) (*vcs.Fake, *vcs.Bare, Request) {
	t.Helper()
	g, b, _ := world(t)
	mustClaim(t, g, req("WQ4.2", "w-1"))
	return g, b, Request{Package: "WQ4.2", Remote: "origin", Base: "dev"}
}

// workerCommit makes a change of this worker on the package branch.
func workerCommit(t *testing.T, g *vcs.Fake, name string) string {
	t.Helper()
	if err := g.Tree.Seed(name, []byte("mine")); err != nil {
		t.Fatal(err)
	}
	id, err := g.Commit("work "+name, nil, []string{name})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// baseMoves puts a commit on the remote's base branch, as a merged package does.
func baseMoves(t *testing.T, g *vcs.Fake, b *vcs.Bare, name string) {
	t.Helper()
	back, _ := g.Branch()
	if err := g.Checkout("dev"); err != nil {
		t.Fatal(err)
	}
	workerCommit(t, g, name)
	if err := g.Push("origin", "dev"); err != nil {
		t.Fatal(err)
	}
	if err := g.Checkout(back); err != nil {
		t.Fatal(err)
	}
}

// P-T1 two workers push in turn without a lost change: the second is moved, retries, and the remote holds both.
func TestTwoWorkersPushInTurn(t *testing.T) {
	g, b, r := claimed(t)
	workerCommit(t, g, "mine.txt")
	vc := &racing{VersionControl: g, g: g, b: b, branch: "work/WQ4.2", times: 1}
	v, err := Package(Local(vc), allow(), r)
	if err != nil || !v.Allow {
		t.Fatalf("push: %+v, %v", v, err)
	}
	if vc.pushes != 2 {
		t.Fatalf("pushes: %d, want 2 (moved once, then in)", vc.pushes)
	}
	files, _ := g.Files(b.Refs["work/WQ4.2"])
	if !slices.Contains(files, "mine.txt") || !slices.Contains(files, "b0.txt") {
		t.Fatalf("the remote holds %v, want both changes", files)
	}
	if !strings.Contains(v.Reason, "pushed WQ4.2 to work/WQ4.2 at ") {
		t.Fatalf("reason %q", v.Reason)
	}
}

// P-T2 no CI: the one local verdict decides, and the remote gets one push of the package branch.
func TestNoCI(t *testing.T) {
	g, b, r := claimed(t)
	workerCommit(t, g, "mine.txt")
	vd := allow()
	if v, err := Package(Local(g), vd, r); err != nil || !v.Allow {
		t.Fatalf("push: %+v, %v", v, err)
	}
	if len(vd.trees) != 1 || !strings.HasSuffix(vd.trees[0], "@dev") {
		t.Fatalf("verdict asks: %v", vd.trees)
	}
	if len(b.Refs) != 2 || b.Refs["dev"] == "" || b.Refs["work/WQ4.2"] == "" {
		t.Fatalf("the remote's refs changed beyond the package branch: %v", b.Refs)
	}
}

// P-T3 a refused verdict pushes nothing and names the finding.
func TestRefusedVerdictPushesNothing(t *testing.T) {
	g, b, r := claimed(t)
	workerCommit(t, g, "mine.txt")
	before := b.Refs["work/WQ4.2"]
	vd := &verdicts{next: msg.Verdict{Allow: false, Cause: "link [[F99]] names no item",
		Expectation: "every link names an item", Remedy: "fix the link", Reason: "an open error"}}
	v, err := Package(Local(g), vd, r)
	if err != nil || v.Allow || v.Cause != "link [[F99]] names no item" || v.Remedy == "" {
		t.Fatalf("verdict %+v, %v", v, err)
	}
	if b.Refs["work/WQ4.2"] != before {
		t.Fatal("a refused verdict pushed")
	}
}

// P-T4 a merge conflict stops the push; the paths are named and HEAD stays.
func TestMergeConflictStops(t *testing.T) {
	g, b, r := claimed(t)
	if err := g.Tree.Seed("a.txt", []byte("mine")); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Commit("edit a", nil, []string{"a.txt"}); err != nil {
		t.Fatal(err)
	}
	back, _ := g.Branch()
	_ = g.Checkout("dev")
	if err := g.Tree.Seed("a.txt", []byte("theirs")); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Commit("other edit a", nil, []string{"a.txt"}); err != nil {
		t.Fatal(err)
	}
	if err := g.Push("origin", "dev"); err != nil {
		t.Fatal(err)
	}
	_ = g.Checkout(back)
	head, _ := g.Head("HEAD")
	vd := allow()
	v, err := Package(Local(g), vd, r)
	if err != nil || v.Allow {
		t.Fatalf("verdict %+v, %v", v, err)
	}
	if !strings.Contains(v.Cause, "a.txt") || !strings.Contains(v.Remedy, "resolve") {
		t.Fatalf("the answer names no path or remedy: %+v", v)
	}
	if now, _ := g.Head("HEAD"); now.ID != head.ID || len(vd.trees) != 0 {
		t.Fatal("HEAD moved or a conflicted tree was gated")
	}
	_ = b
}

// P-T5 three moves stop: the refusal names the remote's commit.
func TestThreeMovesStop(t *testing.T) {
	g, b, r := claimed(t)
	workerCommit(t, g, "mine.txt")
	vc := &racing{VersionControl: g, g: g, b: b, branch: "work/WQ4.2", times: 9}
	v, err := Package(Local(vc), allow(), r)
	if err != nil || v.Allow {
		t.Fatalf("verdict %+v, %v", v, err)
	}
	if vc.pushes != 3 || !strings.Contains(v.Cause, b.Refs["work/WQ4.2"]) {
		t.Fatalf("pushes %d; cause %q, remote at %s", vc.pushes, v.Cause, b.Refs["work/WQ4.2"])
	}
}

// P-T6 the claim commit is kept in the pushed history.
func TestClaimCommitKept(t *testing.T) {
	g, b, r := claimed(t)
	workerCommit(t, g, "mine.txt")
	baseMoves(t, g, b, "base.txt")
	if v, err := Package(Local(g), allow(), r); err != nil || !v.Allow {
		t.Fatalf("push: %+v, %v", v, err)
	}
	log, err := g.Log(b.Refs["work/WQ4.2"])
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(log, func(c sio.Commit) bool { return c.Trailers.Get(TrailerClaim) == "WQ4.2" }) {
		t.Fatal("the claim commit is gone from the pushed history")
	}
	files, _ := g.Files(b.Refs["work/WQ4.2"])
	if !slices.Contains(files, "base.txt") {
		t.Fatalf("the base was not merged: %v", files)
	}
}

// P-T7 the wrong branch is refused before any merge, and no branch is no package.
func TestWrongBranchRefused(t *testing.T) {
	g, b, r := claimed(t)
	if err := g.Checkout("dev"); err != nil {
		t.Fatal(err)
	}
	vd := allow()
	head, _ := g.Head("HEAD")
	v, err := Package(Local(g), vd, r)
	if err != nil || v.Allow || !strings.Contains(v.Cause, "work/WQ4.2") {
		t.Fatalf("verdict %+v, %v", v, err)
	}
	if now, _ := g.Head("HEAD"); now.ID != head.ID || len(vd.trees) != 0 {
		t.Fatal("a merge or a verdict ran on the wrong branch")
	}
	r.Package = "../x"
	if _, err := Package(Local(g), vd, r); !errors.Is(err, ErrBadPackage) {
		t.Fatalf("a bad id: %v", err)
	}
	_ = b
}

// A package whose branch the remote lacks (a lost claim) pushes with an empty lease only when nothing is there.
func TestUpToDateBasePushes(t *testing.T) {
	g, _, r := claimed(t)
	workerCommit(t, g, "mine.txt")
	v, err := Package(Local(g), allow(), r)
	if err != nil || !v.Allow {
		t.Fatalf("push: %+v, %v", v, err)
	}
	// A second push with nothing new is still an allow.
	if v, err := Package(Local(g), allow(), r); err != nil || !v.Allow {
		t.Fatalf("second push: %+v, %v", v, err)
	}
}
