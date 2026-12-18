package part

import (
	"encoding/json"
	"testing"
	"time"

	"se/internal/agent/statusbar"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/testkit/fakehub"
)

// beats is a feed's files port that hands each write to the test.
type beats chan statusbar.Feed

func (b beats) Write(p string, data []byte, by string) error {
	var f statusbar.Feed
	_ = json.Unmarshal(data, &f)
	b <- f
	return nil
}

// next gives the next feed written, failing t when none comes (hang safety: the ticker runs in its own goroutine).
func (b beats) next(t *testing.T) (statusbar.Feed, bool) {
	t.Helper()
	select {
	case f := <-b:
		return f, true
	case <-time.After(2 * time.Second):
		return statusbar.Feed{}, false
	}
}

// busHub is a sio.Hub over one bus.
type busHub struct{ b *hub.Bus }

func (h busHub) Port(i string) (sio.HubPort, error) { return h.b.Port(i) }
func (h busHub) Close()                             {}

// bus gives the bus of one workspace.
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

// T2 (AB5.4): the band part writes the feed of an opened workspace at once and then every 5 s of the daemon's
// clock, each with the beat of that time; after its stop it writes no more.
func TestBandPartBeatsEachWorkspace(t *testing.T) {
	start := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	c := clock.NewFake(start)
	feeds := beats(make(chan statusbar.Feed, 8))
	b := bus(t)
	stop := beater(c, nil, func(string) (statusbar.Files, bool) { return feeds, true })("/work/proj", busHub{b})
	if f, ok := feeds.next(t); !ok || f.Beat != start.UnixMilli() {
		t.Fatalf("at the start: %+v, written %v; want the beat %d", f, ok, start.UnixMilli())
	}
	c.Advance(Beat)
	if f, ok := feeds.next(t); !ok || f.Beat != start.Add(Beat).UnixMilli() {
		t.Fatalf("after one beat: %+v, written %v; want the beat %d", f, ok, start.Add(Beat).UnixMilli())
	}
	stop()
	c.Advance(Beat)
	select {
	case f := <-feeds:
		t.Errorf("a write after the stop: %+v", f)
	default:
	}
}

// T2b (AB5.4, AB5 B2): in a foreign project the band part writes no feed.
func TestBandPartSkipsAForeignProject(t *testing.T) {
	c := clock.NewFake(time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC))
	feeds := beats(make(chan statusbar.Feed, 8))
	asked := make(chan bool, 8)
	b := bus(t)
	stop := beater(c, nil, func(string) (statusbar.Files, bool) { asked <- true; return feeds, false })("/work/other", busHub{b})
	defer stop()
	select {
	case <-asked:
	case <-time.After(2 * time.Second): // hang safety
		t.Fatal("the part never looked at the project")
	}
	select {
	case f := <-feeds:
		t.Errorf("a foreign project got the feed %+v", f)
	default:
	}
}
