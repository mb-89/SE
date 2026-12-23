package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/resolve"
	"se/internal/settings"
)

const (
	projectFile = settings.ProjectFile // se.yaml (DEC-U13)
	Element     = "work"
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
	for _, l := range []layer{{scope: "chat", path: settings.ChatFile(chat)}, {scope: "project", path: settings.ProjectFile}} {
		if l.path == "" {
			continue
		}
		if err := l.read(x); err != nil {
			in.errs = append(in.errs, err)
		}
		in.ls = append(in.ls, l)
	}
	return in
}

// Get is the value of key in force. The value is always one to use; an error names a layer that was skipped, or
// the unknown key.
func (s Layers) Get(key string) (Value, error) {
	def, ok := s.schema[key]
	if !ok {
		return Value{}, fmt.Errorf("no setting %s; closest: %s", key, strings.Join(cli.Closest(key, slices.Sorted(maps.Keys(s.schema))), " or "))
	}
	errs := slices.Clone(s.errs)
	for _, l := range s.ls {
		if e, ok := l.entries[key]; ok {
			v, err := s.schema.value(key, e)
			if err == nil {
				return Value{v, l.scope}, errors.Join(errs...)
			}
			errs = append(errs, fmt.Errorf("%s: %w", l.path, err))
		}
	}
	return Value{def, "default"}, errors.Join(errs...)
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

// value reads the value of an entry as the schema types the key. A guard away from its default needs a reason, as the owner
// of settings/effective says.
func (s Schema) value(key string, e settings.Entry) (any, error) {
	def, ok := s[key]
	if !ok {
		if r := settings.NoLevel(errid.Entries(), key, projectFile); r != nil { // an old name of a key
			return nil, errors.New(r.Cause + "; " + r.Remedy)
		}
		return nil, fmt.Errorf("no setting %s", key)
	}
	written := text(e.Value)
	var v any = written
	var takes []string // the texts that it can be
	switch def.(type) {
	case bool:
		takes, v = []string{"true", "false"}, written == "true"
	case int:
		n, err := strconv.Atoi(written)
		if err != nil || n < 0 {
			return nil, fmt.Errorf("%s takes a whole number", key)
		}
		v = n
	default:
		if settings.IsGuard(key) {
			takes = resolve.Levels()
		} else if strings.HasSuffix(key, ".level") {
			takes = settings.Levels()
		}
	}
	if len(takes) > 0 && !slices.Contains(takes, written) {
		return nil, fmt.Errorf("%s takes %s", key, strings.Join(takes, ", "))
	}
	if settings.NeedsReason(key, v, def, e.Why) {
		return nil, fmt.Errorf("the guard %s is %s with no reason, so the layer below applies", key, written)
	}
	return v, nil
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

// layer is one settings file with the entries that it holds.
type layer struct {
	scope, path string
	entries     map[string]settings.Entry
}

// read reads the layer as it is on disk (C04: a hand edit applies at the next read, with no finding: CR-11 K8). A
// layer that is no settings YAML has no entries, and the error says why.
func (l *layer) read(x sio.IO) error {
	b, err := x.Files.Read(l.path)
	if errors.Is(err, sio.ErrNotFound) {
		return nil
	} else if err != nil {
		return err
	}
	entries, probs := settings.ParseProject(b)
	if len(probs) > 0 {
		return errors.New(l.path + " is no settings YAML (" + probs[0].Cause + ")")
	}
	if l.scope == "project" { // a module's key at the top of se.yaml does not apply (MOD1.13, settings.key.moved)
		var mods map[string]bool
		maps.DeleteFunc(entries, func(k string, e settings.Entry) bool {
			if e.Module != "" {
				return false
			}
			if mods == nil { // most files have no key at the top: they need no manifest
				mods = moduleKeys()
			}
			return mods[k]
		})
	}
	l.entries = entries
	return nil
}

// moduleKeys gives each key that a module of SE declares, from the manifests (MOD1.13): its parameters, without the keys
// of the core, and guard.<name> for each sentinel rule.
func moduleKeys() map[string]bool {
	out := map[string]bool{}
	ms, _ := resolve.Load(resolve.Builtin()) // the built-in manifests load: their tests say so
	for _, m := range ms {
		for _, p := range m.Parameters {
			out[p.Key] = !p.Core
		}
		for _, r := range m.Sentinel {
			out["guard."+r.Name] = true
		}
	}
	return out
}

// changed lists the settings of the layers that differ from their defaults, as line gives them, by key; each comes from the
// first layer that holds it. note says why, or what the default is.
func (s Layers) changed(line func(key, value, note string) string) []string {
	var out []string
	seen := map[string]bool{}
	for _, l := range s.ls {
		for k, e := range l.entries {
			if seen[k] {
				continue
			}
			seen[k] = true
			switch v, err := s.schema.value(k, e); {
			case err != nil:
				out = append(out, line(k, text(e.Value), err.Error()))
			case v == s.schema[k]:
			case e.Why != "":
				out = append(out, line(k, fmt.Sprint(v), "by the person: reason "+e.Why))
			default:
				out = append(out, line(k, fmt.Sprint(v), fmt.Sprintf("default %v", s.schema[k])))
			}
		}
	}
	slices.Sort(out)
	return out
}

// OffDefault lists the project settings that differ from their defaults, each with the reason that the person gave (C32, Q9: a
// release reads the project layer and the defaults only).
func OffDefault(x sio.IO, schema Schema) []string {
	return Read(x, schema, "").changed(func(k, v, note string) string { return fmt.Sprintf("%s = %s (%s)", k, v, note) })
}

// ChatSettings lists the chat settings in force that differ from their defaults, as `key=value`, by key. A push to dev
// names them in its merge commit (C18, F11).
func ChatSettings(x sio.IO, schema Schema, chat string) ([]string, error) {
	l := layer{scope: "chat", path: settings.ChatFile(chat)}
	if l.path == "" {
		return nil, nil
	}
	if err := l.read(x); err != nil {
		return nil, err
	}
	return Layers{schema: schema, ls: []layer{l}}.changed(func(k, v, _ string) string { return k + "=" + v }), nil
}
