package app

import (
	"errors"
	"strings"
	"testing"

	"se/internal/io/programs"
	"se/internal/msg"
)

// F22.b: se retro in the shell writes the report into the local store and prints its bottom line and its place; it
// is no "not built yet".
func TestRetroCommandWritesTheReport(t *testing.T) {
	x, _ := publishWorld(t, "")
	p := programs.NewFake()
	p.Missing("copilot")
	p.Missing("obs-document")
	x.Programs = p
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
	x, _ := publishWorld(t, "")
	p := programs.NewFake()
	p.Missing("copilot")
	p.Missing("obs-document")
	x.Programs = p
	text, isErr := callTool(t, x, nil, "se_retro", `{"overhaul": true}`)
	if isErr || !strings.Contains(text, "Overhaul #1: ") || !strings.Contains(text, ".se/retros/retro-1/manifest.md") {
		t.Errorf("se_retro: %v %q", isErr, text)
	}
}

// Outside an SE project the retro is refused, and nothing is written.
func TestRetroInAForeignProject(t *testing.T) {
	x, tree := world(t, false)
	_, err := runRetro(x)(&msg.Request{Kind: retroRequest, Actor: "agent"})
	var r *msg.Refusal
	if !errors.As(err, &r) || !strings.Contains(r.Cause, "foreign project") || r.Remedy == "" {
		t.Errorf("%v", err)
	}
	if _, err := tree.List(".se/retros"); err == nil {
		t.Error("a foreign project has a retro")
	}
}
