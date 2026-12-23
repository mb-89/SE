package module

import (
	"errors"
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
	for _, k := range []string{NameEnv, VersionEnv, TokenEnv, URLEnv, LocksEnv} {
		p.Forget(k)
	}
	return Sys{Env: env, TryLock: p.TryLock, Pid: p.Pid(),
		Dial: func(url, token, service, version string) (Endpoints, error) {
			return Dial(url, token, service, version, nats.Timeout(time.Second))
		}}
}

// Dial connects to the hub with no reconnect: the module ends when its connection closes (S15). Its names are
// the endpoints of one micro service (S9).
func Dial(url, token, service, version string, o ...nats.Option) (Endpoints, error) {
	closed := make(chan struct{})
	nc, err := nats.Connect(url, append(o, nats.Token(token), nats.NoReconnect(),
		nats.ClosedHandler(func(*nats.Conn) { close(closed) }))...)
	if err != nil {
		return nil, err
	}
	srv, err := AddService(nc, micro.Config{Name: service, Version: version})
	if err != nil {
		nc.Close()
		return nil, err
	}
	return &natsEnds{nc: nc, srv: srv, closed: closed}, nil
}

// AddService adds the micro service c to nc. When the connection ends in the middle of it, the library cleans up a subscription that it never
// had and panics (nats.go v1.45.0, service.Stop): here that is an error, as any other end of the connection.
func AddService(nc *nats.Conn, c micro.Config) (srv micro.Service, err error) {
	if broke := Caught(func() { srv, err = micro.AddService(nc, c) }); broke != nil {
		return nil, errors.Join(nats.ErrConnectionClosed, broke)
	}
	return srv, err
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

func (e *natsEnds) Close() { e.nc.Close() }

func (e *natsEnds) Subscribe(subject string, fn func(data []byte) []byte) (func(), error) {
	return e.subscribe(subject, func(work func()) { work() }, fn)
}

// SubscribeEach is Subscribe with each message in a goroutine of its own.
func (e *natsEnds) SubscribeEach(subject string, fn func(data []byte) []byte) (func(), error) {
	return e.subscribe(subject, func(work func()) { go work() }, fn)
}

func (e *natsEnds) subscribe(subject string, run func(work func()), fn func(data []byte) []byte) (func(), error) {
	sub, err := e.nc.Subscribe(subject, func(m *nats.Msg) {
		run(func() {
			if b := fn(m.Data); b != nil && m.Reply != "" {
				_ = m.Respond(b)
			}
		})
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

// MainHost is the main of the real module host: RunHost on the real machine (MOD1.9.2).
func MainHost(parts map[string]Part, names []string, orphan func(stand []byte)) int {
	return RunHost(realSys(), parts, names, orphan)
}

// MainPart is the main of a program of its own for the module name: it joins the hub, runs the part, and ends with the hub.
// It gives the exit code.
func MainPart(name string, part Part) int {
	return RunHost(realSys(), map[string]Part{name: part}, []string{name}, nil)
}
