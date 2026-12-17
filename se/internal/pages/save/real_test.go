package save

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"se/internal/io/files"
	"se/internal/io/programs"
	"strings"
	"sync"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/pages/frame"
)

// The real suite meets obs-html and Chromium (SE_REAL=1): obs-html as in the frame's real suite, SE_OBS_STYLE
// set, and node with the container's Playwright. PG1.5's page test kit is not in this base; testdata/drive.cjs
// stands in for it.

const edited = "zq-answer-7"

// realPage builds a page with one property editor through the real frame and gives its absolute path.
func realPage(t *testing.T) string {
	t.Helper()
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	for _, p := range []string{"obs-document", "obs-html", "node"} {
		if _, err := exec.LookPath(p); err != nil {
			t.Fatalf("%s is not installed; see the frame's real suite and the container's Playwright", p)
		}
	}
	style := os.Getenv("SE_OBS_STYLE")
	if style == "" {
		t.Fatal("SE_OBS_STYLE is not set; see the frame's real suite")
	}
	f := frame.Frame{ // the doors as a main builds them (AT1.5 B9)
		Programs: func(env []string) frame.Runner { return programs.Real{Env: append(os.Environ(), env...)} },
		Files:    files.Real{Rules: files.Rules{Temp: os.TempDir()}},
		Style:    style,
	}
	f.Clock = clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))
	f.Temp = t.TempDir()
	out := filepath.Join(t.TempDir(), "WP-12.html")
	p := frame.Page{Title: "Work item", Views: []frame.View{{Note: frame.Note{
		Slug: "item", Title: "Item", Fields: map[string]any{"answer": "first"},
		Body: "The item.\n\n```property-editor\nversion: 1\nfield: answer\nlabel: Answer\n```\n",
	}}}}
	if err := f.Build(p, out); err != nil {
		t.Fatal(err)
	}
	return out
}

// pageServer stands in for PG1.2's server: it serves the page and records the answers posted to it.
type pageServer struct {
	*httptest.Server
	mu    sync.Mutex
	posts []string
	drop  bool // drop each post's connection, as a server that stopped after the page opened
}

func newPageServer(t *testing.T, page string) *pageServer {
	t.Helper()
	s := &pageServer{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && s.drop {
			if c, _, err := w.(http.Hijacker).Hijack(); err == nil {
				_ = c.Close()
			}
			return
		}
		if r.Method == http.MethodPost {
			b, _ := io.ReadAll(r.Body)
			s.mu.Lock()
			s.posts = append(s.posts, string(b))
			s.mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"written":"answers.json"}`))
			return
		}
		http.ServeFile(w, r, page)
	}))
	t.Cleanup(s.Close)
	return s
}

// Serve is the hook: the page's served address with its answers token.
func (s *pageServer) Serve(_ context.Context, file string) (string, error) {
	return s.URL + "/" + filepath.Base(file) + "?obs-answers=t1", nil
}

func drive(t *testing.T, ask map[string]any, out any) {
	t.Helper()
	b, _ := json.Marshal(ask)
	cmd := exec.Command("node", filepath.Join("testdata", "drive.cjs"), string(b))
	var stderr strings.Builder
	cmd.Stderr = &stderr
	got, err := cmd.Output()
	if err != nil {
		t.Fatalf("drive %v: %v\n%s", ask["mode"], err, stderr.String())
	}
	if err := json.Unmarshal(got, out); err != nil {
		t.Fatalf("drive %v: %v: %s", ask["mode"], err, got)
	}
}

type edit struct {
	Notices     []string
	ScrollWidth int
	Saved       string
	Announcer   string
	Reopened    string
}

func checkEdit(t *testing.T, e edit) {
	t.Helper()
	if e.Reopened != edited {
		t.Errorf("the saved copy, reopened, shows %q; want %q", e.Reopened, edited)
	}
	if e.ScrollWidth > 412 {
		t.Errorf("the page is %d px wide at 412 px: sideways scroll (DEC-U45)", e.ScrollWidth)
	}
}

// S-8: obs-html's answers canary and Decide agree on the same links.
func TestRealRuleMatchesThePage(t *testing.T) {
	page := realPage(t)
	s := newPageServer(t, page)
	served := s.URL + "/WP-12.html"
	d, err := Open(context.Background(), page, nil)
	if err != nil {
		t.Fatal(err)
	}
	links := []string{d.Link, d.Link + "?obs-answers=t",
		served, served + "?obs-answers=", served + "?obs-live=t", served + "?obs-answers=t"}
	var sends map[string]bool
	drive(t, map[string]any{"mode": "rule", "links": links}, &sends)
	for _, l := range links {
		if page := sends[l]; page != (Decide(l) == Send) {
			t.Errorf("%s: the page sends %v; Decide says %q", l, page, Decide(l))
		}
	}
	if !sends[served+"?obs-answers=t"] {
		t.Error("the page does not send from its served address with a token")
	}
}

// S-9, the card's "downloaded elsewhere": no server, no picker.
func TestRealDownloadedWhereNoPicker(t *testing.T) {
	page := realPage(t)
	d, err := Open(context.Background(), page, nil)
	if err != nil {
		t.Fatal(err)
	}
	if d.Path != Fallback {
		t.Fatalf("Open with no server: %+v; want save", d)
	}
	var e edit
	drive(t, map[string]any{"mode": "edit", "link": d.Link, "picker": "none",
		"out": filepath.Join(t.TempDir(), "WP-12-download.html")}, &e)
	checkEdit(t, e)
	if e.Saved != "download" || !strings.HasPrefix(e.Announcer, "Download started.") {
		t.Errorf("saved by %q, announcer %q; want a download", e.Saved, e.Announcer)
	}
	if n := strings.Join(e.Notices, " | "); !strings.Contains(n, "Sending is not available here") {
		t.Errorf("Send with no server says %q; want it not sent", n)
	}
}

// S-10, the card's "saved in place": a served page writes through a file handle.
func TestRealSavedThroughHandle(t *testing.T) {
	page := realPage(t)
	d, err := Open(context.Background(), page, newPageServer(t, page))
	if err != nil {
		t.Fatal(err)
	}
	var e edit
	drive(t, map[string]any{"mode": "edit", "link": d.Link, "picker": "handle",
		"out": filepath.Join(t.TempDir(), "WP-12-saved.html")}, &e)
	checkEdit(t, e)
	if e.Saved != "handle" || e.Announcer != "HTML saved." {
		t.Errorf("saved by %q, announcer %q; want the handle and \"HTML saved.\"", e.Saved, e.Announcer)
	}
}

// S-11: a served page sends its edit to its own address.
func TestRealSendReachesTheServer(t *testing.T) {
	page := realPage(t)
	s := newPageServer(t, page)
	d, err := Open(context.Background(), page, s)
	if err != nil {
		t.Fatal(err)
	}
	if d.Path != Send {
		t.Fatalf("Open with a server: %+v; want send", d)
	}
	var e edit
	drive(t, map[string]any{"mode": "edit", "link": d.Link, "picker": "handle",
		"out": filepath.Join(t.TempDir(), "WP-12-sent.html")}, &e)
	s.mu.Lock()
	posts := s.posts
	s.mu.Unlock()
	if len(posts) != 1 {
		t.Fatalf("the server got %d posts; want 1", len(posts))
	}
	var got struct {
		Edits []struct{ Note, Field, Value string }
	}
	if err := json.Unmarshal([]byte(posts[0]), &got); err != nil || len(got.Edits) != 1 ||
		got.Edits[0].Field != "answer" || got.Edits[0].Value != edited {
		t.Errorf("the server got %s; want one edit of answer to %q", posts[0], edited)
	}
	if n := strings.Join(e.Notices, " | "); !strings.Contains(n, "sent") || strings.Contains(n, "not sent") {
		t.Errorf("Send says %q; want it sent", n)
	}
	if testing.Verbose() {
		t.Logf("notices: %q", e.Notices)
	}
}

// S-12: the server is gone when the person sends: the page says not sent, and Save still keeps the edit.
func TestRealSendFailsOverToSave(t *testing.T) {
	page := realPage(t)
	s := newPageServer(t, page)
	s.drop = true
	d, err := Open(context.Background(), page, s)
	if err != nil {
		t.Fatal(err)
	}
	var e edit
	drive(t, map[string]any{"mode": "edit", "link": d.Link, "picker": "handle",
		"out": filepath.Join(t.TempDir(), "WP-12-failed.html")}, &e)
	checkEdit(t, e)
	if n := strings.Join(e.Notices, " | "); !strings.Contains(n, "Not sent") || !strings.Contains(n, "kept in the page") {
		t.Errorf("Send to a gone server says %q; want not sent and kept", n)
	}
	if e.Announcer != "HTML saved." {
		t.Errorf("Save after a failed send says %q; want \"HTML saved.\"", e.Announcer)
	}
}
