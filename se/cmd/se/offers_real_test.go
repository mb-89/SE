package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/resolve"
	"se/internal/testkit/offers"
)

// SE offers only what works (TestOffersAnswer), here of the built programs: every request has its answerer (SE_REAL=1).
func TestRealOffersAnswer(t *testing.T) {
	d := startWorld(t)
	d.commit(t)
	free, port := listen(t)
	free.Close()
	d.door(t, port)
	for i := 0; i < 60 && offers.DeadEnd().MatchString(d.run("", d.se, "next")); i++ { // the daemon starts its module host
		<-clock.Real{}.After(500 * time.Millisecond)
	}
	check := func(o offers.Offer, got string) {
		t.Helper()
		t.Logf("%s: %q", o.Name, got[:min(len(got), 160)])
		if got == "" || offers.DeadEnd().MatchString(got) {
			t.Errorf("%s is offered and nothing answers it: %q", o.Name, got)
		}
	}
	for _, o := range offers.Of(t, resolve.PlaceShell) {
		if o.Tool.Name == "showcase" { // it starts the agent of this machine; the smoke test of the stories has a stand-in for it
			continue
		}
		check(o, d.run("", d.se, o.Words()...))
	}
	tools := offers.Of(t, resolve.PlaceTool)
	lines := strings.Split(strings.TrimSpace(d.run(offers.Calls(t, tools), d.se, "mcp")), "\n")
	if len(lines) != len(tools) {
		t.Fatalf("%d answers for %d tools: %q", len(lines), len(tools), lines)
	}
	for i, o := range tools {
		check(o, lines[i])
	}
	hook := d.build(t, "se-hook")
	for _, o := range offers.Of(t, resolve.PlaceSession) {
		if o.Tool.NeedsAgent {
			offers.ViaAgent(t, o)
			continue
		}
		ev, err := json.Marshal(map[string]any{"session_id": "s-1", "hook_event_name": "UserPromptExpansion", "cwd": d.proj,
			"command_name": "se:" + o.Tool.Name, "command_args": strings.Join(o.Words()[len(strings.Fields(o.Tool.Name)):], " ")})
		if err != nil {
			t.Fatal(err)
		}
		check(o, d.run(string(ev), hook, "--harness", "claude"))
	}
	// The retro took the note of the shell; the note that the person typed after it is open.
	if got := d.run("", d.se, "status"); !strings.Contains(got, " N 1 ") {
		t.Errorf("se note answers and se status does not count it: %q", got)
	}
	d.proj = t.TempDir() // se new makes a project of an empty folder, and refuses a project
	if err := os.WriteFile(filepath.Join(d.home, ".gitconfig"), []byte("[user]\n\tname = t\n\temail = t@example.com\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got := d.run("", d.se, "new", "demo")
	if _, err := os.Stat(filepath.Join(d.proj, "se.yaml")); err != nil {
		t.Errorf("se new demo made no project: %v: %q", err, got)
	}
}
