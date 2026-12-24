// Package forge is the forge door (DEC-U67): GitHub's REST API. No program opens it but for one thing: the yes of the person to a
// release (ask.go). SE writes no issue: the flow tool does. The door sends If-None-Match on lists with the ETag it last saw, so an
// unchanged list costs no rate (SP4).
package forge

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"sync"
	"time"

	"se/internal/issues"
)

const (
	// API is GitHub's REST API.
	API = "https://api.github.com"
	// UploadAPI is the address of the file uploads of releases.
	UploadAPI = "https://uploads.github.com"
	// Version is the REST API version the door speaks.
	Version = "2022-11-28"
)

// Real is the forge door on GitHub that can write: pull requests, releases, pages and a new repository.
type Real struct {
	Web
	// UploadBase is the address of the file uploads of releases: UploadAPI, or a test server.
	UploadBase string
}

// Web sends the requests. By itself it knows no call that writes, so what holds it alone can only read (Asked).
type Web struct {
	// Base is the API's address: API, or a test server.
	Base   string
	Token  string       // "": no sign-in
	Client *http.Client // with a Timeout: a request that gets no answer must end
	// Now is the clock door's time, for the reset time of the rate limit.
	Now func() time.Time

	listing sync.Mutex // one list at a time: the second one finds the pages of the first
	mu      sync.Mutex
	pages   map[string]page // url -> the last 200 of that url
}

// page is a list page with its ETag.
type page struct {
	etag string
	body []byte
	next string
}

// Error is a refused call with GitHub's status and message.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string { return fmt.Sprintf("GitHub answered %d: %s", e.Status, e.Message) }

// do sends one request with a JSON body and gives the answer's body. etag, when set, goes as If-None-Match; a 304
// gives a nil body.
func (d *Web) do(method, u string, in any, etag string) ([]byte, http.Header, int, error) {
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
func (d *Web) send(method, u string, body io.Reader, ctype, etag string) ([]byte, http.Header, int, error) {
	req, err := http.NewRequest(method, u, body)
	if err != nil {
		return nil, nil, 0, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", Version)
	if d.Token != "" {
		req.Header.Set("Authorization", "Bearer "+d.Token)
	}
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
func (d *Web) limited(resp *http.Response) (time.Duration, bool) {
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
func (d *Web) list(u string) ([][]byte, error) {
	d.listing.Lock()
	defer d.listing.Unlock()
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

func (d *Web) repoURL(repo, rest string) string { return d.Base + "/repos/" + repo + rest }
