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
	"regexp"
	"slices"
	"strings"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/private"
	"se/internal/process"
	"se/internal/process/guards/line"
	"se/internal/process/guards/shell"
	"se/internal/resolve"
	"se/internal/settings"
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
	follow   func() error
	unless   func(rule, match string) string
	place    func(a *msg.Action) (Place, func())
}

// Unless gives the element a question it asks before a pattern of a rule refuses: why the pattern does not hold in this
// workspace now, or "". The program answers it for the test runners (tests.direct): se test may not run the language.
func (e *Element) Unless(f func(rule, match string) string) *Element {
	e.unless = f
	return e
}

// Place is the place of one call, as the rules of a write and of a push read it: the I/O parts of its project (the
// files, git and the harness), its environment and its folder.
type Place struct {
	sio.IO
	// Release gives the release branch; nil: none.
	Release func() string
	// Landing gives the branch that work lands in; nil: the default branch.
	Landing func() string
	// Handover gives the cause why a commit now adds a handover file (HND1); "" when it adds none.
	Handover func() string
	// Home gives the cause and the remedy when the commit of the shell line rd takes a file which SE derived (PS2.4), or "".
	Home func(rd line.Reading) (cause, remedy string)
	// Flow says whether se-flow manages the project; nil: it does not.
	Flow func() bool
	// Private gives the list of the private check, and Repo the Git door of the repository at an absolute folder; nil: what
	// a call sends is not read (send.go).
	Private func() (*private.List, error)
	Repo    func(dir string) sio.VersionControl
	// read is what the line reader found in the line of the action, for the rules that come after: a long line costs time.
	read *line.Reading
	// Lists gives the paths of the private lists: only the person writes one, for a line in it lets a find pass.
	Lists func() []string
}

func (p Place) landing() string {
	if p.Landing == nil {
		return ""
	}
	return p.Landing()
}

func (p Place) flow() bool { return p.Flow != nil && p.Flow() }

// In gives the element the place of each call, with its close. Without it, the element judges the command alone.
func (e *Element) In(place func(a *msg.Action) (Place, func())) *Element {
	e.place = place
	return e
}

// WithSettings gives the element the owner of settings/effective in this process: a rule that matches asks it to look
// at the settings files first, so an edit of se.yaml holds for the next call.
func (e *Element) WithSettings(follow func() error) *Element {
	e.follow = follow
	return e
}

// The rules whose check is code of the sentinel; their manifests give the texts.
const (
	Outside  = "files.outside"
	link     = "files.link-outside"
	handover = "git.handover"
	home     = "templates.home"
	replaced = "tools.replaced"
	direct   = "tests.direct"
	written  = "settings.files"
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

// Check answers one ask of guard/check: a verdict, or a refusal of the ask (Q5). The rung of a reserved act comes first
// (F64), then the shell rules, then each simple command against the patterns. The first rule at block refuses. Else the first rule at warn lets the
// action through and tells why. A rule that is off lets the action through. Each is logged.
func (e *Element) Check(ask msg.Message) ([]msg.Message, error) {
	a, ok := ask.(*msg.Action)
	if !ok {
		return nil, msg.Refuse(errid.MsgType, fmt.Sprintf("guard/check got a %s message", msg.NameOf(ask)),
			"an action message", "send an action on guard/check")
	}
	// The hub checks the ask against contracts.cue before this (MSG1.4): an unknown actor never gets here.
	var at Place
	if e.place != nil {
		p, done := e.place(a)
		defer done()
		at = p
	}
	runs := simple(a, at.Env)
	act, err := reserved(a, runs, at)
	if err != nil {
		return nil, err
	}
	found := e.verdicts(a, runs, at)
	if act != nil {
		found = append([]*msg.Verdict{e.refusal(*act, at)}, found...)
	}
	if len(found) == 0 { // no rule to look up
		return []msg.Message{&msg.Verdict{Allow: true, Reason: "no sentinel rule matches the action"}}, nil
	}
	sw, unknown := e.switches(a.Session)
	var blocks, dark, warns, offs []*msg.Verdict // dark: what nobody can judge is refused after what a rule knows
	for _, v := range found {
		if unknown != nil { // the rule's own level holds, and the verdict says that a setting would not
			v.Cause += " (the level of the rule is its default; " + unknown.Error() + ")"
		}
		name := v.Guard
		level, s := e.level(name, sw, at)
		if s != nil && !slices.Contains(resolve.Levels(), fmt.Sprint(s.Value)) {
			v.Cause += fmt.Sprintf(" (guard.%s is set to %v, which is no level: the rule keeps its own, %s)", name, s.Value, level)
		}
		if level != resolve.LevelBlock && hides(name, a, runs) { // also where the rule is off: this is no matter of its own
			v.Cause += "; and it holds a word of what goes to the outside world, such as a push, a merge, a release or a hook, and the rules on that cannot see into it"
			v.Override = "" // with the rule off it is refused as well
			dark = append(dark, v)
			continue
		}
		switch level {
		case resolve.LevelOff:
			from := "default, by se"
			if s != nil {
				if from = s.Source; s.By != s.Source { // a source as the setter: SE does not know who wrote the file
					from += ", by " + s.By
				}
			}
			offs = append(offs, &msg.Verdict{Allow: true, Guard: name, Reason: "sentinel rule " + name + " is off (" + from + ")"})
		case resolve.LevelWarn:
			v.Allow = true
			v.Reason = fmt.Sprintf("%ssentinel rule %s warns and lets the action through: %s. Expected: %s. Remedy: %s.",
				lasting(name, v.Cause), name, v.Cause, v.Expectation, v.Remedy)
			warns = append(warns, v)
		default:
			blocks = append(blocks, v)
		}
	}
	blocks = append(blocks, dark...)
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
	}
	return []msg.Message{offs[0]}, nil
}

// unparsed is the rule of a line that the guard cannot read.
const unparsed = "shell.unparsed"

// always is what counts in every hidden part (hides), and sending what makes a call to GitHub a write.
const (
	always  = `\bsend-pack\b|--no-verify|hooks?path|\bgh(\.exe)?\b(?s:.)*\b(merge|closed?|edit|create|comment|review|delete|reopen|upload)\b|/merges?\b|mergePullRequest|closeIssue|state=closed`
	sending = `(post|patch|put|delete|data=|json=)`
)

// What the rules on the outside world look for, as words of a line that they cannot read: a push, what takes its checks away, a write
// to GitHub, a release, the flow's tool, and the hook of SE, by which an agent's words count as the person's. In code a list can
// push, a file can close, and a program can read: there the word of the program stands before, and only what writes counts.
var (
	outward = regexp.MustCompile(`(?i)` + always + `|\bpush\b|\b(pr|issue)\s+(merge|close)\b|\bgh(\.exe)?\b(?s:.)*\b(api|release)\b|(api|uploads)\.github\.com|` +
		`\bse(\.exe)?\b(?s:.)*\b(release|bless)\b|\bflow\.html\b|\bhook\s+(prompt|typed|user|pre|post|session|stop)`)
	inCode = regexp.MustCompile(`(?i)` + always + `|\bgit\b(?s:.)*\bpush\b|\bse(\.exe)?\b(?s:.)*\bhook\b|\bse\s+release\b|\bflow\.html\b(?s:.)*\b(bless|push|new|park|urgent|send-back)\b|` +
		`github\.com(?s:.)*` + sending + `|` + sending + `(?s:.)*github\.com`)
	encoded = regexp.MustCompile(`(?i)\s[-/]e(c|n[a-z]*)?\s+\S`)
	joined  = regexp.MustCompile("[\\\\`^]\r?\n")
	marks   = strings.NewReplacer(`\`, "", "`", "", "^", "", `"`, "", "'", "")
)

// hides says whether the rule name found something that nobody can read, and it holds a word of what goes to the outside world: a
// line that does not parse, code in an argument, or a shell in a shell that the reader does not open. Of a line with commands that can be
// read, runs, only the command with the hidden part counts: the rules judge the others.
func hides(name string, a *msg.Action, runs []shell.Run) bool {
	has := func(re *regexp.Regexp, text string) bool {
		return re.MatchString(text) || re.MatchString(marks.Replace(text))
	}
	switch name {
	case unparsed:
		return has(outward, joined.ReplaceAllString(strings.Join(a.Args, " "), ""))
	case "shell.nested", "shell.old-shell":
		for _, r := range runs {
			i := slices.IndexFunc(r.Words, func(w string) bool { return slices.Contains([]string{"cmd", "powershell", "pwsh"}, shell.Program(w)) })
			if i < 0 || i > 0 && shell.Program(r.Words[0]) == "echo" {
				continue
			}
			if text := strings.Join(r.Words[i:], " "); has(outward, text) || encoded.MatchString(text) {
				return true
			}
		}
		if p := shell.Program(a.Tool); p == "cmd" || p == "powershell" {
			return has(outward, strings.Join(a.Args, " "))
		}
	case "shell.inline-code":
		for _, r := range runs {
			if len(r.Words) > 1 && !slices.Contains(shellTools(), shell.Program(r.Words[0])) && has(inCode, strings.Join(r.Words[1:], " ")) {
				return true
			}
		}
	}
	return false
}

// shellTools are the programs whose words the rules read themselves.
func shellTools() []string { return []string{"git", "gh", "se", "curl", "wget", "echo", "printf"} }

// lasting gives the first words of a warning after which the loss cannot be undone; "" for any other.
func lasting(rule, cause string) string {
	switch {
	case rule == Outside, rule == link:
		return "No undo for this: Git holds no copy of a file outside the project. "
	case rule == written && strings.Contains(cause, ".se/sessions/"):
		return "No undo for this: Git ignores .se/sessions/ and holds no copy. "
	}
	return ""
}

// level gives the level of the rule name: the setting guard.<name>, else the default of its manifest at the place. A
// value that is no level leaves the default.
func (e *Element) level(name string, sw map[string]*msg.Settings, at Place) (string, *msg.Settings) {
	s := sw["guard."+name]
	if f := e.rules[name].Flow; f != nil && f.Level != "" && (s == nil || s.Source == settings.FromDefault) && at.flow() {
		return f.Level, nil
	}
	own := cmp.Or(e.rules[name].Level, resolve.LevelWarn)
	if s == nil {
		return own, nil
	}
	if v, ok := s.Value.(string); ok && slices.Contains(resolve.Levels(), v) {
		return v, s
	}
	return own, s
}

// refusal gives the verdict of the entry x that the action meets at the place.
func (e *Element) refusal(x line.Entry, at Place) *msg.Verdict {
	r := e.rules[x.Rule]
	if r.Flow != nil && at.flow() {
		r.Expectation, r.Remedy, x.Remedy = r.Flow.Expectation, r.Flow.Remedy, ""
	}
	return &msg.Verdict{Allow: false, Cause: x.Cause, Expectation: r.Expectation,
		Remedy: cmp.Or(x.Remedy, r.Remedy), Reason: r.Help, Guard: x.Rule, Override: override(x.Rule)}
}

// simple gives the simple commands of the action: those of its line for a shell, else the tool with its arguments. A
// line that cannot be read has none: the rule shell.unparsed refuses it.
func simple(a *msg.Action, env map[string]string) []shell.Run {
	if !shell.Shell(a.Tool) {
		return []shell.Run{{Words: append([]string{a.Tool}, quietly(a.Args)...)}}
	}
	runs, _ := shell.Runs(strings.Join(a.Args, " "), shell.Program(a.Tool) == "pwsh", env)
	return runs
}

// verdicts gives the refusals of the rules the action meets with its simple commands runs, in order: every shell rule that refuses the line (SH1.3),
// then each pattern that a simple command matches, then a test run in a script that the line runs, then what the line reader finds: one per rule.
// Each hit but those of the shell rules goes through add: there alone, and at most once for each pattern, it asks whether the pattern holds here (Unless).
func (e *Element) verdicts(a *msg.Action, runs []shell.Run, at Place) []*msg.Verdict {
	var out []*msg.Verdict
	seen := map[string]bool{}
	type pattern struct{ rule, match string }
	passes := map[pattern]bool{}
	holds := func(x line.Entry) bool {
		p := pattern{x.Rule, x.Match}
		if _, asked := passes[p]; !asked && e.unless != nil {
			why := e.unless(x.Rule, x.Match)
			passes[p] = why != ""
			if why != "" {
				e.log("override", x.Rule, " ("+x.Match+": "+why+")", a)
			}
		}
		return !passes[p]
	}
	add := func(x line.Entry) {
		if !seen[x.Rule] && holds(x) {
			seen[x.Rule] = true
			out = append(out, e.refusal(x, at))
		}
	}
	if shell.Shell(a.Tool) { // a shell: its line is one or more simple commands
		for _, v := range e.shellRules(at).CheckAll(a) {
			v.Guard = strings.TrimPrefix(v.Guard, "guard.") // the name the manifest registers
			v.Override = override(v.Guard)
			out = append(out, v)
		}
	}
	meet := func(runs []shell.Run, commands []line.Entry, in string) {
		for _, r := range runs {
			for _, c := range commands {
				if x, ok := c.Meets(r.Words, r.Vars); ok {
					x.Cause += in
					add(x)
				}
			}
		}
	}
	meet(runs, e.commands, "")
	if !seen[direct] { // a test run in a script is a test run by hand too (F29.a)
		tests := slices.DeleteFunc(slices.Clone(e.commands), func(c line.Entry) bool { return c.Rule != direct })
		for _, s := range scripts(a, at) {
			in, _ := shell.Sure(s.Text, s.Pwsh, at.Env)
			meet(in, tests, " (in the script "+s.Path+")")
		}
	}
	at.read = new(line.Reading)
	for _, x := range e.read(a, at) {
		add(x)
	}
	if x := e.lists(a, at); x != nil {
		add(*x)
	}
	if x := e.sends(a, at); x != nil {
		add(*x)
	}
	return out
}

// scripts gives the scripts that the shell line of the action runs, read by the files door of the place.
func scripts(a *msg.Action, at Place) []line.Script {
	if !shell.Shell(a.Tool) || at.Files == nil {
		return nil
	}
	text := strings.Join(a.Args, " ")
	if shell.Program(a.Tool) == "pwsh" {
		text = line.FromPwsh(text)
	}
	return line.Scripts(text, at.Env, func(p string, max int64) ([]byte, error) { return at.Files.Small(at.Path(p), max) })
}

// shellRules gives the shell rules with the installed pwsh version of install/record. A record it cannot read leaves the
// version unknown, as SH1.1 does.
func (e *Element) shellRules(at Place) shell.Rules {
	r := shell.Rules{}
	if v, err := e.port.Read(InstallName); err == nil {
		r, _ = shell.FromInstall(v)
	}
	r.Env = at.Env
	if at.Files != nil {
		r.Read = at.Files.Read
	}
	return r
}

// switches reads the settings in force in the chat. The error says why there are none: a refusal of the ask instead
// would let the action through (DEC-U84).
func (e *Element) switches(chat string) (map[string]*msg.Settings, error) {
	if e.follow != nil {
		if err := e.follow(); err != nil {
			return nil, sio.NotChecked{Input: SettingsName, Err: err}
		}
	}
	v, err := e.port.Read(SettingsName)
	if err != nil {
		return nil, sio.NotChecked{Input: SettingsName, Err: err}
	}
	if err := v.Need("restart SE: its daemon writes " + SettingsName); err != nil {
		return nil, err
	}
	return settings.InForce(v, chat)
}

// log appends one line of kind about the rule and the action to the element's session: the rule's name, the mark
// (" (warn)" or none), the tool and its arguments. The verdict does not wait on the log: a line the log refuses is
// lost, and log/append marks the gap.
func (e *Element) log(kind, rule, mark string, a *msg.Action) {
	args := quietly(a.Args)
	if rule == private.RuleSend { // the call holds what must not go anywhere
		args = nil
	}
	text := strings.Join(append([]string{rule + mark, a.Tool}, args...), " ")
	_, _ = e.port.Call(LogName, &msg.Log{Session: e.session, Kind: kind, Text: text})
}

// override is the command that switches the sentinel rule name off (DEC-U6).
func override(name string) string {
	return `se cfg set guard.` + name + ` off --why "<why>"`
}
