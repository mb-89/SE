package hub

import (
	"testing"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/module"
	"se/internal/msg"
)

// inProcess gives two connections to a NATS server in this process, with no port (in memory).
func inProcess(t *testing.T) (Conn, Conn) {
	t.Helper()
	s, err := server.NewServer(&server.Options{DontListen: true, NoLog: true, NoSigs: true})
	if err != nil {
		t.Fatal(err)
	}
	go s.Start()
	t.Cleanup(s.Shutdown)
	if !s.ReadyForConnections(5 * time.Second) { // a hang guard only
		t.Fatal("the server did not start")
	}
	dial := func() Conn {
		nc, err := nats.Connect("", nats.InProcessServer(s))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(nc.Close)
		return natsConn{nc: nc}
	}
	return dial(), dial()
}

// MOD1.12: a part's responder that calls through the module host's subjects while it answers a call of the same
// module host gets its answer. On NATS one subscription runs one handler at a time; the hub serves each ask of an
// operation in its own goroutine, or the hook's guard/check would wait on the sentinel's own log call and time out.
func TestCallInsideAnAnswer(t *testing.T) {
	hc, mc := inProcess(t)
	c := clock.NewFake(time.Date(2026, 1, 1, 9, 0, 0, 0, time.UTC))
	contracts, err := Embedded()
	if err != nil {
		t.Fatal(err)
	}
	top := "/work/a"
	b, err := OpenStatic(NewStatic(c), c, Workspace(top), contracts, Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	f, err := newForward(hc, Host{Workspace: func(string) (sio.Hub, bool) { return keptBus{b}, true },
		Touch: func() {}, Finding: func(msg.Finding) {}, Clear: func(string) {}, Session: func(string, bool) {}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(f.close)
	t.Cleanup(f.starter(top, keptBus{b}))
	hb, ok := module.Remote(mc, nil).Workspace(top)
	if !ok {
		t.Fatal("no workspace")
	}
	vc, _ := hb.Port("vc")
	work, _ := hb.Port("work")
	stopRead, err := vc.Answer("vc/read", func(msg.Message) ([]msg.Message, error) {
		return nil, &msg.Refusal{Cause: "no history here", Expectation: "a test", Remedy: "none"}
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stopRead()
	stopTake, err := vc.Answer("ids/take", func(msg.Message) ([]msg.Message, error) {
		_, _ = work.Call("vc/read", &msg.Request{Kind: "vc/read", Args: map[string]any{"op": "log"}, Actor: "agent",
			Session: "s-41"}) // through host.call while the outer call waits there
		return []msg.Message{&msg.Answer{Lines: []string{"REQ-7K3MQ"}}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer stopTake()
	agent, _ := hb.Port("agent")
	ms, err := agent.Call("ids/take", &msg.Request{Kind: "ids/take", Args: map[string]any{"prefix": "REQ"},
		Actor: "agent", Session: "s-41"})
	if err != nil || len(ms) != 1 {
		t.Fatalf("the call whose answer calls again: %v %v; want the answer", ms, err)
	}
}
