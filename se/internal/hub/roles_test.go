package hub

import (
	"testing"

	"gopkg.in/yaml.v3"
)

// TestOutsideThingsNamedByRole: the outside things of ports.yaml that stand behind a door are named by their role
// (DEC-U67): version control is vcs, the code host with its issues and pull requests is forge. A program that the
// programs door runs by its own name (go, vale, git-cliff, jj) keeps it: its name is how it is called.
func TestOutsideThingsNamedByRole(t *testing.T) {
	var ports struct {
		Outside map[string]any `yaml:"outside"`
	}
	c, err := Embedded()
	if err != nil {
		t.Fatal(err)
	}
	if err := yaml.Unmarshal(c.Ports, &ports); err != nil {
		t.Fatal(err)
	}
	for _, old := range []string{"git", "git-host", "github"} {
		if _, ok := ports.Outside[old]; ok {
			t.Errorf("outside thing %q of ports.yaml is named by a product: name it by its role (DEC-U67)", old)
		}
	}
	for _, want := range []string{"vcs", "forge"} {
		if _, ok := ports.Outside[want]; !ok {
			t.Errorf("ports.yaml has no outside thing %q", want)
		}
	}
}
