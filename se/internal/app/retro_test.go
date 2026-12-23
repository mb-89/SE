package app

import (
	"strings"
	"testing"

	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/state"
)

// F22.b: se retro in the shell writes the report into the local store and prints its bottom line and its place; it
// is no "not built yet".
func TestRetroCommandWritesTheReport(t *testing.T) {
	x := hubWorld(t)
	p := programs.NewFake()
	p.Missing("copilot")
	p.Missing("obs-document")
	x.Programs = p
	defer answering(t, x)()
	code, out, errs := run(x, "", "retro")
	if code != 0 || !strings.Contains(out, "Retro #1: ") || !strings.Contains(out, "report: .se/retros/retro-1/manifest.md") {
		t.Fatalf("se retro: %d %q %q", code, out, errs)
	}
	if b, err := x.Files.Read(".se/retros/retro-1/manifest.md"); err != nil || !strings.Contains(string(b), "SE: Retro #1") {
		t.Errorf("the report: %q %v", b, err)
	}
}

// The agent's se_retro writes the same report.
func TestRetroToolWritesTheReport(t *testing.T) {
	x := hubWorld(t)
	p := programs.NewFake()
	p.Missing("copilot")
	p.Missing("obs-document")
	x.Programs = p
	text, isErr := callTool(t, x, "se_retro", `{"overhaul": true}`)
	if isErr || !strings.Contains(text, "Overhaul #1: ") || !strings.Contains(text, ".se/retros/retro-1/manifest.md") {
		t.Errorf("se_retro: %v %q", isErr, text)
	}
}

// Outside an SE project the retro is refused, and nothing is written.
func TestRetroInAForeignProject(t *testing.T) {
	x, tree := world(t, false)
	if code, _, errs := run(x, "", "retro"); code != 2 || !strings.Contains(errs, "foreign project") || !strings.Contains(errs, "remedy: ") {
		t.Errorf("%d %q", code, errs)
	}
	if _, err := tree.List(".se/retros"); err == nil {
		t.Error("a foreign project has a retro")
	}
}

// F54.e: se scripts and the agent's se_scripts commit the scripts of the scratch folder and give the line for the field
// report.
func TestScriptsCommand(t *testing.T) {
	x := hubWorld(t)
	tree := x.Files.(*files.Fake)
	if err := x.VCS.CheckoutNew("probe"); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed(".se/scratch/a.py", []byte("print(1)\n"))
	if text, isErr := callTool(t, x, "se_scripts", "{}"); isErr || text != "Scripts: `docs/scripts/probe/scripts.md` (1 script)" {
		t.Errorf("se_scripts: %v %q", isErr, text)
	}
	if code, out, errs := run(x, "", "scripts"); code != 0 || out != "no scripts in .se/scratch/\n" {
		t.Errorf("se scripts: %d %q %q", code, out, errs)
	}
	_ = tree.Seed(state.FlowTool, []byte("<html>\n"))
	if _, err := x.VCS.Commit("the flow", nil, []string{state.FlowTool}); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := run(x, "", "scripts"); code != 2 || !strings.Contains(errs, "git switch -c work/<id>") {
		t.Errorf("on a branch of no card: %d %q", code, errs)
	}
}
