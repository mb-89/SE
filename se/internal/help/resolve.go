package help

// This file is EX1.2 and EX1.3: help answers where a value comes from (F8.g). se help <name> with a setting key or a
// template field path gets one line: the name, the value and one source label. The details are one click away: the
// link to the key's help entry or to the entry of the template that set the field, and se cfg get <key> for who set
// a setting and why.

import (
	"cmp"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/format"

	"se/internal/api"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/resolve/spelling"
	"se/internal/sedoc"
	"se/internal/settings"
	"se/std"
)

// SettingsName is the value of the effective settings that help reads (the wiring, help.settings).
const SettingsName = settings.Name

// label gives the one-word source label of a source of settings/effective.
func label(source string) string {
	switch source {
	case settings.FromProject:
		return settings.ProjectFile
	case settings.FromSession:
		return "chat"
	}
	return source
}

// SettingsOf gives the settings of the project from a value of settings/effective. Help keeps no copy (DEC-U46), and an
// ask names no chat, so a chat's own value is left out.
func SettingsOf(v sio.Value, chat string) ([]*msg.Settings, error) {
	var out []*msg.Settings
	for _, m := range v.Messages {
		s, ok := m.(*msg.Settings)
		if !ok {
			return nil, msg.Refuse(errid.MsgType, fmt.Sprintf("%s holds a %s, not a settings message", SettingsName,
				msg.NameOf(m)), SettingsName+" holds settings messages",
				"check the writer of "+SettingsName)
		}
		if s.Session != "" && s.Session != chat {
			continue
		}
		if i := slices.IndexFunc(out, func(x *msg.Settings) bool { return x.Key == s.Key }); i >= 0 {
			out[i] = s // the value of the chat comes after the one of the project
		} else {
			out = append(out, s)
		}
	}
	return out, nil
}

// ReadSettings reads one settings message from its bytes. A newer major version is refused with Q5.
func ReadSettings(data []byte) (*msg.Settings, error) {
	s := &msg.Settings{}
	if err := msg.DecodeInto(data, s); err != nil {
		return nil, err
	}
	return s, nil
}

// Resolve answers a question that names a setting key or a template field (EX1.3 bless: se help <name>). It says
// false for any other question; EX1.1's search answers that. The rule for a dotted word, in this order: a setting key
// is a setting; a help entry's topic is that entry; a first part that names a template of ts is a field; a first part
// of a setting key is a mistyped setting; else the near keys and fields, if any.
func Resolve(ss []*msg.Settings, es []Entry, ts Templates, question string) (*msg.Answer, bool) {
	ws := keysIn(question)
	for _, w := range ws {
		if i := slices.IndexFunc(ss, func(s *msg.Settings) bool { return s.Key == w }); i >= 0 {
			return value(ss[i], es), true
		}
	}
	keys, firsts := names(ss, ts)
	for _, w := range ws {
		if slices.ContainsFunc(es, func(e Entry) bool { return strings.EqualFold(e.Topic, api.RuleID(w)) }) {
			continue
		}
		first, rest, _ := strings.Cut(w, ".")
		if t := ts.Get(first); t != nil {
			if a := field(t, rest); a != nil {
				return a, true
			}
			return closest("field "+rest+" in the template "+t.Def()+" ("+w+")", settings.Closest(fieldsOf(t), w)), true
		}
		if firsts[first] {
			return closest("setting "+w, settings.Closest(keys, w)), true
		}
		if near := spelling.Near(w, keys); len(near) > 0 {
			return closest("setting or template field "+w, near), true
		}
	}
	return nil, false
}

// names gives every setting key and every <template>.<field> name, and the first parts of the setting keys.
func names(ss []*msg.Settings, ts Templates) ([]string, map[string]bool) {
	var keys []string
	firsts := map[string]bool{}
	for _, s := range ss {
		keys = append(keys, s.Key)
		firsts[strings.SplitN(s.Key, ".", 2)[0]] = true
	}
	for _, n := range ts.Names() {
		keys = append(keys, fieldsOf(ts.Get(n))...)
	}
	return keys, firsts
}

// closest answers an unknown key or field, what, with the closest names, if any is close.
func closest(what string, near []string) *msg.Answer {
	if len(near) == 0 {
		return &msg.Answer{Text: "no " + what + ", and no name is close to it"}
	}
	return &msg.Answer{Lines: near, Text: "no " + what + "; the closest follow (se help <name> resolves one)"}
}

// value is the answer for one setting: one line, the link to its help entry, the command for who and why, and the
// text of its entry, so the link leads to it (EX1.3 bless).
func value(s *msg.Settings, es []Entry) *msg.Answer {
	v := cmp.Or(fmt.Sprint(s.Value), `""`)
	lines := []string{"se cfg get " + s.Key + " shows who set it and why; help runs nothing"}
	for _, e := range es {
		if e.Kind == "parameter" && e.Topic == s.Key || e.Kind == "rule" && api.LevelKey(e.Topic) == s.Key {
			lines = append(lines, e.Text)
		}
	}
	return &msg.Answer{Text: fmt.Sprintf("%s: %s, source: %s", s.Key, v, label(s.Source)),
		Link: "se help " + s.Key, Lines: lines}
}

// field answers a field path of template t: its value in the merged template and the template that set its top
// field, named in the link. It gives nil for no such field.
func field(t *sedoc.Template, path string) *msg.Answer {
	parts := strings.Split(path, ".")
	v, ok := t.Schema(), true
	for _, p := range parts {
		if v, ok = child(v, p); !ok {
			return nil
		}
	}
	src := cmp.Or(t.Source(parts[0]), t.Def())
	return &msg.Answer{
		Text: fmt.Sprintf("%s.%s: %s, source: template", strings.ToLower(t.Def()), path, oneLine(v)),
		Link: "se help " + strings.ToLower(src) + " template"}
}

// child gives the field name of v, required, optional or regular.
func child(v cue.Value, name string) (cue.Value, bool) {
	it, err := v.Fields(cue.Optional(true))
	if err != nil {
		return cue.Value{}, false
	}
	for it.Next() {
		if it.Selector().Unquoted() == name {
			return it.Value(), true
		}
	}
	return cue.Value{}, false
}

// fieldsOf gives the <template>.<field> names of the top-level fields of t.
func fieldsOf(t *sedoc.Template) []string {
	var out []string
	for _, n := range t.Fields() {
		out = append(out, strings.ToLower(t.Def())+"."+n)
	}
	return out
}

// oneLine gives a value as CUE writes it, on one line; a struct longer than 60 characters is cut to {…}.
func oneLine(v cue.Value) string {
	b, err := format.Node(v.Syntax(cue.Final()))
	if err != nil {
		return fmt.Sprint(v)
	}
	s := strings.Join(strings.Fields(string(b)), " ")
	if len(s) > 60 {
		if v.IncompleteKind() == cue.StructKind {
			return "{…}"
		}
		return s[:57] + "…"
	}
	return s
}

// Templates are the templates that an item can name, by the name in lower case (sedoc.Service.ItemTemplates): help has no
// template path of its own.
type Templates map[string]*sedoc.Template

// Get gives the template name, or nil.
func (ts Templates) Get(name string) *sedoc.Template { return ts[strings.ToLower(name)] }

// Names gives the names of the templates, sorted.
func (ts Templates) Names() []string { return slices.Sorted(maps.Keys(ts)) }

// TemplateEntries gives one help entry per template of ts, kind template, topic "<name> template": its help text,
// its parents, its version and its fields, each field set by a parent with that parent.
func TemplateEntries(ts Templates) []Entry {
	var out []Entry
	for _, n := range ts.Names() {
		t := ts.Get(n)
		text, name := t.Doc()+" A step, a command or a form of SE makes such an item; se doc create makes documents only.", strings.ToLower(t.Def())
		for _, start := range []string{t.Def() + " ", "#" + t.Def() + " "} {
			if p, ok := strings.CutPrefix(text, start); ok {
				text = "The template " + t.Def() + " " + p
			}
		}
		var fields []string
		for _, f := range t.Fields() {
			if src := t.Source(f); src != "" && src != t.Def() {
				f += " (from " + src + ")"
			}
			fields = append(fields, f)
		}
		parts := []string{text}
		if len(t.Parents) > 0 {
			parts = append(parts, "Parents: "+strings.Join(t.Parents, ", ")+".")
		}
		parts = append(parts, "Version: "+t.Ref()+".", "Fields: "+strings.Join(fields, ", ")+".",
			"se help "+name+".<field> resolves a field.")
		out = append(out, Entry{Topic: name + " template", Kind: "template", Text: strings.Join(parts, " ")})
	}
	return out
}

// FieldEntries gives one help entry per top-level field of each template of ts, kind field, topic "<template>.<field>": its
// help text, the values that it takes, whether an item must have it, and the template that set it.
func FieldEntries(ts Templates) []Entry {
	var out []Entry
	for _, n := range ts.Names() {
		t := ts.Get(n)
		must := map[string]bool{}
		for _, e := range t.Check(map[string]any{}, sedoc.Complete) {
			must[e.Field()] = true // an empty item lacks what every item must have
		}
		for _, f := range t.Fields() {
			var parts []string
			c, listed := t.Choices(f)
			if c.Doc != "" {
				parts = append(parts, c.Doc)
			}
			if listed && !c.Bool {
				of := "One of: "
				if c.List {
					of = "Each one of: "
				}
				parts = append(parts, of+strings.Join(c.Values, ", ")+".")
			}
			if must[f] {
				parts = append(parts, "Required.")
			}
			if src := t.Source(f); src != "" && src != t.Def() {
				parts = append(parts, "From the template "+src+".")
			}
			out = append(out, Entry{Topic: strings.ToLower(t.Def()) + "." + f, Kind: "field", Text: strings.Join(parts, " "),
				See: []string{strings.ToLower(n) + " template"}})
		}
	}
	return out
}

// key is the form of a key or a field: two or more parts joined by dots, each part a letter first, then letters, digits or
// hyphens.
var key = regexp.MustCompile(`^[a-z][a-z0-9-]*(\.[a-z][a-z0-9-]*)+$`)

// keysIn gives the words of a question that have the form of a key, in lower case, with quotes and end marks cut off.
func keysIn(q string) []string {
	ws := strings.Fields(strings.ToLower(q))
	for i, w := range ws {
		ws[i] = strings.Trim(w, "`'\"?!,;:.()")
	}
	return slices.DeleteFunc(ws, func(w string) bool { return !key.MatchString(w) })
}

// number is the number of a work package in a comment: nothing for a reader.
var number = regexp.MustCompile(` \([A-Z][^)]*\d[^)]*\)`)

// DocumentEntries gives one help entry for each document that se doc create makes, kind document, topic "<name> document":
// what its template says of itself, and the command that makes it. The base form is no document, and neither is the template of an
// item.
func DocumentEntries() []Entry {
	var out []Entry
	_ = fs.WalkDir(std.FS, ".", func(p string, _ fs.DirEntry, err error) error {
		name := path.Dir(p)
		if _, item := sedoc.ItemName(sedoc.Module + "/" + name); err != nil || path.Base(p) != "content.cue" || name == "form" || item {
			return err
		}
		b, err := fs.ReadFile(std.FS, p)
		var says []string
		for l := range strings.Lines(string(b)) {
			l, comment := strings.CutPrefix(strings.TrimSpace(l), "//")
			if !comment {
				break
			}
			says = append(says, strings.TrimSpace(l))
		}
		out = append(out, Entry{Topic: strings.ReplaceAll(path.Base(name), "-", " ") + " document", Kind: "document",
			Text: number.ReplaceAllString(strings.Join(says, " "), "") +
				" se doc create se-std/" + name + " <file.md> --instance '{}' starts one, and its answer names each field."})
		return err
	})
	return out
}
