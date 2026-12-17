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
	u := d.repoURL(repo, fmt.Sprintf("/issues/%d", number))
	d.mu.Lock()
	old := d.pages[u]
	d.mu.Unlock()
	b, h, status, err := d.do(http.MethodGet, u, nil, old.etag)
	var e *Error
	if errors.As(err, &e) && e.Status == http.StatusNotFound {
		return issues.Issue{}, fmt.Errorf("%s#%d: %w", repo, number, issues.ErrNotFound)
	}
	if err != nil {
		return issues.Issue{}, err
	}
	if status == http.StatusNotModified {
		b = old.body
	} else {
		d.mu.Lock()
		if d.pages == nil {
			d.pages = map[string]page{}
		}
		d.pages[u] = page{etag: h.Get("ETag"), body: b}
		d.mu.Unlock()
	}
	var g ghIssue
	if err := json.Unmarshal(b, &g); err != nil {
		return issues.Issue{}, fmt.Errorf("GitHub's answer is no issue: %w", err)
	}
	return g.issue(repo), nil
}
