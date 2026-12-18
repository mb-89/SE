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

	"gopkg.in/yaml.v3"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/resolve"
	"se/internal/settings"
)

const (
	projectFile = settings.ProjectFile // se.yaml (DEC-U13)
	owner       = "work"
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

// Read reads the layers in force in the chat: the chat layer beats the project layer (se.yaml) beats the default.
// A release passes no chat: it reads the project layer and the defaults only (Q9). It writes nothing: what the
// command must report or log is in Found and Details.
func Read(x sio.IO, schema Schema, chat string) Layers {
	ls, err := layers(x, schema, chat)
	return Layers{schema, ls, err}
}

// Found gives the findings of the layers, to keep or to close (none since CR-11 K8 removed se-004).
func (s Layers) Found() []api.Finding {
	var out []api.Finding
	for _, l := range s.ls {
		out = append(out, l.found...)
	}
	return out
}

// Tell adds to the answer of a command the findings of the read.
func (s Layers) Tell(a cli.Answer) cli.Answer { return a.Report(s.Found()...) }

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
	return v, in.Found(), err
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

// layer is one settings file: the value text of each key it holds, and its bytes; the findings the read met.
type layer struct {
	scope, path string
	keys        map[string]string
	data        []byte
	found       []api.Finding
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
	return ".se/sessions/" + chat + ".yaml"
}

// layers reads the chat layer (when there is a chat) and the project layer; the first beats the second. A layer
// that is no settings YAML has no keys, and err says why.
func layers(x sio.IO, schema Schema, chat string) ([]layer, error) {
	var ls []layer
	var errs []error
	if p := chatPath(chat); p != "" {
		l, err := chatLayer(x, schema, chat)
		ls, errs = append(ls, l), append(errs, err)
	}
	l, err := read(x, "project", projectFile)
	return append(ls, l), errors.Join(append(errs, err)...)
}

// read reads one layer as it is on disk (C04: a hand edit applies at the next read, with no finding: CR-11 K8).
func read(x sio.IO, scope, p string) (layer, error) {
	l := layer{scope: scope, path: p, keys: map[string]string{}}
	b, err := x.Files.Read(p)
	if errors.Is(err, sio.ErrNotFound) {
		return l, nil
	} else if err != nil {
		return l, err
	}
	l.data = b
	keys, perr := settingKeys(b)
	if perr != nil {
		return l, notYAML{p, perr.Error()}
	}
	if scope == "project" { // a module's key at the top of se.yaml does not apply (MOD1.13, settings.key.moved)
		for k := range moved(b) {
			delete(keys, k)
		}
	}
	l.keys = keys
	return l, nil
}

// moved gives the keys of a module that the settings file b sets at the top, not under the module's entry.
func moved(b []byte) map[string]bool {
	out := map[string]bool{}
	entries, _ := settings.ParseProject(b)
	mods := keyModules()
	for k, e := range entries {
		if e.Module == "" && mods[k] != "" {
			out[k] = true
		}
	}
	return out
}

// chatLayer reads the chat layer. With no chat file (gone after a restart of the machine) it is rebuilt from the
// chat's own /se-config commands in its transcript (C04 error 4, A14): the person's typed set and reset, in order;
// a command that was refused then changes nothing now. The file is written at the next set.
func chatLayer(x sio.IO, schema Schema, chat string) (layer, error) {
	l, err := read(x, "chat", chatPath(chat))
	if l.data != nil || err != nil {
		return l, err
	}
	entries, _ := x.Harness.Transcript(chat) // no transcript: nothing to rebuild
	for _, e := range entries {
		args, ok := typedConfig(e)
		switch {
		case !ok:
		case len(args) == 3 && args[0] == "set":
			if v, err := schema.parse(args[1], args[2]); err == nil {
				l.keys[args[1]] = fmt.Sprint(v)
			}
		case len(args) == 2 && args[0] == "reset":
			delete(l.keys, args[1])
		}
	}
	if len(l.keys) > 0 {
		l.data = schema.render(l.keys)
	}
	return l, nil
}

// typedConfig gives the words of a /se-config command the person typed, from a transcript entry (Claude Code: a
// user entry whose content is the command, or the command's name and args tags).
func typedConfig(entry string) ([]string, bool) {
	var e struct {
		Type    string `json:"type"`
		Message struct {
			Content any `json:"content"`
		} `json:"message"`
	}
	if json.Unmarshal([]byte(entry), &e) != nil || e.Type != "user" {
		return nil, false
	}
	text, _ := e.Message.Content.(string)
	if args, ok := strings.CutPrefix(text, "/se-config "); ok {
		return cli.Fields(args), true
	}
	if _, rest, ok := strings.Cut(text, "<command-name>/se-config</command-name>"); ok {
		if _, args, ok := strings.Cut(rest, "<command-args>"); ok {
			args, _, _ = strings.Cut(args, "</command-args>")
			return cli.Fields(args), true
		}
	}
	return nil, false
}

// notYAML is a layer that is no settings YAML: it has no keys.
type notYAML struct {
	path  string
	cause string
}

func (e notYAML) Error() string { return e.path + " is no settings YAML (" + e.cause + ")" }

// Refusal is the refusal of a change of the layer (C43).
func (e notYAML) Refusal() (cause, remedy string) {
	return e.Error(), "fix " + e.path + ", or undo the change"
}

// keysOf gives the keys of a settings file; none for a file that is no settings YAML.
func keysOf(b []byte) map[string]string {
	keys, _ := settingKeys(b)
	return keys
}

// settingKeys reads a settings file (DEC-U13: se.yaml, read by ST1.1's reader): each key, dotted with its maps, and
// its value as text (text). What cannot be read is the error; what can is kept.
func settingKeys(b []byte) (map[string]string, error) {
	entries, probs := settings.ParseProject(b)
	out := map[string]string{}
	for k, e := range entries {
		out[k] = text(e.Value)
	}
	if len(probs) > 0 {
		return out, errors.New(probs[0].Cause)
	}
	return out, nil
}

// text gives a YAML value as a settings layer keeps it: a string as it is, a list as ["a", "b"], any other value
// in Go's form.
func text(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case []any:
		var items []string
		for _, e := range v {
			if s, ok := e.(string); ok {
				items = append(items, strconv.Quote(s))
			} else {
				items = append(items, text(e))
			}
		}
		return "[" + strings.Join(items, ", ") + "]"
	}
	return fmt.Sprint(v)
}

// render writes the keys of a layer as a settings file: one dotted key per line, by key.
func (s Schema) render(keys map[string]string) []byte {
	var out []byte
	for _, k := range slices.Sorted(maps.Keys(keys)) {
		out = s.set(out, k, keys[k])
	}
	return out
}

// scalar gives the YAML node of the value text of key, typed as the schema types it.
func (s Schema) scalar(key, text string) *yaml.Node {
	n := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: text}
	switch v, _ := s.parse(key, text); v.(type) {
	case bool:
		n.Tag = "!!bool"
	case int:
		n.Tag = "!!int"
	}
	return n
}

// set gives the settings file b with key set to text. The key's value changes where it is, nested or dotted, and
// the comments and the layout stay. A new key goes at the end of the deepest map its key starts with, with the
// rest of its key dotted.
func (s Schema) set(b []byte, key, text string) []byte {
	doc, top := tree(b)
	s.put(top, key, text)
	return encode(doc)
}

// setProject is set for se.yaml (MOD1.13): a module's key goes under components.se.config.<module>, and a copy
// of it at the top of the file goes away; a key of the core, or one no module declares, stays at the top.
func (s Schema) setProject(b []byte, key, text string) []byte {
	mod := keyModules()[key]
	if mod == "" {
		return s.set(b, key, text)
	}
	doc, top := tree(b)
	if m, _, i := find(top, key); i >= 0 && !under(top, m) {
		m.Content = slices.Delete(m.Content, i, i+2)
	}
	s.put(child(top, "components", "se", "config", mod), key, text)
	return encode(doc)
}

// put sets key to text in the map top, as set says.
func (s Schema) put(top *yaml.Node, key, text string) {
	m, rest, i := find(top, key)
	switch {
	case i >= 0 && m.Content[i+1].Kind == yaml.MappingNode:
		v := m.Content[i+1]
		for j := 0; j+1 < len(v.Content); j += 2 {
			if v.Content[j].Value == "value" { // the long form {value, why, by}
				v.Content[j+1] = keep(v.Content[j+1], s.scalar(key, text))
			}
		}
	case i >= 0:
		m.Content[i+1] = keep(m.Content[i+1], s.scalar(key, text))
	default:
		m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: rest}, s.scalar(key, text))
	}
}

// child gives the map at the path of keys under m; a missing or empty map on the path is made.
func child(m *yaml.Node, path ...string) *yaml.Node {
	for _, k := range path {
		var next *yaml.Node
		for i := 0; i+1 < len(m.Content); i += 2 {
			if m.Content[i].Value == k {
				if m.Content[i+1].Kind != yaml.MappingNode {
					m.Content[i+1] = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
				}
				next = m.Content[i+1]
			}
		}
		if next == nil {
			next = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
			m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k}, next)
		}
		m = next
	}
	return m
}

// under says whether the map m sits in components of the map top.
func under(top, m *yaml.Node) bool {
	for i := 0; i+1 < len(top.Content); i += 2 {
		if top.Content[i].Value == "components" {
			return contains(top.Content[i+1], m)
		}
	}
	return false
}

// contains says whether the node n is m or holds m.
func contains(n, m *yaml.Node) bool {
	if n == m {
		return true
	}
	for _, c := range n.Content {
		if contains(c, m) {
			return true
		}
	}
	return false
}

// keyModules gives the module of each key that a module of SE declares, from the manifests (MOD1.13): its
// parameters, without the keys of the core, and guard.<name> for each sentinel rule.
func keyModules() map[string]string {
	out := map[string]string{}
	ms, err := resolve.Load(resolve.Builtin())
	if err != nil {
		return out
	}
	for _, m := range ms {
		for _, p := range m.Parameters {
			if !p.Core {
				out[p.Key] = m.Element
			}
		}
		for _, r := range m.Sentinel {
			out["guard."+r.Name] = m.Element
		}
	}
	return out
}

// unset gives the settings file b without key; the rest of the file stays as it is.
func (s Schema) unset(b []byte, key string) []byte {
	doc, top := tree(b)
	if m, _, i := find(top, key); i >= 0 {
		m.Content = slices.Delete(m.Content, i, i+2)
	}
	return encode(doc)
}

// keep gives the new value node n with the comments of the old node.
func keep(old, n *yaml.Node) *yaml.Node {
	n.HeadComment, n.LineComment, n.FootComment = old.HeadComment, old.LineComment, old.FootComment
	return n
}

// tree gives the document of a settings file and its top map; an empty file or one that is no map gives an empty
// map.
func tree(b []byte) (doc, top *yaml.Node) {
	doc = &yaml.Node{}
	if yaml.Unmarshal(b, doc) != nil || doc.Kind != yaml.DocumentNode || len(doc.Content) == 0 ||
		doc.Content[0].Kind != yaml.MappingNode {
		top = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		return &yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{top}}, top
	}
	return doc, doc.Content[0]
}

// find looks for key in the map m, nested or dotted at any depth (as ST1.1 reads it). It gives the map that holds
// the key and the key's index there, or the deepest map the key starts with, the rest of the key and -1.
func find(m *yaml.Node, key string) (*yaml.Node, string, int) {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m, key, i
		}
	}
	deepest, rest := m, key
	for i := 0; i+1 < len(m.Content); i += 2 {
		k, v := m.Content[i].Value, m.Content[i+1]
		if !strings.HasPrefix(key, k+".") || v.Kind != yaml.MappingNode || longForm(v) {
			continue
		}
		mm, r, j := find(v, strings.TrimPrefix(key, k+"."))
		if j >= 0 {
			return mm, r, j
		}
		if deepest == m {
			deepest, rest = mm, r
		}
	}
	return deepest, rest, -1
}

// longForm says whether the map v is the long form of a value {value, why, by}.
func longForm(v *yaml.Node) bool {
	for i := 0; i+1 < len(v.Content); i += 2 {
		if v.Content[i].Value == "value" {
			return true
		}
	}
	return false
}

// encode writes the document with an indent of two; an empty map is an empty file.
func encode(doc *yaml.Node) []byte {
	if len(doc.Content[0].Content) == 0 && doc.Content[0].HeadComment == "" && doc.HeadComment == "" {
		return nil
	}
	var b bytes.Buffer
	e := yaml.NewEncoder(&b)
	e.SetIndent(2)
	_ = e.Encode(doc)
	_ = e.Close()
	return b.Bytes()
}

// ChatSettings lists the chat settings in force that differ from their defaults, as `key=value`, by key. A push to dev
// names them in its merge commit (C18, F11). It gives the findings of the read for the push to report.
func ChatSettings(x sio.IO, schema Schema, chat string) ([]string, []api.Finding, error) {
	p := chatPath(chat)
	if p == "" {
		return nil, nil, nil
	}
	l, err := chatLayer(x, schema, chat)
	if err != nil {
		return nil, l.found, err
	}
	var out []string
	for _, e := range schema.entries([]layer{l}) {
		out = append(out, e.key+"="+e.text)
	}
	return out, l.found, nil
}
