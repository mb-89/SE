package files

import "testing"

// CR-9 K4 (C36, Q3): the owner table holds the owned paths of the designs ("owns"), not the folders of SE's own
// code ("code"): a person's file there has no SE owner.
func TestDefaultOwnsNoCodeFolders(t *testing.T) {
	o := Default()
	for _, p := range []string{"install/x.sh", "apm.yml", "apm.lock", "skills/a.md", "rules/a.md", "cli/main.go",
		"justfile", "templates/a.md", "agents/a.md", "checks/a.go", "hooks/a.sh", "styles/a.yml", "testsel/a.go",
		"land/a.go", "learn/a.go", ".vale.ini", ".vale/styles/SE/Words.yml", "lefthook.yml"} { // CR-13 #828, #829
		if got := o.Owner(p); got != "" {
			t.Errorf("%s: owner %q, want none", p, got)
		}
	}
	for p, want := range map[string]string{
		"se.toml": "E2 Session and state", ".gitignore": "E2 Session and state", "process/model.toml": "E2 Session and state",
		"AGENTS.md": "E3 Guidance", "registry/a.toml": "E4 Registry and CLI", ".se/findings.json": "E6 Checks",
		"modules.toml": "E6 Checks", ".se/results/a.json": "E7 Test selection", "cliff.toml": "E8 Land and release",
		".se/op.log": "E9 Learning", "docs/retros/r1.md": "E9 Learning",
	} {
		if got := o.Owner(p); got != want {
			t.Errorf("%s: owner %q, want %q", p, got, want)
		}
	}
}

// Gate 8 r2, error 1 (C21 use 1): the install line runs from the home folder, so the repository root is the home
// folder and holds the installation and the harness files. The most specific area wins; on a tie, not the repository.
func TestWhereMostSpecificArea(t *testing.T) {
	r := Rules{Repo: "/h", Home: "/h", Install: "/h/.se", Temp: "/tmp"}
	for p, want := range map[string]area{
		"/h/.se/agents/se.md":      install,
		"/h/.claude/settings.json": home,
		"/tmp/x":                   temp,
		"notes.md":                 repo,
		"/h/.se":                   install,
	} {
		if _, got, err := r.where(p); err != nil || got != want {
			t.Errorf("%s: area %v (%v), want %v", p, got, err, want)
		}
	}
	r = Rules{Repo: "/h/w", Home: "/h", Install: "/h/.se"} // a project in the home folder: its files are the repository's
	for p, want := range map[string]area{"/h/w/a.md": repo, "/h/.se/x": install, "/h/.claude/a": home} {
		if _, got, err := r.where(p); err != nil || got != want {
			t.Errorf("%s: area %v (%v), want %v", p, got, err, want)
		}
	}
}
