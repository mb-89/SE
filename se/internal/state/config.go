package state

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/errid"
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/keep"
	"se/internal/learn"
	"se/internal/process"
	"se/internal/process/foreign"
	"se/internal/settings"
	wstate "se/internal/work/state"
)

// Config is `se config` (C04) for the caller the harness names (C39). An agent changes each setting with it but a wall
// towards the outside (settings.Walls): that one has its question to the person in se cfg set. The chat is the caller's.
func Config(x sio.IO, schema Schema, args []string) cli.Answer {
	c := x.Caller()
	// a shell that names no agent can be one: se cfg set asks there
	if len(args) > 1 && Changes(args[0]) && slices.ContainsFunc(args[1:], func(a string) bool { return slices.Contains(settings.Walls(), a) }) {
		cause, remedy := PersonOnly(args)
		return cli.Refuse(errid.SettingsPersonOnly, cause, remedy)
	}
	return config(x, schema, c.Chat, cmp.Or(c.By, "person"), "cli", "se config "+cli.Join(args), args)
}

// Typed is the prompt-hook adapter (C33): it applies `/se-config` from a typed-command event, which only the
// person's typed command sends. It splits the arguments into words; it never runs them as shell. A bad command
// is a refusal in the C43 form, which the harness shows to the person (CR-5 D14).
func Typed(x sio.IO, schema Schema, ev sio.Event) cli.Answer {
	switch {
	case ev.Name != "se-config" && Mode(x) != "SE":
		return cli.Result("") // the project's own command: outside an SE project SE has nothing to say (CR-9 K1)
	case ev.Name != "se-config":
		return cli.Stub()
	}
	return config(x, schema, ev.Chat, "person", "prompt", "/se-config "+ev.Args, cli.Fields(ev.Args))
}

// Changes says whether the verb of `se config` changes a setting.
func Changes(verb string) bool { return verb == "set" || verb == "reset" }

// PersonOnly is the refusal of `se config set` or `reset` of a wall from a tool call: the remedy is the command that asks the
// person. args start with the verb.
func PersonOnly(args []string) (cause, remedy string) {
	what := "<key> <value>"
	if words, project, _ := setArgs(args[1:]); args[0] == "set" && len(words) == 2 {
		if what = cli.Join(words); project {
			what += " --project"
		}
	}
	remedy = "se cfg set " + what + ` --why "<why>": it asks the person, in a terminal or by a question to send to them`
	return "only the person makes this setting weaker: it opens a way into the outside world", remedy
}

// commandIn names the command for the place that asked: a chat knows /se-config, and a terminal knows se config. A
// remedy names the one that runs there.
func commandIn(source string) string {
	if source == "prompt" {
		return "/se-config"
	}
	return "se config"
}

// config runs `set`, `reset` or `show` for the chat; by is who asks, and source and op name the call in the op log (C06).
func config(x sio.IO, schema Schema, chat, by, source, op string, args []string) cli.Answer {
	verbs := "show, set <key> <value> or reset <key>"
	if err := restore(x, schema, chat); err != nil {
		return cli.Fail(errid.StateWrite, "cannot restore the chat settings ("+err.Error()+")", "type the command again")
	}
	switch {
	case len(args) == 0:
		return cli.Refuse(errid.CliUsage, "no verb", verbs)
	case args[0] == "set":
		return set(x, schema, chat, by, source, op, args[1:])
	case args[0] == "reset":
		return reset(x, schema, chat, by, source, op, args[1:])
	case args[0] != "show":
		return cli.Refuse(errid.CliUsage, "unknown verb "+args[0], verbs)
	case len(args) == 1:
		return show(x, schema, chat, source)
	case len(args) == 2 && !strings.HasPrefix(args[1], "-"):
		return showKey(x, schema, chat, args[1])
	case strings.HasPrefix(args[1], "-"):
		return cli.Refuse(errid.CliUsage, "unknown option "+args[1]+" for show", "show, with nothing after it")
	}
	return cli.Refuse(errid.CliUsage, "unknown word "+args[1]+" after show", "show, with nothing after it")
}

// set is `set <key> <value> [--project --reason <why>]` (C33): in an SE project only (C13), it writes the chat
// file, or se.yaml and commits it with the reason, and logs the write with the file's hash (C04, C06).
func set(x sio.IO, schema Schema, chat, by, source, op string, args []string) cli.Answer {
	if Mode(x) != "SE" {
		return Foreign(x, "SE keeps no settings here", "")
	}
	words, project, reason := setArgs(args)
	me := commandIn(source)
	usage := me + " set <key> <value> [--project --reason \"why\"]"
	if len(words) != 2 {
		return cli.Refuse(errid.CliUsage, "set takes a key and a value", usage)
	}
	key, text := words[0], words[1]
	v, err := schema.parse(key, text)
	if err == nil {
		text = fmt.Sprint(v)
	}
	toProject := me + " set " + key + " " + text + " --project --reason \"why\""
	switch {
	case err != nil && schema[key] == nil:
		if r := settings.NoLevel(errid.Entries(), key, "se config"); r != nil {
			return cli.Refuse(r.ID, r.Cause, r.Remedy)
		}
		return cli.Refuse(errid.SettingsKeyUnknown, err.Error(), schema.nearest(me, key, text))
	case err != nil:
		return cli.Refuse(errid.SettingsValue, err.Error(), usage)
	case project && strings.TrimSpace(reason) == "":
		return cli.Refuse(errid.SettingsNoReason, "a project setting needs a reason", toProject)
	case settings.IsGuard(key) && strings.TrimSpace(reason) == "": // also for the default, as se cfg set has it
		remedy := toProject // a terminal has no chat
		if settings.ChatFile(chat) != "" {
			remedy = me + " set " + key + " " + text + " --reason \"why\""
		}
		return cli.Refuse(errid.SettingsNoReason, "the guard "+key+" needs a reason", remedy)
	case !project && settings.ChatFile(chat) == "":
		return cli.Refuse(errid.SettingsNoChat, "no chat to set it for", toProject)
	}
	scope, p, done := "chat", settings.ChatFile(chat), "set for this chat"
	write, trailers := schema.set, sio.Trailers(nil)
	var warn, fix string // the commit stands on the default branch here, and se push takes none from there
	if project {
		warn, fix, _ = OnDefault(x)
		scope, p, done = "project", projectFile, "set for the project; committed"
		write = schema.setProject
		trailers = sio.Trailers{{Key: "SE-Setting", Value: key + "=" + text}, {Key: trailerReason, Value: reason}}
		chat = "" // the value before is the project's
	}
	was, _ := Read(x, schema, chat).Get(key)
	l, refused := layerFor(x, scope, chat)
	if refused != nil {
		return *refused
	}
	if old, ok := keysOf(l.data)[key]; ok && old == text && (l.whys[key] != "" || !settings.IsGuard(key)) && (!project || committed(x.VCS, p)) {
		return cli.Result("already set; nothing changed")
	}
	at := x.Clock.Now().UTC().Format(time.RFC3339)
	n := settings.Marked(schema.scalar(key, text), strings.TrimSpace(reason), by, settings.WasOf(l.entries[key], key, by, was.Value), at)
	kept := settings.Kept{At: at, By: by, Session: x.Harness.Caller(x.Env).Chat, In: p, Key: key, Why: strings.TrimSpace(reason), Was: was.Value, Value: v, Before: l.data}
	if project {
		kept.Module = keyModules()[key]
	}
	a := onRecord(x, kept, func() cli.Answer {
		data, err := write(l.data, key, n)
		return store(x, p, l.data, data, err, trailers, "settings: "+key+" = "+text, source, op, done)
	})
	if warn != "" {
		a = a.Warn(warn, fix)
	}
	return a
}

// onRecord puts the change on record, then writes it, and says how to take it back.
func onRecord(x sio.IO, k settings.Kept, write func() cli.Answer) cli.Answer {
	no, err := settings.Keep(x.Files, k)
	if err != nil {
		return cli.Fail(errid.SettingsRecord, "SE cannot write down the change of the setting, so it is not made ("+err.Error()+")", "check the folder .se, then type the command again")
	}
	a := write()
	if a.Kind != cli.Done {
		if b, _ := x.Files.Read(k.In); bytes.Equal(b, k.Before) { // else the file has the change, and only its commit failed
			settings.Drop(x.Files, no)
		}
		return a
	}
	a.Result += fmt.Sprintf("; #%d; undo: se cfg undo %d", no, no)
	return a
}

// committed says whether HEAD holds the file as it is: a setting whose commit failed is not set for the project.
func committed(g sio.VersionControl, p string) bool {
	changed, err := g.Changed("HEAD")
	return err == nil && !slices.Contains(changed, p)
}

// setArgs reads the arguments of `set`: its words, --project, and the reason after --reason.
func setArgs(args []string) (words []string, project bool, reason string) {
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--project":
			project = true
		case args[i] == "--reason" && i+1 < len(args):
			i++
			reason = args[i]
		default:
			words = append(words, args[i])
		}
	}
	return words, project, reason
}

// reset is `reset <key>` (C33): in an SE project only (C13), it removes the key from the chat layer, so the
// project value or the default holds again, and logs the write with the file's hash (C04, C06).
func reset(x sio.IO, schema Schema, chat, by, source, op string, args []string) cli.Answer {
	if Mode(x) != "SE" {
		return Foreign(x, "SE keeps no settings here", "")
	}
	if len(args) != 1 {
		return cli.Refuse(errid.CliUsage, "reset takes a key", commandIn(source)+" reset <key>")
	}
	key, p := args[0], settings.ChatFile(chat)
	switch {
	case schema[key] == nil:
		return cli.Refuse(errid.SettingsKeyUnknown, schema.unknown(key).Error(), "use "+strings.Join(schema.closest(key), " or "))
	case p == "":
		return cli.Refuse(errid.SettingsNoChat, "no chat to reset it for", "se config set "+key+" <value> --project --reason \"why\"")
	}
	l, refused := layerFor(x, "chat", chat)
	if refused != nil {
		return *refused
	}
	if _, ok := keysOf(l.data)[key]; !ok {
		return cli.Result(key + " is not set for this chat; nothing changed")
	}
	was, _ := Read(x, schema, chat).Get(key)
	kept := settings.Kept{At: x.Clock.Now().UTC().Format(time.RFC3339), By: by, Session: chat, In: p, Key: key, Why: "reset", Was: was.Value, Before: l.data}
	return onRecord(x, kept, func() cli.Answer {
		data, err := settings.Unset(l.data, key)
		return store(x, p, l.data, data, err, nil, "", source, op, "reset for this chat")
	})
}

// keysOf gives the keys of a settings file as it is, a module's key at the top included; none for a file that is
// no settings YAML.
func keysOf(b []byte) map[string]string {
	keys, _ := settingKeys(b)
	return keys
}

// layerFor reads the layer of the scope for a change (the chat layer: of the chat). A layer SE cannot read gives
// the answer to return: a refusal for a newer format or a file that is no settings YAML, else SE's failure.
func layerFor(x sio.IO, scope, chat string) (layer, *cli.Answer) {
	p := projectFile
	if scope == "chat" {
		p = settings.ChatFile(chat)
	}
	l, err := read(x, scope, p)
	if err == nil {
		return l, nil
	}
	a := unreadable(fmt.Errorf("cannot read %s (%w)", l.path, err), "type the command again")
	return l, &a
}

// store writes the layer p, which was was, with data (err: why there is none) and logs the write with the file's hash (C04, C06). With trailers it commits p alone (a project setting); done names what changed.
func store(x sio.IO, p string, was, data []byte, err error, trailers sio.Trailers, message, source, op, done string) cli.Answer {
	if err == nil {
		err = keep.Replace(x.Files, p, settings.ModuleName, was, data)
	}
	if errors.As(err, &keep.Lost{}) {
		return cli.Refuse(errid.SettingsFileForm, p+": "+err.Error(), "change the setting in "+p+" by hand")
	}
	if err != nil {
		return cli.Fail(errid.StateWrite, "cannot write "+p+" ("+err.Error()+")", "type the command again")
	}
	details := []string{learn.Hash(p, data)}
	if trailers != nil {
		id, err := x.VCS.Commit(message, trailers, []string{p})
		if err != nil {
			found, _ := learn.Log(x, source, op, "not committed", details...)
			a := cli.Fail(errid.VcGit, "cannot commit "+p+" ("+err.Error()+")", "commit "+p+" yourself").Report(found...)
			a.Logged = true
			return a
		}
		details = append(details, "commit="+id)
	}
	a := cli.Result(done + "; logged")
	found, err := learn.Log(x, source, op, "ok", details...)
	if err != nil {
		a = cli.Result(done).Warn("not logged ("+err.Error()+")", "se state")
	}
	a.Logged = true
	return a.Report(found...)
}

// entry is a setting of a layer that differs from its default, or a key the schema does not know.
type entry struct{ key, text, scope, note string }

// entries lists the settings in force that differ from their defaults, by key; each comes from the first layer
// that holds it.
func (s Schema) entries(ls []layer) []entry {
	var out []entry
	seen := map[string]bool{}
	for _, l := range ls {
		for k, text := range l.keys {
			if seen[k] {
				continue
			}
			seen[k] = true
			v, err := s.value(k, text, l.whys[k])
			switch {
			case err != nil:
				out = append(out, entry{k, text, l.scope, err.Error()})
			case v != s[k]:
				out = append(out, entry{k, fmt.Sprint(v), l.scope, fmt.Sprintf("default %v", s[k])})
			}
		}
	}
	slices.SortFunc(out, func(a, b entry) int { return strings.Compare(a.key, b.key) })
	return out
}

// show is `show` (C33, F36): each setting that differs from its default, with its scope.
func show(x sio.IO, schema Schema, chat, source string) cli.Answer {
	in := Read(x, schema, chat)
	var nw Newer
	if errors.As(errors.Join(in.errs...), &nw) {
		id, cause, remedy := nw.Refusal()
		return cli.Refuse(id, cause, remedy)
	}
	var lines []string
	for _, e := range schema.entries(in.ls) {
		lines = append(lines, fmt.Sprintf("%s = %s (%s; %s)", e.key, e.text, e.scope, e.note))
	}
	var keys, rules []string
	for k := range schema {
		id, ok := strings.CutPrefix(k, "rule.")
		switch id, part, _ := strings.Cut(id, "."); {
		case ok && part == "on" && id != "all":
			rules = append(rules, id)
		case ok && part == "level":
		default:
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)
	slices.Sort(rules)
	a := cli.Result("every setting is at its default; the keys: " + strings.Join(keys, ", ") +
		"; rule.<id>.on and rule.<id>.level for the rules " + strings.Join(rules, ", "))
	if len(lines) > 0 {
		a = cli.Result(strings.Join(lines, "\n"))
	}
	for _, e := range in.errs {
		remedy := commandIn(source) + " set <key> <value> sets the layer again"
		if nt, ok := e.(notYAML); ok {
			_, _, remedy = nt.Refusal()
		}
		a = a.Warn(e.Error(), remedy)
	}
	return in.Tell(a)
}

// showKey is `show <key>`: the value of the key in force and its scope.
func showKey(x sio.IO, schema Schema, chat, key string) cli.Answer {
	if _, ok := schema[key]; !ok {
		if r := settings.NoLevel(errid.Entries(), key, "se config"); r != nil {
			return cli.Refuse(r.ID, r.Cause, r.Remedy)
		}
		near := schema.closest(key)
		if len(near) > 3 { // nothing close: show lists the keys
			return cli.Refuse(errid.SettingsKeyUnknown, "no setting "+key, "se config show, which lists the keys")
		}
		return cli.Refuse(errid.SettingsKeyUnknown, schema.unknown(key).Error(), "se config show "+strings.Join(near, " or se config show "))
	}
	in := Read(x, schema, chat)
	v, _ := in.Get(key)
	return in.Tell(cli.Result(fmt.Sprintf("%s = %v (%s)", key, v.Value, v.Scope)))
}

// Start is the session start (C25). SE's status band is SE's identity and shows the state (DEC-U4, DEC-U61), so a
// new or resumed session gets no identity, no mode line and no state (AB5.5). The start gives: a critical line where
// SE cannot run, with its remedy; and the state, the next step and the last handover after a compaction or a clear,
// when the agent lost them (F6). Where no commit may stand, as on the default branch, it says so. The other notes have new owners (AB5.7): upgrades and a due retro show on the band,
// the handover is in se next, and se cfg lists the changed settings (C33).
// In an SE project it logs the SE version and the harness (C06). In a foreign project it says the mode and what SE
// does there (C25 use 3; UC6, Q3), and states the house rules (F13.a): no state and no next step steer the agent away from the project's own rules
// (F13, F14).
func Start(x sio.IO, schema Schema, ev sio.Event) cli.Answer {
	shell := agentShell(x)
	if Mode(x) != "SE" {
		lines := shell
		if !InRepo(x.VCS) { // se new needs a name here
			lines = append(lines, "mode: foreign: not a Git repository; SE writes nothing of its own here",
				cmp.Or(wstate.FlowBelow(x.Files), "next: se new <name> (starts an SE project here when the folder is empty, else in a new folder)"))
		} else {
			lines = append(lines, "mode: foreign project: SE follows the house rules and writes nothing of its own here")
			if empty(x.Files) {
				lines = append(lines, "next: se new (makes it an SE project)")
			} else {
				lines = append(lines, mayJoin) // a next step would lead away from the project's rules
			}
			if Source(ev) != "resume" && !empty(x.Files) { // a chat that goes on has them; an empty folder has none
				rules, err := foreign.Read(x.Files, x.VCS)
				a := cli.Result(strings.Join(append(lines, rules.Text()), "\n"))
				if err != nil {
					a = a.Warn("cannot read all house rules ("+err.Error()+")", "look for them yourself")
				}
				return a
			}
		}
		return cli.Result(strings.Join(lines, "\n"))
	}
	lines, own := machinery(x)
	lines = append(lines, shell...)
	if cause, fix, ok := OnDefault(x); ok { // the guard tells it only with the commit, and se push takes none from there
		lines = append(lines, cause+": before the first commit, "+fix)
	}
	var st Status
	var err, herr, serr error
	switch Source(ev) {
	default: // the agent has its context, or needs none: the start says only that the process cannot be read
		_, err = Model(x.Files, x.VCS)
		if Source(ev) == "resume" { // the machine may have started again since the chat's last turn
			serr = restore(x, schema, ev.Chat)
		}
	case "compact", "clear": // the agent lost its context (F6): the state, and the handover; else se next names it (AB5.7)
		if st, err = ReadStatus(x); st.Model != nil {
			lines = append(lines, st.Lines()...)
		}
		var handover string
		var note []byte
		handover, note, herr = LastHandover(x.Files)
		if handover != "" && (st.Model == nil || handover != handoverBody(st)) { // a note that only repeats the state is left out
			lines = append(lines, "last handover ("+handoverPath+"):", handover)
			tellShown(x.Files, note)
		}
	}
	if u, ok, _ := ReadUnderWay(x.Files); ok && st.Model == nil { // the state says it too
		cause, fix := u.Said()
		lines = append(lines, cause+"; remedy: "+fix)
	}
	v := cmp.Or(x.Harness.Version(x.Env, ev.Chat, ev.Transcript), "unknown")
	details := []string{"se_version=" + Version, "harness=" + ev.Dialect, "harness_version=" + v}
	if ev.Transcript != "" {
		details = append(details, learn.TranscriptDetail(ev.Transcript))
	}
	found, _ := learn.Log(x, "hook", "session start", "ok", details...)
	found = slices.Concat(found, osSuite(x), install.Untested(x))
	a := cli.Result(strings.Join(lines, "\n")).Report(append(append(found, st.Found...), own)...)
	if err != nil {
		a = a.Warn("cannot read the state ("+err.Error()+")", "check "+ModelPath+", then se state")
	}
	if serr != nil {
		a = a.Warn("cannot restore the chat settings ("+serr.Error()+")", "type the /se:cfg set commands of this chat again")
	}
	if herr != nil {
		a = a.Warn("cannot read the last handover ("+herr.Error()+")", "give "+handoverPath+" the format line of "+handoverFormat+", or move it away")
	}
	return a
}

// sizeSaid is there once SE said on this machine that the project goes on with the full process.
const sizeSaid = ".se/size.said.txt"

// SizeNote says once on each machine, at the first start, that the project goes on with the full process though it sets
// no size; "" else. A project with a process of its own has no size.
func SizeNote(x sio.IO) string {
	if Mode(x) != "SE" {
		return ""
	}
	if _, err := x.Files.Read(sizeSaid); err == nil {
		return ""
	}
	if own, err := process.ModelFiles(x.Files); err != nil || len(own) > 0 || !process.GoesOn(x.Files, x.VCS) {
		return ""
	}
	_ = x.Files.Write(sizeSaid, []byte("said\n"), owner) // else the next start says it again
	return "SE: the commits of this project hold steps of the full process, so it goes on with that one; the setting " +
		process.SizeKey + " in " + settings.ProjectFile + ", small or full, decides it"
}

// Source says what started the session: startup, resume, clear or compact.
func Source(ev sio.Event) string {
	var m struct {
		Source string `json:"source"`
	}
	_ = json.Unmarshal(ev.Raw, &m)
	return m.Source
}

// agentShell puts the installed se on the PATH of the agent's shell (C25; the pilots' se calls failed with exit
// 127). Where the harness gives no file for that and se is not on the PATH, it gives the critical line.
func agentShell(x sio.IO) []string {
	if x.Harness == nil || x.Programs == nil || x.Install == "" {
		return nil
	}
	bin := x.Install + "/bin"
	if x.Harness.Path(x.Env, bin) == nil || x.Programs.OnPath("se", x.Env) {
		return nil
	}
	return []string{"critical: se does not run in the agent's shell (not on its PATH); remedy: add " + bin + " to the PATH"}
}

// machinery checks SE's own machinery (C25 use 3): the installation against its lockfile and the shell door in each
// harness (C01 installed.verify). It gives the critical lines, said before everything, and the finding chk-043 that
// keeps them, or the closed finding when the check passes.
func machinery(x sio.IO) ([]string, api.Finding) {
	causes := install.Verify(x)
	if len(causes) == 0 {
		return nil, api.Closed(machineryRule, "installed SE")
	}
	var lines []string
	for _, c := range causes {
		lines = append(lines, "critical: "+c+"; remedy: RUNME setup repair")
	}
	return lines, api.Finding{Rule: machineryRule, Path: "installed SE", Severity: "critical",
		Cause: strings.Join(causes, "; "), Remedy: "RUNME setup repair"}
}

// machineryRule is SE's rule of its own machinery not in force (C05 chk-043).
const machineryRule = string(errid.SetupBroken)

// osSuite runs the OS door's suite (E7) on an operating system of which the installed release was tested on no version, and gives
// its finding chk-044 (C25 use 4, F40); none on a tested one, when its result is kept (E6 keeps the finding), or
// when it cannot run. The work goes on either way.
func osSuite(x sio.IO) []api.Finding {
	if x.OS == nil {
		return nil
	}
	tested := install.TestedOn()
	name, _, err := x.OS.Name()
	// Another version of a tested system gets the warning alone (install.Untested): the suite installs a package, and the start waits for it.
	if err != nil || slices.ContainsFunc(tested, func(s string) bool { return strings.HasPrefix(s, name+" ") }) || osSuiteKept(x, name) {
		return nil
	}
	args, _ := json.Marshal(map[string][]string{"tested_on": tested})
	if f, err := api.Call(x, "E7.os_suite", args); err == nil {
		if f, ok := f.(api.Finding); ok {
			return []api.Finding{f}
		}
	}
	return nil
}

// osSuiteKept tells whether the result of the OS door's suite on that system is kept: its chk-044 (E6). The next
// start does not run the suite again.
func osSuiteKept(x sio.IO, name string) bool {
	r, err := api.Call(x, "E6.open_findings", json.RawMessage(`{"rule": "`+string(errid.TestOs)+`"}`))
	kept, _ := r.([]api.Finding)
	return err == nil && slices.ContainsFunc(kept, func(f api.Finding) bool { return f.Path == "os/"+name })
}

// OffDefault lists the project settings that differ from their defaults, each with the date and the reason of the
// commit that set it (C32, Q9: a release reads the project layer and the defaults only), with the findings of the
// read for the caller to report.
func OffDefault(x sio.IO, schema Schema) ([]string, []api.Finding) {
	in := Read(x, schema, "")
	return changedSettings(x, schema.entries(in.ls)), in.Found()
}

// changedSettings gives each entry with the date and the reason of the commit that set it (C37 log), or with its
// default when no commit of se config set it.
func changedSettings(x sio.IO, es []entry) []string {
	log, _ := x.VCS.Log("HEAD")
	var items []string
	for _, e := range es {
		note := e.note
		for _, c := range log {
			if k, _, _ := strings.Cut(c.Trailers.Get("SE-Setting"), "="); k == e.key {
				if c.Trailers.Get("SE-Setting") == e.key+"="+e.text {
					note = "since " + c.Date.UTC().Format("2 Jan") + ", by the person: reason " + c.Trailers.Get(trailerReason)
				}
				break
			}
		}
		items = append(items, fmt.Sprintf("%s = %s (%s)", e.key, e.text, note))
	}
	return items
}
