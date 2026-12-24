// Package sentinel is the judge of each act (PS3.1): the one part that stands before every action. It
// answers sentinel/check, the verdict on an action of any actor through any door (hook, ACP, shell, page, typed).
//
// Each module brings its sentinel rules in its manifest (ST1.1, DEC-U88): name, help, level, match patterns,
// expectation and remedy. The sentinel joins the rules of all manifests into one list; a new module's rules join it
// with no other change. The shell rules of SH1.1 are rules whose check is code, not a pattern.
//
// A rule has a level: off lets the action through, warning lets it through and tells the agent why, block refuses it.
// The manifest gives the default; the setting sentinel.<name> overrides it. Each refusal, each warning and each
// let-through by a rule that is off is a line in the log.
package sentinel

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/private"
	"se/internal/resolve"
	"se/internal/sentinel/line"
	"se/internal/sentinel/shell"
	"se/internal/settings"
	"se/internal/vc"
)

// The standard names the element uses (contracts.json).
const (
	Name         = "sentinel/check"
	SettingsName = "settings/effective"
	InstallName  = "install/record"
	LogName      = "log/append"
)

// Element is the sentinel: the sentinel rules of all manifests, what they match and the port it answers on.
type Element struct {
	port     sio.HubPort
	session  string
	commands []line.Entry
	writes   []line.Entry
	rules    map[string]resolve.Rule
	follow   func() error
	does     map[string][]resolve.Command // the commands that do the act which the rule judges by hand (ByHand), or its step of tools.replaced
	unless   func(s Step, at Place) string
	instead  func(rule string, words []string, at Place) string
	place    func(a *msg.Action) (Place, func())
	looks    looks
}

// Instead gives the element the line of SE that does what a refused command does, ready to copy, or "". It stands in the remedy of the
// refusal. words are the simple command.
func (e *Element) Instead(f func(rule string, words []string, at Place) string) *Element {
	e.instead = f
	return e
}

// Step is an act by hand that a rule is about to refuse: the entry that it meets, and the commands that do the act,
// each of them alone (none: a rule of no command).
type Step struct {
	line.Entry
	Does []resolve.Command
}

// Unless gives the element a question it asks before a rule refuses: why the act by hand is the way in this workspace now,
// or "". A command that SE cannot run here does not do the act, and a refusal would leave the agent with no way.
func (e *Element) Unless(f func(s Step, at Place) string) *Element {
	e.unless = f
	return e
}

// Place is the place of one call, as the rules of a write and of a push read it: the I/O parts of its project (the
// files, git and the harness), its environment and its folder.
type Place struct {
	sio.IO
	// Release gives the release branch; nil: none.
	Release func() string
	// Adds gives the private files that the commit of the shell line rd adds: a handover (HND1), a retro (F57.h).
	Adds func(rd line.Reading) []line.Entry
	// Home gives the cause and the remedy when the commit of the shell line rd takes a file which SE derived (PS2.4), or "". Both are
	// nil where the hook of a commit looks at its files.
	Home func(rd line.Reading) (cause, remedy string)
	// Document says whether the file p of the SE project at top ("": the project of the call) is a document of SE that se doc
	// patch can change; nil: none is.
	Document func(top, p string) bool
	// Unhooked says that not each hook of SE stands in the repository, so the words of a line are judged in their place.
	Unhooked bool
	// Flow says whether se-flow manages the project; nil: it does not.
	Flow func() bool
	// Private gives the list of the private check, and Repo the Git door of the repository at an absolute folder; nil: what
	// a call sends is not read (send.go).
	Private func() (*private.List, error)
	Repo    func(dir string) sio.VersionControl
	// Late says that git is late, and only the words of the call are judged: what a push sends is not read.
	Late bool
	// Breaks gives what the text breaks that the file p of the project does not break now, of the rules with these IDs, each entry by
	// the ID of its rule; nil: no rule reads a text before it is written.
	Breaks func(p, text string, rules []string) []line.Entry
	// Card says whether the call is on the branch of an issue in a project that se-flow manages; nil: it is not.
	Card func() bool
}

func (p Place) flow() bool { return p.Flow != nil && p.Flow() }

// owns says whether repo, as a command names it, is the repository of the project: "" is that of the folder. Where Git does not
// tell the name of the project's own, each one can be it.
func (p Place) owns(repo string) bool {
	if repo == "" || p.VCS == nil {
		return true
	}
	rs, err := p.VCS.Remotes()
	i := slices.IndexFunc(rs, func(r sio.Remote) bool { return r.Name == "origin" })
	if err != nil || i < 0 {
		return true
	}
	own, ok := nameOf(rs[i].URL)
	named, full := nameOf(repo)
	return !ok || !full || strings.EqualFold(own, named)
}

// nameOf gives OWNER/REPO at the end of HOST/OWNER/REPO or of an address; false for a text without one.
func nameOf(address string) (string, bool) {
	parts := strings.FieldsFunc(strings.TrimSuffix(address, ".git"), func(r rune) bool { return r == '/' || r == ':' })
	if len(parts) < 2 {
		return "", false
	}
	return strings.Join(parts[len(parts)-2:], "/"), true
}

func (p Place) card() bool { return p.Card != nil && p.Card() }

// file reads the file that a command names.
func (p Place) file(name string) ([]byte, error) {
	if p.Files == nil {
		return nil, sio.ErrNotFound
	}
	return p.Files.Read(p.Path(name))
}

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
	home     = "templates.home"
	flowActs = "acts.flow"
	record   = "git.record"
	noVerify = "git.no-verify"
	document = "docs.by-hand"
	unparsed = "shell.unparsed"
	replaced = "tools.replaced"
	flowNew  = "git.flow-new"
)

// plainer is the remedy for a line that the sentinel cannot read.
const plainer = "make several calls of it, or write it to a script file and run that by its path"

// Join gives the sentinel rules of the manifests ms by name, the commands they match and the paths they guard, in the
// order of the manifests. The registry has checked each rule already (a name once, a level, a cause for each
// pattern). The hand steps that the commands of the manifests replace are commands of the rule tools.replaced.
func Join(ms []*resolve.Manifest) (rules map[string]resolve.Rule, commands, writes []line.Entry) {
	rules = map[string]resolve.Rule{}
	entry := func(r resolve.Rule, p resolve.Pattern) line.Entry {
		return line.Entry{Rule: r.Name, Match: p.Pattern, Cause: p.Cause, Remedy: cmp.Or(p.Remedy, r.Remedy), Edits: p.Edits}
	}
	for _, m := range ms {
		for _, r := range m.Rules {
			if len(r.Doors) == 0 { // it looks at what is done already
				continue
			}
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
	does := map[string][]resolve.Command{}
	for _, m := range ms {
		for _, c := range m.Commands {
			if c.ByHand != nil {
				for _, r := range c.ByHand.RefusedBy {
					does[r] = append(does[r], c)
				}
			}
			for _, step := range c.Replaces { // one rule for the steps of every command
				does[replaced+" "+step] = append(does[replaced+" "+step], c)
			}
		}
	}
	return &Element{port: port, session: session, commands: commands, writes: writes, rules: rules, does: does}
}

// Serve makes the element the responder of sentinel/check.
func (e *Element) Serve() (stop func(), err error) {
	return e.port.Answer(Name, e.Check)
}

// Check answers one ask of sentinel/check: a verdict, or a refusal of the ask (Q5). The rung of a reserved act comes first
// (F64), then the shell rules, then each simple command against the patterns. The first rule at block refuses. Else the first rule at warn lets the
// action through and tells why. A rule that is off lets the action through. Each is logged.
// A shell line at which the sentinel breaks is refused: silence would let it through.
func (e *Element) Check(ask msg.Message) (out []msg.Message, err error) {
	a, ok := ask.(*msg.Action)
	if !ok {
		return nil, msg.Refuse(errid.MsgType, fmt.Sprintf("sentinel/check got a %s message", msg.NameOf(ask)),
			"an action message", "send an action on sentinel/check")
	}
	// The hub checks the ask against contracts.cue before this (MSG1.4): an unknown actor never gets here.
	var at Place
	defer func() {
		if !shell.Shell(a.Tool) {
			return
		}
		if broke := recover(); broke != nil {
			out, err = []msg.Message{e.refusal(line.Entry{Rule: unparsed, Cause: fmt.Sprintf("the sentinel broke at this line (%v)", broke), Remedy: plainer}, at)}, nil
		}
	}()
	if e.place != nil {
		p, done := e.place(a)
		defer done()
		at = p
	}
	if a.Tool == sio.GitHook && len(a.Args) > 6 && a.Args[0] == "delete" && at.VCS != nil {
		return e.deletes(a, at), nil
	}
	if a.Tool == sio.GitHook {
		var found []*msg.Verdict
		for _, x := range e.acts(a, at) {
			if x.Line == "" || !e.free(x, a, at) {
				found = append(found, e.refusal(x, at))
			}
		}
		return e.answer(a, found, at), nil
	}
	if a.Act == After {
		return []msg.Message{e.after(a, at)}, nil
	}
	if x := crowded(a, at.Env); x != nil {
		v := e.refusal(*x, at) // no rule read the line, so no level of one lets it through
		v.Override = ""
		e.log("finding", v.Rule, "", a)
		return []msg.Message{v}, nil
	}
	runs := simple(a, at.Env)
	act, err := reserved(a, runs, at)
	if err != nil {
		return nil, err
	}
	found := e.verdicts(a, runs, at)
	if words, _ := line.GitHub(a.Tool, a.Args); words != nil && at.owns(line.Repository(a.Args)) { // a tool of GitHub meets the rules of the command that does the same
		for _, v := range e.standing(a, words, at) {
			if !slices.ContainsFunc(found, func(o *msg.Verdict) bool { return o.Rule == v.Rule }) {
				found = append(found, v)
			}
		}
	}
	if act != nil {
		found = append([]*msg.Verdict{e.refusal(*act, at)}, found...)
	}
	out = e.answer(a, found, at)
	if v, ok := out[0].(*msg.Verdict); ok && v.Allow {
		e.before(a, runs, at)
	}
	return out, nil
}

// answer gives the one verdict of the refusals found, each at the level of its rule, and logs them.
func (e *Element) answer(a *msg.Action, found []*msg.Verdict, at Place) []msg.Message {
	if len(found) == 0 { // no rule to look up
		return []msg.Message{&msg.Verdict{Allow: true, Reason: "no sentinel rule matches the action"}}
	}
	sw, unknown := e.switches(a.Session)
	return e.answerBy(a, found, at, sw, unknown)
}

// answerBy is answer with the settings sw of the rules; unknown says why there are none.
func (e *Element) answerBy(a *msg.Action, found []*msg.Verdict, at Place, sw map[string]*msg.Settings, unknown error) []msg.Message {
	var blocks, warns, offs []*msg.Verdict
	for _, v := range found {
		if unknown != nil { // the rule's own level holds, and the verdict says that a setting would not
			v.Cause += " (the level of the rule is its default; " + unknown.Error() + ")"
		}
		name := v.Rule
		level, s := e.level(name, sw, at)
		switch level {
		case resolve.LevelOff:
			from := "default, by se"
			if s != nil {
				if from = s.Source; s.By != s.Source { // a source as the setter: SE does not know who wrote the file
					from += ", by " + s.By
				}
			}
			offs = append(offs, &msg.Verdict{Allow: true, Rule: name, Reason: "sentinel rule " + name + " is off (" + from + ")"})
		case resolve.LevelBlock:
			blocks = append(blocks, v)
		default:
			v.Allow = true
			v.Reason = fmt.Sprintf("sentinel rule %s warns and lets the action through: %s. Expected: %s. Remedy: %s.",
				name, v.Cause, v.Expectation, v.Remedy)
			warns = append(warns, v)
		}
	}
	for _, v := range blocks { // each refusal of the line has its log line (SH1.3 G3)
		e.log("finding", v.Rule, "", a)
	}
	for _, v := range offs {
		e.log("override", v.Rule, "", a)
	}
	for _, v := range warns {
		e.log("finding", v.Rule, " (warn)", a)
	}
	switch {
	case len(blocks) > 0:
		return []msg.Message{blocks[0]}
	case len(warns) > 0: // one verdict tells every warning
		for _, v := range warns[1:] {
			warns[0].Reason += "\n" + v.Reason
		}
		return []msg.Message{warns[0]}
	}
	return []msg.Message{offs[0]}
}

// level gives the level of the rule name: the setting rule.<id>.level, else the default of its manifest at the place. A
// value that is no level is block (fail closed, DEC-7d).
func (e *Element) level(name string, sw map[string]*msg.Settings, at Place) (string, *msg.Settings) {
	s := sw[api.LevelKey(e.rules[name].ID)]
	if was := sw[api.LevelKey(e.rules[e.rules[name].PartOf].ID)]; was != nil && was.Source != settings.FromDefault && (s == nil || s.Source == settings.FromDefault) {
		s = was
	}
	if f := e.rules[name].Flow; f != nil && f.Level != "" && (s == nil || s.Source == settings.FromDefault) && at.flow() {
		return f.Level, nil
	}
	if s == nil {
		return cmp.Or(e.rules[name].Level, resolve.LevelBlock), nil
	}
	if v, ok := s.Value.(string); ok && slices.Contains(settings.Levels(), v) {
		return v, s
	}
	return resolve.LevelBlock, s
}

// refusal gives the verdict of the entry x that the action meets at the place.
func (e *Element) refusal(x line.Entry, at Place) *msg.Verdict {
	r := e.rules[x.Rule]
	if r.Flow != nil && at.flow() {
		r.Expects, r.Remedy, x.Remedy = r.Flow.Expects, r.Flow.Remedy, ""
	}
	return &msg.Verdict{Allow: false, Cause: x.Cause, Expectation: r.Expects,
		Remedy: cmp.Or(x.Remedy, r.Remedy), Reason: r.Description, Rule: x.Rule, Override: e.override(x.Rule)}
}

// standing gives the refusals of the command words, for which a tool of a GitHub server stands under any name of the server. A push
// is the act itself: its targets are facts, as in a hook of Git.
func (e *Element) standing(a *msg.Action, words []string, at Place) []*msg.Verdict {
	b := *a
	if words[0] != "git" {
		b.Tool, b.Args = "bash", []string{cli.Join(words)}
		return e.verdicts(&b, simple(&b, at.Env), at)
	}
	var out []*msg.Verdict
	for _, w := range words {
		ref, ok := strings.CutPrefix(w, "HEAD:")
		if !ok {
			continue
		}
		if !strings.HasPrefix(ref, "refs/") {
			ref = "refs/heads/" + ref
		}
		b.Tool, b.Args = sio.GitHook, []string{"push", ref}
		for _, x := range e.acts(&b, at) {
			out = append(out, e.refusal(x, at))
		}
	}
	return out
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
// then each pattern that a simple command matches, then what the line reader finds: one per rule.
func (e *Element) verdicts(a *msg.Action, runs []shell.Run, at Place) []*msg.Verdict {
	var out []*msg.Verdict
	seen, free := map[string]bool{}, map[string]bool{} // a rule refuses once, and an act that is free is asked about once
	add := func(x line.Entry) {
		if act := x.Rule + "\n" + x.Match + "\n" + x.Line; !seen[x.Rule] && !free[act] {
			free[act] = e.free(x, a, at)
			if !free[act] {
				seen[x.Rule] = true
				out = append(out, e.refusal(x, at))
			}
		}
	}
	if x := personAct(a, runs, at); x != nil { // first: the agent hears why, and no other rule sends it to another way
		add(*x)
	}
	if shell.Shell(a.Tool) { // a shell: its line is one or more simple commands
		for _, v := range e.shellRules(at).CheckAll(a) {
			v.Override = e.override(v.Rule)
			seen[v.Rule] = true
			out = append(out, v)
		}
	}
	for _, r := range runs {
		for _, c := range e.commands {
			if x, ok := c.Meets(r.Words, r.Vars); ok && !seen[c.Rule] {
				if l := e.ready(a, runs, r, c, at); l != "" {
					x.Remedy = l
				}
				add(x)
			}
		}
		if what, repo := line.Filed(r.Words, r.Vars); what != "" && at.owns(repo) {
			add(line.Entry{Rule: flowNew, Match: "gh", Cause: "gh files the " + what + " past the checks of the flow"})
		}
		if line.Sets(r.Words, vc.YesSection) {
			add(line.Entry{Rule: Reserved, Cause: "only the prompt of SE keeps which yes the person gave here"})
		}
		if line.Unmasks(r.Words, r.Vars) {
			add(line.Entry{Rule: Reserved, Cause: "without the marks of its session " + shell.Program(r.Words[0]) + " takes the agent for the person"})
		}
		if how := line.SkipsHooks(r.Words); how != "" {
			add(line.Entry{Rule: noVerify, Cause: how})
		}
		for _, l := range line.Records(r.Words, r.Line, at.Unhooked) {
			for _, x := range e.acts(&msg.Action{Args: []string{"record", l}}, at) {
				add(x)
			}
		}
	}
	for _, x := range e.read(a, at) {
		add(x)
	}
	if x := e.sends(a, at); x != nil {
		add(*x)
	}
	for _, x := range e.breaks(a, at) {
		add(x)
	}
	return out
}

// breaks gives the new breaks of the text that the edit a writes, of the rules at block. A rule below it speaks after the edit.
func (e *Element) breaks(a *msg.Action, at Place) (out []line.Entry) {
	if a.Text == "" || at.Breaks == nil || len(a.Paths) == 0 {
		return nil
	}
	sw, _ := e.switches(a.Session)
	names := map[string]string{}
	for name, r := range e.rules {
		if slices.Contains(r.Doors, "command") { // it has its reader above, and its level can ask Git
			continue
		}
		if l, _ := e.level(name, sw, at); l == resolve.LevelBlock {
			names[r.ID] = name
		}
	}
	if len(names) == 0 {
		return nil
	}
	p, err := at.Files.Rel(at.Path(a.Paths[0]))
	if err != nil { // a file outside the project, where its rules do not look
		return nil
	}
	for _, x := range at.Breaks(p, a.Text, slices.Sorted(maps.Keys(names))) {
		x.Rule = names[x.Rule]
		out = append(out, x)
	}
	return out
}

// free says whether the act that meets the entry x is the way here: SE cannot do it (Unless). The log says why.
func (e *Element) free(x line.Entry, a *msg.Action, at Place) bool {
	if e.unless == nil {
		return false
	}
	why := e.unless(Step{Entry: x, Does: append(slices.Clone(e.does[x.Rule]), e.does[x.Rule+" "+x.Match]...)}, at)
	if why != "" {
		e.log("override", x.Rule, " ("+x.Match+": "+why+")", a)
	}
	return why != ""
}

// personAct gives the entry for an act that only the person does with the flow tool, or whose mark on GitHub is written by
// hand; nil: none of runs does one.
func personAct(a *msg.Action, runs []shell.Run, at Place) *line.Entry {
	rules := shell.Rules{Read: at.file}
	if !shell.Shell(a.Tool) { // a tool's own words hold its texts, which runs lacks (quietly)
		runs = []shell.Run{{Words: append([]string{a.Tool}, a.Args...)}}
	}
	for _, r := range runs {
		if act := line.PersonAct(r.Words); act != "" {
			return &line.Entry{Rule: flowActs, Cause: act + " in the flow tool is an act of the person"}
		}
		if mark := rules.Blessing(r.Words, r.Line); mark != "" {
			return &line.Entry{Rule: flowActs, Cause: "the command writes " + mark + " on GitHub by hand; it is the yes of the person"}
		}
	}
	return nil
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
	text := strings.Join(append([]string{rule + mark, a.Tool}, quietly(a.Args)...), " ")
	_, _ = e.port.Call(LogName, &msg.Log{Session: e.session, Kind: kind, Text: text})
}

// override is the command that switches the sentinel rule name off (DEC-U6).
func (e *Element) override(name string) string {
	return `/se:cfg set ` + api.LevelKey(e.rules[name].ID) + ` off --why "<why>"`
}
