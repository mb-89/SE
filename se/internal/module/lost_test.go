package module

import (
	"errors"
	"testing"
	"time"
)

// gone is a link that ends when the test says so. Each call on it fails then.
type gone struct {
	link
	closed chan struct{}
	stop   chan func([]byte) []byte // gets what serves StopSubject; nil: nobody asks
}

func (g gone) Subscribe(subject string, fn func([]byte) []byte) (func(), error) {
	if subject == StopSubject && g.stop != nil {
		g.stop <- fn
	}
	return func() {}, nil
}

func (g gone) Closed() <-chan struct{} { return g.closed }

func (gone) Close() {}

func (gone) Add(string, string, func(string, []byte) []byte) error { return nil }

func (g gone) Publish(string, []byte) error {
	select {
	case <-g.closed:
		return errors.New("the connection is closed")
	default:
		return nil
	}
}

// The module host starts the next hub whenever it lost the last one: also before its parts stood, before it reached the hub, and while the host of
// the last hub still held its place. Else nobody does, and each call passes with no check from then on. A hub that lives has it started again
// itself, and one that ends in order ends it.
//
// serves: Q17.f
func TestTheModuleHostStartsTheNextHub(t *testing.T) {
	broke := errors.New("the part broke")
	for name, c := range map[string]struct {
		part  func(end func()) error // the start of the part; end ends the hub
		dial  error
		held  int // how often the lock is held
		code  int
		again bool
	}{
		"it ends after the hello":             {func(func()) error { return nil }, nil, 0, 0, true},
		"it ends while a part starts":         {func(end func()) error { end(); return nil }, nil, 0, ExitNoHub, true},
		"a part that starts hangs with it":    {func(end func()) error { end(); select {} }, nil, 0, ExitNoHub, true},
		"a part sees it first":                {func(end func()) error { end(); return broke }, nil, 0, ExitNoHub, true},
		"it is gone before the host is there": {nil, errors.New("connection refused"), 0, ExitNoHub, true},
		"the last host still ends":            {func(end func()) error { end(); return nil }, nil, 3, ExitNoHub, true},
		"a part breaks and the hub lives":     {func(func()) error { return broke }, nil, 0, ExitNoHub, false},
	} {
		g := gone{link{served: map[string]func([]byte) []byte{}}, make(chan struct{}), nil}
		tries, orphans := 0, 0
		s := Sys{Env: map[string]string{NameEnv: HostName}, TryLock: func(string) (func(), bool, error) { tries++; return func() {}, tries <= c.held, nil },
			Dial: func(string, string, string, string) (Endpoints, error) { return g, c.dial }}
		parts := map[string]Part{"probe": func(Host) (func(), error) { return func() {}, c.part(func() { close(g.closed) }) }}
		if name == "it ends after the hello" {
			go func() { time.Sleep(20 * time.Millisecond); close(g.closed) }()
		}
		if code := RunHost(s, parts, []string{"probe"}, func([]byte) { orphans++ }); code != c.code || (orphans == 1) != c.again {
			t.Errorf("%s: exit code %d, the next hub started %d times; want %d, and a start: %v", name, code, orphans, c.code, c.again)
		}
	}
}

// The hub asks the parts to stop, and goes before they did. The host waits for the stops all the same: the door must be closed before the next hub
// opens it.
func TestTheNextHubWaitsForTheStopsOfTheParts(t *testing.T) {
	g := gone{link{served: map[string]func([]byte) []byte{}}, make(chan struct{}), make(chan func([]byte) []byte, 1)}
	s := Sys{Env: map[string]string{NameEnv: HostName}, TryLock: func(string) (func(), bool, error) { return func() {}, false, nil },
		Dial: func(string, string, string, string) (Endpoints, error) { return g, nil }}
	stopping, closed := make(chan struct{}), make(chan struct{})
	parts := map[string]Part{"door": func(Host) (func(), error) {
		return func() { close(stopping); time.Sleep(200 * time.Millisecond); close(closed) }, nil
	}}
	go func() {
		stop := <-g.stop
		go stop(nil)
		<-stopping
		close(g.closed)
	}()
	RunHost(s, parts, []string{"door"}, func([]byte) {
		select {
		case <-closed:
		default:
			t.Error("the next hub starts while a part still stops")
		}
	})
}
