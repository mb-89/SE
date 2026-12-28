package land

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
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

// F54.e: a script that made a result is committed with its output like each other file, and the push takes it. No check reads
// the two: code, data and prose that break a rule go through. One that is not committed is named, and stays as it is.
func TestPushTakesTheScripts(t *testing.T) {
	x, tree, g := world(t)
	g.InitBare("/far")
	if err := g.AddRemote("origin", "/far"); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("se.yaml", []byte("components: {se: {config: {checks: {rule.chk-030.level: error}}}}\n")) // a dead link stops a push
	const dead = "# The count\n\nIt comes from [the list](gone.md).\n"
	for p, s := range map[string]string{"test_a.py": "# serves: R99\nprint(1)\n", "test_a.md": dead, "test_a.json": "{}\n"} {
		_ = tree.Seed(sio.ScriptsDir+"work/"+p, []byte(s))
	}
	x.Clock = clock.NewFake(time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC))
	if _, err := g.CommitAll("a result, with the script that made it", false); err != nil {
		t.Fatal(err)
	}
	const late = sio.ScriptsDir + "work/late.py"
	_ = tree.Seed(late, []byte("print(2)\n"))
	if a := PushWork(x, schema(), "main"); a.Kind != cli.Done || !strings.Contains(a.Result, "not committed, so not pushed: "+late) {
		t.Errorf("got %+v", a)
	}
	for _, p := range []string{"test_a.py", "test_a.md", "test_a.json"} {
		if b, err := g.Show("origin/main", sio.ScriptsDir+"work/"+p); err != nil || len(b) == 0 {
			t.Errorf("%s is not pushed: %v", p, err)
		}
	}
	if _, err := g.Show("origin/main", late); err == nil {
		t.Error("the push committed a file by itself")
	}
	// The same text elsewhere stops the push: so it is the folder that lets it through.
	_ = tree.Seed("notes/count.md", []byte(dead))
	if _, err := g.CommitAll("a note", false); err != nil {
		t.Fatal(err)
	}
	if a := PushWork(x, schema(), "main"); a.Kind != cli.Refusal || !strings.Contains(fmt.Sprint(a), "notes/count.md") || strings.Contains(fmt.Sprint(a), sio.ScriptsDir) {
		t.Errorf("a dead link in a note: %+v", a)
	}
}
