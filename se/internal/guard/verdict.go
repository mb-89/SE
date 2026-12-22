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
	"fmt"
	"regexp"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/process"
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

// Pattern is one match pattern of the combined list: the rule it belongs to, the command it matches and the cause
// of the verdict.
type Pattern struct {
	Rule  string
	Match string
	Cause string
}

// Element is the sentinel: the sentinel rules of all manifests, their patterns and the port it answers on.
type Element struct {
	port     sio.HubPort
	session  string
	patterns []Pattern
	rules    map[string]resolve.Rule
	files    sio.Files
	follow   func() error
	unless   func(rule, match string) string
}

// Unless gives the element a question it asks before a pattern of a rule refuses: why the pattern does not hold in this
// workspace now, or "". The program answers it for the test runners (tests.direct): se test may not run the language.
func (e *Element) Unless(f func(rule, match string) string) *Element {
	e.unless = f
	return e
}

// WithFiles gives the element the files of its workspace: the rule card.direct-write reads the body file a gh
// write names (TR1). Without them, body files are not judged.
func (e *Element) WithFiles(f sio.Files) *Element {
	e.files = f
	return e
}

// WithSettings gives the element the owner of settings/effective in this process: a rule that matches asks it to look
// at the settings files first, so an edit of se.yaml holds for the next call.
func (e *Element) WithSettings(follow func() error) *Element {
	e.follow = follow
	return e
}

// Join gives the sentinel rules of the manifests ms by name and their patterns in one list, in the order of the
// manifests. The registry has checked each rule already (a name once, a level, a cause for each pattern).
func Join(ms []*resolve.Manifest) (map[string]resolve.Rule, []Pattern) {
	rules := map[string]resolve.Rule{}
	var out []Pattern
	for _, m := range ms {
		for _, r := range m.Sentinel {
			rules[r.Name] = r
			for _, p := range r.Match {
				out = append(out, Pattern{Rule: r.Name, Match: p.Pattern, Cause: p.Cause})
			}
		}
	}
	return rules, out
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
	rules, patterns := Join(ms)
	return &Element{port: port, session: session, patterns: patterns, rules: rules}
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
	found := e.verdicts(a)
	if len(found) == 0 { // no rule to look up
		return []msg.Message{&msg.Verdict{Allow: true, Reason: "no sentinel rule matches the action"}}, nil
	}
	sw, unknown := e.switches(a.Session)
	var blocks, warns, offs []*msg.Verdict
	for _, v := range found {
		if unknown != nil { // the rule's own level holds, and the verdict says that a setting would not
			v.Cause += " (the level of the rule is its default; " + unknown.Error() + ")"
		}
		name := v.Guard
		level, s := e.level(name, sw)
		switch level {
		case resolve.LevelOff:
			from := "default, by se"
			if s != nil {
				from = s.Source + ", by " + s.By
			}
			offs = append(offs, &msg.Verdict{Allow: true, Guard: name, Reason: "sentinel rule " + name + " is off (" + from + ")"})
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
	case len(warns) > 0:
		return []msg.Message{warns[0]}, nil
	}
	return []msg.Message{offs[0]}, nil
}

// level gives the level of the rule name: the setting guard.<name>, else the default of its manifest. A value that
// is no level is block (fail closed, DEC-7d).
func (e *Element) level(name string, sw map[string]*msg.Settings) (string, *msg.Settings) {
	s := sw["guard."+name]
	if s == nil {
		if l := e.rules[name].Level; l != "" {
			return l, nil
		}
		return resolve.LevelBlock, nil
	}
	if v, ok := s.Value.(string); ok && slices.Contains(resolve.Levels(), v) {
		return v, s
	}
	return resolve.LevelBlock, s
}

// verdicts gives the refusals of the rules the action meets, in order: every shell rule that refuses the line (SH1.3),
// then each pattern that a simple command matches, one per rule.
func (e *Element) verdicts(a *msg.Action) []*msg.Verdict {
	var out []*msg.Verdict
	commands := [][]string{append([]string{a.Tool}, a.Args...)}
	if shell.Shell(a.Tool) { // a shell: its line is one or more simple commands
		for _, v := range e.shellRules().CheckAll(a) {
			v.Guard = strings.TrimPrefix(v.Guard, "guard.") // the name the manifest registers
			v.Override = override(v.Guard)
			out = append(out, v)
		}
		rs, err := shell.Runs(strings.Join(a.Args, " "), shell.Program(a.Tool) == "pwsh")
		if err != nil {
			return out // the rule shell.unparsed refuses the line
		}
		commands = nil
		for _, r := range rs {
			commands = append(commands, gitConfig(r))
		}
	}
	seen := map[string]bool{}
	for _, c := range commands {
		for _, p := range e.patterns {
			if seen[p.Rule] || !Match(p.Match, c) {
				continue
			}
			if e.unless != nil {
				if why := e.unless(p.Rule, p.Match); why != "" {
					e.log("override", p.Rule, " ("+p.Match+": "+why+")", a)
					continue
				}
			}
			seen[p.Rule] = true
			r := e.rules[p.Rule]
			out = append(out, &msg.Verdict{Allow: false, Cause: p.Cause, Expectation: r.Expectation,
				Remedy: r.Remedy, Reason: r.Help, Guard: p.Rule, Override: override(p.Rule)})
		}
	}
	return out
}

// shellRules gives the shell rules with the installed pwsh version of install/record. A record it cannot read leaves the
// version unknown, as SH1.1 does.
func (e *Element) shellRules() shell.Rules {
	v, err := e.port.Read(InstallName)
	if err != nil {
		r := shell.Rules{}
		if e.files != nil {
			r.Read = e.files.Read
		}
		return r
	}
	r, _ := shell.FromInstall(v)
	if e.files != nil {
		r.Read = e.files.Read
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
	text := strings.Join(append([]string{rule + mark, a.Tool}, a.Args...), " ")
	_, _ = e.port.Call(LogName, &msg.Log{Session: e.session, Kind: kind, Text: text})
}

// override is the command that switches the sentinel rule name off (DEC-U6).
func override(name string) string {
	return `se cfg set guard.` + name + ` off --why "<why>"`
}

// Match says whether the simple command args is the command the match m names (blocklist/1 of
// se/internal/checks/blocklist.go, ported): the program, then the first word as the first argument that is no
// option (git's subcommand after git's own options), then each later word in order anywhere after it. `-c <key>`
// after git is a setting git gets for the one command (-c or --config-env).
func Match(m string, args []string) bool {
	words := strings.Fields(m)
	if len(words) == 0 || len(args) == 0 || shell.Program(args[0]) != words[0] {
		return false
	}
	rest, words := args[1:], words[1:]
	if shell.Program(args[0]) == "git" {
		sub, after, configs := gitSub(rest)
		for len(words) > 1 && words[0] == "-c" {
			if !configured(words[1], configs) {
				return false
			}
			words = words[2:]
		}
		rest = after
		if sub != "" {
			rest = append([]string{sub}, after...)
		}
	}
	if len(words) > 0 && !special(words[0]) {
		i := slices.IndexFunc(rest, func(a string) bool { return !strings.HasPrefix(a, "-") })
		if i < 0 || !strings.EqualFold(rest[i], words[0]) {
			return false
		}
		rest, words = rest[i+1:], words[1:]
	}
	for _, w := range words {
		i := slices.IndexFunc(rest, func(a string) bool { return wordIs(w, a) })
		if i < 0 {
			return false
		}
		rest = rest[i+1:]
	}
	return true
}

// gitConfig gives the words of r, with git's settings from the variables in force as -c options after git: each
// GIT_CONFIG_KEY_<n> and each key of GIT_CONFIG_PARAMETERS (ported from the old guard, PS3.7).
func gitConfig(r shell.Run) []string {
	if len(r.Words) == 0 || shell.Program(r.Words[0]) != "git" {
		return r.Words
	}
	var keys []string
	for n, v := range r.Vars {
		switch {
		case strings.HasPrefix(n, "GIT_CONFIG_KEY_"):
			keys = append(keys, v)
		case n == "GIT_CONFIG_PARAMETERS":
			for _, m := range gitParams.FindAllStringSubmatch(v, -1) {
				keys = append(keys, m[1])
			}
		}
	}
	if len(keys) == 0 {
		return r.Words
	}
	slices.Sort(keys)
	out := []string{r.Words[0]}
	for _, k := range keys {
		out = append(out, "-c", k+"=")
	}
	return append(out, r.Words[1:]...)
}

// gitParams finds the keys of GIT_CONFIG_PARAMETERS: 'key'='value' pairs.
var gitParams = regexp.MustCompile(`'([^'=]+)'=`)

// special says whether a word of a match is no plain word: an option, `*` or `+*`.
func special(w string) bool { return strings.HasPrefix(w, "-") || w == "*" || w == "+*" }

// wordIs says whether the argument a is the word w of a match: `*` is any argument that is no option, `+*` one that
// starts with +; a long option is also a start of it longer than half of it (git takes a unique start), with or
// without =value; any other word is the same word, case aside.
func wordIs(w, a string) bool {
	switch {
	case w == "*":
		return !strings.HasPrefix(a, "-")
	case w == "+*":
		return strings.HasPrefix(a, "+")
	case strings.HasPrefix(w, "--") && strings.HasPrefix(a, "--"):
		a, _, _ = strings.Cut(a, "=")
		return len(a) > len(w)/2 && strings.HasPrefix(w, a)
	}
	return strings.EqualFold(w, a)
}

// gitValued says whether a global option of git takes the next argument as its value.
func gitValued(a string) bool {
	return slices.Contains([]string{"-C", "-c", "--git-dir", "--work-tree", "--namespace", "--super-prefix",
		"--attr-source"}, a)
}

// gitSub finds the subcommand of git after its global options, the arguments after it, and the settings that -c
// and --config-env give (se/internal/checks/git.go, ported).
func gitSub(args []string) (sub string, rest, configs []string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case gitValued(a) && i+1 < len(args):
			if a == "-c" {
				configs = append(configs, args[i+1])
			}
			i++
		case strings.HasPrefix(a, "-c"):
			configs = append(configs, a[2:])
		case strings.HasPrefix(a, "--config-env="):
			configs = append(configs, strings.TrimPrefix(a, "--config-env="))
		case !strings.HasPrefix(a, "-"):
			return a, args[i+1:], configs
		}
	}
	return "", nil, configs
}

// configured says whether a setting of configs (key=value or key) has the key, case aside.
func configured(key string, configs []string) bool {
	return slices.ContainsFunc(configs, func(c string) bool {
		k, _, _ := strings.Cut(c, "=")
		return strings.EqualFold(k, key)
	})
}
