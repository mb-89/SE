// Package guard is the guard of the process element (PS3.1): it answers guard/check, the verdict on an action of
// any actor through any door (hook, ACP, shell, page, typed). The verdict comes from the shell rules of SH1.1 and
// from the block lists of se/process/guards (blocklist/2). A guard's name, help, expectation and remedy have one
// home: the guards of the manifests (ST1.1). A guard that a setting switches off lets its actions through. Each
// refusal and each let-through by a switched-off guard is a line in the log.
package guard

import (
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/process/guards/shell"
	"se/internal/registry"
	"se/process/guards"
)

// The standard names the element uses (contracts.json).
const (
	Name         = "guard/check"
	SettingsName = "settings/effective"
	InstallName  = "install/record"
	LogName      = "log/append"
)

// Instance is the instance of wiring.yaml that answers guard/check.
const Instance = "process"

// ListFormat is the format of a block list.
const ListFormat = "blocklist/2"

// listsHome is the folder of the block lists in the repository.
const listsHome = "se/process/guards"

// Entry is one entry of a block list: the guard it belongs to, the command it matches and the cause of a refusal.
type Entry struct {
	Guard string `yaml:"guard"`
	Match string `yaml:"match"`
	Cause string `yaml:"cause"`
}

// List is one block list file.
type List struct {
	Format  string  `yaml:"format"`
	Module  string  `yaml:"module"`
	Entries []Entry `yaml:"entries"`
}

// Element is the guard: the block list, the registered guards and the port it answers on.
type Element struct {
	port    sio.HubPort
	session string
	entries []Entry
	guards  map[string]registry.Guard
}

// Load reads the block lists of lists (one <module>.yaml each) and checks each entry against the guards of the
// manifests ms. A list of another format, an entry without match or cause, or an entry whose guard no manifest
// registers is refused with Q5.
func Load(lists fs.FS, ms []*registry.Manifest) ([]Entry, map[string]registry.Guard, error) {
	known := map[string]registry.Guard{}
	for _, m := range ms {
		for _, g := range m.Guards {
			known[g.Name] = g
		}
	}
	files, err := fs.Glob(lists, "*.yaml")
	if err != nil {
		return nil, nil, err
	}
	var out []Entry
	for _, f := range files {
		where := listsHome + "/" + f
		data, err := fs.ReadFile(lists, f)
		if err != nil {
			return nil, nil, err
		}
		var l List
		dec := yaml.NewDecoder(strings.NewReader(string(data)))
		dec.KnownFields(true)
		if err := dec.Decode(&l); err != nil {
			return nil, nil, refuseList(where, err.Error())
		}
		if l.Format != ListFormat {
			return nil, nil, refuseList(where, fmt.Sprintf("its format is %q, not %s", l.Format, ListFormat))
		}
		for i, e := range l.Entries {
			switch {
			case strings.TrimSpace(e.Match) == "" || strings.TrimSpace(e.Cause) == "":
				return nil, nil, refuseList(where, fmt.Sprintf("entry %d has no match or no cause", i+1))
			case known[e.Guard].Name == "":
				return nil, nil, refuseList(where, fmt.Sprintf("entry %d names the guard %q, which no manifest "+
					"registers", i+1, e.Guard))
			}
			out = append(out, e)
		}
	}
	return out, known, nil
}

// refuseList is the refusal of a block list that cannot be used.
func refuseList(where, cause string) *msg.Refusal {
	return &msg.Refusal{Cause: "the block list " + where + " cannot be used: " + cause,
		Expectation: "a list of format " + ListFormat + " whose entries each have a registered guard, a match and " +
			"a cause (se/internal/guard/verdict.go)",
		Remedy: "fix the list, or register the guard in the guards of a manifest"}
}

// New gives the element on port with the built-in block lists and manifests. session is the element's own log
// session (LOG1.1: the process gives its session).
func New(port sio.HubPort, session string) (*Element, error) {
	fsys, _ := registry.Builtin()
	ms, err := registry.Load(fsys, ".")
	if err != nil {
		return nil, err
	}
	entries, known, err := Load(guards.Lists, ms)
	if err != nil {
		return nil, err
	}
	return &Element{port: port, session: session, entries: entries, guards: known}, nil
}

// Serve makes the element the responder of guard/check.
func (e *Element) Serve() (stop func(), err error) {
	return e.port.Answer(Name, e.Check)
}

// Check answers one ask of guard/check: a verdict, or a refusal of the ask (Q5). The shell rules come first, then
// each simple command against the block list. The first guard that is on refuses; a guard that is off lets the
// action through and the let-through is logged.
func (e *Element) Check(ask msg.Message) ([]msg.Message, error) {
	a, ok := ask.(*msg.Action)
	if !ok {
		return nil, &msg.Refusal{Cause: fmt.Sprintf("guard/check got a %s message", msg.NameOf(ask)),
			Expectation: "an action message", Remedy: "send an action on guard/check"}
	}
	if err := a.Check(); err != nil { // the kit's check of assume refuses an unknown actor before this
		return nil, err
	}
	if a.Act != "" && a.Proof == "" {
		return nil, &msg.Refusal{Cause: "a reserved act without the proof of a person",
			Expectation: "a reserved act carries a page button, a shell prompt or a typed command",
			Remedy:      "press the button on the page, or answer the shell prompt"}
	}
	sw, err := e.switches()
	if err != nil {
		return nil, err
	}
	var offs []*msg.Verdict
	for _, v := range e.verdicts(a) {
		name := v.Guard
		if s := sw["guard."+name]; off(s) {
			offs = append(offs, &msg.Verdict{Allow: true, Guard: name,
				Reason: fmt.Sprintf("guard %s is off (%s, by %s)", name, s.Origin, s.By)})
			continue
		}
		e.log("finding", name, a)
		return []msg.Message{v}, nil
	}
	for _, v := range offs {
		e.log("override", v.Guard, a)
	}
	if len(offs) > 0 {
		return []msg.Message{offs[0]}, nil
	}
	return []msg.Message{&msg.Verdict{Allow: true, Reason: "no guard refuses the action"}}, nil
}

// verdicts gives the refusals of the guards the action meets, in order: the shell rules first (they stop at their
// first refusal), then each entry of the block list that a simple command matches, one per guard.
func (e *Element) verdicts(a *msg.Action) []*msg.Verdict {
	var out []*msg.Verdict
	commands := [][]string{append([]string{a.Tool}, a.Args...)}
	if v := e.rules().Check(a); v != nil { // a shell: its line is one or more simple commands
		if !v.Allow {
			v.Guard = strings.TrimPrefix(v.Guard, "guard.") // the name the manifest registers
			v.Override = override(v.Guard)
			out = append(out, v)
		}
		cs, err := shell.Commands(strings.Join(a.Args, " "), program(a.Tool) == "pwsh")
		if err != nil {
			return out // the rule shell.unparsed refuses the line
		}
		commands = cs
	}
	seen := map[string]bool{}
	for _, c := range commands {
		for _, en := range e.entries {
			if seen[en.Guard] || !Match(en.Match, c) {
				continue
			}
			seen[en.Guard] = true
			g := e.guards[en.Guard]
			out = append(out, &msg.Verdict{Allow: false, Cause: en.Cause, Expectation: g.Expectation,
				Remedy: g.Remedy, Reason: g.Help, Guard: en.Guard, Override: override(en.Guard)})
		}
	}
	return out
}

// rules gives the shell rules with the installed pwsh version of install/record. A record it cannot read leaves the
// version unknown, as SH1.1 does.
func (e *Element) rules() shell.Rules {
	v, err := e.port.Read(InstallName)
	if err != nil {
		return shell.Rules{}
	}
	r, _ := shell.FromInstall(v)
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

// log appends one line of kind about guard and the action to the element's session. The verdict does not wait on
// the log: a line the log refuses is lost, and log/append marks the gap.
func (e *Element) log(kind, guard string, a *msg.Action) {
	text := strings.Join(append([]string{guard, a.Tool}, a.Args...), " ")
	_, _ = e.port.Call(LogName, &msg.Log{Session: e.session, Kind: kind, Text: text})
}

// override is the command that switches the guard name off (DEC-U6).
func override(name string) string {
	return `se cfg set guard.` + name + ` off --why "<why>"`
}

// off says whether a setting switches its guard off: the value off. Any other value, or no setting, is on.
func off(s *msg.Settings) bool {
	if s == nil {
		return false
	}
	switch v := s.Value.(type) {
	case string:
		return v == "off"
	case bool:
		return !v
	}
	return false
}

// program gives the program name of a word: the base name, lower case, without .exe.
func program(w string) string {
	w = strings.ToLower(path.Base(strings.ReplaceAll(w, `\`, "/")))
	return strings.TrimSuffix(w, ".exe")
}

// Match says whether the simple command args is the command the match m names (blocklist/1 of
// se/internal/checks/blocklist.go, ported): the program, then the first word as the first argument that is no
// option (git's subcommand after git's own options), then each later word in order anywhere after it. `-c <key>`
// after git is a setting git gets for the one command (-c or --config-env).
func Match(m string, args []string) bool {
	words := strings.Fields(m)
	if len(words) == 0 || len(args) == 0 || program(args[0]) != words[0] {
		return false
	}
	rest, words := args[1:], words[1:]
	if program(args[0]) == "git" {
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
