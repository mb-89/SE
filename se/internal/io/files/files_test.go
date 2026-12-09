package files

import "testing"

// CR-9 K4 (C36, Q3): the owner table holds the owned paths of the designs ("owns"), not the folders of SE's own
// code ("code"): a person's file there has no SE owner.
func TestDefaultOwnsNoCodeFolders(t *testing.T) {
	o := Default()
	for _, p := range []string{"install/x.sh", "apm.yml", "apm.lock", "skills/a.md", "rules/a.md", "cli/main.go",
		"justfile", "templates/a.md", "agents/a.md", "checks/a.go", "hooks/a.sh", "styles/a.yml", "testsel/a.go",
		"land/a.go", "learn/a.go"} {
		if got := o.Owner(p); got != "" {
			t.Errorf("%s: owner %q, want none", p, got)
		}
	}
	for p, want := range map[string]string{
		"se.toml": "E2 Session and state", ".gitignore": "E2 Session and state", "process/model.toml": "E2 Session and state",
		"AGENTS.md": "E3 Guidance", "registry/a.toml": "E4 Registry and CLI", ".vale.ini": "E6 Checks",
		"modules.toml": "E6 Checks", ".se/results/a.json": "E7 Test selection", "lefthook.yml": "E8 Land and release",
		".se/op.log": "E9 Learning", "docs/retros/r1.md": "E9 Learning",
	} {
		if got := o.Owner(p); got != want {
			t.Errorf("%s: owner %q, want %q", p, got, want)
		}
	}
}
