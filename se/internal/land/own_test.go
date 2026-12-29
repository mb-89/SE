package land

import (
	"fmt"
	"strings"
	"testing"

	"se/internal/checks"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/state"
	"se/internal/testkit/faults"
)

// at gives the commit of the branch b, here or of a remote; "" where it is not there.
func tipOf(g *vcs.Fake, b string) string { c, _ := g.Head(b); return c.ID }

// landing is the se.yaml of a project whose work lands in the branch b.
func landing(b string) string {
	return "components:\n  se:\n    config:\n      checks:\n        landing.branch: " + b + "\n"
}

// put commits one file on the branch that is checked out.
func put(t *testing.T, tree *files.Fake, g *vcs.Fake, p, text string) {
	t.Helper()
	_ = tree.Seed(p, []byte(text))
	if _, err := g.Commit("change "+p, nil, []string{p}); err != nil {
		t.Fatal(err)
	}
}

// C18, F26: a push moves the branch that is checked out, at the remote, and no other branch: not the default branch, neither
// there nor here. The answer names the branch and the remote. Only the landing by name moves the default branch.
func TestPushMovesTheOwnBranchAlone(t *testing.T) {
	x, tree, g := world(t)
	b := far(t, g)
	main, work := tipOf(g, "main"), tipOf(g, "work")
	a := PushWork(x, schema(), "")
	if a.Kind != cli.Done || !strings.HasPrefix(a.Result, "pushed "+work[:6]+" to work: checks 0 error") ||
		!strings.Contains(a.Result, "origin/work holds every commit of work") || !strings.Contains(a.Result, "se push --into main lands the work there") {
		t.Fatalf("%+v", a)
	}
	if b.Refs["main"] != main || tipOf(g, "main") != main || b.Refs["work"] != work || tipOf(g, "work") != work {
		t.Errorf("remote %v, main here %s, work here %s; want work alone to move", b.Refs, tipOf(g, "main"), tipOf(g, "work"))
	}
	if a := PushWork(x, schema(), ""); a.Kind != cli.Done || !strings.HasPrefix(a.Result, "nothing to push\norigin/work holds every commit") {
		t.Errorf("again: %+v", a)
	}
	put(t, tree, g, "notes/b.md", "One more.\n")
	if a := PushWork(x, schema(), ""); a.Kind != cli.Done || b.Refs["work"] != tipOf(g, "work") || b.Refs["main"] != main {
		t.Errorf("one more commit: %+v, remote %v", a, b.Refs)
	}
	a = PushWork(x, schema(), "main")
	if a.Kind != cli.Done || !strings.Contains(a.Result, "origin/main holds every commit of work") || b.Refs["main"] == main || b.Refs["main"] != tipOf(g, "main") {
		t.Errorf("by name: %+v, remote %v", a, b.Refs)
	}
	if on, _ := g.Branch(); on != "work" {
		t.Errorf("on %s; want work", on)
	}
	if a := PushWork(x, schema(), ""); a.Kind != cli.Done || !strings.HasPrefix(a.Result, "nothing to push\n") || !strings.Contains(a.Result, "main has the work too") {
		t.Errorf("after the landing: %+v; want nothing to push, and nothing to land", a)
	}
}

// F26.a: the push of the own branch has the checks of a landing: what would stop that one stops this one, and nothing moves.
func TestPushOfTheOwnBranchChecksTheMerge(t *testing.T) {
	for name, c := range map[string]struct {
		do    func(t *testing.T, tree *files.Fake, g *vcs.Fake)
		cause string
	}{
		"an error": {func(t *testing.T, tree *files.Fake, g *vcs.Fake) { put(t, tree, g, "ch6/contracts.json", noUsers) }, "chk-029"},
		"a handover": {func(t *testing.T, tree *files.Fake, g *vcs.Fake) {
			put(t, tree, g, "handover.md", "# Handover\n")
		}, "handover"},
		"a conflict with main": {func(t *testing.T, tree *files.Fake, g *vcs.Fake) {
			put(t, tree, g, "a.md", "mine\n")
			machine(t, g)("a.md", "theirs\n")
		}, "merge conflict with origin/main in a.md"},
		"commits that only the remote has": {func(t *testing.T, tree *files.Fake, g *vcs.Fake) {
			if err := g.Push("origin", "work"); err != nil {
				t.Fatal(err)
			}
			if err := g.CheckoutNew("other"); err != nil {
				t.Fatal(err)
			}
			put(t, tree, g, "notes/c.md", "Theirs.\n")
			if err := g.Push("origin", "other:refs/heads/work"); err != nil {
				t.Fatal(err)
			}
			_ = g.Checkout("work")
			put(t, tree, g, "notes/d.md", "Mine.\n")
		}, "origin/work has commits that work lacks"},
	} {
		x, tree, g := world(t)
		b := far(t, g)
		c.do(t, tree, g)
		was := b.Refs["work"]
		main := b.Refs["main"]
		a := PushWork(x, schema(), "")
		if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, c.cause) || b.Refs["work"] != was || b.Refs["main"] != main {
			t.Errorf("%s: %+v, remote %v; want a refusal that says %q, and nothing moved", name, a, b.Refs, c.cause)
		}
		if on, _ := g.Branch(); on != "work" {
			t.Errorf("%s: on %s; want work", name, on)
		}
	}
}

// vc-011: the default branch goes nowhere by a plain push once the remote has it. The first push of a project brings it, for
// the remote has nothing that could suffer. By its name it goes.
func TestPushOnTheDefaultBranch(t *testing.T) {
	x, tree, g := world(t)
	_ = g.Checkout("main")
	b := g.InitBare("/far")
	if err := g.AddRemote("origin", "/far"); err != nil {
		t.Fatal(err)
	}
	if a := PushWork(x, schema(), ""); a.Kind != cli.Done || b.Refs["main"] != tipOf(g, "main") {
		t.Fatalf("the first push: %+v", a)
	}
	was := b.Refs["main"]
	put(t, tree, g, "c.md", "c\n")
	a := PushWork(x, schema(), "")
	if a.Kind != cli.Refusal || a.Note.ID.String() != "vc-011" || !strings.Contains(a.Note.Cause, "on main: no work branch to push") ||
		!strings.Contains(a.Note.Remedy, "git switch -c <name>") || !strings.Contains(a.Note.Remedy, "se push --into main") || b.Refs["main"] != was {
		t.Errorf("a plain push: %+v, remote %v; want vc-011 with both ways on", a, b.Refs)
	}
	// By its name it goes, with the checks and the record of any landing.
	put(t, tree, g, "docs/handover.md", "# Handover\n")
	if a := PushWork(x, schema(), "main"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "handover") || b.Refs["main"] != was {
		t.Errorf("by name, with a handover: %+v; want a refusal", a)
	}
	if err := tree.Remove("docs/handover.md", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := g.CommitAll("no handover", false); err != nil {
		t.Fatal(err)
	}
	a = PushWork(x, schema(), "main")
	if c, _ := g.Head("main"); a.Kind != cli.Done || b.Refs["main"] != c.ID || c.Trailers.Get("SE-Push-Dev") != "1" {
		t.Errorf("by name: %+v, main %+v", a, c)
	}
	if on, _ := g.Branch(); on != "main" {
		t.Errorf("on %s; want main", on)
	}
	if a := PushWork(x, schema(), ""); a.Kind != cli.Done || !strings.HasPrefix(a.Result, "nothing to push\n") {
		t.Errorf("after it: %+v", a)
	}
}

// A branch that landed and went on being pushed: its copy on the remote follows with no second check, for the branch that
// work lands in has each commit. A branch that the remote never had needs none.
func TestPushAfterTheLanding(t *testing.T) {
	x, tree, g := world(t)
	b := far(t, g)
	if a := PushWork(x, schema(), ""); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	put(t, tree, g, "notes/b.md", "More.\n")
	if a := PushWork(x, schema(), "main"); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	if a := PushWork(x, schema(), ""); a.Kind != cli.Done || !strings.Contains(a.Result, "origin/main has it already") || b.Refs["work"] != tipOf(g, "work") {
		t.Errorf("%+v, remote %v; want the own branch to follow", a, b.Refs)
	}
	delete(b.Refs, "work")
	if a := PushWork(x, schema(), ""); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "nothing to push") {
		t.Errorf("gone on the remote: %+v; want no word that the remote holds it", a)
	}
}

// A tag with the name of the branch takes nothing past the checks: the branch is what is checked and pushed.
func TestPushBesideATagOfTheName(t *testing.T) {
	for _, into := range []string{"", "main"} {
		x, tree, g := world(t)
		b := far(t, g)
		if err := g.Tag("work", "a tag"); err != nil {
			t.Fatal(err)
		}
		put(t, tree, g, "ch6/contracts.json", noUsers)
		if a := PushWork(x, schema(), into); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "chk-029") || b.Refs["work"] != "" {
			t.Errorf("into %q: %+v, remote %v; want the error of the branch", into, a, b.Refs)
		}
	}
}

// A push of the own branch that is ended at any call, or in which any call fails: the next one finishes it. The default branch
// never moves, neither here nor on the remote.
func TestTheOwnBranchThroughFaults(t *testing.T) {
	did := func(main string) func(x sio.IO, g *vcs.Fake, a cli.Answer) error {
		return func(x sio.IO, g *vcs.Fake, a cli.Answer) error {
			b, _ := x.Files.Read("a.md")
			on, _ := g.Branch()
			far, _ := g.Tip("refs/remotes/origin/work")
			if a.Kind != cli.Done || on != "work" || string(b) != "changed\n" || far != tipOf(g, "work") || tipOf(g, "main") != main {
				return fmt.Errorf("%+v, on %q, a.md %q, origin/work %s, main %s", a, on, b, far, tipOf(g, "main"))
			}
			if far, _ := g.Tip("refs/remotes/origin/main"); far != main {
				return fmt.Errorf("origin/main moved to %s", far)
			}
			return nil
		}
	}
	main := ""
	start := func() (sio.IO, *vcs.Fake) {
		x, tree, g := world(t)
		far(t, g)
		main = tipOf(g, "main")
		_ = tree.Seed("a.md", []byte("changed\n"))
		return x, g
	}
	run := func(x sio.IO) cli.Answer { return Push(x, schema()) }
	eachEnd(t, start, run, func(x sio.IO, g *vcs.Fake, a cli.Answer) error { return did(main)(x, g, a) })
	faults.Command(t, func() (sio.IO, func(cli.Answer) error) {
		x, g := start()
		return x, func(a cli.Answer) error { return did(main)(x, g, a) }
	}, run)
	faults.Each(t, func(d *faults.Doors) { // no fault lets an error through
		x, tree, g := world(t)
		b := far(t, g)
		put(t, tree, g, "ch6/contracts.json", noUsers)
		if a := Push(d.Wrap(x), schema()); a.Kind == cli.Done || b.Refs["work"] != "" {
			t.Errorf("%s fails, and the push goes through: %+v", d.Last, a)
		}
	})
}

// A landing goes only into a branch that is there, and not into the release branch.
func TestLandingByAWrongName(t *testing.T) {
	x, _, g := world(t)
	b := far(t, g)
	was := b.Refs["main"]
	if a := PushWork(x, schema(), "mian"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "no branch mian") || !strings.HasSuffix(a.Note.Remedy, "se push --into main") {
		t.Errorf("a slip: %+v", a)
	}
	for _, name := range []string{"origin/main", "refs/heads/main", "HEAD", "-x", "main~0"} {
		if a := PushWork(x, schema(), name); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "no branch "+name) || strings.Contains(a.Note.Remedy, "git branch") {
			t.Errorf("%q: %+v; want a refusal that proposes no branch of this name", name, a)
		}
	}
	if a := PushWork(x, schema(), "release"); a.Kind != cli.Refusal || a.Note.Remedy != "se release" {
		t.Errorf("the release branch: %+v", a)
	}
	if b.Refs["main"] != was || len(b.Refs) != 1 {
		t.Errorf("the remote: %v; want nothing moved", b.Refs)
	}
}

// landing.branch: work is checked against that branch, a plain push still moves the own branch alone, and the name on the
// command line wins over the setting. What is old is measured from the branch of the landing.
func TestTheSettingOfTheLanding(t *testing.T) {
	const old, bad = `"C1": {"users": []}`, `, "C3": {"users": []}`
	contracts := func(s string) string { return `{"contracts": {` + s + "}}\n" }
	x, tree, g := world(t)
	_ = g.Checkout("main")
	put(t, tree, g, "se.yaml", landing("iteration/2"))
	b := far(t, g)
	if err := g.CheckoutNew("iteration/2"); err != nil {
		t.Fatal(err)
	}
	put(t, tree, g, "ch6/contracts.json", contracts(old)) // a fault that the iteration has, and main has not
	if err := g.Push("origin", "iteration/2"); err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("feature"); err != nil {
		t.Fatal(err)
	}
	put(t, tree, g, "notes/f.md", "A feature.\n")
	main, iteration := b.Refs["main"], b.Refs["iteration/2"]
	a := PushWork(x, schema(), "")
	if a.Kind != cli.Done || !strings.Contains(a.Result, "origin/feature holds") || !strings.Contains(a.Result, "se push --into iteration/2 lands the work there") ||
		b.Refs["feature"] != tipOf(g, "feature") || b.Refs["iteration/2"] != iteration || b.Refs["main"] != main {
		t.Fatalf("a plain push: %+v, remote %v", a, b.Refs)
	}
	// By its name main wins over the setting: there the fault is new.
	if a := PushWork(x, schema(), "main"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause+said(a), "C1 has no users") || b.Refs["main"] != main {
		t.Errorf("into main: %+v; want the fault that main does not have", a)
	}
	put(t, tree, g, "ch6/contracts.json", contracts(old+bad))
	if a := PushWork(x, schema(), "iteration/2"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause+said(a), "C3 has no users") || strings.Contains(said(a), "C1 has") {
		t.Errorf("a new fault into the iteration: %+v; want C3 alone", a)
	}
	put(t, tree, g, "ch6/contracts.json", contracts(old))
	if a := PushWork(x, schema(), "iteration/2"); a.Kind != cli.Done || b.Refs["iteration/2"] == iteration || b.Refs["main"] != main {
		t.Errorf("into the iteration: %+v, remote %v", a, b.Refs)
	}
	_ = g.Checkout("iteration/2")
	put(t, tree, g, "notes/i.md", "By hand.\n")
	if a := PushWork(x, schema(), ""); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "iteration/2 is the branch that work lands in") {
		t.Errorf("a plain push on the iteration: %+v; want vc-011", a)
	}
}

// said gives every cause of a refusal.
func said(a cli.Answer) string {
	var s []string
	for _, n := range a.Each {
		s = append(s, n.Cause)
	}
	return strings.Join(s, "\n")
}

// A setting that names no branch stops the push, for the work has nothing to be checked against. It is no default in silence.
func TestTheSettingNamesNoBranch(t *testing.T) {
	x, tree, g := world(t)
	b := far(t, g)
	put(t, tree, g, "se.yaml", landing("iteration/3"))
	if a := PushWork(x, schema(), ""); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "landing.branch in se.yaml names iteration/3") || len(b.Refs) != 1 {
		t.Errorf("%+v, remote %v", a, b.Refs)
	}
	if _, err := checks.Whole(x, "", nil); err != nil { // the checks go on from the default branch
		t.Errorf("the checks: %v", err)
	}
}

// With no remote a plain push has nowhere to go, and says so. By name the work lands in the default branch here.
func TestPushWithNoRemote(t *testing.T) {
	x, _, g := world(t)
	was := tipOf(g, "main")
	if a := PushWork(x, schema(), ""); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "no remote") || !strings.Contains(a.Note.Remedy, "se push --into main") || tipOf(g, "main") != was {
		t.Errorf("%+v", a)
	}
	if a := PushWork(x, schema(), "main"); a.Kind != cli.Done || !strings.HasPrefix(a.Result, "merged ") || tipOf(g, "main") == was {
		t.Errorf("%+v", a)
	}
}

// In a project of the flow nothing lands by name, and the setting does not count.
func TestNoLandingBesideTheFlow(t *testing.T) {
	x, tree, g := world(t)
	_ = g.Checkout("main")
	put(t, tree, g, state.FlowTool, "the tool of the flow\n")
	put(t, tree, g, "se.yaml", landing("iteration/2"))
	b := far(t, g)
	main := b.Refs["main"]
	if err := g.CheckoutNew("work/12"); err != nil {
		t.Fatal(err)
	}
	put(t, tree, g, "notes/w.md", "The work.\n")
	if a := PushWork(x, schema(), "main"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "only by the merge of the flow") || b.Refs["main"] != main {
		t.Errorf("by name: %+v", a)
	}
	if to, err := state.Target(sio.IO(x), ""); err != nil || to.Branch != "main" {
		t.Errorf("work lands in %+v %v; want main", to, err)
	}
	if a := PushWork(x, schema(), ""); a.Kind != cli.Done || !strings.Contains(a.Result, "next: ") || b.Refs["work/12"] != tipOf(g, "work/12") || b.Refs["main"] != main {
		t.Errorf("the card: %+v, remote %v", a, b.Refs)
	}
	if len(PushWork(x, schema(), "").Warnings) > 0 {
		t.Error("the branch of a card needs no warning")
	}
}

// With several remotes the one that the branch follows counts, else origin, and the answer names it. SE never says that there is none.
func TestSeveralRemotes(t *testing.T) {
	x, tree, g := world(t)
	b := far(t, g)
	backup := g.InitBare("/backup")
	if err := g.AddRemote("backup", "/backup"); err != nil {
		t.Fatal(err)
	}
	if err := g.CheckoutNew("side"); err != nil {
		t.Fatal(err)
	}
	put(t, tree, g, "notes/s.md", "The work.\n")
	if a := PushWork(x, schema(), ""); a.Kind != cli.Done || !strings.Contains(a.Result, "origin/side holds") || b.Refs["side"] != tipOf(g, "side") || backup.Refs["side"] != "" {
		t.Errorf("origin and backup: %+v", a)
	}

	x, tree, g = world(t)
	for _, name := range []string{"backup", "mirror"} {
		g.InitBare("/" + name)
		if err := g.AddRemote(name, "/"+name); err != nil {
			t.Fatal(err)
		}
	}
	put(t, tree, g, "notes/s.md", "The work.\n")
	for _, into := range []string{"", "main"} {
		if a := PushWork(x, schema(), into); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "the remotes backup, mirror") || strings.Contains(a.Note.Remedy, "gh repo create") {
			t.Errorf("no origin, into %q: %+v", into, a)
		}
	}
}

// The release branch stays closed also when it is older than the setting that names it, and when the setting cannot be read.
func TestTheReleaseBranchStaysClosedBesideTheFlow(t *testing.T) {
	x, tree, g := world(t)
	_ = g.Checkout("main")
	put(t, tree, g, state.FlowTool, "the tool of the flow\n")
	if err := g.CheckoutNew("stable"); err != nil {
		t.Fatal(err)
	}
	_ = g.Checkout("main")
	put(t, tree, g, "se.yaml", "project: {}\ncomponents: {se: {config: {checks: {release.branch: stable}}}}\n")
	b := far(t, g)
	_ = g.Checkout("stable")
	put(t, tree, g, "notes/a.md", "The work.\n")
	refused := func(when, why string) {
		t.Helper()
		if a := PushWork(x, schema(), ""); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, why) || b.Refs["stable"] == tipOf(g, "stable") {
			t.Errorf("%s: %+v", when, a)
		}
	}
	refused("older than the setting", "you are on stable")
	put(t, tree, g, "se.yaml", "project: {}\ncomponents: {se: {config: {checks: {release.branch: [a}}}}\n")
	refused("settings that cannot be read", "")
	if err := g.CheckoutNew("master"); err != nil {
		t.Fatal(err)
	}
	put(t, tree, g, "se.yaml", "project: {}\n")
	if a := PushWork(x, schema(), ""); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "you are on master") {
		t.Errorf("master beside main: %+v", a)
	}
}

// In a project of the flow a branch that no card names goes to its own name too, and the answer says so. The default branch
// and the release branch do not.
func TestABranchWithNoCardBesideTheFlow(t *testing.T) {
	x, tree, g := world(t)
	_ = g.Checkout("main")
	put(t, tree, g, state.FlowTool, "the tool of the flow\n")
	b := far(t, g)
	main := b.Refs["main"]
	for _, name := range []string{"provisional/a", "iteration/2"} {
		_ = g.Checkout("main")
		if err := g.CheckoutNew(name); err != nil {
			t.Fatal(err)
		}
		put(t, tree, g, "notes/"+strings.ReplaceAll(name, "/", "-")+".md", "The work.\n")
		a := PushWork(x, schema(), "")
		if a.Kind != cli.Done || b.Refs[name] != tipOf(g, name) || b.Refs["main"] != main {
			t.Errorf("%s: %+v, remote %v", name, a, b.Refs)
		}
		if len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "no card names the branch "+name) || strings.Contains(a.Result, "hand the card in") {
			t.Errorf("%s: the answer %+v", name, a)
		}
		if a := PushWork(x, schema(), "main"); a.Kind != cli.Refusal || b.Refs["main"] != main {
			t.Errorf("%s into main: %+v", name, a)
		}
	}
	for _, name := range []string{"main", "release"} {
		if name == "main" {
			_ = g.Checkout("main")
		} else if err := g.CheckoutNew(name); err != nil {
			t.Fatal(err)
		}
		put(t, tree, g, "notes/"+name+".md", "The work.\n")
		if a := PushWork(x, schema(), ""); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "only the merge of the flow writes main") || b.Refs[name] == tipOf(g, name) {
			t.Errorf("%s: %+v, remote %v", name, a, b.Refs)
		}
	}
}
