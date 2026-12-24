package data

import (
	"errors"
	"strings"
	"testing"
	"time"

	"se/internal/msg"
	"se/internal/pages/frame"
)

// refusal checks that err is a refusal with cause, expectation and remedy, and that its cause holds want.
func refusal(t *testing.T, err error, want string) {
	t.Helper()
	var r *msg.Refusal
	if !errors.As(err, &r) {
		t.Fatalf("got %v; want a refusal", err)
	}
	if r.Cause == "" || r.Expectation == "" || r.Remedy == "" || !strings.Contains(r.Cause, want) {
		t.Errorf("refusal %+v; want cause, expectation and remedy, and %q in the cause", r, want)
	}
}

// keepOne is a rule that keeps only the item wp-12, after the person chose "include: yes" where it asks.
type keepOne struct {
	ask  bool
	seen map[string]string
}

func (k *keepOne) Name() string { return "keep-one" }
func (k *keepOne) Questions() []Question {
	if !k.ask {
		return nil
	}
	return []Question{{Key: "include", Text: "Include the current rows?", Options: []string{"yes", "no"}}}
}
func (k *keepOne) Holds(p frame.Page, choices map[string]string) (frame.Page, error) {
	k.seen = choices
	v := p.Views[0]
	v.Items = v.Items[:1]
	return frame.Page{Title: p.Title, Views: []frame.View{v}}, nil
}

// S-1: a page with no rule is refused with cause, expectation and remedy, and the page is named.
func TestPageWithoutRuleIsRefused(t *testing.T) {
	w := newWorld(t)
	must(t, w.list.Register(Page{Name: "plan", Kind: Vault, Content: threeNotes}))
	_, err := Snapshot(w.list, w.doors(), Ask{Workspace: "ws"}, "plan", nil)
	refusal(t, err, "plan")
	if len(w.reviewFiles()) != 0 {
		t.Errorf("files %v; want none", w.reviewFiles())
	}
	_, err = Snapshot(w.list, w.doors(), Ask{Workspace: "ws"}, "nosuch", nil)
	refusal(t, err, "nosuch")
}

// S-2: a rule that keeps one of three notes gives a snapshot with that note only.
func TestSnapshotHoldsWhatTheRuleSays(t *testing.T) {
	w := newWorld(t)
	must(t, w.list.Register(Page{Name: "rows", Kind: Vault, Content: threeNotes, Rule: &keepOne{}}))
	r, err := Snapshot(w.list, w.doors(), Ask{Workspace: "ws"}, "rows", nil)
	must(t, err)
	got := string(w.files[r.Path])
	if !strings.Contains(got, "Twelve.") || strings.Contains(got, "Fourteen.") {
		t.Errorf("snapshot %q; want wp-12 and not wp-14", got)
	}
}

// S-3: a document page with HoldsAll keeps every note and every field.
func TestDocumentHoldsAll(t *testing.T) {
	w := newWorld(t)
	must(t, w.list.Register(Page{Name: "doc", Kind: Vault, Document: true, Content: threeNotes, Rule: HoldsAll{}}))
	r, err := Snapshot(w.list, w.doors(), Ask{Workspace: "ws"}, "doc", nil)
	must(t, err)
	got := string(w.files[r.Path])
	for _, s := range []string{"The work.", "Twelve.", "Fourteen.", "open: 2", "state: blessed", "state: open"} {
		if !strings.Contains(got, s) {
			t.Errorf("snapshot lacks %q:\n%s", s, got)
		}
	}
	p, _ := threeNotes(Ask{})
	kept, err := HoldsAll{}.Holds(p, nil)
	must(t, err)
	if len(kept.Views[0].Items) != 2 || kept.Views[0].Fields["open"] != 2 {
		t.Errorf("HoldsAll gave %+v; want the whole page", kept)
	}
}

// idOf gives the ID of a snapshot from its path review/<page>-<ID>.html.
func idOf(path string) string {
	base := strings.TrimSuffix(strings.TrimPrefix(path, ReviewDir), ".html")
	return base[strings.Index(base, "-")+1:]
}

// S-5: a rule with a question and no choice answers with the question and builds nothing; with the choice it
// builds, and the rule sees the choice. A choice outside the options is refused.
func TestQuestionsBeforeSnapshot(t *testing.T) {
	w := newWorld(t)
	k := &keepOne{ask: true}
	must(t, w.list.Register(Page{Name: "rows", Kind: Vault, Content: threeNotes, Rule: k}))
	r, err := Snapshot(w.list, w.doors(), Ask{Workspace: "ws"}, "rows", nil)
	must(t, err)
	if r.Path != "" || len(r.Questions) != 1 || r.Questions[0].Key != "include" || len(w.reviewFiles()) != 0 {
		t.Fatalf("without a choice: %+v, files %v; want the question and no file", r, w.reviewFiles())
	}
	_, err = Snapshot(w.list, w.doors(), Ask{Workspace: "ws"}, "rows", map[string]string{"include": "maybe"})
	refusal(t, err, "maybe")
	r, err = Snapshot(w.list, w.doors(), Ask{Workspace: "ws"}, "rows", map[string]string{"include": "yes"})
	must(t, err)
	if r.Path == "" || k.seen["include"] != "yes" {
		t.Errorf("with the choice: %+v, the rule saw %v; want a file and include=yes", r, k.seen)
	}
}

// S-6: the meta carries page, rule, ID and the clock's time; the visible line carries the page and the time;
// Place puts the line first.
func TestMarkerInEverySnapshot(t *testing.T) {
	w := newWorld(t)
	for _, name := range []string{"status"} {
		r, err := Snapshot(w.list, w.doors(), Ask{Workspace: "ws"}, name, nil)
		must(t, err)
		got := string(w.files[r.Path])
		m := Marker{Page: name, Rule: "holds-all",
			ID: idOf(r.Path), Made: now}
		for _, s := range []string{m.Meta(), m.Line()} {
			if s == "" || !strings.Contains(got, s) {
				t.Errorf("%s snapshot lacks %q:\n%s", name, s, got)
			}
		}
		for _, s := range []string{name, "holds-", m.ID, "2026-12-14T09:00:00Z"} {
			if !strings.Contains(m.Meta(), s) {
				t.Errorf("meta %q lacks %q", m.Meta(), s)
			}
		}
		if !strings.Contains(m.Line(), name) || !strings.Contains(m.Line(), "2026-12-14 09:00 UTC") {
			t.Errorf("line %q; want the page and the time", m.Line())
		}
	}
	p, _ := threeNotes(Ask{})
	m := Marker{Page: "status", Rule: "holds-all", ID: "x", Made: now}
	placed := Place(m, p)
	if !strings.HasPrefix(placed.Views[0].Body, "> [!info] "+m.Line()) || p.Views[0].Body != "The work." {
		t.Errorf("Place gave %q; want the line first, and the page given unchanged", placed.Views[0].Body)
	}
}

// S-7: a snapshot never goes live: no obs-live, no obs-answers, no server address.
func TestSnapshotNeverGoesLive(t *testing.T) {
	w := newWorld(t)
	r, err := Snapshot(w.list, w.doors(), Ask{Workspace: "ws"}, "status", nil)
	must(t, err)
	got := string(w.files[r.Path])
	if got == "" {
		t.Fatal("no snapshot")
	}
	for _, s := range []string{"obs-live", "obs-answers", "127.0.0.1", "se-page="} {
		if strings.Contains(got, s) {
			t.Errorf("snapshot holds %q", s)
		}
	}
}

// S-8: the declared output is review/<page>-<ID>.html; review/ is in .git/info/exclude once over two snapshots;
// two snapshots of one page are two files.
func TestSnapshotGoesToReviewOutOfGit(t *testing.T) {
	w := newWorld(t)
	r1, err := Snapshot(w.list, w.doors(), Ask{Workspace: "ws"}, "status", nil)
	must(t, err)
	w.clock.Advance(time.Second)
	r2, err := Snapshot(w.list, w.doors(), Ask{Workspace: "ws"}, "status", nil)
	must(t, err)
	for _, r := range []Result{r1, r2} {
		if !strings.HasPrefix(r.Path, "review/status-") || !strings.HasSuffix(r.Path, ".html") {
			t.Errorf("path %q; want review/status-<ID>.html", r.Path)
		}
	}
	if r1.Path == r2.Path || len(w.reviewFiles()) != 2 {
		t.Errorf("paths %q and %q, files %v; want two files", r1.Path, r2.Path, w.reviewFiles())
	}
	if strings.Join(w.git.lines, ",") != "review/" {
		t.Errorf(".git/info/exclude: %v; want review/ once", w.git.lines)
	}
}

// The file of a page is the page as it was drawn, whole, with the marker in its head, its line at the end of what is read, and the
// dictation. Two pages of one time have two files, and each is drawn for the workspace and the choices of the ask.
//
// serves: F59.a, IF4.g
func TestAFileIsThePageWithItsMarker(t *testing.T) {
	const meta = `<meta name="se-snapshot" content="page=docs/a.md; rule=holds-all; id=ID; made=2026-12-14T09:00:00Z">`
	const line, script = "<p class=\"marker\">Static snapshot of docs/a.md, 2026-12-14 09:00 UTC</p>\n", "<script id=\"se-dictate\">\n</script>\n"
	for page, want := range map[string]string{
		"<!doctype html><HEAD lang=en><b></HEAD><body><main>x</main></body>": "<!doctype html><HEAD lang=en>" + meta + "<b></HEAD><body><main>x" + line + "</main>" + script + "</body>",
		"x": meta + "x" + line + script,
	} {
		w := newWorld(t)
		must(t, w.list.Register(Page{Name: "docs/a.md", Kind: Ready, Rule: HoldsAll{}, Bytes: func(a Ask, c map[string]string) ([]byte, error) {
			return []byte(a.Workspace[len("ws"):] + page + c["more"]), nil
		}}))
		m := &Module{List: w.list, Workspace: "ws", Snap: w.doors()}
		link := func(choices string) string {
			ms, err := m.Snapshot(&msg.Request{Kind: SnapshotName, Args: map[string]any{"page": "docs/a.md", "choices": choices}})
			return answer(t, ms, err).Link
		}
		first := link("")
		id := strings.TrimSuffix(strings.TrimPrefix(first, "review/docs-a-"), ".html")
		if file := strings.Replace(string(w.files[first]), dictation, "", 1); file != strings.Replace(want, "id=ID", "id="+id, 1) || !strings.HasPrefix(id, "20261214T090000Z-") {
			t.Errorf("%s: %s\n%s\nwant %s", page, first, file, want)
		}
		if link(" more = y ,") == first || len(w.files) != 2 {
			t.Errorf("another page of the same time: %v", w.reviewFiles())
		}
	}
}
