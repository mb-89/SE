// Package issues is the port to the issues of a repository host. The real door is se/internal/io/forge, and the fake
// Fake runs every normal test. se-flow writes the package issues.
package issues

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"time"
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

// Has says whether the issue carries the label.
func (i Issue) Has(label string) bool { return slices.Contains(i.Labels, label) }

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
	// List gives all issues, open and closed, that carry every one of labels, oldest first. Pull requests are not
	// issues.
	List(repo string, labels []string) ([]Issue, error)
	// Get gives one issue. A missing issue is ErrNotFound. The real door sends If-None-Match with the ETag of its
	// last read of the issue, so an unchanged issue costs no rate (SP4, VC3.1).
	Get(repo string, number int) (Issue, error)
	Create(repo string, in NewIssue) (Issue, error)
	Update(repo string, number int, c Change) (Issue, error)
	// AddLabels adds labels to the issue and keeps its other labels.
	AddLabels(repo string, number int, labels []string) error
	// RemoveLabel removes one label from the issue and keeps its other labels (MSG1.6 D5).
	RemoveLabel(repo string, number int, label string) error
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

// ErrNotFound is the error of a read or a write of an issue the repository does not have.
var ErrNotFound = errors.New("no such issue")

// StateLabels gives the state labels of the issue protocol (CP1) in the order of se-flow's
// flow.json (the state labels); an open issue has at most one.
func StateLabels() []string {
	return []string{"se:design", "se:wait-input", "se:input-blessed", "se:build", "se:wait-output", "se:sent-back",
		outputBlessed}
}

// outputBlessed is the state of a blessed design output (CP1.7).
const outputBlessed = "se:output-blessed"

// StatesIn gives the labels of known among labels, once each, in the order of labels. An old name of a state
// label, which older issues carry, counts as its new name: it is the same state, for good (DEC-U89, item-checks:
// OLD_NAMES). SE never writes an old name.
func StatesIn(labels, known []string) []string {
	var out []string
	for _, l := range labels {
		if l == "se:accepted" {
			l = outputBlessed
		}
		if slices.Contains(known, l) && !slices.Contains(out, l) {
			out = append(out, l)
		}
	}
	return out
}

var (
	sshForm  = regexp.MustCompile(`^(?:ssh://)?[^@/]+@github\.com[:/]([^/]+)/([^/]+?)(?:\.git)?/?$`)
	httpForm = regexp.MustCompile(`^https?://(?:[^@/]+@)?github\.com/([^/]+)/([^/]+?)(?:\.git)?/?$`)
)

// RepoOf gives owner/name of a GitHub remote URL, SSH or HTTPS.
func RepoOf(url string) (string, bool) {
	for _, f := range []*regexp.Regexp{sshForm, httpForm} {
		if m := f.FindStringSubmatch(url); m != nil {
			return m[1] + "/" + m[2], true
		}
	}
	return "", false
}
