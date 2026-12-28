package install

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
)

// F1.d: a system is an OS with its version; a bare OS name covers nothing.
func TestTested(t *testing.T) {
	on := []string{"linux Ubuntu 26.04", "windows 10.0", "linux"}
	for _, c := range []struct {
		name, version string
		want          bool
	}{{"linux", "Ubuntu 26.04", true}, {"linux", "ubuntu 26.04", true}, {"linux", "Ubuntu 26.04.1", true}, {"linux", "Ubuntu 26.040", false},
		{"linux", "Ubuntu 26.10", false}, {"linux", "Debian 13", false}, {"linux", "", false}, {"windows", "10.0.26100", true},
		{"windows", "11 24H2", false}, {"darwin", "24.1", false}} {
		if got := Tested(c.name, c.version, on); got != c.want {
			t.Errorf("%s %s: %v, want %v", c.name, c.version, got, c.want)
		}
	}
}

// F1.d, IT3: the release lists the systems its suite ran on, each with its version.
func TestTestedOnListsSystems(t *testing.T) {
	on := TestedOn()
	if len(on) == 0 {
		t.Fatal("the release lists no system")
	}
	for _, s := range on {
		if os, v, ok := strings.Cut(s, " "); !ok || os == "" || v == "" || strings.HasPrefix(s, "#") {
			t.Errorf("%q has no version", s)
		}
	}
}

// F1.d, IT3: on Debian 13 SE warns once and names it; on a listed system and without a door it does not.
func TestUntestedWarnsOnce(t *testing.T) {
	x, o := machine(t)
	kept := []api.Finding{}
	x.Calls = sio.Calls{"E6.open_findings": func(sio.IO, json.RawMessage) (any, error) { return kept, nil }}
	o.Version = "Debian 13"
	got := Untested(x)
	if len(got) != 1 || got[0].Rule != string(errid.SystemUntested) || got[0].Severity != "warning" || !strings.Contains(got[0].Cause, "Debian 13") {
		t.Fatalf("Debian 13: %+v", got)
	}
	kept = got
	if again := Untested(x); len(again) != 0 {
		t.Errorf("a kept warning came again: %+v", again)
	}
	o.Version = "Ubuntu 24.04"
	if got := Untested(x); len(got) != 0 {
		t.Errorf("a listed system warns: %+v", got)
	}
	x.OS = nil
	if got := Untested(x); len(got) != 0 {
		t.Errorf("no door warns: %+v", got)
	}
}

// F1.d: after an update to a release that was tested there, the open warning closes.
func TestATestedSystemClosesItsWarning(t *testing.T) {
	x, _ := machine(t)
	open := api.Finding{Rule: string(errid.SystemUntested), Path: "system/linux Ubuntu 24.04", Severity: "warning"}
	x.Calls = sio.Calls{"E6.open_findings": func(sio.IO, json.RawMessage) (any, error) { return []api.Finding{open}, nil }}
	if got := Untested(x); !slices.Equal(got, []api.Finding{api.Closed(open.Rule, open.Path)}) {
		t.Errorf("%+v; want it closed", got)
	}
}
