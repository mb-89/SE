package settings_test

import (
	"fmt"
	"se/internal/io/files/fakefiles"
	"se/internal/sentinel"
	"testing"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files/filerules"
	"se/internal/msg"
	"se/internal/settings"
	"se/internal/testkit/hubkit"
)

// busHub is a sio.Hub over one bus.
type busHub struct{ *hub.Bus }

func (h busHub) Port(i string) (sio.HubPort, error) { return h.Bus.Port(i) }

// A command right after a hand edit of se.yaml sees the new setting, though nobody told the owner of the edit yet: the
// first read of settings/effective or call of a request asks for a look. The calls just after it ask for none.
func TestACommandSeesTheSettingsOfNow(t *testing.T) {
	fs := fakefiles.NewFake(filerules.Rules{})
	put := func(n int) {
		if err := fs.Seed("se.yaml", fmt.Appendf(nil, "components: {se: {config: {sentinel: {tests.quiet: %d}}}}\n", n)); err != nil {
			t.Fatal(err)
		}
	}
	put(1)
	c := clock.NewFake(time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC))
	b, err := hub.OpenStatic(hub.NewStatic(c), c, "proj-0000abcd", hubkit.Contracts(t), hub.Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	owner, err := b.Port(settings.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	stop, err := (&settings.Service{Port: owner, Files: fs}).Serve(c)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	raw, err := b.Port(sentinel.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	quiet := func(p sio.HubPort) string {
		v, err := p.Read(settings.Name)
		if err != nil {
			t.Fatal(err)
		}
		in, err := settings.InForce(v, "")
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(in["tests.quiet"].Value)
	}
	p, err := settings.Fresh(busHub{b}, "agent", c).Port(sentinel.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	put(2)
	if was, is := quiet(raw), quiet(p); was != "1" || is != "2" {
		t.Errorf("a read after an edit: %s before the look and %s with it; want 1 and 2", was, is)
	}
	put(3)
	if is := quiet(p); is != "2" {
		t.Errorf("a read just after a look: %s; want 2 with no second look", is)
	}
	c.Advance(time.Second)
	_, _ = p.Call("items/query", &msg.Request{Kind: "items/query", Args: map[string]any{"filter": "*"}}) // nobody answers it here
	if is := quiet(raw); is != "3" {
		t.Errorf("after a call: %s; want 3", is)
	}
}
