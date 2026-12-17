package cli_test

import (
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/testkit/fakehub"
)

// slowHub is a hub whose calls take a time of the fake clock.
type slowHub struct {
	sio.Hub
	clock *clock.Fake
	takes time.Duration
}

func (h slowHub) Port(instance string) (sio.HubPort, error) {
	p, err := h.Hub.Port(instance)
	return slowPort{p, h}, err
}

type slowPort struct {
	sio.HubPort
	h slowHub
}

func (p slowPort) Call(name string, ask msg.Message) ([]msg.Message, error) {
	p.h.clock.Advance(p.h.takes)
	return p.HubPort.Call(name, ask)
}

// P5 of RG1.5: a hub call of two seconds writes a progress line on stderr, then the answer on stdout.
func TestShellReportsProgress(t *testing.T) {
	h := fakehub.New(t, "shell")
	reply, _ := sample(t, "settings")
	h.Script(fakehub.Call{Name: "cfg/set", Reply: reply})
	c := clock.NewFake(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC))
	l := cli.Line{Tools: tools(t), Hub: slowHub{h.Hub(), c, 2 * time.Second}, Answered: func(string) bool { return true }, Clock: c}
	code, out, errs := run(l, "cfg", "set", "k", "v")
	h.Done()
	if code != 0 || errs != "se: progress: cfg set, 1 s\n" || !strings.Contains(out, " = ") {
		t.Errorf("%d %q %q; want the progress line and the answer", code, out, errs)
	}
}
