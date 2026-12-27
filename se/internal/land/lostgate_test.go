package land

import (
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
)

const (
	gatePlan  = "\ts3: #Step & {name: \"Needs\", owns: [\"ch3/\"]}\n"
	gateThree = "\tG3: #Step & {kind: \"gate\", name: \"Review\", inputs: [\"s3\"], owns: [\"g/\"], holds: [{in: \"g/\", verdict: true}]}\n"
	gateSteps = gatePlan + gateThree
)

// gated is a project whose own process is the steps was on the default branch, at main, and now on the branch.
func gated(t *testing.T, branch, was, now string, flow bool) (x sio.IO, g *vcs.Fake, main string) {
	t.Helper()
	x, tree, g := world(t)
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	commit := func(steps, message string) {
		t.Helper()
		if steps == "" {
			tree.Delete("process/steps.cue")
		} else {
			must(tree.Seed("process/steps.cue", []byte("package model\n\nuses: {\n"+steps+"}\n")))
		}
		_, err := g.CommitAll(message, false)
		must(err)
	}
	must(g.Checkout("main"))
	if flow {
		must(tree.Seed(".flow/flow.html", []byte("the flow tool\n")))
	}
	commit(was, "the process")
	head, err := g.Head("main")
	must(err)
	g.InitBare("/far")
	must(g.AddRemote("origin", "/far"))
	must(g.Push("origin", "main"))
	must(g.CheckoutNew(branch))
	must(tree.Seed("a.md", []byte("a page\n")))
	commit(now, "G3 goes: nobody needs the gate Review") // the word of the agent, which excuses the loss of any other thing
	x.Hub = indexHub(t, x.Files.(*files.Fake), g)
	return x, g, head.ID
}

// F61.d, F64.a: only the person takes a gate away. The push of an agent to the default branch stops, whatever the message of the commit says, and
// that of the person goes. A gate that moves, or gets another name and says so, is no loss, and neither is a new one.
func TestOnlyThePersonTakesAGateAway(t *testing.T) {
	const plain = "\tG3: #Step & {name: \"Review\", inputs: [\"s3\"], owns: [\"g/\"]}\n"
	for name, c := range map[string]struct{ was, now, want string }{
		"a gate taken out":            {gateSteps, gatePlan, "the gate G3 Review is gone from the process"},
		"a gate made a plain step":    {gateSteps, gatePlan + plain, "the gate G3 Review is no gate any more: G3 is a plain step"},
		"a plain step with its name":  {gateSteps, gatePlan + strings.Replace(plain, "G3: #Step & {", "R: #Step & {renamed_from: [\"G3\"], ", 1), "the gate G3 Review is no gate any more: R is a plain step"},
		"a new name that nobody told": {gateSteps, gatePlan + strings.Replace(gateThree, "G3:", "R3:", 1), "the gate G3 Review is gone from the process"},
		"two gates made one": {gateSteps + strings.NewReplacer("G3:", "G4:", "g/", "h/").Replace(gateThree), gatePlan + strings.Replace(gateThree, "inputs", "renamed_from: [\"G4\"], inputs", 1),
			"the gate G4 Review is gone from the process: G3 stands for another gate too"},
		"a process that does not load": {gateSteps, "\tG3: \n", "the process does not load"},
		"the own process goes":         {gateSteps, "", "the gate G3 Review is gone from the process"},

		"a gate moved":      {gateSteps, gateThree + gatePlan, ""},
		"a gate renamed":    {gateSteps, gatePlan + strings.Replace(gateThree, "G3: #Step & {", "R3: #Step & {renamed_from: [\"G3\"], ", 1), ""},
		"a new gate":        {gateSteps, gateSteps + strings.NewReplacer("G3:", "G4:", "g/", "h/").Replace(gateThree), ""},
		"another step":      {gateSteps, strings.Replace(gateSteps, "Needs", "Wishes", 1), ""},
		"no gate was there": {gatePlan, strings.Replace(gatePlan, "Needs", "Wishes", 1), ""},
	} {
		t.Run(name, func(t *testing.T) {
			x, g, main := gated(t, "shorter", c.was, c.now, false)
			says := func(ns []cli.Note) bool {
				return slices.ContainsFunc(ns, func(n cli.Note) bool {
					return strings.Contains(n.Cause, "gate") && (c.want == "" || strings.Contains(n.Cause, c.want))
				})
			}
			if a := asked(x, lineTo(t, x, "shorter", main)); a.Kind != cli.Done || says(a.Warnings) != (c.want != "") {
				t.Errorf("a push of the branch of work: %+v; want a warning: %v", a, c.want != "")
			}
			person := x.Env
			x.Env = map[string]string{harness.SessionVar: "s-1"}
			before, _ := g.Head("origin/main")
			a := Push(x, schema(), "")
			now, _ := g.Head("origin/main")
			switch {
			case c.want == "":
				if a.Kind != cli.Done || says(a.Warnings) || now.ID == before.ID {
					t.Errorf("no loss: %+v", a)
				}
				return
			case a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, c.want) || !strings.Contains(a.Note.Remedy, "terminal of their own") || now.ID != before.ID:
				t.Errorf("the push of an agent: %+v; want it refused with %q", a, c.want)
			}
			if name == "a process that does not load" { // other checks stop it for the person too
				return
			}
			x.Env = person
			if a := Push(x, schema(), ""); a.Kind != cli.Done || !says(a.Warnings) {
				t.Errorf("the push of the person: %+v; want it to go, and to tell the gate", a)
			}
		})
	}
}

// F61.d: on the branch of an issue the push goes, and names the gate: the bless of that issue is the yes. The way of an agent into the default
// branch is closed there for each push (git.flow-merge).
func TestTheBranchOfAnIssueNamesTheGateThatGoes(t *testing.T) {
	x, _, _ := gated(t, "work/12", gateSteps, gatePlan, true)
	x.Env = map[string]string{harness.SessionVar: "s-1"}
	a := PushWork(x, schema(), "")
	i := slices.IndexFunc(a.Warnings, func(n cli.Note) bool { return strings.Contains(n.Cause, "the gate G3 Review is gone from the process") })
	if a.Kind != cli.Done || i < 0 || !strings.Contains(a.Warnings[i].Remedy, "the bless of that issue is the yes") {
		t.Errorf("%+v; want it pushed, with the gate named", a)
	}
}
