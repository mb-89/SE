package help

import (
	"errors"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/resolve"
)

// What help says of each entry: the way to it, by each place of a command and for the value of a key, and what to read next; and of a
// template and its fields what a person may write there, and nothing where the template says nothing.
// serves: F8.g
func TestWhatHelpSaysOfAnEntry(t *testing.T) {
	es := append(append(FieldEntries(set(t)), TemplateEntries(set(t))...), Entry{Topic: "t", Kind: "term", Text: "T.", See: []string{"a", "b"}}, Entry{Topic: "go", Kind: "command", Text: "T."},
		Entry{Topic: "run", Kind: "command", Text: "T.", Places: map[string]string{resolve.PlaceShell: "x", resolve.PlaceSession: "x", resolve.PlaceTool: "x"}},
		Entry{Topic: "a.b", Kind: "parameter", Text: "T.", Element: "work"}, Entry{Topic: "guard.x", Kind: "guard", Text: "T.", See: []string{"a"}})
	const see = " See also: se help requirement template."
	for topic, want := range map[string]string{
		"t": "T. See also: se help a, se help b.", "go": "T.", "guard.x": "T. For its value and its source: se cfg get guard.x. See also: se help a.",
		"run":                "T. Call it: se run in the shell, /se:run in a session, the agent's tool se_run. Help does not run it.",
		"a.b":                "T. Declared by the element work. For its value and its source: se cfg get a.b.",
		"requirement.kind":   "The kind of requirement. One of: functional, interface, constraint, quality. Required." + see,
		"requirement.phases": `The life cycle phases where it applies (chapter 3.1), each in quotes: "5a", "6". Each one of: 1, 2, 3, 4, 5a, 5b, 6, 7, 8. Required.` + see,
		"requirement.tags":   "Free tags that pick guidance. From the template Item." + see,
		"raid.type":          "One of: risk, assumption, issue, dependency, decision, debt. Required. See also: se help raid template.",
		"sipoc template": "The template SIPOC is a nested template: it appears inside a step. A step, a command or a form of SE makes such an item; se doc create makes documents only. " +
			"Version: se-std/item/sipoc@1.0.0. Fields: suppliers, inputs, process, outputs, customers. se help sipoc.<field> resolves a field.",
	} {
		if a := Answer(es, topic); a.Text != want || a.Link != "se help "+topic {
			t.Errorf("%s: %q %q; want %q", topic, a.Text, a.Link, want)
		}
	}
}

// How a search ranks: words count without their case, their ending and their signs; a word of the topic counts more than any in the
// text; two topics that fit alike give the list and no guess; and a count of the status bar is its letter.
// serves: F8.g
func TestHowASearchRanks(t *testing.T) {
	es := []Entry{{Topic: "tank", Kind: "term", Text: "Holds the pump, the valve and the pipe. More."}, {Topic: "red pump", Kind: "term", Text: "Red."}, {Topic: "blue pump", Kind: "term", Text: "Blue."},
		{Topic: "N", Kind: "term", Text: "The notes."}, {Topic: "pump template", Kind: "template", Text: "Pump."}, {Topic: "gate-review.time", Kind: "parameter", Text: "Its glass."},
		{Topic: "tank", Kind: "command", Text: "Fills it. More."}, {Topic: "how", Kind: "command", Text: "x", Purpose: "say how"}}
	const red, blue, tank, gate = "red pump (term): Red.", "|blue pump (term): Blue.", "|tank (term): Holds the pump, the valve and the pipe.", "gate-review.time (parameter): Its glass."
	for q, want := range map[string]string{ // the lines of the answer, or its link
		"Pumps!": red + blue + tank, "red pump and blue pump": red + blue + tank, "valve pipe blue": blue[1:] + tank, "review": gate, "glass": gate, "glas": "", "": "tank: Fills it.|how: say how",
		"N01": "se help N", "n01": "", "NN1": "", "tank": "se help tank", "a red pump, please": "se help red pump",
	} {
		if a := Answer(es, q); strings.Join(a.Lines, "|")+a.Link != want {
			t.Errorf("%q: %q %q\n%q\nwant %q", q, a.Text, a.Link, strings.Join(a.Lines, "|"), want)
		}
	}
	if a := Answer(es, "tank"); a.Text != "Holds the pump, the valve and the pipe. More.\n\nFills it. More." {
		t.Errorf("one topic of two entries: %q", a.Text)
	}
}

// port is a hub on which the value name holds ms, or cannot be read.
type port struct {
	sio.HubPort
	name string
	ms   []msg.Message
}

var errHub = errors.New("the hub is gone")

func (p port) Read(name string, _ ...string) (sio.Value, error) {
	if name == p.name && p.ms == nil {
		return sio.Value{}, errHub
	}
	return sio.Value{Messages: map[string][]msg.Message{p.name: p.ms}[name], Provided: name == p.name}, nil
}

// The value that help shows is that of the chat that asks, else that of the project, and never that of another chat. A value that help
// cannot read is said, and is not taken for a project without settings or commands.
// serves: F8.g
func TestTheValueThatHelpReads(t *testing.T) {
	of := func(s *msg.Settings, session string) *msg.Settings { s.Session = session; return s }
	ss := toMessages([]*msg.Settings{setting("a.b", 1, "project", "person", ""), setting("c.d", "", "default", "se", ""), of(setting("a.b", 2, "session", "agent", ""), "s-1"), of(setting("c.d", 3, "session", "agent", ""), "s-2")})
	for _, c := range [][3]string{{"", "a.b", "a.b: 1, source: se.yaml"}, {"s-1", "a.b", "a.b: 2, source: chat"}, {"s-1", "c.d", `c.d: "", source: default`}, {"s-2", "c.d", "c.d: 3, source: chat"}} {
		ms, err := Ask(port{name: SettingsName, ms: ss}, nil, &msg.Request{Kind: Name, Session: c[0], Args: map[string]any{"question": c[1]}})
		if err != nil || ms[0].(*msg.Answer).Text != c[2] || len(ms[0].(*msg.Answer).Lines) != 1 {
			t.Errorf("the chat %q asks for %s: %+v %v; want %q", c[0], c[1], ms, err, c[2])
		}
	}
	for _, name := range []string{ManifestsName, SettingsName} {
		for _, m := range []msg.Message{nil, &msg.Answer{}, &msg.Item{Path: "m", Fields: map[string]any{"commands": 5}}} {
			p, no := port{name: name}, new(msg.Refusal)
			if m != nil {
				p.ms = []msg.Message{m}
			}
			if ms, err := Ask(p, nil, &msg.Request{Kind: Name}); ms != nil || errors.Is(err, errHub) != (m == nil) || errors.As(err, &no) != (m != nil) {
				t.Errorf("%s holds a %T: %v %v", name, m, ms, err)
			}
		}
	}
	if _, err := Ask(port{}, nil, &msg.Answer{}); err == nil {
		t.Error("an ask that is no request is answered")
	}
}
