package learn

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/statedir"
	"se/internal/learn/notes"
	"se/internal/log"
	"se/internal/msg"
	"se/internal/testkit/fakehub"
)

// noteBus is a bus of one workspace with nothing on it: a hub that just started.
func noteBus(t *testing.T) *hub.Bus {
	t.Helper()
	c := clock.Real{}
	b, err := hub.OpenStatic(hub.NewStatic(c), c, "proj-0000abcd", fakehub.Contracts(t), hub.Options{Wait: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	return b
}

// busHub gives the bus as the hub of a call.
type busHub struct{ *hub.Bus }

func (h busHub) Port(i string) (sio.HubPort, error) { return h.Bus.Port(i) }

// serveNotes answers notes/local on b from store.
func serveNotes(t *testing.T, b *hub.Bus, store log.NoteStore) {
	t.Helper()
	p, err := b.Port(log.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	stop, err := log.NewNotes(store).Serve(p)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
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

// LN1.6 T1: the count comes from the store. Learn may start before the store answers, and a hub that starts again with no
// values counts the same notes.
func TestOpenNotesComeFromTheStore(t *testing.T) {
	store := statedir.NewFake()
	x, tree, _, _, _ := retroWorld(t)
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	b := noteBus(t)
	t.Cleanup(Start(x.Files, busHub{b}))
	serveNotes(t, b, store)
	openIs(t, b, 0)                                                              // known, and none: no "?"
	for _, n := range [][2]string{{"s-1", "one"}, {"", "two"}, {"s-1", "one"}} { // the same note twice in a session is one
		if err := take(t, b, n[0], n[1]); err != nil {
			t.Fatal(err)
		}
	}
	openIs(t, b, 2)
	again := noteBus(t)
	serveNotes(t, again, store)
	t.Cleanup(Start(x.Files, busHub{again}))
	openIs(t, again, 2)
}

// Outside an SE project no retro would read the note, so it is refused with the way out, and nothing is kept.
func TestNoteInAForeignProject(t *testing.T) {
	store := statedir.NewFake()
	x, _, _, _, _ := retroWorld(t)
	b := noteBus(t)
	serveNotes(t, b, store)
	t.Cleanup(Start(x.Files, busHub{b}))
	var r *msg.Refusal
	if err := take(t, b, "s-1", "one"); !errors.As(err, &r) || !strings.Contains(r.Cause, "foreign project") || !strings.Contains(r.Remedy, "se new") {
		t.Errorf("%v; want a refusal that names the foreign project", err)
	}
	if names, _ := store.List(); len(names) != 0 {
		t.Errorf("kept %v", names)
	}
}

// noteWorld is an SE project whose hub takes notes into store.
func noteWorld(t *testing.T) (sio.IO, *hub.Bus, *statedir.Fake) {
	t.Helper()
	store := statedir.NewFake()
	x, tree, _, _, _ := retroWorld(t)
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	b := noteBus(t)
	serveNotes(t, b, store)
	t.Cleanup(Start(x.Files, busHub{b}))
	x.Hub = busHub{b}
	openIs(t, b, 0)
	return x, b, store
}

// F54.c: the retro shows each open note, without private data, and then no note is open. The next retro shows none.
func TestRetroTakesTheOpenNotes(t *testing.T) {
	x, b, store := noteWorld(t)
	token := "ghp_" + strings.Repeat("a1B2", 9)
	for _, text := range []string{"the examples | took\nlonger", "my token is " + token} {
		if err := take(t, b, "s-1", text); err != nil {
			t.Fatal(err)
		}
	}
	_ = store.Write("n-broken.json", []byte("{"))
	r := mustRetro(t, x, Ask{})
	if !strings.Contains(r.Text, "your 2 notes are in it") {
		t.Errorf("the answer: %q", r.Text)
	}
	page, err := x.Files.Read(r.Dir + "/notes.md")
	if err != nil || !strings.Contains(string(page), "the examples \\| took<br>longer") || strings.Contains(string(page), token) {
		t.Errorf("the chapter of the notes, %v:\n%s", err, page)
	}
	if !names(r.Report.NotChecked, "n-broken") {
		t.Errorf("the note that does not read is not named: %+v", r.Report.NotChecked)
	}
	openIs(t, b, 1) // the broken one: nothing took it
	if ignore, _ := x.Files.Read(".se/retros/.gitignore"); string(ignore) != "*\n" {
		t.Errorf("Git would see the report: %q", ignore)
	}
	if next := mustRetro(t, x, Ask{}); len(next.Report.Noted) != 0 || strings.Contains(next.Text, "notes are in it") {
		t.Errorf("the next retro shows %+v", next.Report.Noted)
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
		names, _ := store.List()
		openIs(t, b, len(names))
		left, _, _ := notes.Read(p)
		if !slices.ContainsFunc(left, func(n notes.Open) bool { return n.Text == fmt.Sprint("new ", round) }) {
			t.Fatalf("round %d: the new note is lost; open: %+v", round, left)
		}
	}
}
