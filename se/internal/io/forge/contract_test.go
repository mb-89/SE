package forge_test

// The hub of the contract suite (VC3.2, pulls_test.go): each case runs on the fake, and on the real door against the
// fake's HTTP side (D11). One fake, issues.Fake, serves both.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"se/internal/io/forge"
	"se/internal/issues"
)

const repo = "acme/app"

// hub is a GitHub on loopback over the one fake: lists with ETags (weak on a 200, strong on a 304), a rate count
// (a 200 costs 1, a 304 costs 0) and the cache hint of the real list (SP4 findings 4 and 6).
type hub struct {
	fake *issues.Fake
	srv  *httptest.Server

	mu    sync.Mutex
	rate  int
	calls []string // "METHOD path If-None-Match"
}

func newHub(t *testing.T, f *issues.Fake) *hub {
	h := &hub{fake: f}
	h.srv = httptest.NewServer(http.HandlerFunc(h.serve))
	t.Cleanup(h.srv.Close)
	return h
}

// door gives the real door on this hub, with the token t0ken.
func (h *hub) door(t *testing.T) *forge.Real {
	now := time.Unix(1_700_000_000, 0)
	return &forge.Real{Base: h.srv.URL, Token: "t0ken", Client: h.srv.Client(), Now: func() time.Time { return now }}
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
	if o, ok := h.forgeRoute(w, r); ok {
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
		h.rateHeaders(w)
		w.WriteHeader(http.StatusNotModified)
		return
	}
	h.count()
	w.Header().Set("ETag", "W/"+tag)
	h.rateHeaders(w)
	w.Header().Set("Cache-Control", "private, max-age=60, s-maxage=60")
	_, _ = w.Write(b)
}

// rateHeaders says what is left of 5000 calls an hour.
func (h *hub) rateHeaders(w http.ResponseWriter) {
	used := h.Rate()
	for k, v := range map[string]int{"Limit": 5000, "Remaining": 5000 - used, "Used": used} {
		w.Header().Set("X-RateLimit-"+k, fmt.Sprint(v))
	}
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
