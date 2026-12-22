package issues_test

import (
	"testing"

	"se/internal/issues"
)

// The SSH and HTTPS forms of a GitHub remote give owner/name; another remote gives none.
func TestRepoOf(t *testing.T) {
	for url, want := range map[string]string{
		"git@github.com:mb-89/SE.git":       "mb-89/SE",
		"https://github.com/mb-89/SE":       "mb-89/SE",
		"https://github.com/mb-89/SE.git":   "mb-89/SE",
		"ssh://git@github.com/mb-89/SE.git": "mb-89/SE",
		"https://x@github.com/mb-89/SE/":    "mb-89/SE",
		"https://gitlab.com/mb-89/SE.git":   "",
		"/srv/git/SE.git":                   "",
	} {
		got, ok := issues.RepoOf(url)
		if got != want || ok != (want != "") {
			t.Errorf("%s: %q %v, want %q", url, got, ok, want)
		}
	}
}
