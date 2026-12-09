package learn

import (
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/git"
	"se/internal/io/harness"
)

// E9 behaviour 6: a retro is due when the landings reach the next multiple of learn.retro_every after the retros.
func TestRetroDue(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Default()})
	g := git.NewFake(tree)
	g.Init("main")
	for i, msg := range []string{"start", "land: a\n\nSE-Landing: 1", "land: b\n\nSE-Landing: 2"} {
		_ = tree.Seed("notes/"+string(rune('a'+i))+".md", []byte("x\n"))
		if _, err := g.CommitAll(msg, false); err != nil {
			t.Fatal(err)
		}
	}
	x := sio.IO{Files: tree, Git: g}
	for every, want := range map[int]bool{2: true, 1: true, 3: false, 0: false} {
		if n, due, err := RetroDue(x, every); n != 2 || due != want || err != nil {
			t.Errorf("every %d: %d %v %v", every, n, due, err)
		}
	}
	_ = tree.Seed(retrosDir+"/0001-retro.md", []byte("x\n"))
	if _, due, _ := RetroDue(x, 2); due {
		t.Error("due after one retro at 2 landings")
	}
}

// Finding 7 of the wave 2 review (C31, C39, CR-6 E9): the person's retro reads every chat of the project since the
// last retro, not the caller's chat; with none since then it is refused with the harness's answer.
func TestRetroReadsEveryChatSinceTheLastRetro(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Default()})
	g := git.NewFake(tree)
	g.Init("main")
	g.Clock = clock.NewFake(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC))
	_ = tree.Seed(retrosDir+"/0001-retro.md", []byte("x\n"))
	if _, err := g.CommitAll("retro 1", false); err != nil {
		t.Fatal(err)
	}
	h := harness.NewFake(nil)
	x := sio.IO{Files: tree, Git: g, Harness: h, Env: map[string]string{}}
	h.Chats["old"] = []string{`{"type":"user","timestamp":"2026-11-30T10:00:00Z"}`}
	if a := Retro(x, []string{"claude"}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "no session log") {
		t.Fatalf("only a chat before the last retro: %+v", a)
	}
	h.Chats["c1"] = []string{`{"type":"user","timestamp":"2026-12-08T10:00:00Z"}`}
	h.Chats["c2"] = []string{`{"type":"user","timestamp":"2026-12-08T11:00:00Z"}`}
	a := Retro(x, []string{"claude"})
	if a.Kind != cli.Done || !strings.HasPrefix(a.Result, "retro 2: 2 chats, 2 transcript entries since the last retro (2026-12-01") {
		t.Fatalf("two chats since the last retro, no chat of the caller: %+v", a)
	}
	if len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "not implemented") {
		t.Errorf("the rest of the retro: %+v", a.Warnings)
	}
}

// E9 behaviour 7 (C31, C39 error 2): with Copilot as the harness, a retro with no OpenTelemetry file export is
// refused with the harness's answer, which names the setting; reading an export is not built.
func TestRetroCopilotExport(t *testing.T) {
	h := harness.NewFake(nil)
	x := sio.IO{Harness: h, Env: map[string]string{"COPILOT_OTEL_FILE_EXPORTER_PATH": "/tmp/otel.jsonl"}}
	if a := Retro(x, []string{"copilot"}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "OpenTelemetry") {
		t.Fatalf("no export file: %+v", a)
	}
	h.Exports["/tmp/otel.jsonl"] = true
	if a := Retro(x, []string{"copilot"}); a.Kind != cli.NotBuilt {
		t.Fatalf("an export file: %+v", a)
	}
}
