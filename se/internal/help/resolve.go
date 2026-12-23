package help

// This file is EX1.2 and EX1.3: help answers where a value comes from (F8.g). se help <name> with a setting key or a
// template field path gets one line: the name, the value and one source label. The details are one click away: the
// link to the key's help entry or to the entry of the template that set the field, and se cfg get <key> for who set
// a setting and why.

import (
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/format"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/settings"
	"se/internal/templates"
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
func SettingsOf(v sio.Value) ([]*msg.Settings, error) {
	var out []*msg.Settings
	for _, m := range v.Messages {
		s, ok := m.(*msg.Settings)
		if !ok {
			return nil, msg.Refuse(errid.MsgType, fmt.Sprintf("%s holds a %s, not a settings message", SettingsName,
				msg.NameOf(m)), SettingsName+" holds settings messages",
				"check the writer of "+SettingsName)
		}
		if s.Session == "" {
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
func Resolve(ss []*msg.Settings, es []Entry, ts *templates.Set, question string) (*msg.Answer, bool) {
	var ws []string
	for _, w := range tokens(question) {
		if dotted(w) {
			ws = append(ws, w)
		}
	}
	for _, w := range ws {
		if i := slices.IndexFunc(ss, func(s *msg.Settings) bool { return s.Key == w }); i >= 0 {
			return value(ss[i], es), true
		}
	}
	keys, firsts := names(ss, ts)
	for _, w := range ws {
		if slices.ContainsFunc(es, func(e Entry) bool { return strings.EqualFold(e.Topic, w) || strings.EqualFold(e.Topic, guard+w) }) {
			continue
		}
		first, rest, _ := strings.Cut(w, ".")
		if t := ts.Get(first); t != nil {
			if a := field(t, rest); a != nil {
				return a, true
			}
			return closest("field "+rest+" in the template "+t.Name+" ("+w+")", settings.Closest(fieldsOf(t), w)), true
		}
		if firsts[first] {
			return closest("setting "+w, settings.Closest(keys, w)), true
		}
		if near := cli.Near(w, keys); len(near) > 0 {
			return closest("setting or template field "+w, near), true
		}
	}
	return nil, false
}

// names gives every setting key and every <template>.<field> name, and the first parts of the setting keys.
func names(ss []*msg.Settings, ts *templates.Set) ([]string, map[string]bool) {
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
	return &msg.Answer{Lines: near,
		Text: "no " + what + "; the closest follow (se help <name> resolves one)"}
}

// value is the answer for one setting: one line, the link to its help entry, the command for who and why, and the
// text of its entry, so the link leads to it (EX1.3 bless).
func value(s *msg.Settings, es []Entry) *msg.Answer {
	v := fmt.Sprint(s.Value)
	if v == "" {
		v = `""`
	}
	lines := []string{"se cfg get " + s.Key + " shows who set it and why; help runs nothing"}
	for _, e := range es {
		if (e.Kind == "parameter" || e.Kind == "guard") &&
			(e.Topic == s.Key || "guard."+e.Topic == s.Key) {
			lines = append(lines, e.Text)
		}
	}
	return &msg.Answer{Text: fmt.Sprintf("%s: %s, source: %s", s.Key, v, label(s.Source)),
		Link: "se help " + s.Key, Lines: lines}
}

// field answers a field path of template t: its value in the merged template and the template that set its top
// field, named in the link. It gives nil for no such field.
func field(t *templates.Template, path string) *msg.Answer {
	parts := strings.Split(path, ".")
	v, ok := t.Value, true
	for _, p := range parts {
		if v, ok = child(v, p); !ok {
			return nil
		}
	}
	src := t.Source(parts[0])
	if src == "" {
		src = t.Name
	}
	return &msg.Answer{
		Text: fmt.Sprintf("%s.%s: %s, source: template", strings.ToLower(t.Name), path, oneLine(v)),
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
func fieldsOf(t *templates.Template) []string {
	var out []string
	it, err := t.Value.Fields(cue.Optional(true))
	if err != nil {
		return nil
	}
	for it.Next() {
		out = append(out, strings.ToLower(t.Name)+"."+it.Selector().Unquoted())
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

// Templates gives the template set of the one template loader (PS2.1's Load); help has no template path of its own.
// A template with a finding is left out of the set, as Load does; a load with no set at all is refused.
func Templates() (*templates.Set, error) {
	ts, fs := templates.Load(templates.Default())
	if ts == nil {
		cause := "the template loader gave no set"
		if len(fs) > 0 {
			cause += ": " + fs[0].Cause
		}
		return nil, msg.Refuse(errid.HelpTemplates, cause, "a template set that loads",
			"fix the template files the findings name")
	}
	return ts, nil
}

// TemplateEntries gives one help entry per template of ts, kind template, topic "<name> template": its help text,
// its parents, its version and its fields, each field set by a parent with that parent.
func TemplateEntries(ts *templates.Set) []Entry {
	var out []Entry
	for _, n := range ts.Names() {
		t := ts.Get(n)
		var doc []string
		for _, d := range t.Value.Doc() {
			doc = append(doc, strings.TrimSpace(d.Text()))
		}
		text := strings.Join(doc, " ") + " A step, a command or a form of SE makes such an item; se doc create makes documents only."
		if p := strings.TrimPrefix(text, "#"+t.Name+" "); p != text {
			text = "The template " + t.Name + " " + p
		}
		var fields []string
		for _, f := range fieldsOf(t) {
			f = strings.TrimPrefix(f, strings.ToLower(t.Name)+".")
			if src := t.Source(f); src != "" && src != t.Name {
				f += " (from " + src + ")"
			}
			fields = append(fields, f)
		}
		parts := []string{text}
		if len(t.Parents) > 0 {
			parts = append(parts, "Parents: "+strings.Join(t.Parents, ", ")+".")
		}
		parts = append(parts, "Version: "+t.Version+".", "Fields: "+strings.Join(fields, ", ")+".",
			"se help "+strings.ToLower(t.Name)+".<field> resolves a field.")
		out = append(out, Entry{Topic: strings.ToLower(t.Name) + " template", Kind: "template",
			Text: strings.Join(parts, " ")})
	}
	return out
}

// FieldEntries gives one help entry per top-level field of each template of ts, kind field, topic "<template>.<field>": its
// help text, the values that it takes, whether an item must have it, and the template that set it.
func FieldEntries(ts *templates.Set) []Entry {
	var out []Entry
	for _, n := range ts.Names() {
		t := ts.Get(n)
		props, _ := t.Schema["properties"].(map[string]any)
		must, _ := t.Schema["required"].([]any)
		for _, topic := range fieldsOf(t) {
			f := topic[strings.Index(topic, ".")+1:]
			var parts []string
			p, _ := props[f].(map[string]any)
			if d, _ := p["description"].(string); d != "" {
				parts = append(parts, d)
			}
			if vs, _ := p["enum"].([]any); len(vs) > 0 {
				one := make([]string, len(vs))
				for i, v := range vs {
					one[i] = fmt.Sprint(v)
				}
				parts = append(parts, "One of: "+strings.Join(one, ", ")+".")
			}
			if slices.Contains(must, any(f)) {
				parts = append(parts, "Required.")
			}
			if src := t.Source(f); src != "" && src != t.Name {
				parts = append(parts, "From the template "+src+".")
			}
			out = append(out, Entry{Topic: topic, Kind: "field", Text: strings.Join(parts, " "),
				See: []string{strings.ToLower(n) + " template"}})
		}
	}
	return out
}

// tokens gives the words of a question in lower case, with quotes and end marks cut off.
func tokens(q string) []string {
	var out []string
	for _, f := range strings.Fields(strings.ToLower(q)) {
		if w := strings.Trim(f, "`'\"?!,;:.()"); w != "" {
			out = append(out, w)
		}
	}
	return out
}

// dotted says whether w has the form of a key or a field: two or more parts joined by dots, each part a letter
// first, then letters, digits or hyphens.
func dotted(w string) bool {
	parts := strings.Split(w, ".")
	if len(parts) < 2 {
		return false
	}
	for _, p := range parts {
		if p == "" || p[0] < 'a' || p[0] > 'z' || strings.Trim(p, "abcdefghijklmnopqrstuvwxyz0123456789-") != "" {
			return false
		}
	}
	return true
}

// DocumentEntries gives one help entry for each document that se doc create makes, kind document, topic "<name> document":
// what its template says of itself, and the command that makes it. The two bases, form and item, are no documents.
func DocumentEntries() []Entry {
	var out []Entry
	number := regexp.MustCompile(` \([A-Z][^)]*\d[^)]*\)`) // of a work package: nothing for a reader
	_ = fs.WalkDir(std.FS, ".", func(p string, _ fs.DirEntry, err error) error {
		name := path.Dir(p)
		if err != nil || path.Base(p) != "content.cue" || name == "form" || name == "item" {
			return err
		}
		b, err := fs.ReadFile(std.FS, p)
		if err != nil {
			return err
		}
		var says []string
		for l := range strings.Lines(string(b)) {
			l, comment := strings.CutPrefix(strings.TrimSpace(l), "//")
			if !comment {
				break
			}
			says = append(says, strings.TrimSpace(l))
		}
		out = append(out, Entry{Topic: strings.ReplaceAll(path.Base(name), "-", " ") + " document", Kind: "document",
			Text: number.ReplaceAllString(strings.Join(says, " "), "") + " se doc create " + name + " <file.md> --instance '{}' starts one, and its answer names each field."})
		return nil
	})
	return out
}
