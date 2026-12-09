package state

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/git"
	"se/internal/learn"
)

// Config is `se config` (C04) for the caller the harness names (C39): `set` from the agent's shell call is refused
// with the command for the person; the chat is the caller's.
func Config(x sio.IO, schema Schema, args []string) cli.Answer {
	c := x.Harness.Caller(x.Env)
	if len(args) > 0 && args[0] == "set" && c.By == "agent" {
		return cli.Refuse(PersonOnly(args[1:]))
	}
	return config(x, schema, c.Chat, "cli", "se config "+cli.Join(args), args)
}

// Typed is the prompt-hook adapter (C33): it applies `/se-config` from a typed-command event, which only the
// person's typed command sends. It splits the arguments into words; it never runs them as shell. A bad command
// is a refusal in the C43 form, which the harness shows to the person (CR-5 D14).
func Typed(x sio.IO, schema Schema, ev sio.Event) cli.Answer {
	if ev.Name != "se-config" {
		return cli.Stub()
	}
	return config(x, schema, ev.Chat, "prompt", "/se-config "+ev.Args, cli.Fields(ev.Args))
}

// PersonOnly is the refusal of `se config set` from a tool call (C04): the command for the person to type.
func PersonOnly(args []string) (cause, remedy string) {
	return "only the person changes settings: type /se-config set " + cli.Join(args), "tell the person the command"
}

// config runs `set` or `show` for the chat; source and op name it in the op log (C06). Not built yet: `reset`.
func config(x sio.IO, schema Schema, chat, source, op string, args []string) cli.Answer {
	switch {
	case len(args) == 1 && args[0] == "show":
		return show(x, schema, chat)
	case len(args) > 0 && args[0] == "set":
		return set(x, schema, chat, source, op, args[1:])
	case len(args) > 0 && args[0] == "reset":
		return cli.Stub()
	}
	cause := "no verb"
	if len(args) > 0 {
		cause = "unknown verb " + args[0]
	}
	return cli.Refuse(cause, "set <key> <value>, show or reset")
}

// set is `set <key> <value> [--project --reason <why>]` (C33): in an SE project only (C13), it writes the chat
// file, or se.toml and commits it with the reason, and logs the write with the file's hash (C04, C06).
func set(x sio.IO, schema Schema, chat, source, op string, args []string) cli.Answer {
	if Mode(x.Files) != "SE" {
		return cli.Refuse("foreign project: SE keeps no settings here", "se new <name> starts an SE project")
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
	l, err := read(x, scope, p)
	var warn []cli.Note
	var nw Newer
	base := l.data
	switch {
	case errors.As(err, &nw):
		return cli.Refuse(nw.Refusal())
	case errors.As(err, new(outside)):
		var n cli.Note
		base, n = restart(x, scope, p, l.data, key)
		warn = append(warn, n)
	case err != nil:
		return cli.Fail("cannot read "+p+" ("+err.Error()+")", "type the command again")
	}
	data, kept := schema.set(base, key, text)
	if err == nil && bytes.Equal(data, l.data) {
		return cli.Result("already set; nothing changed")
	}
	if !kept {
		warn = append(warn, cli.Note{Cause: p + " was written whole: " + key + " sits in an inline table, so its comments and layout are gone",
			Remedy: "write the keys of " + p + " as dotted keys, then set them again"})
	}
	if err := x.Files.Write(p, data, owner); err != nil {
		return cli.Fail("cannot write "+p+" ("+err.Error()+")", "type the command again")
	}
	// set logs its one line itself, with the file's hash (C04, C06); set again, the layer is used again
	details := []string{learn.Hash(p, data)}
	if project {
		trailers := sio.Trailers{{Key: "SE-Setting", Value: key + "=" + text}, {Key: "SE-Reason", Value: reason}}
		id, err := x.Git.Commit("settings: "+key+" = "+text, trailers, []string{p})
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
	return a.Report(found...).Report(api.Closed(outsideRule, p))
}

// restart gives the file a layer changed outside se config starts again from (C04 error 5): the project layer as
// at HEAD, the chat layer empty. The note names the dropped change, the key being set left out.
func restart(x sio.IO, scope, p string, data []byte, key string) ([]byte, cli.Note) {
	var base []byte
	if scope == "project" {
		if b, err := x.Git.Show("HEAD", p); err == nil {
			base = b
		}
	}
	keys := keysOf(base)
	hand, dropped := keysOf(data), []string{}
	for _, k := range slices.Sorted(maps.Keys(hand)) {
		if v, ok := keys[k]; k != key && (!ok || v != hand[k]) {
			dropped = append(dropped, k+" = "+hand[k])
		}
	}
	for _, k := range slices.Sorted(maps.Keys(keys)) {
		if _, ok := hand[k]; k != key && !ok {
			dropped = append(dropped, "the removal of "+k)
		}
	}
	cause := "dropped a change to " + p + " made outside se config"
	if len(dropped) > 0 {
		cause += ": " + strings.Join(dropped, ", ")
	}
	return base, cli.Note{Cause: cause, Remedy: "set again with /se-config set what you want to keep"}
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
	a := cli.Result("every setting is at its default")
	if len(lines) > 0 {
		a = cli.Result(strings.Join(lines, "\n"))
	}
	for _, e := range flat(err) {
		a = a.Warn(e.Error(), "/se-config set <key> <value> sets the layer again")
	}
	return in.Tell(a)
}

// Start is the session start (C25): the mode, the state and the next step (C03), the project settings that differ
// from their defaults, each with the date and the reason of the commit that set it (C33, F36), and a due retro
// (E9, F7). In an SE project it logs the SE version and the harness (C06). It names the chat to every later shell
// call of the agent (C39 caller), so an agent's call is told from the person's. In a foreign project it says the
// mode and what the guard does there (C25 use 3, CR-8 H3; E6): no state and no next step steer the agent away
// from the project's own rules (F13, F14).
func Start(x sio.IO, schema Schema, ev sio.Event) cli.Answer {
	named := x.Harness.SetCaller(ev.Chat, x.Env)
	if Mode(x.Files) != "SE" {
		if _, err := x.Git.Branch(); errors.Is(err, git.ErrNoRepo) { // the guard allows writes here (C29, CR-7 G3)
			return cli.Result("mode: foreign: not a Git repository; SE allows the agent's writes and refuses the shell commands it cannot read")
		}
		return cli.Result("mode: foreign project: SE refuses the agent's writes here until se new; follow the project's own house rules (F13)")
	}
	lines := []string{"mode: SE"}
	st, err := ReadStatus(x)
	if st.Model != nil {
		lines = append(lines, st.Lines()...)
	}
	in := Read(x, schema, ev.Chat)
	v := x.Harness.Version(ev.Chat, ev.Transcript)
	if v == "" {
		v = "unknown"
	}
	details := []string{"se_version=" + Version, "harness=" + ev.Dialect, "harness_version=" + v}
	if ev.Transcript != "" {
		details = append(details, learn.TranscriptDetail(ev.Transcript))
	}
	found, _ := learn.Log(x, "hook", "session start", "ok", append(details, in.Logs()...)...)
	project := in.ls[len(in.ls)-1] // a layer that was skipped has no keys
	if items := changedSettings(x, schema.entries([]layer{project})); len(items) > 0 {
		lines = append(lines, "project settings changed: "+strings.Join(items, "; "))
	}
	every, _ := in.Get("learn.retro_every")
	if n, ok := every.Value.(int); ok {
		if landings, due, err := learn.RetroDue(x, n); err == nil && due {
			lines = append(lines, fmt.Sprintf("a retro is due: %d landings, one retro every %d; run se retro", landings, n))
		}
	}
	a := cli.Result(strings.Join(lines, "\n")).Report(append(append(found, in.Found()...), st.Found...)...)
	if err != nil {
		a = a.Warn("cannot read the state ("+err.Error()+")", "check "+modelPath+", then se state")
	}
	if named != nil {
		a = a.Warn("the agent's shell calls do not name this chat ("+named.Error()+")",
			"start the chat again; until then the guard still refuses se config set from the agent")
	}
	return a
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
