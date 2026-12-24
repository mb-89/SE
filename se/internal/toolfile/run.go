package toolfile

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"sync"
	"time"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/port"
	"se/internal/module"
	"se/internal/msg"
	"se/internal/resolve"
)

// The names that the module uses on the hub.
const (
	RunName       = "tool/run"
	manifestsName = "registry/manifests"
	findingsName  = "findings/toolfile"
	settingsName  = "settings/effective"
	changedName   = "files/changed"
)

// callLimit is how long a command may take: the module ends its process then, before the hub counts the module as stuck.
const callLimit = 590 * time.Second

// Door starts the tool files of one project.
type Door interface {
	Files() sio.Files
	// Stamp tells one state of a file of the project from another, without reading it; "" when it is gone.
	Stamp(path string) string
	// Serve gives the process node <source> serve for the session, which starts at its first ask.
	Serve(source, session string) sio.Lines
	// Modules gives the folder of the installed modules; nil: there is none.
	Modules() fs.FS
	// Skill makes sure that the session command of the tool is there.
	Skill(tool string)
}

// Part is the part of the module (MOD1.9.2): in each workspace that the hub opens it takes the project's tool files and
// answers tool/run. side is as for Load; door gives the door of the project at top.
func Part(side func(name string) bool, door func(h module.Host, top string) Door) module.Part {
	return func(h module.Host) (func(), error) {
		h.Each(func(top string, hb sio.Hub) func() { return Start(hb, door(h, top), side) })
		return func() {}, nil
	}
}

// project runs the tool files of one project.
type project struct {
	port sio.HubPort
	door Door
	side func(string) bool

	loading sync.Mutex // held while the files are looked at, and read when they changed
	seen    map[string]string
	now     Loaded

	mu    sync.Mutex
	procs map[key]*proc
}

type key struct{ tool, session string }

// proc is the process of one session, of the file with the hash.
type proc struct {
	sio.Lines
	hash string
}

// Start takes the tool files of the project behind d and answers tool/run on h, until its stop.
func Start(h sio.Hub, d Door, side func(string) bool) func() {
	p, err := h.Port(ModuleName)
	if err != nil {
		return func() {}
	}
	x := &project{port: p, door: d, side: side, procs: map[key]*proc{}}
	x.look()
	stop, err := p.Answer(RunName, x.run)
	if err != nil {
		stop = func() {}
	}
	unwatch, err := p.Watch(changedName, func(sio.Value) { x.look() })
	if err != nil {
		unwatch = func() {}
	}
	return func() {
		unwatch()
		stop()
		x.mu.Lock()
		defer x.mu.Unlock()
		for _, p := range x.procs {
			p.Kill()
		}
		clear(x.procs)
	}
}

// look gives the tool files of now. It reads them again only when se.yaml or one of them changed.
func (x *project) look() Loaded {
	x.loading.Lock()
	defer x.loading.Unlock()
	if x.seen != nil {
		same := true
		for p, was := range x.seen {
			same = same && x.door.Stamp(p) == was
		}
		if same {
			return x.now
		}
	}
	stamps := map[string]string{projectFile: x.door.Stamp(projectFile), ".mcp.json": x.door.Stamp(".mcp.json")} // before the read
	entries, _ := Entries(x.door.Files())
	for _, e := range entries {
		stamps[e.Source] = x.door.Stamp(e.Source)
	}
	x.seen, x.now = stamps, Load(x.door.Files(), x.side)
	for _, t := range x.now.Tools {
		x.door.Skill(t.Name)
	}
	x.write()
	return x.now
}

// write tells the hub what the project has: its tool files, and the installed modules that se.yaml names. A project that
// never had one writes nothing: the readers then take the commands built into SE.
func (x *project) write() {
	project, _ := x.door.Files().Read(projectFile) // none: SE's own
	ms, more, err := resolve.OfProject(x.door.Modules(), project)
	if !more && len(x.now.Tools)+len(x.now.Refused) == 0 {
		if v, err := x.port.Read(manifestsName); err != nil || !v.Provided { // else the project had one before
			return
		}
	}
	if err == nil {
		var items []msg.Message
		for _, it := range resolve.Items(append(ms, x.now.Manifests()...)) {
			items = append(items, it)
		}
		_ = x.port.Write(manifestsName, items...)
	}
	levels, _ := x.port.Read(settingsName) // not to be read: the level as it is
	fs := make([]msg.Finding, 0, len(x.now.Refused))
	for _, r := range x.now.Refused {
		rule := errid.ToolfileRefused.String()
		fs = append(fs, msg.Finding{Type: "finding", V: msg.Version("finding"), ID: rule + "@" + r.Name, Rule: rule, Severity: "warning",
			Path: cmp.Or(r.Source, projectFile), Cause: r.Why.Cause, Expectation: r.Why.Expectation, Remedy: r.Why.Remedy, Link: "se help " + rule})
	}
	var out []msg.Message
	for _, f := range api.Leveled(fs, levels) {
		out = append(out, &f)
	}
	_ = x.port.Write(findingsName, out...)
}

// ask is the ask of tool/run.
type ask struct {
	Tool    string   `json:"tool"`
	Command string   `json:"command"`
	Args    []string `json:"args"`
	Stdin   string   `json:"stdin"`
}

// run answers tool/run: it runs the command as the session that asks.
func (x *project) run(m msg.Message) ([]msg.Message, error) {
	r := m.(*msg.Request) // the contract of tool/run says so, and checked its args
	var a ask
	b, _ := json.Marshal(r.Args)
	_ = json.Unmarshal(b, &a)
	l := x.look()
	t, why := l.Get(a.Tool)
	if why != nil {
		return nil, why
	}
	if t == nil {
		return nil, msg.Refuse(errid.ToolfileNone, "this project has no tool "+a.Tool, "a tool file that "+projectFile+" names",
			"add the tool to components: in "+projectFile+", or work in the project that has it")
	}
	c, ok := t.Command(a.Command)
	if !ok {
		return nil, msg.Refuse(errid.ToolfileCommand, a.Tool+" has no command "+a.Command, "a command of the tool", "run se tool "+a.Tool+" -h, which lists them")
	}
	if !c.ForAgent() { // the request comes from an agent only: a person's shell runs the tool itself
		return nil, t.NotForAgents(c)
	}
	ask := map[string]any{"id": 1, "cmd": a.Command, "args": append([]string{}, a.Args...)}
	if a.Stdin != "" || slices.Contains(a.Args, "-") { // a tool refuses a text that no word takes, also an empty one
		ask["stdin"] = a.Stdin
	}
	line, _ := json.Marshal(ask)
	out, err := x.process(t, r.Session).Ask(line, callLimit)
	if err != nil {
		return nil, x.failed(t, a.Command, err)
	}
	return answerOf(t.Name, a.Command, out)
}

// process gives the process of the session, new when the file is another one than that of the old process.
func (x *project) process(t *Tool, session string) *proc {
	k := key{t.Name, session}
	x.mu.Lock()
	defer x.mu.Unlock()
	p := x.procs[k]
	if p != nil && p.hash == t.hash {
		return p
	}
	if p != nil {
		go p.End() // after the answer that it is working on
	}
	p = &proc{Lines: x.door.Serve(t.Source, session), hash: t.hash}
	x.procs[k] = p
	return p
}

// failed is the refusal of a command whose process gave no answer.
func (x *project) failed(t *Tool, command string, err error) error {
	what := t.Name + " " + command
	if late := (*sio.Late)(nil); errors.As(err, &late) {
		return msg.Refuse(errid.ToolfileLate, what+" did not end within "+late.Limit.String()+", so SE ended it; it may have done a part", "a command that ends in 10 minutes",
			"look what it did, then run it again with less to do")
	}
	if err := noNode(t.Name, err); err != nil {
		if r := (*msg.Refusal)(nil); errors.As(err, &r) {
			return r
		}
	}
	return msg.Refuse(errid.ToolfileAnswer, what+" gave no answer: "+err.Error(), "one line of JSON for each request (se help tool file)",
		"run se tool "+what+" in the shell to see what it says; if it breaks there too, tell the author of the tool")
}

// noNode turns the error of a machine without Node into a refusal.
func noNode(tool string, err error) error {
	if errors.Is(err, port.ErrNotInstalled) {
		return msg.Refuse(errid.ToolfileNode, tool+" is a tool file, and this machine has no Node to run it", "the program node on the PATH", "install Node.js, then run it again")
	}
	return err
}

// answerOf reads the answer of a tool file.
func answerOf(tool, command string, line []byte) ([]msg.Message, error) {
	var r struct {
		OK     *bool           `json:"ok"`
		Answer json.RawMessage `json:"answer"`
		Text   string          `json:"text"`
		Error  string          `json:"error"`
	}
	if err := json.Unmarshal(line, &r); err != nil || r.OK == nil {
		return nil, msg.Refuse(errid.ToolfileAnswer, tool+" "+command+" gave a line that is no answer: "+start(string(line)), "one line of JSON with ok (se help tool file)",
			"tell the author of the tool")
	}
	text := r.Text
	if a := strings.TrimSpace(string(r.Answer)); a != "" && a != "null" {
		text = a
	}
	if *r.OK {
		return []msg.Message{&msg.Answer{Text: text}}, nil
	}
	cause, expectation, remedy := parts(cmp.Or(r.Error, "it failed and does not say why"))
	if text != "" { // it did a part, or says more than the refusal
		cause += "\nIt also answered: " + text
	}
	return nil, msg.Refuse(errid.ToolfileSaid, cause, cmp.Or(expectation, "what "+tool+" "+command+" takes"), cmp.Or(remedy, "run se tool "+tool+" "+command+" -h"))
}

// parts splits the refusal of a tool, "<cause>; expected <what>; remedy: <what>".
func parts(s string) (cause, expectation, remedy string) {
	s, remedy, _ = strings.Cut(s, "; remedy: ")
	s, expectation, _ = strings.Cut(s, "; expected ")
	return strings.TrimSpace(s), strings.TrimSpace(expectation), strings.TrimSpace(remedy)
}

// start gives the start of a text for a message.
func start(s string) string {
	if len(s) > 200 {
		return fmt.Sprintf("%s... (%d bytes)", strings.ToValidUTF8(s[:200], ""), len(s))
	}
	return s
}
