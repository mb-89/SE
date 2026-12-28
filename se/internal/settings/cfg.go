package settings

// This file is the card ST1.2: cfg get and cfg set, by key, key pattern or filter.

import (
	"cmp"
	"fmt"
	"maps"
	"path"
	"regexp"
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

// Keys gives those of the keys that the query of a set names: the key itself, or a pattern with *.
func Keys(keys []string, query string) []string {
	return slices.DeleteFunc(slices.Clone(keys), func(k string) bool { return !like(query, k) })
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
	if len(out) == 1 && out[0].Key == query && out[0].Source != FromProject && out[0].Source != FromSession {
		s := *out[0]
		s.Note, out = l.misplaced(query), []*msg.Settings{&s}
	}
	return messages(out), nil
}

// misplaced says of a setting at its default that a file has a value with its name that SE does not use, such as size: full in the
// wrong place of se.yaml; "" for none.
func (l layers) misplaced(key string) string {
	name := regexp.MustCompile(`\b` + regexp.QuoteMeta(key[strings.LastIndex(key, ".")+1:]) + `\b`)
	_, probs := l.effective()
	for _, p := range probs {
		if name.MatchString(p.Cause) {
			return "a value that has no effect: " + p.Cause + "; remedy: " + p.Remedy
		}
	}
	return ""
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

// byWord gives the person's yes to the change, or the question to send to them.
func (o *Service) byWord(chat string, c Change) (Taken, error) {
	t := o.Words.Take(chat, c)
	switch {
	case t.Words != "":
		return t, nil
	case t.Question == "":
		return t, personOnly(c.Key, c.Value, c.Scope == FromProject)
	}
	cause := "nothing is changed yet: SE asks the person first"
	if t.Doubt != "" {
		cause += " (" + t.Doubt + ")"
	}
	return t, msg.Refuse(errid.SettingsAsk, cause, "the person types "+t.Answer,
		"send the next line to the person as your whole message, word for word, with nothing before or after it, and end your turn. "+
			"When they typed "+t.Answer+", call again with the same words.\n"+t.Question)
}

// before gives the value of a setting that holds now, also where the flow raises it.
func (o *Service) before(p Param, s *msg.Settings) any {
	if p.InFlow != "" && s.Source == FromDefault && o.flow() {
		return p.InFlow
	}
	return s.Value
}

// set answers cfg/set. Every refusal comes before the one write, so a refused set changes nothing. The person and an agent
// change settings, and each change has its record (record.go). One kind is the person's: to make a wall towards the outside weaker
// (Walls). An agent does that only with the person's own typed words (words.go).
func (o *Service) set(r *msg.Request) ([]msg.Message, error) {
	o.changing.Lock()
	defer o.changing.Unlock()
	key, why := strings.TrimSpace(fmt.Sprint(r.Args["key"])), ""
	if w, ok := r.Args["why"].(string); ok {
		why = strings.TrimSpace(w)
	}
	batch, _ := r.Args["batch"].(bool)
	project, file, agent := r.Args["scope"] == FromProject, ChatFile(r.Session), r.Actor == "agent"
	switch {
	case !agent && r.Actor != "person":
		return nil, personOnly(key, r.Args["value"], project)
	case project && !agent && r.Proof == "":
		return nil, msg.Refuse(errid.SettingsPersonOnly, "a project setting is set in the shell",
			"the person sets a project setting",
			"type se cfg set ... --project in the shell")
	case !project && file == "":
		return nil, msg.Refuse(errid.SettingsNoChat, "the shell has no chat; give --project", "a chat setting comes from a chat",
			"give --project, or type the command in the chat")
	}
	now := o.files()
	if len(now) == 0 {
		return nil, noProject()
	}
	for _, f := range now { // an edit of a file that does not read would drop what the person wrote
		if _, probs := parse(f.path, f.data); f.err != nil || len(probs) > 0 && (f.path == file || project && f.chat == "") {
			return nil, noRead(f.path)
		}
	}
	if err := o.Follow(); err != nil { // a change by hand comes on record before this one
		return nil, err
	}
	l, err := o.layers(now)
	if err != nil {
		return nil, err
	}
	chat, scope := r.Session, FromSession // the layer that changes: a project setting has its old value from the project, whatever the chat has
	if project {
		chat, scope, file = "", FromProject, ProjectFile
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
	}
	params := map[string]Param{}
	for _, p := range l.params {
		params[p.Key] = p
	}
	opens := func(s *msg.Settings) bool {
		return o.IsWall(s.Key) && weaker(o.before(params[s.Key], s), typed(params[s.Key], r.Args["value"]))
	}
	var left []msg.Message              // the walls that a batch of an agent does not make weaker
	if agent && matched[0].Key != key { // a pattern or a filter names no wall by accident, and is no way around the question
		matched = slices.DeleteFunc(slices.Clone(matched), func(s *msg.Settings) bool {
			if !opens(s) {
				return false
			}
			c := *s
			c.Note = "left as it is: only the person makes it weaker, by its own name"
			left = append(left, &c)
			return true
		})
		if len(matched) == 0 {
			return nil, personOnly(left[0].(*msg.Settings).Key, r.Args["value"], project)
		}
	}
	byWord, name := agent && opens(matched[0]), shown(path.Base(o.Top))
	if v, isText := r.Args["value"].(string); byWord && (batch || NeverByWord(key) || ChatFile(r.Session) == "" || isText && !sayable(v)) {
		return nil, personOnly(key, r.Args["value"], project)
	}
	if !byWord && project && why == "" {
		return nil, msg.Refuse(errid.SettingsNoReason, "a project setting needs its reason", "a set with --why",
			`type it again with --why "<why>"`)
	}
	reason := why
	if byWord {
		reason = agentsWhy // for the checks below; the person's words take its place
	}
	values := make([]*yaml.Node, len(matched))
	taken := make([]any, len(matched))
	for i, s := range matched {
		p := params[s.Key]
		if p.Guard && reason == "" { // also for the default: the contract gives every guard set its reason
			return nil, msg.Refuse(errid.SettingsNoReason, "the guard "+s.Key+" needs a reason", "a set of a guard with --why",
				`type it again with --why "<why>"`)
		}
		value := typed(p, r.Args["value"])
		if byWord && fmt.Sprint(value) != fmt.Sprint(r.Args["value"]) { // 010 is no 10: the question must read as what SE sets
			return nil, personOnly(key, r.Args["value"], project)
		}
		v, refused := p.take(value, reason, "se cfg set")
		if refused != nil {
			return nil, refused
		}
		values[i], taken[i] = &yaml.Node{}, v
		if err := values[i].Encode(v); err != nil {
			return nil, err
		}
	}
	by := r.Actor
	if byWord { // last, for it spends the order
		s := matched[0]
		t, err := o.byWord(r.Session, Change{o.Top, key, fmt.Sprint(o.before(params[s.Key], s)), fmt.Sprint(r.Args["value"]), scope})
		if err != nil {
			return nil, err
		}
		why, name, by = t.Words, t.Project, "person" // it is their change: the agent only carried it out
	}
	at := o.now()
	cs := make([]change, len(matched))
	var mine map[string]Entry // the entries of the file that changes
	for _, f := range now {
		if f.path == file {
			mine, _ = parse(f.path, f.data)
		}
	}
	for i, s := range matched {
		was := o.before(params[s.Key], s)
		c := change{record: record{At: at, By: by, Session: r.Session, In: file, Key: s.Key, Was: was, Value: taken[i], Why: why},
			entry: Long(values[i], mark{why, by, wasOf(mine[s.Key], s.Key, by, was), at})}
		if p := params[s.Key]; project && !p.Core {
			c.Module = p.Module
		}
		cs[i] = c
	}
	done, err := o.make(r, cs, byWord)
	if err != nil {
		return nil, err
	}
	out, err := o.told(r, done)
	if o.Top != "" {
		for _, m := range out {
			m.(*msg.Settings).Project = name
		}
	}
	return append(out, left...), err
}

// flow says whether the project has the flow tool, which raises some guards above their default.
func (o *Service) flow() bool {
	names, err := o.Files.List(".flow/")
	return err == nil && slices.Contains(names, "flow.html")
}

// unkept refuses a change that cannot be written around what a person wrote in the file.
func unkept(file string, err error) error {
	return msg.Refuse(errid.SettingsFileForm, file+": "+err.Error(), "a change of a setting keeps all else in the file",
		"change the setting in "+file+" by hand")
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

// mark is what the long form of a value says beside it: why, who set it, the value before and when. at is "" where nobody knows it.
type mark struct {
	why, by string
	was     any
	at      string
}

// Marked gives the long form of a value that by, the person or an agent, set at the time at in place of was.
func Marked(v *yaml.Node, why, by string, was any, at string) *yaml.Node {
	return Long(v, mark{why, by, was, at})
}

// Long gives the long form of a value, {value, why, by, was, at}: a set replaces the words of the value before it too.
func Long(v *yaml.Node, m mark) *yaml.Node {
	n := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map", Style: yaml.FlowStyle, Content: []*yaml.Node{scalarNode("value"), v}}
	put := func(k string, v *yaml.Node) { n.Content = append(n.Content, scalarNode(k), v) }
	if m.why != "" {
		put("why", scalarNode(m.why))
	}
	put("by", scalarNode(m.by))
	if m.at != "" {
		was := &yaml.Node{}
		if m.was != nil && was.Encode(m.was) == nil {
			put("was", was)
		}
		put("at", scalarNode(m.at))
	}
	return n
}

func scalarNode(s string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: s}
}

// log appends the change to the log of its chat; the shell has no chat. A guard's change is an override. The set stands
// when the log takes no line: its record has the words.
func (o *Service) log(r *msg.Request, d record) {
	scope := FromProject
	if d.In != ProjectFile {
		scope = FromSession
	}
	value := fmt.Sprint(d.Value)
	if d.Value == nil {
		value = "(not set)"
	}
	e := &msg.Log{Session: cmp.Or(r.Session, "shell"), Kind: "operation",
		Text: fmt.Sprintf("cfg set %s %s (%s) #%d by the %s, it was %v: %s", d.Key, value, scope, d.No, d.By, d.Was, cmp.Or(d.Why, "no reason given"))}
	if IsGuard(d.Key) {
		e.Kind = "override"
	}
	_, _ = o.Port.Call("log/append", e)
}
