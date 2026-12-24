package forms

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html"
	"os"
	"regexp"
	"strings"
	"testing"

	"se/internal/api"
	"se/internal/io/files"
	"se/internal/io/files/filerules"
	"se/internal/io/programs"
	"se/internal/msg"
	"se/internal/pages/data"
	"se/internal/pages/frame"
	"se/internal/pages/review"
	"se/internal/testkit/real"
)

const shape = "# Shape\n\nOne command prints one line. It answers [the need](need.md).\n\n## Parts\n\nThe store keeps the notes.\n\nThe reader reads them.\n"

// blocks builds a page as obs does it for this test: each block of the text is a node, named after its words.
func blocks(p frame.Page) ([]byte, error) {
	var b strings.Builder
	b.WriteString("<html><head></head><body>")
	for _, t := range strings.Split(p.Views[0].Body, "\n\n") {
		if t = strings.TrimSpace(t); t != "" {
			sum := sha256.Sum256([]byte(t))
			fmt.Fprintf(&b, `<p data-node-id="n%s">%s</p>`, hex.EncodeToString(sum[:4]), html.EscapeString(t))
		}
	}
	for name, text := range p.Files {
		fmt.Fprintf(&b, "<!-- %s %s -->", name, text)
	}
	return []byte(b.String() + "</body></html>"), nil
}

// commented is the copy as a reader without SE sends it back, with a comment on the block that has the words at.
func commented(t *testing.T, page, at, author, text string) string {
	t.Helper()
	m := regexp.MustCompile(`data-node-id="(n\w+)">(` + at + `[^<]*)`).FindStringSubmatch(page)
	if m == nil {
		t.Fatalf("the copy has no block %q:\n%s", at, page)
	}
	island := fmt.Sprintf(`<script id="obs-comments" type="application/json" data-comment-island>{"version":1,"files":["manifest.md"],"comments":[{"id":"c-%s","author":%q,`+
		`"created":"2026-12-22T10:00:00Z","state":"open","body":{"mediaType":"text/plain","text":%q},"target":{"chapter":"shape","node":%q,"quote":%q}}],"decisions":[]}</script>`,
		strings.ToLower(author), author, text, m[1], m[2])
	return strings.Replace(page, "</body>", island+"</body>", 1)
}

// annComment gives the comment in the island of the copy.
func annComment(t *testing.T, page string) string {
	t.Helper()
	m := regexp.MustCompile(`"comments":\[(\{.*?\}\})\],"decisions"`).FindStringSubmatch(page)
	if m == nil {
		t.Fatal("no comment in the copy")
	}
	return m[1]
}

// Story 15 with obs itself (SE_REAL=1): a comment that a reader saved into the copy comes back at its paragraph, obs builds the next
// copy with it, and when the paragraph is gone the comment is named with the nearest one.
//
// serves: IF5.a
func TestRealReviewCopyComesBack(t *testing.T) {
	style := real.Obs(t)
	w := newWorld(t, map[string]string{"docs/shape.md": shape})
	disk := files.Real{Rules: filerules.Rules{Temp: os.TempDir()}}
	w.pages.Build = builder(frame.Frame{Programs: func(env []string) frame.Runner { return programs.Real{Env: append(os.Environ(), env...)} },
		Files: disk, Clock: w.pages.Clock, Style: style, Temp: t.TempDir()}, func(string) bool { return true })
	copyOf := func() string {
		d, err := w.pages.document("docs/shape.md")
		if err != nil {
			t.Fatal(err)
		}
		c, err := d.Content(data.Ask{})
		if err != nil {
			t.Fatal(err)
		}
		b, err := w.pages.Build(data.Place(data.Marker{Page: d.Name, Made: w.pages.Clock.Now()}, c))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	first, node := copyOf(), ""
	for _, n := range review.TodayNodes([]byte(first)) {
		if n.Text == "The store keeps the notes." {
			node = n.ID
		}
	}
	comments := fmt.Sprintf(`{"version":1,"files":["manifest.md"],"comments":[{"id":"c-1","author":"Ann","created":"2026-12-22T10:00:00Z","state":"open",`+
		`"body":{"mediaType":"text/plain","text":"What does it hide?"},"target":{"chapter":"shape","node":%q}}],"decisions":[]}`, node)
	island := regexp.MustCompile(`(?s)(<script id="obs-comments"[^>]*>).*?(</script>)`)
	if node == "" || !island.MatchString(first) {
		t.Fatalf("obs-html gives no node %q, or no place for comments", node)
	}
	back := island.ReplaceAll([]byte(first), []byte("${1}"+comments+"${2}"))
	take := func() review.Report {
		p, err := w.pages.today("docs/shape.md")
		if err != nil {
			t.Fatal(err)
		}
		rep, err := (&review.Intake{Store: w.pages.comments("docs/shape.md"), Notes: silent{}}).Import(p, [][]byte{back})
		if err != nil {
			t.Fatal(err)
		}
		return rep
	}
	if rep := take(); rep.Added != 1 || len(rep.Gone)+len(rep.Moved) != 0 || !strings.Contains(copyOf(), "What does it hide?") {
		t.Errorf("%+v", rep)
	}
	_ = w.tree.Seed("docs/shape.md", []byte(strings.Replace(shape, "The store keeps the notes.\n\n", "", 1)))
	if rep := take(); len(rep.Gone) != 1 || rep.Gone[0].To == "" || !strings.Contains(copyOf(), "What does it hide?") {
		t.Errorf("the paragraph is gone: %+v", rep)
	}
}

// silent takes each note.
type silent struct{}

func (silent) Add(string) (string, error) { return "", nil }

// Story 15: a document goes out as one file, two readers without SE comment on it, and each comment comes back at its place: as a note
// with the words that it is on, and in the next copy. A comment whose block is gone goes to the nearest one, and is named. No
// text of the document changes.
//
// serves: F59.c, IF5.a
func TestADocumentGoesOutAndItsCommentsComeBack(t *testing.T) {
	w := newWorld(t, map[string]string{"docs/shape.md": shape})
	w.pages.Build = blocks
	var notes []string
	var from msg.Request // who asked for the last note
	stop, err := w.learn.Answer("notes/add", func(ask msg.Message) ([]msg.Message, error) {
		from = *ask.(*msg.Request)
		if p := from.Args["path"]; p != "docs/shape.md" && from.Actor == "agent" { // the comment of a form is on no document
			t.Errorf("a comment names the file %v", p)
		}
		notes = append(notes, fmt.Sprint(from.Args["text"]))
		return []msg.Message{&msg.Answer{Text: "noted as n-1a"}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	if stop, err = w.pages.Serve(); err != nil {
		t.Fatal(err)
	}
	defer stop()
	ask := func(name string, args map[string]any) *msg.Answer {
		t.Helper()
		ms, err := w.agent.Call(name, &msg.Request{Kind: name, Actor: "agent", Session: "s-1", Args: args})
		if err != nil {
			t.Fatal(err)
		}
		return ms[0].(*msg.Answer)
	}
	sent := ask(data.SnapshotName, map[string]any{"page": "docs/shape.md"}).Link
	b, _ := w.tree.Read(sent)
	page := string(b)
	if !strings.Contains(page, `"tableRowsOneLine":false`) {
		t.Error("the copy cuts the cells of a table")
	}
	if !strings.HasPrefix(sent, "review/docs-shape-") || !strings.Contains(page, "It answers the need.") || strings.Contains(page, "need.md") {
		t.Fatalf("the copy %s:\n%s", sent, page)
	}
	changed := strings.Replace(shape, "\n\nThe reader reads them.", "", 1)
	_ = w.tree.Seed("docs/shape.md", []byte(changed))
	_ = w.tree.Seed("back/ann (1).html", []byte(commented(t, page, "The store", "Ann", "What does it hide?")))
	_ = w.tree.Seed("back/ben.html", []byte(commented(t, page, "The reader", "Ben", "Reads whom?")))
	ann := ask(Name, map[string]any{"file": "back/ann (1).html"})
	ben := ask(Name, map[string]any{"file": "back/ben.html"})
	if len(notes) != 2 || from.Session != "s-1" || !strings.HasSuffix(notes[0], `Ann on docs/shape.md, at "The store keeps the notes.": What does it hide?`) || !strings.Contains(strings.Join(ann.Lines, "\n"), "\nn-1a: Ann on ") {
		t.Errorf("%q\n%q", notes, ann.Lines)
	}
	if s := strings.Join(ben.Lines, "\n"); !strings.Contains(s, "place gone, of the comment of Ben") {
		t.Errorf("a comment whose block is gone: %s", s)
	}
	if again := ask(Name, map[string]any{"file": "back/ben.html"}); len(notes) != 2 || !strings.Contains(strings.Join(again.Lines, " "), "added 0") {
		t.Errorf("the same copy twice: %q %q", notes, again.Lines)
	}
	b, _ = w.tree.Read(ask(data.SnapshotName, map[string]any{"page": "docs/shape.md"}).Link)
	if !strings.Contains(string(b), "What does it hide?") || !strings.Contains(string(b), "Reads whom?") {
		t.Errorf("the next copy lacks the comments:\n%s", b)
	}
	// the second round: Kim resolves the comment of Ann, and Ben's is closed here; the copies after it come in all the same
	open := func(ids ...string) {
		var ms []msg.Message
		for _, id := range ids {
			ms = append(ms, &msg.Note{ID: id, Session: "s-1"})
		}
		if err := w.learn.Write("notes/open", ms...); err != nil {
			t.Fatal(err)
		}
	}
	open(api.NoteID("s-1", notes[0]))
	b, _ = w.tree.Read(ask(data.SnapshotName, map[string]any{"page": "docs/shape.md"}).Link)
	if s := string(b); !regexp.MustCompile(`(?s)"id": "c-ann".*?"state": "open"`).MatchString(s) || !regexp.MustCompile(`(?s)"id": "c-ben".*?"state": "resolved"`).MatchString(s) {
		t.Errorf("the state of the comments in the next copy:\n%s", s)
	}
	kim := strings.Replace(commented(t, page, "The store", "Kim", "Fine."), `"decisions":[]`, `"decisions":[],"states":[{"id":"s-kim","author":"Kim","created":"2026-12-22T11:00:00Z","state":"resolved","target":"c-ann"}]`, 1)
	kim = strings.Replace(kim, `"comments":[`, `"comments":[`+annComment(t, commented(t, page, "The store", "Ann", "What does it hide?"))+",", 1)
	_ = w.tree.Seed("back/kim.html", []byte(kim))
	if s := strings.Join(ask(Name, map[string]any{"file": "back/kim.html"}).Lines, "\n"); !strings.Contains(s, `Kim resolved a comment on docs/shape.md, at "The store keeps the notes.": What does it hide?`) || len(notes) != 3 ||
		!strings.Contains(s, "still open, "+api.NoteID("s-1", notes[0])+`: Ann on docs/shape.md, at "The store keeps the notes.": What does it hide?`) {
		t.Errorf("Kim resolves a comment, and has one of their own: %q %q", s, notes)
	}
	_ = w.tree.Seed("back/lee.html", []byte(commented(t, page, "The store", "Lee", "And now?")))
	if s := strings.Join(ask(Name, map[string]any{"file": "back/lee.html"}).Lines, "\n"); !strings.Contains(s, "And now?") {
		t.Errorf("a copy after a resolve: %q", s)
	}
	if b, _ = w.tree.Read("docs/shape.md"); string(b) != changed {
		t.Errorf("the document changed:\n%s", b)
	}
	// a form that comes back is asked for in the name of whoever sent it
	_ = w.tree.Seed("back/form.html", append(w.requirement("", map[string]any{}, aRequirement("F2")), `<textarea id="se-comment">Too slow.</textarea>`...))
	form := &msg.Request{Kind: Name, Actor: "person", Proof: "typed command", Session: "s-7", Args: map[string]any{"file": "back/form.html", "to": f1}}
	if ms, err := w.agent.Call(Name, form); err != nil || ms[0].(*msg.Answer).Link != f1 || from.Session != "s-7" || from.Actor != "person" || from.Proof != "typed command" {
		t.Errorf("the comment of a form: %+v %v", from, err)
	}
	for _, bad := range []string{"docs/none.md", "../out.md"} {
		if _, err := w.agent.Call(data.SnapshotName, &msg.Request{Kind: data.SnapshotName, Actor: "agent", Args: map[string]any{"page": bad}}); err == nil || !strings.Contains(err.Error(), bad) {
			t.Errorf("%s goes out: %v", bad, err)
		}
	}
}
