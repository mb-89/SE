package port_test

import (
	"testing"

	sio "se/internal/io/port"
)

// The SSH and HTTPS forms of a GitHub remote give owner/name, and so does the Git proxy of a cloud session; another remote
// gives none. se-flow's repoOf (its test/repo-name.test.js) must give the same for each.
func TestRepoOf(t *testing.T) {
	for url, want := range map[string]string{
		"git@github.com:mb-89/SE.git":                    "mb-89/SE",
		"https://github.com/mb-89/SE":                    "mb-89/SE",
		"https://github.com/mb-89/SE.git":                "mb-89/SE",
		"ssh://git@github.com/mb-89/SE.git":              "mb-89/SE",
		"https://x@github.com/mb-89/SE/":                 "mb-89/SE",
		"git@github.com:mb-89/se.v2":                     "mb-89/se.v2",
		"http://local_proxy@127.0.0.1:4567/git/mb-89/SE": "mb-89/SE",
		"http://127.0.0.1:4567/git/mb-89/SE.git/":        "mb-89/SE",
		"https://gitlab.com/mb-89/SE.git":                "",
		"/srv/git/SE.git":                                "",
		"https://github.com/mb-89":                       "",
		"":                                               "",
	} {
		got, ok := sio.RepoOf(url)
		if got != want || ok != (want != "") {
			t.Errorf("%s: %q %v, want %q", url, got, ok, want)
		}
	}
}
