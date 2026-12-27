package app

import (
	"strings"
	"testing"

	"se/internal/checks"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/osdoor"
)

// F1.d: on a system that no release was tested on, the start of a session warns once in a project: the finding stays open, a second
// session adds none, and work goes on.
func TestAnUntestedSystemWarnsOnceInAProject(t *testing.T) {
	x, _ := world(t, true)
	o := osdoor.NewFake("linux")
	o.Version = "Debian 13"
	x.OS = o
	for range 2 {
		a := new(Desk).Answer(x, sio.Event{Kind: "session-start", Dialect: "claude", Chat: "c1", Raw: []byte(`{"source":"startup"}`)})
		if a.Refuse || a.Block {
			t.Errorf("the start does not go on: %+v", a)
		}
		open, err := checks.Open(x)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, f := range open.Findings {
			if f.Rule == string(errid.SystemUntested) && strings.Contains(f.Cause, "Debian 13") && f.Severity == "warning" {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%d open warnings, want 1: %+v", n, open.Findings)
		}
	}
}
