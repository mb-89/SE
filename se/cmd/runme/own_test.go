package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/vcs"
)

// A removal deletes the folders that own names: they are SE's alone, each called se in a folder of the person, and the installation is
// not among them. A test or development hub has a folder of its own, and a removal beside it takes nothing of the machine.
//
// serves: F17
func TestTheFoldersThatARemovalTakes(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, k := range []string{"XDG_CACHE_HOME", "XDG_CONFIG_HOME", "XDG_STATE_HOME", "XDG_RUNTIME_DIR", "LOCALAPPDATA", "APPDATA"} {
		t.Setenv(k, filepath.Join(home, strings.ToLower(k)))
	}
	t.Setenv(sio.HubDirEnv, "")
	got := own(environment(), home)
	for _, dir := range got {
		rel, err := filepath.Rel(home, dir)
		if err != nil || !filepath.IsLocal(rel) || filepath.Base(rel) != "se" || filepath.Dir(rel) == "." {
			t.Errorf("a removal takes %s", dir)
		}
	}
	if slices.Sort(got); len(slices.Compact(got)) < 2 {
		t.Errorf("a removal leaves the state or the settings: %q", got)
	}
	if got := own(map[string]string{sio.HubDirEnv: home}, home); len(got) > 0 {
		t.Errorf("beside a development hub: %q", got)
	}
}

// se check behind RUNME asks the tests as se itself does.
func TestRunmeHandsInTheCallsOfTheTests(t *testing.T) {
	var opened []*vcs.Real
	x := modules(t.TempDir(), map[string]string{}, &opened)
	for _, name := range []string{"E7.holds", "E7.io_stale", "E7.os_suite"} {
		if x.Calls[name] == nil {
			t.Errorf("%s is missing", name)
		}
	}
}
