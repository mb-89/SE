package part

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"se/internal/agent/statusbar"
	sio "se/internal/io"
	"se/internal/io/localdoor"
	"se/internal/module"
	"se/internal/msg"
)

// MOD1.12, AB5.4: after a restart of the module host a workspace is open already, so the band looks as soon as it starts.
// That first feed names the port of the door: else the band asks no door until the next look, a minute later.
func TestTheFirstFeedNamesTheDoor(t *testing.T) {
	tmp := t.TempDir()
	run, home, proj := filepath.Join(tmp, "run"), filepath.Join(tmp, "home"), filepath.Join(tmp, "proj")
	for _, d := range []string{run, home, proj} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(proj, "se.yaml"), []byte("project:\n  name: proj\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	first := func() (f statusbar.Feed) { // waits for the feed, whose file comes whole
		t.Helper()
		for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) { // hang safety
			if b, err := os.ReadFile(filepath.Join(proj, filepath.FromSlash(statusbar.File))); err == nil {
				if err := json.Unmarshal(b, &f); err != nil {
					t.Fatal(err)
				}
				return f
			}
		}
		t.Fatal("no feed")
		return f
	}
	var stops []func()
	var feed *statusbar.Feed
	var last func() (func(), error)
	h := module.Host{
		Env:       map[string]string{localdoor.HubDirEnv: filepath.ToSlash(run), "HOME": home, "USERPROFILE": home},
		Workspace: func(string) (sio.Hub, bool) { return nil, false },
		Touch:     func() {}, Session: func(string, bool) {}, Clear: func(string) {},
		Finding: func(f msg.Finding) { t.Errorf("a finding: %+v", f) },
		Each: func(start func(string, sio.Hub) func()) { // the workspace is open already, and its band is fast
			stops = append(stops, start(proj, busHub{bus(t)}))
			f := first()
			feed = &f
		},
		Last: func(start func() (func(), error)) { last = start },
	}
	socket := &localdoor.Socket{}
	stop, err := Run(Commands{}, socket)(h)
	if err != nil {
		t.Fatal(err)
	}
	stops = append(stops, stop)
	stop, err = last()
	if err != nil {
		t.Fatal(err)
	}
	stops = append(stops, stop)
	t.Cleanup(func() {
		for i := range stops {
			stops[len(stops)-1-i]()
		}
	})
	if feed == nil {
		t.Fatal("the band did not start")
	}
	if feed.Door == 0 || feed.Door != socket.Port() {
		t.Errorf("the first feed names the door %d; want the port %d", feed.Door, socket.Port())
	}
}
