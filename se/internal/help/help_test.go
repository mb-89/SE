package help

import (
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/errid"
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
sentinel:
  - name: git.force-push
    help: A force push is refused.
    match:
      - {pattern: git push --force, cause: a force push overwrites the remote branch}
    expectation: a push keeps the work of others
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

// E1 (card): each command, parameter, guard, term, topic and rule of the built-in manifests is found by its topic.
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
	for _, k := range []string{"command", "parameter", "guard", "term", "topic", "rule"} {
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
		{"git.force-push", "se help guard.git.force-push"},     // 1: a guard as its refusal names it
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
		"next":                 {"se next", "/se:next"},
		"push":                 {"se_push"},
		"workers.cap":          {"se cfg get workers.cap"},
		"guard.git.force-push": {"se cfg get guard.git.force-push"},
		"worker":               {"se help next"},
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
	n := 0
	for _, it := range items {
		errs, _ := it.Fields["errors"].([]any)
		for _, e := range errs {
			n++
			id, says, remedy := e.(map[string]any)["id"].(string), e.(map[string]any)["description"].(string), e.(map[string]any)["remedy"].(string)
			if a, ok := Resolve(nil, builtin(t), ts, id); ok {
				t.Errorf("se help %s is taken for a setting or a field: %+v", id, a)
			}
			if a := Answer(builtin(t), id); a.Link != "se help "+id || !strings.Contains(a.Text, says) || !strings.Contains(a.Text, remedy) {
				t.Errorf("se help %s: %+v", id, a)
			}
		}
	}
	if a := Answer(builtin(t), errid.ToolsNotBuilt.String()); n < 4 || a.Text != "This copy of SE does not hold the side tool. Remedy: update SE; se -h lists the commands." {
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

// ER1.7: nobody stands before an old number: se help <old ID> says what it is now, for the rules of before and the first
// names of the errors.
func TestHelpOfAnOldID(t *testing.T) {
	for old, now := range map[string]errid.ID{"doc-001": errid.LinkBroken, "TRC-001": errid.TraceNothing, "no-example": errid.RequirementExample,
		"prose.sentence": errid.ProseSentence, "land.nothing": errid.LandNothing, "vc/gate-not-pushed/moved": errid.VcGateMoved} {
		if a := Answer(builtin(t), old); !strings.HasPrefix(a.Text, "This is "+now.String()+" now. ") || a.Link != "se help "+now.String() {
			t.Errorf("se help %s: %+v", old, a)
		}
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
