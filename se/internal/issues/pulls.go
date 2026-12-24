// Package issues has the ports to a repository host: pull requests, releases and pages. The real door is se/internal/io/forge. The
// flow tool reads and writes the issues.
package issues

import (
	"errors"
	"fmt"
	"time"
)

// RateLimited is the error of a write that the host refused for its rate limit (403 or 429). Wait is the time the
// host asks for before the next write.
type RateLimited struct{ Wait time.Duration }

func (r *RateLimited) Error() string {
	return fmt.Sprintf("the host refused the write for its rate limit; try again in %s", r.Wait)
}

// Pull is a pull request to open. Head is a branch of the repository itself. Issue, when it is not 0, is the issue
// the pull request closes when it is merged: the body then ends with "Closes #<Issue>" (IF6.d).
type Pull struct {
	Head, Base, Title, Body string
	Draft                   bool
	Issue                   int
}

// PullRef is a pull request as the host shows it.
type PullRef struct {
	Number      int
	URL         string
	State       string // open or closed
	Merged      bool
	MergeCommit string
}

// Closes gives the body with the line "Closes #n" at its end; a body that ends with it already stays as it is.
func Closes(body string, n int) string {
	if n <= 0 {
		return body
	}
	line := fmt.Sprintf("Closes #%d", n)
	switch {
	case body == "":
		return line
	case len(body) >= len(line) && body[len(body)-len(line):] == line:
		return body
	}
	for len(body) > 0 && (body[len(body)-1] == '\n' || body[len(body)-1] == ' ') {
		body = body[:len(body)-1]
	}
	return body + "\n\n" + line
}

// Pulls is the port to the pull requests of a repository.
type Pulls interface {
	// OpenPull opens the pull request. When the head branch has an open one already, that one is given and no
	// second is opened (write once).
	OpenPull(repo string, p Pull) (PullRef, error)
	// GetPull reads one pull request. A missing one is ErrNotFound.
	GetPull(repo string, number int) (PullRef, error)
	// ListPulls gives the pull requests of the head branch, open and closed, oldest first; an empty head gives all.
	ListPulls(repo, head string) ([]PullRef, error)
}

// Release is a release to make on a tag that the remote has.
type Release struct {
	Tag, Name, Notes  string
	Draft, Prerelease bool
}

// Asset is a file of a release.
type Asset struct {
	ID   int64
	Name string
	Size int
	URL  string
}

// ReleaseRef is a release as the host shows it.
type ReleaseRef struct {
	ID     int64
	URL    string
	Tag    string
	Assets []Asset
}

// Releases is the port to the releases of a repository.
type Releases interface {
	// MakeRelease makes the release of the tag; a tag with a release gives it. A tag the remote does not have is
	// refused (ErrNoTag): the tag is Git's, pushed by a gate.
	MakeRelease(repo string, r Release) (ReleaseRef, error)
	// Attach puts a file on the release; a file of that name is replaced.
	Attach(repo string, id int64, name string, data []byte) (Asset, error)
	// GetRelease reads the release of a tag. A missing one is ErrNotFound.
	GetRelease(repo, tag string) (ReleaseRef, error)
}

// Site is the pages site of a repository.
type Site struct {
	URL, Branch, Path string
}

// Pages is the port to the pages site of a repository.
type Pages interface {
	// PagesSite reads the site. A repository with no site is ErrNotFound.
	PagesSite(repo string) (Site, error)
	// SetPagesSource points the site at a branch and a path ("/" or "/docs"); it makes the site when none exists.
	SetPagesSource(repo, branch, path string) error
}

// ErrNoTag is the refusal of a release on a tag the remote does not have.
var ErrNoTag = errors.New("the remote has no such tag")

// ErrNotFound is the error of a read of a pull request, a release or an issue that the repository does not have.
var ErrNotFound = errors.New("not found on the host")
