package session

import (
	"strings"
	"testing"

	"se/internal/io/releases"

	"se/internal/install"
	sio "se/internal/io"
)

// AB5.7 T4: the session start names no upgrade, no due retro, no changed setting and no handover: the band shows
// the first two (statusbar.Notes), se cfg lists the settings, and se next names the handover.
func TestStartGivesNoNotes(t *testing.T) {
	x, tree, _ := project(t, "work")
	x.Install, tree.Install = "/h/.se", "/h/.se"
	if err := tree.Seed("/h/.se/apm.lock", []byte(`{"format": "apm-lock/1", "se": "`+releases.This()+`", "components": {}, "files": {}}`)); err != nil {
		t.Fatal(err)
	}
	x.Releases = releases.NewFake([]string{releases.This(), "99.0.0"}, nil)
	_ = tree.Seed(handoverPath, []byte("---\nformat: handover/1\n---\n\nNext: 6.1.\n"))
	_ = tree.Seed("se.yaml", []byte("learn.retro_every: 1\nrule.chk-031.level: info\n"))
	a := Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude", Kind: "session-start"}, install.Verify, install.TestedOn())
	for _, w := range []string{"upgrades", "retro due", "project settings changed", "handover"} {
		if strings.Contains(a.Result, w) {
			t.Errorf("the start names %s: %q", w, a.Result)
		}
	}
}
