package forge

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"se/internal/issues"
)

// Get reads one issue with If-None-Match and the ETag of its last 200; a 304 gives the kept answer at no rate
// (VC3.1 D4).
func (d *Real) Get(repo string, number int) (issues.Issue, error) {
	pages, err := d.list(d.repoURL(repo, fmt.Sprintf("/issues/%d", number)))
	var e *Error
	if errors.As(err, &e) && e.Status == http.StatusNotFound {
		return issues.Issue{}, fmt.Errorf("%s#%d: %w", repo, number, issues.ErrNotFound)
	}
	if err != nil {
		return issues.Issue{}, err
	}
	var g ghIssue
	if err := json.Unmarshal(pages[0], &g); err != nil {
		return issues.Issue{}, fmt.Errorf("GitHub's answer is no issue: %w", err)
	}
	return g.issue(repo), nil
}

// Repo is a repository as GitHub names it after its creation (VC1.4).
type Repo struct {
	FullName string `json:"full_name"`
	CloneURL string `json:"clone_url"`
}

// CreateRepo makes a private, empty repository of the token's user: no README, no first commit, so the local
// branch main is the first history (VC1.4 N2). A taken name is *Error with status 422, a bad token 401.
func (d *Real) CreateRepo(name string) (Repo, error) {
	b, _, _, err := d.do(http.MethodPost, d.Base+"/user/repos", map[string]any{"name": name, "private": true, "auto_init": false}, "")
	if err != nil {
		return Repo{}, err
	}
	var r Repo
	if err := json.Unmarshal(b, &r); err != nil || r.FullName == "" || r.CloneURL == "" {
		return Repo{}, fmt.Errorf("GitHub's answer is no repository")
	}
	return r, nil
}
