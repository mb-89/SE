// Package help is the element Help (EX1.1, DEC-U1). It answers help/ask from the help entries of the value
// registry/manifests: each command and parameter, and each manifest's terms, topics and rules. Help names the
// command that does what is asked, and runs nothing.
package help

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io/port"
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
	Kind    string // command, parameter, error, term, topic or rule; module; template or field, from the templates
	Text    string
	See     []string
	Places  map[string]string // a command's places
	Purpose string            // a command's purpose
	Name    string            // of an entry of the register, which a refusal names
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
		for _, e := range m.Help {
			x := Entry{Element: m.Element, Topic: e.Topic, Kind: e.Kind, Text: e.Text, See: e.See, Name: e.Name}
			for _, c := range m.Commands {
				if c.Name == e.Topic && e.Kind == "command" {
					x.Places, x.Purpose = c.Places, c.Purpose
				}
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
	if hit := matching(es, func(e Entry) bool { return strings.ToLower(e.Topic) == low }); len(hit) > 0 {
		return one(hit)
	}
	es = matching(es, func(e Entry) bool { return e.Kind != kindModule })
	if hit := matching(es, func(e Entry) bool { return e.Name == low }); len(hit) > 0 { // a refusal names the rule by its name (ER1.2)
		a := one(hit[:1])
		a.Text = "This is " + hit[0].Topic + ". " + a.Text
		return a
	}
	for _, g := range cli.Gone() {
		if g.Name == strings.TrimPrefix(low, "se ") {
			return &msg.Answer{Text: "se " + g.Name + " is gone. In its place: " + g.Do}
		}
	}

	qw := words(q)
	var hit []Entry
	size := 1
	for _, e := range es {
		tw := words(e.Topic)
		if len(tw) < size || slices.ContainsFunc(tw, func(w string) bool { return !slices.Contains(qw, w) }) {
			continue
		}
		if len(tw) > size {
			hit = nil
		}
		hit, size = append(hit, e), len(tw)
	}
	if len(hit) > 0 && !slices.ContainsFunc(hit, func(e Entry) bool { return e.Topic != hit[0].Topic }) { // two topics that fit alike are no answer
		return one(hit)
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
	return slices.SortedStableFunc(slices.Values(matching(es, func(e Entry) bool {
		topic, text, n := words(e.Topic), words(e.Text), 0
		for _, w := range qw {
			if slices.Contains(topic, w) {
				n += 1000
			} else if slices.Contains(text, w) {
				n++
			}
		}
		if n == 0 || e.Kind == "template" { // SE's own items: no command makes one, so a search offers the documents only
			return false
		}
		score[e.Kind+" "+e.Topic] = n // two modules can have the topic: one that does not fit takes nothing from the other
		return true
	})), func(a, b Entry) int { return score[b.Kind+" "+b.Topic] - score[a.Kind+" "+a.Topic] })
}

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
	s := ""
	if r := Reach(e); r != "" {
		s = " " + r
	}
	if len(e.See) > 0 {
		s += " See also: se help " + strings.Join(e.See, ", se help ") + "."
	}
	return s
}

// Reach says how to reach what an entry describes: the command in its places, or the value of a key. "" for the others.
func Reach(e Entry) string {
	switch e.Kind {
	case "command":
		var at []string
		for _, way := range [][2]string{
			{resolve.PlaceShell, "se " + e.Topic + " in the shell"},
			{resolve.PlaceSession, "/se:" + e.Topic + " in a session"},
			{resolve.PlaceTool, "the agent's tool " + resolve.Tool{Command: resolve.Command{Name: e.Topic}}.AgentName()},
		} {
			if _, ok := e.Places[way[0]]; ok {
				at = append(at, way[1])
			}
		}
		if len(at) > 0 {
			return "Call it: " + strings.Join(at, ", ") + ". Help does not run it."
		}
	case "parameter":
		by := ""
		if e.Element != "" {
			by = "Declared by the element " + e.Element + ". "
		}
		return by + "For its value and its source: se cfg get " + e.Topic + "."
	}
	return ""
}

// general is the help with no question: how to search, then one line per command with its purpose (H5).
func general(es []Entry) *msg.Answer {
	var lines []string
	for _, e := range es {
		if e.Kind == "command" {
			lines = append(lines, e.Topic+": "+cmp.Or(e.Purpose, Sentence(e.Text)))
		}
	}
	return &msg.Answer{Lines: lines,
		Text: "se help <words> searches the help of every command, setting, rule, term and topic; in a session, " +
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
	for _, f := range strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '.' && r != '-'
	}) {
		for _, w := range append([]string{strings.Trim(f, ".-")}, strings.FieldsFunc(f, func(r rune) bool { return r == '.' || r == '-' })...) {
			if w == "" || short(w) {
				continue
			}
			if len(w) > 3 && strings.HasSuffix(w, "s") && !strings.HasSuffix(w, "ss") {
				w = strings.TrimSuffix(w, "s")
			}
			if !slices.Contains(out, w) {
				out = append(out, w)
			}
		}
	}
	return out
}
