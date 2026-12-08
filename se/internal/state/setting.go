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

// settings reads a settings file in the part of TOML 1.0 that SE writes: one `key = value` per line, dotted keys,
// strings, booleans and integers; a table header adds its name to the keys under it. It gives each value as text.
func settings(b []byte) map[string]string {
	out, table := map[string]string{}, ""
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "[") && strings.HasSuffix(l, "]") {
			table = strings.TrimSpace(strings.Trim(l, "[]")) + "."
			continue
		}
		k, v, ok := strings.Cut(l, "=")
		if !ok || strings.HasPrefix(l, "#") {
			continue
		}
		v = strings.TrimSpace(v)
		switch {
		case strings.HasPrefix(v, `"`):
			q, err := strconv.QuotedPrefix(v)
			if err != nil {
				continue
			}
			v, _ = strconv.Unquote(q)
		case strings.HasPrefix(v, "'"):
			v, _, _ = strings.Cut(v[1:], "'")
		default:
			v, _, _ = strings.Cut(v, "#")
			v = strings.TrimSpace(v)
		}
		out[table+strings.TrimSpace(k)] = v
	}
	return out
}

// render writes the keys of a layer as a settings file (C41): the format line, then one dotted key per line. A
// bool or an int is bare; any other value is a string.
func (s Schema) render(keys map[string]string) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "format = %q\n", settingsFormat)
	for _, k := range slices.Sorted(maps.Keys(keys)) {
		text := keys[k]
		switch v, _ := s.parse(k, text); v.(type) {
		case bool, int:
		default:
			text = strconv.Quote(text)
		}
		fmt.Fprintf(&b, "%s = %s\n", k, text)
	}
	return []byte(b.String())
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
