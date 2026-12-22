package work

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/work/state"
)

// partHub is a workspace's hub on the bus b.
type partHub struct{ b *hub.Bus }

func (h partHub) Port(i string) (sio.HubPort, error) { return h.b.Port(i) }
func (h partHub) Close()                             {}

// The file as se-flow writes it (se-flow, src/node/cache.js: waiting).
const savedTwo = `{"repo":"acme/app","read":"2026-12-14T09:00:00.123Z","waiting":[{"card":"acme/app#12","state":"wait-input"},{"card":"acme/lib#3","state":"wait-output"}]}`

// WQ5.1: the queue is the file that se-flow writes beside its saved copy, for the repository of origin.
func TestTheQueueIsWhatSeFlowSaved(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "acme__app.waiting.json")
	write := func(text string) {
		if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	env := map[string]string{"FLOW_CACHE": dir}
	asked := 0
	read := savedQueue(env, func() string { asked++; return "Acme/App" })
	if w := read(); !w.Read.IsZero() || w.Packages != nil {
		t.Errorf("no file: %+v; want not known", w)
	}
	write(savedTwo)
	if w := read(); len(w.Packages) != 2 || !w.Read.Equal(time.Date(2026, 12, 14, 9, 0, 0, 123e6, time.UTC)) {
		t.Errorf("two cards: %+v", w)
	}
	for what, text := range map[string]string{
		"a broken file":                      `{"read":`,
		"no time":                            `{"waiting":[]}`,
		"a state that this SE does not know": `{"read":"2026-12-14T09:00:00Z","waiting":[{"card":"acme/app#12","state":"wait-more"}]}`,
	} {
		write(text)
		if w := read(); !w.Read.IsZero() {
			t.Errorf("%s: %+v; want not known", what, w)
		}
	}
	if asked != 1 {
		t.Errorf("Git was asked %d times for the origin; want once", asked)
	}
	write(savedTwo)
	if w := savedQueue(env, func() string { return "" })(); !w.Read.IsZero() {
		t.Errorf("no origin on GitHub: %+v; want not known", w)
	}
}

// The folder is the one that se-flow finds (se-flow, src/node/cache.js: folder).
func TestTheFolderOfTheSavedCopy(t *testing.T) {
	for _, c := range []struct {
		goos, want string
		env        map[string]string
	}{
		{"linux", "/c", map[string]string{"FLOW_CACHE": "/c", "XDG_CACHE_HOME": "/x", "HOME": "/h"}},
		{"linux", "", map[string]string{"FLOW_CACHE": "off", "HOME": "/h"}},
		{"linux", filepath.Join("/x", "se-flow"), map[string]string{"XDG_CACHE_HOME": "/x", "HOME": "/h"}},
		{"linux", filepath.Join("/h", ".cache", "se-flow"), map[string]string{"HOME": "/h", "USERPROFILE": "/u"}},
		{"windows", filepath.Join("/u", ".cache", "se-flow"), map[string]string{"HOME": "/h", "USERPROFILE": "/u"}},
		{"linux", "", nil},
	} {
		if got := copyFolder(c.env, c.goos); got != c.want {
			t.Errorf("%s %v: %q; want %q", c.goos, c.env, got, c.want)
		}
	}
}

// Q is "?" until se-flow has read the cards. Then work/state has the count and the time of the read. A minute with no new
// read writes nothing.
func TestQFollowsTheSavedQueue(t *testing.T) {
	r := newRig(t)
	x := newBus(t, r)
	x.resolved()
	saved := Waiting{}
	x.m.Queue = func() Waiting { return saved }
	x.start()
	x.minute()
	if v := x.values(); v["Q"] != "?" || v["queued"] != nil {
		t.Errorf("no saved queue: Q %v, queued %v; want ? and no time", v["Q"], v["queued"])
	}
	want := func(what string, q float64, at string) {
		t.Helper()
		x.minute()
		if v := x.values(); v["Q"] != q || v["queued"] != at {
			t.Errorf("%s: Q %v, queued %v; want %v, %s", what, v["Q"], v["queued"], q, at)
		}
	}
	saved = waitingIn([]byte(savedTwo))
	want("two cards", 2, "2026-12-14T09:00:00Z")
	saved.Read = saved.Read.Add(time.Hour)
	want("the same cards, read again", 2, "2026-12-14T10:00:00Z")
	before := x.revisions()[state.Name]
	x.minute()
	if now := x.revisions()[state.Name]; now != before {
		t.Errorf("a minute with no new read wrote work/state")
	}
	saved = Waiting{}
	want("the file is gone", 2, "2026-12-14T10:00:00Z")
	saved = waitingIn([]byte(`{"read":"2026-12-14T11:00:00Z","waiting":[]}`))
	want("no card waits", 0, "2026-12-14T11:00:00Z")
}

// A foreign project has no queue, also where se-flow saved one.
func TestAForeignProjectHasNoQueue(t *testing.T) {
	r := newRig(t)
	if err := r.tree.Remove("se.yaml", "settings"); err != nil {
		t.Fatal(err)
	}
	x := newBus(t, r)
	x.m.Queue = func() Waiting { return waitingIn([]byte(savedTwo)) }
	x.start()
	x.minute()
	if v := x.values(); v["Q"] != "?" || v["queued"] != nil {
		t.Errorf("Q %v, queued %v; want ? and no time", v["Q"], v["queued"])
	}
}
