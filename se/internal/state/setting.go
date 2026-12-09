package state

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/learn"
)

const (
	projectFile    = "se.toml"
	settingsFormat = "settings/1"
	owner          = "E2 Session and state"
)

// Value is a setting in force and its scope, the layer it comes from: "chat", "project" or "default" (C04).
type Value struct {
	Value any    `json:"value"`
	Scope string `json:"scope"`
}

// Schema is the key schema (C04): each key with its default (a bool, an int or a string), as the element that
// reads it declares it. The caller passes it: SE keeps no schema of its own.
type Schema map[string]any

// NewSchema joins the settings the elements declare.
func NewSchema(parts ...map[string]any) Schema {
	s := Schema{}
	for _, p := range parts {
		maps.Copy(s, p)
	}
	return s
}

// choices are the values of a string key, by the last part of the key.
func choices(key string) []string {
	switch key[strings.LastIndex(key, ".")+1:] {
	case "level":
		return []string{"info", "warning", "error"}
	case "manual":
		return []string{"allow", "refuse"}
	}
	return nil
}

// Layers are the settings layers in force in one chat, read once for a call (C04; the E2 budget of a hook).
type Layers struct {
	schema Schema
	ls     []layer
	err    error
}

// Read reads the layers in force in the chat: the chat layer beats the project layer (se.toml) beats the default.
// A release passes no chat: it reads the project layer and the defaults only (Q9). It writes nothing: what the
// command must report or log is in Found and Details.
func Read(x sio.IO, schema Schema, chat string) Layers {
	ls, err := layers(x, chat)
	return Layers{schema, ls, err}
}

// Found gives the findings se-004 of the layers, to keep or to close (C04 errors 4 and 5).
func (s Layers) Found() []api.Finding {
	var out []api.Finding
	for _, l := range s.ls {
		out = append(out, l.found...)
	}
	return out
}

// Logs gives the op-log details of the layers read after an op-log gap: their hashes, for the command's line, so a
// later change outside se config shows again (C06 error 1).
func (s Layers) Logs() []string {
	var out []string
	for _, l := range s.ls {
		if l.logs != "" {
			out = append(out, l.logs)
		}
	}
	return out
}

// Tell adds to the answer of a command what the read found: the findings and the op-log details.
func (s Layers) Tell(a cli.Answer) cli.Answer { return a.Log(s.Logs()...).Report(s.Found()...) }

// Get is the value of key in force. The value is always one to use; an error names a layer that was skipped, or
// the unknown key.
func (s Layers) Get(key string) (Value, error) {
	def, ok := s.schema[key]
	if !ok {
		return Value{}, s.schema.unknown(key)
	}
	err := s.err
	for _, l := range s.ls {
		if text, ok := l.keys[key]; ok {
			v, perr := s.schema.parse(key, text)
			if perr == nil {
				return Value{v, l.scope}, err
			}
			err = errors.Join(err, fmt.Errorf("%s: %w", l.path, perr))
		}
	}
	return Value{def, "default"}, err
}

// SettingCall is the call E2.setting: {"key", "release"}; the chat is the caller's. It gives the findings of the
// read for the caller to report.
func SettingCall(x sio.IO, schema Schema, args json.RawMessage) (any, []api.Finding, error) {
	var a struct {
		Key     string `json:"key"`
		Release bool   `json:"release"`
	}
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, nil, err
	}
	chat := x.Harness.Caller(x.Env).Chat
	if a.Release {
		chat = ""
	}
	in := Read(x, schema, chat)
	v, err := in.Get(a.Key)
	return v, in.Found(), reported(err)
}

// parse reads the text of a value of key as the schema types it.
func (s Schema) parse(key, text string) (any, error) {
	def, ok := s[key]
	if !ok {
		return nil, s.unknown(key)
	}
	switch def.(type) {
	case bool:
		if text == "true" || text == "false" {
			return text == "true", nil
		}
		return nil, fmt.Errorf("%s takes true or false", key)
	case int:
		if n, err := strconv.Atoi(text); err == nil && n >= 0 {
			return n, nil
		}
		return nil, fmt.Errorf("%s takes a whole number", key)
	}
	c := choices(key)
	if len(c) > 0 && !slices.Contains(c, text) {
		return nil, fmt.Errorf("%s takes %s", key, strings.Join(c, ", "))
	}
	return text, nil
}

func (s Schema) unknown(key string) error {
	return fmt.Errorf("no setting %s; closest: %s", key, strings.Join(s.closest(key), " or "))
}

// nearest is the remedy of an unknown key with the value text (C43, F33): the whole command when one reading is
// certain (one closest key, which takes the value), else the closest keys.
func (s Schema) nearest(key, text string) string {
	near := s.closest(key)
	if len(near) == 1 {
		if _, err := s.parse(near[0], text); err == nil {
			return "/se-config set " + near[0] + " " + text
		}
	}
	return "use " + strings.Join(near, " or ")
}

// closest gives the keys nearest to name: the keys that start or end with name as dotted parts, else the keys
// with a dotted start (the whole key included) at the smallest edit distance.
func (s Schema) closest(name string) []string {
	keys := slices.Sorted(maps.Keys(s))
	var near []string
	for _, k := range keys {
		if strings.HasPrefix(k, name+".") || strings.HasSuffix(k, "."+name) {
			near = append(near, k)
		}
	}
	if len(near) > 0 {
		return near
	}
	of := map[string][]string{} // a dotted start -> the keys that start with it
	for _, k := range keys {
		parts := strings.Split(k, ".")
		for i := range parts {
			s := strings.Join(parts[:i+1], ".")
			of[s] = append(of[s], k)
		}
	}
	for _, s := range cli.Closest(name, slices.Sorted(maps.Keys(of))) {
		near = append(near, of[s]...)
	}
	slices.Sort(near)
	return slices.Compact(near)
}

// layer is one settings file: the value text of each key it holds, and its bytes; the findings se-004 the read
// met, and the op-log detail of a layer read after an op-log gap.
type layer struct {
	scope, path string
	keys        map[string]string
	data        []byte
	found       []api.Finding
	logs        string
}

// outside is a layer changed outside `se config` (C04 error 4): it is not used, and a critical finding says so.
type outside struct{ path string }

func (e outside) Error() string {
	return e.path + " changed outside se config; its settings are not used"
}

// outsideRule is the rule of the finding of a layer changed outside se config (C04 errors 4 and 5).
const outsideRule = "se-004"

// changedFinding is the critical finding of a layer with an uncommitted change that se config did not write (C04
// error 4): the layer is not used.
func changedFinding(p string) api.Finding {
	return api.Finding{Rule: outsideRule, Path: p, Severity: "critical",
		Cause: p + " changed outside se config; its settings are not used", Remedy: "set them again with /se-config set, or undo the change"}
}

// commitFinding is the warning of the project layer when the last commit that changed it has no SE-Setting
// trailer (a hand edit committed, pulled or checked out alike: C04 error 5, CR-6 E2), naming that commit; the
// layer is used. Else it is the finding that closes it.
func commitFinding(x sio.IO, p string) api.Finding {
	log, _ := x.Git.Log("HEAD")
	for _, c := range log {
		if !slices.Contains(c.Files, p) {
			continue
		}
		if c.Trailers.Get("SE-Setting") != "" {
			break
		}
		id := c.ID[:min(7, len(c.ID))]
		return api.Finding{Rule: outsideRule, Path: p, Severity: "warning",
			Cause:  p + " changed in commit " + id + " without se config; its settings are used",
			Remedy: "keep them with /se-config set <key> <value> --project --reason \"why\", or revert commit " + id}
	}
	return api.Closed(outsideRule, p)
}

// reported drops from err the layers skipped with a finding: the finding tells the person.
func reported(err error) error {
	var rest []error
	for _, e := range flat(err) {
		if _, ok := e.(outside); !ok {
			rest = append(rest, e)
		}
	}
	return errors.Join(rest...)
}

// flat gives the errors joined in err.
func flat(err error) []error {
	j, ok := err.(interface{ Unwrap() []error })
	if !ok {
		if err == nil {
			return nil
		}
		return []error{err}
	}
	var out []error
	for _, e := range j.Unwrap() {
		out = append(out, flat(e)...)
	}
	return out
}

// chatPath is the file of the chat layer, or "" when the chat names no file.
func chatPath(chat string) string {
	if chat == "" || chat == "." || chat == ".." || strings.ContainsAny(chat, `/\`) {
		return ""
	}
	return ".se/sessions/" + chat + ".toml"
}

// layers reads the chat layer (when there is a chat) and the project layer; the first beats the second. A layer
// in a newer format, or changed outside `se config`, has no keys, and err says why.
func layers(x sio.IO, chat string) ([]layer, error) {
	var ls []layer
	var errs []error
	if p := chatPath(chat); p != "" {
		l, err := read(x, "chat", p)
		ls, errs = append(ls, l), append(errs, err)
	}
	l, err := read(x, "project", projectFile)
	return append(ls, l), errors.Join(append(errs, err)...)
}

// read reads one layer. Its keys count when the file is as `se config` wrote it (logged with its hash, or the log
// cannot tell: C06 error 1) or, for the project layer, as committed at HEAD (C04: a pull or a checkout is not
// flagged; a commit without se config's trailer is a warning). Git is asked only when the log does not confirm the
// file, and then for that one file. The layer holds the finding se-004 to keep or to close.
func read(x sio.IO, scope, p string) (layer, error) {
	l := layer{scope: scope, path: p, keys: map[string]string{}}
	b, err := x.Files.Read(p)
	if errors.Is(err, sio.ErrNotFound) {
		return l, nil
	} else if err != nil {
		return l, err
	}
	l.data = b
	keys := settings(b)
	if f, ok := keys["format"]; ok {
		delete(keys, "format")
		if err := CheckFormat(f, settingsFormat); err != nil {
			return l, fmt.Errorf("%s: %w", p, err)
		}
	}
	if len(keys) == 0 {
		return l, nil
	}
	logged, gap := learn.Confirms(x, p, b)
	project := !logged && scope == "project" && committed(x, p, b)
	switch {
	case !logged && !project && !gap:
		l.found = []api.Finding{changedFinding(p)}
		return l, outside{p}
	case project:
		l.found = []api.Finding{commitFinding(x, p)}
	default:
		l.found = []api.Finding{api.Closed(outsideRule, p)}
		if !logged {
			// the log lost the write: the command logs the layer, so a later change outside se config shows again
			l.logs = learn.Hash(p, b)
		}
	}
	l.keys = keys
	return l, nil
}

// committed says whether p is as committed at HEAD.
func committed(x sio.IO, p string, b []byte) bool {
	h, err := x.Git.Show("HEAD", p)
	return err == nil && bytes.Equal(h, b)
}

// keysOf gives the keys of a settings file, the format line left out.
func keysOf(b []byte) map[string]string {
	keys := settings(b)
	delete(keys, "format")
	return keys
}

// line is one line of a settings file as SE reads it (C04: TOML 1.0): a table header, a key line with its value
// text (its comment included), or another line (blank, a comment, the rest of a value over several lines).
type line struct {
	table  string // the table the line is in, with a "." at its end; "" at the top
	header bool
	key    string // the key as written, of a key line
	value  string
}

// scan splits a settings file into its lines. An array or an inline table that goes on over several lines belongs
// to its key line; the lines after it are other lines.
func scan(b []byte) []line {
	var out []line
	table, open := "", 0
	for _, l := range strings.Split(string(b), "\n") {
		t := strings.TrimSpace(l)
		switch {
		case open > 0:
			open += depth(t)
			out = append(out, line{table: table})
			continue
		case strings.HasPrefix(t, "[") && !strings.Contains(t, "="):
			table = strings.TrimSpace(strings.Trim(t, "[]")) + "."
			out = append(out, line{table: table, header: true})
			continue
		}
		k, v, ok := strings.Cut(t, "=")
		if !ok || strings.HasPrefix(t, "#") {
			out = append(out, line{table: table})
			continue
		}
		v = strings.TrimSpace(v)
		open = depth(v)
		out = append(out, line{table: table, key: strings.TrimSpace(k), value: v})
	}
	return out
}

// depth gives how many more brackets and braces the text opens than it closes, strings and comments left out.
func depth(t string) int {
	d, quote := 0, rune(0)
	for i, r := range t {
		switch {
		case quote != 0:
			if r == quote && (quote == '\'' || i == 0 || t[i-1] != '\\') {
				quote = 0
			}
		case r == '"' || r == '\'':
			quote = r
		case r == '#':
			return d
		case r == '[' || r == '{':
			d++
		case r == ']' || r == '}':
			d--
		}
	}
	return d
}

// settings reads a settings file in the part of TOML 1.0 that settings use: dotted keys, tables, inline tables,
// strings, booleans and integers. It gives each value as text; an array is kept as its text, its lines included
// (no setting is one; Strings reads it).
func settings(b []byte) map[string]string {
	out := map[string]string{}
	ls, rows := scan(b), strings.Split(string(b), "\n")
	for i, l := range ls {
		if l.key == "" {
			continue
		}
		v := l.value
		for j, open := i+1, depth(v); open > 0 && j < len(ls) && ls[j].key == "" && !ls[j].header; j++ {
			v += "\n" + rows[j]
			open += depth(strings.TrimSpace(rows[j]))
		}
		pairs(out, l.table+l.key, v)
	}
	return out
}

// TOML reads a TOML file with the reader of se.toml (C04, C28 use 5: a component manifest is read by it too): each
// key, dotted with its tables, and its value as text (a string unquoted, an array as written).
func TOML(b []byte) map[string]string { return settings(b) }

// Strings reads the text of a TOML array of strings, as TOML gives it: ["a", 'b'] over one or more lines, with
// comments and a comma at the end.
func Strings(text string) ([]string, error) {
	var lines []string
	for _, l := range strings.Split(text, "\n") {
		lines = append(lines, uncomment(l))
	}
	t := strings.TrimSpace(strings.Join(lines, " "))
	if !strings.HasPrefix(t, "[") || !strings.HasSuffix(t, "]") {
		return nil, fmt.Errorf("%q is no array", text)
	}
	out := []string{}
	for _, item := range split(t[1 : len(t)-1]) {
		item = strings.TrimSpace(item)
		v := map[string]string{}
		switch {
		case item == "":
			continue
		case strings.HasPrefix(item, `"`) || strings.HasPrefix(item, "'"):
			pairs(v, "s", item)
		}
		s, ok := v["s"]
		if !ok {
			return nil, fmt.Errorf("%q is no string", item)
		}
		out = append(out, s)
	}
	return out, nil
}

// uncomment gives the line without its comment: the text from a # that is in no string.
func uncomment(l string) string {
	quote := rune(0)
	for i, r := range l {
		switch {
		case quote != 0:
			if r == quote && (quote == '\'' || i == 0 || l[i-1] != '\\') {
				quote = 0
			}
		case r == '"' || r == '\'':
			quote = r
		case r == '#':
			return l[:i]
		}
	}
	return l
}

// pairs puts the value text of key in out; an inline table puts each of its keys, under key.
func pairs(out map[string]string, key, v string) {
	switch {
	case strings.HasPrefix(v, "{"):
		inner := strings.TrimSpace(v[1:])
		if i := strings.LastIndex(inner, "}"); i >= 0 {
			inner = inner[:i]
		}
		for _, part := range split(inner) {
			if k, w, ok := strings.Cut(part, "="); ok {
				pairs(out, key+"."+strings.TrimSpace(k), strings.TrimSpace(w))
			}
		}
	case strings.HasPrefix(v, `"`):
		if q, err := strconv.QuotedPrefix(v); err == nil {
			out[key], _ = strconv.Unquote(q)
		}
	case strings.HasPrefix(v, "'"):
		out[key], _, _ = strings.Cut(v[1:], "'")
	case strings.HasPrefix(v, "["):
		out[key] = v
	default:
		v, _, _ = strings.Cut(v, "#")
		out[key] = strings.TrimSpace(v)
	}
}

// split splits the inside of an inline table at its commas, those in strings and nested values left out.
func split(t string) []string {
	var out []string
	start, d, quote := 0, 0, rune(0)
	for i, r := range t {
		switch {
		case quote != 0:
			if r == quote && (quote == '\'' || t[i-1] != '\\') {
				quote = 0
			}
		case r == '"' || r == '\'':
			quote = r
		case r == '[' || r == '{':
			d++
		case r == ']' || r == '}':
			d--
		case r == ',' && d == 0:
			out = append(out, t[start:i])
			start = i + 1
		}
	}
	return append(out, t[start:])
}

// render writes the keys of a layer as a settings file (C41): the format line, then one dotted key per line.
func (s Schema) render(keys map[string]string) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "format = %q\n", settingsFormat)
	for _, k := range slices.Sorted(maps.Keys(keys)) {
		fmt.Fprintf(&b, "%s = %s\n", k, s.value(k, keys[k]))
	}
	return []byte(b.String())
}

// value writes the value text of key as TOML: a bool or an int bare, any other value as a string.
func (s Schema) value(key, text string) string {
	switch v, _ := s.parse(key, text); v.(type) {
	case bool, int:
		return text
	}
	return strconv.Quote(text)
}

// set gives the settings file b with key set to text, the rest of the file as it is: the key's line changes, or a
// new line goes at the end of the key's table (the longest table its key starts with), else after the last key
// at the top. A file with no format line gets one first. ok is false when the key sits in an inline table: then
// the file is written whole, without its comments and layout.
func (s Schema) set(b []byte, key, text string) (out []byte, ok bool) {
	switch {
	case len(bytes.TrimSpace(b)) == 0:
		return s.render(map[string]string{key: text}), true
	case settings(b)["format"] == "":
		b = append([]byte(fmt.Sprintf("format = %q\n", settingsFormat)), b...)
	}
	ls, rows := scan(b), strings.Split(string(b), "\n")
	at, table := -1, ""
	for i, l := range ls {
		full := l.table + l.key
		switch {
		case l.key != "" && full == key:
			k, _, _ := strings.Cut(rows[i], "=")
			comment := ""
			if c := strings.Index(l.value, "#"); c >= 0 && depth(l.value[:c]) == 0 && !strings.ContainsAny(l.value[:c], `"'`) {
				comment = " " + l.value[c:]
			} else if q, err := strconv.QuotedPrefix(l.value); err == nil && strings.Contains(l.value[len(q):], "#") {
				comment = " " + strings.TrimSpace(l.value[len(q):])
			}
			rows[i] = strings.TrimRight(k, " ") + " = " + s.value(key, text) + comment
			return []byte(strings.Join(rows, "\n")), true
		case l.key != "" && strings.HasPrefix(key, full+"."):
			keys := keysOf(b)
			keys[key] = text
			return s.render(keys), false
		case l.key != "" && (l.table == "" || strings.HasPrefix(key, l.table)) && len(l.table) >= len(table):
			at, table = i, l.table
		case l.header && strings.HasPrefix(key, l.table) && len(l.table) > len(table):
			at, table = i, l.table
		}
	}
	for at+1 < len(ls) && ls[at+1].key == "" && !ls[at+1].header && strings.TrimSpace(rows[at+1]) != "" &&
		!strings.HasPrefix(strings.TrimSpace(rows[at+1]), "#") {
		at++ // the rest of a value over several lines
	}
	row := strings.TrimPrefix(key, table) + " = " + s.value(key, text)
	rows = slices.Insert(rows, at+1, row)
	return []byte(strings.Join(rows, "\n")), true
}

// ChatSettings lists the chat settings in force that differ from their defaults, as `key=value`, by key. A landing
// names them in its merge commit (C18, F11). It gives the findings of the read for the landing to report.
func ChatSettings(x sio.IO, schema Schema, chat string) ([]string, []api.Finding, error) {
	p := chatPath(chat)
	if p == "" {
		return nil, nil, nil
	}
	l, err := read(x, "chat", p)
	if err := reported(err); err != nil {
		return nil, l.found, err
	}
	var out []string
	for _, e := range schema.entries([]layer{l}) {
		out = append(out, e.key+"="+e.text)
	}
	return out, l.found, nil
}
