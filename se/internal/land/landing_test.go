package land

import (
	"strings"
	"testing"

	"se/internal/api"
	"se/internal/cli"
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
		{"an agent, to warning", entry("warning", "agent"), "", false, []string{"error chk-029 in ch6/contracts.json", "error counts: rule.chk-029.level: an agent changed it"}},
		{"an agent, off", entry("off", "agent"), "", false, []string{"the check chk-029 is off, and it was error", "an agent changed it"}},
		{"the person", entry("warning", "person"), "", true, nil},
		{"two steps of an agent", "rule.chk-029.level: \"info\"\n",
			`{"no":1,"by":"agent","in":"se.yaml","key":"rule.chk-029.level","was":"error","value":"warning"}` + "\n" +
				`{"no":2,"by":"agent","in":"se.yaml","key":"rule.chk-029.level","was":"warning","value":"info"}` + "\n", false,
			[]string{"error counts: rule.chk-029.level: an agent changed it (#1)"}},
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
			if !strings.Contains(a.Note.Cause+said(a), want) {
				t.Errorf("%s: %s; want %q", c.name, a.Note.Cause+said(a), want)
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
		if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause+said(a), "chk-029") || !strings.Contains(a.Note.Cause+said(a), "an agent changed it") {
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
