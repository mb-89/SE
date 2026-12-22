package main

import (
	"encoding/json"
	"testing"
	"time"

	"se/internal/agent/statusbar"
	"se/internal/io/clock"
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

// T2 (AB5.4): the band part writes the feed of an opened workspace at once and then every 5 s of the daemon's
// clock, each with the beat of that time; after its stop it writes no more.
func TestBandPartBeatsEachWorkspace(t *testing.T) {
	start := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	c := clock.NewFake(start)
	feeds := beats(make(chan statusbar.Feed, 8))
	br, b := live(t)
	_ = br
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

// T2b (AB5.4, AB5 B2): in a foreign project the band part writes no feed. The part looks again only after its first beat
// is over, so at the second look the first one has written what it would.
func TestBandPartSkipsAForeignProject(t *testing.T) {
	c := clock.NewFake(time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC))
	feeds := beats(make(chan statusbar.Feed, 8))
	asked := make(chan bool, 8)
	_, b := live(t)
	stop := beater(c, nil, func(string) (statusbar.Files, bool) { asked <- true; return feeds, false })("/work/other", busHub{b})
	defer stop()
	for look := 1; look <= 2; look++ {
		select {
		case <-asked:
		case <-time.After(2 * time.Second): // hang safety
			t.Fatalf("the part never looked at the project the time %d", look)
		}
		c.Advance(Beat)
	}
	select {
	case f := <-feeds:
		t.Errorf("a foreign project got the feed %+v", f)
	default:
	}
}
