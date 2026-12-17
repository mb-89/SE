package bridgehead

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"se/internal/agent/statusbar"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/resolve"
	"se/internal/testkit/fakehub"
)

// B1 (AB5): in an SE project, the client writes the band's feed at a session start and refreshes it at each
// prompt, from work/state. Another event leaves it alone, and a client without the feed's files port writes nothing.
func TestTheBandFeedFollowsTheSession(t *testing.T) {
	h := fakehub.New(t, Instance)
	h.Given("work/state", "state/se-status.yaml") // N 2
	feed := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	w := &statusbar.Writer{Files: feed, Clock: clock.NewFake(beatAt)}
	ev := func(s string) []byte { return []byte(s) }
	world := barWorld()
	_ = world.Seed("se.yaml", []byte("name: proj\n"))
	RunWith(ev(`{"session_id":"s-1","hook_event_name":"SessionStart","source":"startup","cwd":"/work/proj"}`), nil, h.Hub(), world, nil, w)
	b, err := feed.Read(statusbar.File)
	if err != nil || !strings.Contains(string(b), `"N":2`) {
		t.Fatalf("after the session start: %s (%v); want the feed with N 2", b, err)
	}
	h.Given("work/state", "state/se-status.yaml")
	_ = feed.Write(statusbar.File, []byte("old"), statusbar.Owner)
	RunWith(ev(`{"session_id":"s-1","hook_event_name":"PreCompact","trigger":"auto"}`), nil, h.Hub(), world, nil, w)
	if b, _ := feed.Read(statusbar.File); string(b) != "old" {
		t.Errorf("a compaction wrote the feed: %s", b)
	}
	RunWith(ev(`{"session_id":"s-1","hook_event_name":"UserPromptSubmit","prompt":"go on","cwd":"/work/proj"}`), nil, h.Hub(), world, nil, w)
	if b, _ := feed.Read(statusbar.File); !strings.Contains(string(b), `"N":2`) {
		t.Errorf("a prompt did not refresh the feed: %s", b)
	}
	if code, out, errs := RunWith(ev(`{"session_id":"s-1","hook_event_name":"UserPromptSubmit","prompt":"go on"}`), nil, h.Hub(), barWorld(), nil, nil); code != 0 || out != "" || errs != "" {
		t.Errorf("no feed port: %d %q %q", code, out, errs)
	}
}

// B2 (AB5): in a foreign project (no se.yaml), the client writes no feed: SE keeps no file there.
func TestNoBandFeedInAForeignProject(t *testing.T) {
	h := fakehub.New(t, Instance)
	feed := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	w := &statusbar.Writer{Files: feed, Clock: clock.NewFake(beatAt)}
	RunWith([]byte(`{"session_id":"s-1","hook_event_name":"SessionStart","source":"startup","cwd":"/work/proj"}`), nil, h.Hub(), barWorld(), nil, w)
	RunWith([]byte(`{"session_id":"s-1","hook_event_name":"UserPromptSubmit","prompt":"go on"}`), nil, h.Hub(), barWorld(), nil, w)
	if b, err := feed.Read(statusbar.File); err == nil {
		t.Errorf("a foreign project got the feed: %s", b)
	}
}

// beatAt is the time of the daemon's clock in the band tests.
var beatAt = time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)

// T4 (AB5.4): the feed written at a hook event carries the beat: the time of the daemon's clock.
func TestBridgeheadFeedHasTheBeat(t *testing.T) {
	h := fakehub.New(t, Instance)
	feed := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	world := barWorld()
	_ = world.Seed("se.yaml", []byte("name: proj\n"))
	RunWith([]byte(`{"session_id":"s-1","hook_event_name":"SessionStart","source":"startup","cwd":"/work/proj"}`), nil,
		h.Hub(), world, nil, &statusbar.Writer{Files: feed, Clock: clock.NewFake(beatAt)})
	b, _ := feed.Read(statusbar.File)
	if !strings.Contains(string(b), `"beat":`+strconv.FormatInt(beatAt.UnixMilli(), 10)) {
		t.Errorf("the feed %s has no beat %d", b, beatAt.UnixMilli())
	}
}
