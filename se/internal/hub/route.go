package hub

// The message port of HUB1 D4 (HUB1.2), built on Conn. An element instance opens its port by its module name
// (MOD1.2); through it, it writes and reads values and answers and calls requests by standard name. A value lives
// in the workspace's bucket in the hub (HUB1.5): Write puts, Read gets, Watch watches. The bus seeds the bucket with
// the defaults of contracts.cue, which a reader gets, marked not provided, until a writer writes. The hub stamps
// each message.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"se/internal/errid"
	"se/internal/io/clock"
	sio "se/internal/io/port"
	"se/internal/msg"
	"se/internal/msg/contract"
	"se/internal/resolve"
)

// The wiring comes from the resolver's plan (MOD1.2): each module's module.yaml and the project's se.yaml. The names
// and their defaults come from the compiled catalog contracts.cue (msg/contract), not from a file.
//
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

// Contracts are what a bus runs on: the compiled catalog, which gives the names and their defaults and checks every
// message the bus receives, and the wiring of the resolver's plan (MOD1.2).
type Contracts struct {
	Checker *contract.Checker
	Wiring  *msg.Wiring
	Info    []*msg.Refusal // the plan's info findings: resolve.link.direct
	// Installed are the modules beside SE's own that are in the catalog and the wiring; its Broken says why others are not.
	Installed resolve.Installed
}

// Embedded gives the contracts built into se: the catalog, and the plan of the built-in modules for a project with
// no port changes. It compiles contracts.cue: every program of SE does, once, at start (MSG1.4).
func Embedded() (Contracts, error) { return With(resolve.Installed{}) }

// With gives the contracts of SE with the modules in: each brings the names of its contract.cue and its ports (MOD1.15).
// A module whose contract or ports do not fit is left out, and the others stay. Each program of a machine gives the same
// modules, else two of them would each reset the values that the other one does not know.
func With(in resolve.Installed) (Contracts, error) {
	c, err := joined(in)
	if err == nil || len(in.Modules) == 0 {
		return c, err
	}
	good := in
	good.Modules = nil
	for _, m := range in.Modules { // one after the other: the one that does not fit is found
		try := good
		try.Modules = append(slices.Clone(good.Modules), m)
		if _, err := joined(try); err != nil {
			good = good.Without(m.Element, refused(errid.HubModuleUnfit, "the module "+m.Element+" does not fit: "+why(err),
				"the contract.cue and the ports of a module fit SE and the other modules", "correct the module, or remove its folder; until then SE runs without it"))
			continue
		}
		good = try
	}
	return joined(good)
}

// why gives the first cause of err.
func why(err error) string {
	var many *resolve.Refused
	if errors.As(err, &many) && len(many.Errors) > 0 {
		return many.Errors[0].Cause
	}
	var one *msg.Refusal
	if errors.As(err, &one) {
		return one.Cause
	}
	return msg.First(err.Error())
}

// joined compiles the catalog with the contracts of the modules in, and checks the wiring with their ports.
func joined(in resolve.Installed) (Contracts, error) {
	var files []contract.File
	for _, m := range in.Modules {
		if src, ok := in.Contracts[m.Element]; ok {
			files = append(files, contract.File{Name: m.Element + "/contract.cue", Src: "\n" + src})
		}
	}
	c, err := contract.CompileWith(msg.ContractsCUE, files)
	if err != nil {
		return Contracts{}, err
	}
	return Contracts{Checker: c, Installed: in}.ForProject(nil)
}

// ForProject checks the modules again for the project's se.yaml (components.se.connect) and gives the
// contracts of its plan. On any error it gives a *resolve.Refused with every error, and no contracts (MOD1 D10).
func (c Contracts) ForProject(seYAML []byte) (Contracts, error) {
	names, err := c.Checker.Names()
	if err != nil {
		return Contracts{}, err
	}
	p, err := resolve.ReadProject(seYAML)
	if err != nil {
		return Contracts{}, err
	}
	fsys, root := resolve.Builtin()
	ms, err := resolve.Load(fsys, root)
	if err != nil {
		return Contracts{}, err
	}
	plan, errs := resolve.Check(p, names, append(ms, c.Installed.Modules...))
	if len(errs) > 0 {
		return Contracts{}, &resolve.Refused{Errors: errs}
	}
	c.Wiring, c.Info = plan.Wiring, plan.Info
	return c, nil
}

// Plan gives the wiring of c.
func (c Contracts) Plan() *msg.Wiring { return c.Wiring }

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
	// Fault hears of each responder and watcher of this bus that panics or is stuck. nil: nobody watches them; a
	// panic of a responder is still a refusal of its ask.
	Fault func(Fault)
	// Until is when a caller that must answer soon, a hook, waits no longer for a hub that starts. Zero: it waits as
	// long as a start may take.
	Until time.Time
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
	checker   *contract.Checker // checks each message the bus receives
	o         Options

	values   Bucket     // the workspace's values (HUB1.5)
	seed     string     // the seed of a bucket that only this build opened
	changing sync.Mutex // held while a set in groups changes: its head and its groups change together

	mu        sync.Mutex
	answering map[string]func([]byte) []byte // the requests this bus answers; nil: its responder is not on the hub yet
	served    map[string]*Served             // the requests that this bus answered, by name; it keeps those of a stopped responder
	leaving   bool                           // the daemon leaves its place: no new ask from outside (leave)
	working   int                            // the asks that the responders have now
	closing   sync.Once
	gone      chan struct{} // closed when the bus is
}

// Open loads the wiring of c and refuses to start on a fault (a *msg.WiringRefused). Then it starts or joins the
// hub and gives the bus of workspace.
func Open(m Machine, clock sio.Clock, workspace string, c Contracts, o Options) (*Bus, error) {
	return open(m, clock, workspace, "", c, o)
}

// open is Open that names the top folder of the workspace to the hub ("" when it is not known).
func open(m Machine, clock sio.Clock, workspace, top string, c Contracts, o Options) (*Bus, error) {
	b, err := prepare(clock, workspace, c, o)
	if err != nil {
		return nil, err
	}
	conn, err := lastingOver(m, clock, func(until time.Time) (conn Conn, err error) {
		conn, b.token, err = startAt(m, clock, workspace, "", top, sooner(o.Until, until))
		return conn, err
	})
	if err != nil {
		return nil, err
	}
	conn.fill = b.fill
	return b.connect(conn)
}

// sooner gives the earlier one of two times; a zero one is never.
func sooner(a, b time.Time) time.Time {
	if a.IsZero() || !b.IsZero() && b.Before(a) {
		return b
	}
	return a
}

// NewBus gives the bus over conn for workspace, with the wiring of c. It refuses a wiring with a fault.
func NewBus(conn Conn, clock sio.Clock, workspace string, c Contracts, o Options) (*Bus, error) {
	b, err := prepare(clock, workspace, c, o)
	if err != nil {
		return nil, err
	}
	return b.connect(conn)
}

// badWorkspace is the error of prepare for a workspace that is no subject part.
type badWorkspace struct{ error }

// prepare gives the bus of workspace with the names, the defaults and the wiring of the compiled contracts of c, not
// yet connected. It refuses a wiring with a fault, then a workspace that is no subject part.
func prepare(clock sio.Clock, workspace string, c Contracts, o Options) (*Bus, error) {
	if c.Checker == nil {
		return nil, refused(errid.HubContractsNone, "the bus has no compiled contracts",
			"every bus is opened with the contracts of hub.Embedded", "open the bus with hub.Embedded()")
	}
	names, err := c.Checker.Names()
	if err != nil {
		return nil, err
	}
	w := c.Wiring
	if w == nil {
		return nil, refused(errid.HubContractsNone, "the bus has no wiring",
			"every bus is opened with the contracts of hub.Embedded", "open the bus with hub.Embedded()")
	}
	defaults := c.Checker.Defaults()
	for _, f := range slices.Sorted(maps.Keys(defaults)) {
		if msg.IsFamily(f) { // each member with a writer is a value of its own (MOD1 D13)
			for _, m := range w.Members(f) {
				defaults[m] = defaults[f]
			}
			delete(defaults, f)
		}
	}
	if _, err := Subject(workspace, "a/b"); err != nil {
		return nil, badWorkspace{err}
	}
	if o.Wait == 0 {
		o.Wait = wait
	}
	return &Bus{clock: clock, workspace: workspace, wiring: w, names: names, defaults: defaults,
		checker: c.Checker, o: o, answering: map[string]func([]byte) []byte{}, served: map[string]*Served{}, gone: make(chan struct{})}, nil
}

// connect opens the workspace's value bucket on conn and seeds it (HUB1.5 V5). On an error it closes conn.
func (b *Bus) connect(conn Conn) (*Bus, error) {
	bk, err := conn.Bucket(BucketName(b.workspace), Memory)
	if err == nil {
		b.seed = seedOf(b.defaults, b.checker.Hash())
		err = b.fill(bk)
	}
	if err != nil {
		conn.Close()
		return nil, refused(errid.HubValuesClosed, "the hub's value bucket of "+b.workspace+" cannot be opened: "+err.Error(),
			"the hub keeps the values of each workspace in a bucket", "run the command again: se starts or joins the hub")
	}
	b.conn, b.values = conn, bk
	return b, nil
}

// fill fills the bucket bk with the defaults of b (seed).
func (b *Bus) fill(bk Bucket) error { return seed(bk, b.checker.Hash(), b.defaults) }

// onReset calls fn each time a build with other defaults resets the values (seed), until the bus closes.
func (b *Bus) onReset(fn func()) {
	last := b.seed
	_, _ = b.values.Watch(seedKey, func(data []byte) {
		reset := !sameDefaults(last, string(data))
		if last = string(data); reset {
			fn()
		}
	})
}

// Wiring gives the loaded wiring.
func (b *Bus) Wiring() *msg.Wiring { return b.wiring }

// Workspace gives the bus's workspace.
func (b *Bus) Workspace() string { return b.workspace }

// Raw sends data as it is to the responder of name and gives the raw reply (#Reply). It is the entry point of the
// contract test "refuses a newer major version" (hubkit.AskRaw): no port encodes or checks the ask.
func (b *Bus) Raw(name string, data []byte) ([]byte, error) {
	n, ok := b.names[name]
	if !ok || n.Kind != msg.KindRequest {
		return nil, refused(errid.HubNameUnknown, "no standard request "+name, "a request of "+msg.Contracts,
			"use a request that contracts.cue defines")
	}
	subject, err := Subject(b.workspace, name)
	if err != nil {
		return nil, err
	}
	return b.conn.Request(subject, data, b.o.Wait)
}

// Close ends the bus's connection. The values it wrote stay in the hub (HUB1.5).
func (b *Bus) Close() {
	b.closing.Do(func() { close(b.gone) })
	b.conn.Close()
}

// Port gives the port of instance, a module of the plan.
func (b *Bus) Port(instance string) (sio.HubPort, error) {
	if !slices.Contains(b.wiring.Instances(), instance) {
		return nil, refused(errid.HubModuleUnknown, "no instance "+instance+" in the wiring",
			"an element opens its port by its module name: "+strings.Join(b.wiring.Instances(), ", "),
			"use the module name of the element, or add the module to the project")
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
	n, ok := p.b.names.Of(name)
	if !ok {
		return n, "", refused(errid.HubNameUnknown, "no standard name "+name, "a name of "+msg.Contracts,
			"use a name that contracts.cue defines")
	}
	if n.Kind != kind {
		return n, "", refused(errid.HubNameKind, name+" is a "+n.Kind+", not a "+kind, "a "+kind+" name for this operation",
			"use the operation of a "+n.Kind)
	}
	if msg.IsFamily(name) {
		if lead {
			return n, "", refused(errid.HubNameFamily, p.instance+" writes the family "+name, "a writer writes one member of a family",
				"write the member of "+name+" that its module.yaml binds to "+p.instance)
		}
		if !slices.ContainsFunc(p.b.wiring.Followers(name), func(r msg.PortRef) bool { return r.Instance == p.instance }) {
			return n, "", refused(errid.HubNameUnbound, p.instance+" reads "+name+", but no port of "+p.instance+" is bound to it",
				"an instance reads only the names its ports are bound to in its module.yaml",
				"bind a port of "+p.instance+" to "+name+" in its module.yaml")
		}
		return n, "", nil // a family has no subject: its members have
	}
	subject, err := Subject(p.b.workspace, name)
	if err != nil {
		return n, "", err
	}
	l, _ := p.b.wiring.Lead(name)
	if lead {
		if l.Instance != p.instance {
			what := map[string]string{msg.KindValue: "writes", msg.KindRequest: "answers"}[kind]
			return n, "", refused(errid.HubNameLead, p.instance+" "+what+" "+name+", but the wiring names "+l.Instance,
				"only "+l.Instance+" "+what+" "+name+" (one lead per name)",
				"bind a port of "+p.instance+" to "+name+" in its module.yaml in place of "+l.String())
		}
		return n, subject, nil
	}
	if kind == msg.KindValue && l.Instance == p.instance {
		return n, subject, nil // a writer reads its own value back: a set is read, merged and written (CK1.5)
	}
	if !slices.ContainsFunc(p.b.wiring.Readers(name), func(r msg.PortRef) bool { return r.Instance == p.instance }) {
		what := map[string]string{msg.KindValue: "reads", msg.KindRequest: "calls"}[kind]
		return n, "", refused(errid.HubNameUnbound, p.instance+" "+what+" "+name+", but no port of "+p.instance+" is bound to it",
			"an instance "+what+" only the names its ports are bound to in its module.yaml",
			"bind a port of "+p.instance+" to "+name+" in its module.yaml")
	}
	return n, subject, nil
}

// stamp stamps m with the bus's time and the port's instance, and encodes it. A settings message keeps `source`
// for its origin (MSG1.1 open 1). A log message in an answer that has both `at` and `source` keeps them: it is a
// line read back from the log. An ask is always stamped anew. Encode stamps m in place.
func (p *port) stamp(m msg.Message, answer bool) ([]byte, error) {
	s := msg.StampOf(m)
	always, inAnswer := p.b.checker.Keeps(msg.NameOf(m)) // the type's rule is in the catalog (MOD1.10)
	set := map[string]bool{"at": s.At != "", "source": s.Source != ""}
	if answer && len(inAnswer) > 0 && !slices.ContainsFunc(inAnswer, func(f string) bool { return !set[f] }) {
		return msg.Encode(m) // e.g. a log line read back keeps the time and source it was written with (LOG1.2 R3)
	}
	if !slices.Contains(always, "at") {
		s.At = p.b.clock.Now().UTC().Format(stampTime)
	}
	if !slices.Contains(always, "source") {
		s.Source = p.instance
	}
	msg.SetStamp(m, s)
	return msg.Encode(m)
}

// list encodes ms of type typ as a JSON list, stamped; one is one message when single is set.
func (p *port) list(name, typ string, ms []msg.Message, single, answer bool) ([]byte, error) {
	parts := make([][]byte, 0, len(ms))
	for _, m := range ms {
		if got := msg.NameOf(m); got != typ {
			return nil, refused(errid.HubMessageType, fmt.Sprintf("%s sends a %s message on %s", p.instance, got, name),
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
		return nil, refused(errid.HubMessageSize, fmt.Sprintf("the message on %s has %d bytes", name, len(out)),
			fmt.Sprintf("a message of at most %d bytes", maxBody), "send less on "+name+", or split the value")
	}
	return out, nil
}

func (p *port) Write(name string, ms ...msg.Message) error {
	n, _, err := p.role(name, msg.KindValue, true)
	if err != nil {
		return err
	}
	if n.Group != "" {
		return p.change(name, n, nil, func([]msg.Message) ([]msg.Message, error) { return ms, nil })
	}
	data, err := p.entry(name, n, p.records(name, n.Type), ms)
	if data == nil || err != nil {
		return err
	}
	if _, err := p.b.values.Put(name, data); err != nil {
		return p.lost(err)
	}
	return nil
}

// entry gives the entry of ms on name, or nil when it is equal to old, the entry's records now (nil: no write yet).
// An equal write is not published: it would wake each watcher for nothing. A value whose writes are events is
// published each time.
//
// A value is checked by its writer, and only here: a bad value would stay in the bucket, and no reader checks it
// (MSG1.4). A record of old was checked when it was written, so a change of one record in a set costs one check.
func (p *port) entry(name string, n msg.Name, old, ms []msg.Message) ([]byte, error) {
	data, err := p.list(name, n.Type, ms, false, false)
	if err != nil {
		return nil, err
	}
	was := make([]string, len(old))
	checked := make(map[string]bool, len(old))
	for i, m := range old {
		was[i] = p.content(m)
		checked[was[i]] = true
	}
	now := make([]string, len(ms))
	for i, m := range ms {
		now[i] = p.content(m)
		if checked[now[i]] {
			continue
		}
		e, err := msg.Encode(m)
		if err == nil {
			err = p.b.checker.Check(e)
		}
		if err != nil {
			return nil, err
		}
	}
	if old != nil && !n.Event && slices.Equal(was, now) {
		return nil, nil
	}
	return data, nil
}

// records gives the records that the bucket holds for name; nil when no writer wrote it.
func (p *port) records(name, typ string) []msg.Message {
	data, _, err := p.b.values.Get(name)
	if err != nil || !written(data) {
		return nil
	}
	ms, err := decode(data, typ, p.b.again())
	if err != nil {
		return nil // nothing is known as checked: the writer checks every record
	}
	return ms
}

// content gives m as JSON without the parts of its stamp that each write sets anew.
func (p *port) content(m msg.Message) string {
	s := msg.StampOf(m)
	bare := s
	always, _ := p.b.checker.Keeps(msg.NameOf(m))
	if !slices.Contains(always, "at") {
		bare.At = ""
	}
	if !slices.Contains(always, "source") {
		bare.Source = ""
	}
	msg.SetStamp(m, bare)
	b, _ := json.Marshal(m)
	msg.SetStamp(m, s)
	return string(b)
}

func (p *port) Read(name string, groups ...string) (sio.Value, error) {
	n, _, err := p.role(name, msg.KindValue, false)
	if err == nil && len(groups) > 0 {
		err = grouped(name, n)
	}
	if err != nil {
		return sio.Value{}, err
	}
	return p.each(name, func(m string) (sio.Value, error) { return p.value(m, n, groups...) })
}

// each gives one(name), or for a family the value of all its members that have a writer, in name order (MOD1 D13).
// It is provided when a member is provided, and unknown when none is provided and a member is unknown.
func (p *port) each(name string, one func(member string) (sio.Value, error)) (sio.Value, error) {
	if !msg.IsFamily(name) {
		return one(name)
	}
	out := sio.Value{Name: name, Counts: map[string]int{}}
	unknown := false
	for _, m := range p.b.wiring.Members(name) {
		v, err := one(m)
		if err != nil {
			return sio.Value{}, err
		}
		out.Messages = append(out.Messages, v.Messages...)
		for k, c := range v.Counts {
			out.Counts[k] += c
		}
		if !v.Provided {
			out.Missing = append(out.Missing, m)
		}
		out.Provided = out.Provided || v.Provided
		unknown = unknown || v.Unknown
	}
	out.Unknown = unknown && !out.Provided
	return out, nil
}

// value gives the value of name from the bucket: the last write, or the default, not provided.
func (p *port) value(name string, n msg.Name, groups ...string) (sio.Value, error) {
	data, _, err := p.b.values.Get(name)
	if errors.Is(err, sio.ErrNoKey) {
		return sio.Value{}, refused(errid.HubValuesNone, "the hub's bucket holds no entry of "+name,
			"the bus seeds every value of "+msg.Contracts+" when it opens",
			"run the command again: a newer se may have reset the values")
	}
	if err != nil {
		return sio.Value{}, p.lost(err)
	}
	if h := headIn(data); n.Group != "" && h.Counts != nil {
		ms, err := p.members(name, n, groups)
		if err != nil {
			return sio.Value{}, err
		}
		v := p.setValue(name, h)
		v.Messages = flat(ms)
		return v, nil
	}
	if !written(data) {
		var e struct {
			Default json.RawMessage `json:"default"`
		}
		if err := json.Unmarshal(data, &e); err != nil {
			return sio.Value{}, refused(errid.HubValuesBroken, "the hub's entry of "+name+" is no value: "+err.Error(),
				"a written list of messages or a seeded default", "run the command again with the same se on both sides")
		}
		return p.b.defaultValue(name, n.Type, e.Default)
	}
	ms, err := decode(data, n.Type, p.b.again())
	if err != nil {
		return sio.Value{}, causedBy("the value "+name+": ", err)
	}
	return sio.Value{Name: name, Messages: ms, Provided: true}, nil
}

func (p *port) Watch(name string, fn func(sio.Value)) (func(), error) {
	n, _, err := p.role(name, msg.KindValue, false)
	if err != nil {
		return nil, err
	}
	if n.Group != "" {
		return p.watchCounts(name, n, fn)
	}
	fn = p.b.watched(name, n, fn)
	stop, err := p.b.values.Watch(name, func(data []byte) {
		if !written(data) {
			return // a reset to the default is no write (V7)
		}
		if ms, err := decode(data, n.Type, p.b.again()); err == nil { // a write this build cannot read is not delivered
			fn(sio.Value{Name: name, Messages: ms, Provided: true})
		}
	})
	if err != nil {
		return nil, p.lost(err)
	}
	return stop, nil
}

// watchCounts calls fn with the counts of the set in groups name after each write that changes the set; for a family,
// a write of a member (MOD1 D13). It reads no member of the set.
func (p *port) watchCounts(name string, n msg.Name, fn func(sio.Value)) (func(), error) {
	fn = p.b.watched(name, n, fn)
	sets := []string{name}
	if msg.IsFamily(name) {
		sets = p.b.wiring.Members(name)
	}
	var stops []func()
	stopAll := func() {
		for _, s := range stops {
			s()
		}
	}
	var mu sync.Mutex // each member has a watch of its own: without it, fn could get older counts last
	for _, m := range sets {
		stop, err := p.b.values.Watch(m, func(data []byte) {
			if h := headIn(data); h.Counts == nil || h.Open {
				return // a reset to the default is no write (V7); an open head has its write to come
			}
			mu.Lock()
			defer mu.Unlock()
			if v, err := p.count(name, n); err == nil {
				fn(v)
			}
		})
		if err != nil {
			stopAll()
			return nil, p.lost(err)
		}
		stops = append(stops, stop)
	}
	return stopAll, nil
}

// callWait gives how long a call of the request n waits for its answer: its own wait of contracts.cue when that is
// longer than the bus's wait.
func callWait(n msg.Name, bus time.Duration) time.Duration { return max(n.Wait, bus) }

func (p *port) Call(name string, ask msg.Message) ([]msg.Message, error) {
	n, subject, err := p.role(name, msg.KindRequest, false)
	if err != nil {
		return nil, err
	}
	data, err := p.list(name, n.Type, []msg.Message{ask}, true, false)
	if err != nil {
		return nil, err
	}
	p.b.mu.Lock()
	own := p.b.answering[name]
	p.b.mu.Unlock()
	limit := callWait(n, p.b.o.Wait)
	var raw []byte
	if own == nil {
		raw, err = p.b.conn.Request(subject, data, limit)
	} else { // each session answers for itself: the end of the hub cuts nothing
		raw, err = p.b.askSelf(own, data, limit)
	}
	if err != nil {
		lead, _ := p.b.wiring.Lead(name)
		cause, first := "no responder answers "+name, ""
		if !errors.Is(err, ErrNoResponders) { // the responder has the request and does not see that the caller left
			cause = "the responder of " + name + " did not answer: " + err.Error() + "; it may still do the request"
			first = "look whether the change is there; if not, "
		}
		return nil, refused(errid.HubUnanswered, cause, lead.Instance+" answers "+name+" while se runs",
			first+"run the command again; if it fails again, run RUNME setup install, which starts a new hub")
	}
	return p.b.reply(name, n.Answers, raw)
}

// askSelf asks the responder own of this bus. The end of the bus ends the wait, as it does for an ask over the hub.
func (b *Bus) askSelf(own func([]byte) []byte, data []byte, limit time.Duration) ([]byte, error) {
	answer := make(chan []byte, 1)
	go func() { answer <- own(data) }()
	select {
	case raw := <-answer:
		return raw, nil
	case <-b.gone:
		return nil, errCut
	case <-clock.Real{}.After(limit):
		return nil, errors.New("no answer within " + limit.String())
	}
}

func (p *port) Answer(name string, fn func(ask msg.Message) ([]msg.Message, error)) (func(), error) {
	n, subject, err := p.role(name, msg.KindRequest, true)
	if err != nil {
		return nil, err
	}
	b := p.b
	b.mu.Lock()
	_, twice := b.answering[name]
	if !twice {
		b.answering[name] = nil
	}
	b.mu.Unlock()
	if twice {
		return nil, refused(errid.HubResponderTwice, p.instance+" answers "+name+" twice", "one responder per request",
			"stop the first responder before a second one answers")
	}
	var one sync.Mutex // the asks of this process come one after the other, as those of the hub do
	answer := func(outside bool) func([]byte) []byte {
		return func(data []byte) []byte {
			if !b.begin(outside) {
				return leavesReply()
			}
			defer b.end()
			if !outside && !n.Each {
				one.Lock()
				defer one.Unlock()
			}
			return p.respond(name, n, fn, data)
		}
	}
	forget := func() { b.mu.Lock(); delete(b.answering, name); b.mu.Unlock() }
	e := Endpoint{Service: p.instance, Name: name, Subject: subject, Each: n.Each, Stats: func() any { return b.servedOf(name) }}
	stop, err := b.conn.Answer(e, answer(true))
	if err != nil {
		forget()
		if errors.Is(err, errNoServer) {
			return nil, refused(errid.HubNameClient, "the hub does not let this connection answer "+name,
				"the hub answers for the modules that it runs; a command only asks",
				"answer "+name+" in a part of the module "+p.instance)
		}
		return nil, p.lost(err)
	}
	b.mu.Lock()
	b.answering[name] = answer(false)
	b.mu.Unlock()
	return func() { forget(); stop() }, nil
}

// respond reads an ask strictly, runs fn and gives the reply (#Reply): the answer, or the refusal.
func (p *port) respond(name string, n msg.Name, fn func(msg.Message) ([]msg.Message, error), data []byte) []byte {
	ask, _ := msg.New(n.Type)
	if err := msg.DecodeInto(data, ask); err != nil {
		return refusedReply(asRefusal(err, name, p.instance))
	}
	if err := p.b.checker.Check(data); err != nil {
		return refusedReply(asRefusal(err, name, p.instance))
	}
	var out []msg.Message
	var err error
	begin := p.b.clock.Now()
	defer func() { p.b.count(p.instance, name, p.b.clock.Now().Sub(begin), err != nil) }()
	if broke := p.b.tend(name, n, func() { out, err = fn(ask) }); broke != nil {
		err = broke
	}
	if err != nil {
		return refusedReply(asRefusal(err, name, p.instance))
	}
	body, err := p.list(name, n.Answers, out, true, true)
	if err != nil {
		return refusedReply(asRefusal(err, name, p.instance))
	}
	return append(append([]byte(`{"answer":`), body...), '}')
}

// lost is the refusal when the connection to the hub fails. A client then starts or joins the hub again (H9).
func (p *port) lost(err error) error {
	return refused(errid.HubConnection, "the connection to the hub failed: "+err.Error(), "the hub answers while se runs",
		"run the command again: se starts or joins the hub")
}

// defaultValue gives the value of a seed entry: the default raw of contracts.json, not provided (HUB1.2 R3).
func (b *Bus) defaultValue(name, typ string, raw json.RawMessage) (sio.Value, error) {
	v := sio.Value{Name: name}
	var shape map[string]json.RawMessage
	if err := json.Unmarshal(raw, &shape); err != nil || len(shape) == 0 {
		return v, nil // #Empty, or no default
	}
	if v.Unknown = unknown(raw); v.Unknown {
		return v, nil
	}
	if f, ok := shape["fixture"]; ok && len(shape) == 1 {
		_ = json.Unmarshal(f, &v.Fixture)
		if b.o.Fixtures != nil {
			ms, err := b.o.Fixtures(v.Fixture)
			if err != nil {
				return v, brokenDefault(name, fmt.Errorf("the fixture %s: %w", v.Fixture, err))
			}
			v.Messages = ms
		}
		return v, nil
	}
	m, _ := msg.New(typ)
	if err := msg.DecodeInto(raw, m); err != nil {
		return v, brokenDefault(name, err)
	}
	v.Messages = []msg.Message{m}
	return v, nil
}

// unknown says whether the default raw of a value is #Unknown.
func unknown(raw json.RawMessage) bool {
	var u map[string]bool
	return json.Unmarshal(raw, &u) == nil && len(u) == 1 && u["unknown"]
}

// brokenReply is the refusal of a reply on name that does not read.
func brokenReply(name string, err error) *msg.Refusal {
	return refused(errid.HubReplyBroken, "the reply on "+name+" is not a reply: "+err.Error(),
		`{"answer": …} or {"refused": …}`, "update se on both sides")
}

// brokenDefault is the refusal of a value of the contracts that does not read.
func brokenDefault(name string, err error) *msg.Refusal {
	return refused(errid.HubDefaultBroken, "the default of "+name+" does not read: "+err.Error(),
		"a default of "+msg.Contracts+" that its type takes", "update se")
}

// reply reads a reply (#Reply) on name whose answer has type typ: one message or a list.
func (b *Bus) reply(name, typ string, raw []byte) ([]msg.Message, error) {
	var r struct {
		Answer  json.RawMessage `json:"answer"`
		Refused *msg.Refusal    `json:"refused"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, brokenReply(name, err)
	}
	if r.Refused != nil {
		return nil, r.Refused
	}
	ms, err := b.decodeList(r.Answer, typ)
	if err != nil {
		return nil, causedBy("the answer on "+name+": ", err)
	}
	return ms, nil
}

// causedBy gives a refusal err with where in front of its cause; any other error as it is.
func causedBy(where string, err error) error {
	var x *msg.Refusal
	if errors.As(err, &x) {
		c := *x
		c.Cause = where + c.Cause
		return &c
	}
	return err
}

// decodeList reads one message or a JSON list of messages of type typ, strictly, and checks each with the
// contracts: it reads what another party sent.
func (b *Bus) decodeList(data []byte, typ string) ([]msg.Message, error) {
	return decode(data, typ, b.checker.Check)
}

// again gives the check of a value that was read from the bucket. Its writer checked it, so it is checked again only
// when a bus with other contracts opened the bucket too. Call it after the read: a writer opens the bucket first.
func (b *Bus) again() func([]byte) error {
	if seed, _, err := b.values.Get(seedKey); err == nil && string(seed) != b.seed {
		return b.checker.Check
	}
	return func([]byte) error { return nil }
}

// decode reads one message or a JSON list of messages of type typ, strictly, and gives each to check.
func decode(data []byte, typ string, check func([]byte) error) ([]msg.Message, error) {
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
		if err := check(p); err != nil {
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
	return refused(errid.HubResponderFailed, instance+" failed to answer "+name+": "+err.Error(),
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
	Clock sio.Clock // of the rest after a failed open

	mu   sync.Mutex
	open func() (*Bus, error)
	bus  *Bus
	no   error     // of the last open
	rest time.Time // until when no is the answer
}

// NewLazy gives a hub that calls open at the first Port call. A failed open is tried again after a rest (lostRest): a command asks
// for a port for each file, and an open can wait long for a hub.
func NewLazy(open func() (*Bus, error)) *Lazy { return &Lazy{open: open, Clock: clock.Real{}} }

func (l *Lazy) Port(instance string) (sio.HubPort, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.bus == nil {
		if l.no != nil && l.Clock.Now().Before(l.rest) {
			return nil, l.no
		}
		b, err := l.open()
		if l.no = err; err != nil {
			l.rest = l.Clock.Now().Add(lostRest)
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
const WorkspaceEnv = sio.HubWorkspaceEnv

// OpenSE gives the bus of an se process in the project whose top folder is top. With the hub off (Off), it gives a
// bus on the static router of o.Static and uses no machine (m may be nil). A program that se started joins with the
// inherited token and workspace (env); any other se process starts or joins the hub for the workspace of top. It
// loads the wiring first and refuses to start on a fault.
func OpenSE(m Machine, clock sio.Clock, env map[string]string, top string, c Contracts, o Options) (*Bus, error) {
	if !Off(env) && env[TokenEnv] == "" {
		return open(m, clock, Workspace(top), top, c, o)
	}
	ws := env[WorkspaceEnv]
	if ws == "" {
		ws = Workspace(top)
	}
	b, err := prepare(clock, ws, c, o)
	if bad := (badWorkspace{}); errors.As(err, &bad) {
		return nil, refused(errid.HubWorkspaceInvalid, "the workspace in "+WorkspaceEnv+" is not a workspace: "+bad.Error(),
			"se gives its programs the workspace name and its token", "start this program from se")
	}
	if err != nil {
		return nil, err
	}
	if Off(env) {
		r := o.Static
		if r == nil {
			r = NewStatic(clock)
		}
		b.off = true
		return b.connect(r.Conn())
	}
	conn, err := lastingOver(m, clock, func(until time.Time) (Conn, error) { return Join(m, clock, env, sooner(o.Until, until)) })
	if err != nil {
		return nil, err
	}
	conn.fill = b.fill
	b.token = env[TokenEnv]
	return b.connect(conn)
}
