package settings

// This file is the card ST1.2: cfg get and cfg set, by key, key pattern or filter.

import (
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"se/internal/errid"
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
		return nil, msg.Refuse(errid.SettingsQuery, "the query "+query+" cannot be read: "+err.Error(),
			"a key, a key pattern with *, or a filter", "give a key; se cfg get '*' lists them")
	}
	run := filter.NewRunner(n)
	return pick(func(s *msg.Settings) bool { ok, err := run.Match(row{s}); return ok && err == nil }), nil
}

// noKey is the refusal of a query that names no one setting: it gives the keys it can mean (F11.g), or the command of a
// key that an older part of SE reads.
func (o *Service) noKey(es []errid.Entry, ss []*msg.Settings, query string, near []*msg.Settings) error {
	const want = "a key that a manifest declares"
	if r := NoLevel(es, query, "se cfg"); r != nil {
		return r
	}
	if o.Elsewhere != nil && o.Elsewhere(query) {
		return msg.Refuse(errid.SettingsKeyOld, "se cfg does not have the key "+query+": an older part of SE reads it", want,
			"run se config show "+query+", or se config set "+query+` <value> --project --reason "<why>" in the shell`)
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
	return msg.Refuse(errid.SettingsKeyUnknown, "no setting has the key "+query, want, remedy)
}

// messages gives ss as messages.
func messages(ss []*msg.Settings) []msg.Message {
	out := make([]msg.Message, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}

// get answers cfg/get: each setting the query matches, with its value, its source and who set it (F11.f). It looks at
// the files first: from its answer on, settings/effective holds what it gives.
func (o *Service) get(r *msg.Request) ([]msg.Message, error) {
	if err := o.Follow(); err != nil {
		return nil, err
	}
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
		return nil, o.noKey(l.es, ss, query, nil)
	}
	return messages(out), nil
}

// agentsWhy stands for the reason of an agent's set until the person's words are found. No file gets it.
const agentsWhy = "the words of the person"

// personOnly is the refusal of an agent's set that no word of the person opens.
func personOnly(key string, value any, project bool) *msg.Refusal {
	remedy := fmt.Sprintf(`ask the person to type /se:cfg set %s %v --why "<why>" in this chat, or se cfg set with --project in the shell`, key, value)
	if project {
		remedy = "type se cfg set ... --project in the shell"
	}
	return msg.Refuse(errid.SettingsPersonOnly, "only the person makes this change, by a command of their own",
		"a command that the person typed", remedy)
}

// byWord gives the words of the person that order the change, or the refusal with the one question to ask them.
func (o *Service) byWord(chat string, c Change) (Taken, error) {
	if !sayable(c.Value) {
		return Taken{}, personOnly(c.Key, c.Value, c.Scope == FromProject)
	}
	t := o.Words.Take(chat, c)
	if t.Cause == "" {
		return t, nil
	}
	remedy := "the person types /se:cfg set " + c.Key + " " + c.Value + ` --why "<why>" in this chat`
	if c.Scope == FromProject {
		remedy = "the person types se cfg set ... --project in the shell"
	}
	if t.Question != "" {
		remedy += "; or send a last message that is only this question, with nothing before or after it and no question box, and call again " +
			"when the person typed yes (a tapped answer does not count): " + t.Question
	}
	if t.Place != "" {
		remedy = "call again with the scope that the person named: " + t.Place
	}
	return t, msg.Refuse(errid.SettingsPersonOnly, t.Cause, "the person's last typed message orders exactly this change, or says yes to its question", remedy)
}

// before gives the value of a setting that holds now, also where the flow raises it.
func (o *Service) before(p Param, s *msg.Settings) any {
	if p.InFlow != "" && s.Source == FromDefault && o.flow() {
		return p.InFlow
	}
	return s.Value
}

// set answers cfg/set. Every refusal comes before the one write, so a refused set changes nothing. The person changes
// settings: by a command, where a project setting carries the proof of a person, or by their own typed words, which an
// agent carries out (words.go).
func (o *Service) set(r *msg.Request) ([]msg.Message, error) {
	key, why := strings.TrimSpace(fmt.Sprint(r.Args["key"])), ""
	if w, ok := r.Args["why"].(string); ok {
		why = strings.TrimSpace(w)
	}
	batch, _ := r.Args["batch"].(bool)
	project, file := r.Args["scope"] == FromProject, ChatFile(r.Session)
	byWord := r.Actor != "person"
	if byWord {
		why = agentsWhy // for the checks below; the person's words take its place
	}
	if v, isText := r.Args["value"].(string); byWord && !NeverByWord(key) && file != "" && !batch && isText && !sayable(v) {
		return nil, personOnly(key, v, project)
	}
	switch {
	case byWord && (r.Actor != "agent" || file == "" || batch || strings.Contains(key, "*") || NeverByWord(key)):
		return nil, personOnly(key, r.Args["value"], project)
	case project && !byWord && r.Proof == "":
		return nil, msg.Refuse(errid.SettingsPersonOnly, "a project setting is set in the shell",
			"the person sets a project setting",
			"type se cfg set ... --project in the shell")
	case !project && file == "":
		return nil, msg.Refuse(errid.SettingsNoChat, "the shell has no chat; give --project", "a chat setting comes from a chat",
			"give --project, or type the command in the chat")
	case project && why == "":
		return nil, msg.Refuse(errid.SettingsNoReason, "a project setting needs its reason", "a set with --why",
			`type it again with --why "<why>"`)
	}
	now := o.files()
	if len(now) == 0 {
		return nil, msg.Refuse(errid.SettingsNoProject, "this folder is no SE project: SE keeps no settings here",
			ProjectFile+" at the top of the project, with the key project:", "se new makes it an SE project")
	}
	for _, f := range now { // an edit of a file that does not read would drop what the person wrote
		if _, probs := parse(f.path, f.data); f.err != nil || len(probs) > 0 && (f.path == file || project && f.chat == "") {
			return nil, msg.Refuse(errid.SettingsFileForm, f.path+" does not read as settings", "a settings file in YAML",
				"fix "+f.path+" first; se status W names the line")
		}
	}
	l, err := o.layers(now)
	if err != nil {
		return nil, err
	}
	chat := r.Session // the layer that changes: a project setting has its old value from the project, whatever the chat has
	if project {
		chat = ""
	}
	ss, _ := l.in(chat)
	matched, err := Match(ss, key)
	switch {
	case err != nil:
		return nil, err
	case len(matched) == 0, matched[0].Key != key && keyChars(key) && !strings.Contains(key, "*"):
		return nil, o.noKey(l.es, ss, key, matched) // a bare word is a filter too, and it names no setting the person means
	case len(matched) > 1 && !batch:
		return nil, msg.Refuse(errid.SettingsKeyMany, fmt.Sprintf("the key matches %d settings and a batch write needs --batch", len(matched)),
			"a key that matches more than one setting comes with --batch",
			"give --batch, or a key that matches one setting")
	case byWord && matched[0].Key != key: // a filter names no key, and one that names a guard of the lock is no way around it
		return nil, o.noKey(l.es, ss, key, matched)
	}
	values := make([]*yaml.Node, len(matched))
	params := map[string]Param{}
	for _, p := range l.params {
		params[p.Key] = p
	}
	guards, name := false, shown(path.Base(o.Top))
	for i, s := range matched {
		p := params[s.Key]
		guards = guards || p.Guard
		if p.Guard && why == "" { // also for the default: the contract gives every guard set its reason
			return nil, msg.Refuse(errid.SettingsNoReason, "the guard "+s.Key+" needs a reason", "a set of a guard with --why",
				`type it again with --why "<why>"`)
		}
		value := typed(p, r.Args["value"])
		if byWord && fmt.Sprint(value) != fmt.Sprint(r.Args["value"]) { // 010 is no 10: the question must read as what SE sets
			return nil, personOnly(key, r.Args["value"], project)
		}
		v, refused := p.take(value, why, "se cfg set")
		if refused != nil {
			return nil, refused
		}
		values[i] = &yaml.Node{}
		if err := values[i].Encode(v); err != nil {
			return nil, err
		}
	}
	if byWord { // last, for it spends the order
		scope := FromSession
		if project {
			scope = FromProject
		}
		s := matched[0]
		t, err := o.byWord(r.Session, Change{o.Top, key, fmt.Sprint(o.before(params[s.Key], s)), fmt.Sprint(r.Args["value"]), scope})
		if err != nil {
			return nil, err
		}
		why, name = t.Words, t.Project
	}
	for i := range values {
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
	if guards || !project || byWord {
		o.log(r, key, why, guards)
	}
	if err := o.Follow(); err != nil {
		return nil, err
	}
	if l, err = o.layers(o.files()); err != nil {
		return nil, err
	}
	ss, _ = l.in(chat)
	by := map[string]*msg.Settings{}
	for _, s := range ss {
		by[s.Key] = s
	}
	out := make([]*msg.Settings, len(matched))
	for i, s := range matched {
		out[i] = by[s.Key]
		out[i].Was = o.before(params[s.Key], s)
		if o.Top != "" {
			out[i].Project = name
		}
	}
	return messages(out), nil
}

// flow says whether the project has the flow tool, which raises some guards above their default.
func (o *Service) flow() bool {
	names, err := o.Files.List(".flow/")
	return err == nil && slices.Contains(names, "flow.html")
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
func (o *Service) log(r *msg.Request, key, why string, guard bool) {
	e := &msg.Log{Session: r.Session, Kind: "operation", Text: fmt.Sprintf("cfg set %s %v (%v)", key, r.Args["value"], r.Args["scope"])}
	if e.Session == "" {
		e.Session = "shell"
	}
	if guard {
		e.Kind = "override"
	}
	if guard || r.Actor != "person" {
		e.Text += ": " + why
	}
	_, _ = o.Port.Call("log/append", e)
}
