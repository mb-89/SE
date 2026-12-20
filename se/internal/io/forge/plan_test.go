package forge_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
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
	d, err := forge.New(map[string]string{forge.TokenEnv: "t0ken"}, func() time.Time { return now })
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
	if _, err := forge.New(map[string]string{}, time.Now); err == nil || !strings.Contains(err.Error(), forge.TokenEnv) {
		t.Fatalf("err %v", err)
	}
}

// --- the real suite: only with SE_REAL=1 (DEC-U43: the sandbox holds tests).

// osFiles reads the files of a folder.
type osFiles string

func (f osFiles) Read(p string) ([]byte, error) {
	b, err := os.ReadFile(filepath.Join(string(f), filepath.FromSlash(p)))
	if os.IsNotExist(err) {
		return nil, sio.ErrNotFound
	}
	return b, err
}

func (f osFiles) List(dir string) ([]string, error) {
	es, err := os.ReadDir(filepath.Join(string(f), filepath.FromSlash(dir)))
	var out []string
	for _, e := range es {
		out = append(out, e.Name())
	}
	return out, err
}

type origin string

func (o origin) Remotes() ([]sio.Remote, error) {
	return []sio.Remote{{Name: "origin", URL: string(o)}}, nil
}

// guard is a Host that refuses every write outside the sandbox and to an issue without se:iter-test.
type guard struct {
	issues.Host
	repo string
	t    *testing.T
}

func (g guard) ok(repo string, number int) {
	if repo != g.repo {
		g.t.Fatalf("a write to %s, outside the sandbox %s", repo, g.repo)
	}
	if number == 0 {
		return
	}
	is, err := g.Host.List(repo, []string{"se:iter-test"})
	if err != nil {
		g.t.Fatal(err)
	}
	for _, i := range is {
		if i.Number == number {
			return
		}
	}
	g.t.Fatalf("a write to %s#%d, which has no se:iter-test", repo, number)
}

func (g guard) Create(repo string, in issues.NewIssue) (issues.Issue, error) {
	g.ok(repo, 0)
	return g.Host.Create(repo, in)
}
func (g guard) Update(repo string, n int, c issues.Change) (issues.Issue, error) {
	g.ok(repo, n)
	return g.Host.Update(repo, n, c)
}
func (g guard) AddLabels(repo string, n int, ls []string) error {
	g.ok(repo, n)
	return g.Host.AddLabels(repo, n, ls)
}
func (g guard) Comment(repo string, n int, b string) error {
	g.ok(repo, n)
	return g.Host.Comment(repo, n, b)
}
func (g guard) Link(repo string, n int, b int64) error { g.ok(repo, n); return g.Host.Link(repo, n, b) }
func (g guard) Unlink(repo string, n int, b int64) error {
	g.ok(repo, n)
	return g.Host.Unlink(repo, n, b)
}
func (g guard) NewLabel(repo string, l issues.Label) error {
	g.ok(repo, 0)
	return g.Host.NewLabel(repo, l)
}

func realDoor(t *testing.T) *forge.Real {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("the real suite runs with SE_REAL=1")
	}
	d, err := forge.New(map[string]string{forge.TokenEnv: os.Getenv(forge.TokenEnv), "GITHUB_TOKEN": os.Getenv("GITHUB_TOKEN")}, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// R2: a cut of 5 packages round-trips through the sandbox with the iteration test; a rerun writes nothing; at the
// end the test closes only its own issues.
func TestRoundTripInSandbox(t *testing.T) {
	d := realDoor(t)
	repo := os.Getenv("SE_SANDBOX_REPO")
	if repo == "" {
		t.Skip("R2 needs SE_SANDBOX_REPO=owner/name")
	}
	dir := t.TempDir()
	cut := "groups:\n  TT:\n    title: Test\n    packages:\n"
	for k := 1; k <= 5; k++ {
		in := ""
		if k > 1 {
			in = fmt.Sprintf("TT%d", k-1)
		}
		cut += fmt.Sprintf("      TT%d: {title: Test package %d, kind: tool, in: [%s], do: \"Test.\", out: o, where: [x/], test: \"t\"}\n", k, k, in)
	}
	if err := os.MkdirAll(filepath.Join(dir, "ch6", "itest"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ch6", "itest", "packages.yaml"), []byte(cut), 0o644); err != nil {
		t.Fatal(err)
	}
	h := guard{Host: d, repo: repo, t: t}
	deps := issues.Deps{Files: osFiles(dir), VC: origin("https://github.com/" + repo), Clock: clock.Real{}, Host: h}
	o := issues.Options{Write: true, Cut: "ch6/itest/packages.yaml"}
	r, err := issues.Write(deps, o)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		is, _ := d.List(repo, []string{"se:package", "se:iter-test"})
		for _, i := range is {
			if i.State == "open" {
				_, _ = h.Update(repo, i.Number, issues.Change{State: "closed", StateReason: "not_planned"})
			}
		}
	})
	if r2, err := issues.Write(deps, o); err != nil || r2.Writes != 0 {
		t.Fatalf("the rerun: %v, %s", err, r2.Text())
	}
	t.Log(r.Text())
}

// The dry run against the real project, read only: SE_REAL=1 and SE_PLAN_REPOS (owner/name, comma-separated,
// origin first). It reads the cut of the repository this test runs in and writes nothing.
func TestPlanDryRunReal(t *testing.T) {
	d := realDoor(t)
	repos := strings.Split(os.Getenv("SE_PLAN_REPOS"), ",")
	if repos[0] == "" {
		t.Skip("the dry run needs SE_PLAN_REPOS=owner/name,...")
	}
	top, err := filepath.Abs(filepath.Join("..", "..", "..", "..")) // se/internal/io/forge: the repository's top
	if err != nil {
		t.Fatal(err)
	}
	deps := issues.Deps{Files: osFiles(top), VC: origin("https://github.com/" + repos[0]),
		Clock: clock.Real{}, Host: readOnly{d}}
	r, err := issues.Write(deps, issues.Options{Repos: repos})
	if err != nil {
		t.Fatal(err)
	}
	t.Log("\n" + r.Text())
}

// readOnly fails every write: the dry run must make none.
type readOnly struct{ issues.Host }

var errWrite = errors.New("a write in a read-only run")

func (readOnly) Create(string, issues.NewIssue) (issues.Issue, error) {
	return issues.Issue{}, errWrite
}
func (readOnly) Update(string, int, issues.Change) (issues.Issue, error) {
	return issues.Issue{}, errWrite
}
func (readOnly) AddLabels(string, int, []string) error { return errWrite }
func (readOnly) Comment(string, int, string) error     { return errWrite }
func (readOnly) Link(string, int, int64) error         { return errWrite }
func (readOnly) Unlink(string, int, int64) error       { return errWrite }
func (readOnly) NewLabel(string, issues.Label) error   { return errWrite }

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
