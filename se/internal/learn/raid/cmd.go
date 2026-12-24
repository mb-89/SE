package raid

// This file is se raid add and se raid close.

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/keep"
	"se/internal/learn/oplog"
	"se/internal/resolve/spelling"
)

const (
	raidTemplate = "se-std/item/raid"
	raidUsage    = `se raid add <risk|assumption|issue|dependency> "<entry>" [--p 1-5 --i 1-5] [--tripwire "<sign>"] [--fallback "<plan>"] [--source "<where>"] [--check "<command>"]`
	closeUsage   = `se raid close <id> --reason "<why>"`
)

// Gate says what the template of an entry does not allow in the text of the file p, and what to do; "" for nothing.
type Gate func(p, text string) (cause, remedy string)

// prefix gives the prefix of the IDs of a type of entry; "" for a type that se raid does not write.
func prefix(kind string) string {
	return map[string]string{"risk": "R", "assumption": "A", "issue": "I", "dependency": "DEP"}[kind]
}

// Raid is `se raid add` and `se raid close` (C09): it writes an entry of the register, a file of its own such as raid/R46.md with
// the next number of its type, or closes one. Only in an SE project: outside one, foreign is the se new that makes the place one
// (state.NewRemedy); "" in an SE project.
func Raid(x sio.IO, args []string, foreign string, gate Gate) cli.Answer {
	switch {
	case foreign != "":
		return cli.Refuse(errid.StateForeign, "foreign project: SE keeps no RAID register here", foreign)
	case len(args) > 0 && args[0] == "add":
		return addRaid(x, args[1:], gate)
	case len(args) > 0 && args[0] == "close":
		return closeRaid(x, args[1:])
	}
	return cli.Refuse(errid.CliUsage, "se raid knows add and close", raidUsage+"; "+closeUsage)
}

// field is a key of the front matter of an entry with its value.
type field struct{ key, value string }

// addRaid writes a new entry, open, with the next number of its type.
func addRaid(x sio.IO, args []string, gate Gate) cli.Answer {
	kind, text, fields, a := parseRaid(x, args)
	if a.Kind != cli.Done {
		return a
	}
	if u := (*unread)(nil); errors.As(oldTable(x.Files), &u) {
		return cli.Refuse(errid.LearnRaidUnread, u.cause, u.remedy+", then se raid add again")
	}
	for { // another session can take the number in between
		names, err := x.Files.List(Folder)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return cli.Fail(errid.StateRead, "cannot give the entry a number ("+err.Error()+")", "check the folder "+Folder+"/, then se raid add again")
		}
		top := 0
		for _, name := range names {
			if n, err := strconv.Atoi(strings.TrimPrefix(strings.TrimSuffix(name, ".md"), prefix(kind))); err == nil {
				top = max(top, n)
			}
		}
		id := prefix(kind) + strconv.Itoa(top+1)
		p := Folder + "/" + id + ".md"
		b, err := entryText(append([]field{{"id", id}, {"template", raidTemplate}, {"type", kind}}, fields...), text)
		if err != nil {
			return cli.Fail(errid.StateWrite, "cannot write the entry ("+err.Error()+")", raidUsage)
		}
		if cause, remedy := gate(p, string(b)); cause != "" {
			return cli.Refuse(errid.LearnRaidEntry, cause, remedy+": "+raidUsage)
		}
		err = keep.Replace(x.Files, p, oplog.ModuleName, nil, b)
		if errors.Is(err, keep.ErrChanged) {
			continue
		}
		if err != nil {
			return cli.Fail(errid.StateWrite, "cannot write "+p+" ("+err.Error()+")", "check "+p+", then se raid add again")
		}
		return cli.Result(id + " added: " + p)
	}
}

// parseRaid reads the type, the text and the options of `se raid add`, or answers the refusal. The source is the caller's chat,
// else the person.
func parseRaid(x sio.IO, args []string) (kind, text string, fields []field, a cli.Answer) {
	refuse := func(cause string) (string, string, []field, cli.Answer) {
		return "", "", nil, cli.Refuse(errid.LearnRaidEntry, cause, raidUsage)
	}
	if len(args) == 0 {
		return refuse("se raid add needs a type and an entry")
	}
	if prefix(args[0]) == "" {
		near := spelling.Closest(args[0], []string{"assumption", "dependency", "issue", "risk"})
		return "", "", nil, cli.Refuse(errid.LearnRaidEntry, "se raid adds no "+args[0], "use "+strings.Join(near, " or "))
	}
	keys := map[string]string{"--p": "probability", "--i": "impact", "--tripwire": "tripwire", "--fallback": "fallback", "--source": "from", "--check": "check"}
	said := map[string]string{}
	var words []string
	for i := 1; i < len(args); i++ {
		name, value, eq := strings.Cut(args[i], "=")
		key := keys[name]
		switch {
		case key == "" && strings.HasPrefix(args[i], "-"):
			return refuse("unknown option " + name)
		case key == "":
			words = append(words, args[i])
			continue
		case eq: // --p=3
		case i+1 == len(args):
			return refuse(name + " needs a value")
		default:
			i++
			value = args[i]
		}
		said[key] = strings.Join(strings.Fields(value), " ")
	}
	if text = strings.TrimSpace(keep.LF(strings.Join(words, " "))); text == "" {
		return refuse("the entry has no text")
	}
	said["from"], said["state"] = cmp.Or(said["from"], source(x)), "open"
	for _, key := range []string{"probability", "impact", "state", "from", "tripwire", "fallback", "check"} {
		if v := said[key]; v != "" {
			fields = append(fields, field{key, v})
		}
	}
	return args[0], text, fields, cli.Result("")
}

// source names the caller: its chat, or the session that started it, else the person.
func source(x sio.IO) string {
	if s := x.Harness.Starter(x.Env); s != "" {
		return "chat " + s
	}
	return x.Harness.Caller(x.Env).Said()
}

// entryText gives the file of an entry: its fields as front matter, then its text. A number stays one.
func entryText(fields []field, text string) ([]byte, error) {
	m := &yaml.Node{Kind: yaml.MappingNode}
	for _, f := range fields {
		v := &yaml.Node{}
		v.SetString(f.value)
		if _, err := strconv.Atoi(f.value); err == nil && slices.Contains([]string{"probability", "impact"}, f.key) {
			v.Tag = "!!int"
		}
		m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: f.key}, v)
	}
	head, err := yaml.Marshal(m)
	return fmt.Appendf(nil, "---\n%s---\n\n%s\n", head, text), err
}

// closeRaid is `se raid close <id> --reason "<why>"` (C09 error 2): the state of the entry says that it is closed, and why. Every
// other line of the file stays. A closed risk is no longer a high risk.
func closeRaid(x sio.IO, args []string) cli.Answer {
	if len(args) != 3 || args[1] != "--reason" || strings.TrimSpace(args[2]) == "" {
		return cli.Refuse(errid.CliUsage, "se raid close takes an id and a reason", closeUsage)
	}
	id, why := args[0], strings.Join(strings.Fields(args[2]), " ")
	entries, err := load(x.Files)
	if u := (*unread)(nil); errors.As(err, &u) {
		return cli.Refuse(errid.LearnRaidUnread, u.cause, u.remedy+", then se raid close again")
	}
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read the register ("+err.Error()+")", "correct it, then se raid close again")
	}
	i := slices.IndexFunc(entries, func(e entry) bool { return e.ID == id })
	if i < 0 {
		ids := make([]string, len(entries))
		for i, e := range entries {
			ids[i] = e.ID
		}
		if len(ids) == 0 {
			return cli.Refuse(errid.LearnRaidUnknown, "no entry "+id+" in "+Folder+"/", "add it with se raid add")
		}
		return cli.Refuse(errid.LearnRaidUnknown, "no entry "+id+" in "+Folder+"/", "use "+strings.Join(spelling.Closest(id, ids), " or "))
	}
	if entries[i].Closed {
		return cli.Refuse(errid.LearnRaidClosed, id+" is closed already", "nothing to do")
	}
	p := entries[i].Path
	by := "write there by hand: state: 'closed: " + strings.ReplaceAll(why, "'", "''") + "'"
	old, err := x.Files.Read(p)
	if err != nil {
		return cli.Fail(errid.StateRead, "cannot read "+p+" ("+err.Error()+")", "run se raid close again")
	}
	f, _ := keep.Cut(old) // load read it
	head, err := keep.Set([]byte(f.Head), [2]string{"state", "closed: " + why})
	if err != nil {
		if l := (keep.Lost{}); errors.As(err, &l) {
			err = l.Below(1)
		}
		return cli.Refuse(errid.StateWrite, "cannot change "+p+" ("+err.Error()+")", by)
	}
	f.Head = string(head)
	if err := keep.Replace(x.Files, p, oplog.ModuleName, old, f.Bytes()); err != nil {
		return cli.Fail(errid.StateWrite, "cannot write "+p+" ("+err.Error()+")", "run se raid close again, or "+by)
	}
	return cli.Result(id + " closed")
}
