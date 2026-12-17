package hub

import (
	"slices"
	"testing"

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
