package place

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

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

// layer is one settings file: what it sets, by key.
type layer struct {
	scope, path string
	keys        map[string]set
}

// set is the text of a value, with who set it and why, where the file says it.
type set struct{ text, by, why string }

// Read reads the layers in force in the chat: the chat layer beats the project layer (se.yaml) beats the default.
// A release passes no chat: it reads the project layer and the defaults only (Q9). It writes nothing.
func Read(x sio.IO, schema Schema, chat string) Layers {
	in := Layers{schema: schema}
	for _, l := range []layer{{scope: "chat", path: settingsfile.ChatFile(chat)}, {scope: "project", path: sio.ProjectFile}} {
		if l.path == "" {
			continue
		}
		if err := l.read(x.Files); err != nil {
			in.errs = append(in.errs, err)
		}
		in.ls = append(in.ls, l)
	}
	return in
}

// read reads the layer as it is on disk (C04: a hand edit applies at the next read, with no finding: CR-11 K8). A
// file that is no settings YAML sets nothing, and the error says why.
func (l *layer) read(f sio.Files) error {
	b, err := f.Read(l.path)
	if errors.Is(err, sio.ErrNotFound) {
		return nil
	} else if err != nil {
		return err
	}
	entries, probs := settingsfile.ParseProject(b)
	if len(probs) > 0 {
		return fmt.Errorf("%s is no settings YAML (%s)", l.path, probs[0].Cause)
	}
	moved := map[string]bool{}
	if l.scope == "project" { // a module's key at the top of se.yaml does not apply (MOD1.13, settings.key.moved)
		moved = moduleKeys()
	}
	l.keys = map[string]set{}
	for k, e := range entries {
		if e.Value != nil && (e.Module != "" || !moved[k]) { // a key with nothing behind it sets nothing: the layer below applies
			l.keys[k] = set{text(e.Value), e.By, e.Why}
		}
	}
	return nil
}

// find gives the value of key in force, what its layer says of it, and why a layer above was skipped.
func (s Layers) find(key string) (Value, set, error) {
	errs := slices.Clone(s.errs)
	for _, l := range s.ls {
		if in, ok := l.keys[key]; ok {
			v, err := s.schema.value(key, in)
			if err == nil {
				return Value{v, l.scope}, in, errors.Join(errs...)
			}
			errs = append(errs, fmt.Errorf("%s: %w", l.path, err))
		}
	}
	return Value{s.schema[key], "default"}, set{}, errors.Join(errs...)
}

// Get is the value of key in force. The value is always one to use; an error names a layer that was skipped, or
// the unknown key.
func (s Layers) Get(key string) (Value, error) {
	if _, ok := s.schema[key]; !ok {
		return Value{}, s.schema.unknown(key)
	}
	v, _, err := s.find(key)
	return v, err
}

// Who gives the layer that sets key in force, who set it there and why; "default" for none.
func (s Layers) Who(key string) (scope, by, why string) {
	v, in, _ := s.find(key)
	return v.Scope, in.by, in.why
}

// Text is the text that key has in force in the chat, of a setting whose reader needs no more: where a layer was skipped, it is that of the
// layer below.
func Text(x sio.IO, schema Schema, chat, key string) string {
	v, _ := Read(x, schema, chat).Get(key)
	t, _ := v.Value.(string)
	return t
}

// Unread says why a layer, or a value in it, was skipped: its file does not read, or is no settings file, or the value is none that
// the key takes. nil: all of it counts.
func (s Layers) Unread() error {
	errs := slices.Clone(s.errs)
	for _, l := range s.ls {
		for _, key := range slices.Sorted(maps.Keys(l.keys)) {
			if _, known := s.schema[key]; known {
				if _, err := s.schema.value(key, l.keys[key]); err != nil {
					errs = append(errs, fmt.Errorf("%s: %w", l.path, err))
				}
			}
		}
	}
	return errors.Join(errs...)
}

// OffDefault lists the project settings that differ from their defaults, each with who set it and why (C32, Q9: a release reads the project
// layer and the defaults only), and each key that the schema does not know.
func OffDefault(x sio.IO, schema Schema) []string {
	out, _ := schema.offDefault(x, layer{scope: "project", path: sio.ProjectFile}, func(key, text, note string) string {
		return fmt.Sprintf("%s = %s (%s)", key, text, note)
	})
	return out
}

// ChatSettings lists the chat settings in force that differ from their defaults, as `key=value`, by key. A push to dev
// names them in its merge commit (C18, F11).
func ChatSettings(x sio.IO, schema Schema, chat string) ([]string, error) {
	p := settingsfile.ChatFile(chat)
	if p == "" {
		return nil, nil
	}
	return schema.offDefault(x, layer{scope: "chat", path: p}, func(key, text, _ string) string { return key + "=" + text })
}

// offDefault gives a line for each setting of the layer that differs from its default, by key. note is who set it and why, or the default,
// or why the value does not count.
func (s Schema) offDefault(x sio.IO, l layer, line func(key, text, note string) string) (out []string, err error) {
	err = l.read(x.Files)
	for _, k := range slices.Sorted(maps.Keys(l.keys)) {
		in := l.keys[k]
		switch v, err := s.value(k, in); {
		case err != nil:
			out = append(out, line(k, in.text, err.Error()))
		case v != s[k] && in.why != "":
			out = append(out, line(k, fmt.Sprint(v), "by the person: "+in.why))
		case v != s[k]:
			out = append(out, line(k, fmt.Sprint(v), fmt.Sprintf("default %v", s[k])))
		}
	}
	return out, err
}

// value reads a value of a layer as the schema types it. A rule away from its default needs a reason, as the owner of
// settings/effective says.
func (s Schema) value(key string, in set) (any, error) {
	v, err := s.parse(key, in.text)
	if err == nil && settingsfile.NeedsReason(v, s[key], in.why) {
		return nil, fmt.Errorf("the sentinel %s is %s with no reason, so the layer below applies", key, in.text)
	}
	return v, err
}

// parse is value without the reason.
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
	if c := settingsfile.Levels(); strings.HasSuffix("."+key, ".level") && !slices.Contains(c, text) {
		return nil, fmt.Errorf("%s takes %s", key, strings.Join(c, ", "))
	}
	return text, nil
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

// text gives a YAML value as a settings layer keeps it: a string as it is, a list as ["a", "b"], any other value
// in Go's form.
func text(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case []any:
		items := make([]string, len(v))
		for i, e := range v {
			items[i] = text(e)
			if s, ok := e.(string); ok {
				items[i] = strconv.Quote(s)
			}
		}
		return "[" + strings.Join(items, ", ") + "]"
	}
	return fmt.Sprint(v)
}

// moduleKeys gives each key that a module of SE declares, from the manifests (MOD1.13): its parameters, without the keys of the core.
func moduleKeys() map[string]bool {
	out := map[string]bool{}
	ms, _ := resolve.Load(resolve.Builtin()) // the built-in manifests load: their tests say so
	for _, m := range ms {
		for _, p := range m.Parameters {
			out[p.Key] = out[p.Key] || !p.Core
		}
	}
	return out
}
