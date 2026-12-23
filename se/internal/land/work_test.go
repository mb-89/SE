package land

import (
	"fmt"
	"path"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	"se/internal/io/clock"
	"se/internal/state"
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
	for _, want := range []string{"pushed ", "origin/main holds every commit of work", "you are on work", "not committed, so not pushed: draft.md", "nothing is left to do"} {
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
	if a := PushWork(x, schema(), ""); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "not pushed, main is as before: ") || !strings.Contains(a.Note.Remedy, "then se push") {
		t.Errorf("got %+v", a)
	}
}

// F54.e: se push commits the scripts of the scratch folder first and says so. No check reads them: a test, a data file and
// prose that breaks a rule go through.
func TestPushCommitsTheScripts(t *testing.T) {
	x, tree, g := world(t)
	x.Clock = clock.NewFake(time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))
	g.InitBare("/far")
	if err := g.AddRemote("origin", "/far"); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("se.yaml", []byte("components: {se: {config: {checks: {rule.all.level: error}}}}\n"))
	if _, err := g.CommitAll("each rule is an error", false); err != nil {
		t.Fatal(err)
	}
	long := strings.Repeat("a sentence that has very many words in it and that does not end ", 9) + ".\n"
	for p, s := range map[string]string{"test_a.py": "# serves: R99\nprint(1)\n", "test_a.md": long, "test_a.json": "{}\n", "key.py": "open('/home/" + "pat/data.csv')\n"} {
		_ = tree.Seed(".se/scratch/"+p, []byte(s))
	}
	_ = tree.Seed(".se/scratch/in", []byte("x\n")) // the fake lists a link only where something stands
	tree.Link(path.Join(tree.Rules.Repo, ".se/scratch/in"), path.Join(tree.Rules.Repo, "notes"))
	a := PushWork(x, schema(), "")
	for _, want := range []string{"committed first", "Scripts: `docs/scripts/work/scripts.md` (1 script, 2 files stay on this machine)", "every file is committed"} {
		if a.Kind != cli.Done || !strings.Contains(a.Result, want) {
			t.Errorf("no %q in %+v", want, a)
		}
	}
	if said := fmt.Sprint(a.Warnings); !strings.Contains(said, ".se/scratch/key.py is not committed: line 1 holds a user-profile-path") || !strings.Contains(said, ".se/scratch/in is left alone: it is a link") || !strings.Contains(said, "then se push") {
		t.Errorf("no warning names the private script: %s", said)
	}
	if ps, _ := g.Files("origin/main"); strings.Contains(strings.Join(ps, " "), "key.py") {
		t.Errorf("the private script is pushed: %v", ps)
	}
	if b, err := g.Show("origin/main", "docs/scripts/work/test_a.py"); err != nil || len(b) == 0 {
		t.Errorf("not pushed: %v", err)
	}
	if a := PushWork(x, schema(), ""); strings.Contains(a.Result, "Scripts") {
		t.Errorf("a second push: %+v", a)
	}
}

// In a project that se-flow manages no script goes into the default branch, and a script that SE cannot commit stops no push.
func TestPushLeavesTheScripts(t *testing.T) {
	x, tree, g := world(t)
	x.Clock = clock.NewFake(time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC))
	g.InitBare("/far")
	if err := g.AddRemote("origin", "/far"); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed(".se/scratch/a.py", []byte("print(1)\n"))
	_ = tree.Seed("docs/scripts/work/scripts.md/x", []byte("a folder in the way\n"))
	if a := PushWork(x, schema(), ""); a.Kind != cli.Done || len(a.Warnings) == 0 || !strings.Contains(a.Warnings[len(a.Warnings)-1].Cause, "one-off scripts") {
		t.Errorf("a list that cannot be written: %+v", a)
	}
	_ = tree.Seed(state.FlowTool, []byte("<html>\n"))
	if _, err := g.CommitAll("the flow", false); err != nil {
		t.Fatal(err)
	}
	if a := PushWork(x, schema(), ""); a.Kind != cli.Refusal || strings.Contains(fmt.Sprint(a), "script") {
		t.Errorf("on a branch of no card: %+v", a)
	}
	if _, err := tree.Read(".se/scratch/a.py"); err != nil {
		t.Error("the script is gone")
	}
}
