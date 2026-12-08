package state

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/learn"
)

// Config is `se config` (C04). `set` from a tool call (SE_CALLER=agent) is refused with the command for the
// person; the chat is SE_CHAT_ID.
func Config(x sio.IO, args []string) cli.Answer {
	if len(args) > 0 && args[0] == "set" && x.Env["SE_CALLER"] == "agent" {
		return cli.Refuse(PersonOnly(args[1:]))
	}
	return config(x, x.Env["SE_CHAT_ID"], "cli", "se config "+cli.Join(args), args)
}

// Typed is the prompt-hook adapter (C33): it applies `/se-config` from a typed-command event, which only the
// person's typed command sends. It splits the arguments into words; it never runs them as shell. A command
// that changes nothing answers why on stdout, so the person reads it in the chat.
func Typed(x sio.IO, ev sio.Event) cli.Answer {
	if ev.Name != "se-config" {
		return cli.Stub
	}
	a := config(x, ev.Chat, "prompt", "/se-config "+ev.Args, cli.Fields(ev.Args))
	if a.Kind == cli.Refusal {
		return cli.Result("nothing changed").Warn(a.Note.Cause, a.Note.Remedy)
	}
	return a
}

// PersonOnly is the refusal of `se config set` from a tool call (C04): the command for the person to type.
func PersonOnly(args []string) (cause, remedy string) {
	return "only the person changes settings: type /se-config set " + cli.Join(args), "tell the person the command"
}

// config runs `set` or `show` for the chat; source and op name it in the op log (C06). Not built yet: `reset`.
func config(x sio.IO, chat, source, op string, args []string) cli.Answer {
	switch {
	case len(args) == 1 && args[0] == "show":
		return show(x, chat)
	case len(args) > 0 && args[0] == "set":
		return set(x, chat, source, op, args[1:])
	}
	return cli.Stub
}

// set is `set <key> <value> [--project --reason <why>]` (C33): it writes the chat file, or se.toml and commits
// it with the reason, and logs the write with the file's hash (C04, C06).
func set(x sio.IO, chat, source, op string, args []string) cli.Answer {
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
	v, err := parse(key, text)
	if err == nil {
		text = fmt.Sprint(v)
	}
	switch {
	case err != nil && defaults[key] == nil:
		return cli.Refuse(err.Error(), "/se-config set "+closest(key)[0]+" "+text)
	case err != nil:
		return cli.Refuse(err.Error(), usage)
	case project && reason == "":
		return cli.Refuse("a project setting needs a reason", "/se-config set "+key+" "+text+" --project --reason \"why\"")
	case project && Mode(x.Files) != "SE":
		return cli.Refuse("this is not an SE project", "/se-config set "+key+" "+text)
	case !project && chatPath(chat) == "":
		return cli.Refuse("no chat to set it for", "/se-config set "+key+" "+text+" --project --reason \"why\"")
	}
	if project {
		if cause, ok := onDefault(x.Git); ok {
			return cli.Refuse(cause, "switch to a work branch (git checkout -b <name>), then type the command again")
		}
	}
	scope, p, done := "chat", chatPath(chat), "set for this chat"
	if project {
		scope, p, done = "project", projectFile, "set for the project; committed"
	}
	l, err := read(x, scope, p)
	var warn []cli.Note
	switch {
	case errors.As(err, new(newer)):
		return cli.Refuse(err.Error(), "run RUNME --upgrade")
	case errors.As(err, new(outside)):
		var n cli.Note
		l.keys, n = restart(x, scope, p, l.data, key)
		warn = append(warn, n)
	case err != nil:
		return cli.Fail("cannot read "+p+" ("+err.Error()+")", "type the command again")
	}
	l.keys[key] = text
	data := render(l.keys)
	if err == nil && bytes.Equal(data, l.data) {
		return cli.Result("already set; nothing changed")
	}
	if err := x.Files.Write(p, data, owner); err != nil {
		return cli.Fail("cannot write "+p+" ("+err.Error()+")", "type the command again")
	}
	details := []string{learn.Hash(p, data)}
	if project {
		trailers := sio.Trailers{{Key: "SE-Setting", Value: key + "=" + text}, {Key: "SE-Reason", Value: reason}}
		id, err := x.Git.Commit("settings: "+key+" = "+text, trailers, []string{p})
		if err != nil {
			_ = learn.Log(x, source, op, "not committed", details...)
			return cli.Fail("cannot commit "+p+" ("+err.Error()+")", "commit "+p+" yourself")
		}
		details = append(details, "commit="+id)
	}
	a := cli.Result(done + "; logged")
	if err := learn.Log(x, source, op, "ok", details...); err != nil {
		a = cli.Result(done).Warn("not logged ("+err.Error()+")", "se state")
	}
	for _, n := range warn {
		a = a.Warn(n.Cause, n.Remedy)
	}
	return a
}

// restart gives the keys a layer changed outside se config starts again from (C04 error 5): the project layer as
// at HEAD, the chat layer empty. The note names the dropped change, the key being set left out.
func restart(x sio.IO, scope, p string, data []byte, key string) (map[string]string, cli.Note) {
	keys := map[string]string{}
	if scope == "project" {
		if b, err := x.Git.Show("HEAD", p); err == nil {
			keys = keysOf(b)
		}
	}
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
	return keys, cli.Note{Cause: cause, Remedy: "set again with /se-config set what you want to keep"}
}

// entry is a setting of a layer that differs from its default, or a key the schema does not know.
type entry struct{ key, text, scope, note string }

// entries lists the settings in force that differ from their defaults, by key; each comes from the first layer
// that holds it.
func entries(ls []layer) []entry {
	var out []entry
	seen := map[string]bool{}
	for _, l := range ls {
		for _, k := range slices.Sorted(maps.Keys(l.keys)) {
			if seen[k] {
				continue
			}
			seen[k] = true
			v, err := parse(k, l.keys[k])
			switch {
			case err != nil:
				out = append(out, entry{k, l.keys[k], l.scope, err.Error()})
			case v != defaults[k]:
				out = append(out, entry{k, fmt.Sprint(v), l.scope, fmt.Sprintf("default %v", defaults[k])})
			}
		}
	}
	slices.SortFunc(out, func(a, b entry) int { return strings.Compare(a.key, b.key) })
	return out
}

// show is `show` (C33, F36): each setting that differs from its default, with its scope.
func show(x sio.IO, chat string) cli.Answer {
	ls, err := layers(x, chat)
	var nw newer
	switch {
	case errors.As(err, &nw):
		return cli.Refuse(nw.format+" is newer than this SE reads", "run RUNME --upgrade")
	case err != nil:
		return cli.Stub // a layer changed outside se config: its critical finding is not built yet
	}
	var lines []string
	for _, e := range entries(ls) {
		lines = append(lines, fmt.Sprintf("%s = %s (%s; %s)", e.key, e.text, e.scope, e.note))
	}
	if len(lines) == 0 {
		return cli.Result("every setting is at its default")
	}
	return cli.Result(strings.Join(lines, "\n"))
}

// Start is the part of the session start built so far (C33, F36): the project settings that differ from their
// defaults, each with the reason of the commit that set it. Not built yet: mode, state and next step (C25); a
// start with no project setting to list answers as not built.
func Start(x sio.IO) cli.Answer {
	l, err := read(x, "project", projectFile)
	if err != nil {
		return cli.Stub
	}
	es := entries([]layer{l})
	if len(es) == 0 {
		return cli.Stub
	}
	log, _ := x.Git.Log("HEAD")
	var items []string
	for _, e := range es {
		note := e.note
		for _, c := range log {
			if k, _, _ := strings.Cut(c.Trailers.Get("SE-Setting"), "="); k == e.key {
				if c.Trailers.Get("SE-Setting") == e.key+"="+e.text {
					note = "by the person: reason " + c.Trailers.Get("SE-Reason")
				}
				break
			}
		}
		items = append(items, fmt.Sprintf("%s = %s (%s)", e.key, e.text, note))
	}
	return cli.Result("project settings changed: " + strings.Join(items, "; "))
}
