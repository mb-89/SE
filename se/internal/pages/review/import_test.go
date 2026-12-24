package review

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	sio "se/internal/io"
)

// The fixtures of PG3.3 are made-up saved copies: a page with nodes, and obs-html's comment island.

type nd struct{ id, text string }

// comment is one made-up comment on a node (node "" for a reply, which answers inReplyTo).
func comment(id, author, created, text, node, quote, inReplyTo string) string {
	target := ""
	switch {
	case inReplyTo != "":
		target = fmt.Sprintf(`,"inReplyTo":%q`, inReplyTo)
	case quote != "":
		target = fmt.Sprintf(`,"target":{"chapter":"queue","node":%q,"quote":%q}`, node, quote)
	default:
		target = fmt.Sprintf(`,"target":{"chapter":"queue","node":%q}`, node)
	}
	return fmt.Sprintf(`{"id":%q,"author":%q,"created":%q,"state":"open","body":{"mediaType":"text/plain","text":%q}%s}`,
		id, author, created, text, target)
}

// savedCopy is a saved copy of the page file: its nodes, then the island with the comments.
func savedCopy(files string, nodes []nd, comments ...string) []byte {
	var b strings.Builder
	b.WriteString("<html><body>")
	for _, n := range nodes {
		fmt.Fprintf(&b, `<p id=%q>%s</p>`, n.id, n.text)
	}
	fmt.Fprintf(&b, `<script id="obs-comments" type="application/json" data-comment-island>{"version":1,"files":[%s],"comments":[%s],"decisions":[]}</script>`,
		files, strings.Join(comments, ","))
	b.WriteString("</body></html>")
	return []byte(b.String())
}

var (
	snap = []nd{{"n1", "First paragraph."}, {"n2", "The second paragraph says hello."}, {"n3", "Third paragraph."}}
	// today's page: the same paragraphs.
	today = Page{Name: "queue", File: "queue.md", Items: map[string]string{}, Nodes: []Node{
		{"n1", "First paragraph."}, {"n2", "The second paragraph says hello."}, {"n3", "Third paragraph."}}}
)

func ana(id, node string) string {
	return comment(id, "Ana Lima", "2026-12-14T09:00:00Z", "Ana on "+node, node, "", "")
}

func doImport(t *testing.T, in *Intake, p Page, copies ...[]byte) Report {
	t.Helper()
	r, err := in.Import(p, copies)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func storedIDs(t *testing.T, s *memStore, file string) []string {
	t.Helper()
	var o struct{ Comments []struct{ ID string } }
	if err := json.Unmarshal(s.files[file], &o); err != nil {
		t.Fatalf("%s: %v (%v)", file, err, keys(s.files))
	}
	var ids []string
	for _, c := range o.Comments {
		ids = append(ids, c.ID)
	}
	return ids
}

func storedTarget(t *testing.T, s *memStore, file, id string) map[string]any {
	t.Helper()
	var o struct {
		Comments []struct {
			ID     string
			Target map[string]any
		}
	}
	if err := json.Unmarshal(s.files[file], &o); err != nil {
		t.Fatal(err)
	}
	for _, c := range o.Comments {
		if c.ID == id {
			return c.Target
		}
	}
	t.Fatalf("%s has no %s", file, id)
	return nil
}

// P-T1: two copies merge at their places; a comment in both copies counts once.
// serves: F59.c, IF5.a
func TestTwoCopiesMergeAtTheirPlaces(t *testing.T) {
	in, s, n := rig()
	a := savedCopy(`"queue.md"`, snap, ana("c-ana-1", "n2"))
	b := savedCopy(`"queue.md"`, snap, ana("c-ana-1", "n2"),
		comment("c-ben-1", "Ben Ray", "2026-12-14T10:00:00Z", "Ben on n3", "n3", "", ""),
		comment("c-ben-2", "Ben Ray", "2026-12-14T10:01:00Z", "Ben answers Ana", "", "", "c-ana-1"))
	r := doImport(t, in, today, a, b)
	if r.Added != 3 || r.Changed != 0 || r.Same != 0 {
		t.Errorf("report %+v; want 3 added", r)
	}
	if got := storedIDs(t, s, "comments.ana-lima.json"); !reflect.DeepEqual(got, []string{"c-ana-1"}) {
		t.Errorf("Ana's set %v; want c-ana-1 once", got)
	}
	if got := storedIDs(t, s, "comments.ben-ray.json"); !reflect.DeepEqual(got, []string{"c-ben-1", "c-ben-2"}) {
		t.Errorf("Ben's set %v", got)
	}
	if tg := storedTarget(t, s, "comments.ben-ray.json", "c-ben-1"); tg["node"] != "n3" {
		t.Errorf("Ben's comment at %v; want n3", tg)
	}
	if len(r.Copies) != 2 || r.Copies[0].Refusal != "" || r.Copies[1].Refusal != "" {
		t.Errorf("copies %+v; want two taken", r.Copies)
	}
	if !reflect.DeepEqual(r.Copies[1].Authors, []string{"Ana Lima", "Ben Ray"}) {
		t.Errorf("authors of copy 2: %v", r.Copies[1].Authors)
	}
	if len(n.texts) != 3 { // P-T7
		t.Errorf("%d notes; want one per new entry (3): %q", len(n.texts), n.texts)
	}
}

// What a reader wrote is told before what they decided, whichever copy came first.
//
// serves: F59.c
func TestCommentsAreToldBeforeDecisions(t *testing.T) {
	in, _, _ := rig()
	decided := strings.Replace(string(savedCopy(`"queue.md"`, snap)), `"decisions":[]`,
		`"decisions":[{"id":"d-1","reviewer":"Ana Lima","created":"2026-12-14T09:00:00Z","target":{"chapter":"queue"},"state":"accepted"}]`, 1)
	r := doImport(t, in, today, []byte(decided), savedCopy(`"queue.md"`, snap, ana("c-ana-1", "n2")))
	if len(r.Said) != 2 || !strings.HasSuffix(r.Said[0], "Ana on n2") || !strings.Contains(r.Said[1], "accepted") {
		t.Errorf("told %q; want the comment first", r.Said)
	}
}

// P-T2: a lost place keeps the comment and names the nearest earlier node left.
// serves: F59.d
func TestLostPlaceNamesTheNearest(t *testing.T) {
	in, s, _ := rig()
	p := today
	p.Nodes = []Node{{"n1", "First paragraph."}, {"n3", "Third paragraph."}}
	c := comment("c-ana-1", "Ana Lima", "2026-12-14T09:00:00Z", "Lost", "n2", "second paragraph", "")
	r := doImport(t, in, p, savedCopy(`"queue.md"`, snap, c))
	want := []Placed{{ID: "c-ana-1", Author: "Ana Lima", Quote: "second paragraph", From: "n2", To: "n1", Near: "First paragraph.", Gone: true}}
	if !reflect.DeepEqual(r.Gone, want) || len(r.Moved) != 0 {
		t.Errorf("gone %+v moved %+v; want %+v", r.Gone, r.Moved, want)
	}
	if got := storedIDs(t, s, "comments.ana-lima.json"); len(got) != 1 {
		t.Errorf("the comment is not kept: %v", got)
	}
	if tg := storedTarget(t, s, "comments.ana-lima.json", "c-ana-1"); tg["node"] != "n1" || tg["quote"] != "second paragraph" {
		t.Errorf("target %v; want the nearest node n1 and the quote", tg)
	}
	if !strings.Contains(string(s.files["places.json"]), `"c-ana-1"`) || !strings.Contains(string(s.files["places.json"]), `"nearest":"n1"`) {
		t.Errorf("places.json: %s", s.files["places.json"])
	}
	if f, _ := feed(s); len(f) != 1 {
		t.Errorf("Feed gives %v; the place file must not go to obs", keys(f))
	}
}

// A paragraph that was written anew keeps its comment: most of the words are there still. One with other words is gone.
//
// serves: F59.c
func TestARewordedParagraphKeepsItsComment(t *testing.T) {
	const quote = "The file stands in the home folder and has the name books.txt."
	ns := []Node{{"n1", "First paragraph."}, {"n2", "A list. The file has the name lent.txt and stands in the home folder. More words of the list."},
		{"n3", "The file has the name lent.txt and stands in the home folder."}, {"n4", "The folder of the reader."}}
	if got := reworded(ns, quote); got != "n3" {
		t.Errorf("%q; want the shorter one that has the words", got)
	}
	if got := reworded(ns[:1], quote) + reworded(ns[3:], quote) + reworded(ns, "the file stands"); got != "" {
		t.Errorf("other words, or too few of them: %q", got)
	}
}

// P-T3: a paragraph that moved keeps its comment through the quote.
func TestMovedParagraphKeepsItsComment(t *testing.T) {
	in, s, _ := rig()
	p := today
	p.Nodes = []Node{{"n1", "First paragraph."}, {"n9", "A new line. The second paragraph says hello, again."}, {"n3", "Third paragraph."}}
	c := comment("c-ana-1", "Ana Lima", "2026-12-14T09:00:00Z", "Moved", "n2", "second paragraph", "")
	r := doImport(t, in, p, savedCopy(`"queue.md"`, snap, c))
	want := []Placed{{ID: "c-ana-1", Author: "Ana Lima", Quote: "second paragraph", From: "n2", To: "n9", Near: "A new line. The second paragraph says hello, again."}}
	if !reflect.DeepEqual(r.Moved, want) || len(r.Gone) != 0 {
		t.Errorf("moved %+v gone %+v; want %+v", r.Moved, r.Gone, want)
	}
	if tg := storedTarget(t, s, "comments.ana-lima.json", "c-ana-1"); tg["node"] != "n9" {
		t.Errorf("target %v; want n9", tg)
	}
	if _, ok := s.files["places.json"]; ok {
		t.Errorf("a moved comment is no lost place: %s", s.files["places.json"])
	}
}

// P-T4: no earlier node: the nearest later one; no node at all: the page top.
func TestNearestLaterThenTop(t *testing.T) {
	c := comment("c-ana-1", "Ana Lima", "2026-12-14T09:00:00Z", "Lost", "n1", "First", "")
	p := today
	p.Nodes = []Node{{"n2", "Else."}, {"n3", "Other."}}
	in, _, _ := rig()
	r := doImport(t, in, p, savedCopy(`"queue.md"`, snap, c))
	if len(r.Gone) != 1 || r.Gone[0].To != "n2" {
		t.Errorf("gone %+v; want the nearest later node n2", r.Gone)
	}
	p.Nodes = nil
	in, s, _ := rig()
	r = doImport(t, in, p, savedCopy(`"queue.md"`, snap, c))
	if len(r.Gone) != 1 || r.Gone[0].To != "" || !r.Gone[0].Gone {
		t.Errorf("gone %+v; want the page top (empty To)", r.Gone)
	}
	if tg := storedTarget(t, s, "comments.ana-lima.json", "c-ana-1"); tg["node"] != nil || tg["chapter"] != "queue" {
		t.Errorf("target %v; want the chapter and no node", tg)
	}
}

// P-T5: a copy of another page and a copy with no island are refused with the reason; the other copy is taken.
func TestOtherPageRefusedOtherTaken(t *testing.T) {
	in, s, _ := rig()
	other := savedCopy(`"other.md"`, snap, ana("c-x", "n1"))
	nothing := []byte("<html><body>nothing</body></html>")
	good := savedCopy(`"queue.md"`, snap, ana("c-ana-1", "n2"))
	r := doImport(t, in, today, other, nothing, good)
	if r.Added != 1 || len(r.Copies) != 3 {
		t.Fatalf("report %+v; want 1 added of 3 copies", r)
	}
	for _, i := range []int{0, 1} {
		for _, want := range []string{"expected", "remedy:"} {
			if !strings.Contains(r.Copies[i].Refusal, want) {
				t.Errorf("refusal of copy %d %q lacks %q", i, r.Copies[i].Refusal, want)
			}
		}
	}
	if !strings.Contains(r.Copies[0].Refusal, "other.md") {
		t.Errorf("the refusal does not name the page of the copy: %q", r.Copies[0].Refusal)
	}
	if r.Copies[2].Refusal != "" || storedIDs(t, s, "comments.ana-lima.json")[0] != "c-ana-1" {
		t.Errorf("the good copy is not taken: %+v", r.Copies[2])
	}
}

// P-T5b: when every copy is refused, the import says so as an error and writes nothing.
func TestAllRefusedIsAnError(t *testing.T) {
	in, s, _ := rig()
	_, err := in.Import(today, [][]byte{savedCopy(`"other.md"`, snap)})
	var r *sio.Refused
	if !errors.As(err, &r) || s.writes != 0 {
		t.Errorf("error %v, %d writes; want a refusal and no write", err, s.writes)
	}
}

// P-T6: a later version of one id wins and counts as changed; a repeat changes nothing; nothing is deleted.
func TestLaterVersionWins(t *testing.T) {
	in, s, n := rig()
	old := comment("c-ana-1", "Ana Lima", "2026-12-14T09:00:00Z", "old text", "n2", "", "")
	newer := strings.Replace(old, `"state":"open"`, `"modified":"2026-12-15T09:00:00Z","state":"open"`, 1)
	newer = strings.Replace(newer, "old text", "new text", 1)
	r := doImport(t, in, today, savedCopy(`"queue.md"`, snap, newer), savedCopy(`"queue.md"`, snap, old))
	if r.Added != 0 || r.Changed != 1 {
		t.Errorf("report %+v; want one changed (the copies differ)", r)
	}
	if !strings.Contains(string(s.files["comments.ana-lima.json"]), "new text") {
		t.Errorf("the older version won: %s", s.files["comments.ana-lima.json"])
	}
	writes, notes := s.writes, len(n.texts)
	r = doImport(t, in, today, savedCopy(`"queue.md"`, snap, newer))
	if r.Same != 1 || s.writes != writes || len(n.texts) != notes {
		t.Errorf("a repeat gives %+v, %d writes, %d notes; want 1 same and nothing new", r, s.writes-writes, len(n.texts)-notes)
	}
	// a copy of Ben alone does not delete Ana's stored comment
	r = doImport(t, in, today, savedCopy(`"queue.md"`, snap, comment("c-ben-1", "Ben Ray", "2026-12-14T10:00:00Z", "B", "n3", "", "")))
	if r.Result != (Result{Added: 1}) {
		t.Errorf("Ben's import counts %+v; want his comment alone", r.Result)
	}
	if got := storedIDs(t, s, "comments.ana-lima.json"); len(got) != 1 {
		t.Errorf("Ana's stored set after Ben's import: %v", got)
	}
}

// P-T7: each new entry is one note, with the notes' own text.
func TestEachNewEntryIsOneNote(t *testing.T) {
	in, _, n := rig()
	doImport(t, in, today, savedCopy(`"queue.md"`, snap, ana("c-ana-1", "n2")))
	want := []string{"Outside comment, not checked. Ana Lima on queue, at \"The second paragraph says hello.\": Ana on n2"}
	if !reflect.DeepEqual(n.texts, want) {
		t.Errorf("notes %q; want %q", n.texts, want)
	}
}

// A failing note keeps the store as it was, as the intake does (R9).
func TestImportNoteFailureKeepsStore(t *testing.T) {
	in, s, n := rig()
	n.fail = true
	if _, err := in.Import(today, [][]byte{savedCopy(`"queue.md"`, snap, ana("c-ana-1", "n2"))}); err == nil || s.writes != 0 {
		t.Errorf("error %v, %d writes; want an error and no write", err, s.writes)
	}
}
