package forge_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/forge"
	"se/internal/io/programs"
	"se/internal/issues"
	"se/internal/msg"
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
	d, err := forge.NewFrom(map[string]string{forge.TokenEnv: "t0ken"}, nil, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	d.Base, d.Client = s.srv.URL, s.srv.Client()
	return s, d
}

func issueJSON(n int, title string, labels ...string) map[string]any {
	ls := []map[string]any{}
	for _, l := range labels {
		ls = append(ls, map[string]any{"name": l})
	}
	return map[string]any{"number": n, "id": 9000 + n, "title": title, "body": "b", "state": "open", "labels": ls,
		"comments": 0, "repository_url": "https://api.github.com/repos/acme/app",
		"issue_dependencies_summary": map[string]any{"total_blocked_by": n % 2}}
}

// R1: the headers, paging by Link, weak and strong ETags, pull requests left out.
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
			w.Header().Set("Link", fmt.Sprintf(`<%s/repos/acme/app/issues?page=2>; rel="next", <%s/x>; rel="last"`, base, base))
			body = []map[string]any{issueJSON(1, "AA1.1 One", "se:package"), issueJSON(2, "PR")}
			body[1]["pull_request"] = map[string]any{"url": "x"}
		} else {
			body = []map[string]any{issueJSON(3, "AA1.2 Two", "se:package")}
		}
		_ = json.NewEncoder(w).Encode(body)
	})
	base = s.srv.URL
	for round := 0; round < 2; round++ {
		is, err := d.List("acme/app", []string{"se:package", "se:iter-2"})
		if err != nil {
			t.Fatal(err)
		}
		if len(is) != 2 || is[0].Number != 1 || is[1].Number != 3 || is[1].ID != 9003 || is[0].BlockedBy != 1 || is[1].Repo != "acme/app" {
			t.Fatalf("round %d: %+v", round, is)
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
	if q := first.URL.Query(); q.Get("labels") != "se:package,se:iter-2" || q.Get("state") != "all" || q.Get("per_page") != "100" {
		t.Errorf("query %v", q)
	}
	if got := s.reqs[2].Header.Get("If-None-Match"); got != `W/"one"` {
		t.Errorf("the weak ETag went back as %q", got)
	}
	if got := s.reqs[3].Header.Get("If-None-Match"); got != `"two"` {
		t.Errorf("the strong ETag went back as %q", got)
	}
}

// R1: a body that GitHub cut is an error; a whole one is not.
func TestBodyLengthReadBack(t *testing.T) {
	_, d := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		var in map[string]any
		_ = json.NewDecoder(r.Body).Decode(&in)
		body, _ := in["body"].(string)
		if len([]rune(body)) > 5 {
			body = string([]rune(body)[:5])
		}
		out := issueJSON(7, "x")
		out["body"] = body
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(out)
	})
	if _, err := d.Create("acme/app", issues.NewIssue{Title: "x", Body: "ééééé"}); err != nil {
		t.Fatalf("five characters: %v", err)
	}
	if _, err := d.Create("acme/app", issues.NewIssue{Title: "x", Body: "éééééé"}); err == nil || !strings.Contains(err.Error(), "5 of the 6") {
		t.Fatalf("six characters: %v", err)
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
		err := d.Link("acme/app", 1, 9002)
		var rl *issues.RateLimited
		switch {
		case c.wait < 0 && (errors.As(err, &rl) || err == nil):
			t.Errorf("%d %v: %v, want a plain error", c.status, c.headers, err)
		case c.wait >= 0 && (!errors.As(err, &rl) || rl.Wait != c.wait):
			t.Errorf("%d %v: %v, want a wait of %s", c.status, c.headers, err, c.wait)
		}
	}
}

// R1: the writes go to the documented routes with the documented fields.
func TestWriteRoutes(t *testing.T) {
	s, d := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPatch {
			_ = json.NewEncoder(w).Encode(issueJSON(4, "x"))
			return
		}
		if strings.HasSuffix(r.URL.Path, "/labels") && r.Method == http.MethodPost && !strings.Contains(r.URL.Path, "/issues/") {
			w.WriteHeader(http.StatusUnprocessableEntity) // the label exists
			return
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{}`))
	})
	steps := []func() error{
		func() error { return d.Link("acme/app", 4, 9001) },
		func() error { return d.Unlink("acme/app", 4, 9001) },
		func() error { return d.AddLabels("acme/app", 4, []string{"se:dropped"}) },
		func() error { return d.Comment("acme/app", 4, "c") },
		func() error {
			_, err := d.Update("acme/app", 4, issues.Change{State: "closed", StateReason: "not_planned"})
			return err
		},
		func() error { return d.NewLabel("acme/app", issues.Label{Name: "se:package", Color: "5319e7"}) },
	}
	for k, s := range steps {
		if err := s(); err != nil {
			t.Fatalf("step %d: %v", k, err)
		}
	}
	var got []string
	for _, r := range s.reqs {
		got = append(got, r.Method+" "+r.URL.Path)
	}
	want := []string{
		"POST /repos/acme/app/issues/4/dependencies/blocked_by", "DELETE /repos/acme/app/issues/4/dependencies/blocked_by/9001",
		"POST /repos/acme/app/issues/4/labels", "POST /repos/acme/app/issues/4/comments", "PATCH /repos/acme/app/issues/4",
		"POST /repos/acme/app/labels",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("routes\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// R1: no token is a refusal.
func TestNoTokenIsRefused(t *testing.T) {
	if _, err := forge.NewFrom(map[string]string{}, nil, time.Now); err == nil || !strings.Contains(err.Error(), forge.TokenEnv) {
		t.Fatalf("err %v", err)
	}
}

// --- the real suite: only with SE_REAL=1 (DEC-U43: the sandbox holds tests).

// MS1.6 T1: the token comes from GH_TOKEN, else GITHUB_TOKEN, else gh auth token; with none, the refusal
// forge.token.none names each source.
func TestTokenSources(t *testing.T) {
	gh := programs.NewFake()
	gh.Teach("gh auth token", sio.Result{Stdout: "from-gh\n"})
	for _, c := range []struct {
		what string
		env  map[string]string
		p    sio.Programs
		want string
	}{
		{"GH_TOKEN first", map[string]string{forge.TokenEnv: "a", forge.OtherTokenEnv: "b"}, gh, "a"},
		{"then GITHUB_TOKEN", map[string]string{forge.OtherTokenEnv: "b"}, gh, "b"},
		{"then gh", map[string]string{}, gh, "from-gh"},
	} {
		f, err := forge.NewFrom(c.env, c.p, time.Now)
		if err != nil || f.Token != c.want {
			t.Errorf("%s: %v; want the token %q", c.what, err, c.want)
		}
	}
	_, err := forge.NewFrom(map[string]string{}, programs.NewFake(), time.Now) // gh gives none
	var r *msg.Refusal
	if !errors.As(err, &r) || r.ID != forge.NoTokenID || !strings.Contains(r.Cause, "gh auth token") ||
		!strings.Contains(r.Remedy, forge.TokenEnv) || !strings.Contains(r.Remedy, "gh auth login") {
		t.Errorf("no source: %v; want %s with each source", err, forge.NoTokenID)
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
