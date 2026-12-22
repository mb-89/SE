// Package issues is the port to the issues of a repository host. The real door is se/internal/io/forge. se-flow reads and
// writes the package issues.
package issues

import (
	"fmt"
	"regexp"
	"time"

	sio "se/internal/io"
)

// Issue is one issue of a repository, as the host lists it.
type Issue struct {
	Repo        string // owner/name
	Number      int
	ID          int64 // the host's own id; a blocked-by link names the blocker by it
	Title       string
	Body        string
	State       string // open or closed
	StateReason string // completed, not_planned, duplicate or ""
	Labels      []string
	Comments    int
	// BlockedBy is the count of all blockers of the issue, open and closed (total_blocked_by).
	BlockedBy int
	// OpenBlockers is the count of its open blockers (blocked_by): the list has it, so nobody asks per issue.
	OpenBlockers int
	// Assignees are the logins of the people the issue is assigned to: the package's taker (WQ2.1, DEC18).
	Assignees []string
}

// Ref gives owner/name#number.
func (i Issue) Ref() string { return fmt.Sprintf("%s#%d", i.Repo, i.Number) }

// Label is one label of a repository.
type Label struct{ Name, Color, Description string }

// NewIssue is what a create sends.
type NewIssue struct {
	Title, Body string
	Labels      []string
}

// Change is what an update sends; an empty field is not changed.
type Change struct {
	Title, Body string
	State       string // open or closed
	StateReason string // with State closed: not_planned or duplicate
}

// Host is the port to the issues of a repository host (IS1.1 D3). Each call names its repository as owner/name.
type Host interface {
	Create(repo string, in NewIssue) (Issue, error)
	Update(repo string, number int, c Change) (Issue, error)
	// AddLabels adds labels to the issue and keeps its other labels.
	AddLabels(repo string, number int, labels []string) error
	Comment(repo string, number int, body string) error
	// Blockers gives the issues that block the issue (its blocked-by links), in any repository.
	Blockers(repo string, number int) ([]Issue, error)
	Link(repo string, number int, blocker int64) error
	Unlink(repo string, number int, blocker int64) error
	Labels(repo string) ([]Label, error)
	NewLabel(repo string, l Label) error
}

// RateLimited is the error of a write that the host refused for its rate limit (403 or 429). Wait is the time the
// host asks for before the next write.
type RateLimited struct{ Wait time.Duration }

func (r *RateLimited) Error() string {
	return fmt.Sprintf("the host refused the write for its rate limit; try again in %s", r.Wait)
}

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
