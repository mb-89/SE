package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"se/internal/errid"
	"se/internal/errid/register"
	sio "se/internal/io"
	"se/internal/resolve"
	"se/internal/resolve/spelling"
	"se/internal/settings/settingsfile"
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

// Layers are the settings layers in force in one chat, read once for a call (C04; the E2 budget of a hook).
type Layers struct {
	schema Schema
	ls     []layer
	errs   []error // the layers that were skipped, one error each
}

// Read reads the layers in force in the chat: the chat layer beats the project layer (se.yaml) beats the default.
// A release passes no chat: it reads the project layer and the defaults only (Q9). It writes nothing.
func Read(x sio.IO, schema Schema, chat string) Layers {
	in := Layers{schema: schema}
	for _, at := range [][2]string{{"chat", settingsfile.ChatFile(chat)}, {"project", sio.ProjectFile}} {
		if at[1] == "" { // a chat that names no file
			continue
		}
		l, err := read(x, at[0], at[1])
		in.ls = append(in.ls, l)
		if err != nil {
			in.errs = append(in.errs, err)
		}
	}
	return in
}

// Unread says why a layer, or a value in it, was skipped: its file does not read, or is no settings file, or the value is none that
// the key takes. nil: all of it counts.
func (s Layers) Unread() error {
	errs := slices.Clone(s.errs)
	for _, l := range s.ls {
		for _, key := range slices.Sorted(maps.Keys(l.sets)) {
			if _, known := s.schema[key]; known {
				if _, err := s.schema.value(l, key); err != nil {
					errs = append(errs, err)
				}
			}
		}
	}
	return errors.Join(errs...)
}

// find gives the value of key in force and the layer that sets it, with an error for each value above it that does not count.
func (s Layers) find(key string) (v any, from layer, errs []error) {
	for _, l := range s.ls {
		if _, ok := l.sets[key]; ok {
			v, err := s.schema.value(l, key)
			if err == nil {
				return v, l, errs
			}
			errs = append(errs, err)
		}
	}
	return s.schema[key], layer{scope: "default"}, errs
}

// Get is the value of key in force. The value is always one to use; an error names a layer that was skipped, or
// the unknown key.
func (s Layers) Get(key string) (Value, error) {
	if _, ok := s.schema[key]; !ok {
		return Value{}, s.schema.unknown(key)
	}
	v, l, errs := s.find(key)
	return Value{v, l.scope}, errors.Join(append(slices.Clone(s.errs), errs...)...)
}

// Who gives the layer that sets key in force, who set it there and why; "default" for none.
func (s Layers) Who(key string) (scope, by, why string) {
	_, l, _ := s.find(key)
	return l.scope, l.sets[key].by, l.sets[key].why
}

// SettingCall is the call E2.setting: {"key", "release"}; the chat is the caller's.
func SettingCall(x sio.IO, schema Schema, args json.RawMessage) (any, error) {
	var a struct {
		Key     string `json:"key"`
		Release bool   `json:"release"`
	}
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, err
	}
	chat := x.Harness.Caller(x.Env).Chat
	if a.Release {
		chat = ""
	}
	return Read(x, schema, chat).Get(a.Key)
}

// parse reads the text of a value of key as the schema types it.
func (s Schema) parse(key, text string) (any, error) {
	switch def, ok := s[key]; def.(type) {
	case nil:
		if !ok {
			return nil, s.unknown(key)
		}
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
	if ls := settingsfile.Levels(); key[strings.LastIndex(key, ".")+1:] == "level" && !slices.Contains(ls, text) {
		return nil, fmt.Errorf("%s takes %s", key, strings.Join(ls, ", "))
	}
	return text, nil
}

// value is parse for the value of key in the layer l: a rule away from its default needs a reason, as the owner of settings/effective
// says. The error names the file.
func (s Schema) value(l layer, key string) (any, error) {
	set := l.sets[key]
	v, err := s.parse(key, set.text)
	if err == nil && settingsfile.NeedsReason(v, s[key], set.why) {
		err = fmt.Errorf("the sentinel %s is %s with no reason, so the layer below applies", key, set.text)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", l.path, err)
	}
	return v, nil
}

func (s Schema) unknown(key string) error {
	if r := settingsfile.NoLevel(register.Entries(), key, "se.yaml"); r != nil {
		return errors.New(r.Cause + "; " + r.Remedy)
	}
	return fmt.Errorf("no setting %s; closest: %s", key, strings.Join(s.closest(key), " or "))
}

// closest gives the keys nearest to name: the keys that start or end with name as dotted parts, else the keys
// with a dotted start (the whole key included) at the smallest edit distance.
func (s Schema) closest(name string) []string {
	keys := slices.Sorted(maps.Keys(s))
	near := slices.DeleteFunc(slices.Clone(keys), func(k string) bool {
		return !strings.HasPrefix(k, name+".") && !strings.HasSuffix(k, "."+name)
	})
	if len(near) > 0 {
		return near
	}
	of := map[string][]string{} // a dotted start -> the keys that start with it
	for _, k := range keys {
		parts := strings.Split(k, ".")
		for i := range parts {
			start := strings.Join(parts[:i+1], ".")
			of[start] = append(of[start], k)
		}
	}
	for _, start := range spelling.Closest(name, slices.Sorted(maps.Keys(of))) {
		near = append(near, of[start]...)
	}
	slices.Sort(near)
	return slices.Compact(near)
}

// layer is one settings file: what it sets, by key.
type layer struct {
	scope, path string
	sets        map[string]set
}

// set is one value of a layer as text, with who set it and why, where the file says it.
type set struct{ text, by, why string }

// read reads one layer as it is on disk (C04: a hand edit applies at the next read, with no finding: CR-11 K8). A
// layer that is no settings YAML has no keys, and the error says why.
func read(x sio.IO, scope, p string) (layer, error) {
	l := layer{scope, p, map[string]set{}}
	b, err := x.Files.Read(p)
	if errors.Is(err, sio.ErrNotFound) {
		return l, nil
	} else if err != nil {
		return l, err
	}
	entries, probs := settingsfile.ParseProject(b)
	if len(probs) > 0 {
		return l, notYAML{p, probs[0].Cause}
	}
	mods := map[string]bool{}
	if scope == "project" { // a module's key at the top of se.yaml does not apply (MOD1.13, settings.key.moved)
		mods = moduleKeys()
	}
	for k, e := range entries {
		if e.Value != nil && (e.Module != "" || !mods[k]) { // a key with nothing behind it sets nothing: the layer below applies
			l.sets[k] = set{text(e.Value), e.By, e.Why}
		}
	}
	return l, nil
}

// notYAML is a layer that is no settings YAML: it has no keys.
type notYAML struct {
	path  string
	cause string
}

func (e notYAML) Error() string { return e.path + " is no settings YAML (" + e.cause + ")" }

// Refusal is the refusal of a change of the layer (C43).
func (e notYAML) Refusal() (id errid.ID, cause, remedy string) {
	return errid.SettingsFileForm, e.Error(), "fix " + e.path + ", or undo the change"
}

// text gives a YAML value as a settings layer keeps it: a string as it is, a list as ["a", "b"], any other value
// in Go's form.
func text(v any) string {
	list, ok := v.([]any)
	if !ok {
		return fmt.Sprint(v)
	}
	items := make([]string, len(list))
	for i, e := range list {
		items[i] = text(e)
		if s, ok := e.(string); ok {
			items[i] = strconv.Quote(s)
		}
	}
	return "[" + strings.Join(items, ", ") + "]"
}

// moduleKeys are the keys that a module of SE declares, from the manifests (MOD1.13): its parameters, without the keys of the core.
func moduleKeys() map[string]bool {
	out := map[string]bool{}
	ms, _ := resolve.Load(resolve.Builtin()) // the built-in manifests load: their tests say so
	for _, m := range ms {
		for _, p := range m.Parameters {
			out[p.Key] = !p.Core
		}
	}
	return out
}

// changed gives what the layer sets otherwise than the default, by key: the key, its value and a note; and each key that the schema
// does not know, or whose value it does not take, with why.
func (s Schema) changed(l layer) (out [][3]string) {
	for _, k := range slices.Sorted(maps.Keys(l.sets)) {
		switch v, err := s.value(l, k); {
		case err != nil:
			out = append(out, [3]string{k, l.sets[k].text, errors.Unwrap(err).Error()})
		case v != s[k] && l.sets[k].why != "":
			out = append(out, [3]string{k, fmt.Sprint(v), "by the person: " + l.sets[k].why})
		case v != s[k]:
			out = append(out, [3]string{k, fmt.Sprint(v), fmt.Sprintf("default %v", s[k])})
		}
	}
	return out
}

// OffDefault lists the project settings that differ from their defaults, each with who set it and why (C32, Q9: a release reads the
// project layer and the defaults only).
func OffDefault(x sio.IO, schema Schema) (out []string) {
	l, _ := read(x, "project", sio.ProjectFile)
	for _, e := range schema.changed(l) {
		out = append(out, fmt.Sprintf("%s = %s (%s)", e[0], e[1], e[2]))
	}
	return out
}

// ChatSettings lists the chat settings in force that differ from their defaults, as `key=value`, by key. A push to dev
// names them in its merge commit (C18, F11).
func ChatSettings(x sio.IO, schema Schema, chat string) (out []string, err error) {
	p := settingsfile.ChatFile(chat)
	if p == "" {
		return nil, nil
	}
	l, err := read(x, "chat", p)
	for _, e := range schema.changed(l) {
		out = append(out, e[0]+"="+e[1])
	}
	return out, err
}
