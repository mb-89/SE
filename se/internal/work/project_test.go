package work

import (
	"os"
	"path/filepath"
	"testing"

	"se/internal/msg"
)

// settings writes settings/effective with the project's name, as the settings element does.
func (x *bus) settings(name string) {
	x.t.Helper()
	ms := []msg.Message{
		&msg.Settings{Type: "settings", V: msg.Version("settings"), Key: "project.name", Value: name,
			Source: "project", By: "se"},
	}
	if err := x.port("settings").Write("settings/effective", ms...); err != nil {
		x.t.Fatal(err)
	}
}

// values gives the values of work/state.
func (x *bus) values() map[string]any {
	x.t.Helper()
	v, err := x.shell.Read("work/state")
	if err != nil || !v.Provided || len(v.Messages) != 1 {
		x.t.Fatalf("work/state: %+v, %v", v, err)
	}
	return v.Messages[0].(*msg.State).Values
}

// WQ1.6 P1, WQ1.8: in SE's own project, work/state names the project from settings/effective, names no iteration,
// and holds the step states.
func TestWorkStateNamesTheProject(t *testing.T) {
	r := newRig(t)
	r.all()
	x := newBus(t, r)
	x.resolved()
	x.settings("brake-test-rig")
	x.start()
	v := x.values()
	if v["project"] != "brake-test-rig" {
		t.Errorf("work/state project %v; want brake-test-rig from settings/effective", v["project"])
	}
	if _, ok := v["iteration"]; ok {
		t.Errorf("work/state iteration %v; want none (WQ1.8)", v["iteration"])
	}
	if _, ok := v["foreign"]; ok {
		t.Errorf("work/state foreign %v in an SE project; want none", v["foreign"])
	}
	if len(x.status()) != 3 {
		t.Errorf("work/state steps %v; want the three step states", x.status())
	}
}

// WQ1.6 P2: a change of settings/effective writes work/state again with the new name.
func TestProjectNameFollowsTheSettings(t *testing.T) {
	r := newRig(t)
	r.all()
	x := newBus(t, r)
	x.resolved()
	x.start()
	if v := x.values(); v["project"] != nil {
		t.Fatalf("project %v with no settings; want none", v["project"])
	}
	x.settings("se")
	if v := x.values(); v["project"] != "se" {
		t.Errorf("project %v after settings/effective changed; want se", v["project"])
	}
}

// WQ1.6 P3: in a foreign project (no se.yaml, DEC-U13), the writer derives no states: work/state names the
// foreign project by its folder, holds no steps and no project, and the module asks no version control.
func TestForeignProjectDerivesNoStates(t *testing.T) {
	r := newRig(t)
	r.all()
	if err := r.tree.Remove("se.yaml", "settings"); err != nil {
		t.Fatal(err)
	}
	x := newBus(t, r)
	x.m.Folder = "their-repo"
	x.resolved()
	x.settings("ignored")
	calls := x.vcCalls
	x.start()
	v := x.values()
	if v["foreign"] != "their-repo" {
		t.Errorf("work/state foreign %v; want their-repo", v["foreign"])
	}
	for _, k := range []string{"steps", "step", "out_of_date", "project", "iteration"} {
		if _, ok := v[k]; ok {
			t.Errorf("work/state %s %v in a foreign project; want none", k, v[k])
		}
	}
	if x.vcCalls != calls {
		t.Errorf("the module called vc/read %d times in a foreign project; want none", x.vcCalls-calls)
	}
}

// WQ1.7: in a foreign project next/get names the project's folder and the remedy, not "not derived yet".
func TestNextNamesAForeignProject(t *testing.T) {
	r := newRig(t)
	if err := r.tree.Remove("se.yaml", "settings"); err != nil {
		t.Fatal(err)
	}
	x := newBus(t, r)
	x.m.Folder = "their-repo"
	x.resolved()
	x.start()
	want := "foreign: their-repo is no SE project: SE keeps no state here\nremedy: se new makes this repository an SE project"
	if got := x.ask(); got != want {
		t.Errorf("next/get gave %q; want %q", got, want)
	}
}

// C13: a se.yaml with only the section of another tool makes no SE project.
func TestAnotherToolsSeYamlIsForeign(t *testing.T) {
	r := newRig(t)
	if err := r.tree.Seed("se.yaml", []byte("runme:\n  run: node $here/x.js\n")); err != nil {
		t.Fatal(err)
	}
	x := newBus(t, r)
	x.m.Folder = "their-repo"
	x.start()
	if v := x.values(); v["foreign"] != "their-repo" || v["steps"] != nil {
		t.Errorf("work/state %v; want the foreign project their-repo with no steps", v)
	}
}

// C13: the queue part reads the plan of an SE project only.
func TestTheQueueReadsTheMark(t *testing.T) {
	for text, want := range map[string]bool{"project:\n  name: x\n": true, "steps: {}\n": true, "runme:\n  run: x\n": false} {
		top := t.TempDir()
		if err := os.WriteFile(filepath.Join(top, "se.yaml"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := isProject(top); got != want {
			t.Errorf("%q: isProject %v", text, got)
		}
	}
}
