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
