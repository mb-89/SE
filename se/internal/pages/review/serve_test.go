package review

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io/fs"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/msg/kit"
)

// The command `se review import` (PG3.3 I7): its handler, in memory. The files door is a map.

func marked(page string, b []byte) []byte {
	return []byte(strings.Replace(string(b), "<html>", `<html><head><meta name="se-snapshot" content="page=`+page+`; rule=holds-all; id=x; made=2026-12-14T09:00:00Z"></head>`, 1))
}

func importer(files map[string][]byte) (*Importer, *memStore, *notes) {
	in, s, n := rig()
	return &Importer{
		Intake: in,
		Today: func(name string) (Page, error) {
			if name != "queue" {
				return Page{}, msg.Refuse(nil, "no page "+name, "a page of SE's page list", "ask for queue")
			}
			return today, nil
		},
		Read: func(p string) ([]byte, error) {
			if b, ok := files[p]; ok {
				return b, nil
			}
			return nil, fs.ErrNotExist
		},
	}, s, n
}

func ask(args map[string]any) *msg.Request {
	return &msg.Request{Kind: ImportName, Args: args, Actor: "person", Proof: "typed command"}
}

func answerOf(t *testing.T, ms []msg.Message, err error) *msg.Answer {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	a, ok := ms[0].(*msg.Answer)
	if !ok {
		t.Fatalf("answer is %T", ms[0])
	}
	return a
}

// P-T8: the command takes two copies; the page is the one the copies name; the answer lists copies, authors, counts.
func TestImportCommandTakesCopiesOfTheNamedPage(t *testing.T) {
	files := map[string][]byte{
		"a.html": marked("queue", savedCopy(`"queue.md"`, snap, ana("c-ana-1", "n2"))),
		"b.html": marked("queue", savedCopy(`"queue.md"`, snap, comment("c-ben-1", "Ben Ray", "2026-12-14T10:00:00Z", "Ben on n3", "n3", "", ""))),
	}
	m, s, _ := importer(files)
	ms, err := m.Answer(ask(map[string]any{"files": "a.html b.html"}))
	a := answerOf(t, ms, err)
	if !strings.Contains(a.Text, "took 2 of 2 copies of queue") || !strings.Contains(a.Text, "Ana Lima, Ben Ray") {
		t.Errorf("text %q", a.Text)
	}
	if !strings.Contains(strings.Join(a.Lines, "\n"), "added 2, changed 0, same 0") {
		t.Errorf("lines %q", a.Lines)
	}
	if len(s.files) == 0 {
		t.Error("nothing stored")
	}
}

// P-T9: a copy of another page and a file that is not there are refused with their reason; the other is taken.
func TestImportCommandRefusesOneCopyAndTakesTheOther(t *testing.T) {
	files := map[string][]byte{
		"a.html": marked("queue", savedCopy(`"queue.md"`, snap, ana("c-ana-1", "n2"))),
		"b.html": marked("plan", savedCopy(`"plan.md"`, snap, ana("c-ana-2", "n1"))),
	}
	m, _, _ := importer(files)
	ms, err := m.Answer(ask(map[string]any{"page": "queue", "files": "a.html b.html gone.html"}))
	a := answerOf(t, ms, err)
	all := strings.Join(a.Lines, "\n")
	for _, want := range []string{"refused b.html: is a copy of plan; expected a copy of queue", "refused gone.html: cannot be read", "taken a.html: Ana Lima"} {
		if !strings.Contains(all, want) {
			t.Errorf("lines lack %q:\n%s", want, all)
		}
	}
	if !strings.Contains(a.Text, "took 1 of 3") {
		t.Errorf("text %q", a.Text)
	}
}

// P-T10: a lost place is in the answer with its nearest place.
func TestImportCommandAnswersPlaceGone(t *testing.T) {
	files := map[string][]byte{
		"a.html": marked("queue", savedCopy(`"queue.md"`, append(snap, nd{"n9", "Gone paragraph."}),
			comment("c-ana-9", "Ana Lima", "2026-12-14T09:00:00Z", "about it", "n9", "", ""))),
	}
	m, _, _ := importer(files)
	ms, err := m.Answer(ask(map[string]any{"files": "a.html"}))
	a := answerOf(t, ms, err)
	if all := strings.Join(a.Lines, "\n"); !strings.Contains(all, `place gone, of the comment of Ana Lima on "Gone paragraph."`) || !strings.Contains(all, `nearest place is "Third paragraph."`) {
		t.Errorf("lines:\n%s", all)
	}
}

// P-T11: no files, no page named, copies of two pages, an unknown page and all copies refused are refusals with the
// three parts of Q5.
func TestImportCommandRefusals(t *testing.T) {
	q := marked("queue", savedCopy(`"queue.md"`, snap, ana("c-ana-1", "n2")))
	files := map[string][]byte{"q.html": q, "p.html": marked("plan", q), "bare.html": q[:0], "x.html": []byte("<html>no island</html>")}
	cases := []struct {
		name string
		args map[string]any
		want string
	}{
		{"no files", map[string]any{}, "no copy is given"},
		{"no page named", map[string]any{"files": "x.html"}, "no copy names its page"},
		{"two pages", map[string]any{"files": "q.html p.html"}, "more than one page"},
		{"unknown page", map[string]any{"page": "nope", "files": "q.html"}, "no page nope"},
		{"all refused", map[string]any{"page": "queue", "files": "x.html"}, "no copy was taken (copy 1: the file holds 0 comment islands; expected one island"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m, s, _ := importer(files)
			_, err := m.Answer(ask(c.args))
			r := kit.Refused(t, err)
			if !strings.Contains(r.Cause, c.want) {
				t.Errorf("cause %q; want %q", r.Cause, c.want)
			}
			if len(s.files) != 0 {
				t.Errorf("stored %v on a refusal", keys(s.files))
			}
		})
	}
	var r *msg.Refusal
	if _, err := mustImporter(files).Answer(&msg.Answer{}); !errors.As(err, &r) {
		t.Errorf("a message that is no request: %v", err)
	}
}

func mustImporter(files map[string][]byte) *Importer { m, _, _ := importer(files); return m }

// The page of a copy is read from the meta of its marker, and today's nodes by the reader of a copy (I3).
func TestCopyPageAndTodayNodes(t *testing.T) {
	if got := CopyPage(marked("queue", []byte("<html></html>"))); got != "queue" {
		t.Errorf("copyPage %q", got)
	}
	if got := CopyPage([]byte("<html></html>")); got != "" {
		t.Errorf("copyPage of a bare file %q", got)
	}
	nodes := TodayNodes([]byte(`<html><body><h2 id="queue:intro">Intro</h2><p id="n1">One <b>two</b></p></body></html>`))
	if len(nodes) != 2 || nodes[1].ID != "n1" || nodes[1].Text != "One two" {
		t.Errorf("nodes %+v", nodes)
	}
}

// A page that obs-html wrote keeps the HTML of its chapters in gzipped data and draws it at run time: the nodes of
// the copy are read from there, by data-node-id, in order (found by the real run, B-7).
func TestNodesOfObsHTMLCopy(t *testing.T) {
	var gz bytes.Buffer
	w := gzip.NewWriter(&gz)
	chapter := `<h1 data-node-id="section-1">Queue</h1>` + "\n" + `<p data-node-id="paragraph-a">Press <b>Bless</b>.</p>` + "\n" + `<p data-node-id="paragraph-b">Second.</p>`
	data, _ := json.Marshal(map[string]any{"chapters": []any{map[string]any{"html": chapter, "sourceFilePath": "queue.md"}}})
	w.Write(data)
	w.Close()
	page := `<html><body><input id="comment-reviewer"><script id="artifact-data" type="application/octet-stream" data-compression="gzip">` +
		base64.StdEncoding.EncodeToString(gz.Bytes()) + `</script></body></html>`
	got := TodayNodes([]byte(page))
	if len(got) != 3 || got[0].ID != "section-1" || got[1].ID != "paragraph-a" || got[1].Text != "Press Bless ." && got[1].Text != "Press Bless." || got[2].ID != "paragraph-b" {
		t.Errorf("nodes %+v; want the three blocks in order, none of the page's controls", got)
	}
}
