// Package help is the element Help (EX1.1, DEC-U1). It answers help/ask from the help entries of the value
// registry/manifests: each command, parameter and guard, and each manifest's terms, topics and rules. Help names the
// command that does what is asked, and runs nothing.
package help

import (
	"encoding/json"
	"fmt"
	"path"
	"slices"
	"strings"
	"unicode"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/registry"
)

// The standard names of the instance help (wiring.yaml).
const (
	Name          = "help/ask"
	ManifestsName = "registry/manifests"
	QueryName     = "items/query"
	// TermTemplate is the template of a glossary term among the project's items (H6).
	TermTemplate = "term"
)

// Entry is one help entry with what help needs to name the way to it.
type Entry struct {
	Element string
	Topic   string
	Kind    string // command, parameter, guard, term, topic or rule
	Text    string
	See     []string
	Places  map[string]string // a command's places
	Purpose string            // a command's purpose
}

// Entries gives the help entries of the items of registry/manifests, in their order. A command entry carries the
// command's places and purpose.
func Entries(items []*msg.Item) ([]Entry, error) {
	var out []Entry
	for _, it := range items {
		b, err := json.Marshal(it.Fields)
		var m registry.Manifest
		if err == nil {
			err = json.Unmarshal(b, &m)
		}
		if err != nil {
			return nil, &msg.Refusal{Cause: it.Path + ": the item's fields are no manifest: " + err.Error(),
				Expectation: "an item of registry/manifests with the fields of " + registry.Template,
				Remedy:      "check the writer of registry/manifests"}
		}
		cmds := map[string]registry.Command{}
		for _, c := range m.Commands {
			cmds[c.Name] = c
		}
		for _, e := range m.Help {
			x := Entry{Element: m.Element, Topic: e.Topic, Kind: e.Kind, Text: e.Text, See: e.See}
			if c, ok := cmds[e.Topic]; ok && e.Kind == "command" {
				x.Places, x.Purpose = c.Places, c.Purpose
			}
			out = append(out, x)
		}
	}
	return out, nil
}

// EntriesOf gives the entries of a value of registry/manifests as a reader gets it. While no writer answers and the
// hub holds no default, the manifests built into SE are read (H8).
func EntriesOf(v sio.Value) ([]Entry, error) {
	var items []*msg.Item
	for _, m := range v.Messages {
		it, ok := m.(*msg.Item)
		if !ok {
			return nil, &msg.Refusal{Cause: fmt.Sprintf("registry/manifests holds a %s, not an item", msg.NameOf(m)),
				Expectation: "registry/manifests holds items", Remedy: "check the writer of registry/manifests"}
		}
		items = append(items, it)
	}
	if len(items) == 0 && !v.Provided {
		var err error
		if items, err = registry.Value(registry.Builtin()); err != nil {
			return nil, err
		}
	}
	return Entries(items)
}

// ReadManifestsRaw decodes one message of registry/manifests as the reader does: a newer major version is refused.
func ReadManifestsRaw(data []byte) error {
	m, err := msg.Decode(data)
	if err != nil {
		return err
	}
	_, err = EntriesOf(sio.Value{Name: ManifestsName, Messages: []msg.Message{m}, Provided: true})
	return err
}

// Serve answers help/ask on the port of the instance help until stop.
func Serve(p sio.HubPort) (stop func(), err error) {
	return p.Answer(Name, func(ask msg.Message) ([]msg.Message, error) { return Ask(p, ask) })
}

// Ask answers one ask of help/ask. It reads registry/manifests from p. A question with no entry, asked in a session,
// asks items/query for the project's terms (H6). It writes nothing.
func Ask(p sio.HubPort, ask msg.Message) ([]msg.Message, error) {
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
	es, err := EntriesOf(v)
	if err != nil {
		return nil, err
	}
	a := Answer(es, question)
	if a.Link == "" && len(a.Lines) == 0 && question != "" && r.Session != "" {
		if t, err := term(p, question, r.Session); err != nil {
			return nil, err
		} else if t != nil {
			a = t
		}
	}
	return []msg.Message{a}, nil
}

func outside(cause string) *msg.Refusal {
	return &msg.Refusal{Cause: cause, Expectation: "help/ask takes at most the argument question, a text",
		Remedy: "ask with the question as text, or with no argument for the general help"}
}

// term asks items/query for the project's term items and answers from the one whose name is a word of question.
func term(p sio.HubPort, question, session string) (*msg.Answer, error) {
	ms, err := p.Call(QueryName, &msg.Request{Kind: QueryName, Args: map[string]any{"template": TermTemplate},
		Actor: "agent", Session: session})
	if err != nil {
		return nil, err
	}
	q := words(question)
	for _, m := range ms {
		it, ok := m.(*msg.Item)
		if !ok || !strings.HasPrefix(it.Template, TermTemplate) {
			continue
		}
		name, _ := it.Fields["term"].(string)
		if name == "" {
			name = strings.TrimSuffix(path.Base(it.Path), path.Ext(it.Path))
		}
		if w := words(name); len(w) > 0 && subset(w, q) {
			return &msg.Answer{Stamp: stamp(), Text: strings.TrimSpace(it.Body), Link: it.Path}, nil
		}
	}
	return nil, nil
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
	var inTopic, inText []string
	for _, e := range es {
		line := fmt.Sprintf("%s (%s): %s", e.Topic, e.Kind, sentence(e.Text))
		switch {
		case meets(words(e.Topic), qw):
			inTopic = append(inTopic, line)
		case meets(words(e.Text), qw):
			inText = append(inText, line)
		}
	}
	if lines := append(inTopic, inText...); len(lines) > 0 {
		return &msg.Answer{Stamp: stamp(), Lines: lines,
			Text: fmt.Sprintf("no exact help entry for %q; %d entries match", q, len(lines))}
	}
	return &msg.Answer{Stamp: stamp(),
		Text: fmt.Sprintf("no help entry for %q; se help lists the commands, se help <word> searches the entries", q)}
}

func stamp() msg.Stamp { return msg.Stamp{Type: "answer", V: msg.Version("answer")} }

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
	return &msg.Answer{Stamp: stamp(), Text: strings.Join(paras, "\n\n"), Link: "se help " + es[0].Topic}
}

// way says how to reach what an entry describes: the command in its places, the value of a key, the entries it sees.
func way(e Entry) string {
	var s []string
	switch e.Kind {
	case "command":
		var at []string
		if _, ok := e.Places[registry.PlaceShell]; ok {
			at = append(at, "se "+e.Topic+" in the shell")
		}
		if _, ok := e.Places[registry.PlaceSession]; ok {
			at = append(at, "/se:"+e.Topic+" in a session")
		}
		if _, ok := e.Places[registry.PlaceTool]; ok {
			at = append(at, "the agent's tool "+registry.Tool{Command: registry.Command{Name: e.Topic}}.AgentName())
		}
		if len(at) > 0 {
			s = append(s, "Call it: "+strings.Join(at, ", ")+". Help does not run it.")
		}
	case "parameter", "guard":
		s = append(s, "For its value and its source: se cfg get "+e.Topic+".")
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

// general is the help with no question: how to search, then one line per command with its purpose (H5).
func general(es []Entry) *msg.Answer {
	var lines []string
	for _, e := range es {
		if e.Kind == "command" {
			p := e.Purpose
			if p == "" {
				p = sentence(e.Text)
			}
			lines = append(lines, e.Topic+": "+p)
		}
	}
	return &msg.Answer{Stamp: stamp(), Lines: lines,
		Text: "se help <words> searches the help of every command, setting, guard, term and topic; in a session, " +
			"/se:help <question>. Help names the command that does what you ask, and runs nothing. The commands:"}
}

// sentence gives the first sentence of a text.
func sentence(text string) string {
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

// meets says whether a and b share a word.
func meets(a, b []string) bool {
	return slices.ContainsFunc(a, func(w string) bool { return slices.Contains(b, w) })
}
