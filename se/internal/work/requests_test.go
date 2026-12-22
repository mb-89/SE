package work

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"se/internal/io/forge"
	"se/internal/work/plan"
)

// github is a server that lists n cards, 100 on a page, and counts the requests: full ones, which cost of the quota,
// and conditional ones that found nothing new, which cost nothing.
type github struct {
	mu         sync.Mutex
	full, free int
}

func (g *github) serve(n int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		g.mu.Lock()
		defer g.mu.Unlock()
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		page = max(page, 1)
		tag := fmt.Sprintf(`"%d"`, page)
		if r.Header.Get("If-None-Match") == tag {
			g.free++
			w.WriteHeader(http.StatusNotModified)
			return
		}
		g.full++
		w.Header().Set("ETag", tag)
		if page*100 < n {
			w.Header().Set("Link", fmt.Sprintf(`<http://%s/repos/o/r/issues?page=%d>; rel="next"`, r.Host, page+1))
		}
		cards := []map[string]any{}
		for i := (page - 1) * 100; i < min(page*100, n); i++ {
			cards = append(cards, map[string]any{"number": i + 1, "title": fmt.Sprintf("P%d a card", i), "state": "open",
				"labels": []map[string]string{{"name": "se:package"}}})
		}
		_ = json.NewEncoder(w).Encode(cards)
	}
}

// What a fresh hub asks of GitHub for a plan as large as SE's, 439 cards, with three clones of the repository open: one
// request per 100 cards, once for all clones, and nothing of the quota in the minutes after it.
func TestAFreshHubReadsThePlanOnce(t *testing.T) {
	g := &github{}
	s := httptest.NewServer(g.serve(439))
	defer s.Close()
	var ds doors
	var wg sync.WaitGroup
	for range 3 {
		f, err := forge.NewFrom(map[string]string{"GH_TOKEN": "t"}, nil, time.Now)
		if err != nil {
			t.Fatal(err)
		}
		f.Base = s.URL
		h := ds.of(f, "o/r")
		wg.Go(func() {
			for range 2 { // the start, and the next minute
				if p, err := plan.ReadAll(h, "o/r"); err != nil || len(p.Packages) != 439 {
					t.Errorf("the plan: %d cards %v; want 439", len(p.Packages), err)
				}
			}
		})
	}
	wg.Wait()
	if g.full != 5 {
		t.Errorf("%d requests of the quota, %d free; want 5 of the quota", g.full, g.free)
	}
	other, _ := forge.NewFrom(map[string]string{"GH_TOKEN": "another"}, nil, time.Now)
	if ds.of(other, "o/r") != other {
		t.Error("another token reads with the door of the first one")
	}
}
