package forge_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"se/internal/io/forge"
	"se/internal/issues"
)

// server is a GitHub on loopback: it records each request and answers from handlers.
type server struct {
	mu   sync.Mutex
	reqs []*http.Request
	srv  *httptest.Server
}

func newServer(t *testing.T, h http.HandlerFunc) (*server, *forge.Real) {
	s := &server{}
	s.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.reqs = append(s.reqs, r)
		s.mu.Unlock()
		h(w, r)
	}))
	t.Cleanup(s.srv.Close)
	now := time.Unix(1_700_000_000, 0)
	return s, &forge.Real{Web: forge.Web{Base: s.srv.URL, Token: "t0ken", Client: s.srv.Client(), Now: func() time.Time { return now }}}
}

// R1: the headers, paging by Link, weak and strong ETags.
func TestListPagesAndETags(t *testing.T) {
	var base string
	s, d := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		page2 := r.URL.Query().Get("page") == "2"
		etag := `W/"one"`
		if page2 {
			etag = `"two"`
		}
		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", etag)
		var body []map[string]any
		if !page2 {
			w.Header().Set("Link", fmt.Sprintf(`<%s/repos/acme/app/pulls?page=2>; rel="next", <%s/x>; rel="last"`, base, base))
			body = []map[string]any{{"number": 1, "state": "open"}}
		} else {
			body = []map[string]any{{"number": 3, "state": "closed"}}
		}
		_ = json.NewEncoder(w).Encode(body)
	})
	base = s.srv.URL
	for round := 0; round < 2; round++ {
		ps, err := d.ListPulls("acme/app", "")
		if err != nil {
			t.Fatal(err)
		}
		if len(ps) != 2 || ps[0].Number != 1 || ps[1].Number != 3 || ps[1].State != "closed" {
			t.Fatalf("round %d: %+v", round, ps)
		}
	}
	if len(s.reqs) != 4 {
		t.Fatalf("%d requests, want 4", len(s.reqs))
	}
	first := s.reqs[0]
	for h, want := range map[string]string{"Authorization": "Bearer t0ken", "Accept": "application/vnd.github+json", "X-GitHub-Api-Version": "2022-11-28"} {
		if got := first.Header.Get(h); got != want {
			t.Errorf("%s: %q, want %q", h, got, want)
		}
	}
	if u := first.URL; u.Path != "/repos/acme/app/pulls" || u.Query().Get("per_page") != "100" {
		t.Errorf("asked %v", u)
	}
	if got := s.reqs[2].Header.Get("If-None-Match"); got != `W/"one"` {
		t.Errorf("the weak ETag went back as %q", got)
	}
	if got := s.reqs[3].Header.Get("If-None-Match"); got != `"two"` {
		t.Errorf("the strong ETag went back as %q", got)
	}
}

// R1: 403 and 429 with Retry-After, and a used-up limit, give the wait; another 403 is an error.
func TestRateLimitGivesTheWait(t *testing.T) {
	for _, c := range []struct {
		status  int
		headers map[string]string
		wait    time.Duration
	}{
		{403, map[string]string{"Retry-After": "30"}, 30 * time.Second},
		{429, map[string]string{"Retry-After": "1200"}, 20 * time.Minute},
		{403, map[string]string{"X-Ratelimit-Remaining": "0", "X-Ratelimit-Reset": "1700000600"}, 10 * time.Minute},
		{403, nil, -1},
	} {
		_, d := newServer(t, func(w http.ResponseWriter, r *http.Request) {
			for k, v := range c.headers {
				w.Header().Set(k, v)
			}
			w.WriteHeader(c.status)
			_, _ = w.Write([]byte(`{"message":"no"}`))
		})
		_, err := d.CreateRepo("app")
		var rl *issues.RateLimited
		switch {
		case c.wait < 0 && (errors.As(err, &rl) || err == nil):
			t.Errorf("%d %v: %v, want a plain error", c.status, c.headers, err)
		case c.wait >= 0 && (!errors.As(err, &rl) || rl.Wait != c.wait):
			t.Errorf("%d %v: %v, want a wait of %s", c.status, c.headers, err, c.wait)
		}
	}
}

// VC1.4 N2: CreateRepo posts a private repository with no first commit, and gives its full name and clone URL; a
// taken name is *Error 422. No test writes to GitHub: the server is on loopback.
func TestCreateRepo(t *testing.T) {
	var got map[string]any
	var path, auth string
	s, d := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		path, auth = r.Method+" "+r.URL.Path, r.Header.Get("Authorization")
		_ = json.NewDecoder(r.Body).Decode(&got)
		if got["name"] == "taken" {
			w.WriteHeader(422)
			_, _ = w.Write([]byte(`{"message":"name already exists on this account"}`))
			return
		}
		w.WriteHeader(201)
		_, _ = w.Write([]byte(`{"full_name":"acme/rig","clone_url":"https://github.com/acme/rig.git"}`))
	})
	_ = s
	r, err := d.CreateRepo("rig")
	if err != nil || r.FullName != "acme/rig" || r.CloneURL != "https://github.com/acme/rig.git" {
		t.Fatalf("%+v, %v", r, err)
	}
	if path != "POST /user/repos" || auth != "Bearer t0ken" || got["private"] != true || got["auto_init"] != false || got["name"] != "rig" {
		t.Fatalf("%s %s %v", path, auth, got)
	}
	_, err = d.CreateRepo("taken")
	var e *forge.Error
	if !errors.As(err, &e) || e.Status != 422 {
		t.Fatalf("want a 422, got %v", err)
	}
}
