package app

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"se/internal/agent/bridgehead"
	"se/internal/checks"
	"se/internal/guard"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	processpart "se/internal/process/part"
	"se/internal/resolve"
	"se/internal/testsel"
)

// The first edit of a Go file on a slow machine is answered before go is ready. The test that the edit affects reaches the
// agent with a later call of the same chat, whatever the call is, and only once; it is an open finding too. Before that,
// and in another chat, no call names it.
func TestTheLateFindingReachesTheAgentAtItsNextCall(t *testing.T) {
	const list = `{"ImportPath": "testing", "Dir": "/usr/lib/go/src/testing", "Standard": true}
{"ImportPath": "m/b", "Dir": "/r/b", "GoFiles": ["b.go"], "XTestGoFiles": ["b_test.go"]}
{"ImportPath": "m/b_test [m/b.test]", "Dir": "/r/b", "ForTest": "m/b", "Deps": ["m/b"]}
{"ImportPath": "m/b.test", "Dir": "/tmp/go-build", "Deps": ["m/b", "m/b_test [m/b.test]", "testing"]}
`
	for name, next := range map[string]string{
		"a shell call":    `"hook_event_name":"PreToolUse","tool_name":"Bash","tool_input":{"command":"ls"}`,
		"another edit":    `"hook_event_name":"PostToolUse","tool_name":"Edit","tool_input":{"file_path":"a.md"}`,
		"the next prompt": `"hook_event_name":"UserPromptSubmit","prompt":"go on"`,
	} {
		t.Run(name, func(t *testing.T) {
			x, _ := world(t, true)
			x.Hub = busOf(t, x)
			tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/r"})
			git := vcs.NewFake(tree)
			git.Init("main")
			x.Files, x.VCS = tree, git
			port, err := x.Hub.Port(guard.Instance)
			if err != nil {
				t.Fatal(err)
			}
			e, err := processpart.Sentinel(port, nil, func(string) (sio.IO, func()) { return x, func() {} })
			if err != nil {
				t.Fatal(err)
			}
			stop, err := e.Serve()
			if err != nil {
				t.Fatal(err)
			}
			defer stop()
			for p, s := range map[string]string{"se.yaml": "{}\n", "go.mod": "module m\n\ngo 1.24\n", "b/b.go": "package b\n", "a.md": "# A\n",
				"b/b_test.go": "package b_test\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) {}\n"} {
				_ = tree.Seed(p, []byte(s))
			}
			if _, err := git.CommitAll("the code", true); err != nil {
				t.Fatal(err)
			}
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
			says := func(chat, event string) string {
				return string(b.Route("claude", []byte(`{"session_id":"`+chat+`","cwd":"/r",`+event+`}`), func(string) string { return "" }))
			}
			first := make(chan string, 1)
			go func() {
				first <- says("s-1", `"hook_event_name":"PostToolUse","tool_name":"Edit","tool_input":{"file_path":"b/b.go"}`)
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
			if a := says("s-1", next); strings.Contains(a, "b/b") {
				t.Errorf("before go answered, the call hears %s", a)
			}
			close(hang)
			for end := time.Now().Add(10 * time.Second); ; time.Sleep(5 * time.Millisecond) { // hang safety
				if d.late.mu.Lock(); d.late.by["s-1"] != nil || time.Now().After(end) {
					d.late.mu.Unlock()
					break
				}
				d.late.mu.Unlock()
			}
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
			if o, err := checks.Open(x); err != nil || !strings.Contains(findingsOf(x), "TestB") {
				t.Errorf("the open findings %+v, %v; want that of TestB", o, err)
			}
		})
	}
}
