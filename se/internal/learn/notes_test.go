package learn

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.yaml.in/yaml/v3"

	"se/internal/errid"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/learn/notes"
	"se/internal/learn/retro"
	"se/internal/log"
	"se/internal/msg"
	"se/internal/sedoc"
	"se/internal/testkit/hubkit"
	"se/std"
)

// noteBus is a bus of one workspace with nothing on it: a hub that just started.
func noteBus(t *testing.T) *hub.Bus {
	t.Helper()
	c := clock.Real{}
	b, err := hub.OpenStatic(hub.NewStatic(c), c, "proj-0000abcd", hubkit.Contracts(t), hub.Options{Wait: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	return b
}

// busHub gives the bus as the hub of a call.
type busHub struct{ *hub.Bus }

func (h busHub) Port(i string) (sio.HubPort, error) { return h.Bus.Port(i) }

// noteStore is the stored bucket of the notes: it outlasts a hub.
func noteStore(t *testing.T) hub.Bucket {
	t.Helper()
	conn := hub.NewStatic(clock.Real{}).Conn()
	t.Cleanup(conn.Close)
	b, err := conn.Bucket(log.NotesBucket("proj-0000abcd"), hub.File)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// serveNotes answers notes/local on b from store.
func serveNotes(t *testing.T, b *hub.Bus, store hub.Bucket) {
	t.Helper()
	p, err := b.Port(log.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	stop, err := p.Answer(log.NotesName, log.NewNotes(store).Local)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
}

// capture answers notes/add on b, as the daemon does.
func capture(t *testing.T, b *hub.Bus) {
	t.Helper()
	t.Cleanup(Starter(func(string) bool { return true })("/w/a", busHub{b}))
}

// take sends a note of the person in the session; "" is the shell.
func take(t *testing.T, b *hub.Bus, session, text string) error {
	t.Helper()
	p, err := b.Port("agent")
	if err != nil {
		t.Fatal(err)
	}
	ms, err := p.Call(notes.AddName, &msg.Request{Kind: notes.AddName, Args: map[string]any{"text": text}, Actor: "person", Session: session})
	if err == nil && !strings.HasPrefix(ms[0].(*msg.Answer).Text, "noted n-") {
		t.Errorf("the answer %q", ms[0].(*msg.Answer).Text)
	}
	return err
}

// openIs waits until notes/open holds n notes, none with its text.
func openIs(t *testing.T, b *hub.Bus, n int) {
	t.Helper()
	p, err := b.Port("work")
	if err != nil {
		t.Fatal(err)
	}
	var v sio.Value
	for range 1000 { // a hang guard: the first count runs beside the start
		if v, err = p.Read(notes.OpenName); err == nil && v.Provided && len(v.Messages) == n {
			for _, m := range v.Messages {
				if m.(*msg.Note).Text != "" {
					t.Errorf("notes/open holds the text %q", m.(*msg.Note).Text)
				}
			}
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("notes/open: %d notes, known %v, %v; want %d", len(v.Messages), v.Provided, err, n)
}

// Story 7: se note list gives the person each open note with its text, and an agent none.
func TestThePersonReadsTheOpenNotes(t *testing.T) {
	b := noteBus(t)
	serveNotes(t, b, noteStore(t))
	capture(t, b)
	for _, text := range []string{"one", "two"} {
		if err := take(t, b, "s-1", text); err != nil {
			t.Fatal(err)
		}
	}
	p, err := b.Port("shell")
	if err != nil {
		t.Fatal(err)
	}
	list := func(actor, proof string) ([]msg.Message, error) {
		return p.Call(notes.ListName, &msg.Request{Kind: notes.ListName, Args: map[string]any{}, Actor: actor, Proof: proof})
	}
	ms, err := list("person", "typed command")
	var got []string
	for _, m := range ms {
		got = append(got, m.(*msg.Note).Text)
	}
	if slices.Sort(got); err != nil || !slices.Equal(got, []string{"one", "two"}) {
		t.Errorf("the notes %q, %v", got, err)
	}
	var no *msg.Refusal
	if ms, err := list("agent", ""); !errors.As(err, &no) || no.ID != errid.NotesPersonOnly {
		t.Errorf("an agent reads %v, %v", ms, err)
	}
}

// A comment of a review waits on its file: SE names it for that file and for no other, also when an older SE kept the note without the file.
func TestACommentWaitsOnItsFile(t *testing.T) {
	x, b, _ := noteWorld(t)
	p, err := b.Port("agent")
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range []map[string]any{{"text": "too long"}, {"text": "too long", "path": "docs/need.md"}} {
		if _, err := p.Call(notes.AddName, &msg.Request{Kind: notes.AddName, Args: args, Actor: "agent", Session: "s-1"}); err != nil {
			t.Fatal(err)
		}
	}
	if says := CommentsOn(x, []string{"docs/need.md"}); !strings.HasPrefix(says, "comments wait: 1 on docs/need.md (n-") {
		t.Errorf("the file with the comment: %q", says)
	}
	if says := CommentsOn(x, []string{"docs/other.md"}); says != "" {
		t.Errorf("another file: %q", says)
	}
	openIs(t, b, 1)
}

// LN1.6 T1: the count comes from the store. A hub that starts again with no values counts the
// same notes.
func TestOpenNotesComeFromTheStore(t *testing.T) {
	store := noteStore(t)
	b := noteBus(t)
	serveNotes(t, b, store)
	capture(t, b)
	openIs(t, b, 0)                                                              // known, and none: no "?"
	for _, n := range [][2]string{{"s-1", "one"}, {"", "two"}, {"s-1", "one"}} { // the same note twice in a session is one
		if err := take(t, b, n[0], n[1]); err != nil {
			t.Fatal(err)
		}
	}
	openIs(t, b, 2)
	again := noteBus(t)
	serveNotes(t, again, store)
	capture(t, again)
	openIs(t, again, 2)
}

// noteWorld is an SE project whose hub takes notes into store.
func noteWorld(t *testing.T) (sio.IO, *hub.Bus, hub.Bucket) {
	t.Helper()
	store := noteStore(t)
	x, tree, _, _, _ := retroWorld(t)
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	b := noteBus(t)
	serveNotes(t, b, store)
	capture(t, b)
	x.Hub = busHub{b}
	openIs(t, b, 0)
	return x, b, store
}

// F54.c: the retro takes each open note into its report, without private data, and deletes it. The findings then say what became of it, as a
// finding or as the reason why none is needed. A comment of a review is no note of the retro: it stays open for the next step, and so
// does a note that does not read.
func TestRetroTakesTheOpenNotes(t *testing.T) {
	x, b, store := noteWorld(t)
	token := "ghp_" + strings.Repeat("a1B2", 9)
	for _, text := range []string{"the examples | took\nlonger", "my token is " + token} {
		if err := take(t, b, "s-1", text); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := store.Put("n-broken", []byte("{")); err != nil {
		t.Fatal(err)
	}
	p, err := b.Port("agent")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Call(notes.AddName, &msg.Request{Kind: notes.AddName, Actor: "agent", Session: "s-1", Args: map[string]any{"text": "too long", "path": "a.md"}}); err != nil {
		t.Fatal(err)
	}
	openIs(t, b, 4)
	r := mustRetro(t, x, Ask{})
	if len(r.Report.Noted) != 2 || !strings.Contains(r.Text, "2 notes are in the report now and open no longer") {
		t.Fatalf("the answer: %q, the notes %+v", r.Text, r.Report.Noted)
	}
	openIs(t, b, 2) // the comment and the broken one
	if got := CommentsOn(x, []string{"a.md"}); !strings.Contains(got, "1 on a.md") {
		t.Errorf("the comment of the review: %q", got)
	}
	page, err := x.Files.Read(r.Dir + "/notes.md")
	if err != nil || !strings.Contains(string(page), "the examples \\| took<br>longer") || strings.Contains(string(page), token) {
		t.Errorf("the chapter of the notes, %v:\n%s", err, page)
	}
	if !names(r.Report.NotChecked, "n-broken") {
		t.Errorf("the note that does not read is not named: %+v", r.Report.NotChecked)
	}
	if ignore, _ := x.Files.Read(".se/retros/.gitignore"); string(ignore) != "*\n" {
		t.Errorf("Git would see the report: %q", ignore)
	}
	first, second := r.Report.Noted[0].ID, r.Report.Noted[1].ID
	if _, err := AddFindings(x, "- {note: n-none, what: no such note}"); err == nil || !strings.Contains(err.Error(), "no note n-none") {
		t.Errorf("a note that is not there: %v", err)
	}
	if _, err := AddFindings(x, "- {note: "+first+"}"); err == nil {
		t.Error("an answer with no reason")
	}
	one, err := AddFindings(x, "- {class: Slow work, note: "+first+", what: the examples take long, evidence: the note, action: make a template}")
	if err != nil || !strings.Contains(one.Text, "1 finding is added") || !strings.Contains(one.Text, "1 note has no answer yet") || !strings.Contains(one.Text, second) {
		t.Fatalf("%v: %q", err, one.Text)
	}
	if both, err := AddFindings(x, "- {note: "+second+", what: it was a slip}"); err != nil || !strings.Contains(both.Text, "each note of the report has its answer") {
		t.Fatalf("%v: %q", err, both.Text)
	}
	openIs(t, b, 2)
	page, _ = x.Files.Read(r.Dir + "/notes.md")
	for _, want := range []string{"a finding of Slow work: the examples take long", "no finding: it was a slip", "each has its answer"} {
		if !strings.Contains(string(page), want) {
			t.Errorf("the chapter of the notes lacks %q:\n%s", want, page)
		}
	}
	fits(t, x, r.Dir)
	if last := mustRetro(t, x, Ask{}); len(last.Report.Noted) != 0 {
		t.Errorf("the next retro shows %+v", last.Report.Noted)
	}
}

// fits says whether the document of the retro in dir holds what its template se-std/retro allows.
func fits(t *testing.T, x sio.IO, dir string) {
	t.Helper()
	tmpl, err := sedoc.Load(std.FS, "retro")
	if err != nil {
		t.Fatal(err)
	}
	b, err := x.Files.Read(dir + "/" + recordFile)
	if err != nil {
		t.Fatal(err)
	}
	var doc any
	if err := yaml.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	if b, err = json.Marshal(doc); err == nil { // a time is a text there
		err = json.Unmarshal(b, &doc)
	}
	if errs := tmpl.Check(doc, sedoc.Complete); err != nil || len(errs) > 0 {
		t.Errorf("the document of the retro: %v %+v", err, errs)
	}
}

// F54.b, F54.c: the report leaves private data out, and the note is deleted, so the words that it leaves out stay whole in a file beside
// it, which Git ignores. A retro whose notes hold nothing private makes no such file.
// serves: F54.b, F54.c
func TestAPrivateNoteKeepsItsWords(t *testing.T) {
	x, b, _ := noteWorld(t)
	x.Home = "/root"
	private := "ask kim@acme-pumps.com why /root/plans/budget.ods is not read,\nthen buy tea"
	for _, text := range []string{private, "the examples took long"} {
		if err := take(t, b, "s-1", text); err != nil {
			t.Fatal(err)
		}
	}
	r := mustRetro(t, x, Ask{})
	openIs(t, b, 0)
	words, err := x.Files.Read(r.Dir + "/" + retro.WordsFile)
	if err != nil || !strings.Contains(string(words), private) || !strings.Contains(string(words), notes.ID("s-1", private)) || strings.Contains(string(words), "examples") {
		t.Errorf("the words of the note: %v\n%s", err, words)
	}
	if !strings.Contains(r.Text, "1 note held private words") || !strings.Contains(r.Text, r.Dir+"/"+retro.WordsFile) || strings.Contains(r.Text, "acme") {
		t.Errorf("the answer: %q", r.Text)
	}
	page, _ := x.Files.Read(r.Dir + "/notes.md")
	doc, _ := x.Files.Read(r.Dir + "/" + recordFile)
	if strings.Contains(string(page)+string(doc), "acme") || !strings.Contains(string(page), retro.WordsFile) {
		t.Errorf("the chapter of the notes:\n%s\n%s", page, doc)
	}
	if err := take(t, b, "s-1", "nothing private"); err != nil {
		t.Fatal(err)
	}
	next := mustRetro(t, x, Ask{})
	if _, err := x.Files.Read(next.Dir + "/" + retro.WordsFile); err == nil || strings.Contains(next.Text, retro.WordsFile) {
		t.Errorf("nothing private was there: %v %q", err, next.Text)
	}
}

// stuck is a project where one file cannot be written.
type stuck struct {
	sio.Files
	at string
}

func (s stuck) Write(p string, b []byte, by string) error {
	if strings.HasSuffix(p, s.at) {
		return errors.New("the disk is full")
	}
	return s.Files.Write(p, b, by)
}

// No note goes before its words are safe.
// serves: F54.c
func TestARetroThatCannotKeepTheWordsDeletesNoNote(t *testing.T) {
	x, b, _ := noteWorld(t)
	if err := take(t, b, "s-1", "ask kim@acme-pumps.com"); err != nil {
		t.Fatal(err)
	}
	x.Files = stuck{x.Files, retro.WordsFile}
	if _, err := RunRetro(x, Ask{}); err == nil {
		t.Error("no error of the full disk")
	}
	openIs(t, b, 1)
}

// F54.c: an overhaul works for minutes before it writes. A retro that ends in between keeps its number, its report and the note that it
// took. A note that comes in between is in the report of the overhaul, and none is lost.
// serves: F54.c
func TestARetroInsideAnotherLosesNoNote(t *testing.T) {
	x, b, _ := noteWorld(t)
	note := func(text string) {
		t.Helper()
		if err := take(t, b, "s-1", text); err != nil {
			t.Fatal(err)
		}
	}
	note("before")
	var inner Retro
	scratch := func(string, map[string]string) (sio.IO, string, error) {
		if inner.Dir == "" { // the first of the live tests
			inner = mustRetro(t, x, Ask{})
			note("in between")
		}
		return sio.IO{}, "", errors.New("no folder")
	}
	outer := mustRetro(t, x, Ask{Overhaul: true, Live: LiveAsk{Scratch: scratch}})
	openIs(t, b, 0)
	if inner.Report.Number != 1 || outer.Report.Number != 2 {
		t.Fatalf("the numbers %d and %d; want 1 and 2", inner.Report.Number, outer.Report.Number)
	}
	for r, want := range map[*Retro]string{&inner: "before", &outer: "in between"} {
		doc, err := readRecord(x.Files, r.Report.Number)
		if err != nil || len(doc.Notes) != 1 || doc.Notes[0].Text != want || doc.Overhaul != (r == &outer) {
			t.Errorf("%s: %+v %v; want the note %q", r.Dir, doc.Notes, err, want)
		}
	}
}

// Retros that end at the same time each have a report of their own, and each note stands in one of them.
// serves: F54.c
func TestRetrosAtOnceLoseNoNote(t *testing.T) {
	x, b, _ := noteWorld(t)
	const many = 5
	for i := range many {
		if err := take(t, b, "s-1", fmt.Sprint("note ", i)); err != nil {
			t.Fatal(err)
		}
	}
	var all sync.WaitGroup
	for i := range 4 {
		all.Add(2)
		go func() {
			defer all.Done()
			if _, err := RunRetro(x, Ask{}); err != nil {
				t.Error(err)
			}
		}()
		go func() { defer all.Done(); _ = take(t, b, "s-1", fmt.Sprint("late ", i)) }()
	}
	all.Wait()
	mustRetro(t, x, Ask{}) // it takes what came last
	openIs(t, b, 0)
	var said []string
	for n := range 5 {
		doc, err := readRecord(x.Files, n+1)
		if err != nil {
			t.Fatalf("retro %d: %v", n+1, err)
		}
		for _, o := range doc.Notes {
			said = append(said, o.Text)
		}
	}
	slices.Sort(said)
	if len(said) != many+4 || len(slices.Compact(said)) != many+4 {
		t.Errorf("the notes of the reports: %q", said)
	}
}

// failing is a project where no report can be written.
type failing struct{ sio.Files }

func (failing) Write(string, []byte, string) error { return errors.New("the disk is full") }

// A retro whose report is not written deletes no note: its words would be gone.
func TestFailedRetroLeavesTheNotes(t *testing.T) {
	x, b, _ := noteWorld(t)
	if err := take(t, b, "s-1", "one"); err != nil {
		t.Fatal(err)
	}
	x.Files = failing{x.Files}
	if _, err := RunRetro(x, Ask{}); err == nil {
		t.Fatal("no error of the full disk")
	}
	openIs(t, b, 1)
}

// A note that comes while a retro closes others is neither lost nor uncounted: the last count is what the store holds.
func TestNoteDuringARetroIsCounted(t *testing.T) {
	_, b, store := noteWorld(t)
	p, err := b.Port(ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	for round := range 10 {
		if err := take(t, b, "s-1", fmt.Sprint("old ", round)); err != nil {
			t.Fatal(err)
		}
		open, _, err := notes.Read(p)
		if err != nil {
			t.Fatal(err)
		}
		var both sync.WaitGroup
		both.Add(2)
		go func() { defer both.Done(); _ = take(t, b, "s-1", fmt.Sprint("new ", round)) }()
		go func() { defer both.Done(); _ = notes.Taken(p, open) }()
		both.Wait()
		names, _ := store.Keys()
		openIs(t, b, len(names))
		left, _, _ := notes.Read(p)
		if !slices.ContainsFunc(left, func(n notes.Open) bool { return n.Text == fmt.Sprint("new ", round) }) {
			t.Fatalf("round %d: the new note is lost; open: %+v", round, left)
		}
	}
}

// A note that comes while the store starts anew is kept: the parts of a folder that just became a project start again.
func TestNoteWaitsForTheStore(t *testing.T) {
	b, store := noteBus(t), noteStore(t)
	capture(t, b)
	done := make(chan error, 1)
	go func() { done <- take(t, b, "s-1", "one") }()
	time.Sleep(200 * time.Millisecond) // the note is there before the store
	serveNotes(t, b, store)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	openIs(t, b, 1)
}
