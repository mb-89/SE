// Package hubkit is the hub of the contract tests ("The rules" of the page that tests/contracts writes). An element's own suite runs the
// element as one instance of the wiring on it. Each kit has a hub of its own: the real daemon with its real NATS server,
// in this process and with no port (hub.Local). The other elements are scripted: the kit gives the element its given
// values, answers each call the element makes from a script, in order, and fails the test on any other call. It answers
// log/append for every caller; a scripted log/append must happen. A value that no one gives reads as its default, marked
// not provided.
package hubkit

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"se/internal/errid"
	"se/internal/hub"
	"se/internal/io/clock"
	sio "se/internal/io/port"
	"se/internal/msg"
	"se/internal/msg/contract"
	"se/internal/msg/contract/examples"
	"se/internal/msg/kit"
	"se/internal/msg/wiring"
)

// T is what the kit needs of a test. A hub ends with its test.
type T interface {
	kit.T
	Cleanup(func())
	TempDir() string
}

// Machine gives a machine in this process with no hub, on clock c: a start on it runs the real daemon (HUB1.8).
func Machine(t T, c sio.Clock) *hub.Local {
	t.Helper()
	m := hub.NewLocal(c, t.TempDir())
	t.Cleanup(m.Close)
	return m
}

// Open gives the bus of a command in the workspace "test" of m, which starts the hub when none runs. The command only
// asks: Local.Own gives the bus of the parts, which answer.
func Open(t T, m *hub.Local, c sio.Clock) (*hub.Bus, error) {
	return hub.Open(m, c, "test", Contracts(t), hub.Options{})
}

// logAppend is the call the kit answers for every caller ("The rules").
const logAppend = "log/append"

// Call is one scripted call: the name, the ask it must match (nil: any ask), and the reply (#Reply). It has the
// form of an example's `calls` in contracts.cue.
type Call struct {
	Name  string          `json:"name"`
	Ask   json.RawMessage `json:"ask,omitempty"`
	Reply json.RawMessage `json:"reply"`
}

// Hub is the hub of the instance under test.
type Hub struct {
	t        T
	machine  *hub.Local // nil: the hub is off
	instance string
	clock    *clock.Fake
	bus      *hub.Bus
	port     sio.HubPort
	off      bool // the hub is off: the bus runs on a static router
	checker  *contract.Checker

	mu     sync.Mutex
	script []Call // the scripted calls, in order; log/append among them in any place
	used   []bool
	made   []Call
}

// New gives a hub for instance, a module of the wiring. Its clock stands at a fixed time.
func New(t T, instance string) *Hub {
	t.Helper()
	c := clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC))
	o := hub.Options{
		Fixtures: func(p string) ([]msg.Message, error) {
			if p != Manifests && !slices.Contains(kit.Fixtures(), p) {
				t.Errorf("hubkit: the default fixture %s is not recorded in the kit; the package that owns the "+
					"value records it (the rules of the contracts, test data)", p)
				return nil, nil
			}
			return Load(t, p), nil
		},
		Wait: 10 * time.Second, // a loaded machine answers late
	}
	// With SE_HUB_OFF=1 every element suite runs on the static router of HUB1.3: hub on and hub off pass the same
	// suites, and no suite is copied.
	off := hub.Off(map[string]string{hub.OffEnv: os.Getenv(hub.OffEnv)})
	contracts := Contracts(t)
	var m *hub.Local
	var b *hub.Bus
	var err error
	if off {
		b, err = hub.OpenStatic(hub.NewStatic(clock.Real{}), c, "test", contracts, o)
	} else {
		m = Machine(t, c)
		b, err = m.Own(c, "test", contracts, o)
	}
	if err != nil {
		t.Fatalf("hubkit: %v", err)
	}
	t.Cleanup(b.Close)
	h := &Hub{t: t, machine: m, instance: instance, clock: c, bus: b, off: off, checker: contracts.Checker}
	if h.port, err = b.Port(instance); err != nil {
		t.Fatalf("hubkit: %v", err)
	}
	w := b.Wiring()
	for _, name := range h.calls(w) {
		lead, _ := w.Lead(name)
		p, err := b.Port(lead.Instance)
		if err != nil {
			t.Fatalf("hubkit: %v", err)
		}
		if _, err := p.Answer(name, func(ask msg.Message) ([]msg.Message, error) { return h.answer(name, ask) }); err != nil {
			t.Fatalf("hubkit: the scripted responder of %s: %v", name, err)
		}
	}
	return h
}

// calls gives the names the instance calls whose responder is another instance.
func (h *Hub) calls(w *wiring.Wiring) []string {
	var out []string
	for name, n := range h.names() {
		lead, ok := w.Lead(name)
		if n.Kind != wiring.KindRequest || !ok || lead.Instance == h.instance {
			continue
		}
		if slices.ContainsFunc(w.Followers(name), func(r wiring.PortRef) bool { return r.Instance == h.instance }) {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

// names gives every standard name of the embedded contracts.
func (h *Hub) names() map[string]wiring.Name {
	n, _ := h.checker.Names()
	return n
}

// Port gives the port of the instance under test.
func (h *Hub) Port() sio.HubPort { return h.port }

// Forwarded gives the port of the instance under test as a part in the module host has it (MOD1.9.2): through the
// subjects of the module host to this hub.
func (h *Hub) Forwarded() sio.HubPort {
	h.t.Helper()
	m := h.machine
	if m == nil { // the bus is off, and the subjects of the module host still need a hub
		m = Machine(h.t, h.clock)
	}
	hb, stop, err := m.Forwarded("/work/test", hub.Kept(h.bus), h.instance)
	if err != nil {
		h.t.Fatalf("hubkit: %v", err)
	}
	h.t.Cleanup(stop)
	p, err := hb.Port(h.instance)
	if err != nil {
		h.t.Fatalf("hubkit: %v", err)
	}
	return p
}

// Hub gives a sio.Hub for the element's sio.IO: it opens the port of the instance under test only.
func (h *Hub) Hub() sio.Hub { return only{h} }

// Clock gives the fake clock of the stamps.
func (h *Hub) Clock() *clock.Fake { return h.clock }

// Given makes the messages of fixture the value of name, written by its writer.
func (h *Hub) Given(name, fixture string) {
	h.t.Helper()
	h.GivenMessages(name, Load(h.t, fixture)...)
}

// GivenMessages makes ms the value of name, written by its writer. It comes back once the watches of the instance have
// come back from it.
func (h *Hub) GivenMessages(name string, ms ...msg.Message) {
	h.t.Helper()
	lead, ok := h.bus.Wiring().Lead(name)
	if !ok {
		h.t.Fatalf("hubkit: %s has no writer in the wiring", name)
		return
	}
	p, err := h.bus.Port(lead.Instance)
	if err == nil {
		err = p.Write(name, ms...)
	}
	if err == nil {
		err = h.bus.Settle()
	}
	if err != nil {
		h.t.Fatalf("hubkit: the given value of %s: %v", name, err)
	}
}

// Script adds calls that the instance must make, in order. A scripted log/append may happen at any place.
func (h *Hub) Script(calls ...Call) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.script = append(h.script, calls...)
	h.used = append(h.used, make([]bool, len(calls))...)
}

// ScriptJSON adds the calls of an example of contracts.cue (a JSON list of {name, ask, reply}).
func (h *Hub) ScriptJSON(calls []byte) {
	h.t.Helper()
	var cs []Call
	if err := json.Unmarshal(calls, &cs); err != nil {
		h.t.Fatalf("hubkit: the scripted calls: %v", err)
		return
	}
	h.Script(cs...)
}

// Ask sends ask to the instance as a caller of name and gives the instance's answer.
func (h *Hub) Ask(name string, ask msg.Message) ([]msg.Message, error) {
	h.t.Helper()
	p := h.other(name)
	if p == nil {
		return nil, broken("no module of the wiring calls " + name)
	}
	return p.Call(name, ask)
}

// AskAs sends ask to the instance from the port of caller, a module of the wiring that calls name. The hub
// stamps the ask with caller, so a responder that checks `source` sees it.
func (h *Hub) AskAs(caller, name string, ask msg.Message) ([]msg.Message, error) {
	h.t.Helper()
	if caller == h.instance {
		return nil, broken(caller + " is the instance under test, not a caller")
	}
	p, err := h.bus.Port(caller)
	if err != nil {
		return nil, err
	}
	return p.Call(name, ask)
}

// Read reads name as one of its readers: the value the instance wrote, or the default.
func (h *Hub) Read(name string) sio.Value {
	h.t.Helper()
	p := h.other(name)
	if p == nil {
		h.t.Fatalf("hubkit: no reader of %s in the wiring", name)
		return sio.Value{}
	}
	v, err := p.Read(name)
	if err != nil {
		h.t.Errorf("hubkit: read %s: %v", name, err)
	}
	return v
}

// other gives the port of a reader or caller of name, another instance where there is one.
func (h *Hub) other(name string) sio.HubPort {
	fs := h.bus.Wiring().Readers(name) // a reader of the family reads each member (MOD1 D13)
	if len(fs) == 0 {
		return nil
	}
	pick := fs[0]
	if i := slices.IndexFunc(fs, func(r wiring.PortRef) bool { return r.Instance != h.instance }); i >= 0 {
		pick = fs[i]
	}
	p, err := h.bus.Port(pick.Instance)
	if err != nil {
		return nil
	}
	return p
}

// Made gives the calls the instance made, in order, with their asks.
func (h *Hub) Made() []Call {
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.Clone(h.made)
}

// Done fails the test for each scripted call that did not happen.
func (h *Hub) Done() {
	h.t.Helper()
	h.mu.Lock()
	defer h.mu.Unlock()
	for i, c := range h.script {
		if !h.used[i] {
			h.t.Errorf("hubkit: the scripted call %d, %s, did not happen", i+1, c.Name)
		}
	}
}

// answer is the scripted responder of name: the next scripted call must be this one.
func (h *Hub) answer(name string, ask msg.Message) ([]msg.Message, error) {
	sent, _ := json.Marshal(ask)
	h.mu.Lock()
	h.made = append(h.made, Call{Name: name, Ask: sent})
	i := h.next(name)
	var c Call
	if i >= 0 {
		h.used[i] = true
		c = h.script[i]
	}
	h.mu.Unlock()
	if i < 0 && name == logAppend {
		return []msg.Message{&msg.Answer{}}, nil
	}
	if i < 0 {
		h.t.Errorf("hubkit: %s called %s, which is not in the script at this place (next: %s)", h.instance, name,
			h.expected())
		return nil, msg.Refuse(errid.TestkitScript, "the call "+name+" is not in the script of this test",
			"the calls of the example, in order", "script the call, or fix the element")
	}
	if diff := differs(c.Ask, sent); diff != "" {
		h.t.Errorf("hubkit: %s called %s with an ask that differs from the script: %s", h.instance, name, diff)
	}
	return reply(name, c.Reply)
}

// next gives the index of the scripted call that a call of name takes, or -1: the first unused call in order,
// with each scripted log/append free to happen at any place.
func (h *Hub) next(name string) int {
	for i, c := range h.script {
		if h.used[i] {
			continue
		}
		if c.Name == logAppend {
			if name == logAppend {
				return i
			}
			continue
		}
		if c.Name == name {
			return i
		}
		if name != logAppend {
			return -1 // another call is due first
		}
	}
	return -1
}

// expected names the next scripted call that is due.
func (h *Hub) expected() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	for i, c := range h.script {
		if !h.used[i] && c.Name != logAppend {
			return c.Name
		}
	}
	return "none"
}

// broken is the refusal of a test that uses this hub wrong.
func broken(cause string) error {
	return msg.Refuse(errid.TestkitHub, cause, "a caller of the wiring, and a reply as #Reply defines it", "correct the test")
}

// reply gives the scripted reply (#Reply) as the answer or the refusal of a responder.
func reply(name string, raw json.RawMessage) ([]msg.Message, error) {
	var r struct {
		Answer  json.RawMessage `json:"answer"`
		Refused *msg.Refusal    `json:"refused"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, broken("the scripted reply of " + name + ": " + err.Error())
	}
	if r.Refused != nil {
		return nil, r.Refused
	}
	parts := []json.RawMessage{r.Answer}
	if t := strings.TrimSpace(string(r.Answer)); strings.HasPrefix(t, "[") {
		parts = nil
		if err := json.Unmarshal(r.Answer, &parts); err != nil {
			return nil, broken("the scripted reply of " + name + ": " + err.Error())
		}
	}
	out := make([]msg.Message, 0, len(parts))
	for _, p := range parts {
		m, err := msg.Decode(p)
		if err != nil {
			return nil, broken("the scripted reply of " + name + ": " + err.Error())
		}
		out = append(out, m)
	}
	return out, nil
}

// differs compares a scripted ask with the sent one: each field of the script must be in the sent ask with the
// same value; the stamp's `at` and `source` are not compared. It names the first field that differs.
func differs(script, sent json.RawMessage) string {
	if len(script) == 0 {
		return ""
	}
	var want, got map[string]any
	if err := json.Unmarshal(script, &want); err != nil {
		return "the scripted ask is not an object: " + err.Error()
	}
	_ = json.Unmarshal(sent, &got)
	keys := make([]string, 0, len(want))
	for k := range want {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		if k == "at" || k == "source" {
			continue
		}
		if !subset(want[k], got[k]) {
			return fmt.Sprintf("%s is %v, the script has %v", k, got[k], want[k])
		}
	}
	return ""
}

// subset says whether got holds want: each field of an object in want, with the same value; else equal.
func subset(want, got any) bool {
	w, ok := want.(map[string]any)
	if !ok {
		return reflect.DeepEqual(want, got)
	}
	g, ok := got.(map[string]any)
	if !ok {
		return false
	}
	for k, v := range w {
		if !subset(v, g[k]) {
			return false
		}
	}
	return true
}

// only is the sio.Hub of the instance under test: it opens no other instance's port.
type only struct{ h *Hub }

func (o only) Port(instance string) (sio.HubPort, error) {
	if instance != o.h.instance {
		return nil, msg.Refuse(errid.TestkitPort, "the element opens the port of "+instance+" in the test of "+o.h.instance,
			"an element opens only its own port", "open the port of "+o.h.instance)
	}
	return o.h.port, nil
}

func (o only) Close() {}

// Routing says how the kit routes: "hub" on the real daemon in this process, "static" with the hub off (HUB1.3).
func (h *Hub) Routing() string {
	if h.off {
		return "static"
	}
	return "hub"
}

// AskRaw sends data as it is to the instance as a caller of name, and gives the instance's answer or refusal. It is
// for the contract test "refuses a newer major version" (kit.Newer): no port encodes or checks the bytes.
func (h *Hub) AskRaw(name string, data []byte) ([]msg.Message, error) {
	h.t.Helper()
	raw, err := h.bus.Raw(name, data)
	if err != nil {
		return nil, err
	}
	return reply(name, raw)
}

// Contracts gives the contracts built into se, or fails t.
func Contracts(t kit.T) hub.Contracts {
	t.Helper()
	c, err := hub.Embedded()
	if err != nil {
		t.Fatalf("hubkit: %v", err)
	}
	return c
}

// ContractsJSON gives the concrete view of the contracts with their examples as JSON, as `cue export` writes it:
// for a test that reads the examples or the names of the contracts. It joins the catalog and every module's
// examples.cue (MOD1.4), read from the module root se/ of the test's working folder.
func ContractsJSON(t kit.T) []byte {
	t.Helper()
	c, err := examples.Full(os.DirFS(ModuleRoot(t)))
	if err == nil {
		var b []byte
		if b, err = c.Export(); err == nil {
			return b
		}
	}
	t.Fatalf("hubkit: %v", err)
	return nil
}

// ModuleRoot gives the folder of se/go.mod above the test's working folder.
func ModuleRoot(t kit.T) string {
	t.Helper()
	dir, err := os.Getwd()
	for err == nil {
		if _, e := os.Stat(filepath.Join(dir, "go.mod")); e == nil {
			return dir
		}
		up := filepath.Dir(dir)
		if up == dir {
			break
		}
		dir = up
	}
	t.Fatalf("hubkit: no go.mod above the working folder")
	return ""
}
