package index

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/items"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/cost"
)

// requirements is a small project: three requirements of two template versions, a design input, and a note.
func requirements() map[string]string {
	return map[string]string{
		"docs/requirements/IF4.md": "---\nid: IF4\ntemplate: requirement/3\nkind: Interface\nstatus: done\n---\n" +
			"Talk to a person through the channels. #ui\n",
		"docs/requirements/F11.md": "---\nid: F11\ntemplate: requirement\nkind: Functional\n---\n" +
			"Settings, see [[IF4]].\n",
		"docs/requirements/Q21.md": "---\nid: Q21\ntemplate: requirement\nkind: Interface quality\ntags: [perf]\n---\n" +
			"Fast queries.\n",
		"docs/design/IT3.md": "---\nid: IT3\ntemplate: design-input\n---\nThe filter, for [[F11]] and [[Q21]].\n",
		"notes/n1.md":        "---\ntemplate: note\n---\nA note on doors, for [[IT3]].\n",
		"notes/plain.md":     "A plain file on doors, with no front matter.\n",
	}
}

// answerPaths gives the paths of an answer, in its order.
func answerPaths(t *testing.T) func(ms []msg.Message, err error) []string {
	return func(ms []msg.Message, err error) []string {
		t.Helper()
		if err != nil {
			t.Fatalf("the answer: %v", err)
		}
		var out []string
		for _, m := range ms {
			it, ok := m.(*msg.Item)
			if !ok {
				t.Fatalf("the answer holds a %s, want items", msg.NameOf(m))
			}
			kit.Sends(t, it, "item/a-hand-edit-of-f12.yaml")
			out = append(out, it.Path)
		}
		return out
	}
}

func ask(args map[string]any) *msg.Request {
	return &msg.Request{Kind: items.QueryName, Args: args, Actor: "agent", Session: "s-41"}
}

// Q-1: the contract example "the interface requirements": the answer meets #Items and the example.
func TestContractItemsQueryInterfaceRequirements(t *testing.T) {
	s := newServer(t, requirements(), false)
	got := answerPaths(t)(s.hub.AskAs("sentinel", items.QueryName, contract(t, items.QueryName, "examples", "the interface requirements")))
	want := []string{"docs/requirements/IF4.md", "docs/requirements/Q21.md"}
	if !slices.Equal(got, want) {
		t.Errorf("the interface requirements: %v; want %v", got, want)
	}
	ms, _ := s.hub.AskAs("sentinel", items.QueryName, contract(t, items.QueryName, "examples", "the interface requirements"))
	for _, m := range ms {
		if it := m.(*msg.Item); !strings.HasPrefix(it.Template, "requirement") {
			t.Errorf("an item of another template: %+v", it)
		}
	}
	s.noCalls()
}

// Q-2: the example's ask with v: 2 is refused with Q5.
func TestContractItemsQueryRefusesNewer(t *testing.T) {
	s := newServer(t, requirements(), false)
	data, err := msg.Encode(contract(t, items.QueryName, "examples", "the interface requirements"))
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	_ = json.Unmarshal(data, &raw)
	raw["v"] = msg.Version("request") + 1
	data, _ = json.Marshal(raw)
	_, err = s.s.Raw(data)
	if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Remedy, "update se") {
		t.Errorf("the remedy %q", r.Remedy)
	}
	s.noCalls()
}

// Q-3 (the card): one filter gives the same items whoever asks, in the short form and in Bases.
func TestOneFilterSameItems(t *testing.T) {
	s := newServer(t, requirements(), false)
	short := "kind: interface or doors"
	stored := `file.hasProperty("kind") && kind.toString().lower().contains("interface") || se.text.contains("doors")`
	want := []string{"docs/requirements/IF4.md", "docs/requirements/Q21.md", "notes/n1.md", "notes/plain.md"}
	for _, caller := range []string{"pages", "work", "sentinel"} {
		for _, f := range []string{short, stored} {
			got := answerPaths(t)(s.hub.AskAs(caller, items.QueryName, ask(map[string]any{"filter": f})))
			if !slices.Equal(got, want) {
				t.Errorf("%s asks %q: %v; want %v", caller, f, got, want)
			}
		}
	}
	s.noCalls()
}

// Q-9: a file with no front matter is an item like any other: an empty filter and a file.name filter find it through
// the hub; a filter on file.* and se.* fields matches it; a template in the ask still leaves it out.
func TestPlainNoteFound(t *testing.T) {
	s := newServer(t, requirements(), false)
	for _, c := range []struct {
		args map[string]any
		want []string
	}{
		{map[string]any{}, []string{"docs/design/IT3.md", "docs/requirements/F11.md", "docs/requirements/IF4.md",
			"docs/requirements/Q21.md", "notes/n1.md", "notes/plain.md"}},
		{map[string]any{"filter": ""}, nil}, // the same as no filter
		{map[string]any{"filter": `file.basename == "plain"`}, []string{"notes/plain.md"}},
		{map[string]any{"filter": "file.name: plain"}, []string{"notes/plain.md"}},
		{map[string]any{"filter": `file.name == "plain.md"`}, []string{"notes/plain.md"}},
		{map[string]any{"filter": `file.inFolder("notes") && se.text.contains("doors")`},
			[]string{"notes/n1.md", "notes/plain.md"}},
		{map[string]any{"filter": "doors"}, []string{"notes/n1.md", "notes/plain.md"}},
		{map[string]any{"template": "note"}, []string{"notes/n1.md"}},
	} {
		want := c.want
		if want == nil {
			want = []string{"docs/design/IT3.md", "docs/requirements/F11.md", "docs/requirements/IF4.md",
				"docs/requirements/Q21.md", "notes/n1.md", "notes/plain.md"}
		}
		ms, err := s.hub.AskAs("pages", items.QueryName, ask(c.args))
		if got := answerPaths(t)(ms, err); !slices.Equal(got, want) {
			t.Errorf("%v: %v; want %v", c.args, got, want)
		}
		for _, m := range ms {
			if it, ok := m.(*msg.Item); ok && it.Path == "notes/plain.md" {
				if it.Template != "" || len(it.Fields) != 0 || it.Body == "" {
					t.Errorf("the plain note: %+v; want no template, no fields, its body", it)
				}
			}
		}
	}
	s.noCalls()
}

// Q-4: a template matches itself and its versions, and no other template.
func TestTemplateMatchesVersions(t *testing.T) {
	project := requirements()
	project["docs/x.md"] = "---\ntemplate: requirements\n---\n"
	x := newIndex(entries(project)...)
	es, err := Query(x, "requirement", "")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"docs/requirements/F11.md", "docs/requirements/IF4.md", "docs/requirements/Q21.md"}
	if got := pathsOf(es); !slices.Equal(got, want) {
		t.Errorf("template requirement: %v; want %v", got, want)
	}
	es, _ = Query(x, "", "")
	if len(es) != 7 {
		t.Errorf("no template gives every item: %v", pathsOf(es))
	}
}

// Q-5: a bad filter is refused with its column; an arg the contract does not name is refused.
func TestBadFilterRefused(t *testing.T) {
	s := newServer(t, requirements(), false)
	_, err := s.hub.AskAs("pages", items.QueryName, ask(map[string]any{"filter": "(kind: x"}))
	if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Cause, "column 1") {
		t.Errorf("a bad filter: %+v", r)
	}
	_, err = s.hub.AskAs("pages", items.QueryName, ask(map[string]any{"filter": "file.mtime > now()"}))
	if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Cause, "column 6") {
		t.Errorf("a field SE does not run: %+v", r)
	}
	_, err = s.hub.AskAs("pages", items.QueryName, ask(map[string]any{"head": "3"}))
	if r := kit.Refused(t, err); r != nil && !strings.Contains(r.Cause, "head") {
		t.Errorf("an unknown arg: %+v", r)
	}
	s.noCalls()
}

// Q-6: the file fields and link methods.
func TestFileAndLinkFields(t *testing.T) {
	x := newIndex(entries(requirements())...)
	for f, want := range map[string]string{
		`file.name == "IF4.md"`:                                     "docs/requirements/IF4.md",
		`file.basename == "n1"`:                                     "notes/n1.md",
		`file.ext == "md" && file.folder == "notes"`:                "notes/n1.md notes/plain.md",
		`file.inFolder("docs/requirements") && file.hasTag("ui")`:   "docs/requirements/IF4.md",
		`file.hasTag("perf")`:                                       "docs/requirements/Q21.md",
		`file.hasLink("IF4")`:                                       "docs/requirements/F11.md",
		`file.backlinks.length == 2`:                                "",
		`file.backlinks.length == 1 && file.hasProperty("kind")`:    "docs/requirements/F11.md docs/requirements/IF4.md docs/requirements/Q21.md",
		`file.links.length == 2`:                                    "docs/design/IT3.md",
		`file.links.filter(value.linksTo(link("IF4"))).length == 1`: "docs/design/IT3.md",
		`file.properties.kind == "Functional"`:                      "docs/requirements/F11.md",
	} {
		es, err := Query(x, "", f)
		if err != nil {
			t.Errorf("%s: %v", f, err)
			continue
		}
		if got := strings.Join(pathsOf(es), " "); got != want {
			t.Errorf("%s: %q; want %q", f, got, want)
		}
	}
}

// Q-7: se.downstreamOf and se.upstreamOf over a chain and a loop; computed once per index generation.
func TestTraceFields(t *testing.T) {
	project := map[string]string{
		"idea.md":  "---\nid: I-1\n---\nAn idea.\n",
		"uc.md":    "---\nid: UC-2\n---\nFrom [[I-1]].\n",
		"cr4.md":   "---\nid: CR-4\n---\nFrom [[UC-2]].\n",
		"test.md":  "---\nid: T-9\n---\nTests [[CR-4]].\n",
		"code.md":  "---\nid: C-1\n---\nPasses [[T-9]] and [[CR-4]].\n",
		"loop1.md": "---\nid: L-1\n---\n[[L-2]]\n",
		"loop2.md": "---\nid: L-2\n---\n[[L-1]]\n",
	}
	x := newIndex(entries(project)...)
	for f, want := range map[string]string{
		"se.downstreamOf: CR-4":              "code.md test.md",
		"se.upstreamOf: CR-4":                "idea.md uc.md",
		`se.downstreamOf.contains("I-1")`:    "code.md cr4.md test.md uc.md",
		`se.downstreamOf.contains("cr4.md")`: "code.md test.md",
		`se.downstreamOf.contains("L-1")`:    "loop1.md loop2.md",
	} {
		es, err := Query(x, "", f)
		if err != nil {
			t.Errorf("%s: %v", f, err)
			continue
		}
		if got := strings.Join(pathsOf(es), " "); got != want {
			t.Errorf("%s: %q; want %q", f, got, want)
		}
	}
	first := x.now
	kept := first.reached[true]["test.md"]
	if _, err := Query(x, "", "se.upstreamOf: X"); err != nil {
		t.Fatal(err)
	}
	if _, err := Query(x, "", "se.downstreamOf: X"); err != nil {
		t.Fatal(err)
	}
	if again := x.now.reached[true]["test.md"]; len(kept) == 0 || len(again) == 0 || &kept[0] != &again[0] {
		t.Errorf("two queries with no change between them computed the trace twice: %v %v", kept, again)
	}
	first.reached[true]["test.md"] = []any{"kept"}
	if es, err := Query(x, "", "se.downstreamOf: kept"); err != nil || strings.Join(pathsOf(es), " ") != "test.md" || x.now != first {
		t.Errorf("two queries with no change between them computed the trace twice: %v %v", pathsOf(es), err)
	}
	x.apply([]Entry{items.Parse("new.md", []byte("---\nid: N\n---\nFrom [[C-1]].\n"))}, nil)
	es, _ := Query(x, "", "se.downstreamOf: I-1")
	if !slices.Contains(pathsOf(es), "new.md") {
		t.Errorf("after the put: %v", pathsOf(es))
	}
	if es, _ := Query(x, "", "se.downstreamOf: kept"); len(es) > 0 {
		t.Errorf("a put did not compute the trace again: %v", pathsOf(es))
	}
}

// Q-8 (Q21.b), TestFiltersAtFiftyThousand: at 50,000 items, a search, a link query and a state query each answer within 100 ms, counted in
// instructions with a margin of half (DEC-U38).
func TestFiltersAtFiftyThousand(t *testing.T) {
	if testing.Short() {
		t.Skip("50,000 items: not in -short")
	}
	const n = 50000
	const budget = 100 * time.Millisecond
	t.Parallel()
	es := make([]Entry, 0, n)
	for i := range n {
		status := "open"
		if i%10 == 0 {
			status = "done"
		}
		more := fmt.Sprintf("Traces to [[R%d]] and [[docs/hub]]. %s", (i+1)%n, strings.Repeat("Prose of a real item. ", 10))
		if i%1000 == 0 {
			more += " The doors open."
		}
		text := fmt.Sprintf("---\nid: R%d\ntemplate: requirement\nstatus: %s\n---\n%s\n", i, status, more)
		es = append(es, items.Parse(fmt.Sprintf("docs/R%d.md", i), []byte(text)))
	}
	es = append(es, items.Parse("docs/hub.md", []byte("---\nid: HUB\n---\nThe hub.\n")))
	x := newIndex(es...)
	var ops []cost.Op
	for _, q := range []struct {
		name, filter string
		want         int
	}{
		{"a search", "doors", n / 1000},
		{"a link query", `file.hasLink("docs/hub.md")`, n},
		{"a state query", "status: done", n / 10},
	} {
		got, err := Query(x, "", q.filter)
		if err != nil || len(got) != q.want {
			t.Errorf("%s: %d items, %v; want %d", q.name, len(got), err, q.want)
		}
		ops = append(ops, cost.Op{Name: q.name, Run: func() { _, _ = Query(x, "", q.filter) }})
	}
	cost.EachAtMost(t, budget/2, ops...)
}

// entries parses a project.
func entries(project map[string]string) []Entry {
	var es []Entry
	for p, text := range project {
		es = append(es, items.Parse(p, []byte(text)))
	}
	return es
}

func pathsOf(es []Entry) []string {
	out := make([]string, 0, len(es))
	for _, e := range es {
		out = append(out, e.Path)
	}
	return out
}
