package state

import (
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

func init() { api.Registry["E2.setting"] = settingCall }

// Value is a setting in force and its scope, the layer it comes from: "chat", "project" or "default" (C04).
type Value struct {
	Value any    `json:"value"`
	Scope string `json:"scope"`
}

// defaults is the key schema (C04): each key with its default, declared by the element that reads it.
var defaults = map[string]any{}

// Declare adds the settings of an element to the schema: each key with its default, a bool, an int or a string.
func Declare(settings map[string]any) { maps.Copy(defaults, settings) }

// choices are the values of the string keys, by the last part of the key.
var choices = map[string][]string{"level": {"info", "warning", "error"}, "manual": {"allow", "refuse"}}

// Setting is the value of key in force in the chat (C04): the chat layer beats the project layer (se.toml) beats
// the default. A release passes no chat: it reads the project layer and the defaults only (Q9). The value is
// always one to use; an error names a layer that was skipped, or the unknown key.
func Setting(x sio.IO, chat, key string) (Value, error) {
	def, ok := defaults[key]
	if !ok {
		return Value{}, unknown(key)
	}
	ls, err := layers(x, chat)
	for _, l := range ls {
		if text, ok := l.keys[key]; ok {
			v, perr := parse(key, text)
			if perr == nil {
				return Value{v, l.scope}, err
			}
			err = errors.Join(err, fmt.Errorf("%s: %w", l.path, perr))
		}
	}
	return Value{def, "default"}, err
}

// settingCall is the call E2.setting: {"key", "release"}; the chat is the caller's.
func settingCall(x sio.IO, args json.RawMessage) (any, error) {
	var a struct {
		Key     string `json:"key"`
		Release bool   `json:"release"`
	}
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, err
	}
	chat := x.Env["SE_CHAT_ID"]
	if a.Release {
		chat = ""
	}
	return Setting(x, chat, a.Key)
}

// parse reads the text of a value of key as the schema types it.
func parse(key, text string) (any, error) {
	def, ok := defaults[key]
	if !ok {
		return nil, unknown(key)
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
	c := choices[key[strings.LastIndex(key, ".")+1:]]
	if len(c) > 0 && !slices.Contains(c, text) {
		return nil, fmt.Errorf("%s takes %s", key, strings.Join(c, ", "))
	}
	return text, nil
}

func unknown(key string) error {
	return fmt.Errorf("no setting %s; closest: %s", key, strings.Join(closest(key), " or "))
}

// closest gives the keys nearest to name: the keys that start or end with name as dotted parts, else the keys
// with a dotted start (the whole key included) at the smallest edit distance.
func closest(name string) []string {
	keys := slices.Sorted(maps.Keys(defaults))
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

// layer is one settings file: the value text of each key it holds, and its bytes.
type layer struct {
	scope, path string
	keys        map[string]string
	data        []byte
}

// newer is a settings file in a newer format than this SE reads (C41).
type newer struct{ format string }

func (e newer) Error() string { return e.format + " is newer than this SE reads; run RUNME --upgrade" }

// outside is a layer changed outside `se config` (C04 error 4). Its critical finding is not built yet.
type outside struct{ path string }

func (e outside) Error() string {
	return e.path + " changed outside se config; the critical finding: " + api.ErrNotImplemented.Error()
}

func (e outside) Unwrap() error { return api.ErrNotImplemented }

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

// read reads one layer. Its keys count only when the file is as `se config` wrote it (logged with its hash) or,
// for the project layer, as committed at HEAD (C04).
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
		if n, _ := strconv.Atoi(strings.TrimPrefix(f, "settings/")); n > 1 {
			return l, newer{f}
		}
	}
	if len(keys) > 0 && !learn.Logged(x, p, b) && (scope != "project" || changed(x, p)) {
		return l, outside{p}
	}
	l.keys = keys
	return l, nil
}

// changed says whether p differs from HEAD, or there is no HEAD to compare with.
func changed(x sio.IO, p string) bool {
	ch, err := x.Git.Changed("HEAD")
	return err != nil || slices.Contains(ch, p)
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
func render(keys map[string]string) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "format = %q\n", settingsFormat)
	for _, k := range slices.Sorted(maps.Keys(keys)) {
		text := keys[k]
		switch v, _ := parse(k, text); v.(type) {
		case bool, int:
		default:
			text = strconv.Quote(text)
		}
		fmt.Fprintf(&b, "%s = %s\n", k, text)
	}
	return []byte(b.String())
}

// ChatSettings lists the chat settings in force that differ from their defaults, as `key=value`, by key. A landing
// names them in its merge commit (C18, F11).
func ChatSettings(x sio.IO, chat string) ([]string, error) {
	p := chatPath(chat)
	if p == "" {
		return nil, nil
	}
	l, err := read(x, "chat", p)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries([]layer{l}) {
		out = append(out, e.key+"="+e.text)
	}
	return out, nil
}
