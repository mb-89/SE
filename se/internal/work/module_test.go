package work

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/shipped"
	"se/internal/vc"
	"se/internal/work/state"
)

// bus is a rig on an in-memory hub: the vc element answers vc/read over the rig's Git, process writes
// steps/resolved, items writes items/changed, and the Work module runs on the port of work.
type bus struct {
	*rig
	b       *hub.Bus
	work    sio.HubPort
	shell   sio.HubPort
	m       *Module
	vcCalls int
	vcOps   []string // the op of each vc/read ask (VC1.5)
}

func newBus(t *testing.T, r *rig) *bus {
	t.Helper()
	c := newClock()
	contracts, err := hub.NewContracts(shipped.FS(), "/m")
	if err != nil {
		t.Fatal(err)
	}
	b, err := hub.Open(hub.NewFake(c), c, "test", contracts, hub.Options{Wait: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(b.Close)
	x := &bus{rig: r, b: b}
	x.work, x.shell = x.port("work"), x.port("shell")
	stop, err := x.port("vc").Answer("vc/read", func(ask msg.Message) ([]msg.Message, error) {
		x.vcCalls++
		if r, ok := ask.(*msg.Request); ok {
			op, _ := r.Args["op"].(string)
			x.vcOps = append(x.vcOps, op)
		}
		data, err := msg.Encode(ask)
		if err != nil {
			return nil, err
		}
		got, err := vc.Serve(r.g, data)
		if err != nil {
			return nil, err
		}
		return []msg.Message{got}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	x.m = &Module{Port: x.work, Files: r.tree}
	return x
}

func (x *bus) port(instance string) sio.HubPort {
	x.t.Helper()
	p, err := x.b.Port(instance)
	if err != nil {
		x.t.Fatal(err)
	}
	return p
}

// resolved writes steps/resolved from the rig's steps, as Process steps does.
func (x *bus) resolved() {
	x.t.Helper()
	var ms []msg.Message
	for _, s := range x.steps {
		ms = append(ms, &msg.Step{Type: "step", V: msg.Version("step"), ID: s.ID, Kind: "step",
			Guidance: []string{}, Tools: []string{}, Parameters: map[string]any{}, Templates: map[string]string{},
			Inputs: s.Inputs, Owns: s.Owns, DefHash: s.DefHash, Repeatable: s.Repeatable, RenamedFrom: s.RenamedFrom})
	}
	if err := x.port("process").Write("steps/resolved", ms...); err != nil {
		x.t.Fatal(err)
	}
}

// changed writes items/changed with the item at p, as the items watcher does.
func (x *bus) changed(p string) {
	x.t.Helper()
	it := &msg.Item{Type: "item", V: msg.Version("item"), Path: p, Template: "doc", Hash: "0a1b2c3d4e5f",
		Fields: map[string]any{}}
	if err := x.port("items").Write("items/changed", it); err != nil {
		x.t.Fatal(err)
	}
}

// start runs the module: its writer and its answer.
func (x *bus) start() {
	x.t.Helper()
	stop, err := x.m.Run()
	if err != nil {
		x.t.Fatal(err)
	}
	x.t.Cleanup(stop)
	stop, err = x.m.Serve()
	if err != nil {
		x.t.Fatal(err)
	}
	x.t.Cleanup(stop)
}

// ask asks next/get as the shell does for se next and gives the text.
func (x *bus) ask() string {
	x.t.Helper()
	ms, err := x.shell.Call("next/get", &msg.Request{Kind: "next/get", Args: map[string]any{}, Actor: "person",
		Proof: "typed command"})
	if err != nil {
		x.t.Fatalf("next/get: %v", err)
	}
	a, ok := ms[0].(*msg.Answer)
	if len(ms) != 1 || !ok {
		x.t.Fatalf("next/get gave %v", ms)
	}
	if err := kit.Check(x.t, a); err != nil {
		x.t.Errorf("the answer: %v", err)
	}
	return a.Text
}

// status gives the steps of work/state.
func (x *bus) status() map[string]any {
	x.t.Helper()
	v, err := x.shell.Read(state.Name)
	if err != nil || !v.Provided {
		x.t.Fatalf("work/state: %+v, %v", v, err)
	}
	s, _ := v.Messages[0].(*msg.State).Values["steps"].(map[string]any)
	return s
}

// N-T1 (F7.a): two calls give the same answer, and the ask reads no Git.
func TestTwoCallsGiveTheSameAnswer(t *testing.T) {
	r := newRig(t)
	r.all()
	_ = r.tree.Seed("3.2.md", []byte("# 3.2 changed\n"))
	x := newBus(t, r)
	x.resolved()
	x.start()
	calls := x.vcCalls
	first, second := x.ask(), x.ask()
	if first != second || !strings.HasPrefix(first, "next: 3.2: out of date") {
		t.Fatalf("first %q, second %q", first, second)
	}
	if x.vcCalls != calls {
		t.Fatalf("next/get called vc/read %d times", x.vcCalls-calls)
	}
}

// N-T6: next/get writes no value, no file and no commit.
func TestNextWritesNothing(t *testing.T) {
	r := newRig(t)
	r.all()
	x := newBus(t, r)
	x.resolved()
	x.start()
	before := x.revisions()
	snap, head := r.tree.Snapshot(), x.head()
	if got := x.ask(); got != "done: every step is green" {
		t.Fatalf("text %q", got)
	}
	if after := x.revisions(); !reflect.DeepEqual(before, after) {
		t.Fatalf("revisions %v, after the ask %v", before, after)
	}
	if !reflect.DeepEqual(snap, r.tree.Snapshot()) || head != x.head() {
		t.Fatal("the ask changed a file or a commit")
	}
}

// revisions gives the revision of every value the module may write.
func (x *bus) revisions() map[string]string {
	out := map[string]string{}
	for _, n := range []string{state.Name, "work/packages", "plan/schedule"} {
		v, _ := x.shell.Read(n)
		out[n] = strings.TrimSpace(strings.Join(encoded(v), "|"))
	}
	return out
}

func encoded(v sio.Value) []string {
	var out []string
	for _, m := range v.Messages {
		b, _ := msg.Encode(m)
		out = append(out, string(b))
	}
	return out
}

func (x *bus) head() string {
	log, _ := x.g.Log("HEAD")
	return log[0].ID
}

// N-T5: a write of items/changed makes the module write work/state again with the new states.
func TestTheWriterFollowsAChange(t *testing.T) {
	r := newRig(t)
	r.all()
	x := newBus(t, r)
	x.resolved()
	x.start()
	if got := x.status(); got["3.1"] != state.Green || got["3.3"] != state.Green {
		t.Fatalf("steps before the change: %v", got)
	}
	_ = r.tree.Seed("3.1.md", []byte("# 3.1 changed\n"))
	x.changed("3.1.md")
	if got := x.status(); got["3.1"] != state.OutOfDate || got["3.3"] == state.Green {
		t.Fatalf("steps after the change: %v", got)
	}
	if got := x.ask(); !strings.HasPrefix(got, "next: 3.1: out of date (changed: 3.1.md)") {
		t.Fatalf("text %q", got)
	}
}

// N-T5: a new commit is seen at the next minute of clock/minute, with no change of a file.
func TestTheWriterFollowsACommit(t *testing.T) {
	r := newRig(t)
	r.checkpoint("3.1", "# 3.1\n")
	r.checkpoint("3.2", "# 3.2\n")
	x := newBus(t, r)
	x.resolved()
	x.start()
	if got := x.status(); got["3.3"] != state.OutOfDate {
		t.Fatalf("steps before the commit: %v", got)
	}
	r.checkpoint("3.3", "# 3.3\n")
	minute := &msg.State{Type: "state", V: msg.Version("state"), Kind: "clock",
		Values: map[string]any{"minute": "2026-12-14T09:13Z"}}
	if err := x.port("clock").Write("clock/minute", minute); err != nil {
		t.Fatal(err)
	}
	if got := x.status(); got["3.3"] != state.Green {
		t.Fatalf("steps after the commit: %v", got)
	}
}

// N-T4: with no writer of steps/resolved the answer is broken and names it.
func TestUnknownStepsAreBroken(t *testing.T) {
	r := newRig(t)
	x := newBus(t, r)
	x.start()
	got := x.ask()
	if !strings.HasPrefix(got, "broken: ") || !strings.Contains(got, "steps/resolved") || strings.Contains(got, "next:") {
		t.Fatalf("text %q", got)
	}
}

// An ask with an arg is refused (assume: args {}).
func TestAnArgIsRefused(t *testing.T) {
	x := newBus(t, newRig(t))
	_, err := x.m.Ask(&msg.Request{Kind: "next/get", Args: map[string]any{"role": "worker"}, Actor: "agent"})
	var ref *msg.Refusal
	if err == nil || !asRefusal(err, &ref) || ref.Remedy == "" {
		t.Fatalf("got %v", err)
	}
}

func newClock() *clock.Fake { return clock.NewFake(time.Date(2026, 12, 14, 9, 12, 0, 0, time.UTC)) }

func asRefusal(err error, r **msg.Refusal) bool { return errors.As(err, r) }
