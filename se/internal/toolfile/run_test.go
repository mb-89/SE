package toolfile

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"testing/synctest"
	"time"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/msg"
	"se/internal/testkit/hubkit"
)

// memDoor is the door of a project in memory; its processes answer as the sample does.
type memDoor struct {
	f      *files.Fake
	mods   fs.FS         // the folder of the installed modules
	slow   chan struct{} // greet slow waits for it
	came   chan struct{} // closes when greet slow runs
	mu     sync.Mutex
	starts []string // the session of each process
	ends   int
	skills []string
}

func (d *memDoor) Files() sio.Files { return d.f }

func (d *memDoor) Modules() fs.FS { return d.mods }

func (d *memDoor) Stamp(p string) string {
	b, err := d.f.Read(p)
	if err != nil {
		return ""
	}
	return hashOf(b)
}

func (d *memDoor) Skill(tool string) { d.mu.Lock(); d.skills = append(d.skills, tool); d.mu.Unlock() }

func (d *memDoor) Serve(_, session string) sio.Lines {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.starts = append(d.starts, session)
	return &memLines{d: d, session: session}
}

func (d *memDoor) counts() (starts, ends int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.starts), d.ends
}

type memLines struct {
	d       *memDoor
	session string
	turn    sync.Mutex
}

func (l *memLines) Ask(line []byte, _ time.Duration) ([]byte, error) {
	l.turn.Lock()
	defer l.turn.Unlock()
	var r struct {
		Cmd   string
		Args  []string
		Stdin *string
	}
	if err := json.Unmarshal(line, &r); err != nil {
		return nil, err
	}
	said := ""
	if r.Stdin != nil {
		if said = *r.Stdin; !slices.Contains(r.Args, "-") { // as se-flow answers
			return []byte(`{"id":1,"ok":false,"error":"the request has \"stdin\" but no argument \"-\" to take it; expected \"-\"; remedy: drop stdin"}`), nil
		}
	}
	switch {
	case r.Cmd == "greet" && len(r.Args) == 1 && r.Args[0] == "end":
		return nil, errors.New("it ended: exit status 3; it said: boom")
	case r.Cmd == "greet" && len(r.Args) == 1 && r.Args[0] == "late":
		return nil, &sio.Late{Limit: callLimit}
	case r.Cmd == "greet":
		if len(r.Args) == 1 && r.Args[0] == "slow" {
			close(l.d.came)
			<-l.d.slow
		}
		return json.Marshal(map[string]any{"id": 1, "ok": true, "text": "hello", "answer": map[string]any{"hello": strings.Join(r.Args, " "), "session": l.session, "said": said}})
	}
	return []byte(`{"id":1,"ok":false,"error":"sample: fail refuses; expected another command; remedy: greet"}`), nil
}

func (l *memLines) End()  { l.d.mu.Lock(); l.d.ends++; l.d.mu.Unlock() }
func (l *memLines) Kill() { l.End() }

func started(t *testing.T, texts map[string]string) (*hubkit.Hub, *memDoor) {
	t.Helper()
	h, d := hubkit.New(t, ModuleName), &memDoor{f: tree(t, texts), slow: make(chan struct{}), came: make(chan struct{})}
	t.Cleanup(Start(h.Hub(), d, nil))
	return h, d
}

// call asks tool/run as an agent of the session.
func call(h *hubkit.Hub, session, tool, command string, args ...string) (string, error) {
	words, stdin := make([]any, len(args)), ""
	for i, a := range args {
		if words[i] = a; a == "-" {
			stdin = "a text"
		}
	}
	ms, err := h.AskAs("agent", RunName, &msg.Request{Kind: RunName, Actor: "agent", Session: session,
		Args: map[string]any{"tool": tool, "command": command, "args": words, "stdin": stdin}})
	if err != nil {
		return "", err
	}
	return ms[0].(*msg.Answer).Text, nil
}

func refusal(t *testing.T, err error, id errid.ID, want ...string) {
	t.Helper()
	var r *msg.Refusal
	if !errors.As(err, &r) || r.ID != id {
		t.Fatalf("%v; want the refusal %s", err, id)
	}
	for _, w := range want {
		if !strings.Contains(r.Error(), w) {
			t.Errorf("the refusal %q does not name %q", r.Error(), w)
		}
	}
}

// T1 (F66.a): a request on the hub reaches the command of the tool file, in the process of its session.
// serves: F66.a
func TestAHubRequestReachesTheTool(t *testing.T) {
	h, d := started(t, map[string]string{"greeter": sample(t)})
	for range 2 {
		if got, err := call(h, "s-1", "greeter", "greet", "bob"); err != nil || got != `{"hello":"bob","said":"","session":"s-1"}` {
			t.Fatalf("%q %v", got, err)
		}
	}
	if got, err := call(h, "s-1", "greeter", "greet", "-"); err != nil || !strings.Contains(got, `"said":"a text"`) {
		t.Fatalf("a text on the input: %q %v", got, err)
	}
	_, err := call(h, "s-1", "greeter", "fail")
	refusal(t, err, errid.ToolfileSaid, "sample: fail refuses", "another command", "greet")
	slow := make(chan error, 1)
	go func() { _, err := call(h, "s-1", "greeter", "greet", "slow"); slow <- err }()
	<-d.came // so the other session does not come first
	beside := make(chan error, 1)
	go func() {
		got, err := call(h, "s-2", "greeter", "greet", "eve")
		if err == nil && !strings.Contains(got, `"session":"s-2"`) {
			err = errors.New(got)
		}
		beside <- err
	}()
	select {
	case err := <-beside:
		if err != nil {
			t.Errorf("another session beside a slow command: %v", err)
		}
	case err := <-slow:
		t.Fatalf("the slow command came back: %v", err)
	case <-time.After(20 * time.Second):
		t.Error("another session waits behind a slow command")
	}
	close(d.slow)
	if err := <-slow; err != nil {
		t.Error(err)
	}
	if starts, _ := d.counts(); starts != 2 {
		t.Errorf("%d processes; want one for each of the two sessions", starts)
	}
	_, err = call(h, "s-1", "greeter", "greet", "end")
	refusal(t, err, errid.ToolfileAnswer, "exit status 3", "boom")
	_, err = call(h, "s-1", "greeter", "greet", "late")
	refusal(t, err, errid.ToolfileLate, "9m50s")
	_, err = call(h, "s-1", "nobody", "greet")
	refusal(t, err, errid.ToolfileNone, "this project has no tool nobody")
	_, err = call(h, "s-1", "greeter", "nothing")
	refusal(t, err, errid.ToolfileCommand)
	_, err = call(h, "s-1", "greeter", "sign")
	refusal(t, err, errid.ToolfileWho, "only the person runs se tool greeter sign")
	_, err = call(h, "s-1", "greeter", "serve")
	refusal(t, err, errid.ToolfileWho, "is for programs")
}

// T3 (F66.d): a file that changes between two calls is refused, and the old process ends once the new file is pinned.
func TestAFileThatChangesIsRefusedAtTheNextCall(t *testing.T) {
	text := sample(t)
	h, d := started(t, map[string]string{"greeter": text, "other": text})
	if _, err := call(h, "s-1", "greeter", "greet", "a"); err != nil {
		t.Fatal(err)
	}
	next := strings.Replace(text, "A sample", "The next sample", 1)
	_ = d.f.Seed("tools/greeter.html", []byte(next))
	_, err := call(h, "s-1", "greeter", "greet", "a")
	refusal(t, err, errid.ToolfileHash, hashOf([]byte(text)), hashOf([]byte(next)))
	if _, err := call(h, "s-1", "other", "greet", "a"); err != nil {
		t.Errorf("the other tool: %v", err)
	}
	v := h.Read(findingsName)
	if len(v.Messages) != 1 || v.Messages[0].(*msg.Finding).Severity != "warning" || v.Messages[0].(*msg.Finding).Path != "tools/greeter.html" {
		t.Errorf("the findings: %+v; want one warning for the file", v.Messages)
	}
	_ = d.f.Seed("se.yaml", []byte("components:\n"+entry("greeter", next)))
	if _, err := call(h, "s-1", "greeter", "greet", "a"); err != nil {
		t.Errorf("the new file: %v", err)
	}
	if v := h.Read(findingsName); len(v.Messages) != 0 {
		t.Errorf("the finding stays: %+v", v.Messages)
	}
	for end := time.Now().Add(5 * time.Second); ; time.Sleep(time.Millisecond) { // a hang guard only
		if starts, ends := d.counts(); starts == 3 && ends == 1 {
			break
		}
		if time.Now().After(end) {
			t.Fatal("the process of the old file did not end")
		}
	}
}

// elements gives the modules in registry/manifests.
func elements(h *hubkit.Hub) map[string]bool {
	out := map[string]bool{}
	for _, m := range h.Read(manifestsName).Messages {
		out[m.(*msg.Item).Fields["element"].(string)] = true
	}
	return out
}

// An installed module that se.yaml names stands in registry/manifests beside the tool files, and leaves with its line.
func TestAnInstalledModuleIsRegisteredToo(t *testing.T) {
	h := hubkit.New(t, ModuleName)
	d := &memDoor{f: tree(t, nil), mods: fstest.MapFS{"ant/module.yaml": &fstest.MapFile{Data: []byte(
		"template: manifest/1\nelement: ant\nshort: ant\ncommands:\n  - {name: ant, purpose: a test, places: {shell: runs}, request: ant/run}\n")}}}
	named := []byte("project:\n  name: p\ncomponents:\n  ant: {}\n")
	if err := d.f.Seed("se.yaml", named); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(Start(h.Hub(), d, nil))
	if got := elements(h); !got["ant"] || !got["help"] {
		t.Errorf("the manifests are of %v; want the module beside those of SE", got)
	}
	_ = d.f.Seed("se.yaml", []byte("project:\n  name: p\n"))
	_, _ = call(h, "s-1", "nobody", "greet") // it looks at the project again
	if got := elements(h); got["ant"] || !got["help"] {
		t.Errorf("without its line the manifests are of %v; want those of SE", got)
	}
}

// T4 (F66.c): the tool stands in registry/manifests when the hub opened the workspace, before any request.
// serves: F66.b, F66.c
func TestRegisteredWhenTheHubStarts(t *testing.T) {
	h, d := started(t, map[string]string{"greeter": sample(t)})
	elements := elements(h)
	if !elements["greeter"] || !elements["help"] {
		t.Errorf("the manifests are of %v; want the tool beside the modules of SE", elements)
	}
	if len(d.skills) != 1 || d.skills[0] != "greeter" {
		t.Errorf("the session commands: %v", d.skills)
	}
	h, _ = started(t, nil)
	if h.Read(manifestsName).Provided {
		t.Error("a project with no tool file writes the manifests")
	}
}

// The door of the shell: the person runs each command, an agent only its own, and a refused file says why.
func TestShell(t *testing.T) {
	text := sample(t)
	f := tree(t, map[string]string{"greeter": text, "broken": text})
	_ = f.Seed("tools/broken.html", []byte("x"))
	ran := ""
	s := Shell{Loaded: Load(f, nil), Programs: script{run: func(file string, args []string) (int, error) {
		ran = file + " " + strings.Join(args, " ")
		return 7, nil
	}}}
	other := func(string, []string, io.Reader, io.Writer, io.Writer) (int, error) { return 9, nil }
	if code, err := s.Or(other)("greeter", []string{"sign", "x"}, nil, nil, nil); code != 7 || err != nil || ran != "tools/greeter.html sign x" {
		t.Errorf("a person: %d %v %q", code, err, ran)
	}
	if code, err := s.Or(other)("other", nil, nil, nil, nil); code != 9 || err != nil {
		t.Errorf("a tool of SE's own: %d %v", code, err)
	}
	_, err := s.Or(other)("broken", nil, nil, nil, nil)
	refusal(t, err, errid.ToolfileHash)
	s.Agent = func() bool { return true }
	_, err = s.Or(other)("greeter", []string{"sign"}, nil, nil, nil)
	refusal(t, err, errid.ToolfileWho)
	if code, err := s.Or(other)("greeter", []string{"greet"}, nil, nil, nil); code != 7 || err != nil {
		t.Errorf("an agent's own command: %d %v", code, err)
	}
	s.Programs = script{run: func(string, []string) (int, error) { return 0, sio.ErrNotInstalled }}
	_, err = s.Or(other)("greeter", []string{"greet"}, nil, nil, nil)
	refusal(t, err, errid.ToolfileNode, "install Node.js")
}

// script is a programs door that runs tool files only.
type script struct {
	sio.Programs
	run func(file string, args []string) (int, error)
}

func (s script) Script(file string, args []string, _ io.Reader, _, _ io.Writer) (int, error) {
	return s.run(file, args)
}

// The flow tool of this repository keeps the rules, with SE_REAL=1.
func TestRealFlowFileIsAToolFile(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	b, err := os.ReadFile("../../../.flow/flow.html")
	if err != nil {
		t.Fatal(err)
	}
	m, broken := manifestOf(b)
	if broken != "" || len(m.Commands) < 10 {
		t.Errorf("%s, %d commands", broken, len(m.Commands))
	}
}

// readsOnce counts how often the module reads se.yaml through its door.
type readsOnce struct {
	*memDoor
	reads int
}

type countedFiles struct {
	sio.Files
	d *readsOnce
}

func (d *readsOnce) Files() sio.Files { return countedFiles{d.f, d} }

func (f countedFiles) Read(p string) ([]byte, error) {
	if p == projectFile {
		f.d.reads++
	}
	return f.Files.Read(p)
}

// What the hub hears of a project is of one state of its se.yaml: one look reads the file once.
func TestTheProjectFileIsReadOnce(t *testing.T) {
	h := hubkit.New(t, ModuleName)
	d := &readsOnce{memDoor: &memDoor{f: tree(t, map[string]string{"greeter": sample(t)})}}
	t.Cleanup(Start(h.Hub(), d, nil))
	if d.reads != 1 || !elements(h)["greeter"] {
		t.Errorf("%d reads of se.yaml, and the tools of %v; want one read and the tool greeter", d.reads, elements(h))
	}
}

// bubble is the clock of a synctest bubble: the time there is fake.
var bubble clock.Real

// timed is a process that takes some time for each line, and ends one that goes over its limit.
type timed struct {
	sio.Lines
	turn   chan struct{} // holds a word while it works
	limits []time.Duration
}

func (l *timed) Ask(line []byte, limit time.Duration) ([]byte, error) {
	begin := bubble.Now()
	l.turn <- struct{}{}
	defer func() { <-l.turn }()
	l.limits = append(l.limits, limit-bubble.Now().Sub(begin))
	d, _ := time.ParseDuration(string(line))
	time.Sleep(d)
	return line, nil
}

// A command that has to wait for its turn does not lose the time of its own to the one that runs: after a few seconds behind the
// same command it hears which one that is, and did nothing. While the commands before it come and go, it waits.
func TestACommandWaitsForItsTurn(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := &timed{turn: make(chan struct{}, 1)}
		p := &proc{Lines: l}
		done := make(chan time.Duration, 1)
		begin := bubble.Now()
		go func() { _, _ = p.ask("round", []byte("9m")); done <- bubble.Now().Sub(begin) }()
		synctest.Wait()
		_, err := p.ask("look", []byte("1s"))
		var busy *busy
		if !errors.As(err, &busy) || busy.with != "round" || bubble.Now().Sub(begin) != turnWait {
			t.Errorf("behind a long command: %v after %s; want busy with round after %s", err, bubble.Now().Sub(begin), turnWait)
		}
		if d := <-done; d != 9*time.Minute {
			t.Errorf("the long command ended after %s", d)
		}
		var wg sync.WaitGroup
		for range 5 {
			wg.Go(func() {
				if _, err := p.ask("look", []byte("4s")); err != nil {
					t.Errorf("behind short commands: %v", err)
				}
			})
		}
		wg.Wait()
		for _, d := range l.limits {
			if d != callLimit {
				t.Errorf("a command had %s of its own; want %s", d, callLimit)
			}
		}
	})
}

// A command of a tool that is at work is refused with the name of the other one, and the other one gets its answer.
func TestABusyToolSaysWithWhat(t *testing.T) {
	x := &project{}
	refusal(t, x.failed(&Tool{Entry: Entry{Name: "flow"}}, "look", &busy{"round"}), errid.ToolfileBusy, "flow look did not run", "flow round")
}
