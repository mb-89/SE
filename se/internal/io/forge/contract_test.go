package forge_test

// The contract suite of the issue port (VC3.1): each case runs on the fake, and on the real door against the fake's
// HTTP side (D11). One fake, issues.Fake, serves both.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"se/internal/io/forge"
	"se/internal/issues"
)

const repo = "acme/app"

// hub is a GitHub on loopback over the one fake: issues with ETags (weak on a 200, strong on a 304), a rate count
// (a 200 costs 1, a 304 costs 0) and the cache hint of the real list (SP4 findings 4 and 6).
type hub struct {
	fake *issues.Fake
	srv  *httptest.Server

	mu    sync.Mutex
	rate  int
	calls []string // "METHOD path If-None-Match"
}

var (
	oneIssue  = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/issues/(\d+)$`)
	allIssues = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/issues$`)
	oneLabel  = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/issues/(\d+)/labels/(.+)$`)
)

func newHub(t *testing.T, f *issues.Fake) *hub {
	h := &hub{fake: f}
	h.srv = httptest.NewServer(http.HandlerFunc(h.serve))
	t.Cleanup(h.srv.Close)
	return h
}

// door gives the real door on this hub, with the token t0ken.
func (h *hub) door(t *testing.T) *forge.Real {
	now := time.Unix(1_700_000_000, 0)
	d, err := forge.New(map[string]string{forge.TokenEnv: "t0ken"}, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	d.Base, d.Client = h.srv.URL, h.srv.Client()
	return d
}

func (h *hub) Rate() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.rate
}

func (h *hub) Calls() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]string(nil), h.calls...)
}

func asJSON(i issues.Issue) map[string]any {
	ls := []map[string]any{}
	for _, l := range i.Labels {
		ls = append(ls, map[string]any{"name": l})
	}
	return map[string]any{"number": i.Number, "id": i.ID, "title": i.Title, "body": i.Body, "state": i.State,
		"labels": ls, "comments": i.Comments, "repository_url": "https://api.github.com/repos/" + i.Repo,
		"issue_dependencies_summary": map[string]any{"total_blocked_by": i.BlockedBy}}
}

func (h *hub) serve(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	h.calls = append(h.calls, r.Method+" "+r.URL.Path+" "+r.Header.Get("If-None-Match"))
	h.mu.Unlock()
	if r.Header.Get("Authorization") != "Bearer t0ken" {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message":"Bad credentials"}`))
		return
	}
	var out any
	if m := oneLabel.FindStringSubmatch(r.URL.Path); m != nil && r.Method == http.MethodDelete {
		n, _ := strconv.Atoi(m[2])
		if err := h.fake.RemoveLabel(m[1], n, m[3]); err != nil {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"Label does not exist"}`))
			return
		}
		h.count()
		_, _ = w.Write([]byte(`[]`))
		return
	}
	if m := oneIssue.FindStringSubmatch(r.URL.Path); m != nil {
		n, _ := strconv.Atoi(m[2])
		if n < 1 || n > len(h.fake.All(m[1])) {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"Not Found"}`))
			return
		}
		if r.Method == http.MethodPatch {
			var in struct{ Body string }
			_ = json.NewDecoder(r.Body).Decode(&in)
			i, err := h.fake.Update(m[1], n, issues.Change{Body: in.Body})
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			h.count()
			_ = json.NewEncoder(w).Encode(asJSON(i))
			return
		}
		out = asJSON(h.fake.Now(m[1], n))
	} else if m := allIssues.FindStringSubmatch(r.URL.Path); m != nil && r.Method == http.MethodGet {
		list := []map[string]any{}
		want := strings.Split(r.URL.Query().Get("labels"), ",")
		for _, i := range h.fake.All(m[1]) {
			all := true
			for _, l := range want {
				all = all && (l == "" || i.Has(l))
			}
			if all {
				list = append(list, asJSON(i))
			}
		}
		out = list
	} else if o, ok := h.forgeRoute(w, r); ok {
		if o == nil {
			return // the route has answered
		}
		out = o
	} else {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	b, _ := json.Marshal(out)
	sum := sha256.Sum256(b)
	tag := `"` + hex.EncodeToString(sum[:8]) + `"`
	if inm := r.Header.Get("If-None-Match"); inm == tag || inm == "W/"+tag {
		w.Header().Set("ETag", tag)
		w.WriteHeader(http.StatusNotModified)
		return
	}
	h.count()
	w.Header().Set("ETag", "W/"+tag)
	w.Header().Set("Cache-Control", "private, max-age=60, s-maxage=60")
	_, _ = w.Write(b)
}

func (h *hub) count() {
	h.mu.Lock()
	h.rate++
	h.mu.Unlock()
}

// world is a repository with 12 issues: odd ones are packages, 12 is a package with the body "plan of WP-12".
func world() *issues.Fake {
	f := issues.NewFake(func() time.Time { return time.Unix(1_700_000_000, 0) })
	for n := 1; n <= 12; n++ {
		ls := []string{"bug"}
		if n%2 == 1 || n == 12 {
			ls = []string{"se:package", "se:iter-2"}
		}
		f.Add(issues.Issue{Repo: repo, Title: fmt.Sprintf("WP-%d", n), Body: fmt.Sprintf("plan of WP-%d", n), Labels: ls})
	}
	f.SetLink(repo, 12, f.Now(repo, 1).ID)
	return f
}

// each runs a case on the fake and on the real door over the fake.
func each(t *testing.T, run func(t *testing.T, host issues.Host, f *issues.Fake)) {
	t.Run("fake", func(t *testing.T) {
		f := world()
		run(t, f, f)
	})
	t.Run("real", func(t *testing.T) {
		f := world()
		run(t, newHub(t, f).door(t), f)
	})
}

// H1: Get gives the fields of the issue protocol.
func TestGetGivesTheIssue(t *testing.T) {
	each(t, func(t *testing.T, host issues.Host, _ *issues.Fake) {
		i, err := host.Get(repo, 12)
		if err != nil {
			t.Fatal(err)
		}
		if i.Repo != repo || i.Number != 12 || i.Title != "WP-12" || i.Body != "plan of WP-12" || i.State != "open" ||
			strings.Join(i.Labels, ",") != "se:package,se:iter-2" || i.BlockedBy != 1 {
			t.Fatalf("got %+v", i)
		}
	})
}

// H8: a missing issue is ErrNotFound.
func TestGetMissingIsNotFound(t *testing.T) {
	each(t, func(t *testing.T, host issues.Host, _ *issues.Fake) {
		if _, err := host.Get(repo, 99); !errors.Is(err, issues.ErrNotFound) {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
}

// H4: List with the package label gives the package issues only.
func TestListGivesThePackages(t *testing.T) {
	each(t, func(t *testing.T, host issues.Host, _ *issues.Fake) {
		is, err := host.List(repo, []string{"se:package"})
		if err != nil {
			t.Fatal(err)
		}
		var ns []string
		for _, i := range is {
			ns = append(ns, strconv.Itoa(i.Number))
		}
		if strings.Join(ns, ",") != "1,3,5,7,9,11,12" {
			t.Fatalf("got %v", ns)
		}
	})
}

// H5: write once. A write after a read sets the body; after an outside change it is refused and writes nothing.
func TestWriteOnce(t *testing.T) {
	each(t, func(t *testing.T, host issues.Host, f *issues.Fake) {
		o := &issues.Once{Host: host}
		if _, err := o.Read(repo, 12); err != nil {
			t.Fatal(err)
		}
		i, err := o.Write(repo, 12, "plan of WP-12, with its field report", "")
		if err != nil {
			t.Fatal(err)
		}
		if i.Body != "plan of WP-12, with its field report" || f.Now(repo, 12).Body != i.Body {
			t.Fatalf("answer %q, host %q", i.Body, f.Now(repo, 12).Body)
		}
		f.Edit(repo, 12, func(i *issues.Issue) { i.Body = "the person's edit" })
		_, err = o.Write(repo, 12, "the worker's second write", "")
		var c *issues.Changed
		if !errors.As(err, &c) || c.Ref != repo+"#12" {
			t.Fatalf("want Changed for %s#12, got %v", repo, err)
		}
		if f.Now(repo, 12).Body != "the person's edit" {
			t.Fatalf("a refused write wrote: %q", f.Now(repo, 12).Body)
		}
	})
}

// H5b: a label change by another writer does not block a write of the body.
func TestWriteOnceIgnoresLabels(t *testing.T) {
	each(t, func(t *testing.T, host issues.Host, f *issues.Fake) {
		o := &issues.Once{Host: host}
		if _, err := o.Read(repo, 12); err != nil {
			t.Fatal(err)
		}
		f.Edit(repo, 12, func(i *issues.Issue) { i.Labels = append(i.Labels, "se:build") })
		if _, err := o.Write(repo, 12, "new body", ""); err != nil {
			t.Fatal(err)
		}
	})
}

// H6: a write with no earlier read reads, then writes.
func TestWriteWithNoReadBefore(t *testing.T) {
	each(t, func(t *testing.T, host issues.Host, f *issues.Fake) {
		o := &issues.Once{Host: host}
		if _, err := o.Write(repo, 12, "field report of WP-12", ""); err != nil {
			t.Fatal(err)
		}
		if f.Now(repo, 12).Body != "field report of WP-12" {
			t.Fatalf("body %q", f.Now(repo, 12).Body)
		}
	})
}

// H7: 65,536 two-byte characters are written; 65,537 characters are refused before any request.
func TestWriteRefusesALongBody(t *testing.T) {
	each(t, func(t *testing.T, host issues.Host, f *issues.Fake) {
		o := &issues.Once{Host: host}
		if _, err := o.Write(repo, 12, strings.Repeat("ä", issues.Limit), ""); err != nil {
			t.Fatal(err)
		}
		n := len(f.Writes())
		_, err := o.Write(repo, 12, strings.Repeat("a", issues.Limit+1), "")
		var long *issues.TooLong
		if !errors.As(err, &long) || long.Chars != issues.Limit+1 {
			t.Fatalf("want TooLong with %d, got %v", issues.Limit+1, err)
		}
		if len(f.Writes()) != n {
			t.Fatalf("a refused write wrote: %v", f.Writes()[n:])
		}
	})
}

// H11 (MSG1.6 D5): RemoveLabel removes one label and keeps the others.
func TestRemoveLabel(t *testing.T) {
	each(t, func(t *testing.T, host issues.Host, f *issues.Fake) {
		if err := host.RemoveLabel(repo, 12, "se:iter-2"); err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(f.Now(repo, 12).Labels, ","); got != "se:package" {
			t.Fatalf("labels %q", got)
		}
	})
}

// H12 (MSG1.6 D4): a write that names the hash it read is refused when the body changed, also through a new Once
// (a hub restart keeps no hash); with the hash of the body on the forge it writes.
func TestWriteWithHashAfterRestart(t *testing.T) {
	each(t, func(t *testing.T, host issues.Host, f *issues.Fake) {
		read, err := (&issues.Once{Host: host}).Read(repo, 12)
		if err != nil {
			t.Fatal(err)
		}
		f.Edit(repo, 12, func(i *issues.Issue) { i.Body = "the person's edit" })
		restarted := &issues.Once{Host: host}
		_, err = restarted.Write(repo, 12, "field report", issues.Hash(read.Body))
		var c *issues.Changed
		if !errors.As(err, &c) {
			t.Fatalf("want Changed, got %v", err)
		}
		if f.Now(repo, 12).Body != "the person's edit" {
			t.Fatalf("a refused write wrote: %q", f.Now(repo, 12).Body)
		}
		if _, err := (&issues.Once{Host: host}).Write(repo, 12, "field report", issues.Hash("the person's edit")); err != nil {
			t.Fatal(err)
		}
		if f.Now(repo, 12).Body != "field report" {
			t.Fatalf("body %q", f.Now(repo, 12).Body)
		}
	})
}

// H2: a second read of an unchanged issue sends If-None-Match and costs no rate (the card's test).
func TestUnchangedIssueCostsNoRate(t *testing.T) {
	h := newHub(t, world())
	d := h.door(t)
	if _, err := d.Get(repo, 12); err != nil {
		t.Fatal(err)
	}
	before := h.Rate()
	for range 20 {
		i, err := d.Get(repo, 12)
		if err != nil {
			t.Fatal(err)
		}
		if i.Body != "plan of WP-12" {
			t.Fatalf("a 304 gave %+v", i)
		}
	}
	if h.Rate() != before {
		t.Fatalf("rate %d -> %d", before, h.Rate())
	}
	calls := h.Calls()
	for _, c := range calls[1:] {
		if len(strings.Fields(c)) != 3 {
			t.Fatalf("a read without If-None-Match: %q", c)
		}
	}
}

// H9: no local cache. The hub answers max-age=60; a change right after a read shows in the next read.
func TestNoLocalCache(t *testing.T) {
	f := world()
	h := newHub(t, f)
	d := h.door(t)
	if _, err := d.Get(repo, 12); err != nil {
		t.Fatal(err)
	}
	f.Edit(repo, 12, func(i *issues.Issue) { i.Body = "changed" })
	i, err := d.Get(repo, 12)
	if err != nil {
		t.Fatal(err)
	}
	if i.Body != "changed" {
		t.Fatalf("a stale read: %q", i.Body)
	}
}

// H10: GITHUB_TOKEN serves when GH_TOKEN is not set; with neither, the door is refused.
func TestTokenFromEither(t *testing.T) {
	now := func() time.Time { return time.Unix(0, 0) }
	d, err := forge.New(map[string]string{"GITHUB_TOKEN": "t2"}, now)
	if err != nil || d.Token != "t2" {
		t.Fatalf("GITHUB_TOKEN: %v %+v", err, d)
	}
	d, err = forge.New(map[string]string{"GITHUB_TOKEN": "t2", forge.TokenEnv: "t1"}, now)
	if err != nil || d.Token != "t1" {
		t.Fatalf("GH_TOKEN first: %v", err)
	}
	if _, err := forge.New(map[string]string{}, now); err == nil {
		t.Fatal("no token: want a refusal")
	}
}
