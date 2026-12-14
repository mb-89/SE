package pagespike

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The island of an old obs-html page, as book-out/se-book.html carries it.
const oldEmpty = `<!doctype html><html><body>
<script id="obs-comments" type="application/json" data-comment-island>{"version":1,"files":[],"comments":[],"decisions":[]}</script>
</body></html>`

// A saved copy as the browser serializes it: the boolean attribute gets ="",
// and the page script names the island only by its attribute.
const saved = `<!DOCTYPE html><html><head>
<script id="se-data" type="application/json">{"note":"WP-1","fields":[{"name":"title","value":"Old"}]}</script>
<script id="obs-comments" type="application/json" data-comment-island="">{"version":1,"files":[],"names":["Ann"],` +
	`"comments":[` +
	`{"id":"comment-1","author":"Ann","created":"2026-01-01T10:00:00.000Z","state":"open","target":{"note":"WP-1","field":"title"},"body":{"mediaType":"text/plain","text":"Ends with \u003c/script\u003e here"}},` +
	`{"id":"comment-2","author":"Ann","created":"2026-01-01T10:01:00.000Z","state":"open","target":{"note":"WP-1","field":"title"},"body":{"mediaType":"text/plain","text":"A reply"},"inReplyTo":"comment-1"}],` +
	`"decisions":[{"id":"decision-1","reviewer":"Ann","created":"2026-01-01T10:03:00.000Z","target":{"note":"WP-1"},"state":"accepted"}],` +
	`"states":[{"id":"state-1","author":"Ann","created":"2026-01-01T10:02:00.000Z","target":"comment-1","state":"resolved"}],` +
	`"edits":[` +
	`{"id":"edit-1","author":"Ann","created":"2026-01-01T10:00:00.000Z","note":"WP-1","field":"title","value":"First"},` +
	`{"id":"edit-2","author":"Ann","created":"2026-01-01T10:05:00.000Z","note":"WP-1","field":"title","value":"Second"},` +
	`{"id":"edit-3","author":"Ann","created":"2026-01-01T10:04:00.000Z","note":"WP-1","field":"owner","value":"Bob"}]}</script>
<script>const island = document.querySelector("[data-comment-island]");</script>
</head><body></body></html>`

func TestReadsTheOldIsland(t *testing.T) {
	is, err := Read([]byte(oldEmpty))
	if err != nil {
		t.Fatalf("old island: %v", err)
	}
	if is.Version != 1 || len(is.Comments) != 0 || len(is.Decisions) != 0 {
		t.Fatalf("old island read as %+v", is)
	}
}

func TestReadsAllChanges(t *testing.T) {
	is, err := Read([]byte(saved))
	if err != nil {
		t.Fatalf("saved copy: %v", err)
	}
	if len(is.Comments) != 2 || is.Comments[1].InReplyTo != "comment-1" {
		t.Fatalf("comments: %+v", is.Comments)
	}
	if got := *is.Comments[0].Body.Text; got != "Ends with </script> here" {
		t.Fatalf("comment text: %q", got)
	}
	if got := is.CommentState(is.Comments[0]); got != "resolved" {
		t.Fatalf("comment state: %q", got)
	}
	if len(is.Decisions) != 1 || is.Decisions[0].State != "accepted" {
		t.Fatalf("decisions: %+v", is.Decisions)
	}
	vals := is.Values()
	if vals["WP-1"]["title"] != "Second" || vals["WP-1"]["owner"] != "Bob" {
		t.Fatalf("values: %v", vals)
	}
}

func TestRefusesACopyWithoutOneIsland(t *testing.T) {
	if _, err := Read([]byte("<html><body>no island</body></html>")); err == nil ||
		!strings.Contains(err.Error(), "Expected one comment island") {
		t.Fatalf("no island: %v", err)
	}
	two := oldEmpty + oldEmpty
	if _, err := Read([]byte(two)); err == nil || !strings.Contains(err.Error(), "Expected one comment island") {
		t.Fatalf("two islands: %v", err)
	}
}

func TestRefusesWhatFromCoreRefuses(t *testing.T) {
	cases := map[string]string{
		"version":   `{"version":2,"comments":[],"decisions":[]}`,
		"no lists":  `{"version":1}`,
		"state":     `{"version":1,"comments":[{"id":"c","state":"gone","body":{"text":""}}],"decisions":[]}`,
		"no text":   `{"version":1,"comments":[{"id":"c","state":"open","body":{}}],"decisions":[]}`,
		"same id":   `{"version":1,"comments":[{"id":"c","state":"open","body":{"text":""}},{"id":"c","state":"open","body":{"text":""}}],"decisions":[]}`,
		"orphan":    `{"version":1,"comments":[{"id":"c","state":"open","body":{"text":""},"inReplyTo":"x"}],"decisions":[]}`,
		"decision":  `{"version":1,"comments":[],"decisions":[{"id":"d","reviewer":"A","target":{"note":"n"},"state":"maybe"}]}`,
		"state ref": `{"version":1,"comments":[],"decisions":[],"states":[{"id":"s","target":"x","state":"open"}]}`,
		"edit":      `{"version":1,"comments":[],"decisions":[],"edits":[{"id":"e","note":"","field":"f","value":"v"}]}`,
	}
	for name, island := range cases {
		page := `<script id="obs-comments" type="application/json" data-comment-island>` + island + `</script>`
		if _, err := Read([]byte(page)); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestRenderedPageHasOneEmptyIsland(t *testing.T) {
	page, err := Render(Sample(20), "http://127.0.0.1:1")
	if err != nil {
		t.Fatal(err)
	}
	is, err := Read(page)
	if err != nil {
		t.Fatalf("rendered page: %v", err)
	}
	if len(is.Comments)+len(is.Decisions)+len(is.Edits) != 0 {
		t.Fatalf("new page has changes: %+v", is)
	}
	if n := len(page); n > 200*1024 {
		t.Fatalf("page of 20 fields is %d bytes, over 200 KB", n)
	}
}

// The test of the bless: the copies the browser saved (testdata/browser, from run.mjs)
// carry every change the run made, and the Go reader finds them in the island alone.
func TestBrowserCopiesCarryAllChanges(t *testing.T) {
	for _, name := range []string{"saved-in-place.html", "saved-download.html"} {
		page, err := os.ReadFile(filepath.Join("testdata", "browser", name))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		is, err := Read(page)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		vals := is.Values()["WP-12"]
		if vals["title"] != "Save in place" || vals["owner"] != "Ann <ann>" || vals["field-07"] != "</script> stays text" {
			t.Errorf("%s: values %v", name, vals)
		}
		if len(is.Comments) != 2 || is.Comments[1].InReplyTo != is.Comments[0].ID {
			t.Errorf("%s: comments %+v", name, is.Comments)
		} else if is.CommentState(is.Comments[0]) != "resolved" {
			t.Errorf("%s: first comment not resolved", name)
		}
		if len(is.Decisions) != 1 || is.Decisions[0].State != "accepted" {
			t.Errorf("%s: decisions %+v", name, is.Decisions)
		}
	}
}
