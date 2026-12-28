package land

import (
	"strings"
	"testing"

	"se/internal/cli"
)

// The answer of se push says all that an agent asks Git for afterwards: what the remote holds now, the branch that is
// checked out, what is not committed, and that nothing is left to do.
func TestPushSaysWhatIsDoneAndLeft(t *testing.T) {
	x, tree, g := world(t)
	g.InitBare("/far")
	if err := g.AddRemote("origin", "/far"); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("draft.md", []byte("a draft\n"))
	a := PushWork(x, schema(), "")
	for _, want := range []string{"pushed ", "origin/work holds every commit of work", "you are on work", "not committed, so not pushed: draft.md", "se push --into main lands the work there"} {
		if a.Kind != cli.Done || !strings.Contains(a.Result, want) {
			t.Errorf("from the work branch: no %q in %+v", want, a)
		}
	}
	if err := g.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	if a = PushWork(x, schema(), ""); a.Kind != cli.Done || !strings.Contains(a.Result, "origin/main holds every commit of main") ||
		!strings.Contains(a.Result, "you are on main") || !strings.Contains(a.Result, "nothing is left to do") {
		t.Errorf("again on main: %+v", a)
	}
}

// With everything committed the answer says so.
func TestPushSaysThatEveryFileIsCommitted(t *testing.T) {
	x, _, g := world(t)
	g.InitBare("/far")
	if err := g.AddRemote("origin", "/far"); err != nil {
		t.Fatal(err)
	}
	if a := PushWork(x, schema(), ""); a.Kind != cli.Done || !strings.Contains(a.Result, "every file is committed") {
		t.Errorf("got %+v", a)
	}
}

// A push that the remote refuses is no push: the answer is a refusal that says what stands, not a done act.
func TestPushSaysThatTheRemoteRefused(t *testing.T) {
	x, _, g := world(t)
	g.InitBare("/far").Refuse("denied by policy")
	if err := g.AddRemote("origin", "/far"); err != nil {
		t.Fatal(err)
	}
	if a := PushWork(x, schema(), ""); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "not pushed, work is as before: ") || !strings.Contains(a.Note.Remedy, "then se push") {
		t.Errorf("got %+v", a)
	}
}
