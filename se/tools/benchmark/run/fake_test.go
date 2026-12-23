package run

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/msg"
)

// The fakes of the element tests: a hub port that answers items/query and items/put in memory, a suite in
// a map file system, and scripted sessions with outcomes that move the fake clock.

// at is the fake time of the tests.
var at = time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)

// suite gives a suite of the tasks given as id and text.
func suite(tasks ...string) fstest.MapFS {
	fs := fstest.MapFS{}
	for i := 0; i+1 < len(tasks); i += 2 {
		fs[tasks[i]+".md"] = &fstest.MapFile{Data: []byte(tasks[i+1])}
	}
	return fs
}

// twoTasks is the recorded suite of the tests.
func twoTasks() fstest.MapFS {
	return suite("t1-fix-the-typo", "Fix the typo in README.md. Check: grep -q colour README.md fails.",
		"t2-add-a-flag", "Add the flag --dry to the tool. Check: go test ./... passes.")
}

// port is a test hub port of the instance benchmark. It keeps the items it is given in memory.
type port struct {
	sio.HubPort // an operation the fake does not have ends the test
	mu          sync.Mutex
	items       map[string]*msg.Item
	calls       []msg.Message // the asks, in order
	names       []string      // the names of the asks, in order
	release     sio.Value
	written     map[string][]msg.Message
}

func newPort() *port {
	return &port{items: map[string]*msg.Item{}, written: map[string][]msg.Message{},
		release: sio.Value{Name: ReleaseName, Messages: []msg.Message{&msg.State{Type: "state", V: 1,
			Kind: "release", Values: map[string]any{}}}}}
}

// waiting makes the release wait for the person.
func (p *port) waiting() {
	p.release = sio.Value{Name: ReleaseName, Provided: true, Messages: []msg.Message{&msg.State{
		Type: "state", V: 1, Kind: "release", Values: map[string]any{"phase": "waiting for the person"}}}}
}

func (p *port) Write(name string, ms ...msg.Message) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.written[name] = ms
	return nil
}

func (p *port) Read(name string, _ ...string) (sio.Value, error) {
	if name == ReleaseName {
		return p.release, nil
	}
	return sio.Value{}, fmt.Errorf("the fake port reads no %s", name)
}

func (p *port) Watch(string, func(sio.Value)) (func(), error) { return func() {}, nil }

func (p *port) Answer(string, func(msg.Message) ([]msg.Message, error)) (func(), error) {
	return func() {}, nil
}

func (p *port) Call(name string, ask msg.Message) ([]msg.Message, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls = append(p.calls, ask)
	p.names = append(p.names, name)
	r, _ := ask.(*msg.Request)
	switch name {
	case "items/query":
		var out []msg.Message
		for _, it := range p.items {
			out = append(out, it)
		}
		return out, nil
	case "items/put":
		path, _ := r.Args["path"].(string)
		f, _ := json.Marshal(r.Args["fields"])
		var fields map[string]any
		_ = json.Unmarshal(f, &fields)
		body, _ := r.Args["body"].(string)
		it := &msg.Item{Type: "item", V: 1, Path: path, Template: r.Args["template"].(string),
			Hash: "h", Fields: fields, Body: body}
		p.items[path] = it
		return []msg.Message{it}, nil
	case "log/append":
		return []msg.Message{&msg.Answer{}}, nil
	}
	return nil, fmt.Errorf("the fake port answers no %s", name)
}

// asks gives the asks of name, in order.
func (p *port) asks(name string) []*msg.Request {
	p.mu.Lock()
	defer p.mu.Unlock()
	var out []*msg.Request
	for i, n := range p.names {
		if n == name {
			out = append(out, p.calls[i].(*msg.Request))
		}
	}
	return out
}

// outcomes are scripted outcomes: per task and arm, passed, the tokens and the minutes the session takes. A task
// not scripted passes with 1000 tokens in one minute. change, when set, runs once after the first outcome.
type outcomes struct {
	clock  *clock.Fake
	script map[string]Outcome
	mins   map[string]int
	seen   []string // "<task>/<arm>/<session>"
	change func()

	starts  []string         // "<task>/<arm>" of each session that was asked for
	noStart func() error     // why no session starts; nil: each does
	faults  map[string]error // the harness fault at the outcome of <task>/<arm>
}

func (o *outcomes) start(t Task, arm string) (*msg.Session, error) {
	o.starts = append(o.starts, t.ID+"/"+arm)
	if o.noStart != nil {
		return nil, o.noStart()
	}
	return &msg.Session{Type: "session", V: 1, Event: "start", Session: fmt.Sprintf("b-%d", len(o.starts)), Role: "worker", Harness: "claude-code"}, nil
}

func (o *outcomes) Outcome(t Task, arm string, s *msg.Session) (Outcome, error) {
	o.seen = append(o.seen, t.ID+"/"+arm+"/"+s.Session)
	key := t.ID + "/" + arm
	m := 1
	if n, ok := o.mins[key]; ok {
		m = n
	}
	o.clock.Advance(time.Duration(m) * time.Minute)
	if o.change != nil {
		c := o.change
		o.change = nil
		c()
	}
	if err := o.faults[key]; err != nil {
		return Outcome{Passed: true, Tokens: 7}, err // what comes with a fault counts for nothing
	}
	if r, ok := o.script[key]; ok {
		return r, nil
	}
	return Outcome{Passed: true, Tokens: 1000}, nil
}

// bench gives a benchmark of model on the fake port with the two-task suite.
func bench(p *port, model string) (*Benchmark, *outcomes, fstest.MapFS) {
	c := clock.NewFake(at)
	o := &outcomes{clock: c, script: map[string]Outcome{}, mins: map[string]int{}}
	s := twoTasks()
	b := New(p, Options{Suite: s, Clock: c, Version: "0.4.0", Model: model, Start: o.start, Outcomes: o,
		Settings: map[string]any{"effort": "high"}})
	return b, o, s
}

// request gives a request of kind with args from the person.
func request(kind string, args map[string]any) *msg.Request {
	return &msg.Request{Type: "request", V: 1, Kind: kind, Args: args, Actor: "person",
		Proof: "typed command"}
}

// answer asks fn and gives its one answer.
func answer(t *testing.T, fn func(msg.Message) ([]msg.Message, error), ask msg.Message) *msg.Answer {
	t.Helper()
	ms, err := fn(ask)
	if err != nil {
		t.Fatalf("the ask %+v: %v", ask, err)
	}
	if len(ms) != 1 {
		t.Fatalf("the answer %+v; want one message", ms)
	}
	a, ok := ms[0].(*msg.Answer)
	if !ok {
		t.Fatalf("the answer is a %s", msg.NameOf(ms[0]))
	}
	return a
}

// only gives the one item of the port whose path holds part.
func only(t *testing.T, p *port, part string) *msg.Item {
	t.Helper()
	var out []*msg.Item
	for k, it := range p.items {
		if strings.Contains(k, part) {
			out = append(out, it)
		}
	}
	if len(out) != 1 {
		t.Fatalf("items with %q: %d; want 1", part, len(out))
	}
	return out[0]
}
