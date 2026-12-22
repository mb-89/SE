// Package forge is the forge door (DEC-U67): GitHub's REST API, for the issues of the plan (IS1.1 D4). It is
// the only code of IS1.1 that meets the network. It keeps no HTTP cache of its own: it sends If-None-Match on lists with the ETag it
// last saw, so an unchanged list costs no rate (SP4), and it reads the body length back after each write, because
// GitHub cuts a long body silently (SP4 finding 2).
package forge

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/issues"
	"se/internal/msg"
)

const (
	// API is GitHub's REST API.
	API = "https://api.github.com"
	// UploadAPI is the address of the file uploads of releases.
	UploadAPI = "https://uploads.github.com"
	// Version is the REST API version the door speaks.
	Version = "2022-11-28"
	// TokenEnv names the variable that holds the token; OtherTokenEnv serves when it is empty (VC3.1 D3).
	TokenEnv      = "GH_TOKEN"
	OtherTokenEnv = "GITHUB_TOKEN"
)

// Real is the forge door on GitHub: the real issues.Host.
type Real struct {
	// Base is the API's address: API, or a test server.
	Base string
	// UploadBase is the address of the file uploads of releases: UploadAPI, or a test server.
	UploadBase string
	Token      string
	Client     *http.Client
	// Now is the clock door's time, for the reset time of the rate limit.
	Now func() time.Time

	mu    sync.Mutex
	pages map[string]page // url -> the last 200 of that url
}

// page is a list page with its ETag.
type page struct {
	etag string
	body []byte
	next string
}

// requestWait ends a request that gets no answer: a hanging one would keep its caller, and its data, waiting for good.
const requestWait = 30 * time.Second

// NewFrom gives the door with the first token it finds: GH_TOKEN, else GITHUB_TOKEN, else the login of gh (gh auth
// token) through the programs door p, when p is not nil (MS1.6). No token is the refusal NoToken. The token stays in
// memory only: it is never written to a file or a log.
func NewFrom(env map[string]string, p sio.Programs, now func() time.Time) (*Real, error) {
	t := cmp.Or(env[TokenEnv], env[OtherTokenEnv])
	if t == "" && p != nil {
		if r, err := p.Run("gh", []string{"auth", "token"}, ""); err == nil && r.Exit == 0 {
			t = strings.TrimSpace(r.Stdout)
		}
	}
	if t == "" {
		return nil, NoToken(p != nil)
	}
	return &Real{Base: API, UploadBase: UploadAPI, Token: t, Client: &http.Client{Timeout: requestWait}, Now: now}, nil
}

// NoTokenID is the ID of the refusal, and of the finding, that SE found no GitHub token (MS1.6).
const NoTokenID = "forge.token.none"

// NoToken is the refusal that no source gave a GitHub token; withGH says whether gh was asked too.
func NoToken(withGH bool) *msg.Refusal {
	where, remedy := TokenEnv+" or "+OtherTokenEnv, "set "+TokenEnv+" to a GitHub token"
	if withGH {
		where += ", and gh auth token gave none"
		remedy += ", or log in with gh auth login"
	}
	return &msg.Refusal{ID: NoTokenID, Cause: "no GitHub token in " + where,
		Expectation: "a token that may read and write the issues of the repository", Remedy: remedy}
}

var _ issues.Host = (*Real)(nil)

// ghIssue is an issue as the REST API gives it.
type ghIssue struct {
	Number      int     `json:"number"`
	ID          int64   `json:"id"`
	Title       string  `json:"title"`
	Body        *string `json:"body"`
	State       string  `json:"state"`
	StateReason *string `json:"state_reason"`
	Labels      []struct {
		Name string `json:"name"`
	} `json:"labels"`
	Comments  int `json:"comments"`
	Assignees []struct {
		Login string `json:"login"`
	} `json:"assignees"`
	PullRequest   json.RawMessage `json:"pull_request"`
	RepositoryURL string          `json:"repository_url"`
	Dependencies  struct {
		TotalBlockedBy int `json:"total_blocked_by"`
		BlockedBy      int `json:"blocked_by"`
	} `json:"issue_dependencies_summary"`
}

func (g ghIssue) issue(repo string) issues.Issue {
	i := issues.Issue{Repo: repo, Number: g.Number, ID: g.ID, Title: g.Title, State: g.State, Comments: g.Comments,
		BlockedBy: g.Dependencies.TotalBlockedBy, OpenBlockers: g.Dependencies.BlockedBy}
	if g.Body != nil {
		i.Body = *g.Body
	}
	if g.StateReason != nil {
		i.StateReason = *g.StateReason
	}
	for _, l := range g.Labels {
		i.Labels = append(i.Labels, l.Name)
	}
	for _, a := range g.Assignees {
		i.Assignees = append(i.Assignees, a.Login)
	}
	if r := strings.TrimPrefix(g.RepositoryURL, API+"/repos/"); r != g.RepositoryURL {
		i.Repo = r
	} else if k := strings.Index(g.RepositoryURL, "/repos/"); k >= 0 {
		i.Repo = g.RepositoryURL[k+len("/repos/"):]
	}
	return i
}

// Error is a refused call with GitHub's status and message.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string { return fmt.Sprintf("GitHub answered %d: %s", e.Status, e.Message) }

// do sends one request with a JSON body and gives the answer's body. etag, when set, goes as If-None-Match; a 304
// gives a nil body.
func (d *Real) do(method, u string, in any, etag string) ([]byte, http.Header, int, error) {
	var body io.Reader
	ctype := ""
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return nil, nil, 0, err
		}
		body, ctype = bytes.NewReader(b), "application/json"
	}
	return d.send(method, u, body, ctype, etag)
}

// send sends one request with a body of the content type ctype (none when body is nil).
func (d *Real) send(method, u string, body io.Reader, ctype, etag string) ([]byte, http.Header, int, error) {
	req, err := http.NewRequest(method, u, body)
	if err != nil {
		return nil, nil, 0, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", Version)
	req.Header.Set("Authorization", "Bearer "+d.Token)
	req.Header.Set("User-Agent", "se")
	if body != nil {
		req.Header.Set("Content-Type", ctype)
	}
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	resp, err := d.Client.Do(req)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("cannot reach GitHub: %w", err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("cannot read GitHub's answer: %w", err)
	}
	switch {
	case resp.StatusCode == http.StatusNotModified:
		return nil, resp.Header, resp.StatusCode, nil
	case resp.StatusCode < 300:
		return b, resp.Header, resp.StatusCode, nil
	}
	if w, ok := d.limited(resp); ok {
		return nil, resp.Header, resp.StatusCode, &issues.RateLimited{Wait: w}
	}
	var m struct {
		Message string `json:"message"`
	}
	_ = json.Unmarshal(b, &m) // no JSON: the status says enough
	return nil, resp.Header, resp.StatusCode, &Error{Status: resp.StatusCode, Message: m.Message}
}

// limited gives the wait of a refusal for the rate limit: Retry-After, else the reset time of a used-up limit.
func (d *Real) limited(resp *http.Response) (time.Duration, bool) {
	if resp.StatusCode != http.StatusForbidden && resp.StatusCode != http.StatusTooManyRequests {
		return 0, false
	}
	if s, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil {
		return time.Duration(s) * time.Second, true
	}
	if resp.Header.Get("X-Ratelimit-Remaining") == "0" {
		if s, err := strconv.ParseInt(resp.Header.Get("X-Ratelimit-Reset"), 10, 64); err == nil {
			return max(time.Unix(s, 0).Sub(d.Now()), 0), true
		}
	}
	if resp.StatusCode == http.StatusTooManyRequests {
		return time.Minute, true // GitHub: wait at least a minute when no header says how long
	}
	return 0, false
}

var nextLink = regexp.MustCompile(`<([^>]+)>;\s*rel="next"`)

// list reads all pages from u on (one page when the answer links no next page), each with the ETag of its
// last 200.
func (d *Real) list(u string) ([][]byte, error) {
	var out [][]byte
	for u != "" {
		d.mu.Lock()
		old := d.pages[u]
		d.mu.Unlock()
		b, h, status, err := d.do(http.MethodGet, u, nil, old.etag)
		if err != nil {
			return nil, err
		}
		if status == http.StatusNotModified {
			out = append(out, old.body)
			u = old.next
			continue
		}
		p := page{etag: h.Get("ETag"), body: b}
		if m := nextLink.FindStringSubmatch(h.Get("Link")); m != nil {
			p.next = m[1]
		}
		d.mu.Lock()
		if d.pages == nil {
			d.pages = map[string]page{}
		}
		d.pages[u] = p
		d.mu.Unlock()
		out = append(out, b)
		u = p.next
	}
	return out, nil
}

func (d *Real) repoURL(repo, rest string) string { return d.Base + "/repos/" + repo + rest }

// issues reads the issues of all pages from u on; pull requests are left out.
func (d *Real) issues(repo, u string) ([]issues.Issue, error) {
	pages, err := d.list(u)
	if err != nil {
		return nil, err
	}
	var out []issues.Issue
	for _, b := range pages {
		var gs []ghIssue
		if err := json.Unmarshal(b, &gs); err != nil {
			return nil, fmt.Errorf("GitHub's list is no list of issues: %w", err)
		}
		for _, g := range gs {
			if len(g.PullRequest) > 0 && string(g.PullRequest) != "null" {
				continue
			}
			out = append(out, g.issue(repo))
		}
	}
	return out, nil
}

func (d *Real) List(repo string, labels []string) ([]issues.Issue, error) {
	q := url.Values{"state": {"all"}, "sort": {"created"}, "direction": {"asc"}, "per_page": {"100"}}
	if len(labels) > 0 {
		q.Set("labels", strings.Join(labels, ","))
	}
	return d.issues(repo, d.repoURL(repo, "/issues?"+q.Encode()))
}

// written checks a written issue: GitHub must keep the whole body (SP4 finding 2).
func written(repo string, b []byte, sent string) (issues.Issue, error) {
	var g ghIssue
	if err := json.Unmarshal(b, &g); err != nil {
		return issues.Issue{}, fmt.Errorf("GitHub's answer is no issue: %w", err)
	}
	i := g.issue(repo)
	if sent != "" && len([]rune(i.Body)) != len([]rune(sent)) {
		return i, fmt.Errorf("GitHub kept %d of the %d characters of the body of %s", len([]rune(i.Body)), len([]rune(sent)), i.Ref())
	}
	return i, nil
}

func (d *Real) Create(repo string, in issues.NewIssue) (issues.Issue, error) {
	b, _, _, err := d.do(http.MethodPost, d.repoURL(repo, "/issues"), map[string]any{"title": in.Title, "body": in.Body, "labels": in.Labels}, "")
	if err != nil {
		return issues.Issue{}, err
	}
	return written(repo, b, in.Body)
}

func (d *Real) Update(repo string, number int, c issues.Change) (issues.Issue, error) {
	in := map[string]any{} // only the fields the change sets
	for k, v := range map[string]string{"title": c.Title, "body": c.Body, "state": c.State, "state_reason": c.StateReason} {
		if v != "" {
			in[k] = v
		}
	}
	b, _, _, err := d.do(http.MethodPatch, d.repoURL(repo, fmt.Sprintf("/issues/%d", number)), in, "")
	if err != nil {
		return issues.Issue{}, err
	}
	return written(repo, b, c.Body)
}

func (d *Real) AddLabels(repo string, number int, labels []string) error {
	_, _, _, err := d.do(http.MethodPost, d.repoURL(repo, fmt.Sprintf("/issues/%d/labels", number)), map[string]any{"labels": labels}, "")
	return err
}

// RemoveLabel sends DELETE .../labels/{name} (MSG1.6 D5). A 404 is ErrNotFound: no issue, or no such label on it.
func (d *Real) RemoveLabel(repo string, number int, label string) error {
	_, _, status, err := d.do(http.MethodDelete, d.repoURL(repo, fmt.Sprintf("/issues/%d/labels/%s", number, url.PathEscape(label))), nil, "")
	if status == http.StatusNotFound {
		return fmt.Errorf("%s#%d label %s: %w", repo, number, label, issues.ErrNotFound)
	}
	return err
}

func (d *Real) Comment(repo string, number int, body string) error {
	_, _, _, err := d.do(http.MethodPost, d.repoURL(repo, fmt.Sprintf("/issues/%d/comments", number)), map[string]any{"body": body}, "")
	return err
}

func (d *Real) Blockers(repo string, number int) ([]issues.Issue, error) {
	return d.issues(repo, d.repoURL(repo, fmt.Sprintf("/issues/%d/dependencies/blocked_by?per_page=100", number)))
}

func (d *Real) Link(repo string, number int, blocker int64) error {
	_, _, _, err := d.do(http.MethodPost, d.repoURL(repo, fmt.Sprintf("/issues/%d/dependencies/blocked_by", number)), map[string]any{"issue_id": blocker}, "")
	return err
}

func (d *Real) Unlink(repo string, number int, blocker int64) error {
	_, _, _, err := d.do(http.MethodDelete, d.repoURL(repo, fmt.Sprintf("/issues/%d/dependencies/blocked_by/%d", number, blocker)), nil, "")
	return err
}

func (d *Real) Labels(repo string) ([]issues.Label, error) {
	pages, err := d.list(d.repoURL(repo, "/labels?per_page=100"))
	if err != nil {
		return nil, err
	}
	var out []issues.Label
	for _, b := range pages {
		var ls []issues.Label
		if err := json.Unmarshal(b, &ls); err != nil {
			return nil, fmt.Errorf("GitHub's list is no list of labels: %w", err)
		}
		out = append(out, ls...)
	}
	return out, nil
}

func (d *Real) NewLabel(repo string, l issues.Label) error {
	_, _, _, err := d.do(http.MethodPost, d.repoURL(repo, "/labels"), map[string]any{"name": l.Name, "color": l.Color, "description": l.Description}, "")
	var e *Error
	if errors.As(err, &e) && e.Status == http.StatusUnprocessableEntity {
		return nil // the label exists already: it is never changed (IS1.1 D7)
	}
	return err
}
