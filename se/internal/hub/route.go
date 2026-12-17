package hub

// The message port of HUB1 D4 (HUB1.2), built on Conn. An element instance opens its port by its name in
// wiring.yaml; through it, it writes and reads values and answers and calls requests by standard name. A value lives
// in the workspace's bucket in the hub (HUB1.5): Write puts, Read gets, Watch watches. The bus seeds the bucket with
// the defaults of contracts.json, which a reader gets, marked not provided, until a writer writes. The hub stamps
// each message.

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
	"se/internal/msg"
)

// The wiring files of chapter 6, copied from ch6/i2/contracts/ (TestEmbeddedContractsEqual keeps them equal).
//
//go:embed contracts/contracts.json contracts/ports.yaml contracts/wiring.yaml
var contractFiles embed.FS

// ErrNoResponders is the error of Conn.Request when no subscriber answers the subject.
var ErrNoResponders = errors.New("nats: no responders available for request")

// The forms of a workspace and of a standard name in a subject.
var (
	workspaceForm = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)
	nameForm      = regexp.MustCompile(`^[a-z0-9-]+/[a-z0-9-]+$`)
	notInName     = regexp.MustCompile(`[^A-Za-z0-9_-]+`)
)

const (
	// wait is how long a call or a read waits for its answer, unless Options say otherwise.
	wait = 5 * time.Second
	// maxBody is the largest message the hub carries (the daemon's MaxPayload). There are no chunks (R8).
	maxBody = 8 << 20
	// stampTime is the form of the stamp's `at`: UTC, RFC 3339 with milliseconds.
	stampTime = "2006-01-02T15:04:05.000Z07:00"
)

// Contracts are the three files the wiring is loaded from: contracts.json, ports.yaml and wiring.yaml.
type Contracts struct{ Names, Ports, Wiring []byte }

// Embedded gives the wiring files built into se.
func Embedded() Contracts {
	read := func(n string) []byte { b, _ := contractFiles.ReadFile("contracts/" + n); return b }
	return Contracts{Names: read("contracts.json"), Ports: read("ports.yaml"), Wiring: read("wiring.yaml")}
}

// Subject gives the hub subject of a standard name in workspace (MSG1 D5): se.<workspace>.<name>, with / as a dot.
func Subject(workspace, name string) (string, error) {
	if !workspaceForm.MatchString(workspace) {
		return "", fmt.Errorf("the workspace %q is not one subject part (letters, digits, - and _)", workspace)
	}
	if !nameForm.MatchString(name) {
		return "", fmt.Errorf("the name %q is not a standard name of two parts", name)
	}
	return "se." + workspace + "." + strings.Replace(name, "/", ".", 1), nil
}

// Workspace gives the workspace of the project whose top folder is top: its base name, as letters, digits, - and
// _, and 8 hex digits of the SHA-256 of the full path, so that two projects of one folder name stay apart.
func Workspace(top string) string {
	base := strings.Trim(notInName.ReplaceAllString(filepath.Base(top), "-"), "-")
	if base == "" {
		base = "project"
	}
	sum := sha256.Sum256([]byte(top))
	return base + "-" + hex.EncodeToString(sum[:4])
}

// Options are the choices of a bus that a test may change.
type Options struct {
	// Fixtures loads the recorded fixture of a default; nil leaves a fixture default without messages.
	Fixtures func(path string) ([]msg.Message, error)
	// Wait is how long a call or a read waits for an answer; 0 means 5 s.
	Wait time.Duration
	// Static is the router of this process, which OpenSE uses with the hub off (HUB1.3); nil gives a router of the
	// bus's own.
	Static *Static
	// Version is the build version of se, the version of each micro service the bus serves (HUB1.6 M3); "" gives
	// 0.0.0.
	Version string
}

// Bus is the hub as the element instances of one process see it: one connection, the wiring, and the workspace's
// value bucket.
type Bus struct {
	conn      Conn
	clock     sio.Clock
	workspace string
	token     string // the workspace token, which the programs se starts get (PR1 P6); "" on a bus of NewBus
	off       bool   // the bus runs on the static router: the hub is off (HUB1.3)
	wiring    *msg.Wiring
	names     msg.Names
	defaults  map[string]json.RawMessage
	o         Options

	values Bucket // the workspace's values (HUB1.5)

	// protocol is the hash of contracts.json, the protocol version of the services the bus serves (HUB1.6 M3)
	protocol string

	mu       sync.Mutex
	services map[string]*served // the micro service of each element instance that answers through this bus
}

// Open loads the wiring of c and refuses to start on a fault (a *msg.WiringRefused). Then it starts or joins the
// hub and gives the bus of workspace.
func Open(m Machine, clock sio.Clock, workspace string, c Contracts, o Options) (*Bus, error) {
	w, names, defaults, protocol, err := load(c)
	if err != nil {
		return nil, err
	}
	if _, err := Subject(workspace, "a/b"); err != nil {
		return nil, err
	}
	conn, token, err := Start(m, clock, workspace)
	if err != nil {
		return nil, err
	}
	b, err := newBus(conn, clock, workspace, w, names, defaults, protocol, o)
	if err != nil {
		return nil, err
	}
	b.token = token
	return b, nil
}

// NewBus gives the bus over conn for workspace, with the wiring of c. It refuses a wiring with a fault.
func NewBus(conn Conn, clock sio.Clock, workspace string, c Contracts, o Options) (*Bus, error) {
	w, names, defaults, protocol, err := load(c)
	if err != nil {
		return nil, err
	}
	if _, err := Subject(workspace, "a/b"); err != nil {
		return nil, err
	}
	return newBus(conn, clock, workspace, w, names, defaults, protocol, o)
}

// newBus opens the workspace's value bucket on conn and seeds it (HUB1.5 V5). On an error it closes conn.
func newBus(conn Conn, clock sio.Clock, workspace string, w *msg.Wiring, names msg.Names,
	defaults map[string]json.RawMessage, protocol string, o Options) (*Bus, error) {
	if o.Wait == 0 {
		o.Wait = wait
	}
	if o.Version == "" {
		o.Version = "0.0.0"
	}
	bk, err := conn.Bucket(BucketName(workspace))
	if err == nil {
		err = seed(bk, defaults)
	}
	if err != nil {
		conn.Close()
		return nil, refused("the hub's value bucket of "+workspace+" cannot be opened: "+err.Error(),
			"the hub keeps the values of each workspace in a bucket", "run the command again: se starts or joins the hub")
	}
	return &Bus{conn: conn, clock: clock, workspace: workspace, wiring: w, names: names, defaults: defaults, o: o,
		values: bk, protocol: protocol, services: map[string]*served{}}, nil
}

// load reads the names, the wiring and the defaults of c, and gives the protocol: the hash of contracts.json.
func load(c Contracts) (*msg.Wiring, msg.Names, map[string]json.RawMessage, string, error) {
	names, err := msg.ParseNames(c.Names)
	if err != nil {
		return nil, nil, nil, "", err
	}
	w, err := msg.LoadWiring(c.Ports, c.Wiring, names)
	if err != nil {
		return nil, nil, nil, "", err
	}
	var doc struct {
		Values map[string]struct {
			Default json.RawMessage `json:"default"`
		} `json:"values"`
	}
	if err := json.Unmarshal(c.Names, &doc); err != nil {
		return nil, nil, nil, "", fmt.Errorf("contracts.json: %w", err)
	}
	defaults := map[string]json.RawMessage{}
	for n, v := range doc.Values {
		defaults[n] = v.Default
	}
	sum := sha256.Sum256(c.Names)
	return w, names, defaults, hex.EncodeToString(sum[:]), nil
}

// Wiring gives the loaded wiring.
func (b *Bus) Wiring() *msg.Wiring { return b.wiring }

// Workspace gives the bus's workspace.
func (b *Bus) Workspace() string { return b.workspace }

// Raw sends data as it is to the responder of name and gives the raw reply (#Reply). It is the entry point of the
// contract test "refuses a newer major version" (fakehub.AskRaw): no port encodes or checks the ask.
func (b *Bus) Raw(name string, data []byte) ([]byte, error) {
	n, ok := b.names[name]
	if !ok || n.Kind != msg.KindRequest {
		return nil, refused("no standard request "+name, "a request of "+msg.Contracts,
			"use a request that contracts.json defines")
	}
	subject, err := Subject(b.workspace, name)
	if err != nil {
		return nil, err
	}
	return b.conn.Request(subject, data, b.o.Wait)
}

// Close ends the bus's connection. The values it wrote stay in the hub (HUB1.5).
func (b *Bus) Close() { b.conn.Close() }

// Port gives the port of instance, an instance that wiring.yaml loads.
func (b *Bus) Port(instance string) (sio.HubPort, error) {
	if !slices.Contains(b.wiring.Instances(), instance) {
		return nil, refused("no instance "+instance+" in the wiring",
			"an element opens its port by its instance name in wiring.yaml: "+strings.Join(b.wiring.Instances(), ", "),
			"use the instance name of the element, or add the instance to wiring.yaml")
	}
	return &port{b: b, instance: instance}, nil
}

// port is one instance's port on the bus.
type port struct {
	b        *Bus
	instance string
}

// role checks that the port's instance may act on name: as its writer or responder (lead), or as one of its
// readers or callers. It gives the name and its subject.
func (p *port) role(name, kind string, lead bool) (msg.Name, string, error) {
	n, ok := p.b.names[name]
	if !ok {
		return n, "", refused("no standard name "+name, "a name of "+msg.Contracts,
			"use a name that contracts.json defines")
	}
	if n.Kind != kind {
		return n, "", refused(name+" is a "+n.Kind+", not a "+kind, "a "+kind+" name for this operation",
			"use the operation of a "+n.Kind)
	}
	subject, err := Subject(p.b.workspace, name)
	if err != nil {
		return n, "", err
	}
	l, _ := p.b.wiring.Lead(name)
	if lead {
		if l.Instance != p.instance {
			what := map[string]string{msg.KindValue: "writes", msg.KindRequest: "answers"}[kind]
			return n, "", refused(p.instance+" "+what+" "+name+", but the wiring names "+l.Instance,
				"only "+l.Instance+" "+what+" "+name+" (wiring.yaml, one lead per name)",
				"bind a port of "+p.instance+" to "+name+" in wiring.yaml in place of "+l.String())
		}
		return n, subject, nil
	}
	if !slices.ContainsFunc(p.b.wiring.Followers(name), func(r msg.PortRef) bool { return r.Instance == p.instance }) {
		what := map[string]string{msg.KindValue: "reads", msg.KindRequest: "calls"}[kind]
		return n, "", refused(p.instance+" "+what+" "+name+", but no port of "+p.instance+" is bound to it",
			"an instance "+what+" only the names its ports are bound to in wiring.yaml",
			"bind a port of "+p.instance+" to "+name+" in wiring.yaml")
	}
	return n, subject, nil
}

// stamp stamps m with the bus's time and the port's instance, and encodes it. A settings message keeps `source`
// for its origin (MSG1.1 open 1). A log message in an answer that has both `at` and `source` keeps them: it is a
// line read back from the log. An ask is always stamped anew. Encode stamps m in place.
func (p *port) stamp(m msg.Message, answer bool) ([]byte, error) {
	s := m.Stamped()
	if answer && s.At != "" && s.Source != "" && msg.NameOf(m) == "log" {
		return msg.Encode(m) // a line read back keeps the time and source it was written with (LOG1.2 R3)
	}
	s.At = p.b.clock.Now().UTC().Format(stampTime)
	if msg.NameOf(m) != "settings" {
		s.Source = p.instance
	}
	return msg.Encode(m)
}

// list encodes ms of type typ as a JSON list, stamped; one is one message when single is set.
func (p *port) list(name, typ string, ms []msg.Message, single, answer bool) ([]byte, error) {
	parts := make([][]byte, 0, len(ms))
	for _, m := range ms {
		if got := msg.NameOf(m); got != typ {
			return nil, refused(fmt.Sprintf("%s sends a %s message on %s", p.instance, got, name),
				fmt.Sprintf("%s carries %s messages", name, typ), "send a "+typ+" message on "+name)
		}
		b, err := p.stamp(m, answer)
		if err != nil {
			return nil, err
		}
		parts = append(parts, b)
	}
	out := append(append([]byte("["), bytes.Join(parts, []byte(","))...), ']')
	if single && len(parts) == 1 {
		out = parts[0]
	}
	if len(out) > maxBody {
		return nil, refused(fmt.Sprintf("the message on %s has %d bytes", name, len(out)),
			fmt.Sprintf("a message of at most %d bytes", maxBody), "send less on "+name+", or split the value")
	}
	return out, nil
}

func (p *port) Write(name string, ms ...msg.Message) error {
	n, _, err := p.role(name, msg.KindValue, true)
	if err != nil {
		return err
	}
	data, err := p.list(name, n.Type, ms, false, false)
	if err != nil {
		return err
	}
	if _, err := p.b.values.Put(name, data); err != nil {
		return p.lost(err)
	}
	return nil
}

func (p *port) Read(name string) (sio.Value, error) {
	n, _, err := p.role(name, msg.KindValue, false)
	if err != nil {
		return sio.Value{}, err
	}
	data, _, err := p.b.values.Get(name)
	if errors.Is(err, ErrNoKey) {
		return sio.Value{}, refused("the hub's bucket holds no entry of "+name,
			"the bus seeds every value of "+msg.Contracts+" when it opens",
			"run the command again: a newer se may have reset the values")
	}
	if err != nil {
		return sio.Value{}, p.lost(err)
	}
	if !written(data) {
		var e struct {
			Default json.RawMessage `json:"default"`
		}
		if err := json.Unmarshal(data, &e); err != nil {
			return sio.Value{}, refused("the hub's entry of "+name+" is no value: "+err.Error(),
				"a written list of messages or a seeded default", "run the command again with the same se on both sides")
		}
		return p.b.defaultValue(name, n.Type, e.Default)
	}
	ms, err := decodeList(data, n.Type)
	if err != nil {
		var x *msg.Refusal
		if errors.As(err, &x) {
			c := *x
			c.Cause = "the value " + name + ": " + c.Cause
			return sio.Value{}, &c
		}
		return sio.Value{}, err
	}
	return sio.Value{Name: name, Messages: ms, Provided: true}, nil
}

func (p *port) Watch(name string, fn func(sio.Value)) (func(), error) {
	n, _, err := p.role(name, msg.KindValue, false)
	if err != nil {
		return nil, err
	}
	stop, err := p.b.values.Watch(name, func(data []byte) {
		if !written(data) {
			return // a reset to the default is no write (V7)
		}
		if ms, err := decodeList(data, n.Type); err == nil { // a write this build cannot read is not delivered
			fn(sio.Value{Name: name, Messages: ms, Provided: true})
		}
	})
	if err != nil {
		return nil, p.lost(err)
	}
	return stop, nil
}

func (p *port) Call(name string, ask msg.Message) ([]msg.Message, error) {
	n, subject, err := p.role(name, msg.KindRequest, false)
	if err != nil {
		return nil, err
	}
	data, err := p.list(name, n.Type, []msg.Message{ask}, true, false)
	if err != nil {
		return nil, err
	}
	raw, err := p.b.conn.Request(subject, data, p.b.o.Wait)
	if err != nil {
		lead, _ := p.b.wiring.Lead(name)
		cause := "no responder answers " + name
		if !errors.Is(err, ErrNoResponders) {
			cause = "the responder of " + name + " did not answer: " + err.Error()
		}
		return nil, refused(cause, lead.Instance+" answers "+name+" while se runs",
			"run the command again; if it fails again, check that "+lead.Instance+" runs")
	}
	return reply(name, n.Answers, raw)
}

// Answer makes fn the responder of name: an endpoint of the micro service of the port's instance (HUB1.6 M1). A
// name that a service of the workspace answers already, in this process or another, is refused (M4).
func (p *port) Answer(name string, fn func(ask msg.Message) ([]msg.Message, error)) (func(), error) {
	n, subject, err := p.role(name, msg.KindRequest, true)
	if err != nil {
		return nil, err
	}
	b := p.b
	b.mu.Lock()
	defer b.mu.Unlock()
	other, err := b.answerer(name)
	if err != nil {
		return nil, p.lost(err)
	}
	if other != "" {
		return nil, refused(p.instance+" answers "+name+", but "+other+" answers it already",
			"one responder per request in a workspace, in any process",
			"stop the first responder of "+name+" before another one answers it")
	}
	s := b.services[p.instance]
	if s == nil {
		s = &served{endpoints: map[string]EndpointSpec{}}
		b.services[p.instance] = s
	}
	s.endpoints[name] = EndpointSpec{Name: endpointName(name), Subject: subject, Metadata: map[string]string{"name": name},
		Fn: func(data []byte) ([]byte, bool) { return p.respond(name, n, fn, data) }}
	if err := b.serve(p.instance); err != nil {
		delete(s.endpoints, name)
		return nil, p.lost(err)
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			b.mu.Lock()
			defer b.mu.Unlock()
			delete(s.endpoints, name)
			_ = b.serve(p.instance) // a failed restart leaves the old service; the bus's close ends it
		})
	}, nil
}

// respond reads an ask strictly, runs fn and gives the reply (#Reply): the answer, or the refusal, and true for a
// refusal (the stats count it as an error, HUB1.6 M7).
func (p *port) respond(name string, n msg.Name, fn func(msg.Message) ([]msg.Message, error), data []byte) ([]byte, bool) {
	ask, _ := msg.New(n.Type)
	if err := msg.DecodeInto(data, ask); err != nil {
		return refusedReply(asRefusal(err, name, p.instance)), true
	}
	out, err := fn(ask)
	if err != nil {
		return refusedReply(asRefusal(err, name, p.instance)), true
	}
	body, err := p.list(name, n.Answers, out, true, true)
	if err != nil {
		return refusedReply(asRefusal(err, name, p.instance)), true
	}
	return append(append([]byte(`{"answer":`), body...), '}'), false
}

// lost is the refusal when the connection to the hub fails. A client then starts or joins the hub again (H9).
func (p *port) lost(err error) error {
	return refused("the connection to the hub failed: "+err.Error(), "the hub answers while se runs",
		"run the command again: se starts or joins the hub")
}

// defaultValue gives the value of a seed entry: the default raw of contracts.json, not provided (HUB1.2 R3).
func (b *Bus) defaultValue(name, typ string, raw json.RawMessage) (sio.Value, error) {
	v := sio.Value{Name: name}
	var shape map[string]json.RawMessage
	if err := json.Unmarshal(raw, &shape); err != nil || len(shape) == 0 {
		return v, nil // #Empty, or no default
	}
	if u, ok := shape["unknown"]; ok && len(shape) == 1 {
		v.Unknown = string(u) == "true"
		return v, nil
	}
	if f, ok := shape["fixture"]; ok && len(shape) == 1 {
		_ = json.Unmarshal(f, &v.Fixture)
		if b.o.Fixtures != nil {
			ms, err := b.o.Fixtures(v.Fixture)
			if err != nil {
				return v, fmt.Errorf("the default of %s, the fixture %s: %w", name, v.Fixture, err)
			}
			v.Messages = ms
		}
		return v, nil
	}
	m, _ := msg.New(typ)
	if err := msg.DecodeInto(raw, m); err != nil {
		return v, fmt.Errorf("the default of %s in contracts.json: %w", name, err)
	}
	v.Messages = []msg.Message{m}
	return v, nil
}

// reply reads a reply (#Reply) on name whose answer has type typ: one message or a list.
func reply(name, typ string, raw []byte) ([]msg.Message, error) {
	var r struct {
		Answer  json.RawMessage `json:"answer"`
		Refused *msg.Refusal    `json:"refused"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, refused("the reply on "+name+" is not a reply: "+err.Error(),
			`{"answer": …} or {"refused": …}`, "update se on both sides")
	}
	if r.Refused != nil {
		return nil, r.Refused
	}
	ms, err := decodeList(r.Answer, typ)
	if err != nil {
		var x *msg.Refusal
		if errors.As(err, &x) {
			c := *x
			c.Cause = "the answer on " + name + ": " + c.Cause
			return nil, &c
		}
		return nil, err
	}
	return ms, nil
}

// decodeList reads one message or a JSON list of messages of type typ, strictly.
func decodeList(data []byte, typ string) ([]msg.Message, error) {
	var parts []json.RawMessage
	if t := bytes.TrimSpace(data); len(t) > 0 && t[0] == '[' {
		if err := json.Unmarshal(t, &parts); err != nil {
			return nil, err
		}
	} else {
		parts = []json.RawMessage{data}
	}
	out := make([]msg.Message, 0, len(parts))
	for _, p := range parts {
		m, _ := msg.New(typ)
		if err := msg.DecodeInto(p, m); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, nil
}

// asRefusal gives err as a refusal: a *msg.Refusal as it is, any other error in the Q5 form.
func asRefusal(err error, name, instance string) *msg.Refusal {
	var r *msg.Refusal
	if errors.As(err, &r) {
		return r
	}
	return refused(instance+" failed to answer "+name+": "+err.Error(),
		"the responder of "+name+" answers, or refuses with cause, expectation and remedy",
		"fix the fault the cause names, then ask again")
}

// refusedReply gives the reply {"refused": r}.
func refusedReply(r *msg.Refusal) []byte {
	b, _ := json.Marshal(msg.Reply{Refused: r})
	return b
}

// Lazy is a sio.Hub that opens its bus at the first Port call, so a command that uses no hub starts none.
type Lazy struct {
	mu   sync.Mutex
	open func() (*Bus, error)
	bus  *Bus
}

// NewLazy gives a hub that calls open at the first Port call; a failed open is tried again at the next.
func NewLazy(open func() (*Bus, error)) *Lazy { return &Lazy{open: open} }

func (l *Lazy) Port(instance string) (sio.HubPort, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.bus == nil {
		b, err := l.open()
		if err != nil {
			return nil, err
		}
		l.bus = b
	}
	return l.bus.Port(instance)
}

func (l *Lazy) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.bus != nil {
		l.bus.Close()
		l.bus = nil
	}
}

// ChildEnv gives the variables a program that se starts needs to join this bus: TokenEnv and WorkspaceEnv. With the
// hub off, it gives OffEnv and WorkspaceEnv: the program runs with the hub off too, in a router of its own (S6).
func (b *Bus) ChildEnv() map[string]string {
	if b.off {
		return map[string]string{OffEnv: "1", WorkspaceEnv: b.workspace}
	}
	return map[string]string{TokenEnv: b.token, WorkspaceEnv: b.workspace}
}

// ChildEnv gives the variables of the open bus (Bus.ChildEnv), or none while no port opened it.
func (l *Lazy) ChildEnv() map[string]string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.bus == nil {
		return nil
	}
	return l.bus.ChildEnv()
}

// WorkspaceEnv carries the workspace name to the programs se starts, beside its token (TokenEnv): a worker in
// another folder then still uses the subjects of its workspace.
const WorkspaceEnv = "SE_WORKSPACE"

// OpenSE gives the bus of an se process in the project whose top folder is top. With the hub off (Off), it gives a
// bus on the static router of o.Static and uses no machine (m may be nil). A program that se started joins with the
// inherited token and workspace (env); any other se process starts or joins the hub for the workspace of top. It
// loads the wiring first and refuses to start on a fault.
func OpenSE(m Machine, clock sio.Clock, env map[string]string, top string, c Contracts, o Options) (*Bus, error) {
	if !Off(env) && env[TokenEnv] == "" {
		return Open(m, clock, Workspace(top), c, o)
	}
	w, names, defaults, protocol, err := load(c)
	if err != nil {
		return nil, err
	}
	ws := env[WorkspaceEnv]
	if ws == "" {
		ws = Workspace(top)
	}
	if _, err := Subject(ws, "a/b"); err != nil {
		return nil, refused("the workspace in "+WorkspaceEnv+" is not a workspace: "+err.Error(),
			"se gives its programs the workspace name and its token", "start this program from se")
	}
	if Off(env) {
		r := o.Static
		if r == nil {
			r = NewStatic()
		}
		b, err := newBus(r.Conn(), clock, ws, w, names, defaults, protocol, o)
		if err != nil {
			return nil, err
		}
		b.off = true
		return b, nil
	}
	conn, err := Join(m, clock, env)
	if err != nil {
		return nil, err
	}
	b, err := newBus(conn, clock, ws, w, names, defaults, protocol, o)
	if err != nil {
		return nil, err
	}
	b.token = env[TokenEnv]
	return b, nil
}
