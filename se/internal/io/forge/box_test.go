package forge

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"se/internal/issues"
)

const boxRepo = "acme/app"

// boxHub is a GitHub on loopback with issues, ETags, a rate count and a clock that only Sleep moves.
type boxHub struct {
	mu     sync.Mutex
	at     time.Time
	calls  []string // "<seconds> METHOD path status"
	paid   int
	fake   *issues.Fake
	waits  []int // the Retry-After of the next writes, in seconds
	slow   chan struct{}
	timers []func()
}

func (h *boxHub) now() time.Time { h.mu.Lock(); defer h.mu.Unlock(); return h.at }
func (h *boxHub) sleep(d time.Duration) {
	h.mu.Lock()
	h.at = h.at.Add(d)
	h.mu.Unlock()
}

// made gives the calls, without their time, and forgets them.
func (h *boxHub) made() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []string
	for _, c := range h.calls {
		_, c, _ = strings.Cut(c, " ")
		out = append(out, c)
	}
	h.calls = nil
	return strings.Join(out, ", ")
}

func (h *boxHub) serve(w http.ResponseWriter, r *http.Request) {
	if h.slow != nil {
		<-h.slow
	}
	path := strings.TrimPrefix(r.URL.Path, "/repos/"+boxRepo)
	status, body := http.StatusOK, any(nil)
	defer func() {
		h.mu.Lock()
		h.calls = append(h.calls, fmt.Sprintf("%d %s %s %d", h.at.Unix()-1_700_000_000, r.Method, path, status))
		h.mu.Unlock()
	}()
	if r.Method != http.MethodGet && len(h.waits) > 0 {
		w.Header().Set("Retry-After", fmt.Sprint(h.waits[0]))
		h.waits, status = h.waits[1:], http.StatusTooManyRequests
		w.WriteHeader(status)
		return
	}
	var in struct {
		Title, Body, State string
		Labels             *[]string
	}
	if r.Method != http.MethodGet {
		_ = json.NewDecoder(r.Body).Decode(&in)
	}
	n := 0
	_, _ = fmt.Sscanf(path, "/issues/%d", &n)
	switch {
	case path == "/issues": // a create
		body = issueOf(h.fake.Add(issues.Issue{Repo: boxRepo, Title: in.Title, Body: in.Body}))
	case strings.HasSuffix(path, "/comments"):
		_ = h.fake.Comment(boxRepo, n, in.Body)
	case r.Method == http.MethodPatch:
		h.fake.Edit(boxRepo, n, func(i *issues.Issue) {
			e := entry{change: issues.Change{Title: in.Title, Body: in.Body, State: in.State}}
			if *i = e.on(*i); in.Labels != nil {
				i.Labels = *in.Labels
			}
		})
		body = issueOf(h.fake.Now(boxRepo, n))
	default:
		body = issueOf(h.fake.Now(boxRepo, n))
	}
	b, _ := json.Marshal(body)
	if tag := fmt.Sprintf("%q", hashOf(b)); r.Method == http.MethodGet {
		w.Header().Set("ETag", tag)
		if r.Header.Get("If-None-Match") == tag {
			status = http.StatusNotModified
			w.WriteHeader(status)
			return
		}
	}
	h.mu.Lock()
	h.paid++
	h.mu.Unlock()
	_, _ = w.Write(b)
}

func hashOf(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }

func issueOf(i issues.Issue) map[string]any {
	ls := []map[string]string{}
	for _, l := range i.Labels {
		ls = append(ls, map[string]string{"name": l})
	}
	return map[string]any{"number": i.Number, "title": i.Title, "body": i.Body, "state": i.State, "labels": ls, "comments": i.Comments}
}

// newBox gives a box before a hub with five issues: body "old 1", labels a and b.
func newBox(t *testing.T) (*boxHub, *Box) {
	t.Helper()
	h := &boxHub{at: time.Unix(1_700_000_000, 0)}
	h.fake = issues.NewFake(h.now)
	for n := range 5 {
		h.fake.Add(issues.Issue{Repo: boxRepo, Title: "t", Body: fmt.Sprintf("old %d", n+1), Labels: []string{"a", "b"}})
	}
	srv := httptest.NewServer(http.HandlerFunc(h.serve))
	t.Cleanup(srv.Close)
	return h, &Box{Door: &Real{Base: srv.URL, Client: srv.Client(), Now: h.now}, Sleep: h.sleep,
		After: func(_ time.Duration, f func()) { h.timers = append(h.timers, f) }}
}

func must(t *testing.T, errs ...error) {
	t.Helper()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
}

func hasLabels(i issues.Issue, want ...string) bool { return slices.Equal(i.Labels, want) }

// A body edit and three label changes of one issue in the window are one PATCH. Every reader sees them at once, at no call.
func TestHeldWritesMergeIntoOnePatch(t *testing.T) {
	h, b := newBox(t)
	i, err := b.Update(boxRepo, 1, issues.Change{Body: "new"})
	must(t, err, b.AddLabels(boxRepo, 1, []string{"c", "x"}), b.RemoveLabels(boxRepo, 1, []string{"a", "x"}))
	if i.Body != "new" || h.made() != "GET /issues/1 200" {
		t.Errorf("the answer of the write: %+v", i)
	}
	if i, err = b.Issue(boxRepo, 1); err != nil || i.Body != "new" || !hasLabels(i, "b", "c") || h.made() != "" {
		t.Errorf("a read of the held write: %+v %v", i, err)
	}
	if now := h.fake.Now(boxRepo, 1); now.Body != "old 1" {
		t.Errorf("written before its time: %+v", now)
	}
	must(t, b.Flush())
	if got := h.made(); got != "GET /issues/1 304, PATCH /issues/1 200" {
		t.Errorf("sent: %s", got)
	}
	if now := h.fake.Now(boxRepo, 1); now.Body != "new" || !hasLabels(now, "b", "c") {
		t.Errorf("on GitHub: %+v", now)
	}
	must(t, b.AddLabels(boxRepo, 1, []string{"c"}), b.Flush()) // it has the label: nothing to write
	if got := h.made(); strings.Contains(got, "PATCH") {
		t.Errorf("a write that changes nothing: %s", got)
	}
}

func TestCommentsStayOwnCalls(t *testing.T) {
	h, b := newBox(t)
	must(t, b.Comment(boxRepo, 2, "one"), b.AddLabels(boxRepo, 2, []string{"c"}), b.Comment(boxRepo, 2, "two"), b.Flush())
	if got := h.made(); got != "GET /issues/2 200, PATCH /issues/2 200, POST /issues/2/comments 200, POST /issues/2/comments 200" {
		t.Errorf("sent: %s", got)
	}
}

// Within a moment every caller gets one answer; after it the read is conditional, and a 304 costs nothing.
func TestReadsAreSharedAndConditional(t *testing.T) {
	h, b := newBox(t)
	h.slow = make(chan struct{})
	var all sync.WaitGroup
	for range 10 {
		all.Go(func() {
			if i, err := b.Issue(boxRepo, 3); err != nil || i.Body != "old 3" {
				t.Errorf("%+v %v", i, err)
			}
		})
	}
	close(h.slow)
	all.Wait()
	if got := h.made(); got != "GET /issues/3 200" {
		t.Errorf("ten readers made: %s", got)
	}
	h.sleep(Fresh)
	if i, err := b.Issue(boxRepo, 3); err != nil || i.Body != "old 3" || h.made() != "GET /issues/3 304" || h.paid != 1 {
		t.Errorf("after a moment: %+v %v, paid %d", i, err, h.paid)
	}
}

func TestDrainKeepsThePace(t *testing.T) {
	h, b := newBox(t)
	for n := range 5 {
		must(t, b.AddLabels(boxRepo, n+1, []string{"c"}))
	}
	must(t, b.Flush())
	last := int64(-1)
	for _, c := range h.calls {
		var at int64
		_, _ = fmt.Sscan(c, &at)
		if strings.Contains(c, "PATCH") {
			if last >= 0 && at-last < 1 {
				t.Errorf("a burst: %q", h.calls)
			}
			last = at
		}
	}
	if last != 4 {
		t.Errorf("five writes ended after %d s, want 4: %q", last, h.calls)
	}
}

// While GitHub asks to wait, nothing is sent and nothing is lost. A long wait ends the Flush, and the next one sends all,
// with what was written meanwhile.
func TestWaitKeepsEverything(t *testing.T) {
	h, b := newBox(t)
	h.waits = []int{30}
	must(t, b.AddLabels(boxRepo, 1, []string{"c"}), b.Comment(boxRepo, 2, "x"), b.Flush())
	if now := h.fake.Now(boxRepo, 1); !hasLabels(now, "a", "b", "c") || h.fake.Now(boxRepo, 2).Comments != 1 || h.now().Unix()-1_700_000_000 < 30 {
		t.Errorf("after a short wait: %+v", now)
	}
	h.waits = []int{3600}
	_, err := b.Update(boxRepo, 3, issues.Change{Title: "one", Body: "first"})
	must(t, err, b.Comment(boxRepo, 4, "y"))
	var wait *issues.RateLimited
	if err := b.Flush(); !errors.As(err, &wait) || h.fake.Now(boxRepo, 3).Title != "t" {
		t.Fatalf("a long wait: %v", err)
	}
	_, err = b.Update(boxRepo, 3, issues.Change{Body: "second"})
	must(t, err, b.Flush())
	if now := h.fake.Now(boxRepo, 3); now.Title != "one" || now.Body != "second" || h.fake.Now(boxRepo, 4).Comments != 1 {
		t.Errorf("after the long wait: %+v", now)
	}
}

// A body that somebody else changed in the window is not written over; the labels go.
func TestChangedBodyAtFlush(t *testing.T) {
	h, b := newBox(t)
	_, err := b.Update(boxRepo, 1, issues.Change{Body: "mine"})
	must(t, err, b.AddLabels(boxRepo, 1, []string{"c"}))
	h.fake.Edit(boxRepo, 1, func(i *issues.Issue) { i.Body = "the body of a person" })
	if err := b.Flush(); !errors.Is(err, issues.ErrChanged) || !strings.Contains(err.Error(), "acme/app#1") {
		t.Errorf("%v", err)
	}
	if now := h.fake.Now(boxRepo, 1); now.Body != "the body of a person" || !hasLabels(now, "a", "b", "c") {
		t.Errorf("%+v", now)
	}
}

// With no Flush the timer sends a write after a minute. A create goes at once, after the held writes.
func TestHoldEndsAfterAMinute(t *testing.T) {
	h, b := newBox(t)
	must(t, b.AddLabels(boxRepo, 1, []string{"c"}))
	h.sleep(Hold)
	h.timers[0]()
	if !hasLabels(h.fake.Now(boxRepo, 1), "a", "b", "c") || len(h.timers) != 1 {
		t.Errorf("not sent after a minute: %s", h.made())
	}
	h.made()
	must(t, b.Comment(boxRepo, 2, "before"))
	if i, err := b.Create(boxRepo, issues.NewIssue{Title: "n", Body: "x"}); err != nil || i.Number != 6 {
		t.Errorf("%+v %v", i, err)
	}
	if got := h.made(); got != "POST /issues/2/comments 200, POST /issues 200" {
		t.Errorf("sent: %s", got)
	}
}
