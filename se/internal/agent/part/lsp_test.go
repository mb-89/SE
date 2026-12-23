package part

import (
	"os"
	"slices"
	"testing"
	"testing/fstest"

	"se/internal/hub"
	"se/internal/resolve"
)

// MOD1.14 (F44.e): the editor offers what the hub takes, also with a module that this machine has beside SE's own: the values of
// its ports, and the links to them. The hub refuses none of them.
//
// serves: F44.e
func TestTheEditorIsOfferedInstalledModules(t *testing.T) {
	folder := fstest.MapFS{}
	for _, f := range []string{"module.yaml", "contract.cue"} {
		b, err := os.ReadFile("../../module/testdata/echo/" + f)
		if err != nil {
			t.Fatal(err)
		}
		folder["echo/"+f] = &fstest.MapFile{Data: b}
	}
	names, ms, err := catalog(folder)
	if err != nil {
		t.Fatal(err)
	}
	c, err := hub.With(resolve.ReadInstalled(folder))
	if err != nil {
		t.Fatal(err)
	}
	for port, want := range map[string]string{"echo.settings": "settings/effective", "agent.status": "echo.last"} {
		got := resolve.Complete(resolve.Project{}, names, ms, port)
		if !slices.Contains(got, want) {
			t.Errorf("%s is offered %v; want %s too", port, got, want)
		}
		for _, v := range got {
			if _, err := c.ForProject([]byte("components: {se: {connect: {" + port + ": " + v + "}}}\n")); err != nil {
				t.Errorf("%s: %s is offered, and the hub refuses it: %v", port, v, err)
			}
		}
	}
	if _, ms, err := catalog(fstest.MapFS{}); err != nil || slices.ContainsFunc(ms, func(m *resolve.Manifest) bool { return m.Element == "echo" }) {
		t.Errorf("with no such module: %v", err)
	}
}
