package help

import (
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/sedoc"
	"se/std"
)

// builtin gives the entries of the manifests built into SE.
func builtin(t *testing.T) []Entry {
	t.Helper()
	items, err := resolve.Value(resolve.Builtin())
	if err != nil {
		t.Fatalf("the built-in manifests: %v", err)
	}
	ms, err := manifests(items)
	es := entries(ms)
	if err != nil {
		t.Fatalf("Entries: %v", err)
	}
	if len(es) == 0 {
		t.Fatalf("Entries of the built-in manifests: none")
	}
	return es
}

// sample is a small manifest set for the search rule (E3, E4, E6).
const sampleWork = `template: manifest/1
element: work
short: wor
commands:
  - name: next
    purpose: propose the next step
    help: Proposes one step with its reason.
    places:
      shell: prints the step
      session: proposes the step
    request: next/get
  - name: push
    purpose: push the agent's work
    places:
      tool: pushes
    request: push/package
parameters:
  - key: workers.cap
    schema: int | *4
    help: the most workers that run at once
rules:
  - id: prc-016
    name: git.force-push
    doors: [command]
    level: block
    description: A force push is refused.
    match:
      - {pattern: git push --force, cause: a force push overwrites the remote branch}
    expects: a push keeps the work of others
    remedy: push without --force
help:
  - topic: worker
    kind: term
    text: A worker is an agent that builds one package.
    see: [next]
  - topic: how workers start
    kind: topic
    text: The dispatcher starts workers at the low mark.
  - topic: work.rule
    kind: rule
    text: The rule work.rule checks the plan.
`

func sample(t *testing.T) []Entry {
	t.Helper()
	items, err := resolve.Value(fstest.MapFS{"work.yaml": {Data: []byte(sampleWork)}}, "m")
	if err != nil {
		t.Fatalf("the sample manifest: %v", err)
	}
	ms, err := manifests(items)
	es := entries(ms)
	if err != nil || len(es) == 0 {
		t.Fatalf("Entries of the sample: %d entries, %v", len(es), err)
	}
	return es
}

// E1 (card): each command, parameter, term, topic and rule of the built-in manifests is found by its topic.
func TestEveryEntryIsFound(t *testing.T) {
	es := builtin(t)
	kinds := map[string]int{}
	for _, e := range es {
		kinds[e.Kind]++
		a := Answer(es, e.Topic)
		if a.Link != "se help "+e.Topic || !strings.Contains(a.Text, e.Text) {
			t.Errorf("se help %s: link %q, text %q; want the link se help %s and the entry's text", e.Topic, a.Link,
				a.Text, e.Topic)
		}
	}
	for _, k := range []string{"command", "parameter", "term", "topic", "rule"} {
		if kinds[k] == 0 {
			t.Errorf("the built-in manifests have no entry of kind %s", k)
		}
	}
}

// E3: the four steps of the search (H2).
func TestSearchRule(t *testing.T) {
	es := sample(t)
	for _, c := range []struct{ q, link string }{
		{"worker", "se help worker"},                           // 1: a topic
		{"WORKER", "se help worker"},                           // 1: in any letter case
		{"what is a worker?", "se help worker"},                // 2: the topic's words are words of the question
		{"what are workers?", "se help worker"},                // 2: a final s
		{"how do workers start?", "se help how workers start"}, // 2: the most words win
		{"what do we do next?", "se help next"},                // 2: a command
		{"workers.cap", "se help workers.cap"},                 // 1: a key
		{"git.force-push", "se help prc-016"},                  // 1: a rule as its refusal names it
	} {
		if a := Answer(es, c.q); a.Link != c.link || len(a.Lines) != 0 {
			t.Errorf("se help %s: link %q, lines %q; want %s", c.q, a.Link, a.Lines, c.link)
		}
	}
	a := Answer(es, "step") // 3: no topic has the word; the text of next has it
	if a.Link != "" || len(a.Lines) == 0 {
		t.Errorf("se help step: %+v; want a list", a)
	}
	for _, l := range a.Lines {
		if !strings.Contains(l, "step") && !strings.HasPrefix(l, "next ") {
			t.Errorf("se help step lists %q", l)
		}
	}
	var many []Entry // story 2, played: "how does SE work" listed 346 entries
	for i := range 40 {
		many = append(many, Entry{Topic: fmt.Sprintf("thing %d", i), Kind: "term", Text: "It does work with a pump."})
	}
	many = append(many, Entry{Topic: "pump", Kind: "term", Text: "It moves water."}, Entry{Topic: "red pump", Kind: "term", Text: "A pump."})
	a = Answer(many, "how does a blue pump-house pump work with SE and a tap")
	if a.Link == "" {
		t.Errorf("one topic is a word of the question: %+v", a)
	}
	a = Answer(many, "how does the water pump2 work")
	if len(a.Lines) != 1 || !strings.HasPrefix(a.Lines[0], "pump ") {
		t.Errorf("the everyday words count: %+v", a)
	}
	a = Answer(many[:40], "the red pump")
	if len(a.Lines) != 12 || !strings.Contains(a.Text, "40 entries match, the nearest 12") {
		t.Errorf("%d lines, %q", len(a.Lines), a.Text)
	}
	if a := Answer(es, "zebra"); a.Link != "" || len(a.Lines) != 0 || !strings.Contains(a.Text, "no help entry") ||
		a.NeedsPerson {
		t.Errorf("se help zebra: %+v; want no help entry", a)
	}
	if a := Answer(es, ""); a.Text == "" || len(a.Lines) < 2 || !strings.HasPrefix(a.Lines[0], "next") {
		t.Errorf("se help: %+v; want the general help with one line per command", a)
	}
}

// E4: an answer names the command that does what is asked, in its places, and the way to a value.
func TestAnswerNamesTheCommand(t *testing.T) {
	es := sample(t)
	for q, want := range map[string][]string{
		"next":        {"se next", "/se:next"},
		"push":        {"se_push"},
		"workers.cap": {"se cfg get workers.cap"},
		"worker":      {"se help next"},
	} {
		a := Answer(es, q)
		for _, w := range want {
			if !strings.Contains(a.Text, w) {
				t.Errorf("se help %s: %q; want it to name %s", q, a.Text, w)
			}
		}
	}
	if a := Answer(es, "push"); strings.Contains(a.Text, "se push") || strings.Contains(a.Text, "/se:push") {
		t.Errorf("se help push names a place push does not declare: %q", a.Text)
	}
}

// E6: a manifest's entry of kind rule loads and is found by its rule id; boundary.git is in the built-in manifests.
func TestRuleEntryIsFound(t *testing.T) {
	if a := Answer(sample(t), "work.rule"); a.Link != "se help work.rule" || !strings.Contains(a.Text, "checks the plan") {
		t.Errorf("se help work.rule: %+v", a)
	}
	if a := Answer(builtin(t), "chk-006"); a.Link != "se help chk-006" || !strings.Contains(a.Text, "Git") {
		t.Errorf("se help chk-006: %+v; want the rule's entry", a)
	}
}

// ER1.0 T6, new 6.5 sentence: se help cli-002 shows the error's description and remedy. The question goes past
// the settings and the templates, as in Ask.
func TestHelpShowsAnError(t *testing.T) {
	ts := Templates((&sedoc.Service{Std: std.FS}).ItemTemplates())
	items, err := resolve.Value(resolve.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	n, es := 0, builtin(t)
	for _, it := range items {
		errs, _ := it.Fields["rules"].([]any)
		for _, e := range errs {
			n++
			id, says, remedy := e.(map[string]any)["id"].(string), e.(map[string]any)["description"].(string), e.(map[string]any)["remedy"].(string)
			if a, ok := Resolve(nil, es, ts, id); ok {
				t.Errorf("se help %s is taken for a setting or a field: %+v", id, a)
			}
			if a := Answer(es, id); a.Link != "se help "+id || !strings.Contains(a.Text, says) || !strings.Contains(a.Text, remedy) {
				t.Errorf("se help %s: %+v", id, a)
			}
		}
	}
	if a := Answer(es, errid.ToolsNotBuilt.String()); n < 4 || a.Text != "This copy of SE does not hold the side tool. Remedy: update SE; se -h lists the commands." {
		t.Errorf("%d errors; se help cli-002: %+v", n, a)
	}
}

// E5: an ask outside assume is refused with Q5.
func TestBadAskIsRefused(t *testing.T) {
	for name, args := range map[string]map[string]any{
		"an unknown argument":       {"question": "x", "topic": "y"},
		"a question that is a list": {"question": []any{"x"}},
	} {
		_, err := Ask(nil, nil, &msg.Request{Kind: Name, Args: args, Actor: "person", Proof: "typed command"})
		var r *msg.Refusal
		if !asRefusal(err, &r) || r.Cause == "" || r.Expectation == "" || r.Remedy == "" {
			t.Errorf("%s: %v; want a refusal with cause, expectation and remedy", name, err)
		}
	}
}

func asRefusal(err error, r **msg.Refusal) bool {
	x, ok := err.(*msg.Refusal)
	*r = x
	return ok
}

// ER1.2: a refusal names a rule or an error by its name, and se help <name> says its ID.
func TestHelpOfAName(t *testing.T) {
	for name, is := range map[string]errid.ID{"prose.sentence": errid.ProseSentence, "land.nothing": errid.LandNothing, "Files.Outside": errid.FilesOutside} {
		if a := Answer(builtin(t), name); !strings.HasPrefix(a.Text, "This is "+is.String()+". ") || a.Link != "se help "+is.String() {
			t.Errorf("se help %s: %+v", name, a)
		}
	}
}

// A question for a command that SE had gives what to do in its place, as the command itself does.
func TestHelpOfACommandThatIsGone(t *testing.T) {
	if len(cli.Gone()) == 0 {
		t.Fatal("no command is gone")
	}
	for _, g := range cli.Gone() {
		for _, q := range []string{g.Name, "se " + g.Name} {
			if a := Answer(builtin(t), q); a.Text != "se "+g.Name+" is gone. In its place: "+g.Do {
				t.Errorf("se help %s: %+v", q, a)
			}
		}
	}
}

// What help says of each entry: the way to it, by each place of a command and for the value of a key, and what to read next; and of a
// template and its fields what a person may write there, and nothing where the template says nothing.
// serves: F8.g
func TestWhatHelpSaysOfAnEntry(t *testing.T) {
	es := append(append(FieldEntries(set(t)), TemplateEntries(set(t))...), Entry{Topic: "t", Kind: "term", Text: "T.", See: []string{"a", "b"}}, Entry{Topic: "go", Kind: "command", Text: "T."},
		Entry{Topic: "run", Kind: "command", Text: "T.", Places: map[string]string{resolve.PlaceShell: "x", resolve.PlaceSession: "x", resolve.PlaceTool: "x"}},
		Entry{Topic: "a.b", Kind: "parameter", Text: "T.", Element: "work"})
	const see = " See also: se help requirement template."
	for topic, want := range map[string]string{
		"t": "T. See also: se help a, se help b.", "go": "T.",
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
	twice := []Entry{{Topic: "pipe", Kind: "term", Text: "Holds a valve and a wheel."}, {Topic: "lamp", Kind: "term", Text: "Has a wheel."}, {Topic: "pipe", Kind: "term", Text: "Another module says nothing of it."}}
	if a := Answer(twice, "valve wheel"); len(a.Lines) != 2 || !strings.HasPrefix(a.Lines[0], "pipe (term): Holds") {
		t.Errorf("two modules with one topic, and only the first one fits: %q", a.Lines)
	}
	if a := Answer(es, "tank"); a.Text != "Holds the pump, the valve and the pipe. More.\n\nFills it. More." {
		t.Errorf("one topic of two entries: %q", a.Text)
	}
}

// The value that help shows is that of the chat that asks, else that of the project, and never that of another chat.
// serves: F8.g
func TestTheSettingOfTheChatThatAsks(t *testing.T) {
	of := func(s *msg.Settings, session string) *msg.Settings { s.Session = session; return s }
	v := sio.Value{Messages: toMessages([]*msg.Settings{setting("a.b", 1, "project", "person", ""), setting("c.d", "", "default", "se", ""), of(setting("a.b", 2, "session", "agent", ""), "s-1"), of(setting("c.d", 3, "session", "agent", ""), "s-2")})}
	for _, c := range [][3]string{{"", "a.b", "a.b: 1, source: se.yaml"}, {"s-1", "a.b", "a.b: 2, source: chat"}, {"s-1", "c.d", `c.d: "", source: default`}, {"s-2", "c.d", "c.d: 3, source: chat"}} {
		ss, err := SettingsOf(v, c[0])
		if a, ok := Resolve(ss, sample(t), nil, c[1]); err != nil || !ok || a.Text != c[2] || len(a.Lines) != 1 || len(ss) != 2 {
			t.Errorf("the chat %q asks for %s: %+v %v; want %q", c[0], c[1], a, err, c[2])
		}
	}
	if _, err := SettingsOf(sio.Value{Messages: []msg.Message{&msg.Answer{}}}, ""); err == nil {
		t.Error("a value that holds no settings reads as no settings")
	}
}

// se help <module> says from the manifest alone what the module collects, does and puts out, and who uses that. A search does not
// find these entries.
func TestAModuleTellsWhatItCollectsAndPutsOut(t *testing.T) {
	ms := []resolve.Manifest{
		{Element: "scale", IO: map[string]string{"project-files read-only": "the loads"}, Commands: []resolve.Command{{Name: "weigh", Purpose: "weigh a load"}},
			Ports: map[string]resolve.Port{"loads": {Port: "in item", Name: []string{"loads/now"}}, "weights": {Port: "out state", Name: []string{"weights/now"}}, "alone": {Port: "answer request answer", Name: []string{"weigh/alone"}}}},
		{Element: "bill", Ports: map[string]resolve.Port{"w": {Port: "in state", Name: []string{"weights/now"}}}},
		{Element: "door"},
	}
	want := "The module scale of SE.\nIt collects:\n- project-files read-only: the loads\n- from the other modules: loads/now\nIt does:\n- se weigh: weigh a load\n" +
		"It puts out:\n- weigh/alone: for no other module\n- weights/now: for bill"
	es := modules(ms)
	if len(es) != 2 {
		t.Fatalf("%d entries, want one for each module that is no door", len(es))
	}
	if a := Answer(es, "scale"); a.Text != want {
		t.Errorf("got\n%s\nwant\n%s", a.Text, want)
	}
	if a := Answer(es, "what does the scale do with loads"); strings.Contains(a.Text, "It collects") {
		t.Errorf("a search gives the entry of a module: %s", a.Text)
	}
}
