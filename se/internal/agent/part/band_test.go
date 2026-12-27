package part

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"se/internal/agent/statusbar"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/testkit/fakehub"
)

// feeds is a feed's files port that hands each look to the test: the feed that it wrote. It holds none, so each look
// writes.
type feeds chan statusbar.Feed

func (feeds) Read(string) ([]byte, error) { return nil, sio.ErrNotFound }

func (b feeds) Write(p string, data []byte, by string) error {
	var f statusbar.Feed
	_ = json.Unmarshal(data, &f)
	b <- f
	return nil
}

// next gives the next feed, failing t when none comes (hang safety: the part runs in its own goroutine).
func (b feeds) next(t *testing.T, what string) (f statusbar.Feed) {
	t.Helper()
	select {
	case f = <-b:
	case <-time.After(2 * time.Second):
		t.Fatal(what + ": no look")
	}
	return f
}

// none fails t when a feed came.
func (b feeds) none(t *testing.T, what string) {
	t.Helper()
	select {
	case f := <-b:
		t.Errorf("%s: a look, which gave %+v", what, f)
	case <-time.After(20 * time.Millisecond):
	}
}

// busHub is a sio.Hub over one bus.
type busHub struct{ b *hub.Bus }

func (h busHub) Port(i string) (sio.HubPort, error) { return h.b.Port(i) }
func (h busHub) Close()                             {}

// bus gives the bus of a workspace.
func bus(t *testing.T) *hub.Bus {
	t.Helper()
	c := clock.NewFake(time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC))
	b, err := hub.OpenStatic(hub.NewStatic(c), c, "proj-0000abcd", fakehub.Contracts(t), hub.Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	return b
}

// AB5.4: the band part looks at once, after a write of a value it shows, and after each Look with no write. Writes close
// together bring one look, after Rest. After its stop it looks no more.
func TestBandPartLooksWhenAValueIsWritten(t *testing.T) {
	c := clock.NewFake(time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC))
	fs := feeds(make(chan statusbar.Feed, 8))
	b := bus(t)
	work, err := b.Port("work")
	if err != nil {
		t.Fatal(err)
	}
	notes := func(string) func() statusbar.Notes {
		return func() statusbar.Notes { return statusbar.Notes{Door: 27190} }
	}
	write := func(q int) {
		if err := work.Write(statusbar.StateName, &msg.State{Kind: "status", Values: map[string]any{"Q": q}}); err != nil {
			t.Fatal(err)
		}
	}
	stop := feeder(c, notes, func(string) (statusbar.Files, bool) { return fs, true }, func(string, statusbar.Feed) error { return nil })("/work/proj", busHub{b})
	if f := fs.next(t, "at the start"); f.Door != 27190 {
		t.Errorf("at the start: %+v; want the door", f)
	}
	write(1)
	write(2)
	fs.none(t, "writes just after a look")
	c.Advance(Rest)
	if f := fs.next(t, "after the rest"); f.Counts["Q"] != 2 {
		t.Errorf("after two writes: %+v; want Q 2", f)
	}
	c.Advance(Rest)
	fs.none(t, "nothing written")
	c.Advance(Look)
	fs.next(t, "after a time with no write")
	stop()
	c.Advance(Look)
	fs.none(t, "after the stop")
}

// T2b (AB5.4, AB5 B2): in a foreign project the band part writes no feed. The part looks again only after its first look
// is over, so at the second look the first one has written what it would.
func TestBandPartSkipsAForeignProject(t *testing.T) {
	c := clock.NewFake(time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC))
	fs := feeds(make(chan statusbar.Feed, 8))
	asked := make(chan bool, 8)
	b := bus(t)
	stop := feeder(c, nil, func(string) (statusbar.Files, bool) { asked <- true; return fs, false }, func(string, statusbar.Feed) error { return nil })("/work/other", busHub{b})
	defer stop()
	for look := 1; look <= 2; look++ {
		select {
		case <-asked:
		case <-time.After(2 * time.Second): // hang safety
			t.Fatalf("the part never looked at the project the time %d", look)
		}
		c.Advance(Look)
	}
	fs.none(t, "a foreign project")
}

// A folder that is deleted while the part looks stays deleted: the feed does not make it again.
func TestTheBandMakesNoDeletedFolderAgain(t *testing.T) {
	c := clock.NewFake(time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC))
	owned := resolve.BuiltinTable()
	top := t.TempDir() + "/proj"
	fs := files.Real{Root: top, Rules: files.Rules{Owners: files.Owners(owned.Owners), Local: owned.Local}, Clock: clock.Real{}}
	if err := os.Mkdir(top, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(top+"/se.yaml", []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	looked := make(chan bool, 8)
	notes := func(string) func() statusbar.Notes {
		return func() statusbar.Notes { // the look has seen the project; the person deletes it now
			if err := os.RemoveAll(top); err != nil {
				t.Error(err)
			}
			return statusbar.Notes{}
		}
	}
	stop := feeder(c, notes, feedOf(fs), func(string, statusbar.Feed) error { looked <- true; return nil })(top, busHub{bus(t)})
	defer stop()
	select {
	case <-looked:
	case <-time.After(2 * time.Second): // hang safety
		t.Fatal("no look")
	}
	if _, err := os.Stat(top); !os.IsNotExist(err) {
		t.Errorf("the deleted folder is there again (%v)", err)
	}
}

// A project that leaves SE (its se.yaml goes, story 4) loses its feed, and gets one again when it comes back.
func TestAProjectThatLeavesLosesItsFeed(t *testing.T) {
	owned := resolve.BuiltinTable()
	fs := files.NewFake(files.Rules{Owners: files.Owners(owned.Owners), Local: owned.Local})
	_ = fs.Seed("se.yaml", []byte("{}\n"))
	_ = fs.Seed(statusbar.File, []byte("{}"))
	feed := feedOf(fs)
	if _, ok := feed("/w"); !ok {
		t.Fatal("an SE project has no feed")
	}
	fs.Delete("se.yaml")
	for range 2 {
		if _, ok := feed("/w"); ok {
			t.Error("a foreign project gets the feed")
		}
	}
	if _, err := fs.Read(statusbar.File); err == nil {
		t.Error("the old feed stays")
	}
	_ = fs.Seed("se.yaml", []byte("{}\n"))
	if _, ok := feed("/w"); !ok {
		t.Error("the project came back and has no feed")
	}
}
