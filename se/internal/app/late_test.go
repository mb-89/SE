package app

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"se/internal/agent/bridgehead"
	"se/internal/api"
	"se/internal/checks/edits"
	"se/internal/checks/store"
	"se/internal/checks/takes"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/sentinel"
	sentinelpart "se/internal/sentinel/part"
	"se/internal/testsel"
)

// lateWorld gives a project whose first edit of b/b.go was answered before go was ready, by the agent with the id agent; says sends an event of
// a chat and gives the answer; ready lets go answer, and waits until the finding is there.
func lateWorld(t *testing.T, agent string) (x sio.IO, says func(chat, event string) string, ready func()) {
	t.Helper()
	const list = `{"ImportPath": "testing", "Dir": "/usr/lib/go/src/testing", "Standard": true}
{"ImportPath": "m/b", "Dir": "/r/b", "GoFiles": ["b.go"], "XTestGoFiles": ["b_test.go"]}
{"ImportPath": "m/b_test [m/b.test]", "Dir": "/r/b", "ForTest": "m/b", "Deps": ["m/b"]}
{"ImportPath": "m/b.test", "Dir": "/tmp/go-build", "Deps": ["m/b", "m/b_test [m/b.test]", "testing"]}
`
	x, _ = world(t, true)
	x.Hub = busOf(t, x)
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/r"})
	git := vcs.NewFake(tree)
	git.Init("main")
	x.Files, x.VCS = tree, git
	for p, s := range map[string]string{"se.yaml": "{}\n", "go.mod": "module m\n\ngo 1.24\n", "b/b.go": "package b\n", "a.md": "# A\n",
		"b/b_test.go": "package b_test\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) {}\n"} {
		_ = tree.Seed(p, []byte(s))
	}
	if _, err := git.CommitAll("the code", true); err != nil {
		t.Fatal(err)
	}
	port, err := x.Hub.Port(sentinel.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	e, err := sentinelpart.Sentinel(port, nil, edits.NewIn, takes.LineTakes, func(string) (sio.IO, func()) { return x, func() {} })
	if err != nil {
		t.Fatal(err)
	}
	stop, err := e.Serve()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	p, hang, hangs := programs.NewFake(), make(chan bool), make(chan bool, 99)
	x.Programs = p
	p.TeachProgram("go", func([]string, string) sio.Result {
		hangs <- true
		<-hang
		return sio.Result{Stdout: list}
	})
	d := new(Desk)
	b := bridgehead.Bridge{Late: d.Late, At: func(string) (bridgehead.Place, bool) {
		return bridgehead.Place{Hub: x.Hub, Files: x.Files, Work: func(ev sio.Event, _ map[string]string) sio.Answer { return d.Answer(x, ev) }}, true
	}}
	says = func(chat, event string) string {
		return string(b.Route("claude", []byte(`{"session_id":"`+chat+`","cwd":"/r",`+event+`}`), func(string) string { return "" }))
	}
	first := make(chan string, 1)
	go func() {
		first <- says("s-1", agent+`"hook_event_name":"PostToolUse","tool_name":"Edit","tool_input":{"file_path":"b/b.go"}`)
	}()
	<-hangs
	for answered := false; !answered; {
		select {
		case a := <-first:
			if answered = true; !strings.Contains(a, "not checked yet") || strings.Contains(a, "TestB") {
				t.Errorf("the edit hears %s; want that nobody looked yet", a)
			}
		case <-time.After(20 * time.Millisecond):
			x.Clock.(*clock.Fake).Advance(testsel.EditWait)
		}
	}
	return x, says, func() {
		t.Helper()
		close(hang)
		for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) { // hang safety
			d.late.mu.Lock()
			there := d.late.by["s-1"] != nil
			d.late.mu.Unlock()
			if there {
				return
			}
		}
		t.Fatal("what the look found never comes")
	}
}

const (
	shellCall  = `"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"ls"}`
	otherEdit  = `"hook_event_name":"PostToolUse","tool_name":"Edit","tool_input":{"file_path":"a.md"}`
	nextPrompt = `"hook_event_name":"UserPromptSubmit","prompt":"go on"`
	subagent   = `"agent_id":"sub-1",`
)

// The first edit of a Go file on a slow machine is answered before go is ready. The test that the edit affects reaches the
// agent with a later call of the same chat, whatever the call is, and only once; it is an open finding too. Before that,
// and in another chat, no call names it.
func TestTheLateFindingReachesTheAgentAtItsNextCall(t *testing.T) {
	for name, next := range map[string]string{"a shell call": shellCall, "another edit": otherEdit, "the next prompt": nextPrompt} {
		t.Run(name, func(t *testing.T) {
			x, says, ready := lateWorld(t, "")
			if a := says("s-1", next); strings.Contains(a, "b/b") {
				t.Errorf("before go answered, the call hears %s", a)
			}
			ready()
			if a := says("s-2", next); strings.Contains(a, "b/b") {
				t.Errorf("another chat hears %s", a)
			}
			a := says("s-1", next)
			var in struct {
				Spec struct {
					Text string `json:"additionalContext"`
				} `json:"hookSpecificOutput"`
			}
			if err := json.Unmarshal([]byte(a), &in); err != nil || !strings.Contains(in.Spec.Text, "checked now, after the change of b/b.go: 1 finding") ||
				!strings.Contains(in.Spec.Text, "TestB") {
				t.Errorf("the next call hears %s (%v); want the finding of TestB", a, err)
			}
			if again := says("s-1", next); strings.Contains(again, "b/b") {
				t.Errorf("the call after it hears it again: %s", again)
			}
			if !strings.Contains(findingsOf(x), "TestB") {
				t.Errorf("the open findings %s; want that of TestB", findingsOf(x))
			}
		})
	}
}

// Between the look and the next call the agent can have run the tests: then the call hears that nothing is open, and not what was.
func TestTheLateTextIsOfTheMomentWhenItIsTold(t *testing.T) {
	x, says, ready := lateWorld(t, "")
	ready()
	o, err := store.Open(x)
	if err != nil || len(o.Findings) == 0 {
		t.Fatalf("%+v, %v", o, err)
	}
	for _, f := range o.Findings {
		if err := store.Apply(x, []store.Finding{api.Closed(f.Rule, f.Path)}); err != nil {
			t.Fatal(err)
		}
	}
	if a := says("s-1", shellCall); !strings.Contains(a, "checked now, after the change of b/b.go: no finding") || strings.Contains(a, "TestB") {
		t.Errorf("after the test passed, the call hears %s", a)
	}
}

// The agent that made the edit hears of it, a subagent or the one of the session. What a subagent did not hear before it ended goes to the
// agent of the session with the next prompt.
func TestTheLateFindingGoesToTheAgentOfTheEdit(t *testing.T) {
	_, says, ready := lateWorld(t, subagent)
	ready()
	for who, call := range map[string]string{"the agent of the session": shellCall, "another subagent": `"agent_id":"sub-2",` + shellCall} {
		if a := says("s-1", call); strings.Contains(a, "TestB") {
			t.Errorf("%s hears what a subagent did: %s", who, a)
		}
	}
	if a := says("s-1", subagent+shellCall); !strings.Contains(a, "TestB") {
		t.Errorf("the subagent hears %s; want the finding of its edit", a)
	}
	_, says, ready = lateWorld(t, subagent)
	ready()
	if a := says("s-1", nextPrompt); !strings.Contains(a, "TestB") {
		t.Errorf("the subagent has ended, and the next prompt hears %s", a)
	}
}
