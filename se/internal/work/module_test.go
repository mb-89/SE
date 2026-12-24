package work

import (
	"errors"
	"fmt"
	"reflect"
	"se/internal/msg/kit"
	"se/internal/tally"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/msg"
	"se/internal/testkit/hubkit"
	"se/internal/vc"
	"se/internal/work/state"
)

// bus is a rig on a hub in this process: the vc element answers vc/read over the rig's Git, process writes
// steps/resolved, items writes items/changed, and the Work module runs on the port of work.
type bus struct {
	*rig
	b       *hub.Bus
	work    sio.HubPort
	shell   sio.HubPort
	m       *Module
	vcCalls int
	vcOps   []string // the op of each vc/read ask (VC1.5)
	vcRefs  []string // its ref
	fails   string   // the op of vc/read that fails
	holds   func()   // when set, called before each comparison of the tree
	commits bool     // the next comparison of the tree makes a checkpoint of 3.1 first
	n       int      // the writes of changed and minute: the hub tells no value that is as before
}

func newBus(t *testing.T, r *rig) *bus {
	t.Helper()
	c := newClock()
	contracts, err := hub.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	b, err := hubkit.Machine(t, c).Own(c, "test", contracts, hub.Options{Wait: time.Second})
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
			ref, _ := r.Args["ref"].(string)
			x.vcOps, x.vcRefs = append(x.vcOps, op), append(x.vcRefs, ref)
			if op == "changed" && x.holds != nil {
				x.holds()
			}
			if op == "changed" && x.commits {
				x.commits = false
				r := x.rig
				r.checkpoint("3.1", "# 3.1 again\n")
			}
			if op == x.fails {
				return nil, errors.New("exit status 128")
			}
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

// write writes the value name as instance and waits until the module has done what it does with it.
func (x *bus) write(instance, name string, ms ...msg.Message) {
	x.t.Helper()
	err := x.port(instance).Write(name, ms...)
	if err == nil {
		err = x.b.Settle()
	}
	if err != nil {
		x.t.Fatal(err)
	}
}

// resolved writes steps/resolved from the rig's steps, as Process steps does.
func (x *bus) resolved() {
	x.t.Helper()
	var ms []msg.Message
	for _, s := range x.steps {
		ms = append(ms, &msg.Step{Type: "step", V: msg.Version("step"), ID: s.ID, Kind: "step",
			Guidance: []string{}, Tools: []string{}, Parameters: map[string]any{}, Templates: map[string]string{},
			Inputs: s.Inputs, Owns: s.Owns, DefHash: s.DefHash, Repeatable: s.Repeatable, RenamedFrom: s.RenamedFrom})
		if s.Gate {
			st := ms[len(ms)-1].(*msg.Step)
			st.Kind, st.State = "gate", state.GateNotReady
		}
	}
	x.write("process", "steps/resolved", ms...)
}

// changed writes items/changed with the item at p, as the items watcher does.
func (x *bus) changed(p string) {
	x.t.Helper()
	x.n++
	it := &msg.Item{Type: "item", V: msg.Version("item"), Path: p, Template: "doc", Hash: fmt.Sprintf("%012x", x.n),
		Fields: map[string]any{}}
	x.write("items", "items/changed", it)
}

// minute writes the next clock/minute.
func (x *bus) minute() {
	x.t.Helper()
	x.n++
	m := &msg.State{Type: "state", V: msg.Version("state"), Kind: "clock",
		Values: map[string]any{"minute": fmt.Sprintf("2026-12-14T09:%02dZ", x.n)}}
	x.write("clock", "clock/minute", m)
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

// ask asks next/get as the shell does for se next and gives the text without its last line, the need (F7.e).
func (x *bus) ask() string {
	x.t.Helper()
	text := x.asked().Text
	body, need, ok := cutNeed(text)
	if !ok || strings.Contains(need, "\n") {
		x.t.Errorf("the answer does not end with the need: %q", text)
	}
	return body
}

// cutNeed parts an answer before its line of the need.
func cutNeed(text string) (body, need string, ok bool) {
	i := strings.LastIndex(text, "\nneed: ")
	if i < 0 {
		return text, "", false
	}
	return text[:i], text[i+1:], true
}

// asked asks next/get as the shell does for se next.
func (x *bus) asked() *msg.Answer {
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
	return a
}

// status gives the steps of work/state.
func (x *bus) status() map[string]any {
	x.t.Helper()
	v, err := x.shell.Read(tally.Name)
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
	for _, n := range []string{tally.Name, "work/packages", "plan/schedule"} {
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

// A write of items/changed that names no file of a step asks version control nothing. The log is read once for each head
// commit. A minute in which nothing changed asks for the head, and works out nothing.
func TestOnlyAFileOfAStepDerivesAgain(t *testing.T) {
	r := newRig(t)
	r.all()
	x := newBus(t, r)
	x.resolved()
	x.start()
	x.vcOps = nil
	x.changed("README.md")
	if len(x.vcOps) != 0 {
		t.Errorf("a file of no step asked %v; want nothing", x.vcOps)
	}
	_ = r.tree.Seed("3.1.md", []byte("# 3.1 changed\n"))
	x.changed("3.1.md")
	if want := []string{"head", "changed"}; !slices.Equal(x.vcOps, want) {
		t.Errorf("a file of a step asked %v; want %v: one comparison for the three checkpoints", x.vcOps, want)
	}
	x.vcOps = nil
	x.minute()
	x.minute()
	if want := []string{"head", "head"}; !slices.Equal(x.vcOps, want) {
		t.Errorf("two quiet minutes asked %v; want %v", x.vcOps, want)
	}
}

// A new commit costs what is new: the log after the last head, whatever the length of the history. A head that does not
// go on from the last one costs the whole log.
func TestANewHeadReadsTheCommitsAfterTheLast(t *testing.T) {
	r := newRig(t)
	r.all()
	x := newBus(t, r)
	x.resolved()
	x.start()
	old := x.head()
	next := func(want ...string) {
		t.Helper()
		x.vcOps, x.vcRefs = nil, nil
		x.minute()
		var logs []string
		for i, op := range x.vcOps {
			if op == "log" {
				t.Error("the log was read with its files")
			}
			if op == "trailed" {
				logs = append(logs, x.vcRefs[i])
			}
		}
		if !slices.Equal(logs, want) {
			t.Errorf("read the log of %v; want %v", logs, want)
		}
	}
	next()
	r.checkpoint("3.1", "# 3.1 again\n")
	now := x.head()
	next(old + ".." + now)
	if got := x.ask(); got != "next: 3.2: out of date (its inputs or its definition changed)\nthen: 3.3 wait until 3.2 is green" {
		t.Errorf("after a commit: %q", got)
	}
	if err := x.g.Checkout(old); err != nil {
		t.Fatal(err)
	}
	next(now+".."+old, old)
	if got := x.ask(); got != "done: every step is green" {
		t.Errorf("at the older commit: %q", got)
	}
}

// What the module keeps never tells: after each kind of change of the history its states are those of a new read.
func TestTheKeptHistoryTellsAsTheWhole(t *testing.T) {
	r := newRig(t)
	r.steps[1].Owns = append(r.steps[1].Owns, "more/")
	x := newBus(t, r)
	x.resolved()
	x.start()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	commit := func(p, text string) {
		must(r.tree.Seed(p, []byte(text)))
		_, err := r.g.CommitAll("edit "+p, false)
		must(err)
	}
	start := x.head()
	branch, err := r.g.Branch()
	must(err)
	middle := ""
	for _, c := range []struct {
		name string
		do   func()
	}{
		{"checkpoints", r.all},
		{"an edit that is not committed", func() { must(r.tree.Seed("3.2.md", []byte("# edit\n"))) }},
		{"its commit", func() { commit("3.2.md", "# edit\n") }},
		{"an edit that takes the commit back", func() { must(r.tree.Seed("3.2.md", []byte("# 3.2\n"))) }},
		{"a new file in a folder of a step", func() { commit("more/a.txt", "a\n") }},
		{"a file that is gone", func() { must(r.tree.Remove("more/a.txt", "")) }},
		{"a commit of all", func() { commit("README.md", "# more\n") }},
		{"a new branch", func() { must(r.g.CheckoutNew("side")) }},
		{"a checkpoint there", func() {
			_, err := r.g.CommitEmpty("step 3.2", sio.Trailers{{Key: "SE-Step", Value: "3.2"}, {Key: "SE-Inputs", Value: "old"}})
			must(err)
		}},
		{"back", func() { must(r.g.Checkout(branch)) }},
		{"a commit beside it", func() { r.checkpoint("3.2", "# beside\n"); middle = x.head() }},
		{"a merge of an older checkpoint", func() { _, _, err := r.g.Merge("side", "merge", nil); must(err) }},
		{"the first commit", func() { must(r.g.Checkout(start)) }},
		{"and the branch again", func() { must(r.g.Checkout(branch)) }},
		{"another history with an older checkpoint", func() {
			r.g.Init("old")
			_, err := r.g.CommitEmpty("step 3.2", sio.Trailers{{Key: "SE-Step", Value: "3.2"}, {Key: "SE-Inputs", Value: "old"}})
			must(err)
			must(r.g.Checkout(branch))
			r.checkpoint("3.2", "# newer\n")
			x.minute()
			_, _, err = r.g.Merge("old", "merge", nil)
			must(err)
		}},
		{"a clone with the newest commit only", func() { r.g.SetCut(x.head()) }},
		{"a commit there", func() { commit("README.md", "# short\n") }},
		{"a fetch of some older commits", func() { r.g.SetCut(middle) }},
		{"a fetch of all", func() { r.g.SetCut("") }},
	} {
		c.do()
		x.minute()
		x.changed("3.2.md")
		want, err := state.Read(r.steps, r.g, r.tree)
		must(err)
		x.m.mu.Lock()
		got := x.m.last
		x.m.mu.Unlock()
		if got == nil || !reflect.DeepEqual(*got, want) {
			t.Errorf("%s: %+v; want %+v", c.name, got, want)
		}
	}
}

// The minute alone sees that a fetch brought the older commits of a shallow clone, with a new commit and without one.
func TestAMinuteSeesAFetchOfOlderCommits(t *testing.T) {
	r := newRig(t)
	r.all()
	x := newBus(t, r)
	x.resolved()
	x.start()
	green := func(when string, want bool) {
		t.Helper()
		x.minute()
		if got := x.status()["3.1"] == "green"; got != want {
			t.Errorf("%s: %v; want 3.1 green: %v", when, x.status(), want)
		}
	}
	commit := func() {
		t.Helper()
		if _, err := r.g.CommitEmpty("no step", nil); err != nil {
			t.Fatal(err)
		}
	}
	for _, more := range []func(){func() {}, commit} {
		commit()
		r.g.SetCut(x.head())
		green("the newest commit only", false)
		r.g.SetCut("")
		more()
		green("all commits", true)
	}
}

// With no checkpoint, the steps are compared with the first commit: a merge can bring one that is older.
func TestAMergeBringsAnOlderBeginning(t *testing.T) {
	r := newRig(t) // main, with no file of a step
	r.g.Init("late")
	_ = r.tree.Seed("3.1.md", []byte("# 3.1\n"))
	if _, err := r.g.CommitAll("late", false); err != nil {
		t.Fatal(err)
	}
	x := newBus(t, r)
	x.resolved()
	x.start()
	if _, _, err := r.g.Merge("main", "merge", nil); err != nil {
		t.Fatal(err)
	}
	x.minute()
	want, err := state.Read(r.steps, r.g, r.tree)
	if err != nil || len(want.Changed["3.1"]) == 0 || !reflect.DeepEqual(*x.m.last, want) {
		t.Errorf("%+v; want %+v with a change of 3.1, %v", *x.m.last, want, err)
	}
}

// What next/get reads of the history does not hide a commit that came while the states were derived.
func TestACommitDuringTheDerivation(t *testing.T) {
	r := newRig(t)
	r.all()
	x := newBus(t, r)
	_ = r.tree.Seed(HandoverPath, []byte("---\nformat: handover/1\nhead: "+x.head()+"\n---\n"))
	x.resolved()
	x.start()
	x.commits = true // a checkpoint of 3.1, after the module read the head
	x.changed("3.1.md")
	x.ask()
	x.minute()
	if want := (map[string]any{"3.1": "green", "3.2": "out of date", "3.3": "unknown"}); !reflect.DeepEqual(x.status(), want) {
		t.Errorf("work/state %v; want %v", x.status(), want)
	}
}

// A comparison that fails is not "nothing changed": no step is green, the answer names the fault, and the next minute
// derives the states again.
func TestAFailedComparisonIsNotDone(t *testing.T) {
	r := newRig(t)
	r.all()
	x := newBus(t, r)
	x.resolved()
	x.start()
	_ = r.tree.Seed("3.3.md", []byte("# 3.3 changed\n"))
	x.fails = "changed"
	x.changed("3.3.md")
	if got := x.ask(); !strings.HasPrefix(got, "broken: ") || len(x.status()) != 0 {
		t.Errorf("answer %q, steps %v; want the fault and no state", got, x.status())
	}
	x.fails = ""
	x.minute()
	if got := x.ask(); !strings.HasPrefix(got, "next: 3.3: out of date (changed: 3.3.md)") {
		t.Errorf("after the next minute: %q; want 3.3", got)
	}
}

// A process that does not load has no steps: the work is not done.
func TestNoStepsAreBroken(t *testing.T) {
	r := newRig(t)
	r.all()
	x := newBus(t, r)
	x.resolved()
	x.start()
	x.steps = nil
	x.resolved()
	if got := x.ask(); !strings.HasPrefix(got, "broken: the process of the project defines no step") || len(x.status()) != 0 {
		t.Errorf("answer %q, steps %v; want broken and no state", got, x.status())
	}
}

// The part of the module answers from the tree of the ask, also when no news of an edit came yet.
func TestAnAskReadsTheTree(t *testing.T) {
	r := newRig(t)
	r.all()
	x := newBus(t, r)
	x.resolved()
	t.Cleanup(Start("/work/proj", r.tree, partHub{x.b}))
	if got := x.ask(); got != "done: every step is green" {
		t.Fatalf("text %q", got)
	}
	_ = r.tree.Seed("3.2.md", []byte("# 3.2 changed\n"))
	if got := x.ask(); !strings.HasPrefix(got, "next: 3.2: out of date (changed: 3.2.md)") {
		t.Errorf("after an edit with no news: %q; want 3.2", got)
	}
}

// While the states are read from a long history, an ask answers from the last ones and says that they are read again, and a
// count is written at once. With no states yet the ask says so. Once the reading ends, the next ask has the new states,
// and asks that came during it began one reading more, not one each.
func TestAnAskDoesNotWaitForALongReading(t *testing.T) {
	for _, first := range []bool{true, false} {
		t.Run(fmt.Sprintf("the first reading %v", first), func(t *testing.T) {
			r := newRig(t)
			r.all()
			x := newBus(t, r)
			x.resolved()
			c := newClock()
			x.m.Clock, x.m.Behind = c, func() (string, error) { return "", nil }
			if !first {
				if err := x.m.Refresh(true); err != nil {
					t.Fatal(err)
				}
				_ = r.tree.Seed("3.2.md", []byte("# 3.2 changed\n"))
			}
			began, end := make(chan struct{}), make(chan struct{})
			goOn, begun := sync.OnceFunc(func() { close(end) }), sync.OnceFunc(func() { close(began) })
			t.Cleanup(goOn)
			x.holds = func() { begun(); <-end }
			x.vcOps = nil
			ask := func() string {
				t.Helper()
				got := make(chan string, 1)
				go func() {
					ms, err := x.m.Now(&msg.Request{Kind: NextName})
					if err != nil {
						got <- err.Error()
						return
					}
					got <- ms[0].(*msg.Answer).Text
				}()
				<-began
				for guard := time.Now().Add(5 * time.Second); ; time.Sleep(time.Millisecond) { // a hang guard only
					select {
					case s := <-got:
						return s
					default:
					}
					if time.Now().After(guard) {
						t.Fatal("the ask waits for the reading")
					}
					c.Advance(time.Second)
				}
			}
			for range 3 {
				got := ask()
				if want := "done: every step is green"; !strings.Contains(got, readsAgain) || strings.Contains(got, want) == first {
					t.Errorf("an ask during the reading: %q; want that it runs, and %q only from known states", got, want)
				}
				if first && !strings.Contains(got, notDerived) {
					t.Errorf("an ask with no states: %q; want %q", got, notDerived)
				}
			}
			counted := make(chan struct{})
			go func() { defer close(counted); _ = x.m.Refresh(false) }()
			select {
			case <-counted:
			case <-time.After(5 * time.Second): // a hang guard only
				t.Fatal("a count waits for the reading")
			}
			goOn()
			if err := x.m.Refresh(true); err != nil {
				t.Fatal(err)
			}
			reads := 0
			for _, op := range x.vcOps { // each reading asks once for the newest commit
				if op == "head" {
					reads++
				}
			}
			if reads < 1 || reads > 3 {
				t.Errorf("%d readings; want the one that ran, one for the asks during it, and at most one for the last", reads)
			}
			ms, err := x.m.Now(&msg.Request{Kind: NextName})
			if err != nil {
				t.Fatal(err)
			}
			want := "next: 3.2: out of date (changed: 3.2.md)"
			if first {
				want = "done: every step is green"
			}
			if got := ms[0].(*msg.Answer).Text; !strings.HasPrefix(got, want) || strings.Contains(got, readsAgain) {
				t.Errorf("after the reading: %q; want %q", got, want)
			}
		})
	}
}

// The counts of the findings say when they are not whole: after a check of some files, and after a check of the whole tree
// that left rules out.
func TestTheStatusSaysWhatItsFindingsLack(t *testing.T) {
	r := newRig(t)
	x := newBus(t, r)
	x.resolved()
	p, err := x.b.Port("sentinel")
	if err != nil {
		t.Fatal(err)
	}
	x.start()
	part := func() any {
		if err := x.b.Settle(); err != nil {
			t.Fatal(err)
		}
		v, err := x.shell.Read(tally.Name)
		if err != nil {
			t.Fatal(err)
		}
		return v.Messages[0].(*msg.State).Values["part"]
	}
	finding := func(rule, path string) *msg.Finding {
		return &msg.Finding{ID: rule + "@" + path, Rule: rule, Severity: "warning", Path: path, Cause: "c", Expectation: "e", Remedy: "r", Link: "se help " + rule}
	}
	if got := part(); got != nil {
		t.Errorf("nothing is known: %v; want no words beside the ?", got)
	}
	if err := p.Change("findings/sentinel", []string{"a.md"}, func([]msg.Message) ([]msg.Message, error) {
		return []msg.Message{finding("chk-030", "a.md")}, nil
	}); err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(part()); !strings.HasPrefix(got, "findings of a part of the files only") {
		t.Errorf("one file checked: %q", got)
	}
	for _, c := range []struct {
		want string
		left []msg.Message
	}{{"1 rule not checked", []msg.Message{finding("chk-033", "the whole tree")}},
		{"2 rules not checked", []msg.Message{finding("chk-033", "the whole tree"), finding("chk-036", "the whole tree")}},
		{"<nil>", nil}} {
		if err := p.Write("findings/sentinel", append(c.left, finding("chk-030", "a.md"))...); err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprint(part()); got != c.want {
			t.Errorf("%d rules left out: %q; want %q", len(c.left), got, c.want)
		}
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
	x.minute()
	if got := x.status(); got["3.3"] != state.Green {
		t.Fatalf("steps after the commit: %v", got)
	}
}

// merges is a se push of a test.
type merges struct {
	now   bool
	heard []string
}

func (m *merges) Heard(p string) { m.heard = append(m.heard, p) }
func (m *merges) Now() bool      { return m.now }

// While a se push has its merge checked out, no change and no minute derives the states. The end of the push does, at once.
func TestTheWriterWaitsForTheEndOfAPush(t *testing.T) {
	r := newRig(t)
	r.checkpoint("3.1", "# 3.1\n")
	r.checkpoint("3.2", "# 3.2\n")
	x := newBus(t, r)
	push := &merges{}
	x.m.Merges = push
	x.resolved()
	x.start()
	push.now, x.vcOps = true, nil
	r.checkpoint("3.3", "# 3.3\n")
	x.minute()
	x.changed("3.1.md")
	if got := x.status(); got["3.3"] != state.OutOfDate || len(x.vcOps) != 0 {
		t.Errorf("during the push: %v, and Git was asked %v; want the states from before it, and no ask", got, x.vcOps)
	}
	push.now = false
	x.changed("push.yaml") // a file of no step
	if got := x.status(); got["3.3"] != state.Green || !slices.Equal(push.heard, []string{"3.1.md", "push.yaml"}) {
		t.Errorf("after the push: %v; it heard of %v", got, push.heard)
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
