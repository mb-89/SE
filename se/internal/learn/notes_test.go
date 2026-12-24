package learn

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"se/internal/errid"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/learn/notes"
	"se/internal/log"
	"se/internal/msg"
	"se/internal/testkit/hubkit"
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

// F54.c: the retro shows each open note, without private data. A note closes only when the findings say what became of it, as a
// finding or as the reason why none is needed; until then the next retro shows it again.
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
	r := mustRetro(t, x, Ask{})
	if !strings.Contains(r.Text, "2 notes stay open until a finding says what became of it") {
		t.Errorf("the answer: %q", r.Text)
	}
	page, err := x.Files.Read(r.Dir + "/notes.md")
	if err != nil || !strings.Contains(string(page), "the examples \\| took<br>longer") || strings.Contains(string(page), token) {
		t.Errorf("the chapter of the notes, %v:\n%s", err, page)
	}
	if !names(r.Report.NotChecked, "n-broken") {
		t.Errorf("the note that does not read is not named: %+v", r.Report.NotChecked)
	}
	openIs(t, b, 2)
	if ignore, _ := x.Files.Read(".se/retros/.gitignore"); string(ignore) != "*\n" {
		t.Errorf("Git would see the report: %q", ignore)
	}
	next := mustRetro(t, x, Ask{})
	if len(next.Report.Noted) != 2 {
		t.Fatalf("the next retro shows %+v", next.Report.Noted)
	}
	first, second := next.Report.Noted[0].ID, next.Report.Noted[1].ID
	if _, err := AddFindings(x, "- {note: n-none, what: no such note}"); err == nil || !strings.Contains(err.Error(), "no note n-none") {
		t.Errorf("a note that is not there: %v", err)
	}
	if _, err := AddFindings(x, "- {note: "+first+"}"); err == nil {
		t.Error("a note goes with no reason")
	}
	openIs(t, b, 2)
	one, err := AddFindings(x, "- {class: Slow work, note: "+first+", what: the examples take long, evidence: the note, action: make a template}")
	if err != nil || !strings.Contains(one.Text, "1 finding is added") || !strings.Contains(one.Text, "1 note stays open") || !strings.Contains(one.Text, second) {
		t.Fatalf("%v: %q", err, one.Text)
	}
	openIs(t, b, 2) // the second and the broken one
	if both, err := AddFindings(x, "- {note: "+second+", what: it was a slip}"); err != nil || !strings.Contains(both.Text, "none is open") {
		t.Fatalf("%v: %q", err, both.Text)
	}
	openIs(t, b, 1)
	page, _ = x.Files.Read(next.Dir + "/notes.md")
	for _, want := range []string{"a finding of Slow work: the examples take long", "no finding: it was a slip", "each has its answer"} {
		if !strings.Contains(string(page), want) {
			t.Errorf("the chapter of the notes lacks %q:\n%s", want, page)
		}
	}
	if last := mustRetro(t, x, Ask{}); len(last.Report.Noted) != 0 {
		t.Errorf("the last retro shows %+v", last.Report.Noted)
	}
}

// failing is a project where no report can be written.
type failing struct{ sio.Files }

func (failing) Write(string, []byte, string) error { return errors.New("the disk is full") }

// A retro whose report is not written closes no note: its words would be gone.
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
