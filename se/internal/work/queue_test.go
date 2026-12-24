package work

import (
	"testing"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/tally"
	"se/internal/work/known"
)

// partHub is a workspace's hub on the bus b.
type partHub struct{ b *hub.Bus }

func (h partHub) Port(i string) (sio.HubPort, error) { return h.b.Port(i) }
func (h partHub) Close()                             {}

// The file as se-flow writes it (se-flow, src/node/cache.js: waiting).
const savedTwo = `{"repo":"acme/app","read":"2026-12-14T09:00:00.123Z","waiting":[{"card":"acme/app#12","state":"wait-input"},{"card":"acme/lib#3","state":"wait-output"}]}`

// Q is "?" until se-flow has read the cards. Then work/state has the count and the time of the read. A minute with no new
// read writes nothing.
func TestQFollowsTheSavedQueue(t *testing.T) {
	r := newRig(t)
	x := newBus(t, r)
	x.resolved()
	saved := known.Waiting{}
	x.m.Queue = func() known.Waiting { return saved }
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
	saved = known.WaitingIn([]byte(savedTwo))
	want("two cards", 2, "2026-12-14T09:00:00Z")
	saved.Read = saved.Read.Add(time.Hour)
	want("the same cards, read again", 2, "2026-12-14T10:00:00Z")
	before := x.revisions()[tally.Name]
	x.minute()
	if now := x.revisions()[tally.Name]; now != before {
		t.Errorf("a minute with no new read wrote work/state")
	}
	saved = known.Waiting{}
	want("the file is gone", 2, "2026-12-14T10:00:00Z")
	saved = known.WaitingIn([]byte(`{"read":"2026-12-14T11:00:00Z","waiting":[]}`))
	want("no card waits", 0, "2026-12-14T11:00:00Z")
	saved = known.WaitingIn([]byte(savedTwo))
	saved.File = "acme__app.waiting.json"
	want("another repository", 2, "2026-12-14T09:00:00Z")
	saved = known.Waiting{File: "acme__new.waiting.json", Read: saved.Read, Packages: saved.Packages[:1]}
	want("another repository, read at the same time", 1, "2026-12-14T09:00:00Z")
	saved = known.Waiting{File: "acme__fork.waiting.json"}
	x.minute()
	if v := x.values(); v["Q"] != "?" || v["queued"] != nil {
		t.Errorf("a repository with no saved queue: Q %v, queued %v; want ? and no time", v["Q"], v["queued"])
	}
	saved = known.WaitingIn([]byte(savedTwo))
	saved.File = "acme__fork.waiting.json"
	want("se-flow reads it", 2, "2026-12-14T09:00:00Z")
}

// A foreign project has no queue, also where se-flow saved one.
func TestAForeignProjectHasNoQueue(t *testing.T) {
	r := newRig(t)
	if err := r.tree.Remove("se.yaml", "settings"); err != nil {
		t.Fatal(err)
	}
	x := newBus(t, r)
	x.m.Queue = func() known.Waiting { return known.WaitingIn([]byte(savedTwo)) }
	x.start()
	x.minute()
	if v := x.values(); v["Q"] != "?" || v["queued"] != nil {
		t.Errorf("Q %v, queued %v; want ? and no time", v["Q"], v["queued"])
	}
}

// The first reader of work/state gets Q: the module has the saved queue before its workspace is open, also when the read of it takes a
// moment. serves: F7.e
func TestTheFirstReaderGetsQ(t *testing.T) {
	x := newBus(t, newRig(t))
	x.m.Queue = func() known.Waiting {
		time.Sleep(20 * time.Millisecond)
		return known.WaitingIn([]byte(savedTwo))
	}
	stop, err := x.m.Run()
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	v, err := x.m.Port.Read("work/packages")
	if err != nil || !v.Provided || len(v.Messages) != 2 {
		t.Errorf("work/packages as the module is ready: %+v %v; want the 2 that wait", v, err)
	}
}
