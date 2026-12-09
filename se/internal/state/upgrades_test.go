package state

import (
	"strings"
	"testing"

	"se/internal/io/releases"

	sio "se/internal/io"
)

// C21 use 9 (CR-11 K5): the session start asks E1 for pending upgrades and names them; none on offer, no line.
func TestStartNamesUpgrades(t *testing.T) {
	x, tree, _ := project(t, "work")
	x.Install, tree.Install = "/h/.se", "/h/.se"
	if err := tree.Seed("/h/.se/apm.lock", []byte(`{"format": "apm-lock/1", "se": "7.2.0", "components": {}, "files": {}}`)); err != nil {
		t.Fatal(err)
	}
	ev := sio.Event{Chat: "c1", Dialect: "claude", Kind: "session-start"}
	x.Releases = releases.NewFake([]string{"7.2.0", "7.3.0"}, nil)
	if a := Start(x, schema, ev); !strings.Contains(a.Result, "\nupgrades: se 7.2.0 -> 7.3.0; run RUNME setup upgrade") {
		t.Fatalf("got %q", a.Result)
	}
	x.Releases = releases.NewFake(nil, nil)
	if a := Start(x, schema, ev); strings.Contains(a.Result, "upgrades") {
		t.Fatalf("got %q", a.Result)
	}
	x.Releases = nil
	if a := Start(x, schema, ev); strings.Contains(a.Result, "upgrades") {
		t.Fatalf("got %q", a.Result)
	}
}
