package hookclient

import (
	"strings"
	"testing"

	"se/internal/agent/statusbar"
	"se/internal/io/files"
	"se/internal/testkit/fakehub"
)

// B1 (AB5): in an SE project, the client writes the band's feed at a session start and refreshes it at each
// prompt, from work/state. Another event leaves it alone, and a client without the feed's files port writes nothing.
func TestTheBandFeedFollowsTheSession(t *testing.T) {
	h := fakehub.New(t, Instance)
	h.Given("work/state", "state/se-status.yaml") // N 2
	feed := files.NewFake(files.Rules{Owners: files.Default()})
	ev := func(s string) []byte { return []byte(s) }
	world := barWorld()
	_ = world.Seed("se.yaml", []byte("name: proj\n"))
	RunWith(ev(`{"session_id":"s-1","hook_event_name":"SessionStart","source":"startup","cwd":"/work/proj"}`), nil, h.Hub(), world, nil, feed)
	b, err := feed.Read(statusbar.File)
	if err != nil || !strings.Contains(string(b), `"N":2`) {
		t.Fatalf("after the session start: %s (%v); want the feed with N 2", b, err)
	}
	h.Given("work/state", "state/se-status.yaml")
	_ = feed.Write(statusbar.File, []byte("old"), statusbar.Owner)
	RunWith(ev(`{"session_id":"s-1","hook_event_name":"PreCompact","trigger":"auto"}`), nil, h.Hub(), world, nil, feed)
	if b, _ := feed.Read(statusbar.File); string(b) != "old" {
		t.Errorf("a compaction wrote the feed: %s", b)
	}
	RunWith(ev(`{"session_id":"s-1","hook_event_name":"UserPromptSubmit","prompt":"go on","cwd":"/work/proj"}`), nil, h.Hub(), world, nil, feed)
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
	feed := files.NewFake(files.Rules{Owners: files.Default()})
	RunWith([]byte(`{"session_id":"s-1","hook_event_name":"SessionStart","source":"startup","cwd":"/work/proj"}`), nil, h.Hub(), barWorld(), nil, feed)
	RunWith([]byte(`{"session_id":"s-1","hook_event_name":"UserPromptSubmit","prompt":"go on"}`), nil, h.Hub(), barWorld(), nil, feed)
	if b, err := feed.Read(statusbar.File); err == nil {
		t.Errorf("a foreign project got the feed: %s", b)
	}
}
