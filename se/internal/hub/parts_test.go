package hub

import (
	"slices"
	"testing"
	"time"

	sio "se/internal/io"
)

// nilHub is a hub that a starter only passes on.
type nilHub struct{ name string }

func (nilHub) Port(string) (sio.HubPort, error) { return nil, nil }
func (nilHub) Close()                           {}

// T1 (PS3.7): a part's starter runs once for each workspace the daemon opens, for one open before the part asked
// and one opened after; each stop runs when the daemon ends.
func TestEachRunsForEveryWorkspace(t *testing.T) {
	var s starts
	s.opened("/w/a", nilHub{"a"})
	var started, stopped []string
	s.each(func(top string, h sio.Hub) func() {
		started = append(started, top+"="+h.(nilHub).name)
		return func() { stopped = append(stopped, top) }
	})
	s.opened("/w/b", nilHub{"b"})
	if want := []string{"/w/a=a", "/w/b=b"}; !slices.Equal(started, want) {
		t.Fatalf("started %v; want %v", started, want)
	}
	if len(stopped) != 0 {
		t.Fatalf("stopped %v before the end", stopped)
	}
	s.stop()
	slices.Sort(stopped)
	if want := []string{"/w/a", "/w/b"}; !slices.Equal(stopped, want) {
		t.Errorf("stopped %v; want %v", stopped, want)
	}
}

// T1 (HUB1.11): an open session holds the hub up; its end, or SessionLimit with no event of it, lets it go.
func TestOpenSessionHoldsTheHub(t *testing.T) {
	now := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	var s sessions
	if s.live(now) {
		t.Fatal("no session is live")
	}
	s.seen("s-1", true, now)
	s.seen("s-2", true, now)
	if !s.live(now.Add(31 * time.Minute)) {
		t.Error("two open sessions after 31 quiet minutes: not live")
	}
	s.seen("s-1", false, now.Add(time.Minute))
	if !s.live(now.Add(time.Hour)) {
		t.Error("s-2 is still open")
	}
	s.seen("s-2", true, now.Add(2*time.Hour)) // an event of s-2 renews it
	if !s.live(now.Add(2*time.Hour + SessionLimit - time.Minute)) {
		t.Error("s-2 within SessionLimit of its last event: not live")
	}
	if s.live(now.Add(2*time.Hour + SessionLimit)) {
		t.Error("s-2 with no event for SessionLimit: still live (a session that ended with no SessionEnd)")
	}
	s.seen("s-3", true, now)
	s.seen("s-3", false, now)
	if s.live(now) {
		t.Error("an ended session is live")
	}
}
