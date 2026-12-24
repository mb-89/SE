package app

import (
	"maps"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/work"
)

// The daemon keeps work/state, so the first se status of a project shows the counts, with no se next before it and no
// chat open.
func TestStatusNeedsNoNext(t *testing.T) {
	x, _ := world(t, true)
	daemon(t, x)
	if v := workState(t, x); v["steps"] == nil {
		t.Fatalf("work/state before any command: %v; want the states of the steps", v)
	}
	if code, out, errs := run(x, "", "status"); code != 0 || strings.Contains(errs, "work/state is missing") {
		t.Errorf("se status: %d %q %q", code, out, errs)
	}
}

// WQ1.2, contract case "se next": the shell runs the Work module for its ask. In a new SE project the first step
// of the installed process has no checkpoint, so it is next. Two asks give the same text, and change nothing.
func TestSeNext(t *testing.T) {
	x, tree := world(t, true)
	daemon(t, x)
	defer answering(t, x)()
	shared := func() int { // .se/results/ is the place of the checks, which run beside it, and .se/op.log names each run (F22.g)
		got := tree.Snapshot()
		maps.DeleteFunc(got, func(p string, _ []byte) bool { return strings.HasPrefix(p, ".se/results/") || p == ".se/op.log" })
		return len(got)
	}
	before := shared()
	code, out, errs := run(x, "", "next")
	if code != 0 || !strings.HasPrefix(out, "next: ") || !strings.Contains(out, "no checkpoint yet") {
		t.Fatalf("se next: %d %q %q", code, out, errs)
	}
	_, again, _ := run(x, "", "next")
	if again != out {
		t.Fatalf("the second ask gave %q, the first %q", again, out)
	}
	if got := shared(); got != before {
		t.Fatalf("se next changed the files: %d, before %d", got, before)
	}
}

// WQ1.2, contract case "/se:next in story 3": the agent's tool se_next reaches the Work module through se mcp.
func TestNextTool(t *testing.T) {
	x := hubWorld(t)
	daemon(t, x)
	text, isErr := callTool(t, x, "se_next", "{}")
	if isErr || !strings.HasPrefix(text, "next: ") {
		t.Fatalf("se_next: %q, error %v", text, isErr)
	}
}

// WQ1.6, WQ1.8, live host: se next runs the Work module, which reads the project's name from se.yaml through
// settings/effective; se status then names the project and its next step, and no iteration (WQ1.8).
func TestStatusNamesTheProject(t *testing.T) {
	x, tree := world(t, true)
	if err := tree.Write("se.yaml", []byte("project:\n  name: brake-test-rig\n"), "settings"); err != nil {
		t.Fatal(err)
	}
	daemon(t, x)
	defer answering(t, x)()
	if code, out, errs := run(x, "", "next"); code != 0 {
		t.Fatalf("se next: %d %q %q", code, out, errs)
	}
	code, out, errs := run(x, "", "status")
	if code != 0 || !strings.HasPrefix(out, "brake-test-rig, step kickoff: ") {
		t.Errorf("se status: %d %q %q; want the line to start with the project and its next step", code, out, errs)
	}
}

// WQ1.6, live host: in a foreign repository (no se.yaml) se status says so and names the folder's project.
func TestStatusSaysForeign(t *testing.T) {
	x, _ := world(t, false)
	x.Dir = "/work/their-repo"
	defer answering(t, x)()
	t.Cleanup(work.Start(x.Dir, x.Files, process.Source{}, busOf(t, x)))
	if code, out, errs := run(x, "", "next"); code == 1 {
		t.Fatalf("se next: %d %q %q", code, out, errs)
	}
	if v := workState(t, x); v["foreign"] != "their-repo" {
		t.Errorf("work/state foreign %v; want their-repo", v["foreign"])
	}
}

// workState gives the values of work/state on the hub of x, as the shell reads them.
func workState(t *testing.T, x sio.IO) map[string]any {
	t.Helper()
	p, err := x.Hub.Port("shell")
	if err != nil {
		t.Fatal(err)
	}
	v, err := p.Read("work/state")
	if err != nil || !v.Provided || len(v.Messages) != 1 {
		t.Fatalf("work/state: %+v, %v", v, err)
	}
	return v.Messages[0].(*msg.State).Values
}

// AB5.5 (found on the live path): the settings schema of the session start knows every parameter of the built-in
// manifests, so a project setting such as project.name (WQ1.6) is no "no setting" line at the start.
func TestSchemaKnowsTheManifestParameters(t *testing.T) {
	s := schema()
	for _, k := range []string{"project.name", "plan.deadline"} {
		if _, ok := s[k]; !ok {
			t.Errorf("the settings schema has no %s; want every parameter of the built-in manifests", k)
		}
	}
	for k := range s {
		if strings.Contains(k, "iteration") {
			t.Errorf("the settings schema has %s; want no iteration (WQ1.8: SE names versions)", k)
		}
	}
}

// A file that changed and is not committed yet makes its step the next one: each ask reads the files anew.
func TestNextSeesAFileThatIsNotCommitted(t *testing.T) {
	x, write, _ := small(t)
	write("docs/need.md", goodNeed)
	run(x, "", "need")
	daemon(t, x)
	if code, out, errs := run(x, "", "next"); code != 0 || !strings.HasPrefix(out, "next: shape: ") {
		t.Fatalf("se next: %d %q %q", code, out, errs)
	}
	write("docs/need.md", goodNeed+"\nOne more line.\n")
	if code, out, errs := run(x, "", "next"); code != 0 || !strings.HasPrefix(out, "next: need: ") {
		t.Errorf("after the edit: %d %q %q; want the need", code, out, errs)
	}
}
