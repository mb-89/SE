package settings

// This file is the card ST1.2: cfg get and cfg set, by key, key pattern or filter.

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/items/filter"
	"se/internal/msg"
)

// The requests the owner answers.
const (
	GetName = "cfg/get"
	SetName = "cfg/set"
)

func sorted[V any](m map[string]V) []string { return slices.Sorted(maps.Keys(m)) }

// row is one setting as a record of the filter.
type row struct{ s *msg.Settings }

func (r row) Property(name string) (any, bool) {
	v, ok := map[string]any{"key": r.s.Key, "value": r.s.Value, "source": r.s.Source, "by": r.s.By, "why": r.s.Why}[name]
	return v, ok
}
func (r row) File(string) (any, bool) { return nil, false }
func (r row) Resolve(string) string   { return "" }
func (r row) LinksOf(string) []string { return nil }
func (r row) SE(name string) (any, bool) {
	if name == "text" {
		return strings.ToLower(fmt.Sprint(r.s.Key, " ", r.s.Value)), true
	}
	return nil, false
}

// keyChars says whether q holds only the characters of a key and *.
func keyChars(q string) bool {
	return !strings.ContainsFunc(q, func(c rune) bool {
		return !strings.ContainsRune("*.-_", c) && (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9')
	})
}

// like says whether the key matches the pattern, where * stands for any run of characters, dots included.
func like(pattern, key string) bool {
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		return pattern == key
	}
	key, ok := strings.CutPrefix(key, parts[0])
	for _, p := range parts[1 : len(parts)-1] {
		i := strings.Index(key, p)
		if i < 0 {
			return false
		}
		key = key[i+len(p):]
	}
	return ok && strings.HasSuffix(key, parts[len(parts)-1])
}

// Match gives the settings of ss that the query matches: a registered key, a key pattern with *, else a filter (IF4.e).
func Match(ss []*msg.Settings, query string) ([]*msg.Settings, error) {
	pick := func(ok func(*msg.Settings) bool) []*msg.Settings {
		return slices.DeleteFunc(slices.Clone(ss), func(s *msg.Settings) bool { return !ok(s) })
	}
	if out := pick(func(s *msg.Settings) bool { return s.Key == query }); len(out) > 0 {
		return out, nil
	}
	if keyChars(query) && strings.Contains(query, "*") {
		return pick(func(s *msg.Settings) bool { return like(query, s.Key) }), nil
	}
	n, err := filter.Box(query)
	if err == nil {
		err = filter.Check(n)
	}
	if err != nil {
		return nil, &msg.Refusal{ID: "settings.query", Cause: "the query " + query + " cannot be read: " + err.Error(),
			Expectation: "a key, a key pattern with *, or a filter", Remedy: "give a key; se cfg get '*' lists them"}
	}
	run := filter.NewRunner(n)
	return pick(func(s *msg.Settings) bool { ok, err := run.Match(row{s}); return ok && err == nil }), nil
}

// noKey is the refusal of a query that names no one setting: it gives the keys it can mean (F11.g), or the command of a
// key that an older part of SE reads.
func (o *Service) noKey(ss []*msg.Settings, query string, near []*msg.Settings) error {
	const want = "a key that a manifest declares"
	if o.Elsewhere != nil && o.Elsewhere(query) {
		return &msg.Refusal{ID: "settings.key.old", Cause: "se cfg does not have the key " + query + ": an older part of SE reads it", Expectation: want,
			Remedy: "run se config show " + query + ", or se config set " + query + ` <value> --project --reason "<why>" in the shell`}
	}
	var keys, names []string
	for _, s := range ss {
		keys = append(keys, s.Key)
	}
	for _, s := range near {
		names = append(names, s.Key)
	}
	if len(names) == 0 {
		names = Closest(keys, query)
	}
	if len(names) > 6 {
		names = append(names[:6], "others")
	}
	remedy := "se cfg get '*' lists the keys"
	if len(names) > 0 {
		remedy = "give one of these keys: " + strings.Join(names, ", ")
	}
	return &msg.Refusal{ID: "settings.key.unknown", Cause: "no setting has the key " + query, Expectation: want, Remedy: remedy}
}

// messages gives ss as messages.
func messages(ss []*msg.Settings) []msg.Message {
	out := make([]msg.Message, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}

// get answers cfg/get: each setting the query matches, with its value, its source and who set it (F11.f).
func (o *Service) get(r *msg.Request) ([]msg.Message, error) {
	l, err := o.layers(o.files())
	if err != nil {
		return nil, err
	}
	ss, _ := l.in(r.Session)
	query := strings.TrimSpace(fmt.Sprint(r.Args["query"]))
	out, err := Match(ss, query)
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, o.noKey(ss, query, nil)
	}
	return messages(out), nil
}

// set answers cfg/set. Every refusal comes before the one write, so a refused set changes nothing. Only the person
// changes settings (C39), and a project setting carries the proof that a person asked for it.
func (o *Service) set(r *msg.Request) ([]msg.Message, error) {
	key, why := strings.TrimSpace(fmt.Sprint(r.Args["key"])), ""
	if w, ok := r.Args["why"].(string); ok {
		why = strings.TrimSpace(w)
	}
	batch, _ := r.Args["batch"].(bool)
	project, file := r.Args["scope"] == FromProject, ChatFile(r.Session)
	switch {
	case project && (r.Actor != "person" || r.Proof == ""):
		return nil, &msg.Refusal{ID: "settings.person-only", Cause: "a project setting is set in the shell",
			Expectation: "the person sets a project setting",
			Remedy:      "type se cfg set ... --project in the shell"}
	case r.Actor != "person":
		return nil, &msg.Refusal{ID: "settings.person-only", Cause: "only the person changes settings (C39)", Expectation: "a set that the person typed",
			Remedy: fmt.Sprintf(`ask the person to type /se:cfg set %s %v --why "<why>" in this chat, or se cfg set with --project in the shell`, key, r.Args["value"])}
	case !project && file == "":
		return nil, &msg.Refusal{ID: "settings.no-chat", Cause: "the shell has no chat; give --project", Expectation: "a chat setting comes from a chat",
			Remedy: "give --project, or type the command in the chat"}
	case project && why == "":
		return nil, &msg.Refusal{ID: "settings.no-reason", Cause: "a project setting needs its reason", Expectation: "a set with --why",
			Remedy: `type it again with --why "<why>"`}
	}
	now := o.files()
	if len(now) == 0 {
		return nil, &msg.Refusal{ID: "settings.no-project", Cause: "this folder is no SE project: SE keeps no settings here",
			Expectation: ProjectFile + " at the top of the project, with the key project:", Remedy: "se new makes it an SE project"}
	}
	for _, f := range now { // an edit of a file that does not read would drop what the person wrote
		if _, probs := parse(f.path, f.data); f.err != nil || len(probs) > 0 && (f.path == file || project && f.chat == "") {
			return nil, &msg.Refusal{ID: "settings.file.form", Cause: f.path + " does not read as settings", Expectation: "a settings file in YAML",
				Remedy: "fix " + f.path + " first; se status W names the line"}
		}
	}
	l, err := o.layers(now)
	if err != nil {
		return nil, err
	}
	ss, _ := l.in(r.Session)
	matched, err := Match(ss, key)
	switch {
	case err != nil:
		return nil, err
	case len(matched) == 0, matched[0].Key != key && keyChars(key) && !strings.Contains(key, "*"):
		return nil, o.noKey(ss, key, matched) // a bare word is a filter too, and it names no setting the person means
	case len(matched) > 1 && !batch:
		return nil, &msg.Refusal{ID: "settings.key.many", Cause: fmt.Sprintf("the key matches %d settings and a batch write needs --batch", len(matched)),
			Expectation: "a key that matches more than one setting comes with --batch",
			Remedy:      "give --batch, or a key that matches one setting"}
	}
	values := make([]*yaml.Node, len(matched))
	params := map[string]Param{}
	for _, p := range l.params {
		params[p.Key] = p
	}
	guards := false
	for i, s := range matched {
		p := params[s.Key]
		guards = guards || p.Guard
		if p.Guard && why == "" { // also for the default: the contract gives every guard set its reason
			return nil, &msg.Refusal{ID: "settings.no-reason", Cause: "the guard " + s.Key + " needs a reason", Expectation: "a set of a guard with --why",
				Remedy: `type it again with --why "<why>"`}
		}
		v, refused := p.take(typed(p, r.Args["value"]), why, "se cfg set")
		if refused != nil {
			return nil, refused
		}
		values[i] = &yaml.Node{}
		if err := values[i].Encode(v); err != nil {
			return nil, err
		}
		values[i] = Long(values[i], why)
	}
	if project {
		file = ProjectFile
	}
	err = o.Files.Update(file, ModuleName, func(b []byte) ([]byte, error) {
		for i, s := range matched {
			module := ""
			if p := params[s.Key]; project && !p.Core {
				module = p.Module
			}
			b = SetKey(b, module, s.Key, values[i])
		}
		return b, nil
	})
	if err != nil {
		return nil, err
	}
	if guards || !project {
		o.log(r, key, guards)
	}
	if err := o.Follow(); err != nil {
		return nil, err
	}
	if l, err = o.layers(o.files()); err != nil {
		return nil, err
	}
	ss, _ = l.in(r.Session)
	by := map[string]*msg.Settings{}
	for _, s := range ss {
		by[s.Key] = s
	}
	out := make([]*msg.Settings, len(matched))
	for i, s := range matched {
		out[i] = by[s.Key]
		out[i].Was = s.Value
	}
	return messages(out), nil
}

// typed gives the value of the command, a text, in the type of the parameter: 3 is a number for an int, and on stays a
// text for a parameter whose schema takes a text. The default says which kind a schema of several kinds means.
func typed(p Param, v any) any {
	s, ok := v.(string)
	if !ok {
		return v
	}
	if _, isText := p.Default().(string); isText {
		return v
	}
	var out any
	if yaml.Unmarshal([]byte(s), &out) != nil || out == nil {
		return v
	}
	return out
}

// Long gives the long form of a value, {value, why, by}: a set replaces the reason of the value before it too.
func Long(v *yaml.Node, why string) *yaml.Node {
	n := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Style: yaml.FlowStyle}
	for _, f := range []struct {
		k string
		v *yaml.Node
	}{{"value", v}, {"why", scalarNode(why)}, {"by", scalarNode("person")}} {
		if f.v.Value != "" || f.k == "value" {
			n.Content = append(n.Content, scalarNode(f.k), f.v)
		}
	}
	return n
}

func scalarNode(s string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s}
}

// log appends the change to the log of its chat; the shell has no chat. A guard's change is an override. The set stands
// when the log takes no line: its reason is in the file.
func (o *Service) log(r *msg.Request, key string, guard bool) {
	e := &msg.Log{Session: r.Session, Kind: "operation", Text: fmt.Sprintf("cfg set %s %v (%v)", key, r.Args["value"], r.Args["scope"])}
	if e.Session == "" {
		e.Session = "shell"
	}
	if guard {
		e.Kind = "override"
		e.Text += ": " + fmt.Sprint(r.Args["why"])
	}
	_, _ = o.Port.Call("log/append", e)
}
