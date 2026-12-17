package hub

import (
	"testing"

	"se/internal/resolve"
)

// TestOutsideThingsNamedByRole: the outside things of the modules (module.yaml) that stand behind a door are named by their role
// (DEC-U67): version control is vcs, the code host with its issues and pull requests is forge. A program that the
// programs door runs by its own name (go, vale, git-cliff, jj) keeps it: its name is how it is called.
func TestOutsideThingsNamedByRole(t *testing.T) {
	var ports struct{ Outside map[string]any } // MOD1.2: the outside things of every module's module.yaml
	ports.Outside = map[string]any{}
	fsys, root := resolve.Builtin()
	ms, err := resolve.Load(fsys, root)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range ms {
		for k, v := range m.Outside {
			ports.Outside[k] = v
		}
	}
	for _, old := range []string{"git", "git-host", "github"} {
		if _, ok := ports.Outside[old]; ok {
			t.Errorf("outside thing %q of a module.yaml is named by a product: name it by its role (DEC-U67)", old)
		}
	}
	for _, want := range []string{"vcs", "forge"} {
		if _, ok := ports.Outside[want]; !ok {
			t.Errorf("no module.yaml has the outside thing %q", want)
		}
	}
}
