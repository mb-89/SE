package state

import (
	"encoding/json"
	"slices"
	"testing"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/io/osdoor"
)

// C25 use 4, F40: on an operating system the installed release was not tested on, the session start runs the OS
// door's suite (E7.os_suite) and reports its finding; on Linux it does not; without a door it goes on.
func TestStartRunsTheOSSuite(t *testing.T) {
	for _, c := range []struct {
		door sio.OS
		runs bool
	}{{osdoor.NewFake("windows"), true}, {osdoor.NewFake("linux"), false}, {nil, false}} {
		x, _, _ := project(t, "work")
		x.OS = c.door
		var asked []string
		x.Calls = sio.Calls{"E7.os_suite": func(_ sio.IO, args json.RawMessage) (any, error) {
			var a struct{ Tested_on []string }
			_ = json.Unmarshal(args, &a)
			asked = a.Tested_on
			return api.Finding{Rule: "chk-044", Path: "os/windows", Severity: "info", Remedy: "none"}, nil
		}}
		a := Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude", Kind: "session-start"})
		got := slices.ContainsFunc(a.Findings, func(f api.Finding) bool { return f.Rule == "chk-044" })
		if got != c.runs || (c.runs && (!slices.Equal(asked, install.TestedOn()))) || a.Kind != cli.Done {
			t.Errorf("%v: findings %+v, asked %v, kind %v", c.door, a.Findings, asked, a.Kind)
		}
	}
}

// Finding 6 of the round 2 review (C25 use 4): the suite's result is kept; a start on an OS that has its chk-044
// does not run the suite again.
func TestStartKeepsTheOSSuiteResult(t *testing.T) {
	x, _, _ := project(t, "work")
	x.OS = osdoor.NewFake("windows")
	runs := 0
	kept := []api.Finding{}
	x.Calls = sio.Calls{
		"E7.os_suite": func(sio.IO, json.RawMessage) (any, error) {
			runs++
			return api.Finding{Rule: "chk-044", Path: "os/windows", Severity: "info", Remedy: "none"}, nil
		},
		"E6.open_findings": func(sio.IO, json.RawMessage) (any, error) { return kept, nil },
	}
	ev := sio.Event{Chat: "c1", Dialect: "claude", Kind: "session-start"}
	Start(x, schema, ev)
	kept = append(kept, api.Finding{Rule: "chk-044", Path: "os/linux", Severity: "info"})
	Start(x, schema, ev)
	if runs != 2 {
		t.Fatalf("runs %d: a result of another OS counts", runs)
	}
	kept = append(kept, api.Finding{Rule: "chk-044", Path: "os/windows", Severity: "warning"})
	if a := Start(x, schema, ev); runs != 2 || a.Kind != cli.Done {
		t.Fatalf("runs %d, %+v", runs, a)
	}
}

// F1.d: a faked system the release does not list warns at start, and work goes on. On a Linux no suite runs: its last step installs a package,
// and the start would wait for it.
func TestStartWarnsOnAnUntestedSystem(t *testing.T) {
	for _, c := range []struct {
		version string
		warns   bool
	}{{"Debian 13", true}, {"Ubuntu 24.04", false}} {
		x, _, _ := project(t, "work")
		o := osdoor.NewFake("linux")
		o.Version = c.version
		x.OS = o
		suite := 0
		x.Calls = sio.Calls{"E7.os_suite": func(sio.IO, json.RawMessage) (any, error) {
			suite++
			return api.Finding{Rule: string(errid.TestOs), Path: "os/linux", Severity: "info", Remedy: "none"}, nil
		}}
		a := Start(x, schema, sio.Event{Chat: "c1", Dialect: "claude", Kind: "session-start"})
		got := slices.ContainsFunc(a.Findings, func(f api.Finding) bool { return f.Rule == string(errid.SystemUntested) })
		if got != c.warns || suite != 0 || a.Kind != cli.Done {
			t.Errorf("%s: findings %+v, %d suites, kind %v", c.version, a.Findings, suite, a.Kind)
		}
	}
}
