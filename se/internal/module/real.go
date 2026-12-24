package module

import (
	"regexp"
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
	env := Vars(p.Environ())
	for _, k := range []string{NameEnv, VersionEnv, TokenEnv, URLEnv, LocksEnv} {
		p.Forget(k)
	}
	return Sys{Env: env, TryLock: p.TryLock, Pid: p.Pid(),
		Dial: func(url, token, service, version string) (Endpoints, error) {
			return Dial(url, token, service, version, nats.Timeout(time.Second))
		}}
}

// Vars gives the variables of environ, each "name=value", by name.
func Vars(environ []string) map[string]string {
	env := map[string]string{}
	for _, kv := range environ {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	return env
}

// Connect connects to the hub at url with token and with no reconnect. closed closes with the connection.
func Connect(url, token string, o ...nats.Option) (nc *nats.Conn, closed chan struct{}, err error) {
	closed = make(chan struct{})
	nc, err = nats.Connect(url, append(o, nats.Token(token), nats.NoReconnect(),
		nats.ClosedHandler(func(*nats.Conn) { close(closed) }))...)
	return nc, closed, err
}

// Dial connects to the hub with no reconnect: the module ends when its connection closes (S15). Its names are
// the endpoints of one micro service (S9).
func Dial(url, token, service, version string, o ...nats.Option) (Endpoints, error) {
	nc, closed, err := Connect(url, token, o...)
	if err != nil {
		return nil, err
	}
	srv, err := micro.AddService(nc, micro.Config{Name: service, Version: Semantic(version)})
	if err != nil {
		nc.Close()
		return nil, err
	}
	return &natsEnds{nc: nc, srv: srv, closed: closed}, nil
}

// Semantic gives version as NATS takes it for a service, as in 1.2.3-word+build: it refuses any other, and the program could then not
// join. A version with no such beginning, as editable+5c7b7d8b of a component from a folder, goes behind 0.0.0.
func Semantic(version string) string {
	if semantic.MatchString(version) {
		return version
	}
	if v := "0.0.0-" + version; semantic.MatchString(v) {
		return v
	}
	return "0.0.0"
}

// semantic is the form of semver.org, by which NATS checks a version.
var semantic = regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(-(0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(\.(0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*)?(\+[0-9a-zA-Z-]+(\.[0-9a-zA-Z-]+)*)?$`)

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
	return e.subscribe(subject, false, fn)
}

// SubscribeEach is Subscribe with each message in a goroutine of its own.
func (e *natsEnds) SubscribeEach(subject string, fn func(data []byte) []byte) (func(), error) {
	return e.subscribe(subject, true, fn)
}

func (e *natsEnds) subscribe(subject string, each bool, fn func(data []byte) []byte) (func(), error) {
	stop, err := Listen(e.nc, subject, each, fn)
	if err != nil {
		return nil, err
	}
	return stop, e.nc.Flush()
}

// Listen gives fn the messages on subject, and answers one that asks with its result when there is one. With each, every
// message runs in a goroutine of its own: one that takes long holds no other.
func Listen(nc *nats.Conn, subject string, each bool, fn func(data []byte) []byte) (stop func(), err error) {
	answer := func(m *nats.Msg) {
		if b := fn(m.Data); b != nil && m.Reply != "" {
			_ = m.Respond(b)
		}
	}
	take := answer
	if each {
		take = func(m *nats.Msg) { go answer(m) }
	}
	sub, err := nc.Subscribe(subject, take)
	if err != nil {
		return nil, err
	}
	return func() { _ = sub.Unsubscribe() }, nil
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
