package learn

import (
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// E9 behaviour 6: a retro is due when the pushes to dev reach the next multiple of learn.retro_every after the
// retros.
func TestRetroDue(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	for i, msg := range []string{"start", "push a\n\nSE-Push-Dev: 1", "push b\n\nSE-Push-Dev: 2"} {
		_ = tree.Seed("notes/"+string(rune('a'+i))+".md", []byte("x\n"))
		if _, err := g.CommitAll(msg, false); err != nil {
			t.Fatal(err)
		}
	}
	x := sio.IO{Files: tree, VCS: g}
	for every, want := range map[int]bool{2: true, 1: true, 3: false, 0: false} {
		if due, err := RetroDue(x, every); due != want || err != nil {
			t.Errorf("every %d: %v %v", every, due, err)
		}
	}
	_ = tree.Seed(retrosDir+"/0001-retro.md", []byte("x\n"))
	if due, _ := RetroDue(x, 2); due {
		t.Error("due after one retro at 2 pushes")
	}
}

// Finding 7 of the wave 2 review (C31, C39, CR-6 E9): the person's retro reads every chat of the project since the
// last retro, not the caller's chat; with none since then it is refused with the harness's answer.
func TestRetroReadsEveryChatSinceTheLastRetro(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	g.Clock = clock.NewFake(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	_ = tree.Seed(retrosDir+"/0001-retro.md", []byte("x\n"))
	if _, err := g.CommitAll("retro 1", false); err != nil {
		t.Fatal(err)
	}
	h := harness.NewFake(nil)
	x := sio.IO{Files: tree, VCS: g, Harness: h, Env: map[string]string{}, Programs: programs.NewFake(), Clock: g.Clock}
	h.Chats["old"] = []string{`{"type":"user","timestamp":"2026-11-30T10:00:00Z"}`}
	if a := Retro(x, []string{"claude"}, 20, nil, cli.Term{}); a.Kind != cli.Done || !strings.Contains(a.Result, "\nread 0 chats") ||
		!strings.Contains(a.Warnings[0].Cause, "no session log") { // UC9 f1: the retro names the missing log and works from the rest
		t.Fatalf("only a chat before the last retro: %+v", a)
	}
	h.Chats["c1"] = []string{`{"type":"user","timestamp":"2026-12-08T10:00:00Z"}`}
	h.Chats["c2"] = []string{`{"type":"user","timestamp":"2026-12-08T11:00:00Z"}`}
	a := Retro(x, []string{"claude"}, 20, nil, cli.Term{})
	if a.Kind != cli.Done || !strings.Contains(a.Result, "\nread 2 chats, 2 transcript entries since the last retro (2026-12-01") {
		t.Fatalf("two chats since the last retro, no chat of the caller: %+v", a)
	}
	if !slices.ContainsFunc(a.Warnings, func(n cli.Note) bool {
		return strings.Contains(n.Cause, "the retro does not do these parts yet") && n.Remedy == "do the parts you need by hand"
	}) {
		t.Errorf("the rest of the retro: %+v", a.Warnings)
	}
}

// E9 behaviour 7 (C31, C39 error 2): with Copilot as the harness, a retro with no OpenTelemetry file export is
// refused with the harness's answer, which names the setting; reading an export is not built.
func TestRetroCopilotExport(t *testing.T) {
	h := harness.NewFake(nil)
	x := sio.IO{Harness: h, Env: map[string]string{"COPILOT_OTEL_FILE_EXPORTER_PATH": "/tmp/otel.jsonl"}}
	if a := Retro(x, []string{"copilot"}, 20, nil, cli.Term{}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "OpenTelemetry") {
		t.Fatalf("no export file: %+v", a)
	}
	h.Exports["/tmp/otel.jsonl"] = true
	if a := Retro(x, []string{"copilot"}, 20, nil, cli.Term{}); a.Kind != cli.NotBuilt {
		t.Fatalf("an export file: %+v", a)
	}
}

// Finding 17 of the wave 4 review (C31): with Claude Code and Copilot both found, the retro reads Claude Code's
// chats and says why Copilot's are left out: no export (the harness module's answer names the setting), or an
// export SE does not read yet.
func TestRetroNamesCopilotLeftOut(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	h := harness.NewFake(nil)
	h.Chats["c1"] = []string{`{"type":"user","timestamp":"2026-12-08T10:00:00Z"}`}
	x := sio.IO{Files: tree, VCS: g, Harness: h, Env: map[string]string{"COPILOT_OTEL_FILE_EXPORTER_PATH": "/tmp/otel.jsonl"}}
	a := Retro(x, []string{"claude", "copilot"}, 20, nil, cli.Term{})
	if a.Kind != cli.Done || !slices.ContainsFunc(a.Warnings, func(n cli.Note) bool {
		return strings.Contains(n.Cause, "Copilot chats left out") && strings.Contains(n.Cause, "OpenTelemetry")
	}) {
		t.Fatalf("no export: %+v", a)
	}
	h.Exports["/tmp/otel.jsonl"] = true
	a = Retro(x, []string{"claude", "copilot"}, 20, nil, cli.Term{})
	if a.Kind != cli.Done || !slices.ContainsFunc(a.Warnings, func(n cli.Note) bool {
		return strings.Contains(n.Cause, "Copilot chats left out") && strings.Contains(n.Cause, "OpenTelemetry") &&
			n.Remedy == "review Copilot's chats by hand"
	}) {
		t.Fatalf("an export: %+v", a)
	}
}

// Finding 15 of the wave 4 review (C25 use 4, CR-8 H4): a new chat's session start logs the harness version
// "unknown"; the retro reads the versions from the transcripts.
func TestRetroReadsTheHarnessVersions(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	h := harness.NewFake(nil)
	x := sio.IO{Files: tree, VCS: g, Harness: h, Env: map[string]string{}}
	h.Chats["c1"] = []string{`{"type":"user","timestamp":"2026-12-08T10:00:00Z","version":"2.1.3"}`}
	h.Chats["c2"] = []string{`{"type":"user","timestamp":"2026-12-08T11:00:00Z","version":"2.1.4"}`}
	h.Chats["c3"] = []string{`{"type":"user","timestamp":"2026-12-08T12:00:00Z"}`}
	if a := Retro(x, []string{"claude"}, 20, nil, cli.Term{}); a.Kind != cli.Done || !strings.Contains(a.Result, "; harness versions: 2.1.3, 2.1.4, unknown") {
		t.Fatalf("%+v", a)
	}
}

// C32 use 5, F15: a release stopped by a failed suite-only test (the op-log detail suite-only=<ids> of
// se push release) makes the next retro an overhaul, whatever its number.
func TestRetroOverhaulAfterSuiteOnlyFailure(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	h := harness.NewFake(nil)
	h.Chats["c1"] = []string{`{"type":"user","timestamp":"2026-12-08T10:00:00Z"}`}
	x := sio.IO{Files: tree, VCS: g, Harness: h, Env: map[string]string{}, Clock: clock.NewFake(time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)),
		Programs: programs.NewFake()}
	if a := Retro(x, []string{"claude"}, 20, nil, cli.Term{}); strings.Contains(a.Result, "overhaul") {
		t.Fatalf("retro 1: %+v", a)
	}
	if _, err := Log(x, "cli", "se push release", "refused", "suite-only=calc.TestEndToEnd"); err != nil {
		t.Fatal(err)
	}
	if a := Retro(x, []string{"claude"}, 20, nil, cli.Term{}); !strings.Contains(a.Result, "\noverhaul: switch off") {
		t.Fatalf("after the failed suite-only test: %+v", a)
	}
}

// F22, C31: the retro removes each branch whose work the default branch holds; never the default branch or the
// branch checked out. It asks for each other branch (CR-13 #833): yes deletes it, no or no answer keeps it.
func TestRetroRemovesLeftoverBranches(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	commit := func(p, text string) {
		_ = tree.Seed(p, []byte(text))
		if _, err := g.CommitAll(p, false); err != nil {
			t.Fatal(err)
		}
	}
	commit("a.md", "a\n")
	for _, b := range []string{"done", "live"} {
		_ = g.CheckoutNew(b)
		commit(b+".md", b+"\n")
		_ = g.Checkout("main")
	}
	commit("done.md", "done\n") // the work of done reached main
	_ = g.CheckoutNew("here")   // no work of its own, but checked out
	h := harness.NewFake(nil)
	h.Chats["c1"] = []string{`{"type":"user","timestamp":"2026-12-08T10:00:00Z"}`}
	x := sio.IO{Files: tree, VCS: g, Harness: h, Env: map[string]string{}, Clock: clock.NewFake(time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)),
		Programs: programs.NewFake()}
	var out strings.Builder
	a := Retro(x, []string{"claude"}, 20, nil, cli.Term{Out: &out}) // no answer (an agent's call): kept
	if !strings.Contains(a.Result, "\nremoved: branch done\n") || !strings.Contains(a.Result, "\nkept: branch live (1 commit not on main)\n") ||
		strings.Contains(a.Result, "branch here") || strings.Contains(a.Result, "branch main") {
		t.Fatalf("%+v", a)
	}
	if !strings.Contains(out.String(), "branch live: 1 commit not on main, last commit 2026-") ||
		!strings.Contains(out.String(), "Delete branch live? [y/N]") {
		t.Fatalf("asked %q", out.String())
	}
	if bs, _ := g.Branches(); !slices.Equal(bs, []string{"here", "live", "main"}) {
		t.Fatalf("branches %v", bs)
	}
	// CR-13 #833: yes deletes a branch with work the default branch does not hold.
	a = Retro(x, []string{"claude"}, 20, nil, cli.Term{In: strings.NewReader("y\n"), Out: &out})
	if !strings.Contains(a.Result, "\nremoved: branch live (1 commit not on main)\n") {
		t.Fatalf("%+v", a)
	}
	if bs, _ := g.Branches(); !slices.Equal(bs, []string{"here", "main"}) {
		t.Fatalf("branches %v", bs)
	}
}
