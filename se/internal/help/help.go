// Package help is the element Help (EX1.1, DEC-U1). It answers help/ask from the help entries of the value
// registry/manifests: each command, parameter and guard, and each manifest's terms, topics and rules. Help names the
// command that does what is asked, and runs nothing.
package help

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/sedoc"
	"se/std"
)

// The standard names of the instance help (the wiring).
const (
	Name          = "help/ask"
	ManifestsName = "registry/manifests"
)

// Entry is one help entry with what help needs to name the way to it.
type Entry struct {
	Element string
	Topic   string
	Kind    string // command, parameter, guard, error, term, topic or rule; module; template or field, from the templates
	Text    string
	See     []string
	Places  map[string]string // a command's places
	Purpose string            // a command's purpose
	Was     []string          // the IDs that an error or a rule had before
}

// manifests gives the manifests that the items of registry/manifests hold, in their order.
func manifests(items []*msg.Item) ([]resolve.Manifest, error) {
	var out []resolve.Manifest
	for _, it := range items {
		b, err := json.Marshal(it.Fields)
		var m resolve.Manifest
		if err == nil {
			err = json.Unmarshal(b, &m)
		}
		if err != nil {
			return nil, msg.Refuse(errid.ResolveManifest, it.Path+": the item's fields are no manifest: "+err.Error(),
				"an item of registry/manifests with the fields of "+resolve.Template,
				"check the writer of registry/manifests")
		}
		out = append(out, m)
	}
	return out, nil
}

// entries gives the help entries of the manifests, in their order. A command entry carries the command's places and purpose.
func entries(ms []resolve.Manifest) []Entry {
	var out []Entry
	for _, m := range ms {
		cmds := map[string]resolve.Command{}
		for _, c := range m.Commands {
			cmds[c.Name] = c
		}
		for _, e := range m.Help {
			x := Entry{Element: m.Element, Topic: e.Topic, Kind: e.Kind, Text: e.Text, See: e.See, Was: e.Was}
			if c, ok := cmds[e.Topic]; ok && e.Kind == "command" {
				x.Places, x.Purpose = c.Places, c.Purpose
			}
			out = append(out, x)
		}
	}
	return out
}

// EntriesOf gives the entries of a value of registry/manifests as a reader gets it. While no writer answers and the
// hub holds no default, the manifests built into SE are read (H8).
func EntriesOf(v sio.Value) ([]Entry, error) {
	ms, err := manifestsOf(v)
	return entries(ms), err
}

func manifestsOf(v sio.Value) ([]resolve.Manifest, error) {
	var items []*msg.Item
	for _, m := range v.Messages {
		it, ok := m.(*msg.Item)
		if !ok {
			return nil, msg.Refuse(errid.MsgType, fmt.Sprintf("registry/manifests holds a %s, not an item", msg.NameOf(m)),
				"registry/manifests holds items", "check the writer of registry/manifests")
		}
		items = append(items, it)
	}
	if len(items) == 0 && !v.Provided {
		var err error
		if items, err = resolve.Value(resolve.Builtin()); err != nil {
			return nil, err
		}
	}
	return manifests(items)
}

// Serve answers help/ask on the port of the instance help until stop. The templates are those of se-std and those of the
// project, whose files f reaches; they load at the first ask, and the project's again when they change.
func Serve(p sio.HubPort, f sio.Files) (stop func(), err error) {
	docs := &sedoc.Service{Std: std.FS, Files: f}
	return p.Answer(Name, func(ask msg.Message) ([]msg.Message, error) { return Ask(p, docs.ItemTemplates(), ask) })
}

// Ask answers one ask of help/ask. It reads registry/manifests and settings/effective from p on each ask and keeps
// neither (DEC-U46). A setting key or a field of a template of ts gets the resolve answer (EX1.2, EX1.3); each
// template of ts has a help entry. It writes nothing.
func Ask(p sio.HubPort, ts Templates, ask msg.Message) ([]msg.Message, error) {
	r, ok := ask.(*msg.Request)
	if !ok {
		return nil, outside(fmt.Sprintf("the ask is a %s", msg.NameOf(ask)))
	}
	question := ""
	for k, v := range r.Args {
		s, ok := v.(string)
		switch {
		case k != "question":
			return nil, outside("the argument " + k + " is not one of help/ask")
		case !ok:
			return nil, outside(fmt.Sprintf("the question is a %T, not text", v))
		}
		question = s
	}
	v, err := p.Read(ManifestsName)
	if err != nil {
		return nil, err
	}
	ms, err := manifestsOf(v)
	if err != nil {
		return nil, err
	}
	es := slices.Concat(entries(ms), modules(ms), DocumentEntries(), TemplateEntries(ts))
	sv, err := p.Read(SettingsName)
	if err != nil {
		return nil, err
	}
	ss, err := SettingsOf(sv, r.Session)
	if err != nil {
		return nil, err
	}
	if a, ok := Resolve(ss, es, ts, question); ok {
		return []msg.Message{a}, nil
	}
	return []msg.Message{Answer(es, question)}, nil
}

func outside(cause string) *msg.Refusal {
	return msg.Refuse(errid.HelpQuestion, cause, "help/ask takes at most the argument question, a text",
		"ask with the question as text, or with no argument for the general help")
}

// Answer searches es for question (H2): a topic; else the entry whose topic words are all words of the question,
// the most words first; else a list of the entries with a word of the question; else no entry. No question gives
// the general help.
func Answer(es []Entry, question string) *msg.Answer {
	q := strings.TrimSpace(question)
	if q == "" {
		return general(es)
	}
	low := strings.ToLower(strings.TrimRight(q, "?!. "))
	named := func(topic string) []Entry {
		return matching(es, func(e Entry) bool { return strings.ToLower(e.Topic) == topic })
	}
	if hit := named(low); len(hit) > 0 {
		return one(hit)
	}
	es = matching(es, func(e Entry) bool { return e.Kind != kindModule })
	if hit := matching(es, func(e Entry) bool { return slices.Contains(e.Was, low) }); len(hit) > 0 { // an ID of before (ER1.7)
		a := one(hit[:1])
		a.Text = "This is " + hit[0].Topic + " now. " + a.Text
		return a
	}
	if hit := named(guard + low); len(hit) > 0 { // a refusal of a guard names it without the word guard (ER1.2)
		return one(hit)
	}
	if i := slices.IndexFunc(cli.Gone(), func(g cli.GoneCommand) bool { return g.Name == strings.TrimPrefix(low, "se ") }); i >= 0 {
		return &msg.Answer{Text: "se " + cli.Gone()[i].Name + " is gone. In its place: " + cli.Gone()[i].Do}
	}

	qw := words(q)
	best, size := "", 0
	tie := false
	for _, e := range es {
		tw := words(e.Topic)
		if len(tw) == 0 || !subset(tw, qw) {
			continue
		}
		switch {
		case len(tw) > size:
			best, size, tie = e.Topic, len(tw), false
		case len(tw) == size && e.Topic != best:
			tie = true
		}
	}
	if size > 0 && !tie {
		return one(matching(es, func(e Entry) bool { return e.Topic == best }))
	}
	if near := nearest(es, qw); len(near) > 0 {
		a := &msg.Answer{Text: fmt.Sprintf("no exact help entry for %q; %d entries match", q, len(near))}
		if len(near) > most {
			a.Text += fmt.Sprintf(", the nearest %d are here; se help <topic> gives one whole", most)
			near = near[:most]
		}
		for _, e := range near {
			a.Lines = append(a.Lines, fmt.Sprintf("%s (%s): %s", e.Topic, e.Kind, Sentence(e.Text)))
		}
		return a
	}
	if l := strings.TrimRight(q, "0123456789?*"); len(l) == 1 && l != q && l == strings.ToUpper(l) {
		return Answer(es, l) // a count of the status bar, such as N01: its letter
	}
	return &msg.Answer{
		Text: fmt.Sprintf("no help entry for %q; se help lists the commands, se help <word> searches the entries", q)}
}

// most is how many entries an answer lists: nobody reads more.
const most = 12

// everyday gives the words of a question that say nothing of its matter.
func everyday() []string {
	return words("how what where when which who why do does did is are can could should would i my me we you it its the this that to of in on for from with and or not get make use work se")
}

// nearest gives the entries that share a word with the question, the best first: a word in the topic counts more than one in
// the text. A question of nothing but everyday words is taken as it is.
func nearest(es []Entry, qw []string) []Entry {
	plain := everyday()
	if rest := slices.DeleteFunc(slices.Clone(qw), func(w string) bool { return slices.Contains(plain, w) }); len(rest) > 0 {
		qw = rest
	}
	score := map[string]int{}
	points := func(e Entry) int {
		topic, text, n := words(e.Topic), words(e.Text), 0
		for _, w := range qw {
			switch {
			case slices.Contains(topic, w):
				n += 1000
			case slices.Contains(text, w):
				n++
			}
		}
		return n
	}
	var out []Entry
	for _, e := range es {
		if e.Kind == "template" { // SE's own items: no command makes one, so a search offers the documents only
			continue
		}
		if n := points(e); n > 0 {
			score[e.Kind+" "+e.Topic] = n
			out = append(out, e)
		}
	}
	slices.SortStableFunc(out, func(a, b Entry) int { return score[b.Kind+" "+b.Topic] - score[a.Kind+" "+a.Topic] })
	return out
}

// guard starts the topic of a guard, before its name.
const guard = "guard."

func matching(es []Entry, ok func(Entry) bool) []Entry {
	var out []Entry
	for _, e := range es {
		if ok(e) {
			out = append(out, e)
		}
	}
	return out
}

// one answers with the entries of one topic, one paragraph each, and the way to each (H3, H4).
func one(es []Entry) *msg.Answer {
	var paras []string
	for _, e := range es {
		paras = append(paras, e.Text+way(e))
	}
	return &msg.Answer{Text: strings.Join(paras, "\n\n"), Link: "se help " + es[0].Topic}
}

// way says how to reach what an entry describes, and names the entries it sees.
func way(e Entry) string {
	var s []string
	if r := Reach(e); r != "" {
		s = append(s, r)
	}
	if len(e.See) > 0 {
		var see []string
		for _, x := range e.See {
			see = append(see, "se help "+x)
		}
		s = append(s, "See also: "+strings.Join(see, ", ")+".")
	}
	if len(s) == 0 {
		return ""
	}
	return " " + strings.Join(s, " ")
}

// Reach says how to reach what an entry describes: the command in its places, or the value of a key. "" for the others.
func Reach(e Entry) string {
	var s []string
	switch e.Kind {
	case "command":
		var at []string
		if _, ok := e.Places[resolve.PlaceShell]; ok {
			at = append(at, "se "+e.Topic+" in the shell")
		}
		if _, ok := e.Places[resolve.PlaceSession]; ok {
			at = append(at, "/se:"+e.Topic+" in a session")
		}
		if _, ok := e.Places[resolve.PlaceTool]; ok {
			at = append(at, "the agent's tool "+resolve.Tool{Command: resolve.Command{Name: e.Topic}}.AgentName())
		}
		if len(at) > 0 {
			s = append(s, "Call it: "+strings.Join(at, ", ")+". Help does not run it.")
		}
	case "parameter", "guard":
		if e.Element != "" {
			s = append(s, "Declared by the element "+e.Element+".")
		}
		s = append(s, "For its value and its source: se cfg get "+e.Topic+".")
	}
	return strings.Join(s, " ")
}

// general is the help with no question: how to search, then one line per command with its purpose (H5).
func general(es []Entry) *msg.Answer {
	var lines []string
	for _, e := range es {
		if e.Kind == "command" {
			p := e.Purpose
			if p == "" {
				p = Sentence(e.Text)
			}
			lines = append(lines, e.Topic+": "+p)
		}
	}
	return &msg.Answer{Lines: lines,
		Text: "se help <words> searches the help of every command, setting, guard, term and topic; in a session, " +
			"/se:help <question>. Help names the command that does what you ask, and runs nothing. The commands:"}
}

// Sentence gives the first sentence of a text.
func Sentence(text string) string {
	if i := strings.Index(text, ". "); i >= 0 {
		return text[:i+1]
	}
	return text
}

// short says whether w is a word a search leaves out.
func short(w string) bool {
	return slices.Contains([]string{"a", "an", "the", "is", "are", "was", "be", "what", "how", "why", "who", "when",
		"where", "which", "does", "do", "did", "can", "we", "i", "you", "my", "our", "it", "of", "to", "in", "on", "for",
		"and", "or", "with", "this", "that", "there", "me", "about"}, w)
}

// words gives the search words of s: lower case, split at anything but a letter, a digit, a dot or a hyphen, short
// words left out, a final s dropped. A word with a dot or a hyphen also gives its parts.
func words(s string) []string {
	var out []string
	add := func(w string) {
		w = strings.Trim(w, ".-")
		if w == "" || short(w) {
			return
		}
		if len(w) > 3 && strings.HasSuffix(w, "s") && !strings.HasSuffix(w, "ss") {
			w = strings.TrimSuffix(w, "s")
		}
		if !slices.Contains(out, w) {
			out = append(out, w)
		}
	}
	for _, f := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '.' && r != '-'
	}) {
		add(f)
		if strings.ContainsAny(strings.Trim(f, ".-"), ".-") {
			for _, part := range strings.FieldsFunc(f, func(r rune) bool { return r == '.' || r == '-' }) {
				add(part)
			}
		}
	}
	return out
}

// subset says whether every word of a is a word of b.
func subset(a, b []string) bool {
	for _, w := range a {
		if !slices.Contains(b, w) {
			return false
		}
	}
	return true
}
