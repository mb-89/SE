package owns

import "testing"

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
