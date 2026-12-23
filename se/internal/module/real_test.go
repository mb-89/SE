package module

import (
	"testing"
	"time"

	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
)

// The hub can end while a module joins it. The module then gets an error; the versions of nats.go up to 1.45 stopped the whole
// program with a panic.
func TestAConnectionThatEndsWhileTheModuleJoins(t *testing.T) {
	s, err := server.NewServer(&server.Options{DontListen: true, NoLog: true, NoSigs: true})
	if err != nil {
		t.Fatal(err)
	}
	s.Start()
	defer s.Shutdown()
	if !s.ReadyForConnections(10 * time.Second) {
		t.Fatal("the server in memory did not start")
	}
	nc, err := nats.Connect("", nats.InProcessServer(s), nats.NoReconnect())
	if err != nil {
		t.Fatal(err)
	}
	nc.Close()
	if e, err := serve(nc, make(chan struct{}), "checks", "1.0.0"); err == nil {
		t.Errorf("a service on a closed connection: %v; want an error", e)
	}
}
