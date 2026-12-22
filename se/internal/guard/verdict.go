// Package guard is the sentinel of the process element (PS3.1): the one part that stands before every action. It
// answers guard/check, the verdict on an action of any actor through any door (hook, ACP, shell, page, typed).
//
// Each module brings its sentinel rules in its manifest (ST1.1, DEC-U88): name, help, level, match patterns,
// expectation and remedy. The sentinel joins the rules of all manifests into one list; a new module's rules join it
// with no other change. The shell rules of SH1.1 are rules whose check is code, not a pattern.
//
// A rule has a level: off lets the action through, warn lets it through and tells the agent why, block refuses it.
// The manifest gives the default; the setting guard.<name> overrides it. Each refusal, each warning and each
// let-through by a rule that is off is a line in the log.
package guard

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/process"
	"se/internal/process/guards/line"
	"se/internal/process/guards/shell"
	"se/internal/resolve"
)

// The standard names the element uses (contracts.json).
const (
	Name         = "guard/check"
	SettingsName = "settings/effective"
	InstallName  = "install/record"
	LogName      = "log/append"
)

// Instance is the module of the wiring that answers guard/check.
const Instance = process.ModuleName

// Element is the sentinel: the sentinel rules of all manifests, what they match and the port it answers on.
type Element struct {
	port     sio.HubPort
	session  string
	commands []line.Entry
	writes   []line.Entry
	rules    map[string]resolve.Rule
	place    func(a *msg.Action) (Place, func())
}

// Place is the place of one call, as the rules of a write and of a push read it: the I/O parts of its project (the
// files, git and the harness), its environment and its folder.
type Place struct {
	sio.IO
	// Level gives the level the settings files in force in the call's chat set for a rule; "" for none.
	Level func(rule string) string
	// Release gives the release branch; nil: none.
	Release func() string
	// Handover gives the cause why a commit now adds a handover file (HND1); "" when it adds none.
	Handover func() string
}

// In gives the element the place of each call, with its close. Without it, the element judges the command alone.
func (e *Element) In(place func(a *msg.Action) (Place, func())) *Element {
	e.place = place
	return e
}

// The rules whose check is code of the sentinel; their manifests give the texts.
const (
	Outside  = "files.outside"
	link     = "files.link-outside"
	handover = "git.handover"
	replaced = "tools.replaced"
)

// Join gives the sentinel rules of the manifests ms by name, the commands they match and the paths they guard, in the
// order of the manifests. The registry has checked each rule already (a name once, a level, a cause for each
// pattern). The hand steps that the commands of the manifests replace are commands of the rule tools.replaced.
func Join(ms []*resolve.Manifest) (rules map[string]resolve.Rule, commands, writes []line.Entry) {
	rules = map[string]resolve.Rule{}
	entry := func(r resolve.Rule, p resolve.Pattern) line.Entry {
		return line.Entry{Rule: r.Name, Match: p.Pattern, Cause: p.Cause, Remedy: cmp.Or(p.Remedy, r.Remedy)}
	}
	for _, m := range ms {
		for _, r := range m.Sentinel {
			rules[r.Name] = r
			for _, p := range r.Match {
				commands = append(commands, entry(r, p))
			}
			for _, p := range r.Writes {
				writes = append(writes, entry(r, p))
			}
		}
		for _, c := range m.Commands {
			for _, step := range c.Replaces {
				use := resolve.Tool{Command: c}.Use()
				commands = append(commands, line.Entry{Rule: replaced, Match: step,
					Cause: step + " is a hand-started step that " + use + " replaces", Remedy: use})
			}
		}
	}
	return rules, commands, writes
}

// New gives the sentinel on port with the manifests built into SE. session is the element's own log session
// (LOG1.1: the process gives its session).
func New(port sio.HubPort, session string) (*Element, error) {
	fsys, root := resolve.Builtin()
	ms, err := resolve.Load(fsys, root)
	if err != nil {
		return nil, err
	}
	return NewFrom(port, session, ms), nil
}

// NewFrom gives the sentinel on port with the sentinel rules of the manifests ms.
func NewFrom(port sio.HubPort, session string, ms []*resolve.Manifest) *Element {
	rules, commands, writes := Join(ms)
	return &Element{port: port, session: session, commands: commands, writes: writes, rules: rules}
}

// Serve makes the element the responder of guard/check.
func (e *Element) Serve() (stop func(), err error) {
	return e.port.Answer(Name, e.Check)
}

// Check answers one ask of guard/check: a verdict, or a refusal of the ask (Q5). The shell rules come first, then
// each simple command against the patterns. The first rule at block refuses. Else the first rule at warn lets the
// action through and tells why. A rule that is off lets the action through. Each is logged.
func (e *Element) Check(ask msg.Message) ([]msg.Message, error) {
	a, ok := ask.(*msg.Action)
	if !ok {
		return nil, &msg.Refusal{Cause: fmt.Sprintf("guard/check got a %s message", msg.NameOf(ask)),
			Expectation: "an action message", Remedy: "send an action on guard/check"}
	}
	// The hub checks the ask against contracts.cue before this (MSG1.4): an unknown actor never gets here.
	if a.Act != "" && a.Proof == "" {
		return nil, &msg.Refusal{Cause: "a reserved act without the proof of a person",
			Expectation: "a reserved act carries a page button, a shell prompt or a typed command",
			Remedy:      "press the button on the page, or answer the shell prompt"}
	}
	sw, err := e.switches()
	if err != nil {
		return nil, err
	}
	var at Place
	if e.place != nil {
		p, done := e.place(a)
		defer done()
		at = p
	}
	var blocks, warns, offs []*msg.Verdict
	for _, v := range e.verdicts(a, at) {
		name := v.Guard
		level, by := e.level(name, sw, at)
		switch level {
		case resolve.LevelOff:
			offs = append(offs, &msg.Verdict{Allow: true, Guard: name,
				Reason: fmt.Sprintf("sentinel rule %s is off (%s)", name, by)})
		case resolve.LevelWarn:
			v.Allow = true
			v.Reason = fmt.Sprintf("sentinel rule %s warns and lets the action through: %s. Expected: %s. Remedy: %s.",
				name, v.Cause, v.Expectation, v.Remedy)
			warns = append(warns, v)
		default:
			blocks = append(blocks, v)
		}
	}
	for _, v := range blocks { // each refusal of the line has its log line (SH1.3 G3)
		e.log("finding", v.Guard, "", a)
	}
	for _, v := range offs {
		e.log("override", v.Guard, "", a)
	}
	for _, v := range warns {
		e.log("finding", v.Guard, " (warn)", a)
	}
	switch {
	case len(blocks) > 0:
		return []msg.Message{blocks[0]}, nil
	case len(warns) > 0: // one verdict tells every warning
		for _, v := range warns[1:] {
			warns[0].Reason += "\n" + v.Reason
		}
		return []msg.Message{warns[0]}, nil
	case len(offs) > 0:
		return []msg.Message{offs[0]}, nil
	}
	return []msg.Message{&msg.Verdict{Allow: true, Reason: "no sentinel rule matches the action"}}, nil
}

// level gives the level of the rule name and who set it: the settings files in force in the call's chat, then the
// setting guard.<name>, else the default of its manifest. A value that is no level is block (fail closed, DEC-7d).
func (e *Element) level(name string, sw map[string]*msg.Settings, at Place) (level, by string) {
	level = cmp.Or(e.rules[name].Level, resolve.LevelBlock)
	if s := sw["guard."+name]; s != nil {
		level, _ = s.Value.(string)
		by = s.Source + ", by " + s.By
	}
	if at.Level != nil {
		if l := at.Level(name); l != "" {
			level, by = l, "guard."+name+" in the settings files"
		}
	}
	if !slices.Contains(resolve.Levels(), level) {
		return resolve.LevelBlock, by
	}
	return level, by
}

// verdicts gives the refusals of the rules the action meets, in order: every shell rule that refuses the line (SH1.3),
// then each pattern that a simple command matches, then what the line reader finds: one per rule.
func (e *Element) verdicts(a *msg.Action, at Place) []*msg.Verdict {
	var out []*msg.Verdict
	seen := map[string]bool{}
	add := func(x line.Entry) {
		if seen[x.Rule] {
			return
		}
		seen[x.Rule] = true
		r := e.rules[x.Rule]
		out = append(out, &msg.Verdict{Allow: false, Cause: x.Cause, Expectation: r.Expectation,
			Remedy: cmp.Or(x.Remedy, r.Remedy), Reason: r.Help, Guard: x.Rule, Override: override(x.Rule)})
	}
	runs := []shell.Run{{Words: append([]string{a.Tool}, a.Args...)}}
	if shell.Shell(a.Tool) { // a shell: its line is one or more simple commands
		for _, v := range e.shellRules(at).CheckAll(a) {
			v.Guard = strings.TrimPrefix(v.Guard, "guard.") // the name the manifest registers
			v.Override = override(v.Guard)
			out = append(out, v)
		}
		runs, _ = shell.Runs(strings.Join(a.Args, " "), shell.Program(a.Tool) == "pwsh") // the rule shell.unparsed refuses a line it cannot read
	}
	for _, r := range runs {
		for _, c := range e.commands {
			if x, ok := c.Meets(r.Words, r.Vars); ok {
				add(x)
			}
		}
	}
	for _, x := range e.read(a, at) {
		add(x)
	}
	return out
}

// shellRules gives the shell rules with the installed pwsh version of install/record. A record it cannot read leaves the
// version unknown, as SH1.1 does.
func (e *Element) shellRules(at Place) shell.Rules {
	r := shell.Rules{}
	if v, err := e.port.Read(InstallName); err == nil {
		r, _ = shell.FromInstall(v)
	}
	if at.Files != nil {
		r.Read = at.Files.Read
	}
	return r
}

// switches reads settings/effective.
func (e *Element) switches() (map[string]*msg.Settings, error) {
	v, err := e.port.Read(SettingsName)
	if err != nil {
		return nil, err
	}
	return Switches(v)
}

// log appends one line of kind about the rule and the action to the element's session: the rule's name, the mark
// (" (warn)" or none), the tool and its arguments. The verdict does not wait on the log: a line the log refuses is
// lost, and log/append marks the gap.
func (e *Element) log(kind, rule, mark string, a *msg.Action) {
	text := strings.Join(append([]string{rule + mark, a.Tool}, a.Args...), " ")
	_, _ = e.port.Call(LogName, &msg.Log{Session: e.session, Kind: kind, Text: text})
}

// override is the command that switches the sentinel rule name off (DEC-U6).
func override(name string) string {
	return `se cfg set guard.` + name + ` off --why "<why>"`
}

// Switches reads settings/effective: each setting by its key. A message of another type is refused with Q5.
func Switches(v sio.Value) (map[string]*msg.Settings, error) {
	out := map[string]*msg.Settings{}
	for _, m := range v.Messages {
		s, ok := m.(*msg.Settings)
		if !ok {
			return nil, &msg.Refusal{Cause: SettingsName + " holds a " + msg.NameOf(m) + ", not a settings message",
				Expectation: SettingsName + " holds settings (contracts.json)", Remedy: "fix the writer of " + SettingsName}
		}
		out[s.Key] = s
	}
	return out, nil
}

// ReadSettingsRaw reads one message of settings/effective from its bytes. A newer major version is refused (Q5).
func ReadSettingsRaw(data []byte) (map[string]*msg.Settings, error) {
	m, err := msg.Decode(data)
	if err != nil {
		return nil, err
	}
	return Switches(sio.Value{Name: SettingsName, Messages: []msg.Message{m}, Provided: true})
}
