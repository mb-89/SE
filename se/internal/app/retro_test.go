package app

import (
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/io/programs"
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

// serves: F22.e
// The person's yes to a proposal gives what its issue must say, in the shell and by the tool; no tracked file changes and
// no program starts.
func TestRetroAcceptChangesNothingTracked(t *testing.T) {
	x := hubWorld(t)
	p := programs.NewFake()
	p.Missing("copilot")
	p.Missing("obs-document")
	x.Programs = p
	defer answering(t, x)()
	if code, _, errs := run(x, "", "retro"); code != 0 {
		t.Fatal(errs)
	}
	before, _ := x.VCS.Changed("HEAD")
	x.Programs = nil
	code, out, errs := run(x, "", "retro", "--accept", "1")
	if code != 0 || !strings.Contains(out, "accepted: proposal 1 of retro 1") || !strings.Contains(out, "se retro --accept 1 --of 1 --issue <number>") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	if text, isErr := callTool(t, x, "se_retro", `{"accept": "1", "of": 1, "issue": 2950}`); isErr || !strings.Contains(text, "Its issue is #2950.") {
		t.Errorf("the tool: %v %q", isErr, text)
	}
	if after, _ := x.VCS.Changed("HEAD"); len(after) != len(before) {
		t.Errorf("Git sees changes: %v, before %v", after, before)
	}
	for _, args := range [][]string{{"retro", "--accept", "99"}, {"retro", "--issue", "5"}, {"retro", "--of", "1"}} {
		if code, _, errs := run(x, "", args...); code != 2 || !strings.Contains(errs, "remedy: ") {
			t.Errorf("%v: %d %q", args, code, errs)
		}
	}
	if a := here(x, "test")["retro/accept"](map[string]any{"proposal": float64(1), "retro": float64(1)}, cli.Term{}); a.Kind != cli.Done || !strings.Contains(a.Result, "#2950") {
		t.Errorf("the request of a page: %+v", a)
	}
}
