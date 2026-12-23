package module

import (
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/micro"

	"se/internal/io/osdoor"
)

// Main is the main of a real module program: Run on the real machine, whose environment and process id come
// through the OS door (AT1.5). It gives the exit code.
func Main(names []string, handle Handler) int { return Run(realSys(), names, handle) }

// realSys gives the real machine as Run needs it. It takes the module's variables out of the environment: a program that
// the module starts is not the module.
func realSys() Sys {
	p := osdoor.Real{}
	env := map[string]string{}
	for _, kv := range p.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	for _, k := range []string{NameEnv, VersionEnv, TokenEnv, URLEnv, LocksEnv, BuildEnv} {
		p.Forget(k)
	}
	return Sys{Env: env, TryLock: p.TryLock, Dial: dial, Pid: p.Pid()}
}

// dial connects to the hub with no reconnect: the module ends when its connection closes (S15). Its names are
// the endpoints of one micro service (S9).
func dial(url, token, service, version string) (Endpoints, error) {
	closed := make(chan struct{})
	nc, err := nats.Connect(url, nats.Token(token), nats.NoReconnect(), nats.Timeout(time.Second),
		nats.ClosedHandler(func(*nats.Conn) { close(closed) }))
	if err != nil {
		return nil, err
	}
	srv, err := micro.AddService(nc, micro.Config{Name: service, Version: version})
	if err != nil {
		nc.Close()
		return nil, err
	}
	return &natsEnds{nc: nc, srv: srv, closed: closed}, nil
}

// natsEnds is Endpoints over a NATS connection and its micro service.
type natsEnds struct {
	nc     *nats.Conn
	srv    micro.Service
	closed chan struct{}
}

func (e *natsEnds) Add(name, subject string, fn func(subject string, data []byte) []byte) error {
	return e.srv.AddEndpoint(name, micro.HandlerFunc(func(r micro.Request) {
		if b := fn(r.Subject(), r.Data()); b != nil {
			_ = r.Respond(b)
		}
	}), micro.WithEndpointSubject(subject))
}

func (e *natsEnds) Publish(subject string, data []byte) error {
	if err := e.nc.Publish(subject, data); err != nil {
		return err
	}
	return e.nc.Flush()
}

func (e *natsEnds) Closed() <-chan struct{} { return e.closed }

func (e *natsEnds) Subscribe(subject string, fn func(data []byte) []byte) (func(), error) {
	sub, err := e.nc.Subscribe(subject, func(m *nats.Msg) {
		if b := fn(m.Data); b != nil && m.Reply != "" {
			_ = m.Respond(b)
		}
	})
	if err != nil {
		return nil, err
	}
	return func() { _ = sub.Unsubscribe() }, e.nc.Flush()
}

func (e *natsEnds) Request(subject string, data []byte, timeout time.Duration) ([]byte, error) {
	m, err := e.nc.Request(subject, data, timeout)
	if err != nil {
		return nil, err
	}
	return m.Data, nil
}

// MainHost is the main of the real module host, of the build with the stamp runs: RunHost on the real machine (MOD1.9.2). A
// new install can take the program file between the start of the hub and this one: then it leaves the place, as a copy too
// many does, and that hub ends soon.
func MainHost(parts map[string]Part, names []string, runs string, orphan func(stand []byte)) int {
	s := realSys()
	if hub := s.Env[BuildEnv]; hub != "" && hub != runs {
		return ExitHeld
	}
	return RunHost(s, parts, names, orphan)
}
