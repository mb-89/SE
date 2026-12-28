package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"se/internal/agent/bridgehead"
	"se/internal/checks"
	"se/internal/guard"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/settings"
	"se/internal/state"
	"se/internal/testkit/itemindex"
)

// The parts of a project that grow with its age. A hook runs on the agent's time, so what it reads must not grow
// with them.
const (
	history    = "commits of the history"
	transcript = "entries of the transcript"
	fileBytes  = "bytes of files" // the op log is a file that grows
)

// value names the messages of a value of the hub.
func value(name string) string { return "messages of " + name }

// sample is one hook event of the harness, with what its rows may read more of on a large project, and why. grows
// is a debt: the test fails when a named part no longer grows, so the entry goes with the read.
type sample struct {
	event string
	match string // what the harness holds against the row's matcher: the tool, the reason, the command
	in    map[string]any
	grows map[string]string
}

func samples() []sample {
	tool := func(event, name string, input map[string]any, grows map[string]string) sample {
		return sample{event, name, map[string]any{"tool_name": name, "tool_input": input}, grows}
	}
	start := func(source string, grows map[string]string) sample {
		return sample{"SessionStart", source, map[string]any{"source": source}, grows}
	}
	gone := "with no chat file the settings come back from the person's own commands"
	restate := "the restate rule picks the worst findings from the whole set"
	return []sample{
		tool("PreToolUse", "Bash", map[string]any{"command": "for i in 1 2; do ls; done"}, nil),
		tool("PreToolUse", "Bash", map[string]any{"command": "git push --force origin main"}, nil),
		tool("PreToolUse", "Write", map[string]any{"file_path": "docs/a.md", "content": "x"}, nil),
		tool("PreToolUse", "Write", map[string]any{"file_path": "se.yaml", "content": "x"}, nil),
		tool("PreToolUse", "Read", map[string]any{"file_path": "docs/a.md"}, nil),
		tool("PreToolUse", "CronCreate", map[string]any{"prompt": "/se:cfg set guard.tests off"}, nil),
		tool("PostToolUse", "Bash", map[string]any{"command": "python3 set.py se.yaml"}, nil),
		tool("PostToolUseFailure", "Bash", map[string]any{"command": "python3 set.py se.yaml"}, nil),
		tool("PostToolUse", "Write", map[string]any{"file_path": "docs/a.md", "content": "x"}, nil),
		start("startup", nil),
		start("resume", map[string]string{value(checks.FindingsName): restate,
			transcript: gone}),
		start("compact", map[string]string{value(checks.FindingsName): restate}),
		start("clear", nil),
		{"UserPromptExpansion", "se:cfg", map[string]any{"command_name": "se:cfg", "command_args": "get"}, nil},
		{"UserPromptSubmit", "", map[string]any{"prompt": "go on"}, nil},
		{"UserPromptSubmit", "", map[string]any{"prompt": "/se-config set learn.retro_every 7"}, map[string]string{transcript: gone}},
		{"PreCompact", "auto", map[string]any{"trigger": "auto"}, nil},
		{"Stop", "", map[string]any{"last_assistant_message": settings.Question("/p", quieter(), 47)}, nil},
		{"SessionEnd", "clear", map[string]any{"reason": "clear"}, nil},
		{"SessionEnd", "logout", map[string]any{"reason": "logout"}, nil},
	}
}

// Each hook row reads as much on an old project as on a new one, but for the debts its sample names. The two
// projects differ in the open findings, the history, the op log and the transcript. A row has work for a tool or a
// reason when it answers one of its samples or writes; a command row starts a process, so its matcher names no other.
func TestAHookRowReadsTheSameOnALargeProject(t *testing.T) {
	works := map[resolve.Hook]map[string]bool{}
	rows := resolve.BuiltinTable().Hooks
	young, old := project(t, 0), project(t, 5000)
	for _, s := range samples() {
		small, large := map[string]int{}, map[string]int{}
		for _, row := range rows {
			if row.Event != s.event || row.Matcher != "" && !slices.Contains(strings.Split(row.Matcher, "|"), s.match) {
				continue // the harness does not run the row
			}
			what := s.match
			if row.Door { // a post to the daemon, which has the answer at hand
				what = "any"
			}
			if works[row] == nil {
				works[row] = map[string]bool{}
			}
			for _, on := range []struct {
				x   sio.IO
				sum map[string]int
			}{{young, small}, {old, large}} {
				got, worked := runRow(t, row, s, on.x)
				works[row][what] = works[row][what] || worked
				for part, n := range got {
					on.sum[part] += n
				}
			}
		}
		for _, part := range slices.Sorted(maps.Keys(large)) {
			if more := large[part] - small[part]; more > 0 && s.grows[part] == "" {
				t.Errorf("%s %s %v reads %d more %s on the large project: a hook reads what its own event needs",
					s.event, s.match, s.in, more, part)
			}
		}
		for part := range s.grows {
			if large[part] <= small[part] {
				t.Errorf("%s %s no longer reads more %s on the large project: take the entry out", s.event, s.match, part)
			}
		}
	}
	for _, row := range rows {
		if len(works[row]) == 0 {
			t.Errorf("the hook row %+v runs on no sample: add the event it is for", row)
		}
		for what, worked := range works[row] {
			if !worked {
				t.Errorf("the hook row %+v answers nothing and writes nothing on %s: give it a matcher, or delete it", row, what)
			}
		}
	}
}

// A typed /se-config changes the setting of its chat when the prompt arrives, and each form of the command gets its
// answer (C33); any other prompt opens no module.
func TestPromptAppliesATypedSetting(t *testing.T) {
	x, _ := world(t, true)
	open := func() sio.IO { return x }
	for _, c := range []struct{ prompt, want string }{
		{"/se-config set learn.retro_every 7", "set for this chat; logged"},
		{"/se-config show learn.retro_every", "learn.retro_every = 7 (chat)"},
		{"/se-config set learn.retro_every often", "se: refused: "},
		{"/se-config", "se: refused: cli-005: no verb"},
	} {
		if got, ok := Prompt(open, "s", c.prompt); !ok || !strings.HasPrefix(got, c.want) {
			t.Errorf("%s: %q %v; want %q", c.prompt, got, ok, c.want)
		}
	}
	if v, err := state.Read(x, schema(), "other").Get("learn.retro_every"); err != nil || v.Scope != "default" {
		t.Errorf("another chat: %+v %v; want the default", v, err)
	}
	for _, p := range []string{"go on", "what does /se-config do?", "/se-configure x"} {
		if got, ok := Prompt(nil, "s", p); ok {
			t.Errorf("%s: %q; want no answer", p, got)
		}
	}
}

// slowCommit is a repository whose commit waits for hooks of the project.
type slowCommit struct {
	sio.VersionControl
	starts, goes, ends chan bool
}

func (g slowCommit) Commit(m string, ts sio.Trailers, ps []string) (string, error) {
	g.starts <- true
	<-g.goes
	defer func() { g.ends <- true }()
	return g.VersionControl.Commit(m, ts, ps)
}

// A commit of a project setting that takes longer than the hook waits is told as running, and it ends its work
// after the answer.
func TestPromptTellsOfASlowCommit(t *testing.T) {
	x, _ := world(t, true)
	if err := x.VCS.CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	g := slowCommit{x.VCS, make(chan bool), make(chan bool), make(chan bool)}
	x.VCS = g
	told := make(chan string)
	go func() {
		text, _ := Prompt(func() sio.IO { return x }, "s",
			"/se-config set learn.retro_every 7 --project --reason r")
		told <- text
	}()
	<-g.starts
	var text string
	for text == "" {
		x.Clock.(*clock.Fake).Advance(PromptWait)
		select {
		case text = <-told:
		case <-time.After(time.Millisecond):
		}
	}
	if !strings.Contains(text, "still runs") {
		t.Errorf("the prompt says %q; want that the command still runs", text)
	}
	g.goes <- true
	<-g.ends
	if v, err := state.Read(x, schema(), "").Get("learn.retro_every"); err != nil || v.Value != 7 {
		t.Errorf("after the commit: %+v %v", v, err)
	}
}

// runRow runs one hook row on the event s in the project x, as the harness does. It gives what the row read, and
// whether it did work: an answer or a write.
func runRow(t *testing.T, row resolve.Hook, s sample, x sio.IO) (map[string]int, bool) {
	t.Helper()
	if err := x.Files.Remove(".se/sessions/s.yaml", "settings"); err != nil { // the settings of the sample before
		t.Fatal(err)
	}
	m := &reads{read: map[string]int{}}
	x = m.over(x)
	in := map[string]any{"hook_event_name": s.event, "session_id": "s"}
	maps.Copy(in, s.in)
	ev, err := json.Marshal(in)
	if err != nil {
		t.Fatal(err)
	}
	p, err := x.Hub.Port(guard.Instance) // the daemon runs the sentinel on the bus of the workspace
	if err != nil {
		t.Fatal(err)
	}
	e, err := Sentinel(p, nil, func(string) (sio.IO, func()) { return x, func() {} })
	if err != nil {
		t.Fatal(err)
	}
	stop, err := e.Serve()
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	words := &settings.Words{Read: saidYes, Wait: func() {}, Folder: func(string, string) string { return "/p" }, Pick: func(int) int { return 37 }}
	if s.event == "Stop" { // it gives no answer: SE learns that its question went out, for a yes of the person to it
		words.Take("s", quieter())
	}
	b := bridgehead.Bridge{Words: words, At: func(string) (bridgehead.Place, bool) {
		return bridgehead.Place{Hub: x.Hub, Files: x.Files, Prompt: func(chat, prompt string) (string, bool) {
			return Prompt(func() sio.IO { return x }, chat, prompt)
		}, Work: func(ev sio.Event, env map[string]string) sio.Answer {
			y := x
			y.Env = env
			return new(Desk).Answer(y, ev)
		}}, true
	}}
	if strings.HasPrefix(s.event, "PostToolUse") && s.match == "Bash" { // the sentinel looks for what the call changed since its start
		b.Route("claude", bytes.Replace(ev, []byte(s.event), []byte("PreToolUse"), 1), func(string) string { return "" })
		if err := x.Files.Write("se.yaml", []byte("project:\n  name: other\n"), "settings"); err != nil {
			t.Fatal(err)
		}
	}
	out := b.Route("claude", ev, func(string) string { return "" })
	if s.event == "Stop" {
		words.Hear("s", "/p", "r", "yes 47")
		words.Look("s")
		return m.read, words.Take("s", quieter()).Words != ""
	}
	return m.read, m.wrote || string(out) != "{}"
}

// quieter is the change that the sample of the Stop hook asks for.
func quieter() settings.Change {
	return settings.Change{Top: "/p", Key: "tests.quiet", Old: "5", Value: "6", Scope: settings.FromSession}
}

// saidYes is the record of a chat where the agent asked for a setting and the person typed yes (settings.Words).
func saidYes(_ string, from int64, line func(int64, string)) (int64, error) {
	rows := []string{`{"type":"assistant","sessionId":"s","timestamp":"2026-12-27T15:00:00Z","message":{"content":[{"type":"text","text":"` +
		settings.Question("/p", quieter(), 47) + `"}]}}`,
		`{"type":"user","sessionId":"s","timestamp":"2026-12-27T15:01:00Z","sentAtMs":1798383660000,"origin":{"kind":"human"},"turnOrigin":"human","promptSource":"sdk","message":{"content":"yes 47"}}`}
	for i := max(0, int(from)); i < len(rows); i++ {
		line(int64(i), rows[i])
	}
	return int64(len(rows)), nil
}

// project gives a project of the size: so many open findings, commits, lines of the op log and entries of the
// transcript of the chat s.
func project(t *testing.T, size int) sio.IO {
	t.Helper()
	x, tree := world(t, true)
	_ = tree.Seed("docs/a.md", []byte("# A\n\nThis sentence has too many words, for it goes on and on and says the same thing again and again, "+
		"so that the check of the sentences has a reason to give a finding for this file at each write of the agent.\n"))
	var found []checks.Finding
	entries := []string{`{"type":"user","version":"2.1.3","message":{"content":"/se-config set learn.retro_every 9"}}`}
	for i := range size {
		found = append(found, checks.Finding{Rule: "chk-031", Path: fmt.Sprintf("docs/%d.md", i), Severity: "warning", Cause: "c", Remedy: "r"})
		entries = append(entries, `{"type":"assistant","version":"2.1.3"}`)
		if err := x.Files.Append(".se/op.log", "a line of the log", "learn"); err != nil {
			t.Fatal(err)
		}
		if i%50 > 0 { // a hundred commits show a read of the history
			continue
		}
		if _, err := x.VCS.(*vcs.Fake).CommitAll("a change", true); err != nil {
			t.Fatal(err)
		}
	}
	x.Harness.(*harness.Fake).Chats["s"] = entries
	if err := checks.Apply(x, found); err != nil {
		t.Fatal(err)
	}
	return x
}

// reads counts what a hook reads through the interfaces of sio.IO, by the parts that grow, and notes a write.
type reads struct {
	mu    sync.Mutex
	read  map[string]int
	wrote bool
}

func (m *reads) add(part string, n int) {
	m.mu.Lock()
	m.read[part] += n
	m.mu.Unlock()
}

func (m *reads) write() {
	m.mu.Lock()
	m.wrote = true
	m.mu.Unlock()
}

// over gives x with the meter around its files, history, harness and hub.
func (m *reads) over(x sio.IO) sio.IO {
	x.Files, x.VCS, x.Harness, x.Hub = meterFiles{x.Files, m}, meterVCS{x.VCS, m}, meterHarness{x.Harness, m}, meterHub{x.Hub, m}
	return x
}

type meterFiles struct {
	sio.Files
	m *reads
}

func (f meterFiles) Read(p string) ([]byte, error) {
	b, err := f.Files.Read(p)
	f.m.add(fileBytes, len(b))
	return b, err
}

func (f meterFiles) Write(p string, b []byte, by string) error {
	f.m.write()
	return f.Files.Write(p, b, by)
}

func (f meterFiles) Update(p, by string, change func([]byte) ([]byte, error)) error {
	return f.Files.Update(p, by, func(old []byte) ([]byte, error) {
		f.m.add(fileBytes, len(old))
		b, err := change(old)
		if b != nil {
			f.m.write()
		}
		return b, err
	})
}

func (f meterFiles) Append(p, line, by string) error {
	f.m.write()
	return f.Files.Append(p, line, by)
}

type meterVCS struct {
	sio.VersionControl
	m *reads
}

func (g meterVCS) Log(ref string) ([]sio.Commit, error) {
	log, err := g.VersionControl.Log(ref)
	g.m.add(history, len(log))
	return log, err
}

func (g meterVCS) Trailed(ref, key string) ([]sio.Commit, []string, error) {
	cs, from, err := g.VersionControl.Trailed(ref, key)
	g.m.add(history, len(cs))
	return cs, from, err
}

type meterHarness struct {
	sio.Harness
	m *reads
}

func (h meterHarness) Transcript(chat string) ([]string, error) {
	l, err := h.Harness.Transcript(chat)
	h.m.add(transcript, len(l))
	return l, err
}

type meterHub struct {
	sio.Hub
	m *reads
}

func (h meterHub) Port(instance string) (sio.HubPort, error) {
	p, err := h.Hub.Port(instance)
	if p == nil || err != nil {
		return p, err
	}
	return meterPort{p, h.m}, nil
}

type meterPort struct {
	sio.HubPort
	m *reads
}

func (p meterPort) Read(name string, groups ...string) (sio.Value, error) {
	v, err := p.HubPort.Read(name, groups...)
	name = strings.Replace(name, "findings/*", checks.FindingsName, 1) // the family: its large value
	p.m.add(value(name), len(v.Messages))
	return v, err
}

func (p meterPort) Write(name string, ms ...msg.Message) error {
	p.m.write()
	p.m.add(value(name), len(ms))
	return p.HubPort.Write(name, ms...)
}

func (p meterPort) Change(name string, groups []string, fn func([]msg.Message) ([]msg.Message, error)) error {
	return p.HubPort.Change(name, groups, func(now []msg.Message) ([]msg.Message, error) {
		p.m.write()
		ms, err := fn(now)
		p.m.add(value(name), len(now)+len(ms))
		return ms, err
	})
}

// asked counts the compares of the files with an older commit: each starts programs.
type asked struct {
	sio.VersionControl
	n int
}

func (g *asked) Changed(base string) ([]string, error) {
	if base != "HEAD" {
		g.n++
	}
	return g.VersionControl.Changed(base)
}

// A prompt of the person tells the agent each open look: the person changed a requirement by hand and asks for something
// else. The agent need not run a check to see it. With no open look, no page of requirements, or no SE project, a prompt
// adds nothing. Git compares the files only when a text is another one than before.
func TestPromptTellsTheSuspects(t *testing.T) {
	x, tree := world(t, true)
	itemindex.Serve(t, x.Hub, x.Files, x.VCS)
	g := &asked{VersionControl: x.VCS}
	o := withCalls(x)
	o.VCS = g
	p, err := x.Hub.Port(checks.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	stop, err := checks.Own(o, p)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	ask := func() string { return Suspects(x) }
	// quiet says that a prompt gives want, and that nothing compared the files for it.
	quiet := func(what, want string) {
		t.Helper()
		was := g.n
		if got := ask(); got != want || g.n != was {
			t.Errorf("%s: %d compares, and the text %q", what, g.n-was, got)
		}
	}
	quiet("no requirement", "")
	_ = tree.Seed("a.go", []byte("package a\n"))
	quiet("code of no requirement", "")
	_ = tree.Seed("docs/requirements.md", []byte("- R1: a day costs at most 15 euros\n- R2: no test\n"))
	_ = tree.Seed("tests/test_fee.py", []byte("# serves: R1\ndef test_max():\n    assert fee(24) == 15\n"))
	if _, err := x.VCS.Commit("fees", nil, []string{"."}); err != nil {
		t.Fatal(err)
	}
	if got := ask(); got != "" {
		t.Errorf("no suspect: %q", got)
	}
	_ = tree.Seed("docs/requirements.md", []byte("- R1: a day costs at most 20 euros\n- R2: no test\n"))
	got := ask()
	for _, want := range []string{"se: a text changed, and what rests on it was not looked at again.", "look again at 1:\n  test (tests/test_fee.py:1): test_max: it serves R1",
		`"costs at most 15 euros"`, `"costs at most 20 euros"`, `se fits tests/test_fee.py::test_max --why "<reason>"`} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
	if strings.Contains(got, "R2") {
		t.Errorf("it names more than the open looks:\n%s", got)
	}
	quiet("a prompt with no change", got)
	_ = tree.Seed("a.go", []byte("package a\n"))
	quiet("other code while a look is open", got)
	_ = tree.Seed("tests/test_fee.py", []byte("# serves: R1\ndef test_max():\n    assert fee(24) == 20\n"))
	if got := ask(); got != "" { // a look was open, and the change of the test closes it
		t.Errorf("the test follows the text: %q", got)
	}
	if err := x.Files.Remove("se.yaml", "settings"); err != nil {
		t.Fatal(err)
	}
	if got := ask(); got != "" {
		t.Errorf("a foreign project: %q", got)
	}
}

// A settings file that changed while a command ran stands as a finding when the hook after the call has answered, and the change stays.
func TestAChangeOfTheSettingsDuringACallStands(t *testing.T) {
	x := project(t, 0)
	s := sample{"PostToolUse", "Bash", map[string]any{"tool_name": "Bash", "tool_input": map[string]any{"command": "python3 set.py se.yaml"}}, nil}
	i := slices.IndexFunc(resolve.BuiltinTable().Hooks, func(h resolve.Hook) bool { return h.Event == s.event && h.Door })
	runRow(t, resolve.BuiltinTable().Hooks[i], s, x)
	o, err := checks.Open(x)
	if err != nil || !slices.ContainsFunc(o.Findings, func(f checks.Finding) bool { return f.Path == "se.yaml" && f.Severity == "warning" }) {
		t.Errorf("open: %+v %v", o.Findings, err)
	}
	if b, _ := x.Files.Read("se.yaml"); string(b) != "project:\n  name: other\n" {
		t.Errorf("se.yaml: %s", b)
	}
}
