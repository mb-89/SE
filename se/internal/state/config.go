package state

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/learn"
)

// Config is `se config` (C04) for the caller the harness names (C39): `set` and `reset` from the agent's shell call
// are refused with the command for the person; the chat is the caller's.
func Config(x sio.IO, schema Schema, args []string) cli.Answer {
	c := x.Harness.Caller(x.Env)
	if len(args) > 0 && Changes(args[0]) && c.By == "agent" {
		return cli.Refuse(PersonOnly(args))
	}
	return config(x, schema, c.Chat, "cli", "se config "+cli.Join(args), args)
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
	return config(x, schema, ev.Chat, "prompt", "/se-config "+ev.Args, cli.Fields(ev.Args))
}

// Changes says whether the verb of `se config` changes a setting: only the person does that (C04).
func Changes(verb string) bool { return verb == "set" || verb == "reset" }

// PersonOnly is the refusal of `se config set` or `reset` from a tool call (C04 error 2): the remedy is the command
// for the person to type. args start with the verb.
func PersonOnly(args []string) (cause, remedy string) {
	return "only the person changes settings: type /se-config " + cli.Join(args), "/se-config " + cli.Join(args)
}

// config runs `set`, `reset` or `show` for the chat; source and op name it in the op log (C06).
func config(x sio.IO, schema Schema, chat, source, op string, args []string) cli.Answer {
	switch {
	case len(args) == 1 && args[0] == "show":
		return show(x, schema, chat)
	case len(args) == 2 && args[0] == "show" && !strings.HasPrefix(args[1], "-"):
		return showKey(x, schema, chat, args[1])
	case len(args) > 0 && args[0] == "set":
		return set(x, schema, chat, source, op, args[1:])
	case len(args) > 0 && args[0] == "reset":
		return reset(x, schema, chat, source, op, args[1:])
	}
	switch {
	case len(args) == 0:
		return cli.Refuse("no verb", "show, set <key> <value> or reset <key>")
	case args[0] == "show" && strings.HasPrefix(args[1], "-"):
		return cli.Refuse("unknown option "+args[1]+" for show", "show, with nothing after it")
	case args[0] == "show":
		return cli.Refuse("unknown word "+args[1]+" after show", "show, with nothing after it")
	}
	return cli.Refuse("unknown verb "+args[0], "show, set <key> <value> or reset <key>")
}

// set is `set <key> <value> [--project --reason <why>]` (C33): in an SE project only (C13), it writes the chat
// file, or se.toml and commits it with the reason, and logs the write with the file's hash (C04, C06).
func set(x sio.IO, schema Schema, chat, source, op string, args []string) cli.Answer {
	if Mode(x) != "SE" {
		return Foreign(x, "SE keeps no settings here", "")
	}
	var words []string
	project, reason := false, ""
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
	usage := "/se-config set <key> <value> [--project --reason \"why\"]"
	if len(words) != 2 {
		return cli.Refuse("set takes a key and a value", usage)
	}
	key, text := words[0], words[1]
	v, err := schema.parse(key, text)
	if err == nil {
		text = fmt.Sprint(v)
	}
	switch {
	case err != nil && schema[key] == nil:
		return cli.Refuse(err.Error(), schema.nearest(key, text))
	case err != nil:
		return cli.Refuse(err.Error(), usage)
	case project && reason == "":
		return cli.Refuse("a project setting needs a reason", "/se-config set "+key+" "+text+" --project --reason \"why\"")
	case !project && chatPath(chat) == "":
		return cli.Refuse("no chat to set it for", "/se-config set "+key+" "+text+" --project --reason \"why\"")
	}
	if project {
		if cause, fix, ok := onDefault(x.Git); ok {
			return cli.Refuse(cause, fix+", then type the command again")
		}
	}
	scope, p, done := "chat", chatPath(chat), "set for this chat"
	if project {
		scope, p, done = "project", projectFile, "set for the project; committed"
	}
	l, refused := layerFor(x, schema, scope, chat)
	if refused != nil {
		return *refused
	}
	data, whole := schema.set(l.data, key, text)
	if bytes.Equal(data, l.data) {
		return cli.Result("already set; nothing changed")
	}
	var warn []cli.Note
	if whole != "" {
		warn = append(warn, cli.Note{Cause: p + " was written whole: " + whole + ", so its comments and layout are gone",
			Remedy: "write the keys of " + p + " as dotted keys, then set them again"})
	}
	var trailers sio.Trailers
	if project {
		trailers = sio.Trailers{{Key: "SE-Setting", Value: key + "=" + text}, {Key: "SE-Reason", Value: reason}}
	}
	return store(x, p, data, trailers, "settings: "+key+" = "+text, source, op, done, warn)
}

// reset is `reset <key>` (C33): in an SE project only (C13), it removes the key from the chat layer, so the
// project value or the default holds again, and logs the write with the file's hash (C04, C06).
func reset(x sio.IO, schema Schema, chat, source, op string, args []string) cli.Answer {
	if Mode(x) != "SE" {
		return Foreign(x, "SE keeps no settings here", "")
	}
	if len(args) != 1 {
		return cli.Refuse("reset takes a key", "/se-config reset <key>")
	}
	key, p := args[0], chatPath(chat)
	switch {
	case schema[key] == nil:
		return cli.Refuse(schema.unknown(key).Error(), "use "+strings.Join(schema.closest(key), " or "))
	case p == "":
		return cli.Refuse("no chat to reset it for", "/se-config set "+key+" <value> --project --reason \"why\"")
	}
	l, refused := layerFor(x, schema, "chat", chat)
	if refused != nil {
		return *refused
	}
	if _, ok := keysOf(l.data)[key]; !ok {
		return cli.Result(key + " is not set for this chat; nothing changed")
	}
	return store(x, p, schema.unset(l.data, key), nil, "", source, op, "reset for this chat", nil)
}

// layerFor reads the layer of the scope for a change (the chat layer: of the chat). A layer SE cannot read gives
// the answer to return.
func layerFor(x sio.IO, schema Schema, scope, chat string) (layer, *cli.Answer) {
	l, err := read(x, scope, projectFile)
	if scope == "chat" {
		l, err = chatLayer(x, schema, chat)
	}
	p := l.path
	var nw Newer
	var nt notTOML
	var a cli.Answer
	switch {
	case errors.As(err, &nw):
		a = cli.Refuse(nw.Refusal())
	case errors.As(err, &nt):
		a = cli.Refuse(nt.Refusal())
	case err != nil:
		a = cli.Fail("cannot read "+p+" ("+err.Error()+")", "type the command again")
	default:
		return l, nil
	}
	return l, &a
}

// store writes the layer p with data and logs the write with the file's hash (C04, C06). With trailers it commits p alone (a project setting); done names what changed.
func store(x sio.IO, p string, data []byte, trailers sio.Trailers, message, source, op, done string, warn []cli.Note) cli.Answer {
	if err := x.Files.Write(p, data, owner); err != nil {
		return cli.Fail("cannot write "+p+" ("+err.Error()+")", "type the command again")
	}
	details := []string{learn.Hash(p, data)}
	if trailers != nil {
		id, err := x.Git.Commit(message, trailers, []string{p})
		if err != nil {
			found, _ := learn.Log(x, source, op, "not committed", details...)
			a := cli.Fail("cannot commit "+p+" ("+err.Error()+")", "commit "+p+" yourself").Report(found...)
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
	for _, n := range warn {
		a = a.Warn(n.Cause, n.Remedy)
	}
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
		for _, k := range slices.Sorted(maps.Keys(l.keys)) {
			if seen[k] {
				continue
			}
			seen[k] = true
			v, err := s.parse(k, l.keys[k])
			switch {
			case err != nil:
				out = append(out, entry{k, l.keys[k], l.scope, err.Error()})
			case v != s[k]:
				out = append(out, entry{k, fmt.Sprint(v), l.scope, fmt.Sprintf("default %v", s[k])})
			}
		}
	}
	slices.SortFunc(out, func(a, b entry) int { return strings.Compare(a.key, b.key) })
	return out
}

// show is `show` (C33, F36): each setting that differs from its default, with its scope.
func show(x sio.IO, schema Schema, chat string) cli.Answer {
	in := Read(x, schema, chat)
	err := in.err
	var nw Newer
	switch {
	case errors.As(err, &nw):
		return cli.Refuse(nw.Refusal())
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
	for _, e := range flat(err) {
		remedy := "/se-config set <key> <value> sets the layer again"
		if nt, ok := e.(notTOML); ok {
			_, remedy = nt.Refusal()
		}
		a = a.Warn(e.Error(), remedy)
	}
	return in.Tell(a)
}

// showKey is `show <key>`: the value of the key in force and its scope.
func showKey(x sio.IO, schema Schema, chat, key string) cli.Answer {
	if _, ok := schema[key]; !ok {
		near := schema.closest(key)
		if len(near) > 3 { // nothing close: show lists the keys
			return cli.Refuse("no setting "+key, "se config show, which lists the keys")
		}
		return cli.Refuse(schema.unknown(key).Error(), "se config show "+strings.Join(near, " or se config show "))
	}
	in := Read(x, schema, chat)
	v, _ := in.Get(key)
	return in.Tell(cli.Result(fmt.Sprintf("%s = %v (%s)", key, v.Value, v.Scope)))
}

// Docs is where SE's documentation is (F2).
const Docs = "https://github.com/mb-89/SE"

// Identity is the line that names SE and its documentation, the first line of the session start (C25 use 1, F2).
const Identity = "SE " + Version + identityTail

// identityTail is the identity line after the version: the session start names the installed release (C01).
const identityTail = ", a systematic engineering agent. Docs: " + Docs

// Start is the session start (C25): the line that names SE, the mode, the state and the next step (C03), the last handover note (F6), the
// project settings that differ from their defaults, each with the date and the reason of the commit that set it
// (C33, F36), and a due retro (E9, F7). In an SE project it logs the SE version and the harness (C06). In a foreign project it says the
// mode and what SE does there (C25 use 3; UC6, Q3): no state and no next step steer the agent away from the
// project's own rules (F13, F14).
func Start(x sio.IO, schema Schema, ev sio.Event) cli.Answer {
	shell := agentShell(x)
	if Mode(x) != "SE" {
		lines := append(shell, "SE "+installedVersion(x)+identityTail)
		if !InRepo(x.Git) { // se new needs a name here
			lines = append(lines, "mode: foreign: not a Git repository; SE writes nothing of its own here",
				"next: se new <name> (starts an SE project in a new folder)")
		} else {
			lines = append(lines, "mode: foreign project: SE follows the house rules and writes nothing of its own here",
				"next: se new (makes it an SE project)")
		}
		return cli.Result(strings.Join(lines, "\n"))
	}
	lines, own := machinery(x)
	lines = append(append(lines, shell...), "SE "+installedVersion(x)+identityTail, "mode: SE")
	st, err := ReadStatus(x)
	if st.Model != nil {
		lines = append(lines, st.Lines()...)
	}
	handover, herr := LastHandover(x.Files)
	if handover != "" && (st.Model == nil || handover != handoverBody(st)) { // a note that only repeats the state is left out
		lines = append(lines, "last handover ("+handoverPath+"):", handover)
	}
	in := Read(x, schema, ev.Chat)
	v := cmp.Or(x.Harness.Version(ev.Chat, ev.Transcript), harnessVersion(x, ev.Dialect), "unknown")
	details := []string{"se_version=" + Version, "harness=" + ev.Dialect, "harness_version=" + v}
	if ev.Transcript != "" {
		details = append(details, learn.TranscriptDetail(ev.Transcript))
	}
	found, _ := learn.Log(x, "hook", "session start", "ok", details...)
	project := in.ls[len(in.ls)-1] // a layer that was skipped has no keys
	if items := changedSettings(x, schema.entries([]layer{project})); len(items) > 0 {
		lines = append(lines, "project settings changed: "+strings.Join(items, "; "))
	}
	every, _ := in.Get("learn.retro_every")
	if n, ok := every.Value.(int); ok {
		if due, err := learn.RetroDue(x, n); err == nil && due {
			lines = append(lines, "retro due: run se retro")
		}
	}
	if ups := install.Upgrades(x); len(ups) > 0 { // C21 use 9
		lines = append(lines, "upgrades: "+strings.Join(ups, ", ")+"; run RUNME setup upgrade")
	}
	found = append(found, osSuite(x)...)
	a := cli.Result(strings.Join(lines, "\n")).Report(append(append(append(found, in.Found()...), st.Found...), own)...)
	if err != nil {
		a = a.Warn("cannot read the state ("+err.Error()+")", "check "+modelPath+", then se state")
	}
	if herr != nil {
		a = a.Warn("cannot read the last handover ("+herr.Error()+")", "give "+handoverPath+" the format line of "+handoverFormat+", or move it away")
	}
	return a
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

// harnessVersion gives the version the harness program answers (`claude --version`: "2.1.341 (Claude Code)"), or
// "": the first start of a chat has no transcript entry yet.
func harnessVersion(x sio.IO, dialect string) string {
	if x.Programs == nil || dialect == "" {
		return ""
	}
	r, err := x.Programs.Run(dialect, []string{"--version"}, "")
	if err != nil || r.Exit != 0 {
		return ""
	}
	if f := strings.Fields(r.Stdout); len(f) > 0 {
		return f[0]
	}
	return ""
}

// installedVersion gives the installed SE release (C01), or the version of this build with no installation.
func installedVersion(x sio.IO) string {
	if v := install.Installed(x); v != "" {
		return v
	}
	return Version
}

// machinery checks SE's own machinery (C25 use 3): the installation against its lockfile and the shell door in each
// harness (C01 installed.verify). It gives the critical lines, said before everything, and the finding se-008 that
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

// machineryRule is SE's rule of its own machinery not in force (C05 se-008).
const machineryRule = "se-008"

// osSuite runs the OS door's suite (E7) on an operating system the installed release was not tested on and gives
// its finding se-009 (C25 use 4, F40); none on a tested one, when its result is kept (E6 keeps the finding), or
// when it cannot run. The work goes on either way.
func osSuite(x sio.IO) []api.Finding {
	if x.OS == nil {
		return nil
	}
	tested := install.TestedOn()
	name, _, err := x.OS.Name()
	if err != nil || slices.Contains(tested, name) || osSuiteKept(x, name) {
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

// osSuiteKept tells whether the result of the OS door's suite on that system is kept: its se-009 (E6). The next
// start does not run the suite again.
func osSuiteKept(x sio.IO, name string) bool {
	r, err := api.Call(x, "E6.open_findings", json.RawMessage(`{"rule": "se-009"}`))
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
	log, _ := x.Git.Log("HEAD")
	var items []string
	for _, e := range es {
		note := e.note
		for _, c := range log {
			if k, _, _ := strings.Cut(c.Trailers.Get("SE-Setting"), "="); k == e.key {
				if c.Trailers.Get("SE-Setting") == e.key+"="+e.text {
					note = "since " + c.Date.UTC().Format("2 Jan") + ", by the person: reason " + c.Trailers.Get("SE-Reason")
				}
				break
			}
		}
		items = append(items, fmt.Sprintf("%s = %s (%s)", e.key, e.text, note))
	}
	return items
}
