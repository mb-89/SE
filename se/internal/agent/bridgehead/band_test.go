package bridgehead

import (
	"strings"
	"testing"
	"time"

	"se/internal/agent/statusbar"
	"se/internal/io/clock"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/resolve"
	"se/internal/testkit/hubkit"
)

// B1 (AB5): in an SE project, the client writes the band's feed at a session start and refreshes it at each
// prompt, from work/state. Another event leaves it alone, and a client without the feed's files port writes nothing.
func TestTheBandFeedFollowsTheSession(t *testing.T) {
	h := hubkit.New(t, Instance)
	h.Given("work/state", "state/se-status.yaml") // N 2
	feed := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	w := &statusbar.Writer{Files: feed, Clock: clock.NewFake(feedAt), Notes: func() statusbar.Notes { return statusbar.Notes{Door: 27190} }}
	ev := func(s string) []byte { return []byte(s) }
	world := barWorld()
	RunAt(ev(`{"session_id":"s-1","hook_event_name":"SessionStart","source":"startup","cwd":"/work/proj"}`), nil, Place{Hub: h.Hub(), Files: world, Feed: w})
	b, err := feed.Read(statusbar.File)
	if err != nil || !strings.Contains(string(b), `"N":2`) || !strings.Contains(string(b), `"door":27190`) {
		t.Fatalf("after the session start: %s (%v); want the feed with N 2 and the door", b, err)
	}
	h.Given("work/state", "state/se-status.yaml")
	_ = feed.Write(statusbar.File, []byte("old"), statusbar.Owner)
	RunAt(ev(`{"session_id":"s-1","hook_event_name":"PreCompact","trigger":"auto"}`), nil, Place{Hub: h.Hub(), Files: world, Feed: w})
	if b, _ := feed.Read(statusbar.File); string(b) != "old" {
		t.Errorf("a compaction wrote the feed: %s", b)
	}
	RunAt(ev(`{"session_id":"s-1","hook_event_name":"UserPromptSubmit","prompt":"go on","cwd":"/work/proj"}`), nil, Place{Hub: h.Hub(), Files: world, Feed: w})
	if b, _ := feed.Read(statusbar.File); !strings.Contains(string(b), `"N":2`) {
		t.Errorf("a prompt did not refresh the feed: %s", b)
	}
	if code, out, errs := RunAt(ev(`{"session_id":"s-1","hook_event_name":"UserPromptSubmit","prompt":"go on"}`), nil, Place{Hub: h.Hub(), Files: barWorld()}); code != 0 || out != "" || errs != "" {
		t.Errorf("no feed port: %d %q %q", code, out, errs)
	}
}

// B2 (AB5): in a foreign project (no se.yaml), the client writes no feed: SE keeps no file there.
func TestNoBandFeedInAForeignProject(t *testing.T) {
	h := hubkit.New(t, Instance)
	feed := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	w := &statusbar.Writer{Files: feed, Clock: clock.NewFake(feedAt)}
	foreign := barWorld()
	foreign.Delete("se.yaml")
	RunAt([]byte(`{"session_id":"s-1","hook_event_name":"SessionStart","source":"startup","cwd":"/work/proj"}`), nil, Place{Hub: h.Hub(), Files: foreign, Feed: w})
	RunAt([]byte(`{"session_id":"s-1","hook_event_name":"UserPromptSubmit","prompt":"go on"}`), nil, Place{Hub: h.Hub(), Files: foreign, Feed: w})
	if b, err := feed.Read(statusbar.File); err == nil {
		t.Errorf("a foreign project got the feed: %s", b)
	}
}

// feedAt is the time of the daemon's clock in the band tests.
var feedAt = time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
