package issues_test

import (
	"slices"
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

// CP1.7: a blessed output has one state with two names; the old name se:accepted is read as se:output-blessed.
func TestOutputBlessedTwoNames(t *testing.T) {
	for _, c := range [][]string{{"se:output-blessed"}, {"se:accepted"}, {"bug", "se:accepted", "se:output-blessed"}} {
		if got := issues.StatesIn(c, issues.StateLabels()); !slices.Equal(got, []string{"se:output-blessed"}) {
			t.Errorf("%v: %v, want se:output-blessed once", c, got)
		}
	}
}
