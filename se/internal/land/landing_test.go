package land

import (
	"strings"
	"testing"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/programs"
	"se/internal/state"
)

// F26.a: work reaches the branch that it lands in, whoever pushes it, unless an error or a critical finding is open anywhere in the
// joined state. The refusal counts both and names them. A push of the own branch looks only at what it changes.
func TestLandingStopsAtEachOpenError(t *testing.T) {
	x, tree, g := world(t)
	put(t, tree, g, "notes/w.md", "More.\n")
	b := far(t, g)
	main := b.Refs["main"]
	given(t, x, api.Finding{Rule: "chk-029", Path: "a.md", Severity: "error", Cause: "c", Remedy: "r"},
		api.Finding{Rule: "chk-029", Path: "b.md", Severity: "error", Cause: "c", Remedy: "r"},
		api.Finding{Rule: "chk-035", Path: "b.md", Severity: "warning", Cause: "c", Remedy: "r"})
	if a := PushWork(x, schema(), ""); a.Kind != cli.Done {
		t.Errorf("the own branch: %+v; want it pushed", a)
	}
	a := PushWork(x, schema(), "main")
	if a.Kind != cli.Refusal || !strings.HasSuffix(a.Note.Cause, "2 errors stop the push into main: 0 critical, 2 error (chk-029)") || b.Refs["main"] != main {
		t.Errorf("into main: %+v; want the count and the names", a)
	}
	given(t, x, api.Finding{Rule: "chk-029", Path: "a.md"}, api.Finding{Rule: "chk-029", Path: "b.md"})
	if a := PushWork(x, schema(), "main"); a.Kind != cli.Done || b.Refs["main"] == main {
		t.Errorf("with a warning alone: %+v; want it landed", a)
	}
}

// F26.a, F51.a: an agent lowers a check for its own work. For the branch that work lands in, the level before it counts, and the
// answer names the check and who lowered it. What the person set counts.
func TestALevelThatAnAgentLoweredOpensNoLanding(t *testing.T) {
	entry := func(value, by string) string {
		return "rule.chk-029.level: {value: \"" + value + "\", why: a try, by: " + by + ", was: error, at: \"2026-12-08T00:00:00Z\"}\n"
	}
	for _, c := range []struct {
		name, settings, records string
		lands                   bool
		says                    []string
	}{
		{"an agent, to warning", entry("warning", "agent"), "", false, []string{"error chk-029 in ch6/contracts.json", "rule.chk-029.level was error, an agent changed it", "it counts as error here"}},
		{"an agent, off", entry("off", "agent"), "", false, []string{"error chk-029 in ch6/contracts.json", "rule.chk-029.level was error, an agent changed it"}},
		{"the person", entry("warning", "person"), "", true, nil},
		{"two steps of an agent", "rule.chk-029.level: \"info\"\n",
			`{"no":1,"by":"agent","in":"se.yaml","key":"rule.chk-029.level","was":"error","value":"warning"}` + "\n" +
				`{"no":2,"by":"agent","in":"se.yaml","key":"rule.chk-029.level","was":"warning","value":"info"}` + "\n", false,
			[]string{"rule.chk-029.level was error, an agent changed it (#1)"}},
		{"off by one switch for all", "rule.all.on: {value: false, why: a try, by: agent, was: true, at: \"2026-12-08T00:00:00Z\"}\n", "", false, []string{"rule.all.on was true"}},
		{"the same twice, with the first value", "rule.chk-029.on: {value: false, why: a try, by: agent, was: true, at: \"2026-12-08T00:00:00Z\"}\n", "", false, []string{"rule.chk-029.on was true"}},
		{"by hand, with no record", "rule.chk-029.level: \"info\"\n", "", false, []string{"rule.chk-029.level was error, somebody changed it"}},
		{"the person after the agent", "rule.chk-029.level: \"info\"\n",
			`{"no":1,"by":"agent","in":"se.yaml","key":"rule.chk-029.level","was":"error","value":"warning"}` + "\n" +
				`{"no":2,"by":"person","in":"se.yaml","key":"rule.chk-029.level","was":"warning","value":"info"}` + "\n", true, nil},
		{"a change by hand", "rule.chk-029.level: \"info\"\n",
			`{"no":1,"by":"hand","in":"se.yaml","key":"rule.chk-029.level","was":"error","value":"info"}` + "\n", false,
			[]string{"somebody changed it past the commands of SE (#1)"}},
	} {
		x, tree, g := world(t)
		put(t, tree, g, "se.yaml", c.settings)
		put(t, tree, g, "ch6/contracts.json", noUsers)
		if c.records != "" {
			_ = tree.Seed(".se/sessions/changes.jsonl", []byte(c.records))
		}
		b := far(t, g)
		main := b.Refs["main"]
		if a := PushWork(x, schema(), ""); a.Kind != cli.Done {
			t.Errorf("%s: the own branch: %+v; want it pushed", c.name, a)
		}
		a := PushWork(x, schema(), "main")
		if (a.Kind == cli.Done) != c.lands || (b.Refs["main"] != main) != c.lands {
			t.Errorf("%s: %+v; want it landed: %v", c.name, a, c.lands)
		}
		for _, want := range c.says {
			if !strings.Contains(a.Note.Cause+a.Note.Remedy+said(a), want) {
				t.Errorf("%s: %s; want %q", c.name, a.Note.Cause+a.Note.Remedy+said(a), want)
			}
		}
	}
}

// A release reads the project alone, and an agent opens it no more than a landing.
func TestALevelThatAnAgentLoweredOpensNoRelease(t *testing.T) {
	for _, value := range []string{"info", "off"} {
		x, tree, g, _ := releaseWorld(t)
		put(t, tree, g, "se.yaml", "rule.chk-029.level: {value: \""+value+"\", why: a try, by: agent, was: error, at: \"2026-12-08T00:00:00Z\"}\n")
		put(t, tree, g, "ch6/contracts.json", noUsers)
		a, _ := release(x, "y\n")
		if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause+a.Note.Remedy+said(a), "chk-029") || !strings.Contains(a.Note.Cause+a.Note.Remedy+said(a), "an agent changed it") {
			t.Errorf("%s: %+v; want a refusal that names the check and who lowered it", value, a)
		}
		if tags, _ := g.Tags(); len(tags) != 0 {
			t.Errorf("%s: tags %v", value, tags)
		}
	}
}

// F26.a: on the branch that work lands in, a push is a landing with the same judgement. In a project of the flow the commit says that
// it is provisional, for SE knows of no yes there.
func TestALandingInAProjectOfTheFlowIsProvisional(t *testing.T) {
	x, tree, g := world(t)
	_ = g.Checkout("main")
	put(t, tree, g, state.FlowTool, "the tool of the flow\n")
	b := far(t, g)
	if err := g.CheckoutNew("work/12"); err != nil {
		t.Fatal(err)
	}
	put(t, tree, g, "notes/w.md", "The work.\n")
	if a := PushWork(x, schema(), "main"); a.Kind != cli.Done || b.Refs["main"] != tipOf(g, "main") {
		t.Fatalf("%+v; want it landed", a)
	}
	if c, _ := g.Head("main"); !strings.Contains(c.Message, "(provisional: SE knows of no yes of the person)") {
		t.Errorf("the commit says %q", c.Message)
	}
}

// Finding of the second reader: an open test failure that an agent lowered to a warning stops the landing still.
func TestALoweredTestFailureStopsTheLanding(t *testing.T) {
	x, tree, g := world(t)
	_ = g.Checkout("main")
	put(t, tree, g, "test_a.py", "def test_a(): pass\n")
	far(t, g)
	_ = g.Checkout("work")
	given(t, x, api.Finding{Rule: "chk-034", Path: "test_a.py", Severity: "error", Cause: "TestA fails", Remedy: "r"})
	put(t, tree, g, "se.yaml", "rule.chk-034.level: {value: warning, why: a try, by: agent, was: error, at: \"2026-12-08T00:00:00Z\"}\n")
	if a := PushWork(x, schema(), "main"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause+said(a), "chk-034") {
		t.Errorf("%+v; want chk-034 to stop it", a)
	}
}

// A commit made on main here is new to the remote: the landing of a branch that holds it checks its files too.
func TestALandingChecksWhatMainHoldsHere(t *testing.T) {
	x, tree, g := world(t)
	b := far(t, g)
	was := b.Refs["main"]
	_ = g.Checkout("main")
	put(t, tree, g, "docs/handover.md", "# Handover\n")
	if err := g.CheckoutNew("x"); err != nil {
		t.Fatal(err)
	}
	if a := PushWork(x, schema(), "main"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Remedy, "git switch main, then se push") {
		t.Errorf("no commit beside main: %+v", a)
	}
	put(t, tree, g, "c.md", "c\n")
	if a := PushWork(x, schema(), "main"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause+said(a), "handover") || b.Refs["main"] != was {
		t.Errorf("%+v; want the handover to stop it", a)
	}
}

// R4: only se release writes the release branch.
func TestNoPushWritesTheReleaseBranch(t *testing.T) {
	x, tree, g := world(t)
	b := far(t, g)
	if err := g.CheckoutNew("release"); err != nil {
		t.Fatal(err)
	}
	put(t, tree, g, "c.md", "c\n")
	for _, into := range []string{"", "release", "main"} {
		if a := PushWork(x, schema(), into); a.Kind != cli.Refusal || b.Refs["release"] != "" {
			t.Errorf("into %q: %+v, remote %v", into, a, b.Refs)
		}
	}
}

// The first push of a project holds no handover either.
func TestTheFirstPushChecksForAHandover(t *testing.T) {
	x, tree, g := world(t)
	_ = g.Checkout("main")
	put(t, tree, g, "docs/handover.md", "# Handover\n")
	b := g.InitBare("/far")
	if err := g.AddRemote("origin", "/far"); err != nil {
		t.Fatal(err)
	}
	if a := PushWork(x, schema(), ""); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause+said(a), "handover") || b.Refs["main"] != "" {
		t.Errorf("%+v", a)
	}
}

// What stood on main before is a warning for a landing, also when an agent lowered the check meanwhile.
func TestALoweredCheckMakesNoOldFaultNew(t *testing.T) {
	x, tree, g := world(t)
	_ = g.Checkout("main")
	put(t, tree, g, "ch6/contracts.json", noUsers)
	b := far(t, g)
	was := b.Refs["main"]
	if err := g.CheckoutNew("more"); err != nil {
		t.Fatal(err)
	}
	put(t, tree, g, "se.yaml", "rule.chk-029.level: {value: warning, why: a try, by: agent, was: error, at: \"2026-12-08T00:00:00Z\"}\n")
	if a := PushWork(x, schema(), "main"); a.Kind != cli.Done || b.Refs["main"] == was {
		t.Errorf("%+v; want it landed", a)
	}
}

// The test command from before an agent changed it runs for the branch that work lands in, until the person sets it. The first command of an agent
// counts, for nothing stood there, and the answer says who set it.
//
// serves: F26.a, F51.a
func TestATestCommandThatAnAgentChangedCountsAsBefore(t *testing.T) {
	const at = `components: {se: {config: {checks: {tests.command: `
	entry := func(value, by, was string) string {
		return at + "{value: " + value + ", by: " + by + ", why: w, was: \"" + was + "\", at: \"2026-12-01T10:00:00Z\"}}}}}\n"
	}
	for name, c := range map[string]struct{ yaml, runs, says string }{
		"the person's":        {entry("make all", "person", "make old"), "make all", ")"},
		"an agent changed it": {entry("make less", "agent", "make all"), "make all", "; an agent changed it to \"make less\", and the one before counts here"},
		"an agent's first":    {entry("make less", "agent", ""), "make less", "; an agent changed it)"},
	} {
		x, tree, g := world(t)
		put(t, tree, g, "se.yaml", c.yaml)
		var ran []string
		x.Programs.(*programs.Fake).TeachProgram("sh", func(args []string, _ string) sio.Result {
			ran = append(ran, args[len(args)-1])
			return sio.Result{Stdout: "1 test\n"}
		})
		a := Into(x, schema(), "main")
		if a.Kind != cli.Done || len(ran) != 1 || !strings.HasSuffix(ran[0], "\n"+c.runs) || !strings.Contains(a.Result, "tests pass ("+c.runs+c.says) {
			t.Errorf("%s: ran %q: %+v", name, ran, a)
		}
	}
}
