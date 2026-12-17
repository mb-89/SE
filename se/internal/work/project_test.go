package work

import (
	"testing"

	"se/internal/msg"
)

// settings writes settings/effective with the project's name and iteration, as the settings element does.
func (x *bus) settings(name string, iteration int) {
	x.t.Helper()
	ms := []msg.Message{
		&msg.Settings{Type: "settings", V: msg.Version("settings"), Key: "project.iteration", Value: iteration,
			Source: "project", By: "se"},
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

// WQ1.6 P1: in SE's own project, work/state names the project and its iteration from settings/effective, and
// holds the step states.
func TestWorkStateNamesTheProject(t *testing.T) {
	r := newRig(t)
	r.all()
	x := newBus(t, r)
	x.resolved()
	x.settings("brake-test-rig", 2)
	x.start()
	v := x.values()
	if v["project"] != "brake-test-rig" || v["iteration"] != float64(2) && v["iteration"] != 2 {
		t.Errorf("work/state project %v, iteration %v; want brake-test-rig and 2 from settings/effective", v["project"], v["iteration"])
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
	x.settings("se", 2)
	if v := x.values(); v["project"] != "se" {
		t.Errorf("project %v after settings/effective changed; want se", v["project"])
	}
}

// WQ1.6 P3: in a foreign project (no se.yaml, DEC-U13), the writer derives no states: work/state names the
// foreign project by its folder, holds no steps and no project, and the module asks no version control.
func TestForeignProjectDerivesNoStates(t *testing.T) {
	r := newRig(t)
	r.all()
	if err := r.tree.Remove("se.yaml", "E2 Session and state"); err != nil {
		t.Fatal(err)
	}
	x := newBus(t, r)
	x.m.Folder = "their-repo"
	x.resolved()
	x.settings("ignored", 3)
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
