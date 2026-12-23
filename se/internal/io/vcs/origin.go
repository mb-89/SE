package vcs

import (
	"regexp"

	sio "se/internal/io"
)

// The forms of a GitHub remote URL: the one of GitHub, SSH or HTTPS, and the one of the Git proxy of a cloud session,
// http://<proxy>/git/<owner>/<name>.
var (
	hubForm   = regexp.MustCompile(`github\.com[/:]([\w.-]+/[\w.-]+?)(?:\.git)?/?$`)
	proxyForm = regexp.MustCompile(`/git/([\w.-]+/[\w.-]+?)(?:\.git)?/?$`)
)

// RepoOf gives owner/name of a GitHub remote URL. The rule is the one of se-flow (its src/node/github-write.js: repoOf): SE
// finds the file that se-flow writes for a repository only when both find the same name.
func RepoOf(url string) (string, bool) {
	for _, f := range []*regexp.Regexp{hubForm, proxyForm} {
		if m := f.FindStringSubmatch(url); m != nil {
			return m[1], true
		}
	}
	return "", false
}

// Origin gives owner/name of the remote origin of g on GitHub; "" for none. An error says that git did not answer.
func Origin(g interface{ Remotes() ([]sio.Remote, error) }) (string, error) {
	if g == nil {
		return "", nil
	}
	rs, err := g.Remotes()
	if err != nil {
		return "", err
	}
	for _, r := range rs {
		if r.Name != "origin" {
			continue
		}
		if repo, ok := RepoOf(r.URL); ok {
			return repo, nil
		}
	}
	return "", nil
}
